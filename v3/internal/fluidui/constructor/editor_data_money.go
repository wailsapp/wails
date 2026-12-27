package constructor

import (
	"slices"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A money field has a currency, and an object a locale its numbers are written in.
// The source Constructor kept one currency for a project and asked for it once; here
// a money field takes the currency the project's money is already in when it becomes
// money, and its own setting changes it. Both are written as wails3 edit data
// set-field writes them, through viewgen, and the canvas, Preview and the application
// show the field as money in its currency from then on.

func init() {
	registerDataFieldSection(dataFieldSection{
		Name: "currency",
		Offered: func(object *dataobject.Object, field dataobject.Field) bool {
			return field.Type == dataobject.TypeMoney
		},
		Widgets: (*Editor).dataCurrencyWidgets,
	})
	registerDataObjectSection(dataObjectSection{
		Name:    "locale",
		Offered: func(object *dataobject.Object) bool { return object.Fields != nil },
		Widgets: (*Editor).dataLocaleWidgets,
	})
}

// currencyOptions are the currencies a money field may be in, each by its code, its
// symbol and its name: GBP £ Pound sterling.
func currencyOptions() []fluidui.SelectOption {
	options := make([]fluidui.SelectOption, len(dataobject.Currencies))
	for i, currency := range dataobject.Currencies {
		options[i] = fluidui.SelectOption{Value: currency.Code, Label: currency.Code + " " + currency.Symbol + " " + currency.Name}
	}
	return options
}

func (e *Editor) dataCurrencyWidgets(place dataSectionPlace, y *float64) []*fluidui.Widget {
	field, found := place.Object.Field(place.Field)
	if !found {
		return nil
	}
	p := &dataPage{e: e, parent: place.Parent, width: place.Width, y: *y}
	id, name := field.ID, field.Name
	p.choose(place.Prefix+":code", "Currency", field.MoneyCurrency().Code, currencyOptions(), func(code string) {
		place.Update("Show "+name+" in "+code, func(object *dataobject.Object) error {
			return viewgen.ApplyFieldSettings(object, id, viewgen.FieldSettings{Currency: &code})
		})
	})
	*y = p.y
	return p.defs
}

// englishNumbers is the choice of no locale, which writes numbers as English does. A
// select's choices are never empty.
const englishNumbers = "english"

// localeOptions are the locales an object's numbers may be written in: English's
// separators, as an object with none has, and those of the locales that differ.
func localeOptions() []fluidui.SelectOption {
	options := []fluidui.SelectOption{{Value: englishNumbers, Label: "English: 1,234.50"}}
	for _, tag := range dataobject.NumberLocaleTags() {
		options = append(options, fluidui.SelectOption{Value: tag, Label: tag + ": " + dataobject.FormatNumber(1234.5, 2, false, tag)})
	}
	return options
}

func (e *Editor) dataLocaleWidgets(place dataSectionPlace, y *float64) []*fluidui.Widget {
	p := &dataPage{e: e, parent: place.Parent, width: place.Width, y: *y}
	options, chosen := localeOptions(), place.Object.Locale
	if chosen == "" {
		chosen = englishNumbers
	} else if !slices.ContainsFunc(options, func(o fluidui.SelectOption) bool { return o.Value == chosen }) {
		options = append(options, fluidui.SelectOption{Value: chosen, Label: chosen + ": " + dataobject.FormatNumber(1234.5, 2, false, chosen)})
	}
	p.choose(place.Prefix+":tag", "Numbers are written in", chosen, options, func(tag string) {
		label := "Write " + place.Object.Name + "'s numbers in " + tag
		if tag == englishNumbers {
			tag, label = "", "Write "+place.Object.Name+"'s numbers in English"
		}
		place.Update(label, func(object *dataobject.Object) error {
			return viewgen.ApplyObjectLocale(object, tag)
		})
	})
	*y = p.y
	return p.defs
}
