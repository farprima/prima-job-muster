package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/farprima/prima-job-muster/internal/listing"
)

type Store struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, dsn string) (*Store, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping: %w", err)
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

func (s *Store) Migrate(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS listings (
			id            BIGSERIAL PRIMARY KEY,
			source        TEXT NOT NULL,
			external_id   TEXT NOT NULL,
			role_title    TEXT NOT NULL,
			employer      TEXT NOT NULL,
			tech_stack    TEXT[] NOT NULL DEFAULT '{}',
			min_years     INT NOT NULL DEFAULT 0,
			posting_date  TIMESTAMPTZ,
			easy_apply    BOOLEAN NOT NULL DEFAULT FALSE,
			url           TEXT NOT NULL,
			first_seen_at TIMESTAMPTZ NOT NULL,
			last_seen_at  TIMESTAMPTZ NOT NULL,
			UNIQUE (source, external_id)
		);
	`)
	return err
}

// Upsert inserts a listing or, if (source, external_id) already exists,
// refreshes last_seen_at — this is how re-fetching the same posting across
// runs gets deduped instead of creating duplicate rows.
func (s *Store) Upsert(ctx context.Context, l listing.Listing) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO listings
			(source, external_id, role_title, employer, tech_stack, min_years,
			 posting_date, easy_apply, url, first_seen_at, last_seen_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (source, external_id) DO UPDATE SET
			role_title   = EXCLUDED.role_title,
			employer     = EXCLUDED.employer,
			tech_stack   = EXCLUDED.tech_stack,
			min_years    = EXCLUDED.min_years,
			posting_date = EXCLUDED.posting_date,
			easy_apply   = EXCLUDED.easy_apply,
			url          = EXCLUDED.url,
			last_seen_at = EXCLUDED.last_seen_at
	`,
		l.Source, l.ExternalID, l.RoleTitle, l.Employer, l.TechStack, l.MinYears,
		l.PostingDate, l.EasyApply, l.URL, l.FirstSeenAt, l.LastSeenAt,
	)
	return err
}

type Filter struct {
	Tech        string
	MaxMinYears *int
	Source      string
}

func (s *Store) List(ctx context.Context, f Filter) ([]listing.Listing, error) {
	query := `
		SELECT id, source, external_id, role_title, employer, tech_stack,
		       min_years, posting_date, easy_apply, url, first_seen_at, last_seen_at
		FROM listings
		WHERE ($1 = '' OR $1 = ANY(tech_stack))
		  AND ($2 = '' OR source = $2)
		  AND ($3::int IS NULL OR min_years <= $3)
		ORDER BY posting_date DESC
	`
	rows, err := s.pool.Query(ctx, query, f.Tech, f.Source, f.MaxMinYears)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []listing.Listing
	for rows.Next() {
		var l listing.Listing
		if err := rows.Scan(
			&l.ID, &l.Source, &l.ExternalID, &l.RoleTitle, &l.Employer, &l.TechStack,
			&l.MinYears, &l.PostingDate, &l.EasyApply, &l.URL, &l.FirstSeenAt, &l.LastSeenAt,
		); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
