package fluidui

import "testing"

func TestAPressOnMarkedLineNumbersIsAGutterClick(t *testing.T) {
	app := NewUI()
	editor := idNewTextarea("code", TextareaProps{Value: "one\ntwo\nthree\nfour", LineNumbers: true}).WithBounds(Rect{X: 20, Y: 20, W: 300, H: 160})
	if err := app.AddTree(editor); err != nil {
		t.Fatal(err)
	}
	w, _ := app.Lookup("code")
	w.LineNumberStart = 10
	var clicked []any
	w.OnEvent = func(ev Event) {
		if ev.Type == GutterClick {
			clicked = append(clicked, ev.Value)
		}
	}
	plain := app.textPresentationFor(w).gutterWidth
	w.LineMarks = map[int]LineMark{}
	p := app.textPresentationFor(w)
	if p.gutterWidth <= plain {
		t.Fatalf("marks have no room: gutter %g, %g without them", p.gutterWidth, plain)
	}
	if err := app.SetSelection("code", 2, 2); err != nil {
		t.Fatal(err)
	}
	// The third row is the line numbered 12.
	y := w.Bounds.Y + p.insets.Top + 2.5*p.lineHeight
	app.PointerDown(w.Bounds.X+6, y)
	app.PointerUp(w.Bounds.X+6, y)
	if len(clicked) != 1 || clicked[0] != 12 {
		t.Fatalf("gutter clicks %v, want [12]", clicked)
	}
	if anchor, caret, _ := app.Selection("code"); anchor != 2 || caret != 2 {
		t.Fatalf("a click on the numbers moved the caret to %d/%d", anchor, caret)
	}
	// The pointer says a line number can be pressed, and the text that it can be typed in.
	app.PointerMove(w.Bounds.X+6, y)
	if cursor := app.Cursor(); cursor != CursorPointer {
		t.Fatalf("over a marked line number the cursor is %v", cursor)
	}
	app.PointerMove(w.Bounds.X+p.gutterWidth+20, y)
	if cursor := app.Cursor(); cursor != CursorText {
		t.Fatalf("over the text the cursor is %v", cursor)
	}
	// A secondary press there asks about the line's mark.
	var menus []any
	w.OnEvent = func(ev Event) {
		if ev.Type == GutterMenu {
			menus = append(menus, ev.Value)
		}
	}
	app.SecondaryPointerDown(w.Bounds.X+6, y)
	if len(menus) != 1 || menus[0] != 12 {
		t.Fatalf("gutter menus %v, want [12]", menus)
	}
	// Without marks a press there places the caret, as it always has.
	w.LineMarks = nil
	p = app.textPresentationFor(w)
	app.PointerDown(w.Bounds.X+6, y)
	app.PointerUp(w.Bounds.X+6, y)
	if len(clicked) != 1 {
		t.Fatal("a textarea without marks reported a gutter click")
	}
	if _, caret, _ := app.Selection("code"); caret == 2 {
		t.Fatal("a press on the numbers of an unmarked textarea did not move the caret")
	}
}

func TestLineMarksPaint(t *testing.T) {
	app := NewUI()
	editor := idNewTextarea("code", TextareaProps{Value: "one\ntwo\nthree", LineNumbers: true}).WithBounds(Rect{W: 300, H: 120})
	if err := app.AddTree(editor); err != nil {
		t.Fatal(err)
	}
	w, _ := app.Lookup("code")
	w.LineMarks = map[int]LineMark{1: LineBreakpoint, 2: LineCondition | LineStopped, 3: LineLog | LineBreakpointOff}
	r, _ := gpuRoutingRenderer(t, 300, 120, 1, NeutralDark())
	app.DrawPrepared(r)
}
