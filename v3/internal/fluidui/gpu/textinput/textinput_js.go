// Copyright 2023 The Ebitengine Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package textinput

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/hostinput"
	"image"
	"syscall/js"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/hook"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/ui"
)

var (
	document = js.Global().Get("document")
	body     = document.Get("body")
)

func init() {
	if !document.Truthy() {
		return
	}
	theTextInputImpl.init()
}

type textInputImpl struct {
	physicalText      string
	physicalScope     uint64
	events            *textInputEvents
	activation        deferredActivation
	pendingActivation deferredActivation

	textareaElement js.Value

	// dummyTextareaElement parks the DOM focus and handles no input.
	// See discardIMEState.
	dummyTextareaElement js.Value

	// sender diffs the textarea against the session's surrounding text in the
	// session path.
	sender diffSender

	// composing reports whether the IME holds a composition for the textarea. iOS
	// Safari reports one through the input event's inputType only.
	composing bool

	// compositionReset preserves iOS's marked-text cleanup after an actual
	// composition, without rewriting ordinary keyboard commits.
	compositionReset bool

	// closedTicks counts consecutive ticks without text inputting.
	// See dismissVirtualKeyboardIfNeeded.
	closedTicks int

	// imeDiscard tracks the IME's composition for an abandoned target.
	imeDiscard imeDiscardState
}

// imeDiscardState is the state of the IME's composition for an abandoned target.
type imeDiscardState int

const (
	// imeDiscardNone marks that the IME holds no composition for an abandoned target.
	imeDiscardNone imeDiscardState = iota

	// imeDiscardNeeded marks that the IME can still hold one. Start discards it, as
	// the next session can start before the abandoned one ends (#3463).
	imeDiscardNeeded

	// imeDiscarding marks that discardIMEState is moving the DOM focus. The events
	// the move fires are the IME's teardown, not the user's input.
	imeDiscarding
)

// markIMEDiscardNeeded records that the IME can still hold a composition for an
// abandoned target.
func (t *textInputImpl) markIMEDiscardNeeded() {
	t.imeDiscard = imeDiscardNeeded
}

// needsIMEDiscard reports whether the IME can still hold a composition for an
// abandoned target.
func (t *textInputImpl) needsIMEDiscard() bool {
	return t.imeDiscard == imeDiscardNeeded
}

// markIMEDiscarded records that the IME no longer holds one.
func (t *textInputImpl) markIMEDiscarded() {
	t.imeDiscard = imeDiscardNone
}

func newTextareaElement(id string) js.Value {
	e := document.Call("createElement", "textarea")
	e.Set("id", id)
	e.Set("autocapitalize", "off")
	e.Set("spellcheck", false)
	e.Set("translate", "no")
	e.Set("wrap", "off")

	style := e.Get("style")
	style.Set("position", "absolute")
	style.Set("left", "0")
	style.Set("top", "0")
	style.Set("opacity", "0")
	style.Set("resize", "none")
	style.Set("cursor", "normal")
	style.Set("pointerEvents", "none")
	style.Set("overflow", "hidden")
	style.Set("tabindex", "-1")
	style.Set("width", "1px")
	style.Set("height", "1px")
	return e
}

