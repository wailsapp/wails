package constructor

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// motionEditor has a node to work on, on the canvas, chosen in the Inspector's Style tab.
func motionEditor(t *testing.T) (*Editor, string) {
	t.Helper()
	e, _ := fillEditor(t)
	const id = "heading"
	if e.Document.Node(id) == nil {
		t.Fatal("no heading to work on")
	}
	e.Document.Select(id, false)
	e.inspectorDirty = true
	e.Tick()
	return e, id
}

func writeMotion(t *testing.T, e *Editor, id, motion string) {
	t.Helper()
	if err := e.Document.Update(id, "write", func(n *viewdoc.Node) {
		if n.Extra == nil {
			n.Extra = map[string]json.RawMessage{}
		}
		n.Extra[viewdoc.MotionKey] = json.RawMessage(motion)
	}); err != nil {
		t.Fatal(err)
	}
	e.inspectorDirty = true
	e.Tick()
}

// motionFields is the section as it would go into the window: a Select that the toolkit
// would refuse fails here, as it would fail the whole panel.
func motionFields(t *testing.T, e *Editor, id string) map[string]*fluidui.Widget {
	t.Helper()
	view := fluidui.NewUI()
	root := &fluidui.Widget{ID: "editor:inspector", Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{}}
	y := 0.
	defs := e.motionWidgets(root.ID, e.Document.Node(id), 280, &y)
	if err := view.AddWidgets(append([]*fluidui.Widget{root}, defs...)...); err != nil {
		t.Fatal(err)
	}
	numbers := e.numberFields
	e.numberFields = nil
	if err := view.AddTree(numbers...); err != nil {
		t.Fatal(err)
	}
	fields := map[string]*fluidui.Widget{}
	for _, w := range defs {
		fields[w.ID] = w
	}
	// A number goes by its name, as its field: it is what holds the text.
	for _, number := range numbers {
		fields[number.Widget.ID], _ = view.Lookup(number.Widget.ID + "::input")
	}
	return fields
}

func savedMotion(t *testing.T, e *Editor, id string) string {
	t.Helper()
	return string(e.Document.Node(id).Extra[viewdoc.MotionKey])
}

func change(t *testing.T, w *fluidui.Widget, value any) {
	t.Helper()
	if w == nil {
		t.Fatal("no such field")
	}
	if w.Kind == fluidui.InputKind && w.OnKey != nil {
		// A number takes what is typed once Enter says so.
		w.Text = fmt.Sprint(value)
		w.OnKey(fluidui.KeyEnter, fluidui.Modifiers{})
		return
	}
	w.OnEvent(fluidui.Event{Type: fluidui.Change, Value: value})
}

func TestCommonPresetsComeFirst(t *testing.T) {
	e, id := motionEditor(t)
	fields := motionFields(t, e, id)
	for _, c := range []struct{ field, first, last string }{
		{"inspector:motion:enter", "Fade in", "Bounce in"},
		{"inspector:motion:exit", "Fade out", "Bounce out"},
	} {
		w := fields[c.field]
		if w == nil {
			t.Fatalf("no %s", c.field)
		}
		if w.Options[0].Label != "None" || w.Choice != motionNone {
			t.Fatalf("%s starts with %q, chosen %q", c.field, w.Options[0].Label, w.Choice)
		}
		var labels []string
		for _, option := range w.Options {
			if option.Kind == fluidui.MenuItem {
				labels = append(labels, option.Label)
			}
		}
		more := slices.IndexFunc(w.Options, func(o fluidui.SelectOption) bool { return o.Kind == fluidui.MenuLabel && o.Label == "More" })
		if more < 0 || labels[1] != c.first || labels[9] != c.last || len(labels) < 30 {
			t.Fatalf("%s offers %v", c.field, labels)
		}
	}
	if slices.ContainsFunc(fields["inspector:motion:enter"].Options, func(o fluidui.SelectOption) bool { return o.Value == "fadeOut" }) {
		t.Fatal("Enter offers an exit")
	}
}

func TestPresetLabelsAreWords(t *testing.T) {
	for name, want := range map[string]string{"fadeInUp": "Fade in up", "zoomIn": "Zoom in", "hinge": "Hinge", "lightSpeedInRight": "Light speed in right"} {
		if got := presetLabel(name); got != want {
			t.Errorf("%s reads %q", name, got)
		}
	}
}

