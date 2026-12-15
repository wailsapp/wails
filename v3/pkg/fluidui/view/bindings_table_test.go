package view

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// constructor.BindingTargets is the one table of what can bind. Whatever it offers
// must connect in a running view, so the toolkit's own view of which kinds it can
// bind cannot drift from it: this follows the table, so a target added later is
// covered. Each node is bound both ways where the table allows it.
func TestEveryBindingTargetConnects(t *testing.T) {
	for _, target := range viewdoc.BindingTargets() {
		for _, typeName := range target.Types {
			t.Run(target.Name+"/"+target.Kind+"/"+typeName, func(t *testing.T) {
				mode := viewdoc.BindingOneWay
				if target.TwoWay {
					mode = viewdoc.BindingTwoWay
				}
				bindings := NewBindings()
				switch target.Kind {
				case viewdoc.KindString:
					Bind(bindings, "t.value", fluidui.NewProperty(""))
				case viewdoc.KindBool:
					Bind(bindings, "t.value", fluidui.NewProperty(false))
				case viewdoc.KindNumber:
					Bind(bindings, "t.value", fluidui.NewProperty(0.0))
				case viewdoc.KindList:
					Bind(bindings, "t.value", fluidui.NewProperty([]string{"a"}))
				case viewdoc.KindRows, viewdoc.KindRow:
					t.Skip("TestAListShowsItsRowsThroughTheTemplate binds these: they need a row template")
				}
				view, err := LoadView(boundLibraryView(t, typeName, target.Name, mode), "a.view.json", bindings)
				if err != nil {
					t.Fatal(err)
				}
				var failures []error
				view.onError = func(err error) { failures = append(failures, err) }
				native := mountedView(t, view)
				native.Update()
				if len(failures) != 0 {
					t.Fatal(failures)
				}
			})
		}
	}
}

// boundLibraryView saves one component as the Library makes it, with one binding.
func boundLibraryView(t *testing.T, typeName, target, mode string) fstest.MapFS {
	t.Helper()
	root, err := viewdoc.NewNode("page", "root")
	if err != nil {
		t.Fatal(err)
	}
	root.Children = nil
	project := &viewdoc.Project{Version: viewdoc.SchemaVersion, Name: "Fixture", Windows: []*viewdoc.Window{{ID: "main", Name: "Main", Title: "Main", Width: 900, Height: 700, Root: root}}}
	project.Extra = map[string]json.RawMessage{"theme": json.RawMessage(`{"family": "borealis", "mode": "light"}`)}
	doc, err := constructor.NewDocument(project)
	if err != nil {
		t.Fatal(err)
	}
	id, err := doc.Add("root", -1, typeName)
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.SetBinding(id, target, "t.value", mode); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "a.view.json")
	if err := doc.Save(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return fstest.MapFS{"a.view.json": {Data: data}}
}
