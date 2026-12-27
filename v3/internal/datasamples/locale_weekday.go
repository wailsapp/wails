package datasamples

import (
	"strings"
	"time"
)

// localeFirstWeekday is the first day of the week a locale names itself,
// apart from its region: macOS's @fw=sun and BCP 47's -u-fw-sun (CLDR's
// first-weekday keyword). ok is false when it names none.
func localeFirstWeekday(locale string) (time.Weekday, bool) {
	lower := strings.ToLower(strings.TrimSpace(locale))
	var value string
	if _, modifier, found := strings.Cut(lower, "@"); found {
		for _, part := range strings.Split(modifier, ";") {
			if v, ok := strings.CutPrefix(strings.TrimSpace(part), "fw="); ok {
				value = v
			}
		}
	}
	if value == "" {
		parts := strings.Split(strings.NewReplacer("_", "-").Replace(lower), "-")
		for i := 0; i+1 < len(parts); i++ {
			if parts[i] == "fw" && i > 0 && localeExtensionKey(parts, i) {
				value = parts[i+1]
			}
		}
	}
	days := map[string]time.Weekday{"sun": time.Sunday, "mon": time.Monday, "tue": time.Tuesday, "wed": time.Wednesday, "thu": time.Thursday, "fri": time.Friday, "sat": time.Saturday}
	day, ok := days[value]
	return day, ok
}

// localeExtensionKey reports whether parts[i] sits in a BCP 47 Unicode
// extension (after a "u" singleton and before any other singleton).
func localeExtensionKey(parts []string, i int) bool {
	for j := i - 1; j >= 0; j-- {
		if len(parts[j]) == 1 {
			return parts[j] == "u"
		}
	}
	return false
}

// localeBase is locale without its BCP 47 extensions and private use
// (en-US from en-US-u-fw-sun or en-US-x-lvariant), so its region reads
// as the region and not as an extension's two-letter key.
func localeBase(locale string) string {
	modifier := ""
	if at := strings.IndexByte(locale, '@'); at >= 0 {
		locale, modifier = locale[:at], locale[at:]
	}
	parts := strings.FieldsFunc(locale, func(r rune) bool { return r == '-' })
	for i := 1; i < len(parts); i++ {
		if len(parts[i]) == 1 {
			return strings.Join(parts[:i], "-") + modifier
		}
	}
	return locale + modifier
}
