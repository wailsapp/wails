package stage

import (
	"bytes"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type textGraphemeNative struct {
	ui      *fluidui.UI
	widget  *fluidui.Widget
	r       *fluidui.Renderer
	backend *gpudraw.Backend
	scale   float64
}

func TestTextGraphemesNativeCaretSelectionDeleteAndWrap(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for native grapheme editing pixel checks")
	}
	// Inter supplies these Latin base letters and combining marks. Emoji font
	// fallback is not available here; matching missing-glyph boxes proves no
	// emoji rendering behavior, so Unicode emoji boundaries belong to CPU tests.
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("dark-%t/%gx", theme.Dark, scale), func(t *testing.T) {
				for _, kind := range []fluidui.Kind{fluidui.InputKind, fluidui.TextareaKind} {
					t.Run(string(kind), func(t *testing.T) {
						f := newTextGraphemeNative(t, theme, scale, kind)
						assertTextGraphemeNativeCaretAndSelection(t, f)
						assertTextGraphemeNativeExplicitRuneSelection(t, f)
						assertTextGraphemeNativeDelete(t, f)
					})
				}
				t.Run("narrow-wrap", func(t *testing.T) {
					assertTextGraphemeNativeWrap(t, newTextGraphemeNative(t, theme, scale, fluidui.TextareaKind))
				})
			})
		}
	}
}

