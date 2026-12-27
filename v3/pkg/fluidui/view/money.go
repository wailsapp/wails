package view

import (
	"maps"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A source's money and locale reach what shows its records. A table, a stat and a chart
// bound to its rows compile with viewdoc.FieldFormats, through RenderOptions'
// BoundFormats, as the canvas does, so £82.60 reads the same in Constructor and in the
// application. A form's field bound to a record's money shows it with the currency's
// decimals, 82.60, and reads what is typed in the locale: 82,6 in de-DE, or £82.60.

// bindFormats keeps the formats of a source's fields, and marks the fields of its
// current record that a form shows as money or in a locale.
func (b *Bindings) bindFormats(name string, shape reflect.Type, money map[string]string, locale string) {
	var numbers []string
	if shape != nil && shape.Kind() == reflect.Struct {
		for index := range shape.NumField() {
			field := shape.Field(index)
			if !field.IsExported() {
				continue
			}
			view := viewdoc.FieldName(field.Name)
			if isNumberKind(field.Type.Kind()) {
				numbers = append(numbers, view)
			}
			full := name + ".current." + view
			property, ok := b.properties[full]
			if !ok || !b.fromSources[name+".current"] {
				continue
			}
			property.money, property.locale = money[view], locale
			b.properties[full] = property
		}
	}
	formats := viewdoc.FieldFormats(money, numbers, locale)
	if b.formats == nil {
		b.formats = map[string]map[string]viewdoc.CellFormat{}
	}
	if formats == nil {
		delete(b.formats, name+".rows")
		return
	}
	b.formats[name+".rows"] = formats
}

func isNumberKind(kind reflect.Kind) bool {
	switch kind {
	case reflect.Float32, reflect.Float64, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return true
	}
	return false
}

// boundFormats are the formats of every source's fields, for a view to compile with.
func (b *Bindings) boundFormats() map[string]map[string]viewdoc.CellFormat {
	if b == nil || len(b.formats) == 0 {
		return nil
	}
	return maps.Clone(b.formats)
}

// numberText writes a number as a field shows it, to be typed over: money with its
// currency's decimals, 15.50, and a number with its locale's decimal mark, 15,5 in
// de-DE, with no symbol and no grouping.
func (p boundProperty) numberText(value float64) string {
	text := strconv.FormatFloat(value, 'f', -1, 64)
	if p.money != "" {
		currency, _ := dataobject.CurrencyNamed(p.money)
		text = strconv.FormatFloat(dataobject.RoundMoney(value, currency.Code), 'f', currency.Decimals, 64)
	}
	if numbers := dataobject.LocaleNumbers(p.locale); numbers.Decimal != "." {
		text = strings.Replace(text, ".", numbers.Decimal, 1)
	}
	return text
}

// readNumber reads what is typed into a field bound to a number: with the locale's
// marks, and for money its symbol or code too.
func (p boundProperty) readNumber(typed string) (float64, bool) {
	if p.money == "" && p.locale == "" {
		return parseNumber(typed)
	}
	value, ok := dataobject.ParseNumber(typed, p.locale)
	if !ok || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, false
	}
	return value, true
}
