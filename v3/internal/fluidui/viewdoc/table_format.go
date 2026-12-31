package viewdoc

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// A table's columnFormats show a column's values in a format, by field, without
// changing them: filters and sorting still read the stored value.
//
//	"columnFormats": {"price": "currency", "share": {"format": "percent", "decimals": 1}, "due": "short"}
//
// Numbers group their thousands with a comma and start their decimals with a point:
//
//	number    1,234.5    up to 2 decimals
//	currency  £1,234.50  2 decimals, with the currency's symbol: £ unless currency says,
//	                     as an ISO code (EUR, with its own decimals) or a symbol
//	percent   25%        the value times 100, up to 1 decimal: 0.25 shows 25%
//
// and dates read the same everywhere, in English with a 24-hour clock:
//
//	short     5 Jan 2027             5 Jan 2027, 09:00 with a time
//	long      Tuesday 5 January 2027 Tuesday 5 January 2027, 09:00
//	relative  today, tomorrow, in 3 days, 2 weeks ago
//	time      09:00
//	iso       as stored
//
// A value that does not read as a number or a date keeps its text.

// Cell formats.
const (
	FormatNumber   = "number"
	FormatCurrency = "currency"
	FormatPercent  = "percent"
	FormatShort    = "short"
	FormatLong     = "long"
	FormatRelative = "relative"
	FormatTime     = "time"
	FormatISO      = "iso"
)

// CellFormats lists the formats a column can take.
var CellFormats = []string{FormatNumber, FormatCurrency, FormatPercent, FormatShort, FormatLong, FormatRelative, FormatTime, FormatISO}

// CellFormat is how a column shows its values.
type CellFormat struct {
	// Format is one of CellFormats.
	Format string
	// Decimals fixes a number's decimals; -1 is the format's own.
	Decimals int
	// Currency is the currency format's currency: an ISO 4217 code such as EUR, which
	// gives its symbol and decimals, or a symbol of its own. It is £ when empty.
	Currency string
	// Locale writes a number in a locale's separators, such as de-DE: 1.234,50 €.
	// Empty is English's, 1,234.50.
	Locale string
	// Prefix and Suffix go around a formatted number.
	Prefix, Suffix string
}

// IsDate reports whether the format is for dates.
func (f CellFormat) IsDate() bool {
	return slices.Contains([]string{FormatShort, FormatLong, FormatRelative, FormatTime, FormatISO}, f.Format)
}

// IsNumber reports whether the format is for numbers.
func (f CellFormat) IsNumber() bool { return !f.IsDate() }

// Show formats a value as it is stored.
func (f CellFormat) Show(value string, now time.Time) string {
	text := strings.TrimSpace(value)
	if text == "" {
		return value
	}
	if f.IsDate() {
		return showDate(text, f.Format, now)
	}
	number, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
		return value
	}
	return f.Prefix + f.number(number) + f.Suffix
}

func (f CellFormat) number(value float64) string {
	decimals, trim, unit := f.Decimals, false, ""
	switch f.Format {
	case FormatCurrency:
		code, symbol := f.currency()
		if decimals < 0 {
			decimals = 2
			if currency, known := dataobject.CurrencyNamed(code); known && code != "" {
				decimals = currency.Decimals
			}
		}
		return dataobject.PlaceSymbol(dataobject.FormatNumber(value, decimals, false, f.Locale), symbol, f.Locale) + unit
	case FormatPercent:
		value *= 100
		if decimals < 0 {
			decimals, trim = 1, true
		}
		unit = "%"
	default:
		if decimals < 0 {
			decimals, trim = 2, true
		}
	}
	// Halves round away from zero, as people round money: 2.5 shows 3.
	return dataobject.FormatNumber(value, decimals, trim, f.Locale) + unit
}

// currency is the currency format's code, when Currency names one, and the symbol it
// shows: the code's, Currency itself when it is a symbol, or £.
func (f CellFormat) currency() (code, symbol string) {
	given := strings.TrimSpace(f.Currency)
	if given == "" {
		return "", "£"
	}
	if currency, known := dataobject.CurrencyNamed(given); known && len(given) == 3 && strings.ToUpper(given) == given {
		return currency.Code, currency.Symbol
	}
	return "", f.Currency
}

// FieldFormats are the formats a data-source's fields take where a view gives them
// none, by their names in a view: money in its currency, £82.60, and, when the data
// file names a locale, every number in its separators, 2,5 in de-DE. Without a locale
// a number that is not money shows as it is stored, as it always has.
func FieldFormats(money map[string]string, numbers []string, locale string) map[string]CellFormat {
	formats := map[string]CellFormat{}
	if locale != "" {
		for _, name := range numbers {
			formats[name] = CellFormat{Format: FormatNumber, Decimals: -1, Locale: locale}
		}
	}
	for name, currency := range money {
		formats[name] = CellFormat{Format: FormatCurrency, Decimals: -1, Currency: currency, Locale: locale}
	}
	if len(formats) == 0 {
		return nil
	}
	return formats
}

// WithDefaults is the view with the formats its fields take where it gives none, as
// FieldFormats makes them. A column's own format wins, but a currency format that
// names no currency takes the field's, and a number format the data file's locale.
func (t TableView) WithDefaults(defaults map[string]CellFormat) TableView {
	t.Formats = WithFieldFormats(t.Formats, defaults)
	return t
}