// The file ends up as the format says, one undo step at a time.
func TestChoosingWritesThePhaseAndUndoes(t *testing.T) {
	e, id := motionEditor(t)
	before := e.Document.History().Total
	change(t, motionFields(t, e, id)["inspector:motion:enter"], "fadeInUp")
	if got := e.Document.History().Total; got != before+1 {
		t.Fatalf("one choice made %d undo steps", got-before)
	}
	change(t, motionFields(t, e, id)["inspector:motion:enter:duration"], "0.3")
	change(t, motionFields(t, e, id)["inspector:motion:exit"], "fadeOutDown")
	change(t, motionFields(t, e, id)["inspector:motion:exit:duration"], "0.2")
	if got, want := savedMotion(t, e, id), `{"enter":{"preset":"fadeInUp","duration":0.3},"exit":{"preset":"fadeOutDown","duration":0.2}}`; got != want {
		t.Fatalf("wrote %s, want %s", got, want)
	}
	if issues := viewdoc.ValidateNode(e.Document.Node(id)); len(issues) != 0 {
		t.Fatalf("what it wrote is not good: %+v", issues)
	}
	for range 4 {
		if !e.Document.Undo() {
			t.Fatal("nothing to undo")
		}
	}
	if _, ok := e.Document.Node(id).Extra[viewdoc.MotionKey]; ok {
		t.Fatalf("undo left %s", savedMotion(t, e, id))
	}
}

func TestTimesShowWithAPreset(t *testing.T) {
	e, id := motionEditor(t)
	if fields := motionFields(t, e, id); fields["inspector:motion:enter:duration"] != nil || fields["inspector:motion:exit:delay"] != nil {
		t.Fatal("times show with nothing to time")
	}
	writeMotion(t, e, id, `{"enter":{"preset":"fadeInUp","delay":0.1}}`)
	fields := motionFields(t, e, id)
	duration, delay := fields["inspector:motion:enter:duration"], fields["inspector:motion:enter:delay"]
	if duration == nil || delay == nil || fields["inspector:motion:exit:duration"] != nil {
		t.Fatalf("enter duration %v, delay %v", duration, delay)
	}
	if duration.Text != "" || duration.Placeholder != "1" || delay.Text != "0.1" {
		t.Fatalf("duration %q in place of %q, delay %q", duration.Text, duration.Placeholder, delay.Text)
	}
}

func TestNoneClearsThePhase(t *testing.T) {
	e, id := motionEditor(t)
	writeMotion(t, e, id, `{"enter":{"preset":"fadeInUp","duration":0.3,"delay":0.1},"hover":{"scale":1.1}}`)
	change(t, motionFields(t, e, id)["inspector:motion:enter"], motionNone)
	if got, want := savedMotion(t, e, id), `{"hover":{"scale":1.1}}`; got != want {
		t.Fatalf("wrote %s, want %s", got, want)
	}
}

// An edit saves the newer spelling, and what it does not show stays.
func TestAnEditMovesAnOlderFileAcross(t *testing.T) {
	e, id := motionEditor(t)
	writeMotion(t, e, id, `{"preset":"fadeIn","transition":{"duration":2},"timeline":[1]}`)
	fields := motionFields(t, e, id)
	if got := fields["inspector:motion:enter"]; got.Choice != "fadeIn" {
		t.Fatalf("Enter shows %q", got.Choice)
	}
	if got := fields["inspector:motion:enter:duration"]; got.Text != "" || got.Placeholder != "2" {
		t.Fatalf("duration %q in place of %q", got.Text, got.Placeholder)
	}
	change(t, fields["inspector:motion:exit"], "fadeOut")
	if got, want := savedMotion(t, e, id), `{"enter":{"preset":"fadeIn"},"exit":{"preset":"fadeOut"},"transition":{"duration":2},"timeline":[1]}`; got != want {
		t.Fatalf("wrote %s, want %s", got, want)
	}
}

// A phase of properties is not nothing, and a preset takes its place without a conflict.
func TestPropertiesShowAsCustom(t *testing.T) {
	e, id := motionEditor(t)
	writeMotion(t, e, id, `{"enter":{"opacity":0,"y":24}}`)
	fields := motionFields(t, e, id)
	if got := fields["inspector:motion:enter"]; got.Choice != motionWritten {
		t.Fatalf("Enter shows %q", got.Choice)
	}
	change(t, fields["inspector:motion:enter:duration"], "0.5")
	if got, want := savedMotion(t, e, id), `{"enter":{"duration":0.5,"opacity":0,"y":24}}`; got != want {
		t.Fatalf("wrote %s, want %s", got, want)
	}
	change(t, motionFields(t, e, id)["inspector:motion:enter"], "zoomIn")
	if got, want := savedMotion(t, e, id), `{"enter":{"preset":"zoomIn","duration":0.5}}`; got != want {
		t.Fatalf("wrote %s, want %s", got, want)
	}
}

