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
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/hostinput"
	"image"
	"sync"
	"unicode/utf8"
)

// sessionState describes whether a session has closed and how.
type sessionState int

const (
	sessionStateOpen sessionState = iota

	// sessionStateClosed is any closing but the user's: a commit, a
	// cancellation, or a platform-side teardown.
	sessionStateClosed

	// sessionStateClosedByUser is the user ending text inputting from the
	// platform side, e.g. by dismissing the virtual keyboard.
	sessionStateClosedByUser
)

// session is one IME composition session.
//
// A session lives from startSession until one of:
//   - the IME commits (IsCommitted becomes true),
//   - the platform tears down the session (e.g. OS focus loss),
//   - Cancel is called.
//
// Update must be called once per tick to drain platform events. Without
// Update, the session never observes commits or platform-side teardown,
// even if the underlying composition state visible to platform IME query
// callbacks is kept up to date.
type session struct {
	// The browser diff baseline remains owned during a Composer callback.
	holdForCallback bool
	nativeCommands  bool
	command         *Command
	deferred        *textInputState
	ch              <-chan textInputState
	end             func()
	events          *textInputEvents
	state           sessionState

	textBeforeCaret string
	textAfterCaret  string

	// caretBounds is where the caret was when the session started. The caret cannot move
	// vertically within a session: a line break commits instead of joining the preedit, and a
	// caller-driven move must confirm the session first.
	caretBounds image.Rectangle

	// Composition state, written by the user goroutine in Update and read
	// by the platform's IME query callbacks on the platform thread. The
	// mutex guards those cross-thread reads.
	compositionM sync.Mutex
	composition  Composition

	// composingThisUpdate is true if the most recent Update drained any
	// non-committed state. It captures transient activity that the
	// composition-text snapshot misses — for example, when a backspace
	// clears the preedit to empty within the same tick. Touched only from
	// the user goroutine in Update / IsCompositing.
	composingThisUpdate bool

	// Committed-state fields, populated by Update when a committed state is
	// drained. Valid only after IsCommitted returns true.
	commitKind commitKind
	commit     Commit
}

// setComposition updates the composition state. It must be called from the
// user goroutine.
func (s *session) setComposition(text string, selStart, selEnd int) {
	s.compositionM.Lock()
	defer s.compositionM.Unlock()
	s.composition.text = text
	s.composition.selStart = selStart
	s.composition.selEnd = selEnd
}

// loadComposition returns the latest composition text seen from the platform IME.
func (s *session) loadComposition() Composition {
	s.compositionM.Lock()
	defer s.compositionM.Unlock()
	return s.composition
}

// markClosed transitions s to closed and clears the active-session pointer if
// it points at s. callPlatformEnd controls whether to invoke the platform end
// callback, which releases what the platform holds for the session; pass
// false only when the platform tore the session down by itself.
func (s *session) markClosed(callPlatformEnd bool) {
	if s.events.takeEndedByUser() {
		s.state = sessionStateClosedByUser
	} else {
		s.state = sessionStateClosed
	}
	clearVirtualKeyboardFromUI()
	if callPlatformEnd {
		s.end()
	}
	if !s.holdForCallback || s.command == nil && !s.IsCommitted() {
		s.events.clearActiveSessionIf(s)
	}
}