func (t *textInputImpl) init() {
	t.sender.events = t.events
	hook.AppendHookOnBeforeUpdate(func() error {
		t.dismissVirtualKeyboardIfNeeded()
		return nil
	})

	t.textareaElement = newTextareaElement("ebitengine-textinput")
	// The dummy must be editable too, or focusing it would dismiss a virtual keyboard.
	t.dummyTextareaElement = newTextareaElement("ebitengine-textinput-dummy")

	t.textareaElement.Call("addEventListener", "compositionstart", js.FuncOf(func(this js.Value, args []js.Value) any {
		t.physicalText = ""
		t.physicalScope = 0
		t.composing = true
		t.compositionReset = true
		return nil
	}))
	t.textareaElement.Call("addEventListener", "compositionend", js.FuncOf(func(this js.Value, args []js.Value) any {
		t.physicalText = ""
		t.physicalScope = 0
		t.composing = false
		t.trySend(commitRegular)
		return nil
	}))
	t.textareaElement.Call("addEventListener", "focusout", js.FuncOf(func(this js.Value, args []js.Value) any {
		if t.imeDiscard == imeDiscarding {
			return nil
		}
		t.events.end()
		return nil
	}))
	t.textareaElement.Call("addEventListener", "keydown", js.FuncOf(func(this js.Value, args []js.Value) any {
		e := args[0]
		t.physicalText = ""
		t.physicalScope = 0
		if e.Get("isTrusted").Truthy() && !t.composing && !e.Get("isComposing").Bool() && !e.Get("ctrlKey").Bool() && !e.Get("altKey").Bool() && !e.Get("metaKey").Bool() && e.Get("code").String() != "" && utf8.RuneCountInString(e.Get("key").String()) == 1 {
			if current := t.events.getActiveSession(); current != nil && current.nativeCommands {
				t.physicalText = e.Get("key").String()
				t.physicalScope = t.events.commandScope()
			}
		}
		if t.composing || e.Get("isComposing").Bool() {
			e.Set("compositionOwned", true)
		}
		if !t.composing && !e.Get("isComposing").Bool() {
			code := e.Get("code").String()
			command := false
			switch code {
			case "ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown", "Home", "End", "PageUp", "PageDown", "Backspace", "Delete", "Tab", "Enter", "Escape":
				command = true
			}
			if !e.Get("altKey").Bool() && (e.Get("ctrlKey").Bool() || e.Get("metaKey").Bool()) {
				switch code {
				case "KeyA", "KeyC", "KeyV", "KeyX", "KeyY", "KeyZ":
					command = true
				}
			}
			// Virtual Backspace must keep its native deleteContentBackward route below.
			// Rewriting the textarea for each deletion interrupts WebKit's editor.
			if isVirtualKeyboard() && (code == "Backspace" || e.Get("key").String() == "Backspace") {
				command = false
			}
			if current := t.events.getActiveSession(); command && current != nil && current.nativeCommands {
				e.Call("preventDefault")
				e.Set("commandOwned", true)
				value := t.textareaElement.Get("value").String()
				caret := convertUTF16CountToByteCount(value, t.textareaElement.Get("selectionStart").Int())
				t.events.send(textInputState{Command: &Command{Trusted: e.Get("isTrusted").Truthy(), Scope: t.events.commandScope(), Key: ui.BrowserKey(e), Code: code, Control: e.Get("ctrlKey").Bool(), Shift: e.Get("shiftKey").Bool(), Alt: e.Get("altKey").Bool(), Meta: e.Get("metaKey").Bool(), Repeat: e.Get("repeat").Bool()}})
				t.events.end()
				t.sender.commandRebase = true
				t.sender.committedValue = value
				t.sender.committedCaretInBytes = caret
				t.sender.committedThisSession = true
				ui.Get().UpdateInputFromEvent(e)
				return nil
			}
		}
		// The application owns selection, clipboard and undo history. Letting
		// the hidden textarea execute the same shortcut creates a second edit
		// (notably historyUndo after a committed composition).
		if !e.Get("isComposing").Bool() && !e.Get("altKey").Bool() && (e.Get("ctrlKey").Bool() || e.Get("metaKey").Bool()) {
			switch e.Get("code").String() {
			case "KeyA", "KeyC", "KeyV", "KeyX", "KeyY", "KeyZ":
				e.Call("preventDefault")
			}
		}
		if e.Get("code").String() == "Tab" {
			e.Call("preventDefault")
		}
		isEnter := e.Get("code").String() == "Enter" || e.Get("key").String() == "Enter"
		if isVirtualKeyboard() && isEnter {
			// On a virtual keyboard, Return commits the text and is forwarded as
			// a KeyEnter press the game acts on (e.g. a newline). preventDefault
			// suppresses the textarea's own literal newline.
			e.Call("preventDefault")
			t.trySend(commitWithPassthroughKey)
			e.Set("passthrough", true)
			ui.Get().UpdateInputFromEvent(e)
			return nil
		}
		if isVirtualKeyboard() && (e.Get("code").String() == "Backspace" || e.Get("key").String() == "Backspace") {
			// The textarea's own deletion fires deleteContentBackward, which the
			// IME path applies; forwarding a raw KeyBackspace too would delete
			// twice, as iOS Safari splits keydown and input across a tick. At the
			// textarea head nothing is deleted and no input fires, so forward the
			// raw key to delete across the line boundary.
			start := t.textareaElement.Get("selectionStart").Int()
			end := t.textareaElement.Get("selectionEnd").Int()
			if start != 0 || end != 0 {
				return nil
			}
		}
		if !e.Get("isComposing").Bool() {
			if isEnter {
				// preventDefault suppresses the textarea's own literal newline; the
				// game acts on the forwarded KeyEnter press instead.
				e.Call("preventDefault")
			}
			ui.Get().UpdateInputFromEvent(e)
		}
		return nil
	}))
	t.textareaElement.Call("addEventListener", "keyup", js.FuncOf(func(this js.Value, args []js.Value) any {
		e := args[0]
		// Call UpdateInputFromEvent even if isComposing is true, in order to make sure the key is released (#3328).
		// When an IME starts, the events can be fired in this order:
		//
		//   1. `keydown` code=KeyA isComposing=false
		//   2. `compositionstart`
		//   3. `keyup` code=KeyA isComposing=true
		//
		// and if `keyup` is ignored, the key A is considered to be pressed forever.
		ui.Get().UpdateInputFromEvent(e)
		return nil
	}))
	t.textareaElement.Call("addEventListener", "beforeinput", js.FuncOf(func(this js.Value, args []js.Value) any {
		e := args[0]
		text, scope := t.physicalText, t.physicalScope
		t.physicalText = ""
		t.physicalScope = 0
		current := t.events.commandScope()
		if scope != 0 && scope == current && text != "" && e.Get("isTrusted").Truthy() && !e.Get("isComposing").Truthy() && !t.composing && e.Get("inputType").String() == "insertText" && e.Get("data").String() == text {
			hostinput.PhysicalText(scope, text)
		}
		return nil
	}))
	t.textareaElement.Call("addEventListener", "input", js.FuncOf(func(this js.Value, args []js.Value) any {
		e := args[0]
		if e.Get("inputType").String() == "insertCompositionText" {
			t.composing = true
			t.compositionReset = true
		}
		// On iOS Safari, `isComposing` can be undefined.
		if e.Get("isComposing").IsUndefined() {
			t.trySend(commitNone)
			return nil
		}
		if e.Get("isComposing").Bool() {
			t.trySend(commitNone)
			return nil
		}
		if e.Get("inputType").String() == "insertLineBreak" {
			t.trySend(commitRegular)
			return nil
		}
		if e.Get("inputType").String() == "insertText" && e.Get("data").Equal(js.Null()) {
			// When a new line is inserted, the 'data' property might be null.
			t.trySend(commitRegular)
			return nil
		}
		// Non-composing mobile input is committed too. Later autocorrection can
		// replace surrounding text through diffSender without leaving these edits
		// provisional (and losing them when the user changes focus).
		t.trySend(commitRegular)
		return nil
	}))
	t.textareaElement.Call("addEventListener", "change", js.FuncOf(func(this js.Value, args []js.Value) any {
		t.trySend(commitRegular)
		return nil
	}))
	body.Call("appendChild", t.textareaElement)
	body.Call("appendChild", t.dummyTextareaElement)
	ui.Get().SetTextInputFocusedFunc(t.textInputElementFocused)

	handler := js.FuncOf(func(this js.Value, args []js.Value) any {
		e := args[0]

		if !e.Get("isTrusted").Bool() || document.Get("hidden").Bool() {
			return nil
		}
		p, ok := t.takeDeferredActivation()
		if !ok {
			return nil
		}

		t.textareaElement.Set("value", "")
		t.textareaElement.Call("focus")
		t.textareaElement.Get("style").Set("left", fmt.Sprintf("%dpx", p.bounds.Min.X))
		t.textareaElement.Get("style").Set("top", fmt.Sprintf("%dpx", p.bounds.Max.Y))
		js.Global().Set("_ebitengine_textinput_x", js.Undefined())
		js.Global().Set("_ebitengine_textinput_y", js.Undefined())
		if document.Get("activeElement").Equal(t.textareaElement) {
			js.Global().Set("_ebitengine_textinput_ready", true)
		}
		return nil
	})
	for _, event := range []string{"mouseup", "touchend", "keyup"} {
		body.Call("addEventListener", event, handler)
	}

	// TODO: What about other events like wheel?
}

