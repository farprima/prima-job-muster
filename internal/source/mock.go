package source

import (
	"context"
	"time"

	"github.com/farprima/prima-job-muster/internal/listing"
)

// Mock is a stand-in job board for early milestones, so the fetch → normalize
// → store → API pipeline can be built and proven before wiring a real,
// rate-limited, HTML-scraped source.
type Mock struct {
	name    string
	entries []listing.RawListing
}

func NewMock(name string) *Mock {
	now := time.Now().UTC()
	return &Mock{
		name: name,
		entries: []listing.RawListing{
			{
				ExternalID:     "mock-1",
				RoleTitle:      "Backend Engineer",
				Employer:       "Acme Corp",
				TechStackText:  "Go, PostgreSQL, Docker",
				ExperienceText: "2+ years",
				PostingDate:    now.Add(-24 * time.Hour),
				EasyApply:      true,
				URL:            "https://example.com/jobs/mock-1",
			},
			{
				ExternalID:     "mock-2",
				RoleTitle:      "Frontend Engineer",
				Employer:       "Beta Labs",
				TechStackText:  "React/TypeScript/CSS",
				ExperienceText: "0-1 year",
				PostingDate:    now.Add(-48 * time.Hour),
				EasyApply:      false,
				URL:            "https://example.com/jobs/mock-2",
			},
		},
	}
}

func (m *Mock) Name() string { return m.name }

func (m *Mock) Fetch(ctx context.Context) ([]listing.RawListing, error) {
	return m.entries, nil
}
