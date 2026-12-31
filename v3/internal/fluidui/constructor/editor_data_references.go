package constructor

import (
	"errors"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A field can hold a record of another object: an order's customer, a booking's
// member. Its settings say which object, and which of that object's fields shows for
// the record in a table, a list or a form's select. Both are written as wails3 edit
// data set-field --references and --display write them, through the same
// viewgen.FieldSettings.WithReferenceTarget, so the field takes the type of the
// object's key, a display is named by its field's ID, and what that refuses, the Data
// tab refuses with the same words. A field whose name is another object's, such as a
// booking's member, is offered as a reference in one press, as the New object line's
// suggestion would have made it.

func init() {
	registerDataFieldSection(dataFieldSection{
		Name:    "reference",
		Offered: func(object *dataobject.Object, field dataobject.Field) bool { return !field.Key },
		Widgets: (*Editor).dataReferenceWidgets,
	})
}

// dataNoReference is the choice of holding a value of the field's own, not a record:
// no object's file is a lone hyphen.
const dataNoReference = "-"

func (e *Editor) dataReferenceWidgets(place dataSectionPlace, y *float64) []*fluidui.Widget {
	found, ok := place.Object.Field(place.Field)
	if !ok {
		return nil
	}
	p := &dataPage{e: e, parent: place.Parent, width: place.Width, y: *y}
	field, objects := *found, place.Objects
	options := []fluidui.SelectOption{{Value: dataNoReference, Label: "Nothing: a value of its own"}}
	var target *dataobject.Object
	for _, object := range objects {
		options = append(options, fluidui.SelectOption{Value: object.File, Label: object.Name})
		if object.File == field.References {
			target = object
		}
	}
	chosen := field.References
	if chosen == "" {
		chosen = dataNoReference
	} else if target == nil {
		options = append(options, fluidui.SelectOption{Value: chosen, Label: chosen + " (no data file)"})
	}
	p.choose(place.Prefix+":object", "Holds a record of", chosen, options, func(file string) {
		if file == dataNoReference {
			file = ""
		}
		settings := viewgen.FieldSettings{References: &file}
		if file != field.References && field.Display != "" {
			// The old object's field to show is not the new one's.
			none := ""
			settings.Display = &none
		}
		e.dataSetReference(place, field, settings)
	})
	if target != nil {
		shown := target.Shown(field.Display)
		var fields []fluidui.SelectOption
		for _, candidate := range target.Fields {
			if candidate.References == "" {
				fields = append(fields, fluidui.SelectOption{Value: candidate.ID, Label: candidate.Name})
			}
		}
		p.choose(place.Prefix+":display", "Shows", shown.ID, fields, func(id string) {
			e.dataSetReference(place, field, viewgen.FieldSettings{References: &field.References, Display: &id})
		})
		p.text(place.Prefix+":display:note", "A table, a list and a form's select show this for each "+target.Name+".", 10, 15, 400)
	} else if held := viewgen.SuggestedReference(place.Object, field, objects); held != "" {
		name := held
		for _, object := range objects {
			if object.File == held {
				name = object.Name
			}
		}
		offer := p.button(place.Prefix+":suggested", "Make it a reference to "+name, func() {
			e.dataSetReference(place, field, viewgen.FieldSettings{References: &held})
		})
		offer.Accessibility = &fluidui.AccessibilityOptions{Label: ptr("Make " + field.Name + " a reference to " + name)}
	}
	*y = p.y
	return p.defs
}

// dataSetReference writes what a field references and shows, as set-field does: with
// the settings the target gives, and the object's computed values and rules checked
// against the field's new type, so that a total or a rule the change would break is
// refused with nothing written.
func (e *Editor) dataSetReference(place dataSectionPlace, field dataobject.Field, settings viewgen.FieldSettings) {
	label := "Make " + field.Name + " a value of its own"
	switch {
	case *settings.References != field.References && *settings.References != "":
		label = "Make " + field.Name + " a reference to " + *settings.References
	case settings.Display != nil && *settings.Display != "":
		label = "Show " + field.Name + "'s record by " + *settings.Display
	}
	settings, err := settings.WithReferenceTarget(place.Objects)
	if err != nil {
		e.Status = err.Error()
		e.inspectorDirty = true
		return
	}
	id := field.ID
	place.Update(label, func(object *dataobject.Object) error {
		if err := viewgen.ApplyFieldSettings(object, id, settings); err != nil {
			return err
		}
		if err := object.Validate(); err != nil {
			return err
		}
		return dataLogicProblem(object, place.Objects)
	})
}

// dataLogicProblem is what is wrong with object's computed values, rules and
// schedules beside the project's other objects, as wails3 edit data set-field checks
// a change of type, or nil.
func dataLogicProblem(object *dataobject.Object, objects []*dataobject.Object) error {
	if len(object.Computed) == 0 && len(object.Rules) == 0 && len(object.Schedules) == 0 {
		return nil
	}
	all := []*dataobject.Object{object}
	for _, other := range objects {
		if other != nil && other.File != object.File {
			all = append(all, other)
		}
	}
	set, err := datalogic.CompileSet(all)
	if set == nil {
		if err == nil {
			err = errors.New("the data logic could not be read")
		}
		return err
	}
	return set.Problem(object.File)
}
