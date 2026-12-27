package datasource_test

import (
	"context"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

// Pressing a switch's label toggles it, as pressing a checkbox's does, in the app
// and in Preview, which run the same compiled view: what binds checked hears it.
func TestPressingASwitchsLabelTogglesIt(t *testing.T) {
	files := fstest.MapFS{"app.view.json": {Data: []byte(`{"version": 1, "requires": ["wails.native-views/1"], "windows": [{"id": "main", "width": 600, "height": 560,
	  "root": {"id": "root", "type": "page", "children": [
	    {"id": "notify", "type": "switch", "props": {"label": "Email me"}, "bindings": {"checked": {"source": "notify", "mode": "twoWay"}}},
	    {"id": "terms", "type": "checkbox", "props": {"label": "I agree"}, "bindings": {"checked": {"source": "terms", "mode": "twoWay"}}}
	  ]}}]}`)}}
	b := view.NewBindings()
	notify, terms := fluidui.NewProperty(false), fluidui.NewProperty(false)
	view.Bind(b, "notify", notify)
	view.Bind(b, "terms", terms)
	v, err := view.LoadView(files, "app.view.json", b)
	must(t, err)
	w := show(t, v)
	w.settle()
	for _, c := range []struct {
		id    string
		bound *fluidui.Property[bool]
	}{{"notify", notify}, {"terms", terms}} {
		label := viewdoc.WidgetID(c.id) + "::label"
		if _, found := w.host.Lookup(label); !found {
			t.Fatalf("%s has no label", c.id)
		}
		must(t, w.app.Press(context.Background(), label))
		w.settle()
		if control, _ := w.host.Lookup(control(c.id)); control == nil || !control.Checked || !c.bound.Get() {
			t.Fatalf("pressing %s's label left it off", c.id)
		}
		must(t, w.app.Press(context.Background(), label))
		w.settle()
		if c.bound.Get() {
			t.Fatalf("pressing %s's label again left it on", c.id)
		}
	}
}
