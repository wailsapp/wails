package constructor

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A field can fill itself: a new record's default (now, today, or a constant such as 0
// or Open), and, for a time or text field, now on every update. The original's
// Database page set these on a column; here they are a field's settings in
// the Data tab, written through viewgen.ApplyFieldSettings as wails3 edit data
// set-field writes them, and the app fills them before a data rule runs.

func init() {
	registerDataFieldSection(dataFieldSection{
		Name:    "fill",
		Offered: func(object *dataobject.Object, field dataobject.Field) bool { return !field.Key },
		Widgets: (*Editor).dataFillWidgets,
	})
}

func (e *Editor) dataFillWidgets(place dataSectionPlace, y *float64) []*fluidui.Widget {
	field, found := place.Object.Field(place.Field)
	if !found {
		return nil
	}
	p := &dataPage{e: e, parent: place.Parent, width: place.Width, y: *y}
	file, id, name := place.Object.File, field.ID, field.Name
	settings := func(change func(*viewgen.FieldSettings)) func(*dataobject.Object) error {
		return func(object *dataobject.Object) error {
			var s viewgen.FieldSettings
			change(&s)
			return viewgen.ApplyFieldSettings(object, id, s)
		}
	}
	placeholder := "now, today, 0 or Open"
	if field.Type == "time" {
		placeholder = "now, today, or another date + 14d"
	}
	p.input(place.Prefix+":default", "A new record starts with", field.Default, placeholder, nil, func(text string) {
		text = strings.TrimSpace(text)
		e.dataUpdate(file, "Change what "+name+" starts with", place.Prefix+":default", settings(func(s *viewgen.FieldSettings) { s.Default = &text }))
	})
	// A date with no default can follow another of the object's in one click: Due
	// 14 days after Out on, which the person can then change to the days they mean.
	if field.Type == "time" && field.Default == "" {
		for _, other := range place.Object.Fields {
			if other.ID == id || other.Type != "time" {
				continue
			}
			follow := dataobject.FollowDefault(other.ID, 14)
			p.button(place.Prefix+":follow:"+other.ID, fmt.Sprintf("%s 14 days after %s", field.Title(), other.Title()), func() {
				e.dataUpdate(file, "Make "+name+" follow "+other.Name, place.Prefix+":default", settings(func(s *viewgen.FieldSettings) { s.Default = &follow }))
			})
		}
	}
	p.defaultOf(place, *field) // editor_data_defaults.go
	if field.Type == "time" || field.IsText() {
		p.toggle(place.Prefix+":on-update", "Set to now on every change", field.OnUpdate == dataobject.OnUpdateNow, func(on bool) {
			value := ""
			if on {
				value = dataobject.OnUpdateNow
			}
			e.dataUpdate(file, "Change when "+name+" is set", "", settings(func(s *viewgen.FieldSettings) { s.OnUpdate = &value }))
		})
	}
	*y = p.y
	return p.defs
}
