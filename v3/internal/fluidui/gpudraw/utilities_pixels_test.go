//go:build gpu_pixels

package gpudraw

import (
	"bytes"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/internal/utilities"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestMain verifies the selected software device before any framebuffer read.
func TestExplorerGPU(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "src"), 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "main.go")
	if err := os.WriteFile(path, []byte("package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hello, native FluidUI\")\n}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		t.Run(fmt.Sprintf("dark=%t", theme.Dark), func(t *testing.T) {
			app, err := utilities.NewExplorer(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer app.Close()
			waitUtility(t, func() bool { app.Poll(); return app.Tree.Select(path) == nil })
			if err = app.UI.Focus("files"); err != nil {
				t.Fatal(err)
			}
			app.UI.KeyDown(fluidui.KeyEnter, false)
			waitUtility(t, func() bool { app.Poll(); return app.Preview.Text() != "" })
			paint := utilityFrames(t, app.UI, theme, "explorer")
			before := paint(1100, 720)
			if err = app.Tree.SetExpanded(dir, false); err != nil {
				t.Fatal(err)
			}
			if bytes.Equal(before, paint(1100, 720)) {
				t.Fatal("collapsing tree did not change pixels")
			}
		})
	}
}

func TestTextUtilitiesGPU(t *testing.T) {
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		t.Run(fmt.Sprintf("diff-dark=%t", theme.Dark), func(t *testing.T) {
			app, err := utilities.NewDiffTool()
			if err != nil {
				t.Fatal(err)
			}
			defer app.Close()
			_ = app.UI.Focus("before")
			app.UI.TextInput("package main\n\nfunc greeting() string {\n    return \"Hello\"\n}\n")
			_ = app.UI.Focus("after")
			app.UI.TextInput("package main\n\nfunc greeting(name string) string {\n    return \"Hello, \" + name\n}\n")
			waitUtility(t, app.Poll)
			if app.Diff.ChangeCount() != 1 {
				t.Fatal("missing actual comparison")
			}
			utilityFrames(t, app.UI, theme, "diff")
		})
		t.Run(fmt.Sprintf("json-dark=%t", theme.Dark), func(t *testing.T) {
			app, err := utilities.NewJSONTool()
			if err != nil {
				t.Fatal(err)
			}
			defer app.Close()
			_ = app.UI.Focus("source")
			app.UI.TextInput("{\n  \"name\": \"FluidUI\",\n  \"native\": true,\n  \"platforms\": [\"Linux\", \"macOS\", \"Windows\"],\n  \"build\": 9007199254740993\n}")
			waitUtility(t, app.Poll)
			_ = app.Tree.SetExpanded("root/platforms", true)
			if app.Preview.Text() == "" {
				t.Fatal("missing actual JSON result")
			}
			utilityFrames(t, app.UI, theme, "json")
		})
	}
}

func waitUtility(t *testing.T, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if ready() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("utility worker timed out")
}

func utilityFrames(t *testing.T, app *fluidui.UI, theme fluidui.Theme, name string) func(int, int) []byte {
	t.Helper()
	b, err := New(1100, 720, 1, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 1100, 720, 1, theme, b)
	if err != nil {
		b.Close()
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	app.MeasureWidget = r.MeasureWidget
	paint := func(w, h int) []byte {
		if err := r.Resize(w, h); err != nil {
			t.Fatal(err)
		}
		if err := app.Layout(fluidui.Rect{W: float64(w), H: float64(h)}); err != nil {
			t.Fatal(err)
		}
		r.Clear()
		app.Draw(r)
		return textImagePixels(b.Image())
	}
	for _, size := range []image.Point{{X: 1100, Y: 720}, {X: 680, Y: 420}} {
		first := paint(size.X, size.Y)
		uploads := b.Stats().TextureUploads
		if !bytes.Equal(first, paint(size.X, size.Y)) || uploads != b.Stats().TextureUploads {
			t.Fatal("static view changed pixels or reuploaded glyphs")
		}
		saveUtilityFrame(t, name, theme.Dark, size, first)
	}
	return paint
}

func saveUtilityFrame(t *testing.T, name string, dark bool, size image.Point, pixels []byte) {
	t.Helper()
	output := os.Getenv("FLUIDUI_UTILITIES_CAPTURE_DIR")
	if output == "" {
		return
	}
	file, err := os.Create(filepath.Join(output, fmt.Sprintf("%s-%dx%d-dark-%t.png", name, size.X, size.Y, dark)))
	if err != nil {
		t.Fatal(err)
	}
	encodeErr := png.Encode(file, &image.RGBA{Pix: pixels, Stride: size.X * 4, Rect: image.Rect(0, 0, size.X, size.Y)})
	closeErr := file.Close()
	if encodeErr != nil || closeErr != nil {
		t.Fatal(encodeErr, closeErr)
	}
}
