//go:build linux || darwin || windows

package fluidui

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/skia"
)

func responsiveTextRenderer(t *testing.T, backend string, width int, scale float64, theme Theme) *Renderer {
	t.Helper()
	var r *Renderer
	var err error
	if backend == "skia" {
		const library = "../../internal/fluidui/native/skia/chromium/" + skia.LibraryName
		if _, err := os.Stat(library); os.IsNotExist(err) {
			t.Skip("local Skia library is not built")
		}
		r, err = newSkiaRenderer(int(float64(width)*scale), int(320*scale), scale, theme, skia.Options{Library: library, FontFile: "../../internal/fluidui/assets/Inter.ttf"})
	} else {
		r, err = NewRenderer(int(float64(width)*scale), int(320*scale), scale, theme)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	r.Clear()
	return r
}

func TestResponsiveTextBreakpointMatchesRenderingAndHitGeometry(t *testing.T) {
	for _, backend := range []string{"cairo", "skia"} {
		for _, width := range []int{420, 767, 768, 900} {
			for _, scale := range []float64{1, 2} {
				for _, dark := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/%d/%gx/dark=%t", backend, width, scale, dark), func(t *testing.T) {
						theme := NeutralLight()
						if dark {
							theme = NeutralDark()
						}
						r := responsiveTextRenderer(t, backend, width, scale, theme)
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

func TestResponsiveTextResizeReflowsAndRetainsSelectionAndScroll(t *testing.T) {
	ui := NewUI()
	area := &Widget{ID: "area", Kind: TextareaKind, Bounds: Rect{20, 20, 180, 100}, Text: strings.Repeat("Width changes these wrapped lines.\n", 12)}
	addWidget(t, ui, area)
	var narrowRows int
	for step, width := range []int{420, 900, 420} {
		r := responsiveTextRenderer(t, "skia", width, 2, NeutralDark())
		ui.Draw(r)
		p := area.textPresentation
		if step == 0 {
			narrowRows = len(p.rows)
			ui.setFocus(area, true)
			ui.SetSelection(area.ID, 18, 6)
			ui.Draw(r)
			ui.Wheel(60, 50, 0, 40)
		} else {
			if area.selectionAnchor != 18 || area.cursor != 6 {
				t.Fatal("breakpoint resize changed rune selection")
			}
			if p.scrollY != 40 {
				t.Fatalf("breakpoint resize moved scroll offset to %g", p.scrollY)
			}
		}
		if width == 900 && len(p.rows) >= narrowRows {
			t.Fatal("smaller desktop font did not reduce wrapped row count")
		}
		if step == 2 && len(p.rows) != narrowRows {
			t.Fatal("narrow resize did not restore original wrapping")
		}
		wantRows := r.WrapText(area.Text, area.Bounds.W-26, p.fontSize, 400)
		if len(p.rows) != len(wantRows) {
			t.Fatal("resized renderer and cached model disagree on wrapping")
		}
		// Cached geometry must remain usable after the old native surface closes.
		row := p.rows[2]
		pointX := area.Bounds.X + 13 + row.x(row.start+2)
		pointY := area.Bounds.Y + 9 + 2.5*p.lineHeight - p.scrollY
		r.Close()
		if got := ui.textCaretAt(area, pointX, pointY); got != row.start+2 {
			t.Fatalf("closed-renderer cached hit=%d want%d", got, row.start+2)
		}
	}
}

func TestResponsiveTextareaCaretRevealUsesActiveLineHeight(t *testing.T) {
	for _, width := range []int{420, 900} {
		r := responsiveTextRenderer(t, "skia", width, 1, NeutralLight())
		ui := NewUI()
		area := &Widget{ID: "area", Kind: TextareaKind, Bounds: Rect{20, 20, 280, 100}, Text: strings.Repeat("line\n", 12)}
		addWidget(t, ui, area)
		ui.Draw(r)
		ui.setFocus(area, true)
		ui.KeyDownWithModifiers(KeyEnd, Modifiers{Control: true})
		ui.Draw(r)
		p := area.textPresentation
		lineHeight := 20.
		if width < 768 {
			lineHeight = 24
		}
		want := float64(len(p.rows))*lineHeight - (area.Bounds.H - 18)
		if p.scrollY != want {
			t.Fatalf("viewport%d ending-caret scroll=%g want%g", width, p.scrollY, want)
		}
		ui.KeyDown(KeyUp, false)
		if p.rowAt(area.cursor) != len(p.rows)-2 {
			t.Fatal("vertical navigation did not use preceding visual row")
		}
		ui.KeyDownWithModifiers(KeyHome, Modifiers{Control: true})
		if p.scrollY != 0 {
			t.Fatal("Home did not return to top after responsive scroll")
		}
	}
}
