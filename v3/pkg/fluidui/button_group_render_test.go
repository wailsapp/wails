//go:build linux || darwin || windows

package fluidui

import (
	"image/color"
	"testing"
)

func TestButtonGroupJoinedCornersAndSingleBorders(t *testing.T) {
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		ui := NewUI()
		group := &Widget{ID: "group", Kind: ButtonGroupKind, Bounds: Rect{X: 12, Y: 16}}
		addWidget(t, ui, group)
		for _, id := range []string{"first", "last"} {
			addWidget(t, ui, &Widget{ID: id, Parent: "group", Kind: ButtonKind, Variant: Outline, Bounds: Rect{W: 48, H: 36}})
		}
		if err := ui.Layout(Rect{0, 0, 224, 128}); err != nil {
			t.Fatal(err)
		}
		ui.Draw(r)
		img := r.Image()
		border := img.RGBAAt(12, 32)
		if got := img.RGBAAt(59, 32); got.R > border.R || got.G > border.G || got.B > border.B {
			t.Fatalf("joined edge lost preceding right border: got %v, expected at least %v", got, border)
		}
		white := color.RGBA{255, 255, 255, 255}
		wantOpacityPixel(t, r, 60, 32, white)
		if img.RGBAAt(59, 16) == white || img.RGBAAt(60, 16) == white {
			t.Fatal("joined top corners remain rounded")
		}
		wantOpacityPixel(t, r, 12, 16, white)
		wantOpacityPixel(t, r, 107, 16, white)
	})
}

func TestButtonGroupFocusDrawsAboveAdjacentButton(t *testing.T) {
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		ui := NewUI()
		addWidget(t, ui, &Widget{ID: "group", Kind: ButtonGroupKind, Bounds: Rect{X: 12, Y: 16}})
		for _, id := range []string{"first", "middle", "last"} {
			addWidget(t, ui, &Widget{ID: id, Parent: "group", Kind: ButtonKind, Variant: Outline, Bounds: Rect{W: 48, H: 36}})
		}
		if err := ui.Layout(Rect{0, 0, 224, 128}); err != nil {
			t.Fatal(err)
		}
		ui.focused, ui.focusVisible = "middle", true
		ui.Draw(r)
		img := r.Image()
		if img.RGBAAt(109, 32) == (color.RGBA{255, 255, 255, 255}) {
			t.Fatal("next sibling covered focused button's ring")
		}
		if img.RGBAAt(58, 32) != img.RGBAAt(109, 32) {
			t.Fatalf("focus ring differs across joined edges: left=%v right=%v", img.RGBAAt(58, 32), img.RGBAAt(109, 32))
		}
	})
}

func TestButtonGroupVerticalBorderAndDarkSliceContinuity(t *testing.T) {
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		r.Theme = NeutralDark()
		r.Clear()
		ui := NewUI()
		addWidget(t, ui, &Widget{ID: "group", Kind: ButtonGroupKind, Bounds: Rect{X: 12, Y: 16}, ButtonGroup: &ButtonGroupOptions{Vertical: true}})
		for _, id := range []string{"first", "last"} {
			addWidget(t, ui, &Widget{ID: id, Parent: "group", Kind: ButtonKind, Variant: Outline, Bounds: Rect{W: 80, H: 36}})
		}
		if err := ui.Layout(Rect{0, 0, 224, 128}); err != nil {
			t.Fatal(err)
		}
		ui.Draw(r)
		img := r.Image()
		if img.RGBAAt(30, 51) == img.RGBAAt(30, 52) {
			t.Fatal("vertical join lost its single border")
		}
		for _, y := range []int{32, 33, 34, 35, 68, 69, 70, 71} {
			for x := 50; x <= 54; x++ {
				if got, want := img.RGBAAt(x, y), img.RGBAAt(30, y); got != want {
					t.Fatalf("transparent shape has compositor seam at (%d,%d): %v != %v", x, y, got, want)
				}
			}
		}
	})
}

