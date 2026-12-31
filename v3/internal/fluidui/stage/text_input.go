package stage

import (
	"image"
	"log"
	"math"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/inpututil"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/textinput"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type inputComposer interface {
	Update() (bool, error)
	Confirm()
	Cancel()
	UpdateCaretBounds(image.Rectangle) error
}

type nativeTextInput struct {
	handoff             orderedFocusHandoff
	lastCommandSequence uint64
	game                *Stage
	owner               *fluidui.UI
	widget              *fluidui.Widget
	target              textinput.Target
	composer            inputComposer
	session             *fluidui.TextInputSession
	received            bool
	touchGesture        uint64
}

func newNativeTextInput(g *Stage) *nativeTextInput {
	n := &nativeTextInput{game: g}
	n.composer = &textinput.Composer{
		OnCommand:    n.orderedCommand,
		OnNewSession: n.begin,
		OnComposition: func(c *textinput.Composition) {
			start, end := c.SelectionRangeInBytes()
			n.compose(c.Text(), start, end)
		},
		OnCommit: func(c *textinput.Commit) {
			before, after := c.SurroundingText()
			n.commit(fluidui.TextInputCommit{Before: before, Text: c.Text(), After: after})
		},
		OnEndByUser: n.endByUser,
	}
	return n
}

func (n *nativeTextInput) begin() *textinput.SessionOptions {
	if n.game.touchSync.closed {
		return nil
	}
	activationRevision := n.game.invalidations
	owner := n.game.UI
	if n.touchGesture != 0 && !n.game.wasFocused && n.owner != nil && !n.currentOwner() {
		n.releaseTarget()
		return nil
	}
	session := owner.BeginTextInput()
	if session == nil {
		n.releaseTarget()
		return nil
	}
	context, ok := session.Context()
	if !ok || owner != n.game.UI || !session.Valid() || !n.game.validOrderedEpoch() {
		session.Cancel()
		n.releaseTarget()
		return nil
	}
	widget, _ := owner.Lookup(owner.Focused())
	if n.owner != owner || n.widget != widget {
		n.target = textinput.NewTarget()
	}
	n.owner, n.widget, n.session = owner, widget, session
	n.handoff.begin(owner, widget, session)
	candidate := n.game.touchSync.candidate
	gesture := n.touchGesture
	activationValid := func() bool {
		return !n.game.touchSync.closed && n.game.UI == owner && n.session == session && session.Valid() && (gesture == 0 || gpu.TouchGestureValid(gesture)) && (candidate == nil || n.game.invalidations == activationRevision && candidate.Valid())
	}
	return &textinput.SessionOptions{NativeCommands: n.game.hasOrderedInput() && n.game.wasFocused, Target: n.target, ActivationValid: activationValid, CaretBounds: inputCaretRectangle(context.CaretBounds), TextBeforeCaret: context.Before, TextAfterCaret: context.After}
}

func (n *nativeTextInput) releaseTarget() {
	n.owner, n.widget, n.session, n.target = nil, nil, nil, textinput.Target{}
	n.touchGesture = 0
}

func (n *nativeTextInput) endByUser() {
	if n.currentOwner() {
		n.owner.Blur()
	}
}

func inputCaretRectangle(b fluidui.Rect) image.Rectangle {
	return image.Rect(int(math.Floor(b.X)), int(math.Floor(b.Y)), int(math.Ceil(b.X+b.W)), int(math.Ceil(b.Y+b.H)))
}

func (n *nativeTextInput) compose(text string, start, end int) {
	if n.session == nil || n.owner != n.game.UI {
		return
	}
	start, end = runeOffset(text, start), runeOffset(text, end)
	if n.session.Update(fluidui.TextComposition{Text: text, SelectionStart: start, SelectionEnd: end}) {
		n.received = true
		n.game.Invalidate()
	}
}

func runeOffset(text string, offset int) int {
	offset = min(max(offset, 0), len(text))
	for offset > 0 && offset < len(text) && !utf8.RuneStart(text[offset]) {
		offset--
	}
	return utf8.RuneCountInString(text[:offset])
}

func (n *nativeTextInput) commit(value fluidui.TextInputCommit) {
	if n.session != nil && n.owner == n.game.UI {
		n.received = true
		n.session.Commit(value)
		n.game.Invalidate()
	}
}

func (g *Stage) updateTextInput() (handled, ownsText bool, err error) {
	return g.updateTextInputBefore(^uint64(0))
}

func (g *Stage) updateTextInputBefore(limit uint64) (handled, ownsText bool, err error) {
	if g.textInput == nil {
		g.textInput = newNativeTextInput(g)
	}
	n := g.textInput
	n.received = false
	if g.UI != nil && g.UI.HostEditsText(uihost.Key{}) {
		// The platform's own controls edit what has focus, and what is typed goes to them.
		if n.session != nil {
			g.endTextInput(false)
		}
		n.releaseTarget()
		return false, true, nil
	}
	ownsText = n.session != nil && n.session.Valid()
	if n.session != nil && (n.owner != g.UI || !n.session.Valid()) {
		g.endTextInput(false)
		if g.hasOrderedInput() {
			n.releaseTarget()
		}
	}
	if ordered, ok := n.composer.(interface{ UpdateBefore(uint64) (bool, error) }); ok {
		handled, err = ordered.UpdateBefore(limit)
	} else {
		handled, err = n.composer.Update()
	}
	ownsText = ownsText || handled || n.received || n.session != nil && n.session.Valid()
	if err == nil && n.session != nil {
		if context, ok := n.session.Context(); ok {
			err = n.composer.UpdateCaretBounds(inputCaretRectangle(context.CaretBounds))
		}
	}
	return
}

func (g *Stage) endTextInput(confirm bool) {
	n := g.textInput
	if n == nil {
		return
	}
	if confirm {
		n.composer.Confirm()
	} else {
		n.composer.Cancel()
	}
	if n.session != nil {
		n.session.Cancel()
		n.session = nil
	}
	var current *fluidui.Widget
	if g.UI != nil {
		current, _ = g.UI.Lookup(g.UI.Focused())
	}
	if n.owner != g.UI || n.widget != current {
		n.releaseTarget()
	}
	g.Invalidate()
}

// refreshTextInput captures caller-driven selection and focus changes before
// the next native input batch can commit against the previous caret.
func (g *Stage) refreshTextInput() error {
	n := g.textInput
	if n == nil || n.session != nil && n.owner == g.UI && n.session.Valid() {
		return nil
	}
	var err error
	if g.hasOrderedInput() {
		_, _, err = g.updateTextInputBefore(g.ordered.horizon)
	} else {
		_, _, err = g.updateTextInput()
	}
	return err
}

// updateKeyboard dispatches the keys and text that came. changed: the interface took some;
// surface: an embedded surface took some (the interface did not change by those).
func (g *Stage) updateKeyboard(mods fluidui.Modifiers, handled, ownsText bool) (changed, surface bool) {
	if handled {
		clear(g.keyRepeats)
	}
	dropText := false
	if !handled {
		focusedBefore := g.UI.Focused()
		for _, key := range keys {
			repeat := g.repeatKeyAt(key.logical, inpututil.KeyPressDuration(key.native))
			if inpututil.IsKeyJustPressed(key.native) || repeat {
				if g.NativeInputObserver != nil {
					g.NativeInputObserver(NativeInputEvent{Type: "key", Key: key.logical, Modifiers: mods})
				}
				hits := g.UI.SurfaceHits()
				consumed, err := g.UI.HostKeyDown(uihost.Key{}, key.logical, mods)
				if err != nil {
					log.Printf("clipboard: %v", err)
				}
				// A repeat is not the press the text came with.
				if consumed && !repeat {
					dropText = true
				}
				if g.UI.SurfaceHits() != hits {
					surface = true
				} else {
					changed = true
				}
			}
			if inpututil.IsKeyJustReleased(key.native) && g.UI.KeyUpWithModifiers(key.logical, mods) {
				changed = true
			}
		}
		if g.UI.Focused() != focusedBefore {
			dropText = true
		}
	}
	if !ownsText && !dropText {
		text := gpu.AppendInputChars(nil)
		if len(text) > 0 && g.NativeInputObserver != nil {
			g.NativeInputObserver(NativeInputEvent{Type: "text", Text: string(text), Modifiers: mods})
		}
		hits := g.UI.SurfaceHits()
		dispatchTextInput(g.UI, text, mods)
		switch {
		case len(text) == 0:
		case g.UI.SurfaceHits() != hits:
			surface = true
		default:
			changed = true
		}
	}
	return
}

func (n *nativeTextInput) currentOwner() bool {
	if n.owner == nil || n.owner != n.game.UI || n.widget == nil || n.owner.Focused() != n.widget.ID {
		return false
	}
	current, ok := n.owner.Lookup(n.widget.ID)
	return ok && current == n.widget
}
func (g *Stage) updateUnfocusedTouchText() error {
	grant := g.touch.deliveredGesture
	fresh := g.touch.deliveredOwner == g.UI && gpu.TouchGestureValid(grant)
	if g.textInput == nil {
		if !fresh {
			return nil
		}
		g.textInput = newNativeTextInput(g)
	}
	n := g.textInput
	if fresh {
		if n.owner != nil && !n.currentOwner() {
			g.endTextInput(false)
			n.releaseTarget()
		}
		n.touchGesture = grant
	}
	live := gpu.TouchGestureValid(n.touchGesture) && (g.touch.active && g.touch.gesture == n.touchGesture || gpu.TouchEditorFocused(n.touchGesture))
	if !fresh && (!live || !n.currentOwner()) {
		if n.touchGesture != 0 || g.hasOrderedInput() {
			g.endTextInput(false)
			n.releaseTarget()
		}
		return nil
	}
	if err := g.prepareLayout(); err != nil {
		return err
	}
	var err error
	if g.hasOrderedInput() {
		_, _, err = g.updateTextInputBefore(g.ordered.horizon)
	} else {
		_, _, err = g.updateTextInput()
	}
	if err != nil {
		return err
	}
	if n.owner != nil && !n.currentOwner() {
		g.endTextInput(false)
		n.releaseTarget()
	}
	return nil
}