// startSession begins a new IME session at the given caret.
//
// A session already owning the platform IME is cancelled first.
//
// If opts is nil, zero-value defaults are used.
//
// startSession returns (nil, nil) when a session cannot be started in the
// current environment. This covers both permanently unsupported platforms
// (e.g. Xbox, JS without a DOM) and transient conditions (e.g. iOS Safari
// requires a user-interaction event to focus, or noime polled with no input
// this tick). Callers should treat a nil session as "try again next tick or
// fall back to plain key handling."
//
// A non-nil error indicates a bug in the caller — currently only
// TextBeforeCaret or TextAfterCaret containing invalid UTF-8.
func startSession(opts *SessionOptions) (*session, error) {
	s, _, err := startSessionWithActivation(opts)
	return s, err
}
func startSessionWithActivation(opts *SessionOptions) (*session, func(), error) {
	if opts == nil {
		opts = &SessionOptions{}
	}
	if !utf8.ValidString(opts.TextBeforeCaret) {
		return nil, nil, fmt.Errorf("textinput: TextBeforeCaret is not valid UTF-8")
	}
	if !utf8.ValidString(opts.TextAfterCaret) {
		return nil, nil, fmt.Errorf("textinput: TextAfterCaret is not valid UTF-8")
	}

	// Only one session can own the platform IME, and the previous one's teardown
	// closes the event channel this session is about to be handed.
	if theTextInput.events.selectTarget(opts.Target) {
		theTextInput.abandonTarget()
	}
	theTextInput.cancelSessionIfNeeded()
	cancel := configureDeferredActivation(opts.Target, opts.ActivationValid)

	ch, end := startTextInput(opts.CaretBounds, opts.TextBeforeCaret, opts.TextAfterCaret)
	if ch == nil {
		return nil, cancel, nil
	}
	s := &session{
		nativeCommands:  opts.NativeCommands,
		ch:              ch,
		end:             end,
		events:          &theTextInput.events,
		textBeforeCaret: opts.TextBeforeCaret,
		textAfterCaret:  opts.TextAfterCaret,
		caretBounds:     opts.CaretBounds,
	}
	theTextInput.events.setActiveSession(s)
	return s, cancel, nil
}

// Update pumps platform IME events queued since the last call. Callers must
// invoke Update once per tick to observe composition updates, commits, and
// platform-side teardown.
func (s *session) Update() error { return s.updateBefore(^uint64(0)) }

func (s *session) updateForComposer(limit uint64) error {
	s.holdForCallback = s.nativeCommands
	defer func() { s.holdForCallback = false }()
	return s.updateBefore(limit)
}

func (s *session) updateBefore(limit uint64) error {
	if s.IsClosed() {
		return nil
	}
	reportVirtualKeyboardToUI(s.caretBounds)
	s.composingThisUpdate = false
	for {
		if hostinput.Revoked() {
			s.Cancel()
			return nil
		}
		var st textInputState
		var ok bool
		if s.deferred != nil {
			st = *s.deferred
			s.deferred = nil
			ok = true
		} else {
			select {
			case st, ok = <-s.ch:
			default:
				return nil
			}
		}
		if ok && st.Sequence >= limit {
			s.deferred = &st
			return nil
		}

		if !ok {
			s.markClosed(false)
			return nil
		}
		if st.Error != nil {
			// The platform holds the session even after it reported an
			// error, so release it here as the commit path does.
			s.markClosed(true)
			return st.Error
		}
		if st.Command != nil {
			s.command = st.Command
			s.markClosed(true)
			return nil
		}
		if st.CommitKind.committed() {
			replStart := st.ReplacementStartInBytes
			replEnd := st.ReplacementEndInBytes
			preLen := len(s.textBeforeCaret)
			switch {
			case st.CommandRelative:
				exactContext := s.textBeforeCaret == st.ExpectedBefore && s.textAfterCaret == st.ExpectedAfter
				if (replStart != 0 || replEnd != 0) && !exactContext {
					s.Cancel()
					return nil
				}
				value := s.textBeforeCaret + s.textAfterCaret
				replStart += preLen
				replEnd += preLen
				boundary := func(i int) bool { return i == len(value) || i >= 0 && i < len(value) && utf8.RuneStart(value[i]) }
				if replStart < 0 || replEnd < replStart || replEnd > len(value) || !boundary(replStart) || !boundary(replEnd) || !utf8.ValidString(st.Text) || value[replStart:replEnd] != st.ExpectedRemoved {
					s.Cancel()
					return nil
				}
			case st.ReplacementRelativeToCaret:
				// The edit was diffed against a buffer whose caret sat where
				// this session's does, but whose surrounding text was the
				// previous session's. Clamp: this session decides how much
				// text around the caret it exposes.
				total := preLen + len(s.textAfterCaret)
				replStart = min(max(preLen+replStart, 0), total)
				replEnd = min(max(preLen+replEnd, replStart), total)
			case replStart == noReplacement || replEnd == noReplacement:
				replStart = preLen
				replEnd = preLen
			default:
				// The edit was diffed against the session that was active
				// when it was reported, which may not be this one: keep it
				// inside this session's text.
				value := s.textBeforeCaret + s.textAfterCaret
				replStart = min(max(replStart, 0), len(value))
				replEnd = min(max(replEnd, replStart), len(value))
				for replStart > 0 && replStart < len(value) && !utf8.RuneStart(value[replStart]) {
					replStart--
				}
				for replEnd < len(value) && !utf8.RuneStart(value[replEnd]) {
					replEnd++
				}
			}
			s.commitKind = st.CommitKind
			s.commit = Commit{
				text:            st.Text,
				textBeforeCaret: s.textBeforeCaret,
				textAfterCaret:  s.textAfterCaret,
				replStart:       replStart,
				replEnd:         replEnd,
				passthroughKey:  st.CommitKind == commitWithPassthroughKey,
			}
			s.markClosed(true)
			return nil
		}
		// Non-committed state: mirror the preedit into composition so
		// Composition() reflects it. composingThisUpdate flags the
		// activity so IsCompositing reports true even when the
		// resulting preedit is empty (e.g. backspace cleared it within
		// the same tick).
		s.setComposition(st.Text, st.CompositionSelectionStartInBytes, st.CompositionSelectionEndInBytes)
		s.composingThisUpdate = true
	}
}

