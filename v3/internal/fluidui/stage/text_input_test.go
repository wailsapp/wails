package stage

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image"
	"testing"
)

type testComposer struct {
	update    func() (bool, error)
	confirm   func()
	cancelled int
	bounds    image.Rectangle
}

func (c *testComposer) Update() (bool, error) { return c.update() }
func (c *testComposer) Confirm() {
	if c.confirm != nil {
		c.confirm()
	}
}
func (c *testComposer) Cancel()                                        { c.cancelled++ }
func (c *testComposer) UpdateCaretBounds(bounds image.Rectangle) error { c.bounds = bounds; return nil }

func imeGame(t *testing.T) (*Stage, *fluidui.Widget, *nativeTextInput, *testComposer) {
	t.Helper()
	app := fluidui.NewUI()
	w := &fluidui.Widget{ID: "edit", Kind: fluidui.InputKind, Text: "hello world", Bounds: fluidui.Rect{X: 10, Y: 10, W: 240, H: 36}}
	if err := app.Add(w); err != nil {
		t.Fatal(err)
	}
	if err := app.Focus(w.ID); err != nil {
		t.Fatal(err)
	}
	if err := app.SetSelection(w.ID, 6, 11); err != nil {
		t.Fatal(err)
	}
	g := &Stage{UI: app, OnDemand: true, Width: 300, Height: 100}
	n := newNativeTextInput(g)
	c := &testComposer{}
	n.composer = c
	g.textInput = n
	return g, w, n, c
}

func TestNativeCompositionCommitsOnceAndInvalidates(t *testing.T) {
	g, w, n, c := imeGame(t)
	c.update = func() (bool, error) {
		if n.session == nil {
			n.begin()
		}
		n.compose("日本", 3, 6)
		return true, nil
	}
	handled, owns, err := g.updateTextInput()
	if err != nil || !handled || !owns || w.Text != "hello world" || g.invalidations == 0 || c.bounds.Empty() {
		t.Fatal("preedit was not consumed, positioned and invalidated")
	}
	version := g.invalidations
	c.update = func() (bool, error) {
		context, _ := n.session.Context()
		n.commit(fluidui.TextInputCommit{Before: context.Before, Text: "日本", After: context.After})
		n.begin()
		return true, nil
	}
	_, owns, err = g.updateTextInput()
	if err != nil || !owns || w.Text != "hello 日本" || g.invalidations <= version {
		t.Fatal("native commit was lost or duplicated")
	}
	g.endTextInput(false)
	if !g.UI.Undo(w.ID) || w.Text != "hello world" {
		t.Fatal("composition was not one undo step")
	}
}

func TestNativeCompositionCancelsStaleSessionAndKeepsRawInputOwned(t *testing.T) {
	g, w, n, c := imeGame(t)
	n.begin()
	n.compose("日本", 6, 6)
	w.Text = "external"
	c.update = func() (bool, error) { n.begin(); return false, nil }
	if _, _, err := g.updateTextInput(); err != nil || c.cancelled != 1 || w.Text != "external" {
		t.Fatal("stale session survived external editing")
	}
	c.update = func() (bool, error) {
		n.commit(fluidui.TextInputCommit{Text: "commit"})
		g.UI.Blur()
		n.begin()
		return false, nil
	}
	_, owns, err := g.updateTextInput()
	if err != nil || !owns || g.UI.Focused() != "" {
		t.Fatal("passthrough commit released raw characters after focus change")
	}
}

func TestNativeCompositionRefreshesAfterSelectAll(t *testing.T) {
	g, w, n, c := imeGame(t)
	n.begin()
	if err := g.UI.KeyDownWithModifiers("a", fluidui.Modifiers{Control: true}); err != nil {
		t.Fatal(err)
	}
	if n.session.Valid() {
		t.Fatal("selection change should invalidate the previous caret")
	}
	c.update = func() (bool, error) { n.begin(); return false, nil }
	if err := g.refreshTextInput(); err != nil || c.cancelled != 1 {
		t.Fatalf("selection was not synchronized before the next native batch: %v", err)
	}
	context, ok := n.session.Context()
	if !ok {
		t.Fatal("replacement input session is invalid")
	}
	n.commit(fluidui.TextInputCommit{Before: context.Before, Text: "S", After: context.After})
	if w.Text != "S" {
		t.Fatalf("first commit after Select All was lost: %q", w.Text)
	}
}

