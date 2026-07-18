# Session Handoff — Prima Job Muster

## Why this project exists

Started from a conversation in the `prima-job-hunting` repo about learning Go
for the current job market (Python REST API / React / Node / PostgreSQL are
the primary target stack per that repo's job-market analysis; Go is a
personal-growth addition on top, not part of that target stack).

**The learning approach, deliberately:**
- **Round 1** (this round, in progress): Claude builds the majority of the
  code. The user is meant to actively read/question every file as it's
  written, not just approve diffs — passive review defeats the point.
- **Round 2** (next, separate effort): the user rebuilds the *exact same
  project from the same spec*, solo, no AI assistance, to actually internalize
  the syntax/logic. This is a worked-example-then-unaided-retrieval pattern,
  intentionally chosen over building two different projects.
- Project choice (concurrent job aggregator, not generic CRUD) was deliberate:
  it exercises Go's actual differentiator (goroutines/channels/worker pools)
  rather than being an idiom-agnostic REST API that any language could produce.
- Name: "Prima Job Muster" — "Job Muster" (gathering scattered listings into
  formation) was the user's pick from a list of 2-word options, with "Prima"
  prefixed as a personal brand name before the product name, per user request.

**Important:** this is a separate, standalone repo from `prima-job-hunting`
(sibling directory). It was created because that session's environment is
sandboxed to the `prima-job-hunting` working directory, so a shell `cd` into
this folder doesn't persist across commands there — a new Claude Code session
should be started with this folder (`/Users/farprima/Documents/prima-job-muster`)
as its working directory to work here going forward without path prefixing.

## Current state

- Go module: `github.com/farprima/prima-job-muster`, Go 1.26.5, deps tidied
  (`go.mod`/`go.sum` committed — well, not committed yet, see below).
- **Milestone 1 is done and verified working end-to-end**:
  - `internal/listing` — canonical `Listing` struct, `Normalize()` splitting
    free-text tech stack on `,`/`/` and parsing min-years via regex on
    experience text.
  - `internal/source` — `Source` interface (`Name()`, `Fetch(ctx)`); `Mock`
    implementation returning 2 hardcoded listings.
  - `internal/store` — Postgres via `pgx/v5` + `pgxpool`. `Migrate()` creates
    the `listings` table (`UNIQUE (source, external_id)` for dedupe),
    `Upsert()` does insert-or-refresh-last-seen, `List(ctx, Filter)` supports
    filtering by `tech`, `source`, `min_years_lte`.
  - `internal/api` — `GET /listings` with `tech`/`source`/`min_years_lte`
    query params, JSON response.
  - `cmd/server/main.go` — wires everything: connects to Postgres (DSN from
    `DATABASE_URL` env var, defaults to
    `postgres://localhost:5432/prima_job_muster?sslmode=disable`), runs
    migration, seeds from the mock source once at startup, starts HTTP server
    on `:8080`.
- **Verified working**: ran `go build ./...` clean, ran the server via
  `go run ./cmd/server`, confirmed via `curl`:
  - `GET /listings` returns both seeded mock listings with correctly
    normalized `tech_stack` arrays and `min_years` ints.
  - `GET /listings?tech=Go` correctly filters to just the Go listing.
  - Server process was killed after the smoke test (not left running).
- Local Postgres database `prima_job_muster` created via `createdb` (Postgres
  itself was already installed/running on this machine, listening on 5432).
- `.gitignore` (ignores the built binary and `*.log`) and `README.md` (repo
  overview, run instructions, milestone list, layout) are written.
- **`git init` was run in this directory, but no commit has been made yet** —
  nothing is staged or committed. That's an open task, not an oversight to
  fix silently; confirm with the user before committing per their standing
  git-safety rules (only commit when explicitly asked).

## Not yet started (milestones 2-5, see README)

2. Concurrent multi-source fetching (worker pool, `context` timeouts, 2+
   sources instead of just Mock).
3. `GET /stats` endpoint (counts by tech stack / source / experience bucket —
   conceptually mirrors the CSV analysis already done in `prima-job-hunting`'s
   `market-report.html`).
4. Ticker-driven scheduler loop separate from the API server, with graceful
   shutdown on `SIGINT`/`SIGTERM`.
5. (Stretch) swap one mock source for a real HTTP JSON API.

## Next step

Pick up at milestone 2: design the worker-pool fetch loop (bounded
concurrency, per-source timeout via `context.WithTimeout`), add a second mock
source with a different raw payload shape to prove the normalizer handles
heterogeneous inputs, and wire concurrent fetch-then-store into `main.go`
(currently it only fetches the single Mock source synchronously).
