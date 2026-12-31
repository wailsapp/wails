package datasamples

import (
	"os"
	"slices"
	"strings"
	"time"
)

// The day weeks start on: the project setting config.weekStart,
// one of monday, sunday, saturday or locale. Unset is locale: the week the
// computer's region starts on (its LC_ALL, LC_TIME or LANG territory), or
// Monday when that is not known. ${now.weekStart}, the This week buttons, a
// chart's weekly bars and a List's or Table's week groups all start on it.
const (
	WeekStartLocale   = "locale"
	WeekStartMonday   = "monday"
	WeekStartSunday   = "sunday"
	WeekStartSaturday = "saturday"
)

var

// SystemLocale is the computer's locale, such as en_US.UTF-8, which
// weekStart locale reads: the locale environment variables, else none
// (Monday). Samples don't ask the computer's region, so the same objects
// and clock give the same records on every computer. Tests replace it, so
// the editor's tests read the same weeks everywhere.
SystemLocale = systemLocale

// systemLocale is SystemLocale as the computer gives it.
func systemLocale() string {
	if native := nativeLocale(); native != "" {
		return native
	}
	for _, name := range []string{"LC_ALL", "LC_TIME", "LANG"} {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return value
		}
	}
	return ""
}

var (
	sundayTerritories = strings.Fields("AG AS BD BR BS BT BW BZ CA CN CO DM DO ET GT GU HK HN ID IL IN JM JP KE KH KR LA MH MM MO MT MX MZ NI NP PA PE PH PK PR PT PY SA SG SV TH TT TW UM US VE VI WS YE ZA ZW")
)

var (
	saturdayTerritories = strings.Fields("AE AF BH DJ DZ EG IQ IR JO KW LY OM QA SD SY")
)

// localeWeekStart is the day weeks start on in locale, such as en_US.UTF-8
// (Sunday) or en_GB (Monday).
func localeWeekStart(locale string) time.Weekday {
	if day, ok := localeFirstWeekday(locale); ok { // @fw=sun, -u-fw-sun (locale_clean.go)
		return day
	}
	territory := localeTerritory(locale) // locale.go
	switch {
	case slices.Contains(sundayTerritories, territory):
		return time.Sunday
	case slices.Contains(saturdayTerritories, territory):
		return time.Saturday
	}
	return time.Monday
}

// WeekStartDay is the day a weekStart setting starts weeks on: locale, or
// an empty or unknown value, reads SystemLocale.
func WeekStartDay(setting string) time.Weekday {
	switch strings.ToLower(strings.TrimSpace(setting)) {
	case WeekStartMonday:
		return time.Monday
	case WeekStartSunday:
		return time.Sunday
	case WeekStartSaturday:
		return time.Saturday
	}
	return localeWeekStart(SystemLocale())
}

// weekStartOn is the day starting when's week at midnight, in when's
// location, for weeks starting on start.
func weekStartOn(when time.Time, start time.Weekday) time.Time {
	day := time.Date(when.Year(), when.Month(), when.Day(), 0, 0, 0, 0, when.Location())
	return day.AddDate(0, 0, -((int(day.Weekday()) - int(start) + 7) % 7))
}