// Composition returns the current preedit text and the IME-side selection
// within it. Returns the zero value when no composition is in progress.
func (s *session) Composition() Composition {
	return s.loadComposition()
}

// IsCompositing reports whether the IME currently owns input on this session.
// True when the preedit is non-empty, or when the most recent Update drained
// any non-committed state (covers the tick in which the IME consumes a key
// like backspace that empties the preedit). Returns false once the session
// has closed, regardless of any stale composition state.
func (s *session) IsCompositing() bool {
	if s.IsClosed() {
		return false
	}
	if s.composingThisUpdate {
		return true
	}
	return s.loadComposition().text != ""
}

// IsCommitted reports whether the session ended because the IME committed.
// Implies IsClosed. Once IsCommitted returns true, Commit returns the data
// the IME recorded.
func (s *session) IsCommitted() bool {
	return s.commitKind.committed()
}

// IsCommittedWithPassthroughKey reports whether the commit arrived with a key
// press that also passes through to the game. Defined only when IsCommitted
// returns true.
func (s *session) IsCommittedWithPassthroughKey() bool {
	return s.commitKind == commitWithPassthroughKey
}

// Commit returns the IME's committed text and the byte range that the
// text replaces in the joined TextBeforeCaret+TextAfterCaret buffer.
//
// Defined only when IsCommitted returns true; otherwise returns the zero
// value.
func (s *session) Commit() *Commit {
	return &s.commit
}

// compositionAsCommit returns a Commit that inserts the current composition at
// the caret with no surrounding-text replacement, as if the IME had committed
// the preedit.
func (s *session) compositionAsCommit() *Commit {
	preLen := len(s.textBeforeCaret)
	return &Commit{
		text:            s.loadComposition().text,
		textBeforeCaret: s.textBeforeCaret,
		textAfterCaret:  s.textAfterCaret,
		replStart:       preLen,
		replEnd:         preLen,
	}
}

// IsClosed reports whether the session has ended for any reason.
// IsClosed becomes true after Update observes a commit, after the platform
// unilaterally ends the session, or after Cancel is called.
func (s *session) IsClosed() bool {
	return s.state != sessionStateOpen
}

// IsClosedByUser reports whether the session closed because the user ended
// text inputting from the platform side, e.g. by dismissing the virtual
// keyboard. Implies IsClosed.
func (s *session) IsClosedByUser() bool {
	return s.state == sessionStateClosedByUser
}

// Cancel aborts an in-progress composition and releases the platform IME.
//
// Cancel is a no-op if the session is already closed. Callers must either
// observe a commit via Update or call Cancel; otherwise the platform IME may
// be left in an indeterminate state.
func (s *session) Cancel() {
	if s.IsClosed() {
		return
	}
	s.markClosed(true)
	theTextInput.abandonTarget()
}
