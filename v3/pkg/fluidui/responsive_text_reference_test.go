//go:build reference && (linux || darwin || windows)

// This checks pixels, so it draws with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run it with: go test -tags reference

package fluidui

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func cairoResponsiveTextRenderer(t *testing.T, width int, scale float64, theme Theme) *Renderer {
	t.Helper()
	r, err := NewRenderer(int(float64(width)*scale), int(320*scale), scale, theme)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	r.Clear()
	return r
}

func TestResponsiveTextBreakpointMatchesRenderingAndHitGeometry(t *testing.T) {
	for _, width := range []int{420, 767, 768, 900} {
		for _, scale := range []float64{1, 2} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%d/%gx/dark=%t", width, scale, dark), func(t *testing.T) {
					theme := NeutralLight()
					if dark {
						theme = NeutralDark()
					}
					r := cairoResponsiveTextRenderer(t, width, scale, theme)
					ui := NewUI()
					input := &Widget{ID: "input", Kind: InputKind, Bounds: Rect{20, 20, 280, 36}, Text: "WiiiW moving text"}
					area := &Widget{ID: "area", Kind: TextareaKind, AllowResize: true, Bounds: Rect{20, 80, 180, 100}, Text: "Some wider words wrap over several lines."}
					addWidget(t, ui, input)
					addWidget(t, ui, area)
					r.Input(input.Bounds, input.Text, "", State{})
					r.Textarea(area.Bounds, area.Text, "", State{})
					publicPixels := append([]byte(nil), r.Image().Pix...)
					r.Clear()
					ui.Draw(r)
					if actual := r.Image(); !bytes.Equal(publicPixels, actual.Pix) {
						reportResponsivePixelMismatch(t, publicPixels, actual)
						t.Fatal("public controls and UI editor rendering disagree")
					}
					size, lineHeight := 14., 20.
					if width < 768 {
						size, lineHeight = 16, 24
					}
					for _, w := range []*Widget{input, area} {
						p := w.textPresentation
						if p.fontSize != size || p.lineHeight != lineHeight {
							t.Fatalf("%s typography=%g/%g, want %g/%g", w.ID, p.fontSize, p.lineHeight, size, lineHeight)
						}
					}
					prefix, _ := r.Measure("Wi", size, 400)
					ui.PointerDown(input.Bounds.X+13+prefix, input.Bounds.Y+18)
					ui.PointerUp(input.Bounds.X+13+prefix, input.Bounds.Y+18)
					if input.cursor != 2 {
						t.Fatalf("responsive input hit caret=%d", input.cursor)
					}
					p := area.textPresentation
					for index, row := range p.rows {
						mid := (row.start + row.end) / 2
						if got := ui.textCaretAt(area, area.Bounds.X+13+row.x(mid), area.Bounds.Y+9+(float64(index)+.5)*lineHeight); got != mid {
							t.Fatalf("textarea row%d caret=%d want%d", index, got, mid)
						}
					}
					addWidget(t, ui, &Widget{ID: "command", Kind: CommandKind, Bounds: Rect{20, 200, 300, 90}, Command: &CommandOptions{Query: "Wi", Items: []CommandItem{{ID: "wide", Text: "Wide"}}}})
					ui.Draw(r)
					command := ui.byID["command::input"]
					if command.textPresentation.fontSize != 14 || command.textPresentation.lineHeight != 20 {
						t.Fatal("command input inherited responsive text-base styling")
					}
					commandWidth, _ := r.Measure("Wi", 14, 400)
					if math.Abs(command.textPresentation.rows[0].x(2)-commandWidth) > .001 {
						t.Fatal("command input has wrong glyph metrics")
					}
				})
			}
		}
	}
}

// Preserve both frames when a native backend regression is intermittent, so
// the failure identifies its pixels without weakening the exact comparison.
func reportResponsivePixelMismatch(t *testing.T, expected []byte, actual *image.RGBA) {
	t.Helper()
	want := &image.RGBA{Pix: expected, Stride: actual.Stride, Rect: actual.Rect}
	var changed image.Rectangle
	count := 0
	for y := actual.Rect.Min.Y; y < actual.Rect.Max.Y; y++ {
		for x := actual.Rect.Min.X; x < actual.Rect.Max.X; x++ {
			if want.RGBAAt(x, y) != actual.RGBAAt(x, y) {
				changed = changed.Union(image.Rect(x, y, x+1, y+1))
				count++
			}
		}
	}
	t.Logf("%d changed pixels in %v", count, changed)
	dir, err := os.MkdirTemp("", "australis-responsive-diff-")
	if err != nil {
		t.Log(err)
		return
	}
	for name, pixels := range map[string]*image.RGBA{"public.png": want, "ui.png": actual} {
		file, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Log(err)
			continue
		}
		err = png.Encode(file, pixels)
		file.Close()
		if err != nil {
			t.Log(err)
		}
	}
	t.Logf("comparison frames: %s", dir)
}
