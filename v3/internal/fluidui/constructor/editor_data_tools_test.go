package constructor

import (
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// The wails_data_* tools and wails3 edit data make these changes with the viewgen
// functions below, through viewgen.UpdateObject, from what an agent gives: a JSON
// number for a sample, a name for a computed value. The same change made in the Data
// tab is the same bytes.
func TestTheDataTabWritesWhatTheDataToolsWrite(t *testing.T) {
	views := viewsProject(t)
	mustChange(t)(viewgen.NewObject(views, "line", []viewgen.FieldSpec{{Name: "Name", Type: "string"}, {Name: "Qty", Type: "float64"}, {Name: "Price", Type: "float64"}, {Name: "Code", Type: "string"}}))
	tools := copyFolder(t, views)
	e := openDataTab(t, filepath.Join(views, "home"+viewdoc.ViewFileSuffix))
	tool := func(what string, change func(*dataobject.Object) error) {
		t.Helper()
		mustChange(t)(viewgen.UpdateObject(tools, "line", change))
		sameFolders(t, what, views, tools)
	}
	text := func(value string) *string { return &value }
	on := true

	pressWidget(t, e, "data:object:line:field:qty")
	commitText(t, e, "data:object:line:field:qty:label", "Quantity")
	tool("a label", func(o *dataobject.Object) error {
		return viewgen.ApplyFieldSettings(o, "qty", viewgen.FieldSettings{Label: text("Quantity")})
	})
	pressWidget(t, e, "data:object:line:field:code")
	chooseOption(t, e, "data:object:line:field:code:type", "int")
	flip(t, e, "data:object:line:field:code:key", true)
	tool("a type and the key", func(o *dataobject.Object) error {
		if err := viewgen.ApplyFieldSettings(o, "Code", viewgen.FieldSettings{Type: text("int")}); err != nil {
			return err
		}
		return viewgen.ApplyFieldSettings(o, "code", viewgen.FieldSettings{Key: true})
	})
	pressWidget(t, e, "data:object:line:field:name")
	flip(t, e, "data:object:line:field:name:required", true)
	tool("required", func(o *dataobject.Object) error {
		return viewgen.ApplyFieldSettings(o, "name", viewgen.FieldSettings{Required: &on})
	})

	commitText(t, e, "data:object:line:computed-new:name", "Total")
	typeText(t, e, "data:object:line:computed-new:expr", "round(qty * price, 2)")
	pressWidget(t, e, "data:object:line:computed-new:add")
	tool("a computed value", func(o *dataobject.Object) error {
		return viewgen.ApplyComputed(o, "Total", "round(qty * price, 2)", nil)
	})
	commitText(t, e, "data:object:line:computed:total:expr", "qty * price")
	tool("a computed value changed", func(o *dataobject.Object) error {
		return viewgen.ApplyComputed(o, "total", "qty * price", nil)
	})

	pressWidget(t, e, "data:object:line:sample-add")
	commitText(t, e, "data:object:line:sample:0:name", "Cable")
	commitText(t, e, "data:object:line:sample:0:qty", "12")
	flip(t, e, "data:object:line:samples-seed", true)
	tool("samples", func(o *dataobject.Object) error {
		return viewgen.ApplySamples(o, []map[string]any{{"Name": "Cable", "qty": float64(12)}}, &on)
	})

	pressWidget(t, e, "data:object:line:computed:total:remove")
	tool("a computed value removed", func(o *dataobject.Object) error {
		return viewgen.ApplyRemoveComputed(o, "Total")
	})
	commitText(t, e, "data:object:line:field:qty:label", "")
	tool("a label taken away", func(o *dataobject.Object) error {
		return viewgen.ApplyFieldSettings(o, "qty", viewgen.FieldSettings{Label: text("")})
	})
	sameAsWriter(t, views, "line")
	checkData(t, views)
}
