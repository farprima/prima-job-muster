# TODO

## CV-based "For You" home page

Let a user drag-and-drop their CV, then immediately show a filtered/sorted
list of listings on the home page based on criteria extracted from the CV,
no manual filter setup needed.

- [ ] CV upload (drag-and-drop) on the home page
- [ ] Parse the CV to extract filter criteria:
  - [ ] tech stack
  - [ ] max years of experience
- [ ] Check whether the uploaded CV is ATS-friendly
  - [ ] If not ATS-friendly: auto-convert it to an ATS-friendly version
  - [ ] Show the user the converted version and get confirmation before
        proceeding (don't silently replace their original)
- [ ] Once criteria are known (from the original or reconfirmed converted
      CV), auto-apply as a `store.Filter`:
  - [ ] `Tech` — from extracted tech stack
  - [ ] `MaxMinYears` — from extracted years of experience
  - [ ] Sort by latest postings (`posting_date DESC`, already the default
        order in `Store.List`)
- [ ] Render results on the "For You" section of the home page

### Notes
- Scope for now: tech stack + max years + latest-first sort only. No other
  filter criteria (location, salary, etc.) yet.
- Reuses the existing `store.Filter` / `Store.List` (`internal/store/store.go`)
  for the actual query — just need a new path that derives a `Filter` from a
  parsed CV instead of manual user input.

## CV improvement recommendations

Using the CV criteria already extracted for the "For You" feature (tech
stack + preferred role), show the user 3 recommendations for how to
improve their CV, based on statistics across current listings — not an
LLM call, just querying/aggregating existing `listings` data.

- [ ] For the user's preferred role, compute against current listings:
  - [ ] what % of listings the user currently qualifies for (by tech
        stack match only — ignore years-of-experience gaps entirely,
        since the fix for that is building projects, not waiting)
  - [ ] which tech stack items are most commonly required but missing
        from the user's CV (the "lacking" tech stack)
- [ ] Surface the top 3 lacking tech stack items as recommendations
- [ ] For each lacking tech stack item, link a free learning resource:
  - [ ] prefer roadmap.sh or freeCodeCamp courses
  - [ ] only link courses that are free and are ~10% theory / 90%
        project-building in composition
- [ ] Advise the user to build a project using the lacking tech stack,
      and log the build duration as working experience visible via
      GitHub contributions (private repos are fine — contributions
      still show as green squares even when the repo is private)
- [ ] Note: cannot hardcode *which specific project* to build — that's
      too domain-specific to generalize (everyone's target domain/
      mastery differs) and not worth burning LLM tokens on by default.
      Instead: add a separate, optional 2-way conversational feature,
      backed by an embedded custom LLM, where the user can ask "what
      project should I build to cover tech X for role Y" and get a
      tailored answer. This is a distinct, separately-scoped feature
      from the free stats-based recommendations above (which stay
      LLM-free/zero-cost).

### Notes
- Recommendation engine should be pure SQL/aggregation over `listings`
  (e.g. counting tech stack occurrences via `Store`-level queries) —
  no LLM involved for the base 3-recommendations feature, to keep it
  free to run.
- The optional embedded-LLM chat for project suggestions is a separate
  feature to design later (model choice, cost/rate limiting, etc.) —
  do not conflate its scope with the free recommendations above.

## Real job sources — LinkedIn/Glints/Kalibrr REJECTED, using JSearch instead

**Decision (2026-07-17): LinkedIn, Glints, and Kalibrr are rejected as
direct `Source` implementations.** None offer an open, self-serve listings
API (LinkedIn/Glints are partner-gated + explicitly ban automated access
in ToS; Kalibrr has no API at all), and this project's actual goal is
demonstrating Go concurrency skill (per `SESSION_HANDOFF.md`), not live
data from these 3 platforms specifically — so the ToS/legal risk isn't
worth taking for zero incremental learning value. Do not revisit browser-
automation-based "manual-looking" scraping as a workaround either — it's
still automated systematic extraction under these platforms' ToS
regardless of tooling used to drive it.

- [x] Researched API availability for LinkedIn/Glints/Kalibrr (2026-07-17)
      — none offer a genuine open API; see git history / prior research
      for full per-platform notes if needed again.
- [x] Researched Indonesia-covering alternatives with genuinely open APIs
      (2026-07-17):
  - **JSearch (via RapidAPI)** — self-serve, instant signup, free tier +
    paid tiers. Aggregates from Google for Jobs (which indexes LinkedIn,
    Indeed, Glassdoor, JobStreet, etc.), explicitly supports country code
    `id`. **Chosen for milestone 5.**
  - TheirStack — also self-serve (free tier: 50 companies/200 credits per
    month), broad 195+ country coverage including Indonesia, but likely
    thinner Indonesia-specific volume than JSearch's Google for Jobs feed.
    Worth a fallback if JSearch's free tier proves too limited.
  - Jooble API — real Indonesia listings, but partner/webmaster
    application form rather than pure open signup.
  - JobStreet/SEEK Indonesia, Indeed, Karirhub, Karir.com, TopKarir,
    Urbanhire — no public API; not viable.
  - Adzuna — has a genuine open API, but Indonesia isn't in its supported
    countries; not usable here.
- [ ] Implement `source.JSearch` (`internal/source/jsearch.go`)
      implementing the existing `Source` interface (`Name() string`,
      `Fetch(ctx) ([]listing.RawListing, error)`), calling the JSearch API
      with country=`id`
- [ ] Store the RapidAPI key via env var (same pattern as `DATABASE_URL`
      in `main.go`) — never commit it
- [ ] Wire `JSearch` alongside `Mock` (or a second/third mock with a
      different raw payload shape) into the concurrent fetch loop planned
      for milestone 2 in `main.go`

## `source.Snapshot` — manually-collected LinkedIn/Glints listings

A static, non-live `Source` implementation backed by the ~500 listings
already manually browsed and noted by hand from LinkedIn and Glints
(not automated/scraped — collected by a human reading listings, so the
"no automated access" ToS clauses researched above don't apply here).
Used purely to demonstrate Go ability, not as a live/production feed.

- [ ] Store the collected listings as structured facts only (title,
      employer, tech stack, min years, posting date, URL) — no verbatim
      copying of full job description text, to stay clean of copyright
      concerns on the raw text itself
- [ ] Save as a local JSON (or CSV) file, not committed publicly if it
      contains anything sensitive — repo stays private, non-commercial,
      personal-use-only per the collection terms decided above
- [ ] Implement `source.Snapshot` (`internal/source/snapshot.go`)
      implementing the existing `Source` interface (`Name() string`,
      `Fetch(ctx) ([]listing.RawListing, error)`), reading from that local
      file instead of making any network request
- [ ] Use as a third heterogeneous source (alongside `Mock` and `JSearch`)
      for the milestone 2 concurrent fetch-loop work — since it involves
      no network I/O, this is a good source to prove the worker pool
      handles a source that returns near-instantly alongside slower ones

### Notes
- This is a static one-time snapshot, not something re-fetched on a
  schedule — no risk of it being treated as ongoing automated access to
  the source platforms, since nothing is fetched from them at runtime.

## Frontend UI

- [ ] Build the frontend using Vue
  - [ ] Tailwind CSS for styling
  - [ ] shadcn (shadcn-vue) for UI components
- [ ] CV drag-and-drop upload component
- [ ] ATS-friendly conversion confirmation screen (show converted CV,
      let user confirm before continuing)
- [ ] "For You" home page section rendering the filtered/sorted listings
