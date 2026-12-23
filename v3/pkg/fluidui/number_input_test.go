package fluidui

import (
	"strings"
	"testing"
)

var testUnits = []NumberUnit{
	{Value: "px", Factor: 1}, {Value: "%", Precision: 1}, {Value: "rem", Step: .1, Precision: 3, Factor: 16},
}

type numberFixture struct {
	app           *UI
	field         *NumberInput
	changes       []NumberValue
	commits       []NumberValue
	x, y          float64
	input, bounds Rect
}

func newNumberFixture(t *testing.T, options NumberInputOptions) *numberFixture {
	t.Helper()
	f := &numberFixture{app: NewUI()}
	options.OnChange = func(v NumberValue) { f.changes = append(f.changes, v) }
	options.OnCommit = func(v NumberValue) { f.commits = append(f.commits, v) }
	field, err := f.app.AddNumberInput(func() NumberInputOptions {
		options.ID = "n"
		options.Flex = &FlexStyle{Width: Px(200), Height: Px(32)}
		return options
	}())
	if err != nil {
		t.Fatal(err)
	}
	f.field = field
	if err := f.app.Layout(Rect{W: 400, H: 200}); err != nil {
		t.Fatal(err)
	}
	b, ok := f.app.Bounds("n::input")
	if !ok || b.W <= 0 {
		t.Fatalf("no input bounds: %+v", b)
	}
	f.input = b
	f.x, f.y = b.X+b.W/2, b.Y+b.H/2
	return f
}

// drag presses at the middle of the field and moves through each horizontal offset.
func (f *numberFixture) drag(offsets ...float64) {
	f.app.PointerMove(f.x, f.y)
	f.app.PointerDown(f.x, f.y)
	for _, dx := range offsets {
		f.app.PointerMove(f.x+dx, f.y)
	}
}

func (f *numberFixture) release(dx float64) { f.app.PointerUp(f.x+dx, f.y) }

func TestNumberInputDragThresholdSeparatesAClick(t *testing.T) {
	f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 10, Unit: "px"}, Units: testUnits})
	f.drag(1, 2, numberDragThreshold)
	if len(f.changes) != 0 || f.app.Focused() == "n::input" {
		t.Fatalf("a small move acted: %v, focus %q", f.changes, f.app.Focused())
	}
	f.release(numberDragThreshold)
	if !f.field.Editing() || f.app.Focused() != "n::input" || f.field.Value().Number != 10 {
		t.Fatalf("a click must start typing: editing %v, focus %q, value %v", f.field.Editing(), f.app.Focused(), f.field.Value())
	}
	if w, _ := f.app.Lookup("n::input"); w.selectionAnchor != 0 || w.cursor != 2 {
		t.Fatalf("a click selects the number, got %d..%d", w.selectionAnchor, w.cursor)
	}
	if f.app.Cursor() != CursorText {
		t.Fatalf("typing shows a text cursor, got %v", f.app.Cursor())
	}
	// A second press in a field being typed in places the caret, and does not drag.
	f.drag(40)
	f.release(40)
	if len(f.changes) != 0 || !f.field.Editing() {
		t.Fatalf("drag in an edited field moved the value: %v", f.changes)
	}
}

func TestNumberInputDragChangesLiveAndCommitsOnce(t *testing.T) {
	f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 10, Unit: "px"}, Units: testUnits})
	f.app.PointerMove(f.x, f.y)
	if f.app.Cursor() != CursorEWResize {
		t.Fatalf("a field at rest offers a drag, got cursor %v", f.app.Cursor())
	}
	f.drag(4, 5, 6, 300)
	if f.app.Cursor() != CursorEWResize {
		t.Fatal("the cursor must not change when the pointer leaves the field")
	}
	// It counts from where it crossed the threshold, 3 pixels along.
	if len(f.commits) != 0 || len(f.changes) != 4 {
		t.Fatalf("changes %v commits %v", f.changes, f.commits)
	}
	f.release(300)
	want := NumberValue{Number: 307, Unit: "px"}
	if f.field.Value() != want || len(f.commits) != 1 || f.commits[0] != want {
		t.Fatalf("value %v commits %v", f.field.Value(), f.commits)
	}
	if f.field.Editing() || f.app.Cursor() == CursorText {
		t.Fatal("a drag does not start typing")
	}
	// The same field can be dragged again straight away.
	f.drag(5, 6)
	f.release(6)
	if len(f.commits) != 2 || f.field.Value().Number != 310 {
		t.Fatalf("second drag: %v", f.commits)
	}
}

