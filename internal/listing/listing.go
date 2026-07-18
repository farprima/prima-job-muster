package listing

import "time"

type Listing struct {
	ID           int64     `json:"id" db:"id"`
	Source       string    `json:"source" db:"source"`
	ExternalID   string    `json:"external_id" db:"external_id"`
	RoleTitle    string    `json:"role_title" db:"role_title"`
	Employer     string    `json:"employer" db:"employer"`
	TechStack    []string  `json:"tech_stack" db:"-"`
	MinYears     int       `json:"min_years" db:"min_years"`
	PostingDate  time.Time `json:"posting_date" db:"posting_date"`
	EasyApply    bool      `json:"easy_apply" db:"easy_apply"`
	URL          string    `json:"url" db:"url"`
	FirstSeenAt  time.Time `json:"first_seen_at" db:"first_seen_at"`
	LastSeenAt   time.Time `json:"last_seen_at" db:"last_seen_at"`
}

// RawListing is what a Source produces before normalization —
// free-text fields, matching the messiness of a real job board response.
type RawListing struct {
	ExternalID    string
	RoleTitle     string
	Employer      string
	TechStackText string
	ExperienceText string
	PostingDate   time.Time
	EasyApply     bool
	URL           string
}