func newTextGraphemeNative(t *testing.T, theme fluidui.Theme, scale float64, kind fluidui.Kind) *textGraphemeNative {
	t.Helper()
	b, err := gpudraw.New(int(320*scale), int(160*scale), scale, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, int(320*scale), int(160*scale), scale, theme, b)
	if err != nil {
		b.Close()
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	w := &fluidui.Widget{ID: "edit", Kind: kind, Text: "ae\u0301z", Bounds: fluidui.Rect{X: 20, Y: 20, W: 240, H: 36}}
	if kind == fluidui.TextareaKind {
		w.Bounds.H = 116
	}
	app := fluidui.NewUI()
	if err := app.Add(w); err != nil {
		t.Fatal(err)
	}
	return &textGraphemeNative{ui: app, widget: w, r: r, backend: b, scale: scale}
}

func (f *textGraphemeNative) frame() *image.RGBA {
	f.r.Clear()
	f.ui.Draw(f.r)
	frame := image.NewRGBA(f.backend.Image().Bounds())
	f.backend.Image().ReadPixels(frame.Pix)
	return frame
}

func (f *textGraphemeNative) x(text string) float64 {
	width, _ := f.r.Measure(text, 16, 400) // The logical viewport is below 768px.
	return f.widget.Bounds.X + 13 + width
}

func (f *textGraphemeNative) selectRunes(t *testing.T, anchor, caret int) {
	t.Helper()
	if err := f.ui.SetSelection(f.widget.ID, anchor, caret); err != nil {
		t.Fatal(err)
	}
	f.expectSelection(t, anchor, caret)
}

func (f *textGraphemeNative) expectSelection(t *testing.T, anchor, caret int) {
	t.Helper()
	a, c, ok := f.ui.Selection(f.widget.ID)
	if !ok || a != anchor || c != caret {
		t.Fatalf("selection=(%d,%d,%t), want rune offsets (%d,%d,true)", a, c, ok, anchor, caret)
	}
}

func assertTextGraphemeNativeCaretAndSelection(t *testing.T, f *textGraphemeNative) {
	t.Helper()
	plain := f.frame() // Shape the real font before exercising logical input.
	// Keep independent pointer checks outside the double-click interval.
	f.ui.AnimationTime += 1
	f.ui.PointerDown(f.x("ae\u0301"), 38)
	f.ui.PointerUp(f.x("ae\u0301"), 38)
	f.expectSelection(t, 3, 3)
	assertTextGraphemeNativeCaret(t, f, plain, f.frame(), f.x("ae\u0301"), 0)
	f.ui.KeyDown(fluidui.KeyLeft, false)
	f.expectSelection(t, 1, 1)
	assertTextGraphemeNativeCaret(t, f, plain, f.frame(), f.x("a"), 0)
	f.ui.KeyDown(fluidui.KeyRight, true)
	f.expectSelection(t, 1, 3)
	if got := f.ui.SelectedText(f.widget.ID); got != "e\u0301" {
		t.Fatalf("keyboard selected %q instead of the complete accented letter", got)
	}
	selected := f.frame()
	if textGraphemeNativeChanged(plain, selected, textGraphemeNativePixels(f.widget.Bounds.Inset(5), f.scale), 10).Empty() {
		t.Fatal("whole-cluster selection has no visible native highlight")
	}
	f.capture(t, "selected", selected)
	for x := f.x("") - 1; x <= f.x("ae\u0301z")+1; x += .25 {
		f.ui.AnimationTime += 1
		f.ui.PointerDown(x, 38)
		f.ui.PointerUp(x, 38)
		a, c, ok := f.ui.Selection(f.widget.ID)
		if !ok || a != c || !slices.Contains([]int{0, 1, 3, 4}, c) {
			t.Fatalf("pointer x=%g split a cluster: selection=(%d,%d,%t)", x, a, c, ok)
		}
	}
	f.ui.AnimationTime += 1
	f.ui.PointerDown(f.x("a"), 38)
	f.ui.PointerMove(f.x("ae\u0301"), 38)
	f.ui.PointerUp(f.x("ae\u0301"), 38)
	f.expectSelection(t, 1, 3)
	if !bytes.Equal(selected.Pix, f.frame().Pix) {
		t.Fatal("pointer drag and keyboard cluster selection paint different native pixels")
	}
}

func assertTextGraphemeNativeExplicitRuneSelection(t *testing.T, f *textGraphemeNative) {
	t.Helper()
	f.selectRunes(t, 3, 2)
	if got := f.ui.SelectedText(f.widget.ID); got != "\u0301" {
		t.Fatalf("explicit rune selection was expanded to %q", got)
	}
	before := f.frame()
	f.ui.TextInput("\u0300")
	if f.widget.Text != "ae\u0300z" {
		t.Fatalf("accent-only replacement changed other runes: %q", f.widget.Text)
	}
	f.expectSelection(t, 3, 3)
	f.selectRunes(t, 3, 2)
	if bytes.Equal(before.Pix, f.frame().Pix) {
		t.Fatal("acute and grave accents have identical pixels; real accent glyphs were not exercised")
	}
	if !f.ui.Undo(f.widget.ID) || f.widget.Text != "ae\u0301z" {
		t.Fatal("Undo failed to restore the accent-only edit")
	}
	f.expectSelection(t, 3, 2)
	if !bytes.Equal(before.Pix, f.frame().Pix) {
		t.Fatal("Undo did not restore the exact rune selection and accent pixels")
	}
}

func assertTextGraphemeNativeDelete(t *testing.T, f *textGraphemeNative) {
	t.Helper()
	for _, caret := range []int{1, 2} {
		f.selectRunes(t, caret, caret)
		before := f.frame()
		f.ui.KeyDown(fluidui.KeyDelete, false)
		if f.widget.Text != "az" {
			t.Fatalf("forward Delete at %d left a partial cluster: %q", caret, f.widget.Text)
		}
		f.expectSelection(t, 1, 1)
		deleted := f.frame()
		if bytes.Equal(before.Pix, deleted.Pix) {
			t.Fatal("forward Delete did not change native text pixels")
		}
		f.capture(t, fmt.Sprintf("delete-%d", caret), deleted)
		if !f.ui.Undo(f.widget.ID) || f.widget.Text != "ae\u0301z" {
			t.Fatal("Undo failed to restore the deleted cluster")
		}
		f.expectSelection(t, caret, caret)
		if !bytes.Equal(before.Pix, f.frame().Pix) {
			t.Fatal("Undo failed to restore the exact pre-delete caret pixels")
		}
	}
}

func assertTextGraphemeNativeWrap(t *testing.T, f *textGraphemeNative) {
	t.Helper()
	clusterWidth, _ := f.r.Measure("e\u0301", 16, 400)
	// Even one oversized cluster must remain intact. Splitting at rune offsets
	// produces orphan accent rows; explicit newlines provide a pixel reference.
	f.widget.Bounds.W = 26 + clusterWidth - .5
	f.widget.Text = "e\u0301e\u0301e\u0301"
	wrapped := f.frame()
	f.capture(t, "wrapped", wrapped)
	f.widget.Text = "e\u0301\ne\u0301\ne\u0301"
	if !bytes.Equal(wrapped.Pix, f.frame().Pix) {
		t.Fatal("narrow wrapping differs from three complete accented glyph rows")
	}
	f.widget.Text = "e\u0301e\u0301e\u0301"
	f.frame()
	for row := range 3 {
		y := f.widget.Bounds.Y + 9 + float64(row)*24 + 12
		for _, end := range []bool{false, true} {
			x, offset := f.x("")+.1, 2*row
			if end {
				x, offset = f.x("e\u0301")-.1, 2*row+2
			}
			f.ui.AnimationTime += 1
			f.ui.PointerDown(x, y)
			f.ui.PointerUp(x, y)
			f.expectSelection(t, offset, offset)
			caretX := f.x("")
			if end {
				caretX = f.x("e\u0301")
			}
			assertTextGraphemeNativeCaret(t, f, wrapped, f.frame(), caretX, row)
		}
	}
	f.ui.AnimationTime += 1
	f.ui.PointerDown(f.x("")+.1, 41)
	f.ui.PointerUp(f.x("")+.1, 41)
	for _, offset := range []int{2, 4} {
		f.ui.KeyDown(fluidui.KeyDown, false)
		f.expectSelection(t, offset, offset)
	}
}

func assertTextGraphemeNativeCaret(t *testing.T, f *textGraphemeNative, plain, focused *image.RGBA, x float64, row int) {
	t.Helper()
	b := f.widget.Bounds
	changed := textGraphemeNativeChanged(plain, focused, textGraphemeNativePixels(b.Inset(5), f.scale), 10)
	y, height := b.Y+9, b.H-18
	if f.widget.Kind == fluidui.TextareaKind {
		y, height = b.Y+12+24*float64(row), 18
	}
	want := textGraphemeNativePixels(fluidui.Rect{X: x, Y: y, W: 1, H: height}, f.scale)
	if changed.Empty() || math.Abs(float64(changed.Min.X-want.Min.X)) > 1 || math.Abs(float64(changed.Max.X-want.Max.X)) > 1 || math.Abs(float64(changed.Min.Y-want.Min.Y)) > 1 || math.Abs(float64(changed.Max.Y-want.Max.Y)) > 1 {
		t.Fatalf("native caret pixels=%v, want boundary caret %v", changed, want)
	}
}

func textGraphemeNativePixels(b fluidui.Rect, scale float64) image.Rectangle {
	return image.Rect(int(math.Floor(b.X*scale)), int(math.Floor(b.Y*scale)), int(math.Ceil((b.X+b.W)*scale)), int(math.Ceil((b.Y+b.H)*scale)))
}

func textGraphemeNativeChanged(a, b *image.RGBA, region image.Rectangle, threshold int) image.Rectangle {
	changed := image.Rectangle{}
	for y := region.Min.Y; y < region.Max.Y; y++ {
		for x := region.Min.X; x < region.Max.X; x++ {
			before, after := a.RGBAAt(x, y), b.RGBAAt(x, y)
			if math.Abs(float64(int(before.R)-int(after.R))) > float64(threshold) || math.Abs(float64(int(before.G)-int(after.G))) > float64(threshold) || math.Abs(float64(int(before.B)-int(after.B))) > float64(threshold) {
				changed = changed.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return changed
}

func (f *textGraphemeNative) capture(t *testing.T, state string, frame *image.RGBA) {
	t.Helper()
	writeNativePNG(t, os.Getenv("FLUIDUI_TEXT_GRAPHEME_CAPTURE"), fmt.Sprintf("%s-dark-%t-%gx-%s.png", f.widget.Kind, f.r.Theme.Dark, f.scale, state), frame)
}
