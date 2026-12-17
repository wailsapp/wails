//go:build linux || darwin || windows

package fluidui

import (
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/skia"
)

func testSkiaRenderer(t *testing.T, width, height int) *Renderer {
	t.Helper()
	return testSkiaProfileRenderer(t, width, height, skia.DefaultProfile())
}

func testSkiaProfileRenderer(t *testing.T, width, height int, profile skia.Profile) *Renderer {
	t.Helper()
	library, err := filepath.Abs(filepath.Join("../../internal/fluidui/native/skia/chromium", skia.LibraryName))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(library); os.IsNotExist(err) {
		t.Skip("build the local Skia library with scripts/build-fontations.py")
	} else if err != nil {
		t.Fatal(err)
	}
	r, err := newSkiaRenderer(width, height, 1, NeutralLight(), skia.Options{Library: library, FontFile: "../../internal/fluidui/assets/Inter.ttf", Profile: profile})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	r.Clear()
	return r
}

func TestSkiaTransparentControlShadow(t *testing.T) {
	r := testSkiaRenderer(t, 160, 90)
	r.Input(Rect{20, 20, 120, 36}, "", "", State{})
	img := r.Image()
	if p := img.RGBAAt(80, 38); p != (color.RGBA{255, 255, 255, 255}) {
		t.Fatalf("outer shadow painted inside transparent input: %v", p)
	}
	if p := img.RGBAAt(80, 57); p.R >= 255 || p.A != 255 {
		t.Fatalf("outer shadow missing below input: %v", p)
	}
	r.Fill(Rect{0, 0, 8, 8}, 0, color.NRGBA{R: 231, B: 11, A: 255})
	if p := r.Image().RGBAAt(4, 4); p.R != 231 || p.B != 11 {
		t.Fatalf("native BGRA pixels were not converted to RGBA: %v", p)
	}
}

func TestSkiaSurfaceLifetimeAndLCDText(t *testing.T) {
	first := testSkiaRenderer(t, 160, 40)
	second := testSkiaRenderer(t, 160, 40)
	first.Close()
	first.Close()
	second.Text(Rect{4, 0, 150, 40}, "Account", 14, 500, second.Theme.Foreground, false)
	img := second.Image()
	colored := 0
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i] != img.Pix[i+1] || img.Pix[i+1] != img.Pix[i+2] {
			colored++
		}
	}
	if colored == 0 {
		t.Fatal("opaque native surface did not produce LCD text edges")
	}
	regular, _ := second.Measure("Account", 14, 400)
	bold, _ := second.Measure("Account", 14, 600)
	if regular <= 0 || bold <= regular {
		t.Fatalf("variable font weights were not applied: regular=%g bold=%g", regular, bold)
	}
}

func TestWrapTextPreservesRunesAndNewlines(t *testing.T) {
	r := testSkiaRenderer(t, 160, 40)
	for _, width := range []float64{0, 24, 300} {
		text := "one  two\n\n界abc\n"
		lines := r.WrapText(text, width, 14, 400)
		if strings.Join(lines, "") != strings.ReplaceAll(text, "\n", "") {
			t.Fatalf("wrap lost characters at width %g: %q", width, lines)
		}
		if lines[len(lines)-1] != "" {
			t.Fatal("wrap lost trailing explicit newline")
		}
		if width == 300 && len(lines) != 4 {
			t.Fatalf("explicit empty paragraph lost: %q", lines)
		}
	}
}

func TestSkiaDisabledControlPreservesLCDText(t *testing.T) {
	r := testSkiaRenderer(t, 160, 70)
	r.Button(Rect{20, 20, 108, 36}, "Disabled", Default, State{Disabled: true})
	img := r.Image()
	colored := 0
	for y := 24; y < 52; y++ {
		for x := 32; x < 116; x++ {
			p := img.RGBAAt(x, y)
			if p.R != p.G || p.G != p.B {
				colored++
			}
			if p.A != 255 {
				t.Fatalf("disabled layer lost the opaque background at (%d,%d): %v", x, y, p)
			}
		}
	}
	if colored == 0 {
		t.Fatal("opacity layer converted LCD glyph edges to greyscale")
	}
}

func TestSkiaDarkDestructiveColor(t *testing.T) {
	r := testSkiaRenderer(t, 160, 70)
	r.Theme = NeutralDark()
	r.Clear()
	r.Button(Rect{20, 20, 108, 36}, "", Destructive, State{})
	// Measured from the unchanged Chromium reference: CSS Oklch colour at
	// 60% opacity, composited into sRGB without premature gamut clipping.
	if p := r.Image().RGBAAt(60, 30); p != (color.RGBA{158, 64, 66, 255}) {
		t.Fatalf("destructive CSS colour was clipped or rounded before compositing: %v", p)
	}
}