// Desktop focus is unrestricted. The VirtualKeyboard-capable mobile path can
// use a still-active trusted gesture after frame-polled input is consumed.
// Other mobile engines retain the synchronous user-event fallback below;
// DOM focus alone does not establish that an iOS keyboard was opened.
func canFocusBrowserTextInputNow() bool {
	if !isVirtualKeyboard() {
		return true
	}
	navigator := js.Global().Get("navigator")
	keyboard, activation := navigator.Get("virtualKeyboard"), navigator.Get("userActivation")
	return keyboard.Truthy() && keyboard.Get("show").Type() == js.TypeFunction && activation.Truthy() && activation.Get("isActive").Truthy()
}

func (t *textInputImpl) Start(bounds image.Rectangle, textBeforeCaret, textAfterCaret string) (<-chan textInputState, func()) {
	if !t.textareaElement.Truthy() {
		return nil, nil
	}

	bounds = caretBoundsInClientNativePixels(bounds)

	// A start deferred by deferStart has completed: the user-interaction handler
	// installed in init focused the textarea and reset its value.
	if js.Global().Get("_ebitengine_textinput_ready").Truthy() {
		t.events.end()
		// An IME carries a composition over to the refocused textarea and finishes it
		// there. Those events describe the abandoned target, and start replays them.
		t.events.clearQueue()
		ch, end := t.events.start()
		js.Global().Get("window").Set("_ebitengine_textinput_ready", js.Undefined())
		// Focusing the textarea has restarted the IME.
		t.markIMEDiscarded()
		t.setSurroundingTextToTextarea(textBeforeCaret, textAfterCaret)
		return ch, end
	}

	// If a textarea is focused, create a session immediately.
	// A virtual keyboard should already be shown on mobile browsers.
	if t.needsIMEDiscard() {
		// A composition is the only IME state that outlives its target, and discarding
		// it costs the textarea its input session.
		if t.composing && document.Get("activeElement").Equal(t.textareaElement) {
			// The focus lands on the dummy, so the deferred branch below runs.
			t.discardIMEState()
		} else {
			t.markIMEDiscarded()
		}
	}

	// Desktop browsers can focus an editor immediately. Deferring until a later
	// keyup discards the characters typed between the canvas click and the next
	// user-activation callback. Capable mobile browsers can use the trusted
	// gesture's remaining activation; others retain the deferred path.
	if canFocusBrowserTextInputNow() && !document.Get("activeElement").Equal(t.textareaElement) {
		t.setSurroundingTextToTextarea(textBeforeCaret, textAfterCaret)
		t.textareaElement.Call("focus")
	}
	if document.Get("activeElement").Equal(t.textareaElement) {
		t.setSurroundingTextToTextarea(textBeforeCaret, textAfterCaret)
		t.positionCaret(bounds)

		t.events.start()
		return t.events.ch, func() {
			t.events.end()
			// Reset the session explicitly, or a new session cannot be created above.
		}
	}

	t.deferStart(bounds)
	return nil, nil
}

