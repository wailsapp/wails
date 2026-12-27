package datasamples

import "strings"

// localeTerritory is the region a locale names, upper case: US from
// en_US.UTF-8 or en-US, TW from Windows's zh-Hant-TW, and AU from macOS's
// en_GB@rg=auzzzz, whose rg= is the region chosen apart from the language
// . "" when it names none (C, en).
func localeTerritory(locale string) string {
	locale = localeBase(strings.TrimSpace(locale)) // locale_clean.go
	locale, modifier, _ := strings.Cut(locale, "@")
	for _, part := range strings.Split(modifier, ";") {
		if region, ok := strings.CutPrefix(strings.ToLower(strings.TrimSpace(part)), "rg="); ok && len(region) >= 2 {
			return strings.ToUpper(region[:2])
		}
	}
	locale, _, _ = strings.Cut(locale, ".")
	parts := strings.FieldsFunc(locale, func(r rune) bool { return r == '_' || r == '-' })
	for i := len(parts) - 1; i >= 1; i-- {
		if part := parts[i]; len(part) == 2 {
			return strings.ToUpper(part)
		}
	}
	return ""
}
