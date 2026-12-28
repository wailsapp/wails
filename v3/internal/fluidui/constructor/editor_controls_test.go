package constructor

import (
	"strconv"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func styleEditor(t *testing.T) *Editor {
	t.Helper()
	e := editorFixture(t)
	e.selectNode("heading")
	e.inspectorTab, e.inspectorDirty = "Style", true
	e.Tick()
	return e
}

func pressAction(t *testing.T, e *Editor, id string) {
	t.Helper()
	activateInspectorAction(t, e, id)
	e.Tick()
}

// numberField is the field of a number control, focused, with the panel laid out.
func numberField(t *testing.T, e *Editor, id string) fluidui.Rect {
	t.Helper()
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	b, ok := e.UI.Bounds(id + "::input")
	if !ok {
		t.Fatalf("no number field %s; status %s", id, e.Status)
	}
	return b
}

func writeStyle(t *testing.T, e *Editor, key, value string) {
	t.Helper()
	if err := e.Document.Update("heading", "Set", func(n *viewdoc.Node) {
		if n.Style == nil {
			n.Style = map[string]string{}
		}
		n.Style[key] = value
	}); err != nil {
		t.Fatal(err)
	}
	e.inspectorDirty = true
	e.Tick()
}

func TestWhatTheControlCanShow(t *testing.T) {
	for _, test := range []struct {
		key, text string
		ok        bool
	}{
		{"width", "8px", true}, {"width", "50%", true}, {"width", "1.5rem", true}, {"width", "", true}, {"width", "auto", true}, {"width", "200", true},
		{"width", "calc(100% - 8px)", false}, {"width", "var(--w-size)", false}, {"width", "{{ size }}", false}, {"width", "2vh", false},
		{"padding", "8px 16px", false}, {"padding", "50%", false}, {"padding", "auto", false}, {"margin", "auto", true}, {"margin-top", "auto", false},
		{"margin", "-4px", true}, {"border-radius", "6px", true}, {"flex", "1", false},
	} {
		if _, _, ok := numberOptions(styleField(test.key), test.text); ok != test.ok {
			t.Errorf("%s %q: %v", test.key, test.text, ok)
		}
	}
}

// Each unit offered is one the validator accepts on that name, as a whole value.
func TestEveryUnitOfferedIsOneTheRendererReads(t *testing.T) {
	for _, key := range viewdoc.StyleProperties() {
		options, ok := measureOptions(key)
		if !ok {
			continue
		}
		for _, unit := range options.Units {
			node := &viewdoc.Node{ID: "n", Type: "button", Style: map[string]string{key: "2" + unit.Value}}
			if issues := viewdoc.ValidateNode(node); len(issues) != 0 {
				t.Errorf("%s in %s: %v", key, unit.Value, issues)
			}
		}
		for _, keyword := range options.Keywords {
			node := &viewdoc.Node{ID: "n", Type: "button", Style: map[string]string{key: keyword}}
			if issues := viewdoc.ValidateNode(node); len(issues) != 0 {
				t.Errorf("%s as %s: %v", key, keyword, issues)
			}
		}
	}
}

func TestAPanelFullOfNumbersChangesNothing(t *testing.T) {
	e := styleEditor(t)
	for key, value := range map[string]string{"width": "12.50px", "height": "200", "min-width": "050%", "padding": ".5rem", "gap": "calc(1px + 2px)"} {
		writeStyle(t, e, key, value)
	}
	before := e.Document.Node("heading").Style
	undo := len(e.Document.undo)
	e.inspectorDirty = true
	e.Tick()
	e.UI.Blur()
	e.Tick()
	after := e.Document.Node("heading").Style
	if len(e.Document.undo) != undo {
		t.Fatal("looking at a value wrote it")
	}
	for key, value := range before {
		if after[key] != value {
			t.Fatalf("%s went from %q to %q", key, value, after[key])
		}
	}
}

func TestEachStyleHasTheControlThatSuitsIt(t *testing.T) {
	e := styleEditor(t)
	for id, kind := range map[string]fluidui.Kind{
		"style:width":           fluidui.InputGroupKind,
		"style:width::input":    fluidui.InputKind,
		"style:width::unit":     fluidui.SelectKind,
		"style:padding::unit":   fluidui.SelectKind,
		"style:opacity:slider":  fluidui.SliderKind,
		"style:opacity::input":  fluidui.InputKind,
		"style:font-weight":     fluidui.SelectKind,
		"style:align-items":     fluidui.SelectKind,
		"style:justify-content": fluidui.SelectKind,
		"style:color:swatch":    fluidui.CustomKind,
	} {
		w, ok := e.UI.Lookup(id)
		if !ok {
			t.Fatalf("%s is missing", id)
		}
		if w.Kind != kind {
			t.Fatalf("%s is a %v", id, w.Kind)
		}
	}
}

func TestAStepIsOneEditThatCanBeUndone(t *testing.T) {
	e := styleEditor(t)
	writeStyle(t, e, "width", "100px")
	before := len(e.Document.undo)
	if !e.UI.FocusWidget("style:width::input") {
		t.Fatal("no field")
	}
	e.UI.KeyDown(fluidui.KeyUp, false)
	e.Tick()
	if got := e.Document.Node("heading").Style["width"]; got != "101px" {
		t.Fatalf("width %q", got)
	}
	if len(e.Document.undo) != before+1 {
		t.Fatalf("%d edits", len(e.Document.undo)-before)
	}
	if !e.Document.Undo() || e.Document.Node("heading").Style["width"] != "100px" {
		t.Fatal("the step could not be undone")
	}
}

func TestArrowKeysStepAField(t *testing.T) {
	e := styleEditor(t)
	if !e.UI.FocusWidget("style:height::input") {
		t.Fatal("no field")
	}
	if err := e.UI.KeyDownWithModifiers(fluidui.KeyUp, fluidui.Modifiers{Shift: true}); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if got := e.Document.Node("heading").Style["height"]; got != "10px" {
		t.Fatalf("height %q", got)
	}
	if e.UI.Focused() != "style:height::input" {
		t.Fatalf("focus went to %q", e.UI.Focused())
	}
}

func TestADragIsOneEditAndTheCanvasFollows(t *testing.T) {
	e := styleEditor(t)
	writeStyle(t, e, "width", "100px")
	before := len(e.Document.undo)
	b := numberField(t, e, "style:width")
	x, y := b.X+b.W/2, b.Y+b.H/2
	e.UI.PointerMove(x, y)
	e.UI.PointerDown(x, y)
	for _, dx := range []float64{5, 15, 25, 45} {
		e.UI.PointerMove(x+dx, y)
		e.Tick()
		if want := strconv.Itoa(100+int(dx)-3) + "px"; e.Document.Node("heading").Style["width"] != want {
			t.Fatalf("at %v the document has %q, want %q", dx, e.Document.Node("heading").Style["width"], want)
		}
	}
	if !e.UI.Enabled("style:width::input") {
		t.Fatal("the panel went from under the drag")
	}
	e.UI.PointerUp(x+45, y)
	e.Tick()
	if got := e.Document.Node("heading").Style["width"]; got != "142px" { // 45 less the threshold
		t.Fatalf("width %q", got)
	}
	if len(e.Document.undo) != before+1 {
		t.Fatalf("one drag made %d edits", len(e.Document.undo)-before)
	}
	if !e.Document.Undo() || e.Document.Node("heading").Style["width"] != "100px" {
		t.Fatal("the drag could not be undone as one")
	}
	if !e.Document.Redo() || e.Document.Node("heading").Style["width"] != "142px" {
		t.Fatal("the drag could not be redone as one")
	}
}

func TestEscapeLeavesNoEditBehind(t *testing.T) {
	e := styleEditor(t)
	writeStyle(t, e, "width", "100px")
	before := len(e.Document.undo)
	b := numberField(t, e, "style:width")
	x, y := b.X+b.W/2, b.Y+b.H/2
	e.UI.PointerDown(x, y)
	e.UI.PointerMove(x+5, y)
	e.UI.PointerMove(x+40, y)
	e.Tick()
	e.UI.KeyDown(fluidui.KeyEscape, false)
	e.UI.PointerUp(x+40, y)
	e.Tick()
	if got := e.Document.Node("heading").Style["width"]; got != "100px" || len(e.Document.undo) != before {
		t.Fatalf("width %q, %d edits", got, len(e.Document.undo)-before)
	}
}

func TestTwoDragsAreTwoEdits(t *testing.T) {
	e := styleEditor(t)
	writeStyle(t, e, "width", "100px")
	before := len(e.Document.undo)
	for range 2 {
		b := numberField(t, e, "style:width")
		x, y := b.X+b.W/2, b.Y+b.H/2
		e.UI.PointerDown(x, y)
		e.UI.PointerMove(x+5, y)
		e.UI.PointerMove(x+10, y)
		e.UI.PointerUp(x+10, y)
		e.Tick()
	}
	if len(e.Document.undo) != before+2 {
		t.Fatalf("%d edits", len(e.Document.undo)-before)
	}
}

// The toolbar's Undo goes back past a drag and the field shows it.
func TestUndoComesBackToTheField(t *testing.T) {
	e := styleEditor(t)
	writeStyle(t, e, "width", "100px")
	b := numberField(t, e, "style:width")
	x, y := b.X+b.W/2, b.Y+b.H/2
	e.UI.PointerDown(x, y)
	e.UI.PointerMove(x+5, y)
	e.UI.PointerMove(x+25, y)
	e.UI.PointerUp(x+25, y)
	e.Tick()
	e.UI.Blur()
	if !e.documentShortcut(fluidui.KeyZ, false) {
		t.Fatal("no undo")
	}
	e.Tick()
	if w, _ := e.UI.Lookup("style:width::input"); w.Text != "100" {
		t.Fatalf("the field shows %q", w.Text)
	}
}

func TestChoosingAUnitIsOneEditThatConverts(t *testing.T) {
	e := styleEditor(t)
	writeStyle(t, e, "width", "32px")
	before := len(e.Document.undo)
	unit, ok := e.UI.Lookup("style:width::unit")
	if !ok {
		t.Fatal("no unit")
	}
	unit.Choice = "rem"
	unit.OnEvent(fluidui.Event{Type: fluidui.Change, Value: "rem"})
	e.Tick()
	if got := e.Document.Node("heading").Style["width"]; got != "2rem" || len(e.Document.undo) != before+1 {
		t.Fatalf("width %q, %d edits", got, len(e.Document.undo)-before)
	}
}

func TestAValueTheControlCannotShowStaysText(t *testing.T) {
	e := styleEditor(t)
	const written = "calc(100% - 8px)"
	writeStyle(t, e, "width", written)
	w, ok := e.UI.Lookup("style:width")
	if !ok || w.Kind != fluidui.InputKind || w.Text != written {
		t.Fatalf("%+v", w)
	}
	if _, ok := e.UI.Lookup("style:width::input"); ok {
		t.Fatal("the number control stands over text it would lose")
	}
	if got := e.Document.Node("heading").Style["width"]; got != written {
		t.Fatalf("width %q", got)
	}
	// Saying something the control can show gets the control back.
	if !e.UI.FocusWidget("style:width") {
		t.Fatal("no field")
	}
	e.UI.KeyDownWithModifiers(fluidui.KeyA, fluidui.Modifiers{Meta: true})
	e.UI.TextInput("40px")
	e.UI.Blur()
	e.Tick()
	if w, ok := e.UI.Lookup("style:width"); !ok || w.Kind != fluidui.InputGroupKind {
		t.Fatalf("%+v", w)
	}
	if got := e.Document.Node("heading").Style["width"]; got != "40px" {
		t.Fatalf("width %q", got)
	}
}

func TestTypingWhatTheControlCannotShowKeepsIt(t *testing.T) {
	e := styleEditor(t)
	writeStyle(t, e, "padding", "8px")
	if !e.UI.FocusWidget("style:padding::input") {
		t.Fatal("no field")
	}
	e.UI.TextInput("8px 16px")
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if got := e.Document.Node("heading").Style["padding"]; got != "8px 16px" {
		t.Fatalf("padding %q", got)
	}
	if w, ok := e.UI.Lookup("style:padding"); !ok || w.Kind != fluidui.InputKind || w.Text != "8px 16px" {
		t.Fatalf("%+v", w)
	}
	if e.UI.Focused() != "style:padding" {
		t.Fatalf("focus went to %q", e.UI.Focused())
	}
}

func TestMathsAndAUnitCanBeTyped(t *testing.T) {
	e := styleEditor(t)
	writeStyle(t, e, "width", "10px")
	if !e.UI.FocusWidget("style:width::input") {
		t.Fatal("no field")
	}
	e.UI.TextInput("10+5")
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if got := e.Document.Node("heading").Style["width"]; got != "15px" {
		t.Fatalf("width %q", got)
	}
	e.UI.TextInput("2rem")
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if got := e.Document.Node("heading").Style["width"]; got != "2rem" {
		t.Fatalf("width %q", got)
	}
}

func TestClearingAFieldTakesTheStyleOut(t *testing.T) {
	e := styleEditor(t)
	writeStyle(t, e, "width", "10px")
	if !e.UI.FocusWidget("style:width::input") {
		t.Fatal("no field")
	}
	e.UI.KeyDown(fluidui.KeyBackspace, false)
	e.UI.Blur()
	e.Tick()
	if got, ok := e.Document.Node("heading").Style["width"]; ok {
		t.Fatalf("width %q", got)
	}
}

func TestASliderDragIsOneEdit(t *testing.T) {
	e := styleEditor(t)
	before := len(e.Document.undo)
	if !e.UI.FocusWidget("style:opacity:slider") {
		t.Fatal("no slider")
	}
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	b, ok := e.UI.Bounds("style:opacity:slider")
	if !ok {
		t.Fatal("no slider")
	}
	e.UI.PointerDown(b.X+b.W*.2, b.Y+b.H/2)
	e.UI.PointerMove(b.X+b.W*.4, b.Y+b.H/2)
	e.UI.PointerMove(b.X+b.W*.5, b.Y+b.H/2)
	if len(e.Document.undo) != before {
		t.Fatal("the drag wrote before it ended")
	}
	e.UI.PointerUp(b.X+b.W*.5, b.Y+b.H/2)
	e.Tick()
	if len(e.Document.undo) != before+1 {
		t.Fatalf("%d edits", len(e.Document.undo)-before)
	}
	if got := e.Document.Node("heading").Style["opacity"]; got != "0.5" {
		t.Fatalf("opacity %q", got)
	}
}

func TestAWordCanStillBeTyped(t *testing.T) {
	e := styleEditor(t)
	if !e.UI.FocusWidget("style:width::input") {
		t.Fatal("no field")
	}
	e.UI.TextInput("auto")
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if got := e.Document.Node("heading").Style["width"]; got != "auto" {
		t.Fatalf("width %q", got)
	}
	if w, _ := e.UI.Lookup("style:width::input"); !w.Disabled {
		t.Fatal("a number over a word")
	}
	if w, _ := e.UI.Lookup("style:width::unit"); w.Choice != "auto" {
		t.Fatalf("the dropdown shows %q", w.Choice)
	}
}

func TestASelectKeepsAValueItDoesNotOffer(t *testing.T) {
	options := selectOptions([]string{"", "center"}, "baseline")
	if len(options) != 3 || options[2].Value != "baseline" || options[0].Label != "Default" || options[0].Value == "" {
		t.Fatalf("%+v", options)
	}
	if got := selectOptions([]string{"a"}, ""); len(got) != 1 {
		t.Fatalf("an unset property grew a choice: %+v", got)
	}
}

func typeColor(t *testing.T, e *Editor, text string) {
	t.Helper()
	if !e.UI.FocusWidget("style:color:hex") {
		t.Fatal("no colour field")
	}
	w, _ := e.UI.Lookup("style:color:hex")
	w.Text = text
	e.UI.FocusWidget("style:width::input")
	e.Tick()
}

func TestAColourKeepsWhatWasTyped(t *testing.T) {
	e := styleEditor(t)
	for _, text := range []string{"var(--w-accent)", "oklch(0.7 0.1 200)", "#ff0000"} {
		before := len(e.Document.undo)
		typeColor(t, e, text)
		if got := e.Document.Node("heading").Style["color"]; got != text {
			t.Fatalf("typed %q, stored %q", text, got)
		}
		if len(e.Document.undo) != before+1 {
			t.Fatalf("%q: %d edits", text, len(e.Document.undo)-before)
		}
	}
	if !e.Document.Undo() || e.Document.Node("heading").Style["color"] != "oklch(0.7 0.1 200)" {
		t.Fatal("a typed colour could not be undone")
	}
}

func TestAColourItCannotDrawIsRefused(t *testing.T) {
	e := styleEditor(t)
	typeColor(t, e, "not a colour")
	if _, present := e.Document.Node("heading").Style["color"]; present {
		t.Fatal("stored")
	}
	if w, _ := e.UI.Lookup("style:color:hex"); !w.Invalid {
		t.Fatal("not marked")
	}
}