// A pointer that reports little of its motion, one move for the whole drag, moved an
// empty width field to 0 and the button vanished: the drag counted from the move.
func TestNumberInputDragGoesAsFarAsThePointerHoweverFewTheMoves(t *testing.T) {
	for _, moves := range [][]float64{{240}, {120, 240}, {}} {
		f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Empty: true}, Units: testUnits, AllowEmpty: true, Placeholder: "auto"})
		f.drag(moves...)
		f.release(240)
		if got := f.field.Value(); got.Empty || got.Number != 237 {
			t.Fatalf("a 240 pixel drag in moves %v gave %v", moves, got)
		}
	}
	still := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Empty: true}, AllowEmpty: true})
	still.drag(3.4)
	still.release(3.4)
	if !still.field.Value().Empty || len(still.changes) != 0 {
		t.Fatalf("a drag of nothing wrote %v", still.changes)
	}
}

func TestNumberInputDragsUpAsWellAsRight(t *testing.T) {
	f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 10}})
	f.app.PointerDown(f.x, f.y)
	f.app.PointerMove(f.x, f.y-4)
	f.app.PointerMove(f.x, f.y-14)
	f.app.PointerUp(f.x, f.y-14)
	if f.field.Value().Number != 21 {
		t.Fatalf("up by 14, 11 past the threshold, gave %v", f.field.Value())
	}
}

func TestNumberInputDragModifiers(t *testing.T) {
	cases := []struct {
		name string
		mods Modifiers
		dx   float64
		want float64
	}{
		// The first 5 pixels are 2 past the threshold, before the modifier.
		{"plain", Modifiers{}, 5, 17},
		{"shift is coarse", Modifiers{Shift: true}, 5, 60}, // on its grid of 10
		{"alt is fine", Modifiers{Alt: true}, 5, 12.5},
		{"both cancel", Modifiers{Shift: true, Alt: true}, 5, 17},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 10}, Precision: 2})
			f.drag(5)
			f.app.SetPointerModifiers(c.mods)
			f.app.PointerMove(f.x+5+c.dx, f.y)
			f.release(5 + c.dx)
			if got := f.field.Value().Number; got != c.want {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
	t.Run("a modifier never jumps", func(t *testing.T) {
		f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 10}, Precision: 2})
		f.drag(5, 25) // 22 steps up
		f.app.SetPointerModifiers(Modifiers{Alt: true})
		f.app.PointerMove(f.x+26, f.y)
		f.release(26)
		if got := f.field.Value().Number; got != 32.1 {
			t.Fatalf("got %v", got)
		}
	})
	t.Run("alt stops at the precision", func(t *testing.T) {
		f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 10}})
		f.app.SetPointerModifiers(Modifiers{Alt: true})
		f.drag(5, 7)
		f.release(7)
		if got := f.field.Value().Number; got != 10 {
			t.Fatalf("integer field got %v", got)
		}
	})
}

func TestNumberInputDragRespectsRangeAndComesBackAtOnce(t *testing.T) {
	f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 95}, Min: NumberLimit(0), Max: NumberLimit(100)})
	// 100 stops over 200 pixels is 2 pixels a step.
	f.drag(5, 25, 500, 490)
	f.release(490)
	if got := f.field.Value().Number; got != 95 {
		t.Fatalf("coming back from past the limit gave %v", got)
	}
	short := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: .5}, Min: NumberLimit(0), Max: NumberLimit(1), Step: .05})
	short.drag(5, 25)
	short.release(25)
	if got := short.field.Value().Number; got != .6 {
		t.Fatalf("a short range moves slower, got %v", got)
	}
}

