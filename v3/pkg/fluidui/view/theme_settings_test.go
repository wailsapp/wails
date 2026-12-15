package view

import (
	"fmt"
	"image/color"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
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

// paintStyled draws the view as a running application would. It returns what was
// drawn and how to read a pixel relative to a node's corner.
func paintStyled(t *testing.T, family, settings string) (read func(node string, x, y int) color.RGBA, view *View) {
	t.Helper()
	files := fstest.MapFS{"a.view.json": {Data: fmt.Appendf(nil, styledView, family, settings)}}
	view, err := LoadView(files, "a.view.json", NewBindings())
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	bounds := layOut(t, native)
	renderer, err := fluidui.NewRenderer(int(bounds.W), int(bounds.H), 1, native.Theme)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { renderer.Close() })
	native.UI.Draw(renderer)
	picture := renderer.Image()
	return func(node string, x, y int) color.RGBA {
		t.Helper()
		box, ok := native.UI.Bounds(view.control(node).ID)
		if !ok {
			t.Fatalf("%s has no bounds", node)
		}
		return picture.RGBAAt(int(box.X)+x, int(box.Y)+y)
	}, view
}

func TestThemeSettingsReachThePixelsInEveryFamily(t *testing.T) {
	for _, family := range []string{skins.Borealis, skins.Australis} {
		t.Run(family, func(t *testing.T) {
			plain, _ := paintStyled(t, family, "")
			coloured, view := paintStyled(t, family, `, "primary": "#e01b24"`)
			if got := view.family.Light.Primary; got != (color.NRGBA{0xe0, 0x1b, 0x24, 0xff}) {
				t.Fatalf("primary resolved to %v", got)
			}
			if got := view.family.Dark.Primary; got != view.family.Light.Primary {
				t.Fatalf("dark primary = %v", got)
			}
			if plain("save", 8, 16) == coloured("save", 8, 16) {
				t.Fatalf("primary changed no pixels: %v", plain("save", 8, 16))
			}
			if got := coloured("save", 8, 16); got.R < 0xc0 || got.G > 0x60 {
				t.Fatalf("a filled button drew %v, not the primary colour", got)
			}

			square, _ := paintStyled(t, family, `, "radius": 0`)
			round, _ := paintStyled(t, family, `, "radius": 24`)
			for _, node := range []string{"save", "name"} {
				different := false
				for x := range 10 {
					for y := range 10 {
						different = different || square(node, x, y) != round(node, x, y)
					}
				}
				if !different {
					t.Errorf("%s: radius changed no corner pixels", node)
				}
			}
		})
	}
}

// The field used to be saved as accent, which nothing read.
func TestAnOlderViewsAccentIsItsPrimary(t *testing.T) {
	_, view := paintStyled(t, skins.Australis, `, "accent": "#e01b24"`)
	if got := view.family.Light.Primary; got != (color.NRGBA{0xe0, 0x1b, 0x24, 0xff}) {
		t.Fatalf("primary = %v", got)
	}
}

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