func TestNativeCompositionPointerConfirmAndUnicodeOffsets(t *testing.T) {
	g, w, n, c := imeGame(t)
	n.begin()
	n.compose("雪😀", 3, 7)
	c.confirm = func() {
		context, _ := n.session.Context()
		n.commit(fluidui.TextInputCommit{Before: context.Before, Text: "雪😀", After: context.After})
	}
	g.endTextInput(true)
	if w.Text != "hello 雪😀" || n.session != nil {
		t.Fatal("pointer confirmation lost composition")
	}
	for _, tc := range []struct{ offset, want int }{{-1, 0}, {0, 0}, {1, 0}, {3, 1}, {4, 1}, {7, 2}, {99, 2}} {
		if got := runeOffset("雪😀", tc.offset); got != tc.want {
			t.Fatalf("byte %d -> rune %d, want %d", tc.offset, got, tc.want)
		}
	}
}

func TestNativeCompositionDoesNotCommitIntoReplacedUI(t *testing.T) {
	g, w, n, c := imeGame(t)
	n.begin()
	n.compose("日本", 6, 6)
	g.UI = fluidui.NewUI()
	replacement := &fluidui.Widget{ID: w.ID, Kind: fluidui.InputKind}
	if err := g.UI.Add(replacement); err != nil {
		t.Fatal(err)
	}
	if err := g.UI.Focus(replacement.ID); err != nil {
		t.Fatal(err)
	}
	n.commit(fluidui.TextInputCommit{Text: "stale"})
	n.endByUser()
	if w.Text != "hello world" {
		t.Fatal("commit reached the old UI")
	}
	if g.UI.Focused() != replacement.ID {
		t.Fatal("old IME dismissal blurred the new UI")
	}
	g.UI.Blur()
	c.update = func() (bool, error) { n.begin(); return false, nil }
	if _, _, err := g.updateTextInput(); err != nil || c.cancelled != 1 || n.session != nil {
		t.Fatal("old UI session was not released")
	}
}

func TestNativeCompositionDismissalPreservesCallbackFocus(t *testing.T) {
	g, w, n, _ := imeGame(t)
	n.begin()
	button := &fluidui.Widget{ID: "next", Kind: fluidui.ButtonKind}
	if err := g.UI.Add(button); err != nil {
		t.Fatal(err)
	}
	w.OnEvent = func(e fluidui.Event) {
		if e.Type == fluidui.Change {
			if err := g.UI.Focus(button.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	n.commit(fluidui.TextInputCommit{Text: "accepted"})
	n.endByUser()
	if w.Text != "accepted" || g.UI.Focused() != button.ID {
		t.Fatal("IME dismissal overwrote focus assigned by the commit callback")
	}
	if err := g.UI.Focus(w.ID); err != nil {
		t.Fatal(err)
	}
	n.begin()
	n.endByUser()
	if g.UI.Focused() != "" {
		t.Fatal("IME dismissal did not blur its own field")
	}
}

func TestHostKeyDownReportsOnKeyConsumption(t *testing.T) {
	app := fluidui.NewUI()
	input := &fluidui.Widget{ID: "edit", Kind: fluidui.InputKind}
	if err := app.Add(input); err != nil {
		t.Fatal(err)
	}
	if err := app.Focus(input.ID); err != nil {
		t.Fatal(err)
	}

	// Plain key into text field with no OnKey handler is not consumed by OnKey.
	consumed, err := app.HostKeyDown(uihost.Key{}, fluidui.Key("a"), fluidui.Modifiers{})
	if err != nil || consumed {
		t.Fatalf("unhandled plain key: consumed=%v err=%v, want false, nil", consumed, err)
	}

	// UI.OnKey returning true reports consumed=true so Stage drops accompanying text.
	app.OnKey = func(k fluidui.Key, _ fluidui.Modifiers) bool { return k == fluidui.Key("s") }
	consumed, err = app.HostKeyDown(uihost.Key{}, fluidui.Key("s"), fluidui.Modifiers{})
	if err != nil || !consumed {
		t.Fatalf("UI.OnKey handled key: consumed=%v err=%v, want true, nil", consumed, err)
	}

	// Widget.OnKey returning true also reports consumed=true.
	input.OnKey = func(k fluidui.Key, _ fluidui.Modifiers) bool { return k == fluidui.Key("w") }
	consumed, err = app.HostKeyDown(uihost.Key{}, fluidui.Key("w"), fluidui.Modifiers{})
	if err != nil || !consumed {
		t.Fatalf("Widget.OnKey handled key: consumed=%v err=%v, want true, nil", consumed, err)
	}
}
