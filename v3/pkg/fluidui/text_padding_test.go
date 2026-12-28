package fluidui

import "testing"

func TestExplicitFieldPaddingSharesTextAndPointerGeometry(t *testing.T) {
	app := NewUI()
	w := &Widget{ID: "padded", Kind: InputKind, Bounds: Rect{W: 200, H: 60}, Text: "hello", Flex: &FlexStyle{Padding: Edges{Top: 10, Right: 20, Bottom: 6, Left: 40}}}
	addWidget(t, app, w)
	p := app.textPresentationFor(w)
	if p.insets != w.Flex.Padding || p.contentWidth(w) != 140 {
		t.Fatal("explicit padding not used by text layout", p.insets)
	}
	app.PointerDown(41, 30)
	app.PointerUp(41, 30)
	start, end, ok := app.Selection(w.ID)
	if !ok || start != 0 || end != 0 {
		t.Fatal("pointer ignored padded text origin", start, end, ok)
	}
	w.Flex.Padding = Edges{}
	p = app.textPresentationFor(w)
	if p.insets.Left != 13 || p.insets.Right != 13 {
		t.Fatal("clearing padding failed to restore defaults")
	}
}

// A Text that takes its size from its words makes room for its padding, or the padding
// would come out of the words.
func TestAPaddedTextAsksForItsPadding(t *testing.T) {
	backend := &markdownPaintRecorder{recordingGPU: &recordingGPU{width: 400, height: 200, scale: 1, opacity: 1}}
	r, err := newGPURenderer(400, 200, 1, NeutralDark(), backend)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	view := NewUI()
	view.MeasureWidget = r.MeasureWidget
	if err := view.AddTree(idFlexColumn("column",
		idFlexRow("row", idText("plain", "hello"), idText("padded", "hello").Padding(10, 20)),
		idText("plain-line", "hello"), idText("padded-line", "hello").Padding(10, 20),
	)); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(Rect{W: 400, H: 200}); err != nil {
		t.Fatal(err)
	}
	bounds := func(id string) Rect {
		rect, _ := view.Bounds(id)
		return rect
	}
	if got, plain := bounds("padded").W, bounds("plain").W; got != plain+40 {
		t.Errorf("width %v, want %v and 40 of padding", got, plain)
	}
	if got, plain := bounds("padded-line").H, bounds("plain-line").H; got != plain+20 {
		t.Errorf("height %v, want %v and 20 of padding", got, plain)
	}
	backend.textLabels, backend.textRects = nil, nil
	view.Draw(r)
	if len(backend.textLabels) != 4 {
		t.Fatalf("drew %q", backend.textLabels)
	}
	for _, rect := range backend.textRects {
		if rect.W < 30 {
			t.Fatalf("the words were squeezed into %+v", rect)
		}
	}
}

// Padding on a Text moves its words, on every side, as it does the children of a box.
func TestPaddingInsetsTheWordsOfAText(t *testing.T) {
	backend := &markdownPaintRecorder{recordingGPU: &recordingGPU{width: 260, height: 120, scale: 1, opacity: 1}}
	r, err := newGPURenderer(260, 120, 1, NeutralDark(), backend)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	view := NewUI()
	view.MeasureWidget = r.MeasureWidget
	if err := view.AddTree(idFlexColumn("root", idText("count", "2 notes").Padding(24).Fill()).Fill()); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(Rect{W: 260, H: 120}); err != nil {
		t.Fatal(err)
	}
	view.Draw(r)
	for i, label := range backend.textLabels {
		if label == "2 notes" {
			if got := backend.textRects[i]; got.X != 24 || got.W != 212 || got.Y < 24 || got.Y+got.H > 96 {
				t.Fatalf("drawn in %+v, want inside {24 24 212 72}", got)
			}
			return
		}
	}
	t.Fatalf("the text was not drawn: %q", backend.textLabels)
}
