package stage

import (
	"log"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/textinput"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type orderedKeyStream interface {
	Active() bool
	Close()
	Drain([]gpu.KeyEvent) gpu.KeyBatch
	Current(uint64) bool
	AcknowledgeCancellation(uint64)
}

// orderedInputState is browser-only. The registration is exclusive and released
// with Game; desktop hosts keep their existing polling and native composition.
type orderedInputState struct {
	stream           orderedKeyStream
	started          bool
	horizon, epoch   uint64
	changed, surface bool
}

func (g *Stage) registerOrderedInput() {
	if !g.ordered.started {
		g.ordered.started = true
		if stream := gpu.RegisterKeyboard(); stream != nil {
			g.ordered.stream = stream
		}
	}
}
func (g *Stage) hasOrderedInput() bool { return g.ordered.stream != nil && g.ordered.stream.Active() }
func (g *Stage) validOrderedEpoch() bool {
	return g.ordered.stream == nil || g.ordered.stream.Current(g.ordered.epoch)
}

func (g *Stage) closeOrderedInput() {
	if g.ordered.stream != nil {
		g.ordered.stream.Close()
		g.ordered.stream = nil
	}
}

// A handoff authorizes separately identified physical input after a renderer
// focus command. Native composition states retain their original Target. The
// lease uses the actual current core session: creating a second session here
// would revoke the editor's first one.
type orderedFocusHandoff struct {
	scope   uint64
	owner   *fluidui.UI
	widget  *fluidui.Widget
	session *fluidui.TextInputSession
	refresh bool
}

func (h *orderedFocusHandoff) valid(owner *fluidui.UI, scope uint64) bool {
	return scope != 0 && h.scope == scope && h.owner == owner && h.session != nil && h.session.Valid()
}
func (h *orderedFocusHandoff) begin(owner *fluidui.UI, widget *fluidui.Widget, session *fluidui.TextInputSession) {
	if h.refresh && h.owner == owner && h.widget == widget {
		h.session, h.refresh = session, false
	}
}
func (h *orderedFocusHandoff) grant(scope uint64, owner *fluidui.UI) {
	widget, _ := owner.Lookup(owner.Focused())
	*h = orderedFocusHandoff{scope: scope, owner: owner, widget: widget, refresh: true}
}

func commandModifiers(c textinput.Command) fluidui.Modifiers {
	return fluidui.Modifiers{Control: c.Control, Shift: c.Shift, Alt: c.Alt, Meta: c.Meta}
}
func eventModifiers(e gpu.KeyEvent) fluidui.Modifiers {
	return fluidui.Modifiers{Control: e.Control, Shift: e.Shift, Alt: e.Alt, Meta: e.Meta}
}

func (n *nativeTextInput) orderedCommand(command textinput.Command) bool {
	if !n.game.wasFocused || n.session == nil || n.owner != n.game.UI || !n.session.Valid() {
		return false
	}
	key, ok := orderedLogicalKey(command.Key)
	if !ok {
		return false
	}
	n.lastCommandSequence = command.Sequence
	if command.Repeat && !repeatableKey(key) {
		if n.handoff.session == n.session {
			n.handoff.refresh = true
		}
		return true
	}
	owner, beforeFocus := n.owner, n.owner.Focused()
	// The renderer command owns selection changes. Its normal edit path ends
	// the core session; do not run arbitrary Cancel callbacks before routing.
	n.game.dispatchOrderedKey(key, commandModifiers(command), true)
	if key == fluidui.KeyTab && owner == n.game.UI && owner.Focused() != beforeFocus && n.game.validOrderedEpoch() {
		n.handoff.grant(command.Scope, owner)
	}
	return owner == n.game.UI && !n.game.touchSync.closed && n.game.validOrderedEpoch()
}

func (g *Stage) dispatchOrderedKey(key fluidui.Key, mods fluidui.Modifiers, down bool) {
	if g.touchSync.closed || !g.validOrderedEpoch() {
		return
	}
	owner := g.UI
	if !down {
		g.ordered.changed = owner.KeyUpWithModifiers(key, mods) || g.ordered.changed
		return
	}
	if g.NativeInputObserver != nil {
		g.NativeInputObserver(NativeInputEvent{Type: "key", Key: key, Modifiers: mods})
	}
	if owner != g.UI || g.touchSync.closed || !g.validOrderedEpoch() {
		return
	}
	hits := owner.SurfaceHits()
	if err := owner.KeyDownWithModifiers(key, mods); err != nil {
		log.Printf("clipboard: %v", err)
	}
	if owner.SurfaceHits() != hits {
		g.ordered.surface = true
	} else {
		g.ordered.changed = true
	}
}
func (g *Stage) dispatchOrderedText(text string, mods fluidui.Modifiers) {
	if text == "" {
		return
	}
	owner := g.UI
	if g.NativeInputObserver != nil {
		g.NativeInputObserver(NativeInputEvent{Type: "text", Text: text, Modifiers: mods})
	}
	if owner != g.UI || g.touchSync.closed || !g.validOrderedEpoch() {
		return
	}
	hits := owner.SurfaceHits()
	dispatchTextInput(owner, []rune(text), mods)
	if owner.SurfaceHits() != hits {
		g.ordered.surface = true
	} else {
		g.ordered.changed = true
	}
}

