package dataobject

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Money is a field of type money: a number of a currency, held as a float64 rounded
// to the currency's minor unit, so 82.6 is stored as 82.6 and shown as £82.60. A
// field's Currency is an ISO 4217 code, and GBP when it gives none. An object's
// Locale, a BCP 47 tag such as de-DE, writes its numbers and money in that locale's
// separators, 1.234,50 €; without one they are written as in English, £1,234.50,
// whatever the currency.
//
// Formatting lives here, beside the types, because the canvas, Preview, a
// development run, a shipped application and the wails3 CLI must all write a value
// the same way, and this package is the one they all link.

// DefaultCurrency is a money field's currency when it names none.
const DefaultCurrency = "GBP"

// Currency is one a money field can be in.
type Currency struct {
	// Code is the ISO 4217 code.
	Code string
	// Symbol is written beside the number. A symbol that several currencies share
	// away from home ($, kr) is the code where the bare symbol would mislead.
	Symbol string
	// Name is the currency in words.
	Name string
	// Decimals are its minor unit: 2, or 0 for yen.
	Decimals int
	// Locale is where the currency is most used, offered first for an object's
	// locale. It is never applied unasked.
	Locale string
}

// Currencies are the currencies a money field takes, in the order a list shows them.
var Currencies = []Currency{
	{"GBP", "£", "British pound", 2, "en-GB"},
	{"EUR", "€", "Euro", 2, "de-DE"},
	{"USD", "$", "US dollar", 2, "en-US"},
	{"JPY", "¥", "Japanese yen", 0, "ja-JP"},
	{"CAD", "CA$", "Canadian dollar", 2, "en-CA"},
	{"AUD", "A$", "Australian dollar", 2, "en-AU"},
	{"NZD", "NZ$", "New Zealand dollar", 2, "en-NZ"},
	{"CHF", "CHF ", "Swiss franc", 2, "de-CH"},
	{"CNY", "CN¥", "Chinese yuan", 2, ""},
	{"HKD", "HK$", "Hong Kong dollar", 2, ""},
	{"SGD", "S$", "Singapore dollar", 2, ""},
	{"INR", "₹", "Indian rupee", 2, "en-IN"},
	{"KRW", "₩", "South Korean won", 0, ""},
	{"SEK", "SEK ", "Swedish krona", 2, "sv-SE"},
	{"NOK", "NOK ", "Norwegian krone", 2, "nb-NO"},
	{"DKK", "DKK ", "Danish krone", 2, "da-DK"},
	{"ISK", "ISK ", "Icelandic króna", 0, ""},
	{"PLN", "PLN ", "Polish złoty", 2, "pl-PL"},
	{"CZK", "CZK ", "Czech koruna", 2, ""},
	{"HUF", "HUF ", "Hungarian forint", 2, ""},
	{"RON", "RON ", "Romanian leu", 2, ""},
	{"TRY", "₺", "Turkish lira", 2, ""},
	{"ILS", "₪", "Israeli new shekel", 2, ""},
	{"AED", "AED ", "UAE dirham", 2, ""},
	{"ZAR", "R", "South African rand", 2, ""},
	{"KES", "KSh", "Kenyan shilling", 2, ""},
	{"BRL", "R$", "Brazilian real", 2, "pt-BR"},
	{"MXN", "MX$", "Mexican peso", 2, "es-MX"},
	{"PHP", "₱", "Philippine peso", 2, ""},
	{"MYR", "RM", "Malaysian ringgit", 2, ""},
}

// currencyAliases are what people write for a code: a symbol or a name.
var currencyAliases = map[string]string{
	"£": "GBP", "pound": "GBP", "pounds": "GBP", "sterling": "GBP", "uk": "GBP",
	"€": "EUR", "euro": "EUR", "euros": "EUR",
	"$": "USD", "dollar": "USD", "dollars": "USD", "us$": "USD",
	"¥": "JPY", "yen": "JPY", "₹": "INR", "rupee": "INR", "rupees": "INR", "₩": "KRW",
	"franc": "CHF", "francs": "CHF", "rand": "ZAR", "real": "BRL", "₪": "ILS", "₺": "TRY",
}