// deferStart puts off starting a session until the next user-interaction event,
// where the textarea can take the focus and get an input session (#2898).
func (t *textInputImpl) deferStart(bounds image.Rectangle) {
	if t.activation.generation == 0 {
		t.activation.generation = 1
	}
	t.pendingActivation = t.activation
	t.pendingActivation.bounds = bounds

	t.events.end()
	js.Global().Get("window").Set("_ebitengine_textinput_x", bounds.Min.X)
	js.Global().Get("window").Set("_ebitengine_textinput_y", bounds.Max.Y)
}

// discardIMEState makes the IME let go of the composition it holds for the
// textarea, by parking the DOM focus on the dummy textarea (#3463). The focus is
// left there, and the caller must defer starting a session (#2898).
//
// The textarea must have the DOM focus. The IME discard state is none on return.
func (t *textInputImpl) discardIMEState() {
	t.imeDiscard = imeDiscarding
	defer func() {
		t.imeDiscard = imeDiscardNone
		t.composing = false
		t.compositionReset = false
	}()
	t.dummyTextareaElement.Call("focus")
}

// textInputElementFocused reports whether the DOM focus is on either textarea.
// It rests on the dummy while a start is deferred (see discardIMEState).
func (t *textInputImpl) textInputElementFocused() bool {
	active := document.Get("activeElement")
	return active.Equal(t.textareaElement) || active.Equal(t.dummyTextareaElement)
}