func (g *Stage) handoffTarget(owner *fluidui.UI, widget *fluidui.Widget) bool {
	if owner != g.UI || g.touchSync.closed || !g.validOrderedEpoch() || widget == nil || owner.Focused() != widget.ID {
		return false
	}
	current, ok := owner.Lookup(widget.ID)
	return ok && current == widget
}

func (g *Stage) dispatchHandoffCommand(event gpu.KeyEvent) {
	n := g.textInput
	if n == nil || n.lastCommandSequence == event.Sequence || !event.Trusted || !n.handoff.valid(g.UI, event.Scope) {
		return
	}
	key, ok := orderedLogicalKey(event.Key)
	if !ok || event.Repeat && !repeatableKey(key) {
		return
	}
	owner := g.UI
	g.dispatchOrderedKey(key, eventModifiers(event), true)
	destination, _ := owner.Lookup(owner.Focused())
	g.endTextInput(false)
	n.releaseTarget()
	if g.handoffTarget(owner, destination) {
		n.handoff.widget, n.handoff.session, n.handoff.refresh = destination, nil, true
	} else {
		n.handoff = orderedFocusHandoff{}
	}
	n.lastCommandSequence = event.Sequence
}

func (g *Stage) dispatchHandoffText(event gpu.KeyEvent) {
	n := g.textInput
	if n == nil || !n.handoff.valid(g.UI, event.Scope) {
		return
	}
	owner, widget, session := g.UI, n.handoff.widget, n.handoff.session
	context, ok := session.Context()
	if !ok || !g.handoffTarget(owner, widget) || !session.Valid() {
		return
	}
	if g.NativeInputObserver != nil {
		g.NativeInputObserver(NativeInputEvent{Type: "text", Text: event.Text})
	}
	if !g.handoffTarget(owner, widget) || !session.Valid() {
		return
	}
	// Commit through the exact current editing lease, including custom rich text.
	// Old native IME states are cancelled afterward and never acquire this owner.
	committed := session.Commit(fluidui.TextInputCommit{Before: context.Before, Text: event.Text, After: context.After})
	g.endTextInput(false)
	n.releaseTarget()
	if committed && g.handoffTarget(owner, widget) {
		n.handoff.session, n.handoff.refresh = nil, true
		g.ordered.changed = true
	} else {
		n.handoff = orderedFocusHandoff{}
	}
}

func (g *Stage) dispatchOrderedEvent(event gpu.KeyEvent) error {
	if _, _, err := g.updateTextInputBefore(event.Sequence); err != nil {
		return err
	}
	if g.touchSync.closed || !g.validOrderedEpoch() {
		return nil
	}
	switch {
	case event.PhysicalCommand:
		if _, _, err := g.updateTextInputBefore(event.Sequence + 1); err != nil {
			return err
		}
		if g.touchSync.closed || !g.validOrderedEpoch() {
			return nil
		}
		g.dispatchHandoffCommand(event)
	case event.PhysicalText:
		g.dispatchHandoffText(event)
	case event.CommandOwned, event.Down && event.Composing && !event.Passthrough:
		// Composition owns keydown, but releases still reach held-key callbacks.
	default:
		mods := eventModifiers(event)
		if key, ok := orderedLogicalKey(event.Key); ok && (!event.Repeat || repeatableKey(key)) {
			g.dispatchOrderedKey(key, mods, event.Down)
		}
		if event.Down && !event.TextOwned && !event.Control && !event.Meta && !event.Alt {
			g.dispatchOrderedText(event.Text, mods)
		}
	}
	return nil
}

// revokeOrderedInput runs outside queue locks; custom cancellation callbacks
// may yield or publish more events. Only this exact epoch may be acknowledged.
func (g *Stage) revokeOrderedInput(epoch uint64) {
	stream := g.ordered.stream
	g.endTextInput(false)
	if g.textInput != nil {
		g.textInput.releaseTarget()
		g.textInput.handoff = orderedFocusHandoff{}
	}
	clear(g.keyRepeats)
	if stream != nil {
		stream.AcknowledgeCancellation(epoch)
	}
}

func (g *Stage) updateOrderedKeyboard() (changed, surface bool, err error) {
	batch := g.ordered.stream.Drain(nil)
	g.ordered.horizon, g.ordered.epoch, g.ordered.changed, g.ordered.surface = batch.Before, batch.Epoch, false, false
	if batch.Cancelled {
		g.revokeOrderedInput(batch.Epoch)
		return false, false, nil
	}
	for _, event := range batch.Events {
		if g.touchSync.closed || !g.ordered.stream.Current(batch.Epoch) {
			break
		}
		if err = g.dispatchOrderedEvent(event); err != nil {
			return false, false, err
		}
	}
	if !g.touchSync.closed && g.ordered.stream.Current(batch.Epoch) {
		_, _, err = g.updateTextInputBefore(batch.Before)
	}
	return g.ordered.changed, g.ordered.surface, err
}

// Ordinary keys never replay while unfocused, or on the next focus return. A
// valid touch lease can still consume native editing states through this bound.
func (g *Stage) discardUnfocusedOrderedKeys() {
	if !g.hasOrderedInput() {
		return
	}
	batch := g.ordered.stream.Drain(nil)
	g.ordered.horizon, g.ordered.epoch = batch.Before, batch.Epoch
	if batch.Cancelled {
		g.revokeOrderedInput(batch.Epoch)
	}
}

func orderedLogicalKey(native int) (fluidui.Key, bool) {
	for _, key := range keys {
		if int(key.native) == native {
			return key.logical, true
		}
	}
	return "", false
}