// CurrencyNamed finds a currency by its code, in any case.
func CurrencyNamed(code string) (Currency, bool) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		code = DefaultCurrency
	}
	at := slices.IndexFunc(Currencies, func(c Currency) bool { return c.Code == code })
	if at < 0 {
		return Currency{}, false
	}
	return Currencies[at], true
}

// CurrencyCodes lists the codes a money field takes.
func CurrencyCodes() []string {
	codes := make([]string, len(Currencies))
	for i, c := range Currencies {
		codes[i] = c.Code
	}
	return codes
}

// NearestCurrency is the code someone most likely meant: the code a symbol or a name
// stands for (£, euro), two letters swapped (GPB for GBP), or the nearest by spelling.
// It is "" when nothing is near.
func NearestCurrency(text string) string {
	key := strings.ToLower(strings.TrimSpace(text))
	if code, ok := currencyAliases[key]; ok {
		return code
	}
	upper := strings.ToUpper(key)
	for _, code := range CurrencyCodes() {
		if code != upper && len(code) == len(upper) && sortedRunes(code) == sortedRunes(upper) {
			return code
		}
	}
	best, distance := "", 2
	for _, code := range CurrencyCodes() {
		if d := editDistance(upper, code); d < distance {
			best, distance = code, d
		}
	}
	return best
}

func sortedRunes(text string) string {
	runes := []rune(text)
	slices.Sort(runes)
	return string(runes)
}

// currencyProblem says why a field's currency cannot be used, or nothing.
func (f Field) currencyProblem() string {
	if f.Currency == "" {
		return ""
	}
	if f.Type != TypeMoney {
		return fmt.Sprintf("currency is for a money field, and this is %s", f.Type)
	}
	if _, known := CurrencyNamed(f.Currency); known && f.Currency == strings.ToUpper(f.Currency) {
		return ""
	}
	problem := fmt.Sprintf("%q is not a currency code. Use one of %s", f.Currency, strings.Join(CurrencyCodes(), ", "))
	if near := NearestCurrency(f.Currency); near != "" {
		problem = fmt.Sprintf("%q is not a currency code; did you mean %s?", f.Currency, near)
	}
	return problem
}

// MoneyCurrency is the currency a money field is in: its own, or GBP.
func (f Field) MoneyCurrency() Currency {
	if currency, ok := CurrencyNamed(f.Currency); ok {
		return currency
	}
	currency, _ := CurrencyNamed(DefaultCurrency)
	return currency
}

// RoundMoney rounds an amount to a currency's minor unit, halves away from zero as
// people round money: 2.675 is 2.68.
func RoundMoney(amount float64, currency string) float64 {
	c, ok := CurrencyNamed(currency)
	if !ok {
		c, _ = CurrencyNamed(DefaultCurrency)
	}
	return roundHalfAway(amount, c.Decimals)
}

func roundHalfAway(value float64, decimals int) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return value
	}
	scale := math.Pow10(decimals)
	if math.Abs(value)*scale >= 1e15 {
		return value
	}
	// The decimal text of the float, not its binary value, decides a half: 2.675 is
	// 2.67499… in binary, and people mean 2.68. Twelve significant digits drop the
	// binary noise of the scaling and of totals, as 3 × 0.895 or a thousand lines added
	// up carry, and keep what the amount says: 1.004999999 is no half. An amount of ten
	// million or more keeps six decimals all the same, as 10000000.00499996 needs.
	scaled := math.Abs(value) * scale
	kept := 6
	if whole := len(strconv.FormatFloat(math.Floor(scaled), 'f', 0, 64)); 12-whole > kept {
		kept = 12 - whole
	}
	scaled, _ = strconv.ParseFloat(strconv.FormatFloat(scaled, 'f', kept, 64), 64)
	rounded := math.Floor(scaled+0.5) / scale
	if value < 0 {
		return -rounded
	}
	return rounded
}

