package fluidui

import "testing"

func TestDrawViewportKeepsResponsiveEditorTypographyAtLogicalBreakpoint(t *testing.T) {
	// The 767-point window needs 383.5 pixels at 0.5x. Its ceil allocation is
	// 384 pixels, which must not select the 768-point desktop typography.
	gpu := &recordingGPU{width: 384, height: 160, scale: .5}
	r, err := newGPURenderer(384, 160, .5, NeutralLight(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	ui := NewUI()
	input := &Widget{ID: "input", Kind: InputKind, Bounds: Rect{20, 20, 280, 36}, Text: "abcdefgh"}
	area := &Widget{ID: "area", Kind: TextareaKind, Bounds: Rect{20, 80, 280, 100}, Text: "abcdefgh"}
	addWidget(t, ui, input)
	addWidget(t, ui, area)
	ui.DrawViewport(r, Rect{W: 767, H: 320})
	for _, w := range []*Widget{input, area} {
		if p := w.textPresentation; p.fontSize != 16 || p.lineHeight != 24 {
			t.Fatalf("%s crossed its logical breakpoint: %g/%g", w.ID, p.fontSize, p.lineHeight)
		}
	}
	prefix, _ := r.Measure("ab", 16, 400)
	ui.PointerDown(input.Bounds.X+13+prefix, input.Bounds.Y+18)
	ui.PointerUp(input.Bounds.X+13+prefix, input.Bounds.Y+18)
	if input.cursor != 2 {
		t.Fatalf("logical typography disagrees with caret hit geometry: %d", input.cursor)
	}
	// The original API still derives typography from the physical surface,
	// including when an absolute UI retains a previously assigned Viewport.
	ui.Draw(r)
	for _, w := range []*Widget{input, area} {
		if p := w.textPresentation; p.fontSize != 14 || p.lineHeight != 20 {
			t.Fatalf("legacy Draw typography changed: %s %g/%g", w.ID, p.fontSize, p.lineHeight)
		}
	}
}