func TestNumberInputEscapeRestoresDrag(t *testing.T) {
	f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 10, Unit: "px"}, Units: testUnits})
	f.drag(4, 30)
	f.app.KeyDown(KeyEscape, false)
	if f.field.Value().Number != 10 {
		t.Fatalf("value %v", f.field.Value())
	}
	if w, _ := f.app.Lookup("n::input"); w.Text != "10" {
		t.Fatalf("text %q", w.Text)
	}
	if last := f.changes[len(f.changes)-1]; last.Number != 10 || len(f.commits) != 1 || f.commits[0].Number != 10 {
		t.Fatalf("changes %v commits %v", f.changes, f.commits)
	}
	f.release(30)
	f.app.PointerMove(0, 0)
	if len(f.commits) != 1 || f.app.numberDrag != nil {
		t.Fatalf("the release after Escape acted: %v", f.commits)
	}
}

func TestNumberInputCancelledPointerRestoresDrag(t *testing.T) {
	f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 10}})
	f.drag(4, 30)
	f.app.CancelPointer()
	if f.field.Value().Number != 10 || f.app.numberDrag != nil {
		t.Fatalf("value %v", f.field.Value())
	}
}

func TestNumberInputRemovalMidDragLeavesNothingBehind(t *testing.T) {
	f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 10}})
	f.drag(4, 30)
	if err := f.app.Remove("n"); err != nil {
		t.Fatal(err)
	}
	if f.app.numberDrag != nil || f.app.Cursor() == CursorEWResize {
		t.Fatal("a removed field still holds the drag")
	}
}

func TestNumberInputArrowKeys(t *testing.T) {
	f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 10, Unit: "px"}, Units: testUnits, Min: NumberLimit(0), Max: NumberLimit(100), Precision: 1})
	f.app.KeyDown(KeyTab, false)
	if f.app.Focused() != "n::input" || f.field.Editing() {
		t.Fatalf("focus %q editing %v", f.app.Focused(), f.field.Editing())
	}
	steps := []struct {
		key  Key
		mods Modifiers
		want float64
	}{
		{KeyUp, Modifiers{}, 11}, {KeyDown, Modifiers{}, 10},
		{KeyUp, Modifiers{Shift: true}, 20}, {KeyDown, Modifiers{Shift: true}, 10},
		{KeyUp, Modifiers{Alt: true}, 10.1}, {KeyDown, Modifiers{Alt: true}, 10},
		{KeyPageUp, Modifiers{}, 20}, {KeyPageDown, Modifiers{}, 10},
		{KeyEnd, Modifiers{}, 100}, {KeyUp, Modifiers{}, 100}, {KeyHome, Modifiers{}, 0}, {KeyDown, Modifiers{}, 0},
	}
	for i, s := range steps {
		if err := f.app.KeyDownWithModifiers(s.key, s.mods); err != nil {
			t.Fatal(err)
		}
		if got := f.field.Value().Number; got != s.want {
			t.Fatalf("step %d: got %v, want %v", i, got, s.want)
		}
	}
	if len(f.commits) != 10 { // the two presses against a limit change nothing
		t.Fatalf("each press is a gesture: %v", f.commits)
	}
}

func typeInto(t *testing.T, f *numberFixture, text string) {
	t.Helper()
	if err := f.app.Focus("n::input"); err != nil {
		t.Fatal(err)
	}
	f.app.TextInput(text)
}

func TestNumberInputTyping(t *testing.T) {
	cases := []struct {
		name, typed string
		want        NumberValue
	}{
		{"number", "42", NumberValue{Number: 42, Unit: "px"}},
		{"maths", "10+5", NumberValue{Number: 15, Unit: "px"}},
		{"precedence and brackets", "(2+3)*4-1", NumberValue{Number: 19, Unit: "px"}},
		{"power", "2^3", NumberValue{Number: 8, Unit: "px"}},
		{"relative", "*2", NumberValue{Number: 24, Unit: "px"}},
		{"negative", "-5", NumberValue{Number: -5, Unit: "px"}},
		{"a typed unit switches", "2rem", NumberValue{Number: 2, Unit: "rem"}},
		{"percent is a unit", "50%", NumberValue{Number: 50, Unit: "%"}},
		{"mixed units convert", "1rem+8px", NumberValue{Number: 1.5, Unit: "rem"}},
		{"rounds to precision", "1/3rem", NumberValue{Number: .333, Unit: "rem"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 12, Unit: "px"}, Units: testUnits})
			typeInto(t, f, c.typed)
			if !f.field.Editing() || len(f.changes) != 0 {
				t.Fatalf("typing must wait for commit: %v", f.changes)
			}
			f.app.KeyDown(KeyEnter, false)
			if f.field.Value() != c.want || len(f.commits) != 1 {
				t.Fatalf("value %v, commits %v", f.field.Value(), f.commits)
			}
		})
	}
}

