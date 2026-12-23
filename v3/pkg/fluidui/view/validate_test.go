package view

import (
	"errors"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func diagnosticsOf(t *testing.T, err error) []Diagnostic {
	t.Helper()
	var failure *ViewError
	if !errors.As(err, &failure) {
		t.Fatalf("err = %v", err)
	}
	return failure.Diagnostics
}

func diagnosticOn(t *testing.T, diagnostics []Diagnostic, node, property string) Diagnostic {
	t.Helper()
	index := slices.IndexFunc(diagnostics, func(d Diagnostic) bool { return d.Node == node && d.Property == property })
	if index < 0 {
		t.Fatalf("nothing on %s %s in %v", node, property, diagnostics)
	}
	return diagnostics[index]
}

// The tester's list: each was silently ignored, and all are reported at once.
func TestEveryMistakeIsReportedTogether(t *testing.T) {
	_, err := load(t, wrap(
		`{"id": "save", "type": "button", "props": {"lable": "Save", "icon": "sparklez"}}`,
		`{"id": "tag", "type": "badge", "props": {"variant": "secundary", "size": "icon"}}`,
		`{"id": "note", "type": "text", "props": {"text": 42}}`,
		`{"id": "box", "type": "column", "style": {"colr": "red"}}`,
		`{"id": "pic", "type": "image", "props": {"src": "gone.png"}}`,
		`{"id": "odd", "type": "buton"}`,
	), nil)
	diagnostics := diagnosticsOf(t, err)
	for _, want := range []struct{ node, property, text string }{
		{"save", "lable", "did you mean label?"},
		{"save", "icon", "sparklez"},
		{"tag", "variant", "did you mean secondary?"},
		{"tag", "size", "sm, md"},
		{"note", "text", "must be text"},
		{"box", "colr", "did you mean color?"},
		{"pic", "src", "gone.png"},
		{"odd", "type", "did you mean button?"},
	} {
		if got := diagnosticOn(t, diagnostics, want.node, want.property); !strings.Contains(got.Message, want.text) {
			t.Errorf("%s %s: %q lacks %q", want.node, want.property, got.Message, want.text)
		}
	}
	if len(diagnostics) != 8 {
		t.Errorf("repeated findings: %v", diagnostics)
	}
}

func TestReferenceTyposSuggestTheNearestName(t *testing.T) {
	for name, test := range map[string]struct{ from, to, node, property, want string }{
		"binding case": {`"profile.name"`, `"Profile.Name"`, "name", "value", "did you mean profile.name?"},
		"action":       {`"profile.save"`, `"profile.sav"`, "save", "click", "did you mean profile.save?"},
		"event":        {`"events": {"click"`, `"events": {"clik"`, "save", "clik", "did you mean click?"},
		"target":       {`"bindings": {"checked"`, `"bindings": {"chcked"`, "news", "chcked", "did you mean checked?"},
	} {
		t.Run(name, func(t *testing.T) {
			source := strings.Replace(validView, test.from, test.to, 1)
			if source == validView {
				t.Fatal("test did not change the document")
			}
			_, err := load(t, source, newFixture().bindings)
			if got := diagnosticOn(t, diagnosticsOf(t, err), test.node, test.property); !strings.Contains(got.Message, test.want) {
				t.Fatalf("%q lacks %q", got.Message, test.want)
			}
		})
	}
}

func TestComponentMisuseIsReportedWithEverythingElse(t *testing.T) {
	files := fstest.MapFS{
		"a.view.json":                         {Data: []byte(wrap(`{"id": "t", "type": "stat-tile", "props": {"captoin": "x"}}`, `{"id": "s", "type": "button", "props": {"lable": "y"}}`))},
		"components/stat-tile.component.json": {Data: []byte(tile)},
	}
	_, err := LoadView(files, "a.view.json", nil)
	diagnostics := diagnosticsOf(t, err)
	if got := diagnosticOn(t, diagnostics, "t", "captoin"); !strings.Contains(got.Message, "did you mean caption?") {
		t.Fatalf("message = %q", got.Message)
	}
	diagnosticOn(t, diagnostics, "s", "lable")
}

func TestInnerValuesAreCheckedWhereAComponentIsUsed(t *testing.T) {
	files := fstest.MapFS{
		"a.view.json": {Data: []byte(wrap(`{"id": "t", "type": "chip", "props": {"tone": "loud"}}`))},
		"components/chip.component.json": {Data: []byte(`{"version": 1, "props": [{"name": "tone"}],
		  "root": {"id": "b", "type": "badge", "props": {"variant": "{tone}"}}}`)},
	}
	_, err := LoadView(files, "a.view.json", nil)
	if got := diagnosticOn(t, diagnosticsOf(t, err), "t", "variant"); !strings.Contains(got.Message, `"loud"`) {
		t.Fatalf("message = %q", got.Message)
	}
}

func TestNotesWarnWithoutStoppingTheView(t *testing.T) {
	view, err := load(t, wrap(`{"id": "send", "type": "button", "props": {"buttonType": "submit"}}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	warnings := view.Warnings()
	if len(warnings) != 1 || !warnings[0].Warning {
		t.Fatalf("warnings = %v", warnings)
	}
	diagnosticOn(t, warnings, "send", "buttonType")
	if !strings.HasPrefix(warnings[0].String(), "warning: ") {
		t.Fatalf("string = %q", warnings[0])
	}
	_, err = load(t, wrap(`{"id": "send", "type": "button", "props": {"buttonType": "submit", "lable": "x"}}`), nil)
	diagnostics := diagnosticsOf(t, err)
	if diagnostics[0].Property != "lable" || !diagnostics[1].Warning {
		t.Fatalf("errors must come first: %v", diagnostics)
	}
}

func TestJSONProblemsGiveLineAndColumn(t *testing.T) {
	for name, test := range map[string]struct{ source, want string }{
		"syntax":     {"{\n  \"version\": 1,\n  }\n", "line 3, column 3"},
		"node field": {strings.Replace(wrap(`{"id": "n", "type": "text", "style": {"opacity": 0.5}}`), `{"id": "n"`, "\n{\"id\": \"n\"", 1), "style"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := load(t, test.source, nil)
			if err == nil || !strings.Contains(err.Error(), test.want) || !strings.Contains(err.Error(), "line ") {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func TestComponentJSONGivesLineAndColumn(t *testing.T) {
	bindings := NewBindings()
	err := bindings.RegisterComponent("tile", []byte("{\n  \"version\": 1,\n  }"))
	if err == nil || !strings.Contains(err.Error(), "line 3, column 3") {
		t.Fatalf("err = %v", err)
	}
}

func TestTemplateViewPasses(t *testing.T) {
	for template, view := range map[string]string{"fluid-views": "preferences.view.json", "views-blank": "home.view.json"} {
		t.Run(template, func(t *testing.T) {
			directory := "../../../internal/templates/" + template + "/views"
			manifest, err := os.ReadFile(directory + "/views.manifest.json")
			if err != nil {
				t.Fatal(err)
			}
			bindings, err := ManifestBindings(manifest)
			if err != nil {
				t.Fatal(err)
			}
			loaded, err := LoadView(os.DirFS(directory), view, bindings)
			if err != nil {
				t.Fatal(err)
			}
			if warnings := loaded.Warnings(); len(warnings) > 0 {
				t.Fatalf("warnings = %v", warnings)
			}
		})
	}
}

// Sample text is for the canvas: a running application shows the property.
func TestTemplateSampleTextNeverReachesTheApplication(t *testing.T) {
	files := os.DirFS("../../../internal/templates/fluid-views/views")
	name := fluidui.NewProperty("")
	bindings := NewBindings()
	Bind(bindings, "preferences.name", name)
	Bind(bindings, "preferences.updates", fluidui.NewProperty(false))
	Bind(bindings, "preferences.appearance", fluidui.NewProperty("system"))
	Bind(bindings, "preferences.status", fluidui.NewProperty("Saved"))
	bindings.Action("preferences.open", func() error { return nil })
	bindings.Action("preferences.save", func() error { return nil })
	view, err := LoadView(files, "preferences.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := view.mount(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(view.dispose)
	if got := view.control("name").Text; got != "" {
		t.Fatalf("input shows the sample: %q", got)
	}
	if view.control("updates").Checked {
		t.Fatal("the checkbox shows the sample")
	}
	if got := view.control("status").Text; got != "Saved" {
		t.Fatalf("status = %q", got)
	}
	if got := name.Get(); got != "" {
		t.Fatalf("the sample became application state: %q", got)
	}
}