func TestAPresetOfTheFileStillShows(t *testing.T) {
	e, id := motionEditor(t)
	writeMotion(t, e, id, `{"enter":{"preset":"tada"}}`)
	got := motionFields(t, e, id)["inspector:motion:enter"]
	if got.Choice != "tada" || !slices.ContainsFunc(got.Options, func(o fluidui.SelectOption) bool { return o.Value == "tada" }) {
		t.Fatalf("Enter shows %q", got.Choice)
	}
}

func TestALockedNodeOffersNoEdits(t *testing.T) {
	e, id := motionEditor(t)
	writeMotion(t, e, id, `{"enter":{"preset":"fadeIn"}}`)
	if err := e.Document.Update(id, "lock", func(n *viewdoc.Node) { n.Locked = true }); err != nil {
		t.Fatal(err)
	}
	fields := motionFields(t, e, id)
	if !fields["inspector:motion:enter"].Disabled || !fields["inspector:motion:enter:duration"].Disabled {
		t.Fatal("a locked node can be changed")
	}
	if fields["inspector:motion:replay"].Disabled {
		t.Fatal("Play changes nothing, so a lock has no bearing on it")
	}
}

func TestPlayIsThereWhenThereIsSomethingToPlay(t *testing.T) {
	e, id := motionEditor(t)
	if play := motionFields(t, e, id)["inspector:motion:replay"]; play == nil || !play.Disabled || play.Text != "Play" {
		t.Fatalf("Play with nothing to play: %+v", play)
	}
	for _, motion := range []string{`{"enter":{"preset":"fadeIn"}}`, `{"exit":{"preset":"fadeOut"}}`, `{"enter":{"opacity":0}}`} {
		writeMotion(t, e, id, motion)
		for _, preview := range []bool{false, true} {
			e.Preview = preview
			if play := motionFields(t, e, id)["inspector:motion:replay"]; play == nil || play.Disabled {
				t.Fatalf("%s, preview %v: %+v", motion, preview, play)
			}
		}
		e.Preview = false
	}
}

func canvasWidget(t *testing.T, e *Editor, id string) *fluidui.Widget {
	t.Helper()
	w, ok := e.UI.Lookup(viewdoc.WidgetID(id))
	if !ok {
		t.Fatalf("%s is not on the canvas", id)
	}
	return w
}

// Play moves the widget and nothing else, and leaves a design that is still.
func TestPlayLeavesTheDocumentAlone(t *testing.T) {
	e, id := motionEditor(t)
	writeMotion(t, e, id, `{"enter":{"preset":"fadeIn","duration":0.3},"exit":{"preset":"fadeOut","duration":0.2},"hover":{"scale":2}}`)
	e.UI.ReducedMotion = false
	w := canvasWidget(t, e, id)
	if w.Motion != nil {
		t.Fatal("the design moves by itself")
	}
	revision, selected, unsaved, history := e.Document.Revision, e.Document.Selected, e.Unsaved(), e.Document.History().Total
	e.playMotion(id)
	if e.motionPlay == nil || w.Motion == nil || len(w.Motion.Keyframes) == 0 {
		t.Fatalf("nothing plays: %+v", w.Motion)
	}
	if w.Motion.WhileHover.HasAny() {
		t.Fatal("hover came alive on the canvas")
	}
	if e.NextTick() < 0 {
		t.Fatal("nothing will wake it to go on")
	}
	entrance := w.Motion
	start := time.Now()
	if e.advanceMotionPlay(start) || w.Motion != entrance {
		t.Fatal("the exit came before the entrance was over")
	}
	later := start.Add(time.Second)
	if !e.advanceMotionPlay(later) || w.Motion == entrance || len(w.Motion.Keyframes) == 0 {
		t.Fatalf("the exit did not follow: %+v", w.Motion)
	}
	if !e.advanceMotionPlay(later.Add(time.Second)) || w.Motion != nil || e.motionPlay != nil {
		t.Fatalf("it did not go back to rest: %+v, %+v", w.Motion, e.motionPlay)
	}
	if e.Document.Revision != revision || e.Document.Selected != selected || e.Unsaved() != unsaved || e.Document.History().Total != history {
		t.Fatal("Play changed the document")
	}
	if e.Tick(); !strings.Contains(savedMotion(t, e, id), "fadeIn") {
		t.Fatal("the motion went")
	}
}

