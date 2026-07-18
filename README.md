# Prima Job Muster

A concurrent job-listing aggregator written in Go: workers fetch listings from
multiple job sources, normalize and dedupe them into Postgres, and expose a
REST API for querying by tech stack, experience, and source.

Built as a Go-learning project (see `SESSION_HANDOFF.md` for the two-round
plan: round 1 built with Claude driving, round 2 a solo rebuild from the same
spec without assistance).

## Run it

```
createdb prima_job_muster   # once
go run ./cmd/server
```

Then:

```
curl "http://localhost:8080/listings"
curl "http://localhost:8080/listings?tech=Go"
curl "http://localhost:8080/listings?min_years_lte=1"
```

`DATABASE_URL` env var overrides the default local DSN
(`postgres://localhost:5432/prima_job_muster?sslmode=disable`).

## Milestones

1. **Done** — single mock source, hardcoded data, normalize, Postgres upsert, `GET /listings` with filters.
2. Add 2+ sources fetched concurrently via a worker pool with `context` timeouts; dedupe on `(source, external_id)`.
3. Add `/stats` endpoint (counts by tech stack / source / experience bucket).
4. Add a ticker-driven scheduler loop running independently of the API server, with graceful shutdown on `SIGINT`/`SIGTERM`.
5. (Stretch) swap one mock source for a real HTTP JSON API.

## Layout

- `cmd/server` — entrypoint: wires store, sources, API, starts the HTTP server
- `internal/listing` — canonical `Listing` struct + normalization from raw source payloads
- `internal/source` — `Source` interface + implementations (currently `Mock`)
- `internal/store` — Postgres access (pgx), schema migration, upsert, filtered list
- `internal/api` — HTTP handlers
