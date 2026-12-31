package datalogic

import (
	"io/fs"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// Money and times of day are written one way, whoever writes them: an amount rounded
// to its currency's minor unit, so 82.604 is stored as 82.6, and a time of day as
// HH:MM, so 9.30 pm is stored as 21:30. A data-source's Save, Preview's sandbox and a
// seeded sample all go through Normalised before the checks, and the checks refuse a
// time of day that is still not one.

// Normalised are the values a record's money and times of day are written as, by
// field ID: only those that change. A value that cannot be read is left as it is, for
// Check to refuse.
func (l *Logic) Normalised(record any) map[string]any {
	values := Values(record)
	changed := map[string]any{}
	for _, field := range l.object.Fields {
		switch field.Type {
		case dataobject.TypeMoney:
			if amount, ok := values[field.ID].(float64); ok {
				if rounded := dataobject.RoundMoney(amount, field.Currency); rounded != amount {
					changed[field.ID] = rounded
				}
			}
		case dataobject.TypeTimeOfDay:
			if text, ok := values[field.ID].(string); ok && text != "" {
				if clock, ok := dataobject.ParseTimeOfDay(text); ok && clock != text {
					changed[field.ID] = clock
				}
			}
		}
	}
	return changed
}

// Money is what a view shows as money, by its name in a view, and the currency each
// is in: every money field, and every computed value whose value is money in one
// currency and divides by nothing, as a total of prices does. Money read through a
// reference, or added up from another object's records, is money too: an order's
// sum(lines.amount) is in the lines' currency. A computed value that divides, as an
// average or a ratio does, is a number unless a view gives it a format, and so is a
// count, a comparison or pounds and euros together.
func (l *Logic) Money() map[string]string {
	money := map[string]string{}
	for _, field := range l.object.Fields {
		if field.Type == dataobject.TypeMoney {
			money[dataobject.ViewName(field.Name)] = field.MoneyCurrency().Code
		}
	}
	for i := range l.computed {
		if currency := l.computedCurrency(&l.computed[i], 0, map[*computed]bool{}); currency != "" {
			money[l.computed[i].view] = currency
		}
	}
	if len(money) == 0 {
		return nil
	}
	return money
}

// computedCurrency is the currency a computed value's money is in, or "" when it is
// not money. finding holds the values whose currencies are being found: one read again
// while its own is, as an order's amount that totals sum(lines.qty * amount) reads the
// lines' amount by its name, is no money, so that finding it ends.
func (l *Logic) computedCurrency(value *computed, depth int, finding map[*computed]bool) string {
	if depth > maxDepth || value.expr.Divides() || finding[value] {
		return ""
	}
	finding[value] = true
	defer delete(finding, value)
	unit, ok := value.expr.Unit(func(path []string) string {
		if currency := l.currencyOf(path, depth, finding); currency != "" {
			return "currency:" + currency
		}
		return ""
	})
	currency, isMoney := strings.CutPrefix(unit, "currency:")
	if !ok || !isMoney {
		return ""
	}
	return currency
}

// currencyOf is the currency of the money a name reads, or "": a money field of the
// record, a computed value that is money, or either of these through a reference or in
// the records of another object that a total adds up.
func (l *Logic) currencyOf(path []string, depth int, finding map[*computed]bool) string {
	path = own(path)
	if depth > maxDepth || len(path) == 0 {
		return ""
	}
	if len(path) == 1 {
		if field := l.fieldByID(path[0]); field != nil {
			if field.Type == dataobject.TypeMoney {
				return field.MoneyCurrency().Code
			}
			return ""
		}
		if value, _ := l.computedByID(path[0]); value != nil {
			return l.computedCurrency(value, depth, finding)
		}
		return ""
	}
	if field := l.fieldByID(path[0]); field != nil {
		if target := l.set.Logic(field.References); target != nil {
			return target.currencyOf(path[1:], depth+1, finding)
		}
		return ""
	}
	if child, _, ok := l.child(path[0], ""); ok {
		return child.currencyOf(path[1:], depth+1, finding)
	}
	return ""
}

// Locale is the locale the object's numbers and money are written in, or "" for
// English.
func (l *Logic) Locale() string { return l.object.Locale }

// Formats are the formats a view bound to the object's rows shows its fields in where
// it gives none, by their names in a view: see viewdoc.FieldFormats.
func (l *Logic) Formats() map[string]viewdoc.CellFormat {
	var numbers []string
	for _, field := range l.object.Fields {
		if field.IsNumber() {
			numbers = append(numbers, dataobject.ViewName(field.Name))
		}
	}
	return viewdoc.FieldFormats(l.Money(), numbers, l.Locale())
}

// PreviewFormats are the formats of the fields of a view's data-sources, by the name
// their rows are bound by (products.rows), which the canvas compiles with as a running
// application does.
func PreviewFormats(files fs.FS, folder string, root *viewdoc.Node) map[string]map[string]viewdoc.CellFormat {
	formats := map[string]map[string]viewdoc.CellFormat{}
	previewSources(files, folder, root, func(name string, logic *Logic, _ viewdoc.Props) {
		if shown := logic.Formats(); shown != nil {
			formats[name+".rows"] = shown
		}
	})
	return formats
}

// ViewFormats are the formats of the fields of a view's data-sources that memory
// holds, as PreviewFormats gives them for the samples.
func (m *Memory) ViewFormats(root *viewdoc.Node) map[string]map[string]viewdoc.CellFormat {
	formats := map[string]map[string]viewdoc.CellFormat{}
	for _, source := range m.Sources(root) {
		if shown := m.objects[source.Object].logic.Formats(); shown != nil {
			formats[source.Name+".rows"] = shown
		}
	}
	return formats
}
