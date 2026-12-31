package stage

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/textinput"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type orderedStreamProbe struct {
	batch        gpu.KeyBatch
	active       bool
	acknowledged uint64
}

func (s *orderedStreamProbe) Active() bool { return s.active }
func (s *orderedStreamProbe) Close()       { s.active = false }
func (s *orderedStreamProbe) Drain([]gpu.KeyEvent) gpu.KeyBatch {
	b := s.batch
	s.batch.Events = nil
	return b
}
func (s *orderedStreamProbe) Current(epoch uint64) bool {
	return s.active && !s.batch.Cancelled && epoch == s.batch.Epoch
}
func (s *orderedStreamProbe) AcknowledgeCancellation(epoch uint64) { s.acknowledged = epoch }

func TestOrderedKeysAreDroppedWhileUnfocused(t *testing.T) {
	g, _, _, composer := imeGame(t)
	composer.update = func() (bool, error) { return false, nil }
	calls := 0
	g.NativeInputObserver = func(event NativeInputEvent) {
		if event.Type == "key" {
			calls++
		}
	}
	stream := &orderedStreamProbe{active: true, batch: gpu.KeyBatch{Before: 8, Epoch: 1, Events: []gpu.KeyEvent{{Key: int(gpu.KeyA), Down: true, Control: true, Sequence: 7}}}}
	g.ordered.stream = stream
	g.discardUnfocusedOrderedKeys()
	if calls != 0 || len(stream.batch.Events) != 0 || g.ordered.horizon != 8 {
		t.Fatal("unfocused key dispatched or remained queued")
	}
	g.wasFocused = true
	if _, _, err := g.updateOrderedKeyboard(); err != nil {
		t.Fatal(err)
	}
	if calls != 0 {
		t.Fatal("old key replayed on focus return")
	}
}

func TestOrderedCancellationEndsNativeOwnerBeforeAcknowledgement(t *testing.T) {
	g, _, n, _ := imeGame(t)
	if n.begin() == nil {
		t.Fatal("no session")
	}
	session := n.session
	stream := &orderedStreamProbe{active: true, batch: gpu.KeyBatch{Before: 10, Epoch: 4, Cancelled: true}}
	g.ordered.stream = stream
	if _, _, err := g.updateOrderedKeyboard(); err != nil {
		t.Fatal(err)
	}
	if session.Valid() || n.owner != nil || n.target != (textinput.Target{}) || stream.acknowledged != 4 {
		t.Fatal("cancelled batch retained native owner")
	}
	g.Close()
	if stream.active {
		t.Fatal("Close retained registration")
	}
}

func TestOrderedCommandCannotRunWhileUnfocused(t *testing.T) {
	g, field, n, _ := imeGame(t)
	if n.begin() == nil {
		t.Fatal("no session")
	}
	before := field.Text
	if n.orderedCommand(textinput.Command{Key: int(gpu.KeyA), Code: "KeyA", Control: true, Sequence: 1}) {
		t.Fatal("unfocused edit command accepted")
	}
	if field.Text != before {
		t.Fatal("unfocused command changed field")
	}
	g.wasFocused = true
	if !n.orderedCommand(textinput.Command{Key: int(gpu.KeyA), Code: "KeyA", Control: true, Sequence: 2}) {
		t.Fatal("focused command rejected")
	}
	if n.lastCommandSequence != 2 {
		t.Fatal("command consumption not recorded")
	}
}

func TestOrderedFocusHandoffRejectsMutationAndReplacement(t *testing.T) {
	g, field, n, _ := imeGame(t)
	if n.begin() == nil {
		t.Fatal("no session")
	}
	n.handoff.grant(41, g.UI)
	n.handoff.begin(g.UI, field, n.session)
	if !n.handoff.valid(g.UI, 41) {
		t.Fatal("fresh handoff invalid")
	}
	field.Text = "caller mutation"
	if n.handoff.valid(g.UI, 41) {
		t.Fatal("raw text mutation retained edit lease")
	}
	if n.begin() == nil {
		t.Fatal("no renewed session")
	}
	n.handoff.grant(41, g.UI)
	n.handoff.begin(g.UI, field, n.session)
	if err := g.UI.Remove(field.ID); err != nil {
		t.Fatal(err)
	}
	replacement := &fluidui.Widget{ID: field.ID, Kind: fluidui.InputKind, Text: field.Text, Bounds: field.Bounds}
	if err := g.UI.Add(replacement); err != nil {
		t.Fatal(err)
	}
	if err := g.UI.Focus(replacement.ID); err != nil {
		t.Fatal(err)
	}
	if n.handoff.valid(g.UI, 41) {
		t.Fatal("same-ID replacement retained edit lease")
	}
}

