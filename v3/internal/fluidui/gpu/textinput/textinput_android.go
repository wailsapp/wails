// Copyright 2026 The Ebitengine Authors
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
	"image"
	"sync"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/hook"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/ui"
)

// The Android text input integration mirrors the browser backend: a hidden
// EditText in EbitenView, seeded with the session's surrounding text, takes
// the focus, and every state it reports is diffed against the session's
// baseline by diffSender.
//
// The EditText is driven through [fluidui.TextInputDriver], whose calls the view
// posts to the UI thread. States reported for a superseded seeding are told
// apart by the generation number they carry.

func init() {
	t := &theTextInputImpl
	t.sender.events = t.events
	ui.Get().SetTextInputStateCallback(t.onState)
	ui.Get().SetTextInputEndByUserCallback(t.onEndByUser)
	hook.AppendHookOnBeforeUpdate(func() error {
		t.dismissVirtualKeyboardIfNeeded()
		return nil
	})
}

type textInputImpl struct {
	events *textInputEvents
	sender diffSender

	// gate arbitrates the asynchronous reseeding: the states the platform
	// reports carry back the generation of the seed its buffer was on.
	gate seedGate

	// active reports whether text inputting has been requested and not
	// dismissed. closedTicks counts consecutive ticks without text inputting;
	// see dismissVirtualKeyboardIfNeeded.
	active      bool
	closedTicks int

	// legacyCleared drops the states fired by the legacy path clearing the
	// text buffer.
	legacyCleared bool

	// platform is the platform buffer as it last reported itself.
	platform platformBuffer

	mu sync.Mutex
}

// platformBuffer is a report of the platform text buffer, and the target it was
// editing then.
type platformBuffer struct {
	text                                string
	selectionStartInUTF16, selectionEnd int
	composing                           bool
	target                              uint64
	known                               bool
}

func (t *textInputImpl) markIMEDiscardNeeded() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.gate.abandon()
}

func (t *textInputImpl) Start(bounds image.Rectangle, textBeforeCaret, textAfterCaret string) (<-chan textInputState, func()) {
	bounds = androidCaretBounds(bounds)
	value := textBeforeCaret + textAfterCaret
	caret := max(convertByteCountToUTF16Count(textBeforeCaret, len(textBeforeCaret)), 0)
	if t.continuePlatformText(value, caret) {
		ch, end := t.events.start()
		if !ui.Get().MovePlatformTextInput(bounds) {
			end()
			return nil, nil
		}
		return ch, end
	}
	generation := t.recordStart(value)

	ch, end := t.events.start()

	if !ui.Get().StartPlatformTextInput(value, caret, caret, bounds, generation) {
		// No driver is registered: the view predates text input support.
		end()
		return nil, nil
	}
	return ch, end
}

// androidCaretBounds converts the caret's bounds to the platform's pixels;
// tests, which have no game, replace it.
var androidCaretBounds = caretBoundsInClientNativePixels

// continuePlatformText reports whether a session starting with value and the
// caret at caret, in UTF-16 units, goes on with the platform buffer as it is
// rather than seeding it: while edits for the target are still on their way,
// whose diffs go on from the buffer they were made in, or when the buffer
// already is the session's text, which becomes the diff baseline.
func (t *textInputImpl) continuePlatformText(value string, caret int) bool {
	pending := t.events.pendingTargetStates()
	target := t.events.commandScope()
	t.mu.Lock()
	defer t.mu.Unlock()
	// A cancelled session abandons its generation, whose reports are dropped
	// from then on: the next session needs a generation of its own.
	if !t.active || target == 0 || t.gate.abandoned >= t.gate.generation {
		return false
	}
	if !pending {
		p := t.platform
		if !p.known || p.target != target || p.composing || p.text != value || p.selectionStartInUTF16 != caret || p.selectionEnd != caret {
			return false
		}
		t.sender.reset(value)
	}
	t.closedTicks = 0
	return true
}

// recordStart records value as the next seed and returns its generation. The
// diff baseline is not switched here: until the platform applies the seed, the
// buffer still holds the previous target, whose states keep flowing through
// the sender (see seedGate).
func (t *textInputImpl) recordStart(value string) int {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.active = true
	t.closedTicks = 0
	return t.gate.start(value)
}

