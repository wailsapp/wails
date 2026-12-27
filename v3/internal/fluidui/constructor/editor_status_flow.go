package constructor

import (
	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A field with choices can be a flow that only moves forward, Draft to Sent to Paid:
// one toggle in its settings writes the data file's rules that refuse a step back,
// or takes them away. See datalogic.SetForwardOnly.
func init() {
	registerDataFieldSection(dataFieldSection{
		Name:    "flow",
		Offered: func(object *dataobject.Object, field dataobject.Field) bool { return len(field.Choices) > 1 },
		Widgets: (*Editor).dataFlowWidgets,
	})
}

func (e *Editor) dataFlowWidgets(place dataSectionPlace, y *float64) []*fluidui.Widget {
	field, found := place.Object.Field(place.Field)
	if !found {
		return nil
	}
	p := &dataPage{e: e, parent: place.Parent, width: place.Width, y: *y}
	file, id, name := place.Object.File, field.ID, field.Name
	p.toggle(place.Prefix+":forward", "Only moves forward through its choices", datalogic.IsForwardOnly(place.Object, id), func(on bool) {
		label := "Let " + name + " move back"
		if on {
			label = "Keep " + name + " moving forward"
		}
		e.dataUpdate(file, label, "", func(object *dataobject.Object) error { return datalogic.SetForwardOnly(object, id, on) })
	})
	*y = p.y
	return p.defs
}