func TestNumberInputTypedTextThatIsNoValue(t *testing.T) {
	for _, typed := range []string{"12em", "1rem+1%", "calc(100% - 8px)", "1/0", "((", "8px 16px"} {
		f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 12, Unit: "px"}, Units: testUnits})
		typeInto(t, f, typed)
		f.app.KeyDown(KeyEnter, false)
		w, _ := f.app.Lookup("n::input")
		if !w.Invalid || w.Text != typed || f.field.Value().Number != 12 || len(f.commits) != 0 {
			t.Fatalf("%q: invalid %v text %q value %v", typed, w.Invalid, w.Text, f.field.Value())
		}
		f.app.KeyDown(KeyEscape, false)
		if w.Invalid || w.Text != "12" || f.app.Focused() != "n::input" {
			t.Fatalf("%q: Escape left invalid %v text %q focus %q", typed, w.Invalid, w.Text, f.app.Focused())
		}
	}
	var taken string
	f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 12, Unit: "px"}, Units: testUnits,
		OnText: func(text string) bool { taken = text; return true }})
	typeInto(t, f, "calc(100% - 8px)")
	f.app.Blur()
	if taken != "calc(100% - 8px)" || len(f.commits) != 0 {
		t.Fatalf("taken %q", taken)
	}
}

func TestNumberInputEscapeRestoresTyping(t *testing.T) {
	f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 12, Unit: "px"}, Units: testUnits})
	typeInto(t, f, "99")
	f.app.KeyDown(KeyEscape, false)
	w, _ := f.app.Lookup("n::input")
	if w.Text != "12" || f.field.Editing() || f.app.Focused() != "n::input" || len(f.changes) != 0 {
		t.Fatalf("text %q editing %v focus %q", w.Text, f.field.Editing(), f.app.Focused())
	}
	f.app.KeyDown(KeyEscape, false)
	if f.app.Focused() != "" {
		t.Fatal("a second Escape leaves the field, as in any other")
	}
}

func TestNumberInputBlurCommitsTyping(t *testing.T) {
	f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 12, Unit: "px"}, Units: testUnits})
	typeInto(t, f, "20")
	f.app.Blur()
	if f.field.Value().Number != 20 || len(f.commits) != 1 || f.field.Editing() {
		t.Fatalf("value %v commits %v", f.field.Value(), f.commits)
	}
}

func TestNumberInputArrowsTakeWhatWasTyped(t *testing.T) {
	f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 12, Unit: "px"}, Units: testUnits})
	typeInto(t, f, "20")
	f.app.KeyDown(KeyUp, false)
	if f.field.Value().Number != 21 {
		t.Fatalf("value %v", f.field.Value())
	}
}

