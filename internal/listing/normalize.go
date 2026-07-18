package listing

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

var yearsRe = regexp.MustCompile(`(\d+)\s*\+?\s*year`)

// Normalize converts a source's raw payload into the canonical Listing shape:
// splitting free-text tech stacks into a slice and parsing a minimum-years
// number out of whatever experience text the source gave us.
func Normalize(source string, r RawListing) Listing {
	return Listing{
		Source:      source,
		ExternalID:  r.ExternalID,
		RoleTitle:   strings.TrimSpace(r.RoleTitle),
		Employer:    strings.TrimSpace(r.Employer),
		TechStack:   splitTechStack(r.TechStackText),
		MinYears:    parseMinYears(r.ExperienceText),
		PostingDate: r.PostingDate,
		EasyApply:   r.EasyApply,
		URL:         r.URL,
		FirstSeenAt: time.Now().UTC(),
		LastSeenAt:  time.Now().UTC(),
	}
}

func splitTechStack(text string) []string {
	fields := strings.FieldsFunc(text, func(r rune) bool {
		return r == ',' || r == '/'
	})
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f != "" {
			out = append(out, f)
		}
	}
	return out
}

func parseMinYears(text string) int {
	match := yearsRe.FindStringSubmatch(strings.ToLower(text))
	if match == nil {
		return 0
	}
	years, err := strconv.Atoi(match[1])
	if err != nil {
		return 0
	}
	return years
}
