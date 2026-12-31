package datalogic

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// Rule text is written for the person using the application: a notification's title
// and body, and the message of a refusal. Each ${event.<field>} and
// ${event.before.<field>} in it shows its value as a view shows the field, not as Go
// prints it:
//
//   - money in its currency and the object's locale, as a table shows it: £4.50;
//   - any other number as a Stat shows one, with its thousands grouped and at most
//     two decimals, trailing zeros dropped: 1,234 and 86.67, not 1234 and
//     86.66666666666667, and never 1e+06;
//   - a whole number that names something rather than counts it as it is: the key, a
//     field whose name says it is an ID, a code, a phone number or a number of a
//     document (invoice_number), and a year under 10000;
//   - a yes or no as Yes or No.
//
// What a rule writes to the log, the values it sets and the records it creates read
// the values as they are, so stored data and comparisons never change.

// shown is a rule's text for the person, with ${now...} and ${event...} read into it,
// each value shown as its field's.
func (w *Write) shown(text string, event map[string]any) string {
	return w.interpolate(withNow(text, w.now), event, w.showReference)
}

// showReference is the value an ${event...} reference reads, shown as the field it
// ends at, here or through a reference, shows it. A reference shows the record it
// points at, by what its display names, as a table shows it: a notice says Ada, not
// the key c1, which the values a rule sets and creates keep.
func (w *Write) showReference(token string, value any) string {
	path := strings.Split(strings.TrimSuffix(strings.TrimPrefix(token, "${event."), "}"), ".")
	if len(path) >= 2 && path[0] == "before" {
		path = path[1:]
	}
	at := w.logic
	for i, name := range path {
		field := at.fieldByID(name)
		if field == nil || field.ID != name {
			if i == 0 {
				if field, known := at.object.Field(name); known && len(path) == 1 {
					return ShowValue(*field, value, at.object.Locale) // as it was shown before ids were checked
				}
			}
			return showPlain(value)
		}
		if i == len(path)-1 {
			if field.References != "" && w.related != nil && at.set != nil {
				if target := at.set.logic[field.References]; target != nil && referenceKey(*field, value) != "" {
					if record, found := w.related.Get(target.object.File, referenceKey(*field, value)); found {
						return Text(record[target.object.Shown(field.Display).ID])
					}
				}
			}
			return ShowValue(*field, value, at.object.Locale)
		}
		if field.References == "" || at.set == nil || at.set.logic[field.References] == nil {
			return showPlain(value)
		}
		at = at.set.logic[field.References]
	}
	return showPlain(value)
}

// ShowValue is a field's value as rule text shows it to the person: see shown.
func ShowValue(field dataobject.Field, value any, locale string) string {
	if value == nil {
		return ""
	}
	number, isNumber := value.(float64)
	switch {
	case field.Type == "bool":
		if yes, ok := value.(bool); ok {
			return map[bool]string{true: "Yes", false: "No"}[yes]
		}
	case isNumber && field.Type == dataobject.TypeMoney:
		return viewdoc.CellFormat{Format: viewdoc.FormatCurrency, Decimals: -1, Currency: field.MoneyCurrency().Code, Locale: locale}.Show(numberText(number), timeZero)
	case isNumber && field.IsNumber():
		if number == math.Trunc(number) && namesRatherThanCounts(field, number) {
			return strconv.FormatFloat(number, 'f', -1, 64)
		}
		return viewdoc.CellFormat{Format: viewdoc.FormatNumber, Decimals: -1, Locale: locale}.Show(numberText(number), timeZero)
	}
	return showPlain(value)
}

// showPlain is a value no field says how to show: a number never in an exponent, and
// anything else as it reads.
func showPlain(value any) string {
	switch value := value.(type) {
	case nil:
		return ""
	case float64:
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Sprint(value)
		}
		return dataobject.FormatNumber(value, 2, true, "")
	}
	return fmt.Sprint(value)
}

// namesRatherThanCounts reports whether a whole number of field names something, an
// ID, a year or a code, and so shows as it is, with no thousands grouped.
func namesRatherThanCounts(field dataobject.Field, number float64) bool {
	if field.Key {
		return true
	}
	words := strings.Fields(strings.ToLower(dataobject.Words(field.ID) + " " + dataobject.Words(field.Name)))
	for _, word := range words {
		switch word {
		case "id", "code", "zip", "postcode", "phone", "sku", "number", "pin", "ref":
			return true
		case "year":
			if math.Abs(number) < 10000 {
				return true
			}
		}
	}
	return false
}

func numberText(number float64) string { return strconv.FormatFloat(number, 'f', -1, 64) }

// timeZero is the moment a number's format is shown at, which it does not read.
var timeZero time.Time