func TestNumberInputWheel(t *testing.T) {
	scroller := func(t *testing.T) (*numberFixture, *Widget) {
		f := &numberFixture{app: NewUI()}
		area := &Widget{ID: "area", Kind: ScrollAreaKind, Bounds: Rect{W: 300, H: 100}, ContentHeight: 600}
		addWidget(t, f.app, area)
		field, err := f.app.AddNumberInput(NumberInputOptions{ID: "n", Parent: "area", Value: NumberValue{Number: 10}, Flex: &FlexStyle{Width: Px(200), Height: Px(32)},
			OnChange: func(v NumberValue) { f.changes = append(f.changes, v) }, OnCommit: func(v NumberValue) { f.commits = append(f.commits, v) }})
		if err != nil {
			t.Fatal(err)
		}
		f.field = field
		if err := f.app.Layout(Rect{W: 400, H: 200}); err != nil {
			t.Fatal(err)
		}
		b, _ := f.app.Bounds("n::input")
		f.x, f.y = b.X+b.W/2, b.Y+b.H/2
		f.app.PointerMove(f.x, f.y)
		return f, area
	}
	wheel := func(f *numberFixture, dy float64, mods Modifiers) bool {
		return f.app.HandleScroll(ScrollInput{X: f.x, Y: f.y, DeltaY: dy, Modifiers: mods})
	}
	t.Run("a field that is not focused leaves the wheel to its panel", func(t *testing.T) {
		f, _ := scroller(t)
		if !wheel(f, 40, Modifiers{}) {
			t.Fatal("the panel took no wheel")
		}
		if f.field.Value().Number != 10 {
			t.Fatalf("value %v", f.field.Value())
		}
	})
	t.Run("focused steps, up is more", func(t *testing.T) {
		f, area := scroller(t)
		f.app.Focus("n::input")
		wheel(f, -40, Modifiers{})
		if f.field.Value().Number != 11 || area.ScrollY != 0 {
			t.Fatalf("value %v, scrolled %v", f.field.Value(), area.ScrollY)
		}
		wheel(f, 40, Modifiers{Shift: true})
		if f.field.Value().Number != 1 {
			t.Fatalf("shift value %v", f.field.Value())
		}
		if len(f.commits) != 2 {
			t.Fatalf("commits %v", f.commits)
		}
	})
	t.Run("control over a field that is not focused", func(t *testing.T) {
		f, _ := scroller(t)
		wheel(f, -40, Modifiers{Control: true})
		if f.field.Value().Number != 11 || f.app.Focused() != "" {
			t.Fatalf("value %v focus %q", f.field.Value(), f.app.Focused())
		}
	})
	t.Run("shift can arrive as a sideways wheel", func(t *testing.T) {
		f, _ := scroller(t)
		f.app.Focus("n::input")
		f.app.HandleScroll(ScrollInput{X: f.x, Y: f.y, DeltaX: -40, Modifiers: Modifiers{Shift: true}})
		if f.field.Value().Number != 20 {
			t.Fatalf("value %v", f.field.Value())
		}
	})
	t.Run("precise scrolling builds up", func(t *testing.T) {
		f, _ := scroller(t)
		f.app.Focus("n::input")
		for range 5 {
			f.app.HandleScroll(ScrollInput{X: f.x, Y: f.y, DeltaY: -10, Precise: true})
		}
		if f.field.Value().Number != 12 {
			t.Fatalf("value %v", f.field.Value())
		}
	})
}

func TestNumberInputScrollKeepsGoingOverAFocusedField(t *testing.T) {
	f := &numberFixture{app: NewUI()}
	area := &Widget{ID: "area", Kind: ScrollAreaKind, Bounds: Rect{W: 300, H: 100}, ContentHeight: 900}
	addWidget(t, f.app, area)
	field, err := f.app.AddNumberInput(NumberInputOptions{ID: "n", Parent: "area", Value: NumberValue{Number: 10}, Flex: &FlexStyle{Position: Absolute, Top: Px(60), Width: Px(200), Height: Px(32)}})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.app.Layout(Rect{W: 400, H: 200}); err != nil {
		t.Fatal(err)
	}
	if err := f.app.Focus("n::input"); err != nil {
		t.Fatal(err)
	}
	// A scroll that starts on the panel stays with it as the field comes under the pointer.
	f.app.PointerMove(250, 10)
	for range 4 {
		f.app.HandleScroll(ScrollInput{X: 250, Y: 10, DeltaY: 20, Precise: true})
	}
	if field.Value().Number != 10 {
		t.Fatalf("the wheel was taken from the panel: %v", field.Value())
	}
}

