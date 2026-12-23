package constructor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

const brandTheme = `{
  "extends": "australis",
  "tokens": { "primary": "#0f766e", "ring": "{primary}", "radius": "14px" },
  "dark": { "primary": "#5eead4" },
  "metrics": { "buttonHeight": 40 }
}
`

func themedFixture(t *testing.T) (*Editor, string) {
	t.Helper()
	e, _, _ := quickFixture(t)
	path := filepath.Join(filepath.Dir(e.Path), skins.ThemesDir, "brand"+skins.ThemeExtension)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(brandTheme), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := e.Document.UpdateSettings("Set look", func(s *viewdoc.ProjectSettings) { s.Theme.Family = "brand" }); err != nil {
		t.Fatal(err)
	}
	if _, err := e.reloadStyle(); err != nil {
		t.Fatal(err)
	}
	e.inspectorTab = "Project"
	e.inspectorDirty = true
	e.Tick()
	return e, path
}

func TestAProjectThemeIsEditedInTheProjectTab(t *testing.T) {
	e, path := themedFixture(t)
	if _, ok := e.UI.Lookup("settings:primary"); ok {
		t.Fatal("the view's own primary still shows, over the file")
	}
	for _, id := range []string{"theme:primary", "theme:background", "theme:radius"} {
		if _, ok := e.UI.Lookup(id); !ok {
			t.Fatalf("no %s", id)
		}
	}
	if got, _ := e.UI.Lookup("theme:radius"); got.Text != "14" {
		t.Fatalf("radius %q", got.Text)
	}
	if !e.UI.FocusWidget("theme:radius") {
		t.Fatal("the field cannot take focus")
	}
	e.UI.KeyDownWithModifiers(fluidui.KeyA, fluidui.Modifiers{Meta: true})
	e.UI.TextInput("20")
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if got := e.style.Light.Radius; got != 20 {
		t.Fatalf("the canvas has radius %v; status %q", got, e.Status)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"radius": "20px"`, `"extends": "australis"`, `"buttonHeight": 40`, `"ring": "{primary}"`, `"primary": "#5eead4"`} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("%s lost %s", data, want)
		}
	}
}

func TestAThemeTokenGoesWhereTheCanvasShowsIt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x"+skins.ThemeExtension)
	if err := os.WriteFile(path, []byte(brandTheme), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeThemeToken(path, "dark", "background", "#101010"); err != nil {
		t.Fatal(err)
	}
	if readThemeToken(path, "dark", "background") != "#101010" || readThemeToken(path, "tokens", "background") != "" {
		t.Fatal("the dark value reached the light one")
	}
	if readThemeToken(path, "dark", "radius") != "14px" {
		t.Fatal("a dark section falls back on tokens")
	}
	data, _ := os.ReadFile(path)
	if _, err := skins.ParseTheme("x", data); err != nil {
		t.Fatalf("what was written does not parse: %v\n%s", err, data)
	}
}

func TestABuiltInLookKeepsTheViewsOwnFields(t *testing.T) {
	e, _, _ := quickFixture(t)
	e.inspectorTab = "Project"
	e.inspectorDirty = true
	e.Tick()
	if _, ok := e.UI.Lookup("settings:radius"); !ok {
		t.Fatal("no corner radius")
	}
	if _, ok := e.UI.Lookup("theme:radius"); ok {
		t.Fatal("a built-in look has no file to edit")
	}
}
