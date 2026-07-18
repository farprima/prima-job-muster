package source

import (
	"context"

	"github.com/farprima/prima-job-muster/internal/listing"
)

// Source fetches raw listings from one job board. Every real integration
// (LinkedIn, Glints, Kalibrr, ...) implements this same interface so the
// fetch loop can treat them interchangeably.
type Source interface {
	Name() string
	Fetch(ctx context.Context) ([]listing.RawListing, error)
}