func TestRetiredOrderedRegistrationCannotFallBackToPolling(t *testing.T) {
	g, _, _, _ := imeGame(t)
	g.ordered.started = true
	g.ordered.stream = &orderedStreamProbe{active: false}
	if err := g.Update(); err == nil {
		t.Fatal("retired registration entered legacy input path")
	}
	if g.validOrderedEpoch() {
		t.Fatal("retired registration granted handoff")
	}
}

type orderedCancelCallback struct {
	*testComposer
	cancel func()
}

func (c *orderedCancelCallback) Cancel() { c.cancel() }

func TestHandoffTextDoesNotRouteThroughCancellationCallback(t *testing.T) {
	g, field, n, composer := imeGame(t)
	if n.begin() == nil {
		t.Fatal("no session")
	}
	n.handoff.grant(7, g.UI)
	n.handoff.begin(g.UI, field, n.session)
	successor := fluidui.NewUI()
	other := &fluidui.Widget{ID: field.ID, Kind: fluidui.InputKind, Text: "untouched", Bounds: field.Bounds}
	if err := successor.Add(other); err != nil {
		t.Fatal(err)
	}
	if err := successor.Focus(other.ID); err != nil {
		t.Fatal(err)
	}
	n.composer = &orderedCancelCallback{testComposer: composer, cancel: func() { g.UI = successor }}
	g.dispatchHandoffText(gpu.KeyEvent{Scope: 7, PhysicalText: true, Text: "X"})
	if field.Text != "hello X" || other.Text != "untouched" {
		t.Fatalf("text rerouted after cancel: original=%q successor=%q", field.Text, other.Text)
	}
	if n.handoff.scope != 0 {
		t.Fatal("callback owner swap retained handoff")
	}
}

func TestOrderedCancellationCallbackMayCloseGame(t *testing.T) {
	g, _, n, composer := imeGame(t)
	if n.begin() == nil {
		t.Fatal("no session")
	}
	stream := &orderedStreamProbe{active: true, batch: gpu.KeyBatch{Before: 10, Epoch: 4, Cancelled: true}}
	g.ordered.stream = stream
	g.touchSync.busy = true // Match cancellation from Game.Update's serialized actor.
	n.composer = &orderedCancelCallback{testComposer: composer, cancel: g.Close}
	if _, _, err := g.updateOrderedKeyboard(); err != nil {
		t.Fatal(err)
	}
	if !g.touchSync.closed || g.ordered.stream != nil || stream.active || stream.acknowledged != 4 {
		t.Fatal("close callback did not retire captured registration")
	}
}

func TestOrderedNativeCallbackClosePreventsQueuedKeyRelease(t *testing.T) {
	g, field, _, composer := imeGame(t)
	releases := 0
	field.OnKeyUp = func(fluidui.Key, fluidui.Modifiers) bool { releases++; return true }
	stream := &orderedStreamProbe{active: true, batch: gpu.KeyBatch{Before: 5, Epoch: 1, Events: []gpu.KeyEvent{{Key: int(gpu.KeyA), Down: false, Sequence: 4}}}}
	g.ordered.stream = stream
	g.touchSync.busy = true
	composer.update = func() (bool, error) { g.Close(); return false, nil }
	if _, _, err := g.updateOrderedKeyboard(); err != nil {
		t.Fatal(err)
	}
	if releases != 0 {
		t.Fatal("closed native callback still dispatched key release")
	}
}