// dismissVirtualKeyboardIfNeeded moves the DOM focus from the textarea to the
// canvas once the caller stops inputting text, dismissing a virtual keyboard.
func (t *textInputImpl) dismissVirtualKeyboardIfNeeded() {
	if !t.textInputElementFocused() {
		t.closedTicks = 0
		return
	}

	// A start deferred to a user-interaction event is pending (#2898). The caret
	// position can be 0, so test for the property's presence.
	if !js.Global().Get("_ebitengine_textinput_x").IsUndefined() || js.Global().Get("_ebitengine_textinput_ready").Truthy() {
		t.closedTicks = 0
		return
	}

	// An active session outlives the event channel, which a commit closes from a DOM
	// event. The deprecated Field keeps the channel open, registering no session.
	if t.events.isOpen() || t.events.getActiveSession() != nil {
		t.closedTicks = 0
		return
	}

	t.closedTicks++
	// This runs before Update, where text inputting reopens. Finishing text inputting
	// in one tick and reopening it in the next leaves one tick closed, so two mean
	// the caller stopped.
	if t.closedTicks < 2 {
		return
	}
	t.closedTicks = 0
	// The game's key listeners are on the canvas element, so it must take the focus.
	ui.Get().FocusCanvas()

	// Blurring the textarea fires events carrying the text it still holds. With no
	// session to receive them, they are queued for the next one.
	t.events.clearQueue()
}

// setSurroundingTextToTextarea writes the text around the caret so later edits
// can be diffed against it, and puts the textarea's caret where the caller's is.
func (t *textInputImpl) setSurroundingTextToTextarea(textBeforeCaret, textAfterCaret string) {
	if t.events.pendingTargetStates() {
		return
	}
	value := textBeforeCaret + textAfterCaret
	// iOS can retain marked text after a composition commit. Reset that state
	// once its queued edits have been applied. Ordinary commits must not reset
	// WebKit's native editing context while later key events are in flight.
	if t.textareaElement.Get("value").String() != value || isVirtualKeyboard() && t.compositionReset {
		t.textareaElement.Set("value", "")
		t.textareaElement.Set("value", value)
	}
	// The caller can move its caret without editing the text. Skip an unchanged
	// selection, which an in-flight accent popup does not survive (#3236).
	caret := max(convertByteCountToUTF16Count(textBeforeCaret, len(textBeforeCaret)), 0)
	if t.textareaElement.Get("selectionStart").Int() != caret || t.textareaElement.Get("selectionEnd").Int() != caret {
		t.textareaElement.Call("setSelectionRange", caret, caret)
	}
	t.compositionReset = false
	t.sender.reset(value)
}