func TestNumberInputUnitDropdown(t *testing.T) {
	f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 32, Unit: "px"}, Units: testUnits})
	unit, _ := f.app.Lookup("n::unit")
	if unit.Kind != SelectKind || unit.Choice != "px" || len(unit.Options) != 3 {
		t.Fatalf("unit %+v", unit)
	}
	unit.Choice = "rem"
	f.app.emit(unit, Change, "rem")
	if want := (NumberValue{Number: 2, Unit: "rem"}); f.field.Value() != want || len(f.commits) != 1 {
		t.Fatalf("value %v", f.field.Value())
	}
	// A unit with no factor keeps the number.
	unit.Choice = "%"
	f.app.emit(unit, Change, "%")
	if want := (NumberValue{Number: 2, Unit: "%"}); f.field.Value() != want {
		t.Fatalf("value %v", f.field.Value())
	}
	// Each unit moves by its own step.
	f.app.Focus("n::input")
	unit.Choice = "rem"
	f.app.emit(unit, Change, "rem")
	f.app.KeyDown(KeyUp, false)
	if f.field.Value().Number != 2.1 {
		t.Fatalf("value %v", f.field.Value())
	}
}

func TestNumberInputSuffixOnly(t *testing.T) {
	f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: .3}, Suffix: "s", Step: .05, Min: NumberLimit(0)})
	if _, ok := f.app.Lookup("n::unit"); ok {
		t.Fatal("a fixed unit has no dropdown")
	}
	suffix, ok := f.app.Lookup("n::suffix")
	if !ok || suffix.Text != "s" {
		t.Fatalf("suffix %+v", suffix)
	}
	if f.field.Value().String() != "0.3s" {
		t.Fatalf("value %q", f.field.Value().String())
	}
	typeInto(t, f, ".5s")
	f.app.KeyDown(KeyEnter, false)
	if f.field.Value().Number != .5 {
		t.Fatalf("value %v", f.field.Value())
	}
	f.app.Focus("n::input")
	f.app.KeyDown(KeyDown, false)
	if f.field.Value().Number != .45 {
		t.Fatalf("value %v", f.field.Value())
	}
}

func TestNumberInputKeyword(t *testing.T) {
	f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Keyword: "auto"}, Units: testUnits, Keywords: []string{"auto"}, Default: 100})
	input, _ := f.app.Lookup("n::input")
	unit, _ := f.app.Lookup("n::unit")
	if !input.Disabled || input.Text != "" || unit.Choice != "auto" || len(unit.Options) != 4 {
		t.Fatalf("keyword shows disabled %v text %q choice %q", input.Disabled, input.Text, unit.Choice)
	}
	if !f.app.Enabled("n::unit") {
		t.Fatal("the dropdown is the way back from a keyword")
	}
	// A disabled number takes neither a drag nor keys.
	f.drag(4, 30)
	f.release(30)
	if len(f.changes) != 0 {
		t.Fatalf("keyword moved: %v", f.changes)
	}
	unit.Choice = "px"
	f.app.emit(unit, Change, "px")
	if want := (NumberValue{Number: 100, Unit: "px"}); f.field.Value() != want || input.Disabled {
		t.Fatalf("value %v disabled %v", f.field.Value(), input.Disabled)
	}
	f.app.Focus("n::input")
	f.app.KeyDown(KeyUp, false)
	unit.Choice = "auto"
	f.app.emit(unit, Change, "auto")
	if f.field.Value().Keyword != "auto" || !input.Disabled || f.field.Value().String() != "auto" {
		t.Fatalf("value %v", f.field.Value())
	}
	unit.Choice = "px"
	f.app.emit(unit, Change, "px")
	if f.field.Value().Number != 101 {
		t.Fatalf("the number comes back: %v", f.field.Value())
	}
	f.app.Blur()
	typeInto(t, f, "auto")
	f.app.KeyDown(KeyEnter, false)
	if f.field.Value().Keyword != "auto" {
		t.Fatalf("typed keyword: %v", f.field.Value())
	}
}

