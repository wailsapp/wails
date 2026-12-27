package constructor

import (
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Beside what a new record starts with (editor_rules_fill.go), a menu offers the
// values a field can start as without typing them: now or today for a time or text
// field, each of a field's choices, and yes or no. Choosing one writes it as the
// typed default is written, through viewgen.ApplyFieldSettings.

// dataDefaultOptions are what a field can start as, chosen rather than typed.
func dataDefaultOptions(field dataobject.Field) []fluidui.SelectOption {
	var options []fluidui.SelectOption
	if field.Type == "time" || field.IsText() {
		options = append(options,
			fluidui.SelectOption{Value: dataobject.DefaultNow, Label: "Now", Detail: "when the record is made", Group: "When it is made"},
			fluidui.SelectOption{Value: dataobject.DefaultToday, Label: "Today", Detail: "the day it is made", Group: "When it is made"})
	}
	if field.IsText() {
		for _, choice := range field.Choices {
			// A default of now or today, in any case, is the moment: a choice spelt so
			// is already offered as it, and a menu's values must differ.
			if strings.EqualFold(choice, dataobject.DefaultNow) || strings.EqualFold(choice, dataobject.DefaultToday) || choice == "" {
				continue
			}
			options = append(options, fluidui.SelectOption{Value: choice, Label: choice, Group: "One of its choices"})
		}
	}
	if field.Type == "bool" {
		options = append(options, fluidui.SelectOption{Value: "true", Label: "Yes"}, fluidui.SelectOption{Value: "false", Label: "No"})
	}
	return options
}

// defaultOf is the menu, for the field whose fill section place is.
func (p *dataPage) defaultOf(place dataSectionPlace, field dataobject.Field) {
	options := dataDefaultOptions(field)
	if len(options) == 0 {
		return
	}
	e, file, id, name := p.e, place.Object.File, field.ID, field.Name
	choice := ""
	for _, option := range options {
		if option.Value == field.Default {
			choice = option.Value
		}
	}
	menu := p.choose(place.Prefix+":default-of", "Choose what a new record starts with", choice, options, func(value string) {
		e.dataUpdate(file, "Change what "+name+" starts with", "", func(object *dataobject.Object) error {
			return viewgen.ApplyFieldSettings(object, id, viewgen.FieldSettings{Default: &value})
		})
	})
	menu.Placeholder = "Choose one"
	menu.FilterMenu = len(options) > 8
}
