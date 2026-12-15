package view

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func backgroundView(style string) string {
	return `{
  "version": 1, "requires": ["wails.native-views/1"], "name": "Paper",
  "theme": {"family": "australis", "mode": "light"},
  "windows": [{"id": "main", "name": "Paper", "title": "Paper", "width": 320, "height": 240,
    "root": {"id": "page", "type": "page", "children": [
      {"id": "panel", "type": "column", "style": ` + style + `}
    ]}}]}`
}

func pngOf(t *testing.T, side int, c color.NRGBA) []byte {
	t.Helper()
	pixels := image.NewNRGBA(image.Rect(0, 0, side, side))
	for i := 0; i < len(pixels.Pix); i += 4 {
		pixels.Pix[i], pixels.Pix[i+1], pixels.Pix[i+2], pixels.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	var out bytes.Buffer
	if err := png.Encode(&out, pixels); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func panelFill(t *testing.T, native interface {
	Lookup(string) (*fluidui.Widget, bool)
}) fluidui.Paint {
	t.Helper()
	w, ok := native.Lookup(viewdoc.WidgetID("panel"))
	if !ok || w.Surface == nil {
		t.Fatalf("panel has no surface: %+v", w)
	}
	return w.Surface.Fill
}

func TestBackgroundImageComesFromTheViewsFiles(t *testing.T) {
	for name, files := range map[string]fstest.MapFS{
		"beside the view":      {"paper.png": {Data: pngOf(t, 8, color.NRGBA{R: 255, A: 255})}},
		"in the assets folder": {"assets/paper.png": {Data: pngOf(t, 8, color.NRGBA{R: 255, A: 255})}},
	} {
		t.Run(name, func(t *testing.T) {
			source := "paper.png"
			if name != "beside the view" {
				source = "assets/paper.png"
			}
			files["main.view.json"] = &fstest.MapFile{Data: []byte(backgroundView(`{"background": "#102030 url(` + source + `)", "background-size": "cover", "background-repeat": "no-repeat"}`))}
			loaded, err := LoadView(files, "main.view.json", NewBindings())
			if err != nil {
				t.Fatal(err)
			}
			native := mountedView(t, loaded)
			fill := panelFill(t, native.UI)
			if fill.Image == nil || fill.Image.Fit != fluidui.ImageCover || fill.Image.Repeat != fluidui.NoRepeat || fill.Color.R != 0x10 {
				t.Fatalf("%+v", fill)
			}
			if width, _ := fill.Image.Bitmap.Size(); width != 8 {
				t.Fatalf("bitmap width %d", width)
			}
		})
	}
}

// A missing background reads as a missing image component does, on its own property.
func TestMissingBackgroundIsReportedLikeAMissingImage(t *testing.T) {
	image := `{
  "version": 1, "requires": ["wails.native-views/1"], "name": "Paper",
  "theme": {"family": "australis", "mode": "light"},
  "windows": [{"id": "main", "name": "Paper", "title": "Paper", "width": 320, "height": 240,
    "root": {"id": "page", "type": "page", "children": [
      {"id": "panel", "type": "image", "props": {"src": "gone.png", "alt": "x"}}
    ]}}]}`
	diagnostics := func(source string) ([]Diagnostic, error) {
		loaded, err := LoadView(fstest.MapFS{"main.view.json": {Data: []byte(source)}}, "main.view.json", NewBindings())
		if err != nil {
			refused, ok := err.(*ViewError)
			if !ok {
				t.Fatal(err)
			}
			return refused.Diagnostics, err
		}
		return loaded.Warnings(), nil
	}
	want, wantErr := diagnostics(image)
	got, gotErr := diagnostics(backgroundView(`{"background": "url(gone.png)"}`))
	if (wantErr == nil) != (gotErr == nil) {
		t.Fatalf("an image gives %v and a background gives %v", wantErr, gotErr)
	}
	if len(want) != 1 || len(got) != 1 {
		t.Fatalf("image %+v, background %+v", want, got)
	}
	if got[0].Property != "background" || got[0].Node != "panel" || got[0].Warning != want[0].Warning {
		t.Fatalf("image %+v, background %+v", want[0], got[0])
	}
	if !strings.HasPrefix(got[0].Message, "Image could not be loaded: gone.png") || got[0].Message != want[0].Message {
		t.Fatalf("image %q, background %q", want[0].Message, got[0].Message)
	}
}

func TestLiveViewFollowsABackgroundImage(t *testing.T) {
	dir, bindings, _ := liveProject(t)
	write(t, filepath.Join(dir, "main.view.json"), backgroundView(`{"background": "url(paper.png)"}`))
	write(t, filepath.Join(dir, "paper.png"), string(pngOf(t, 8, color.NRGBA{R: 255, A: 255})))
	loaded, err := LoadView(nil, "main.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, loaded)
	if width, _ := panelFill(t, native.UI).Image.Bitmap.Size(); width != 8 {
		t.Fatalf("first image width %d", width)
	}
	write(t, filepath.Join(dir, "paper.png"), string(pngOf(t, 16, color.NRGBA{B: 255, A: 255})))
	waitFor(t, native, func() bool {
		width, _ := panelFill(t, native.UI).Image.Bitmap.Size()
		return width == 16
	})
}

func TestLiveViewFollowsAnImageComponent(t *testing.T) {
	dir, bindings, _ := liveProject(t)
	write(t, filepath.Join(dir, "main.view.json"), strings.Replace(backgroundView(`{}`), `"type": "column", "style": {}`, `"type": "image", "props": {"src": "paper.png", "alt": "Paper"}`, 1))
	write(t, filepath.Join(dir, "paper.png"), string(pngOf(t, 8, color.NRGBA{R: 255, A: 255})))
	loaded, err := LoadView(nil, "main.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, loaded)
	shown := func() int {
		w, ok := native.UI.Lookup(viewdoc.WidgetID("panel"))
		if !ok {
			return 0
		}
		width, _ := w.Image.Size()
		return width
	}
	if shown() != 8 {
		t.Fatalf("first image width %d", shown())
	}
	write(t, filepath.Join(dir, "paper.png"), string(pngOf(t, 16, color.NRGBA{B: 255, A: 255})))
	waitFor(t, native, func() bool { return shown() == 16 })
}

func TestAWindowsThemeReachesANodesOwnPalette(t *testing.T) {
	files := fstest.MapFS{"main.view.json": {Data: []byte(backgroundView(`{"background": "var(--w-accent)", "color": "#ff0000"}`))}}
	loaded, err := LoadView(files, "main.view.json", NewBindings())
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, loaded)
	dark := fluidui.NeutralDark()
	native.OnThemeFrame(dark)
	w, _ := native.UI.Lookup(viewdoc.WidgetID("panel"))
	if palette := w.Recolor.Over(dark); w.Theme != nil || palette.Primary != dark.Primary || palette.Foreground.R != 255 {
		t.Fatalf("%+v", palette)
	}
	if fill := panelFill(t, native.UI); fill.Theme != fluidui.ColorPrimary {
		t.Fatalf("%+v", fill)
	}
}