func TestNumberInputKeywordWithoutUnits(t *testing.T) {
	f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 4}, Keywords: []string{"none"}})
	unit, ok := f.app.Lookup("n::unit")
	if !ok || unit.Choice != numberPlainChoice || len(unit.Options) != 2 {
		t.Fatalf("unit %+v", unit)
	}
	unit.Choice = "none"
	f.app.emit(unit, Change, "none")
	unit.Choice = numberPlainChoice
	f.app.emit(unit, Change, numberPlainChoice)
	if f.field.Value().Number != 4 || f.field.Value().Keyword != "" {
		t.Fatalf("value %v", f.field.Value())
	}
}

func TestNumberInputEmpty(t *testing.T) {
	f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Empty: true}, Units: testUnits, AllowEmpty: true, Default: 8, Placeholder: "8px"})
	f.drag(4, 9)
	f.release(9)
	if want := (NumberValue{Number: 14, Unit: "px"}); f.field.Value() != want {
		t.Fatalf("value %v", f.field.Value())
	}
	if err := f.app.Focus("n::input"); err != nil {
		t.Fatal(err)
	}
	f.app.KeyDown(KeyBackspace, false)
	f.app.Blur()
	if !f.field.Value().Empty || f.field.Value().String() != "" {
		t.Fatalf("value %v", f.field.Value())
	}
	closed := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 3}})
	closed.app.Focus("n::input")
	closed.app.KeyDown(KeyBackspace, false)
	closed.app.Blur()
	if w, _ := closed.app.Lookup("n::input"); closed.field.Value().Number != 3 || w.Text != "3" {
		t.Fatalf("value %v text %q", closed.field.Value(), w.Text)
	}
}

func TestNumberInputSetValueIsQuiet(t *testing.T) {
	f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 1, Unit: "px"}, Units: testUnits, Keywords: []string{"auto"}})
	if err := f.field.SetValue(NumberValue{Number: 2, Unit: "rem"}); err != nil {
		t.Fatal(err)
	}
	if w, _ := f.app.Lookup("n::input"); w.Text != "2" || len(f.changes)+len(f.commits) != 0 {
		t.Fatalf("text %q", w.Text)
	}
	if err := f.field.SetValue(NumberValue{Number: 2, Unit: "vh"}); err == nil {
		t.Fatal("an unknown unit was accepted")
	}
	if err := f.field.SetValue(NumberValue{Keyword: "none"}); err == nil {
		t.Fatal("an unknown keyword was accepted")
	}
	if err := f.field.SetValue(NumberValue{Empty: true}); err == nil {
		t.Fatal("empty was accepted without AllowEmpty")
	}
}

