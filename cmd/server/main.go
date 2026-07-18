package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/farprima/prima-job-muster/internal/api"
	"github.com/farprima/prima-job-muster/internal/listing"
	"github.com/farprima/prima-job-muster/internal/source"
	"github.com/farprima/prima-job-muster/internal/store"
)

func main() {
	ctx := context.Background()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://localhost:5432/prima_job_muster?sslmode=disable"
	}

	st, err := store.New(ctx, dsn)
	if err != nil {
		log.Fatalf("store: %v", err)
	}
	defer st.Close()

	if err := st.Migrate(ctx); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	// Milestone 1: a single mock source, fetched once at startup, to prove
	// the fetch -> normalize -> store -> API pipeline end to end before
	// adding concurrency across multiple real sources.
	src := source.NewMock("mock")
	raw, err := src.Fetch(ctx)
	if err != nil {
		log.Fatalf("fetch: %v", err)
	}
	for _, r := range raw {
		l := listing.Normalize(src.Name(), r)
		if err := st.Upsert(ctx, l); err != nil {
			log.Fatalf("upsert: %v", err)
		}
	}
	log.Printf("seeded %d listings from source %q", len(raw), src.Name())

	mux := http.NewServeMux()
	api.New(st).Routes(mux)

	addr := ":8080"
	log.Printf("listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