// ProjectCurrency is the currency a project's money is in: the currency of the first
// money field that names one, in the order the objects come, or "" when no money field
// names one. A new money field takes it, so a project is asked for its currency once.
func ProjectCurrency(objects []*Object) string {
	for _, object := range objects {
		for _, field := range object.Fields {
			if field.Type == TypeMoney && field.Currency != "" {
				return strings.ToUpper(field.Currency)
			}
		}
	}
	return ""
}

// ProjectLocale is the locale a project's objects are written in: the first object's
// that names one, or "".
func ProjectLocale(objects []*Object) string {
	for _, object := range objects {
		if object.Locale != "" {
			return object.Locale
		}
	}
	return ""
}

// NumberLocale is how a locale writes numbers and money.
type NumberLocale struct {
	// Decimal starts the decimals and Group separates thousands.
	Decimal, Group string
	// Primary is the size of the last group, Secondary of the others: 3 and 3, or 3
	// and 2 in en-IN (12,34,567).
	Primary, Secondary int
	// MinimumGrouping is how many digits must lead the last group before a number is
	// grouped at all: 2 in es-ES, so 1234 € and 12.345 €.
	MinimumGrouping int
	// SymbolAfter writes the currency symbol after the number, and SymbolSpace puts a
	// space between them.
	SymbolAfter, SymbolSpace bool
}

// English is how numbers are written without a locale: 1,234.50, the symbol first.
var English = NumberLocale{Decimal: ".", Group: ",", Primary: 3, Secondary: 3, MinimumGrouping: 1}

var (
	commaPoint = NumberLocale{Decimal: ",", Group: ".", Primary: 3, Secondary: 3, MinimumGrouping: 1, SymbolAfter: true, SymbolSpace: true}
	commaSpace = NumberLocale{Decimal: ",", Group: " ", Primary: 3, Secondary: 3, MinimumGrouping: 1, SymbolAfter: true, SymbolSpace: true}
	swiss      = NumberLocale{Decimal: ".", Group: "'", Primary: 3, Secondary: 3, MinimumGrouping: 1, SymbolSpace: true}
)

// numberLocales are the languages and regions whose numbers are not written as in
// English. A region's entry wins over its language's, and a language not here is
// written as in English. Spaces are plain spaces, so what is shown can be typed.
var numberLocales = map[string]NumberLocale{
	"en-IN": {Decimal: ".", Group: ",", Primary: 3, Secondary: 2, MinimumGrouping: 1},
	"de":    commaPoint, "de-AT": {Decimal: ",", Group: " ", Primary: 3, Secondary: 3, MinimumGrouping: 1, SymbolSpace: true},
	"de-CH": swiss, "de-LI": swiss, "it-CH": swiss,
	"fr": commaSpace, "fr-CH": commaSpace,
	"es":    {Decimal: ",", Group: ".", Primary: 3, Secondary: 3, MinimumGrouping: 2, SymbolAfter: true, SymbolSpace: true},
	"es-MX": {Decimal: ".", Group: ",", Primary: 3, Secondary: 3, MinimumGrouping: 1},
	"es-US": {Decimal: ".", Group: ",", Primary: 3, Secondary: 3, MinimumGrouping: 1},
	"it":    commaPoint, "da": commaPoint, "el": commaPoint, "id": commaPoint, "tr": commaPoint,
	"nl":    {Decimal: ",", Group: ".", Primary: 3, Secondary: 3, MinimumGrouping: 1, SymbolSpace: true},
	"pt":    commaSpace,
	"pt-BR": {Decimal: ",", Group: ".", Primary: 3, Secondary: 3, MinimumGrouping: 1, SymbolSpace: true},
	"sv":    commaSpace, "nb": commaSpace, "nn": commaSpace, "no": commaSpace, "fi": commaSpace,
	"cs": commaSpace, "sk": commaSpace, "hu": commaSpace, "ru": commaSpace, "uk": commaSpace,
	"pl": {Decimal: ",", Group: " ", Primary: 3, Secondary: 3, MinimumGrouping: 2, SymbolAfter: true, SymbolSpace: true},
}