// onState handles a state reported by the platform text buffer.
func (t *textInputImpl) onState(text string, selectionStartInUTF16, selectionEndInUTF16, composingStartInUTF16, composingEndInUTF16 int, passthroughKey bool, generation int) {
	kind := commitRegular
	switch {
	case composingStartInUTF16 >= 0 && composingEndInUTF16 >= 0:
		kind = commitNone
	case passthroughKey:
		kind = commitWithPassthroughKey
	}

	// Evaluated outside t.mu: the focus lock is taken with no other lock held.
	fieldFocused := withFocusedField(func(*Field) {})

	if t.handleState(text, selectionStartInUTF16, selectionEndInUTF16, kind, generation, fieldFocused) {
		ui.Get().StartPlatformTextInput("", 0, 0, image.Rectangle{}, t.currentGeneration())
	}
}

// handleState reports the state and returns whether the platform text buffer
// must be cleared.
func (t *textInputImpl) handleState(text string, selectionStartInUTF16, selectionEndInUTF16 int, kind commitKind, generation int, fieldFocused bool) (clearBuffer bool) {
	t.mu.Lock()
	defer t.mu.Unlock()

	resetBaseline, ok := t.gate.admit(generation)
	if !ok {
		return false
	}
	t.platform = platformBuffer{text: text, selectionStartInUTF16: selectionStartInUTF16, selectionEnd: selectionEndInUTF16,
		composing: kind == commitNone, target: t.events.commandScope(), known: true}
	if resetBaseline {
		t.sender.reset(t.gate.pendingValue)
	}

	// Between a session's commit and the next session, which the content starts
	// on its own thread, the person goes on typing. The diff goes on from the
	// buffer the commit left, so the edit is queued for the next session rather
	// than dropped as a stray report.
	if t.active && t.sender.committedThisSession && t.events.getActiveSession() == nil && t.events.commandScope() != 0 {
		t.sender.trySend(nil, text, selectionStartInUTF16, selectionEndInUTF16, true, kind)
		return false
	}

	// The selection does not track the preedit on a virtual keyboard; see
	// compositionSelectionInBytes.
	return handlePlatformState(t.events, &t.sender, &t.legacyCleared, text, selectionStartInUTF16, selectionEndInUTF16, true, kind, fieldFocused)
}

// onEndByUser handles the user ending text inputting from the platform
// side, e.g. with the Back key hiding the virtual keyboard: the open session
// ends, recording the ending as the user's.
func (t *textInputImpl) onEndByUser() {
	t.events.endByUser()
}

// currentGeneration returns the current seeding generation.
func (t *textInputImpl) currentGeneration() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.gate.generation
}

// shouldDismiss reports whether the caller stopped inputting text and the
// virtual keyboard is to be dismissed.
func (t *textInputImpl) shouldDismiss() bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.active {
		t.closedTicks = 0
		return false
	}
	if t.events.isOpen() || t.events.getActiveSession() != nil {
		t.closedTicks = 0
		return false
	}
	t.closedTicks++
	// This runs before Update, where text inputting reopens. Finishing text
	// inputting in one tick and reopening it in the next leaves one tick
	// closed, so two mean the caller stopped.
	if t.closedTicks < 2 {
		return false
	}
	t.closedTicks = 0
	t.active = false
	return true
}

// dismissVirtualKeyboardIfNeeded dismisses the virtual keyboard once the
// caller stops inputting text.
func (t *textInputImpl) dismissVirtualKeyboardIfNeeded() {
	if !t.shouldDismiss() {
		return
	}
	ui.Get().DismissPlatformTextInput()
	// Dismissing fires states carrying the text the buffer still holds. With
	// no session to receive them, they are queued for the next one.
	t.events.clearQueue()
}

// readVirtualKeyboard reports whether a virtual keyboard is shown and the
// client-area region it leaves visible, in native pixels. ok is false when the
// region is unknown.
func readVirtualKeyboard() (visible bool, visibleClientRegion image.Rectangle, ok bool) {
	return ui.Get().VirtualKeyboardState()
}
