package fluidui

import "testing"

func press(ui *UI, x, y float64) {
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
}

// A second press on a single-line field within the double-click time and
// distance selects all of its text.
func TestDoubleClickSelectsAllTextInAnInput(t *testing.T) {
	ui, w := textEditFixture(t, InputKind, "hello wörld 🦊")
	n := len([]rune(w.Text))
	ui.AnimationTime = 10
	press(ui, 30, 20)
	if a, c, _ := ui.Selection("edit"); a != c {
		t.Fatalf("a single click selected (%d, %d)", a, c)
	}
	ui.AnimationTime += 0.2
	press(ui, 31, 21)
	expectSelection(t, ui, 0, n)
	if got := ui.SelectedText("edit"); got != w.Text {
		t.Fatalf("selected %q", got)
	}
	// a third press in a row keeps it selected
	ui.AnimationTime += 0.2
	press(ui, 31, 21)
	expectSelection(t, ui, 0, n)
}

func TestDoubleClickNeedsTimeAndDistance(t *testing.T) {
	for name, tc := range map[string]struct {
		wait, dx float64
	}{
		"too slow": {0.6, 0},
		"too far":  {0.2, 10},
	} {
		t.Run(name, func(t *testing.T) {
			ui, w := textEditFixture(t, InputKind, "hello world")
			ui.AnimationTime = 10
			press(ui, 30, 20)
			ui.AnimationTime += tc.wait
			press(ui, 30+tc.dx, 20)
			if a, c, _ := ui.Selection("edit"); a != c {
				t.Fatalf("selected (%d, %d) of %q", a, c, w.Text)
			}
		})
	}
}

func TestDoubleClickNeedsTheSameField(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "one", Kind: InputKind, Text: "first", Bounds: Rect{0, 0, 200, 30}})
	addWidget(t, ui, &Widget{ID: "two", Kind: InputKind, Text: "second", Bounds: Rect{0, 50, 200, 30}})
	ui.AnimationTime = 10
	press(ui, 20, 10)
	ui.AnimationTime += 0.1
	press(ui, 20, 60) // another field: its first press
	if a, c, _ := ui.Selection("two"); a != c {
		t.Fatalf("a first press on another field selected (%d, %d)", a, c)
	}
}

func TestDoubleClickHeldDragKeepsTheSelection(t *testing.T) {
	ui, w := textEditFixture(t, InputKind, "hello world")
	n := len([]rune(w.Text))
	ui.AnimationTime = 10
	press(ui, 30, 20)
	ui.AnimationTime += 0.1
	ui.PointerDown(30, 20)
	ui.PointerMove(150, 20)
	expectSelection(t, ui, 0, n)
	ui.PointerUp(150, 20)
	expectSelection(t, ui, 0, n)
	// the next press, after the window, starts an ordinary selection again
	ui.AnimationTime += 2
	press(ui, 30, 20)
	if a, c, _ := ui.Selection("edit"); a != c {
		t.Fatalf("a later single click selected (%d, %d)", a, c)
	}
	ui.AnimationTime += 0.1
	ui.PointerDown(30, 20) // double again, then a drag that must not start a plain selection
	ui.PointerUp(30, 20)
	ui.AnimationTime += 3
	ui.PointerDown(60, 20)
	ui.PointerMove(120, 20)
	if a, c, _ := ui.Selection("edit"); a == 0 && c == n {
		t.Fatalf("an ordinary drag still holds the double-click's selection")
	}
	ui.PointerUp(120, 20)
}

func TestShiftClickStillExtendsAndTextareasKeepTheirBehavior(t *testing.T) {
	ui, _ := textEditFixture(t, InputKind, "hello world")
	ui.AnimationTime = 10
	press(ui, 30, 20)
	ui.AnimationTime += 0.1
	ui.PointerDownWithModifiers(120, 20, Modifiers{Shift: true})
	ui.PointerUp(120, 20)
	if a, c, _ := ui.Selection("edit"); a == 0 && c == len("hello world") {
		t.Fatal("a shift-click selected all")
	}

	ui, w := textEditFixture(t, TextareaKind, "hello world\nsecond line")
	ui.AnimationTime = 10
	press(ui, 30, 20)
	ui.AnimationTime += 0.1
	press(ui, 30, 20)
	if a, c, _ := ui.Selection("edit"); a == 0 && c == len([]rune(w.Text)) {
		t.Fatal("a double-click in a textarea selected all")
	}
}
