package view

import (
	"fmt"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

const styledView = `{
  "version": 1, "requires": ["wails.native-views/1"], "name": "Styled",
  "theme": {"family": %q, "mode": "light"%s},
  "windows": [{"id": "main", "name": "Styled", "title": "Styled", "width": 320, "height": 240,
    "root": {"id": "page", "type": "page", "props": {"padding": "32px"}, "children": [
      {"id": "save", "type": "button", "props": {"label": "Save"}},
      {"id": "name", "type": "input"}
    ]}}]}`

func TestThemeSettingsLastThroughSetFamilyAndReload(t *testing.T) {
	dir, bindings, _ := liveProject(t)
	write(t, dir+"/main.view.json", fmt.Sprintf(`{
	  "version": 1, "requires": ["wails.native-views/1"], "name": "Live",
	  "theme": {"family": "borealis", "mode": "light", "primary": "#e01b24", "radius": 20},
	  "windows": [{"id": "main", "name": "Live", "title": "Live", "width": 320, "height": 240,
	    "root": {"id": "page", "type": "page", "children": [{"id": "title", "type": "heading", "props": {"text": %q}}]}}]}`, "First"))
	view, err := LoadView(fstest.MapFS{}, "main.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	if err := view.SetFamily(skins.Australis); err != nil {
		t.Fatal(err)
	}
	australis, _ := skins.Lookup(skins.Australis)
	waitFor(t, native, func() bool { return native.Theme.Background == australis.Light.Background })
	if native.Theme.Primary.R != 0xe0 || native.Theme.Radius != 20 {
		t.Fatalf("settings were lost: primary %v, radius %v", native.Theme.Primary, native.Theme.Radius)
	}
}

func TestABadThemeSettingIsReported(t *testing.T) {
	files := fstest.MapFS{"a.view.json": {Data: fmt.Appendf(nil, styledView, skins.Borealis, `, "primary": "not a colour"`)}}
	if _, err := LoadView(files, "a.view.json", NewBindings()); err == nil {
		t.Fatal("the view loaded")
	}
}

// Preview and runtime must not disagree about what a view looks like.
func TestConstructorResolvesTheSameTheme(t *testing.T) {
	files := fstest.MapFS{"a.view.json": {Data: fmt.Appendf(nil, styledView, skins.Australis, `, "primary": "#e01b24", "radius": 3`)}}
	view, err := LoadView(files, "a.view.json", NewBindings())
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	write(t, directory+"/a.view.json", string(files["a.view.json"].Data))
	document, err := constructor.Load(directory + "/a.view.json")
	if err != nil {
		t.Fatal(err)
	}
	style, _, err := constructor.ProjectStyle(document.Project, directory)
	if err != nil {
		t.Fatal(err)
	}
	if style.Light != view.family.Light || style.Dark != view.family.Dark {
		t.Fatal("Constructor and the running application resolved different themes")
	}
}