func (t *textInputImpl) trySend(kind commitKind) {

	if t.imeDiscard == imeDiscarding {
		// Moving the focus off the textarea ends a composition, firing events for the
		// target the caller has already taken over.
		return
	}

	s := t.events.getActiveSession()
	if s == nil {
		// No session means the deprecated Field is inputting; it uses the legacy
		// whole-value path.
		// TODO: Remove trySendLegacy and this branch once Field is gone; a
		// Composer session is always active otherwise.
		t.trySendLegacy(kind)
		return
	}

	// Diff the textarea against the session's surrounding text and send the edit
	// as a replacement range (needed for the accent popup, #3236). The textarea
	// is not cleared on commit, so the popup can replace the just-typed character.
	value := t.textareaElement.Get("value").String()
	selStart := t.textareaElement.Get("selectionStart").Int()
	selEnd := t.textareaElement.Get("selectionEnd").Int()
	t.sender.trySend(s, value, selStart, selEnd, isVirtualKeyboard(), kind)
}

func (t *textInputImpl) trySendLegacy(kind commitKind) {
	textareaValue := t.textareaElement.Get("value").String()
	// textareaValue can be an empty value, but this should be sent especially for a compositing text (#3324).

	start := t.textareaElement.Get("selectionStart").Int()
	end := t.textareaElement.Get("selectionEnd").Int()
	startInBytes := convertUTF16CountToByteCount(textareaValue, start)
	endInBytes := convertUTF16CountToByteCount(textareaValue, end)

	t.events.send(textInputState{
		Text:                             textareaValue,
		CompositionSelectionStartInBytes: startInBytes,
		CompositionSelectionEndInBytes:   endInBytes,
		ReplacementStartInBytes:          noReplacement,
		ReplacementEndInBytes:            noReplacement,
		CommitKind:                       kind,
	})

	if kind.committed() {
		t.events.end()
		t.textareaElement.Set("value", "")
	}
}

func isVirtualKeyboard() bool {
	// Assume that a device whose primary pointer is coarse (a touchscreen)
	// uses a software keyboard. This cannot detect an attached hardware
	// keyboard, and reports the device capability rather than whether a
	// virtual keyboard is currently shown.
	//
	// TODO: Use the `navigator.virtualKeyboard` API once it is widely
	// supported to detect the actual virtual keyboard state.
	// https://developer.mozilla.org/en-US/docs/Web/API/Navigator/virtualKeyboard
	return js.Global().Call("matchMedia", "(pointer: coarse)").Get("matches").Bool()
}

type deferredActivation struct {
	target     Target
	generation uint64
	valid      func() bool
	bounds     image.Rectangle
}

func (t *textInputImpl) configureDeferredActivation(target Target, valid func() bool) func() {
	t.activation.generation++
	t.activation.target = target
	t.activation.valid = valid
	generation := t.activation.generation
	return func() {
		if t.activation.generation == generation && t.activation.target == target {
			t.cancelDeferred(target)
		}
	}
}
func (t *textInputImpl) composingForActivation() bool { return t.composing }
func (t *textInputImpl) cancelDeferred(target Target) {
	if t.activation.target != target {
		return
	}
	t.activation.generation++
	t.activation.valid = nil
	t.pendingActivation = deferredActivation{}
	js.Global().Set("_ebitengine_textinput_x", js.Undefined())
	js.Global().Set("_ebitengine_textinput_y", js.Undefined())
}

func (t *textInputImpl) takeDeferredActivation() (deferredActivation, bool) {
	p := t.pendingActivation
	if p.generation == 0 {
		return deferredActivation{}, false
	}
	if p.valid != nil && !p.valid() {
		if t.pendingActivation.generation == p.generation && t.activation.generation == p.generation {
			t.cancelDeferred(p.target)
		}
		return deferredActivation{}, false
	}
	t.events.m.Lock()
	sameTarget := t.events.target == p.target
	t.events.m.Unlock()
	if !sameTarget || t.pendingActivation.generation != p.generation || t.activation.generation != p.generation {
		return deferredActivation{}, false
	}
	t.pendingActivation = deferredActivation{}
	t.activation.valid = nil
	return p, true
}