// knownLanguages are the languages a locale may name: those numberLocales holds and
// those written as in English.
var knownLanguages = []string{"en", "ja", "zh", "ko", "he", "th", "ms", "fil", "ga", "cy",
	"de", "fr", "es", "it", "da", "el", "id", "tr", "nl", "pt", "sv", "nb", "nn", "no", "fi", "cs", "sk", "hu", "ru", "uk", "pl"}

// CanonicalLocale writes a locale as BCP 47 does, de-DE for de_de, and says whether it
// is one this package knows the language of.
func CanonicalLocale(text string) (string, bool) {
	text = strings.ReplaceAll(strings.TrimSpace(text), "_", "-")
	if text == "" {
		return "", false
	}
	parts := strings.Split(text, "-")
	language := strings.ToLower(parts[0])
	if !slices.Contains(knownLanguages, language) {
		return text, false
	}
	out := []string{language}
	for _, part := range parts[1:] {
		switch {
		case len(part) == 2 && isLetters(part):
			out = append(out, strings.ToUpper(part))
		case len(part) == 3 && isDigits(part):
			out = append(out, part)
		case len(part) == 4 && isLetters(part):
			out = append(out, strings.ToUpper(part[:1])+strings.ToLower(part[1:]))
		default:
			return text, false
		}
	}
	return strings.Join(out, "-"), true
}

func isLetters(text string) bool {
	return strings.IndexFunc(text, func(r rune) bool { return !unicode.IsLetter(r) }) < 0
}
func isDigits(text string) bool {
	return strings.IndexFunc(text, func(r rune) bool { return r < '0' || r > '9' }) < 0
}

// LocaleNumbers is how a locale writes numbers: English for "" or a locale it does not
// know.
func LocaleNumbers(locale string) NumberLocale {
	tag, ok := CanonicalLocale(locale)
	if !ok {
		return English
	}
	parts := strings.Split(tag, "-")
	if len(parts) > 1 {
		if numbers, ok := numberLocales[parts[0]+"-"+parts[len(parts)-1]]; ok {
			return numbers
		}
	}
	if numbers, ok := numberLocales[parts[0]]; ok {
		return numbers
	}
	return English
}

// FormatNumber writes a number with decimals fixed, or up to decimals with trailing
// zeros trimmed when trim is set, in a locale's separators: 1,234.5 or 1.234,5.
// Halves round away from zero.
func FormatNumber(value float64, decimals int, trim bool, locale string) string {
	numbers := LocaleNumbers(locale)
	magnitude := roundHalfAway(math.Abs(value), decimals)
	whole, fraction, _ := strings.Cut(strconv.FormatFloat(magnitude, 'f', decimals, 64), ".")
	if trim {
		fraction = strings.TrimRight(fraction, "0")
	}
	out := numbers.group(whole)
	if fraction != "" {
		out += numbers.Decimal + fraction
	}
	if value < 0 && strings.Trim(whole+fraction, "0") != "" {
		out = "-" + out
	}
	return out
}

// group writes a run of digits with the locale's group separator.
func (n NumberLocale) group(whole string) string {
	if len(whole) <= n.Primary || len(whole) < n.Primary+max(n.MinimumGrouping, 1) {
		return whole
	}
	head, tail := whole[:len(whole)-n.Primary], whole[len(whole)-n.Primary:]
	var groups []string
	for len(head) > n.Secondary {
		groups = append([]string{head[len(head)-n.Secondary:]}, groups...)
		head = head[:len(head)-n.Secondary]
	}
	groups = append([]string{head}, groups...)
	return strings.Join(append(groups, tail), n.Group)
}

