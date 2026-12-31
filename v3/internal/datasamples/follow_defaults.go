package datasamples

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var

// followDefaultPattern reads "<column> + <n><unit>".
followDefaultPattern = regexp.MustCompile(`(?i)^([a-z_][a-z0-9_]*)\s*\+\s*(\d+)\s*(d|days?|w|weeks?|m|months?)$`)

type

// followDefault is a default following another date: Source plus Days days
// and Months months.
followDefault struct {
	Source       string
	Days, Months int
	Text         string
	// Amount is the default's own words for the gap: "14 days", "1 month".
	Amount string
}

// parseFollowDefault reads text as a following default.
func parseFollowDefault(text string) (followDefault, bool) {
	m := followDefaultPattern.FindStringSubmatch(strings.TrimSpace(text))
	if m == nil || strings.EqualFold(m[1], ColumnDefaultNow) {
		return followDefault{}, false
	}
	n, err := strconv.Atoi(m[2])
	if err != nil {
		return followDefault{}, false
	}
	f := followDefault{Source: m[1], Text: strings.TrimSpace(text)}
	unit := ""
	switch strings.ToLower(m[3][:1]) {
	case "d":
		f.Days, unit = n, "day"
	case "w":
		f.Days, unit = 7*n, "week"
	case "m":
		f.Months, unit = n, "month"
	}
	f.Amount = fmt.Sprintf("%d %s", n, unit)
	if n != 1 {
		f.Amount += "s"
	}
	return f, true
}