func TestNumberInputRejectsBadOptions(t *testing.T) {
	for name, options := range map[string]NumberInputOptions{
		"unit and suffix": {Units: testUnits, Suffix: "s"},
		"repeated unit":   {Units: []NumberUnit{{Value: "px"}, {Value: "px"}}},
		"keyword as unit": {Units: testUnits, Keywords: []string{"px"}},
		"range":           {Min: NumberLimit(2), Max: NumberLimit(1)},
		"step":            {Step: -1},
		"unknown value":   {Value: NumberValue{Unit: "vh"}, Units: testUnits},
	} {
		if err := idNewNumberInput("n", options).Err(); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if err := idNewNumberInput("", NumberInputOptions{}).Err(); err == nil {
		t.Error("no id was accepted")
	}
}

func TestParseNumberValue(t *testing.T) {
	keywords := []string{"auto"}
	for text, want := range map[string]NumberValue{
		"12px": {Number: 12, Unit: "px"}, " 1.5rem ": {Number: 1.5, Unit: "rem"}, ".5%": {Number: .5, Unit: "%"},
		"-4px": {Number: -4, Unit: "px"}, "200": {Number: 200}, "auto": {Keyword: "auto"}, "": {Empty: true},
	} {
		got, ok := ParseNumberValue(text, testUnits, keywords)
		if !ok || got != want {
			t.Errorf("%q: %v %v", text, got, ok)
		}
	}
	for _, text := range []string{"calc(100% - 8px)", "8px 16px", "var(--x)", "{{ size }}", "12em", "12 px", "12PX", "px", "1e3px", "Auto"} {
		if got, ok := ParseNumberValue(text, testUnits, keywords); ok {
			t.Errorf("%q read as %v", text, got)
		}
	}
	for _, v := range []NumberValue{{Number: 12, Unit: "px"}, {Number: .25, Unit: "rem"}, {Keyword: "auto"}, {Empty: true}} {
		if back, ok := ParseNumberValue(v.String(), testUnits, keywords); !ok || back != v {
			t.Errorf("%v came back as %v", v, back)
		}
	}
}

func TestNumberInputSpinButtonSemantics(t *testing.T) {
	f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 10, Unit: "px"}, Units: testUnits, Keywords: []string{"auto"},
		Min: NumberLimit(0), Max: NumberLimit(100), Label: "Width"})
	node := accessibleNode(t, f.app, "n::input")
	if node.Role != AccessibilitySpinButton || node.Name != "Width" || node.Range == nil || *node.Range != (AccessibilityRange{0, 100, 10}) || node.ValueText != "10 px" {
		t.Fatalf("node %+v", node)
	}
	if node.Text == nil || node.Text.Value != "10" {
		t.Fatalf("a spin button stays editable text: %+v", node.Text)
	}
	if !f.app.PerformAccessibilityAction(node.ID, AccessibilityIncrement) || f.field.Value().Number != 11 {
		t.Fatalf("increment gave %v", f.field.Value())
	}
	if !f.app.PerformAccessibilityAction(node.ID, AccessibilityDecrement) || f.field.Value().Number != 10 {
		t.Fatalf("decrement gave %v", f.field.Value())
	}
	if !f.app.PerformAccessibilityRequest(AccessibilityRequest{ID: node.ID, Action: AccessibilitySetValue, Value: 42}) || f.field.Value().Number != 42 {
		t.Fatalf("set value gave %v", f.field.Value())
	}
	if f.app.PerformAccessibilityRequest(AccessibilityRequest{ID: node.ID, Action: AccessibilitySetValue, Value: 420}) {
		t.Fatal("a value out of range was accepted")
	}
	if len(f.commits) != 3 {
		t.Fatalf("commits %v", f.commits)
	}
	if unit := accessibleNode(t, f.app, "n::unit"); unit.Role != AccessibilityComboBox || !strings.Contains(unit.Name, "Width") {
		t.Fatalf("unit %+v", unit)
	}
	if err := f.field.SetValue(NumberValue{Keyword: "auto"}); err != nil {
		t.Fatal(err)
	}
	keyword := accessibleNode(t, f.app, "n::input")
	if keyword.Range != nil || keyword.ValueText != "auto" || keyword.Actions&AccessibilityIncrement != 0 {
		t.Fatalf("keyword %+v", keyword)
	}
	unbounded := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 3}})
	if r := accessibleNode(t, unbounded.app, "n::input").Range; r == nil || r.Min >= r.Max || r.Value != 3 {
		t.Fatalf("unbounded %+v", r)
	}
}

func TestNumberInputAltDragsAFieldBeingTypedIn(t *testing.T) {
	f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 10}})
	f.drag()
	f.release(0)
	if !f.field.Editing() {
		t.Fatal("no click")
	}
	f.app.SetPointerModifiers(Modifiers{Alt: true})
	f.drag(4)
	f.app.SetPointerModifiers(Modifiers{})
	f.app.PointerMove(f.x+14, f.y)
	f.release(14)
	if f.field.Value().Number != 20 || f.field.Editing() {
		t.Fatalf("value %v editing %v", f.field.Value(), f.field.Editing())
	}
}

func TestNumberInputPressLeavesAnOverlayElsewhereToClose(t *testing.T) {
	f := newNumberFixture(t, NumberInputOptions{Value: NumberValue{Number: 10}})
	popover := &Widget{ID: "p", Kind: PopoverKind, Open: true, Bounds: Rect{X: 300, Y: 100, W: 80, H: 80}}
	addWidget(t, f.app, popover)
	if err := f.app.Layout(Rect{W: 400, H: 200}); err != nil {
		t.Fatal(err)
	}
	if f.app.topOverlay() != popover {
		t.Fatal("no overlay")
	}
	f.drag()
	f.release(0)
	if f.app.topOverlay() == popover {
		t.Fatal("the press did not reach the overlay")
	}
}
