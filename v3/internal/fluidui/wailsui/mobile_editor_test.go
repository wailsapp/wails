//go:build darwin || (android && cgo)

package wailsui

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestMobileEditorCountsUTF16(t *testing.T) {
	e := newMobileEditor(uihost.TextEditor[fluidui.Rect]{
		ID: 7, Text: "a😀b", Anchor: 3, Caret: 1, MarkedStart: 1, MarkedEnd: 2, Visible: fluidui.Rect{X: 1, Y: 2, W: 3, H: 4},
		Rows: []uihost.TextEditorRow{{Start: 0, End: 3, X: []float64{0, 10, 30, 40}, Y: 5, H: 6, CaretY: 7, CaretH: 8}},
	})
	if e.Start != 1 || e.End != 4 || e.MarkedStart != 1 || e.MarkedEnd != 3 || e.ID != 7 || e.W != 3 {
		t.Fatalf("editor=%+v", e)
	}
	row := e.Rows[0]
	if row.Start != 0 || row.End != 4 || fmt.Sprint(row.X) != "[0 10 10 30 40]" || row.CaretH != 8 {
		t.Fatalf("row=%+v", row)
	}
}

func TestMobileEditorOps(t *testing.T) {
	toolkit := fluidui.NewUI()
	field := &fluidui.Widget{ID: "name", Kind: fluidui.InputKind, Bounds: fluidui.Rect{W: 200, H: 36}, Text: "a😀b"}
	if err := toolkit.Add(field); err != nil {
		t.Fatal(err)
	}
	toolkit.SetHostTextEditing(uihost.Key{}, true)
	if err := toolkit.Focus("name"); err != nil {
		t.Fatal(err)
	}
	woken := 0
	s := &mobileSurface{session: Session{Game: &pageGame{page: color.NRGBA{A: 255}}, Accessibility: toolkit}, wake: func() { woken++ }}
	e, _ := toolkit.HostTextEditor(uihost.Key{})
	push := func(op editorOp) {
		op.field = e.ID
		s.edits.push(op)
	}
	// Each op is in the text the one before it left.
	push(editorOp{kind: editorReplace, seq: 1, start: 1, end: 3, text: "xy"})
	push(editorOp{kind: editorReplace, seq: 2, start: 3, end: 3, text: "z"})
	push(editorOp{kind: editorSelect, seq: 3, start: 0, end: 2})
	push(editorOp{kind: editorMark, seq: 4, start: 1, end: 4})
	s.applyEditorOps()
	if field.Text != "axyzb" || toolkit.SelectedText("name") != "ax" || s.edits.applied != 4 {
		t.Fatalf("text=%q selected=%q applied=%d", field.Text, toolkit.SelectedText("name"), s.edits.applied)
	}
	if e, _ = toolkit.HostTextEditor(uihost.Key{}); e.MarkedStart != 1 || e.MarkedEnd != 4 {
		t.Fatalf("marked=%d-%d", e.MarkedStart, e.MarkedEnd)
	}
	// A key's frame comes before what is typed after it.
	push(editorOp{kind: editorReplace, seq: 5, start: 5, end: 5, text: "1"})
	push(editorOp{kind: editorKey, seq: 6, key: gpu.KeyEnter})
	push(editorOp{kind: editorReplace, seq: 7, start: 6, end: 6, text: "2"})
	s.applyEditorOps()
	if field.Text != "axyzb1" || len(s.input) != 1 || !s.input[0].Down || woken == 0 {
		t.Fatalf("text=%q input=%+v woken=%d", field.Text, s.input, woken)
	}
	s.input = nil
	s.releaseEditorKeys()
	if len(s.input) != 1 || s.input[0].Down || s.input[0].Key != int(gpu.KeyEnter) {
		t.Fatalf("release=%+v", s.input)
	}
	s.applyEditorOps()
	if field.Text != "axyzb12" || s.edits.applied != 7 {
		t.Fatalf("text=%q applied=%d", field.Text, s.edits.applied)
	}
	// An op for a field that has gone is done with, and changes nothing.
	s.edits.push(editorOp{kind: editorReplace, seq: 8, field: e.ID + 1, text: "gone"})
	s.applyEditorOps()
	if field.Text != "axyzb12" || s.edits.applied != 8 {
		t.Fatalf("text=%q applied=%d", field.Text, s.edits.applied)
	}
	(&mobileSurface{}).applyEditorOps()
}

func TestMobileEditorStaysAboveTheKeyboard(t *testing.T) {
	saved := mobileKeyboard
	defer func() { mobileKeyboard = saved }()
	var bounds, region image.Rectangle
	sets, clears, woken := 0, 0, 0
	mobileKeyboard.set = func(b, r image.Rectangle) { bounds, region, sets = b, r, sets+1 }
	mobileKeyboard.clear = func() { clears++ }
	s := &mobileSurface{wake: func() { woken++ }}
	e := uihost.TextEditor[fluidui.Rect]{Visible: fluidui.Rect{X: 10, Y: 700, W: 300, H: 36}}
	s.keepEditorInView(e, true) // nothing is known of a keyboard yet
	if sets != 0 || clears != 0 {
		t.Fatalf("sets=%d clears=%d", sets, clears)
	}
	visible := image.Rect(0, 0, 1080, 1500)
	s.keyboard.visible.Store(&visible)
	s.keepEditorInView(e, true)
	if sets != 1 || woken != 1 || region != visible || bounds != image.Rect(10, 700, 310, 744) {
		t.Fatalf("sets=%d woken=%d bounds=%v region=%v", sets, woken, bounds, region)
	}
	s.keepEditorInView(e, true)
	if sets != 1 || woken != 1 {
		t.Fatal("a field that is where it was asked for a frame")
	}
	// Of a field too high to be shown whole, the caret's row is.
	e.Visible.H, e.Caret = 300, 7
	e.Rows = []uihost.TextEditorRow{{Start: 0, End: 5, Y: 710, H: 20}, {Start: 6, End: 9, Y: 730, H: 20}}
	s.keepEditorInView(e, true)
	if bounds != image.Rect(10, 730, 310, 758) {
		t.Fatalf("bounds=%v", bounds)
	}
	s.keepEditorInView(e, false)
	s.keepEditorInView(e, false)
	if clears != 1 {
		t.Fatalf("clears=%d", clears)
	}

	m := mobileEditor{Y: 100, Rows: []mobileEditorRow{{Y: 110, CaretY: 112}}}
	if got := m.shifted(-40); got.Y != 60 || got.Rows[0].Y != 70 || got.Rows[0].CaretY != 72 || m.Rows[0].Y != 110 {
		t.Fatalf("shifted=%+v from %+v", got, m)
	}
}