// FormatMoney writes an amount of a currency as money in a locale: £1,234.50 without
// one, 1.234,50 € in de-DE. symbol, when not empty, is written in place of the
// currency's own, as a column's format may give one.
func FormatMoney(amount float64, currency, symbol, locale string) string {
	c, ok := CurrencyNamed(currency)
	if !ok {
		c, _ = CurrencyNamed(DefaultCurrency)
	}
	if symbol == "" {
		symbol = c.Symbol
	}
	return PlaceSymbol(FormatNumber(amount, c.Decimals, false, locale), symbol, locale)
}

// PlaceSymbol puts a currency symbol beside a number written in a locale: before it in
// English, -£5.00, and after it with a space where the locale says, 5,00 €.
func PlaceSymbol(number, symbol, locale string) string {
	numbers := LocaleNumbers(locale)
	sign := ""
	if strings.HasPrefix(number, "-") {
		sign, number = "-", number[1:]
	}
	bare := strings.TrimSpace(symbol)
	if bare == "" {
		return sign + number
	}
	space := numbers.SymbolSpace || strings.HasSuffix(symbol, " ")
	if numbers.SymbolAfter {
		return sign + number + map[bool]string{true: " "}[space] + bare
	}
	return sign + bare + map[bool]string{true: " "}[space] + number
}

// ParseNumber reads a number as someone types it in a locale: 1234.5, 1,234.50,
// 1.234,50 in de-DE, 1'234.50 in de-CH, with or without a currency symbol or code.
// A comma alone before one or two digits is read as decimals in a locale that writes
// them so.
func ParseNumber(text, locale string) (float64, bool) {
	numbers := LocaleNumbers(locale)
	text = strings.TrimSpace(text)
	if text == "" {
		return 0, false
	}
	negative := false
	if strings.HasPrefix(text, "(") && strings.HasSuffix(text, ")") {
		negative, text = true, text[1:len(text)-1]
	}
	var digits strings.Builder
	trailed := false // by a currency symbol or code, after which no digit may come
	for _, r := range text {
		switch {
		case r >= '0' && r <= '9':
			if trailed {
				// 1e3 is not 13: letters between digits are no currency
				return 0, false
			}
			digits.WriteRune(r)
		case r == '-' || r == '−':
			negative = !negative
		case r == '.' || r == ',':
			other := map[rune]rune{'.': ',', ',': '.'}[r]
			switch {
			case string(r) == numbers.Decimal:
				digits.WriteByte('.')
			case groupedAt(text, r, numbers) || strings.ContainsRune(text, other) && string(other) == numbers.Decimal:
				// a group separator, as 1.234,50 or 1,234.50 has one
			default:
				// a lone mark that groups nothing: decimals, however they are typed
				digits.WriteByte('.')
			}
		case string(r) == numbers.Group, r == ' ', r == '\u00a0', r == '\u202f', r == '\'', r == '’':
		case unicode.IsLetter(r) || unicode.Is(unicode.Sc, r):
			// a currency symbol or code
			trailed = digits.Len() > 0
		default:
			return 0, false
		}
	}
	cleaned := digits.String()
	if cleaned == "" || strings.Count(cleaned, ".") > 1 {
		return 0, false
	}
	value, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return 0, false
	}
	if negative {
		value = -value
	}
	return value, true
}

// groupedAt reports whether mark separates groups of digits in text, as 1.234.567
// does, rather than starting decimals: the last group has the locale's primary size,
// and each before it that or its secondary size, as 12,34,567 has in en-IN.
func groupedAt(text string, mark rune, numbers NumberLocale) bool {
	parts := strings.Split(text, string(mark))
	if len(parts) < 2 {
		return false
	}
	for i, part := range parts[1:] {
		size := len(strings.TrimFunc(part, func(r rune) bool { return r < '0' || r > '9' }))
		last := i == len(parts)-2
		if size != numbers.Primary && (last || size != numbers.Secondary) {
			return false
		}
	}
	return true
}

// NumberLocaleTags are the locales whose numbers are not written as in English, which
// a data file's locale is most often one of, sorted.
func NumberLocaleTags() []string {
	tags := make([]string, 0, len(numberLocales))
	for tag := range numberLocales {
		tags = append(tags, tag)
	}
	slices.Sort(tags)
	return tags
}