// Preview's widgets have their motion, and it has to be there after Play for what is
// still to come, such as a hover, with no entrance to play again.
func TestPreviewMovesAndPlayLeavesItsMotion(t *testing.T) {
	e, id := motionEditor(t)
	writeMotion(t, e, id, `{"enter":{"preset":"fadeIn"},"exit":{"opacity":0},"hover":{"scale":2}}`)
	e.UI.ReducedMotion = false
	if canvasWidget(t, e, id).Motion != nil {
		t.Fatal("the design moves by itself")
	}
	e.Preview, e.sceneDirty = true, true
	e.Tick()
	w := canvasWidget(t, e, id)
	if w.Motion == nil || len(w.Motion.Keyframes) == 0 {
		t.Fatalf("Preview does not move: %+v", w.Motion)
	}
	e.playMotion(id)
	now := time.Now().Add(10 * time.Second)
	for range 3 {
		e.advanceMotionPlay(now)
		now = now.Add(10 * time.Second)
	}
	if e.motionPlay != nil {
		t.Fatal("it is still playing")
	}
	if w.Motion == nil || len(w.Motion.Keyframes) != 0 || !w.Motion.WhileHover.HasAny() || !w.Motion.Exit.HasAny() {
		t.Fatalf("after Play: %+v", w.Motion)
	}
}

func TestReducedMotionPlaysNothing(t *testing.T) {
	e, id := motionEditor(t)
	writeMotion(t, e, id, `{"enter":{"preset":"fadeIn"}}`)
	e.UI.ReducedMotion = true
	e.playMotion(id)
	if e.motionPlay != nil || canvasWidget(t, e, id).Motion != nil {
		t.Fatal("it played")
	}
	if !strings.Contains(e.Status, "reduced motion") {
		t.Fatalf("status is %q", e.Status)
	}
}

// A change to the design replaces the widgets, and Play goes with them.
func TestARebuildEndsPlay(t *testing.T) {
	e, id := motionEditor(t)
	writeMotion(t, e, id, `{"enter":{"preset":"fadeIn"}}`)
	e.UI.ReducedMotion = false
	e.playMotion(id)
	e.sceneDirty = true
	e.Tick()
	if e.motionPlay != nil || canvasWidget(t, e, id).Motion != nil {
		t.Fatal("it is still playing on what replaced it")
	}
}

// A drag on a time is one step, in seconds, and keeps the field under the pointer.
func TestADragOnADurationIsOneEdit(t *testing.T) {
	e, id := motionEditor(t)
	writeMotion(t, e, id, `{"enter":{"preset":"fadeInUp","duration":0.3}}`)
	e.inspectorTab, e.inspectorDirty = "Motion", true
	e.Tick()
	field := "inspector:motion:enter:duration"
	b := numberField(t, e, field)
	before := e.Document.History().Total
	x, y := b.X+b.W/2, b.Y+b.H/2
	e.UI.PointerDown(x, y)
	e.UI.PointerMove(x+5, y)
	for _, dx := range []float64{6, 7, 8, 9} {
		e.UI.PointerMove(x+dx, y)
		e.Tick()
	}
	if !e.UI.Enabled(field) || e.UI.Focused() != field+"::input" {
		t.Fatalf("the panel went from under the drag; focus %q", e.UI.Focused())
	}
	e.UI.PointerUp(x+9, y)
	e.Tick()
	// 9 pixels, 6 past the threshold, at 2 a step.
	if got, want := savedMotion(t, e, id), `{"enter":{"preset":"fadeInUp","duration":0.6}}`; got != want {
		t.Fatalf("wrote %s, want %s", got, want)
	}
	if got := e.Document.History().Total; got != before+1 {
		t.Fatalf("one drag made %d undo steps", got-before)
	}
	// Leaving the section lets it catch up.
	e.UI.Blur()
	e.Tick()
	if e.motionRefresh {
		t.Fatal("the panel never caught up")
	}
}

func TestATimeSaysItsUnit(t *testing.T) {
	e, id := motionEditor(t)
	writeMotion(t, e, id, `{"enter":{"preset":"fadeInUp","duration":0.3}}`)
	fields := motionFields(t, e, id)
	if w := fields["inspector:motion:enter:duration"]; w == nil || w.Text != "0.3" {
		t.Fatalf("%+v", w)
	}
}

// The tab says Motion, so nothing under it says it again.
func TestTheMotionTabSaysMotionOnce(t *testing.T) {
	e, _ := motionEditor(t)
	e.inspectorTab, e.inspectorDirty = "Motion", true
	e.Tick()
	said := 0
	for _, w := range e.UI.Inspect() {
		if strings.HasPrefix(w.ID, "inspector:") && w.Kind == fluidui.TextKind && w.Text == "Motion" && !w.Hidden {
			said++
		}
	}
	if said != 1 {
		t.Fatalf("the Motion tab says Motion %d times", said)
	}
	if w, ok := e.UI.Lookup("inspector:motion:heading"); !ok || w.Text != motionFirstHeading {
		t.Fatalf("the first part is headed %+v", w)
	}
}