func TestButtonGroupNaturalOutlineWidthAndTextPart(t *testing.T) {
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		ui := NewUI()
		ui.MeasureWidget = r.MeasureWidget
		addWidget(t, ui, &Widget{ID: "group", Kind: ButtonGroupKind})
		addWidget(t, ui, &Widget{ID: "text", Parent: "group", Kind: ButtonGroupTextKind, Text: "$"})
		addWidget(t, ui, &Widget{ID: "button", Parent: "group", Kind: ButtonKind, Text: "Amount", Variant: Outline})
		if err := ui.Layout(Rect{0, 0, 224, 128}); err != nil {
			t.Fatal(err)
		}
		width, _ := r.Measure("Amount", 14, 500)
		if got := ui.byID["button"].Bounds.W; got != width+33 {
			t.Fatalf("joined outline natural width = %g, want %g", got, width+33)
		}
		width, _ = r.Measure("$", 14, 500)
		if got := ui.byID["text"].Bounds; got.W != width+34 || got.H != 36 {
			t.Fatalf("text part's natural width/stretch = %+v", got)
		}
	})
}

func TestButtonGroupDarkRoundedAndSquareBlendPaths(t *testing.T) {
	r := testSkiaRenderer(t, 224, 128)
	r.Theme = NeutralDark()
	r.Clear()
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "group", Kind: ButtonGroupKind, Bounds: Rect{X: 12, Y: 16}})
	for _, id := range []string{"first", "middle", "last"} {
		addWidget(t, ui, &Widget{ID: id, Parent: "group", Kind: ButtonKind, Variant: Outline, Bounds: Rect{W: 60, H: 36}})
	}
	if err := ui.Layout(Rect{0, 0, 224, 128}); err != nil {
		t.Fatal(err)
	}
	ui.Draw(r)
	// Chromium's rounded border/background layer resolves to 20, while a
	// square control uses direct source-over: .045*255 + .955*10 rounds to 21.
	// Every slice of each rounded control must use the same blend path.
	for _, x := range []int{25, 60, 145, 180} {
		if got := r.Image().RGBAAt(x, 30); got != (color.RGBA{20, 20, 20, 255}) {
			t.Fatalf("rounded control background at %d: %v", x, got)
		}
	}
	if got := r.Image().RGBAAt(100, 30); got != (color.RGBA{21, 21, 21, 255}) {
		t.Fatalf("square control quantized translucent source before blending: %v", got)
	}
}

func TestButtonGroupSelectFrameAndNaturalWidth(t *testing.T) {
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		ui := NewUI()
		ui.MeasureWidget = r.MeasureWidget
		addWidget(t, ui, &Widget{ID: "group", Kind: ButtonGroupKind, Bounds: Rect{X: 12, Y: 16}})
		addWidget(t, ui, &Widget{ID: "first", Parent: "group", Kind: ButtonKind, Bounds: Rect{W: 48, H: 36}, Variant: Outline})
		choice := &Widget{ID: "format", Parent: "group", Kind: SelectKind, Choice: "png", Options: []SelectOption{{Value: "png", Label: "PNG"}}}
		addWidget(t, ui, choice)
		addWidget(t, ui, &Widget{ID: "last", Parent: "group", Kind: ButtonKind, Bounds: Rect{W: 48, H: 36}, Variant: Outline})
		if err := ui.Layout(Rect{0, 0, 224, 128}); err != nil {
			t.Fatal(err)
		}
		width, _ := r.Measure("PNG", 14, 400)
		if got := choice.Bounds.W; got < width+49 || got >= width+49+1./64 {
			t.Fatalf("grouped select didn't measure fit-content width: %g vs %g", got, width+49)
		}
		ui.Draw(r)
		white := color.RGBA{255, 255, 255, 255}
		if r.Image().RGBAAt(60, 16) == white {
			t.Fatal("grouped select retained a rounded inner corner")
		}
		// The trigger is transparent in light mode, so the preceding button's
		// faint outer shadow can show through the omitted left border.
		if got := r.Image().RGBAAt(60, 30); got.R < 245 || got.G < 245 || got.B < 245 {
			t.Fatalf("grouped select retained its leading border: %v", got)
		}
	})
}