// WithFieldFormats is formats with defaults where they give none, as WithDefaults
// says.
func WithFieldFormats(formats, defaults map[string]CellFormat) map[string]CellFormat {
	if len(defaults) == 0 {
		return formats
	}
	merged := make(map[string]CellFormat, len(formats)+len(defaults))
	for name, format := range defaults {
		merged[name] = format
	}
	for name, format := range formats {
		if field, ok := defaults[name]; ok && format.IsNumber() {
			if format.Format == FormatCurrency && format.Currency == "" && field.Format == FormatCurrency {
				format.Currency = field.Currency
			}
			if format.Locale == "" {
				format.Locale = field.Locale
			}
		}
		merged[name] = format
	}
	return merged
}

// storedTimes are the ways a date or a date and time is stored.
var storedTimes = []struct {
	layout string
	timed  bool
}{
	{time.RFC3339Nano, true}, {"2006-01-02T15:04:05", true}, {"2006-01-02 15:04:05", true}, {"2006-01-02T15:04", true},
	{"2006-01-02 15:04", true}, {"2006-01-02 15:04:05 -0700 MST", true}, {"2006-01-02", false},
}

func showDate(value, format string, now time.Time) string {
	if format == FormatISO {
		return value
	}
	var when time.Time
	timed, ok := false, false
	for _, stored := range storedTimes {
		if parsed, err := time.Parse(stored.layout, value); err == nil {
			when, timed, ok = parsed, stored.timed, true
			break
		}
	}
	if !ok {
		return value
	}
	// A date stored as midnight in a time is a date.
	timed = timed && (when.Hour() != 0 || when.Minute() != 0 || when.Second() != 0)
	switch format {
	case FormatLong:
		if timed {
			return when.Format("Monday 2 January 2006, 15:04")
		}
		return when.Format("Monday 2 January 2006")
	case FormatTime:
		if timed {
			return when.Format("15:04")
		}
		return when.Format("2 Jan 2006")
	case FormatRelative:
		return relativeDay(when, now)
	}
	if timed {
		return when.Format("2 Jan 2006, 15:04")
	}
	return when.Format("2 Jan 2006")
}

// relativeDay says how far a day is from today, in days, then weeks, then months.
func relativeDay(when, now time.Time) string {
	day := func(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC) }
	days := int(math.Round(day(when).Sub(day(now)).Hours() / 24))
	switch {
	case days == 0:
		return "today"
	case days == 1:
		return "tomorrow"
	case days == -1:
		return "yesterday"
	}
	count, unit := abs(days), "day"
	if count >= 14 && count < 60 {
		count, unit = count/7, "week"
	} else if count >= 60 {
		count, unit = int(math.Round(float64(count)/30.44)), "month"
	}
	if count != 1 {
		unit += "s"
	}
	if days > 0 {
		return fmt.Sprintf("in %d %s", count, unit)
	}
	return fmt.Sprintf("%d %s ago", count, unit)
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// ParseCellFormats reads a table's columnFormats: an object of formats by field, each
// a format's name or an object with format, decimals, currency, prefix and suffix.
func ParseCellFormats(value any) (map[string]CellFormat, error) {
	fields, err := jsonObject(value, "columnFormats", `{"price": "currency"}`)
	if err != nil || fields == nil {
		return nil, err
	}
	formats := map[string]CellFormat{}
	for column, raw := range fields {
		name := fieldOf(column)
		if name == "" {
			return nil, fmt.Errorf("a column format needs a column")
		}
		format := CellFormat{Format: FormatNumber, Decimals: -1}
		switch typed := raw.(type) {
		case string:
			format.Format = strings.TrimSpace(typed)
		case map[string]any:
			for key, field := range typed {
				switch key {
				case "format":
					format.Format, _ = field.(string)
				case "decimals":
					decimals, ok := field.(float64)
					if !ok || decimals != math.Trunc(decimals) || decimals < 0 || decimals > 10 {
						return nil, fmt.Errorf("column %s: decimals is a whole number from 0 to 10", column)
					}
					format.Decimals = int(decimals)
				case "currency":
					format.Currency, _ = field.(string)
				case "locale":
					locale, _ := field.(string)
					tag, known := dataobject.CanonicalLocale(locale)
					if !known {
						return nil, fmt.Errorf("column %s: locale %q is not a locale; give a BCP 47 tag such as de-DE", column, locale)
					}
					format.Locale = tag
				case "prefix":
					format.Prefix, _ = field.(string)
				case "suffix":
					format.Suffix, _ = field.(string)
				default:
					return nil, fmt.Errorf("column %s: a format has format, decimals, currency, locale, prefix and suffix, not %s", column, key)
				}
			}
		default:
			return nil, fmt.Errorf("column %s: a format is a name, such as \"currency\", or an object", column)
		}
		if format.Format == "" {
			format.Format = FormatNumber
		}
		if !slices.Contains(CellFormats, format.Format) {
			return nil, fmt.Errorf("column %s: %q is not a format; a column can be %s", column, format.Format, strings.Join(CellFormats, ", "))
		}
		if format.Currency != "" && format.Format != FormatCurrency {
			return nil, fmt.Errorf("column %s: currency is the symbol of the currency format", column)
		}
		if format.Locale != "" && !format.IsNumber() {
			return nil, fmt.Errorf("column %s: locale writes a number's separators, and %s is a date format", column, format.Format)
		}
		formats[name] = format
	}
	return formats, nil
}
