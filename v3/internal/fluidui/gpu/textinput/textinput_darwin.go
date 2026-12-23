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

//go:build !ios

package textinput

import (
	"image"
	"math"
	"structs"
	"unsafe"

	"github.com/ebitengine/purego/cstrings"
	"github.com/ebitengine/purego/objc"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/objcutil"
)

type textInputImpl struct {
	events *textInputEvents
	hosted hostedTextSession
}

func (t *textInputImpl) markIMEDiscardNeeded() {
	t.resetHosted()
}

func (t *textInputImpl) Start(bounds image.Rectangle, textBeforeCaret, _ string) (<-chan textInputState, func()) {
	if ch, end, hosted := t.startHosted(bounds, textBeforeCaret); hosted {
		return ch, end
	}
	bounds = caretBoundsInClientNativePixels(bounds)
	var ch <-chan textInputState
	var end func()
	gpu.RunOnMainThread(func() {
		ch, end = t.start(bounds)
	})
	return ch, end
}

func (t *textInputImpl) update(text string, startInBytes, endInBytes int, replacementStartInBytes, replacementEndInBytes int, kind commitKind) {
	t.events.send(textInputState{
		Text:                             text,
		CompositionSelectionStartInBytes: startInBytes,
		CompositionSelectionEndInBytes:   endInBytes,
		ReplacementStartInBytes:          replacementStartInBytes,
		ReplacementEndInBytes:            replacementEndInBytes,
		CommitKind:                       kind,
	})
	if kind.committed() {
		t.endIfNeeded()
	}
}

func (t *textInputImpl) endIfNeeded() {
	t.events.end()
}

var (
	sel_addSubview           = objc.RegisterName("addSubview:")
	sel_alloc                = objc.RegisterName("alloc")
	sel_contentView          = objc.RegisterName("contentView")
	sel_convertRectToScreen  = objc.RegisterName("convertRectToScreen:")
	sel_frame                = objc.RegisterName("frame")
	sel_init                 = objc.RegisterName("init")
	sel_mainWindow           = objc.RegisterName("mainWindow")
	sel_makeFirstResponder   = objc.RegisterName("makeFirstResponder:")
	sel_setFrame             = objc.RegisterName("setFrame:")
	sel_sharedApplication    = objc.RegisterName("sharedApplication")
	sel_window               = objc.RegisterName("window")
	sel_string               = objc.RegisterName("string")
	sel_length               = objc.RegisterName("length")
	sel_characterAtIndex     = objc.RegisterName("characterAtIndex:")
	sel_resignFirstResponder = objc.RegisterName("resignFirstResponder")
	sel_isKindOfClass        = objc.RegisterName("isKindOfClass:")
	sel_array                = objc.RegisterName("array")
	sel_inputContext         = objc.RegisterName("inputContext")
	sel_discardMarkedText    = objc.RegisterName("discardMarkedText")

	class_NSArray            = objc.GetClass("NSArray")
	class_NSView             = objc.GetClass("NSView")
	class_NSAttributedString = objc.GetClass("NSAttributedString")
	idNSApplication          = objc.ID(objc.GetClass("NSApplication"))
)

var theTextInputClient objc.ID

func getTextInputClient() objc.ID {
	if theTextInputClient == 0 {
		class := objc.ID(class_EbitengineTextInputClient)
		theTextInputClient = class.Send(sel_alloc).Send(sel_init)
	}
	return theTextInputClient
}

const nsNotFound = uint(math.MaxInt)

type nsPoint struct {
	_ structs.HostLayout
	x float64
	y float64
}

type nsSize struct {
	_      structs.HostLayout
	width  float64
	height float64
}

type nsRect struct {
	_      structs.HostLayout
	origin nsPoint
	size   nsSize
}

type nsRange struct {
	_        structs.HostLayout
	location uint
	length   uint
}

func (t *textInputImpl) start(bounds image.Rectangle) (<-chan textInputState, func()) {
	t.endIfNeeded()

	tc := getTextInputClient()
	window := idNSApplication.Send(sel_sharedApplication).Send(sel_mainWindow)
	contentView := window.Send(sel_contentView)
	contentView.Send(sel_addSubview, tc)
	window.Send(sel_makeFirstResponder, tc)

	// Discard marked text left over from a previous session. The text input
	// client is shared, so otherwise a previously focused field's uncommitted
	// composition would continue into this session (#3463). This runs at
	// session start, not teardown, because a new session can begin before the
	// previous field ends its own.
	if ctx := tc.Send(sel_inputContext); ctx != 0 {
		ctx.Send(sel_discardMarkedText)
	}

	// Discarding the OS marked text leaves any Go-side queued states describing
	// a composition that no longer exists on the OS side. Clear them so start()
	// does not replay them into the new session as a live composition.
	t.events.clearCompositions()

	r := objc.Send[nsRect](contentView, sel_frame)
	// The Y dirction is upward in the Cocoa coordinate system.
	y := int(r.size.height) - bounds.Max.Y
	// X is shifted a little bit, especially for the accent popup.
	bounds = bounds.Add(image.Pt(6, 0))
	tc.Send(sel_setFrame, nsRect{
		origin: nsPoint{x: float64(bounds.Min.X), y: float64(y)},
		size:   nsSize{width: float64(bounds.Dx()), height: float64(bounds.Dy())},
	})

	return t.events.start()
}

var class_EbitengineTextInputClient objc.Class

func init() {
	var err error
	class_EbitengineTextInputClient, err = objc.RegisterClass(
		"EbitengineTextInputClient",
		class_NSView,
		[]*objc.Protocol{objc.GetProtocol("NSTextInputClient")},
		nil,
		[]objc.MethodDef{
			{
				Cmd: objc.RegisterName("hasMarkedText"),
				Fn:  hasMarkedText,
			},
			{
				Cmd: objc.RegisterName("markedRange"),
				Fn:  markedRange,
			},
			{
				Cmd: objc.RegisterName("selectedRange"),
				Fn:  selectedRange,
			},
			{
				Cmd: objc.RegisterName("setMarkedText:selectedRange:replacementRange:"),
				Fn:  setMarkedText,
			},
			{
				Cmd: objc.RegisterName("unmarkText"),
				Fn:  unmarkText,
			},
			{
				Cmd: objc.RegisterName("validAttributesForMarkedText"),
				Fn:  validAttributesForMarkedText,
			},
			{
				Cmd: objc.RegisterName("attributedSubstringForProposedRange:actualRange:"),
				Fn:  attributedSubstringForProposedRange,
			},
			{
				Cmd: objc.RegisterName("insertText:replacementRange:"),
				Fn:  insertText,
			},
			{
				Cmd: objc.RegisterName("characterIndexForPoint:"),
				Fn:  characterIndexForPoint,
			},
			{
				Cmd: objc.RegisterName("firstRectForCharacterRange:actualRange:"),
				Fn:  firstRectForCharacterRange,
			},
			{
				Cmd: objc.RegisterName("doCommandBySelector:"),
				Fn:  doCommandBySelector,
			},
			{
				Cmd: sel_resignFirstResponder,
				Fn:  resignFirstResponder,
			},
		},
	)
	if err != nil {
		panic(err)
	}
}

// lineView captures the IME-visible text as a single line — the line
// containing the selection, with the marked text spliced in at the selection
// range. All UTF-16 offsets that cross the NSTextInputClient boundary are
// positions within this view.
type lineView struct {
	prefix string // committed bytes [lineStart, selectionStart)
	marked string // f.state.Text
	suffix string // committed bytes [selectionEnd, lineEnd)

	prefixLenInUTF16 int
	markedLenInUTF16 int
	suffixLenInUTF16 int

	lineStartInBytes      int
	selectionStartInBytes int
	selectionEndInBytes   int
}

func newLineView(f *Field) lineView {
	f.mu.Lock()
	defer f.mu.Unlock()

	text := f.text
	selStart := min(max(f.selectionStartInBytes, 0), len(text))
	selEnd := min(max(f.selectionEndInBytes, selStart), len(text))
	lineStart, lineEnd := findLineBounds(text, selStart, selEnd)
	prefix := text[lineStart:selStart]
	suffix := text[selEnd:lineEnd]
	marked := f.state.Text
	return lineView{
		prefix:                prefix,
		marked:                marked,
		suffix:                suffix,
		prefixLenInUTF16:      convertByteCountToUTF16Count(prefix, len(prefix)),
		markedLenInUTF16:      convertByteCountToUTF16Count(marked, len(marked)),
		suffixLenInUTF16:      convertByteCountToUTF16Count(suffix, len(suffix)),
		lineStartInBytes:      lineStart,
		selectionStartInBytes: selStart,
		selectionEndInBytes:   selEnd,
	}
}

// newLineViewFromSession builds a lineView for the active session.
//
// In session-mode the byte offsets treat TextBeforeCaret followed by
// TextAfterCaret as a single buffer (lineStartInBytes is 0 and
// selection*InBytes are len(TextBeforeCaret)). Callers translating these
// back into the application's full text are responsible for adding their
// own line-start offset.
func newLineViewFromSession(s *session) lineView {
	composition := s.loadComposition().text
	prefix := s.textBeforeCaret
	suffix := s.textAfterCaret
	return lineView{
		prefix:                prefix,
		marked:                composition,
		suffix:                suffix,
		prefixLenInUTF16:      convertByteCountToUTF16Count(prefix, len(prefix)),
		markedLenInUTF16:      convertByteCountToUTF16Count(composition, len(composition)),
		suffixLenInUTF16:      convertByteCountToUTF16Count(suffix, len(suffix)),
		lineStartInBytes:      0,
		selectionStartInBytes: len(prefix),
		selectionEndInBytes:   len(prefix),
	}
}

// withIMEView calls fn with a lineView for the current IME target. It prefers
// an active session over a focused Field. Returns false if neither exists.
//
// Reads are race-free: getActiveSession takes activeSessionM, lineView is
// built from immutable-after-publish session fields and the compositionM-
// guarded composition snapshot, and the field path snapshots the field under
// its own lock. There is, however, a brief staleness window:
// when the platform forcibly tears down the channel (e.g. resignFirstResponder),
// the Go-side activeSession pointer is cleared lazily, only when the user's
// next Update observes the channel close. Between teardown and that Update,
// withIMEView returns the session's last-seen composition. The IME sees
// stale-but-valid data; it gets overwritten on the next event.
func withIMEView(fn func(v lineView)) bool {
	if s := theTextInput.events.getActiveSession(); s != nil {
		fn(newLineViewFromSession(s))
		return true
	}
	return withFocusedField(func(f *Field) {
		fn(newLineView(f))
	})
}

func utf16ToByteWithin(s string, utf16Pos int) int {
	if utf16Pos <= 0 {
		return 0
	}
	b := convertUTF16CountToByteCount(s, utf16Pos)
	if b < 0 {
		return len(s)
	}
	return b
}

// utf16PosToTextByte converts a UTF-16 position in the lineView's content
// (prefix + marked + suffix) to a byte offset in the underlying text.
// Positions in the prefix region map to bytes [lineStart, selectionStart);
// positions in the suffix region map to [selectionEnd, lineEnd). Positions
// strictly inside the marked region have no underlying byte and return -1;
// the caller should resolve such positions to selectionStart or selectionEnd
// as appropriate.
func (v *lineView) utf16PosToTextByte(utf16Pos int) int {
	if utf16Pos <= v.prefixLenInUTF16 {
		return v.lineStartInBytes + utf16ToByteWithin(v.prefix, utf16Pos)
	}
	if utf16Pos < v.prefixLenInUTF16+v.markedLenInUTF16 {
		return -1
	}
	// utf16Pos is at or past the marked region's right edge, so the matching
	// byte is in the suffix. The suffix begins at view UTF-16 offset
	// prefixLen+markedLen and at byte selectionEnd.
	suffixUTF16Pos := utf16Pos - v.prefixLenInUTF16 - v.markedLenInUTF16
	return v.selectionEndInBytes + utf16ToByteWithin(v.suffix, suffixUTF16Pos)
}

func hasMarkedText(_ objc.ID, _ objc.SEL) bool {
	var has bool
	withIMEView(func(v lineView) {
		has = len(v.marked) > 0
	})
	return has
}

func markedRange(_ objc.ID, _ objc.SEL) nsRange {
	r := nsRange{location: nsNotFound, length: 0}
	withIMEView(func(v lineView) {
		if len(v.marked) == 0 {
			return
		}
		r = nsRange{location: uint(v.prefixLenInUTF16), length: uint(v.markedLenInUTF16)}
	})
	return r
}

func selectedRange(_ objc.ID, _ objc.SEL) nsRange {
	r := nsRange{location: nsNotFound, length: 0}
	withIMEView(func(v lineView) {
		// During composition the caret sits at the start of the marked region.
		// Without composition, an active non-collapsed field selection is hidden
		// from the IME (its bytes are not part of the view), so report a
		// collapsed selection at the same boundary. macOS rarely consults this
		// when no composition is active.
		r = nsRange{location: uint(v.prefixLenInUTF16), length: 0}
	})
	return r
}

func setMarkedText(_ objc.ID, _ objc.SEL, str objc.ID, selectedRange nsRange, replacementRange nsRange) {
	// selectionStart's origin is the beginning of the inserted text.
	// replaceStart's origin is also the beginning of the inserted text (= the marked text in the current implementation).
	// As the text argument already represents the complete marked text, it seems fine to ignore the replaceStart and replaceLen arguments.
	//
	// https://developer.apple.com/documentation/appkit/nstextinputclient/setmarkedtext(_:selectedrange:replacementrange:)?language=objc

	if str.Send(sel_isKindOfClass, objc.ID(class_NSAttributedString)) != 0 {
		str = str.Send(sel_string)
	}

	t := cstrings.NSStringToString(str)

	startInBytes := convertUTF16CountToByteCount(t, int(selectedRange.location))
	endInBytes := convertUTF16CountToByteCount(t, int(selectedRange.location+selectedRange.length))
	theTextInputImpl.update(t, startInBytes, endInBytes, noReplacement, noReplacement, commitNone)
}

func unmarkText(_ objc.ID, _ objc.SEL) {
	// Do nothing
}

func validAttributesForMarkedText(_ objc.ID, _ objc.SEL) objc.ID {
	return objc.ID(class_NSArray).Send(sel_array)
}

func attributedSubstringForProposedRange(_ objc.ID, _ objc.SEL, _ nsRange, _ unsafe.Pointer) objc.ID {
	return 0 // nil
}

func insertText(_ objc.ID, _ objc.SEL, str objc.ID, replacementRange nsRange) {
	if str.Send(sel_isKindOfClass, objc.ID(class_NSAttributedString)) != 0 {
		str = str.Send(sel_string)
	}

	if str.Send(sel_length) == 1 && str.Send(sel_characterAtIndex, 0) < 0x20 {
		return
	}

	// replaceStart's origin is the beginning of the current text.
	//
	// https://developer.apple.com/documentation/appkit/nstextinputclient/inserttext(_:replacementrange:)?language=objc

	t := cstrings.NSStringToString(str)

	replStartInBytes, replEndInBytes := noReplacement, noReplacement
	withIMEView(func(v lineView) {
		if replacementRange.location >= nsNotFound {
			return
		}
		startUTF16 := int(replacementRange.location)
		endUTF16 := int(replacementRange.location + replacementRange.length)
		// A range overlapping the marked region expands to cover the whole
		// region: the marked text is not present in the underlying buffer,
		// so its boundaries are selectionStart and selectionEnd.
		if b := v.utf16PosToTextByte(startUTF16); b >= 0 {
			replStartInBytes = b
		} else {
			replStartInBytes = v.selectionStartInBytes
		}
		if b := v.utf16PosToTextByte(endUTF16); b >= 0 {
			replEndInBytes = b
		} else {
			replEndInBytes = v.selectionEndInBytes
		}
	})
	theTextInputImpl.update(t, 0, len(t), replStartInBytes, replEndInBytes, commitRegular)
}

func characterIndexForPoint(_ objc.ID, _ objc.SEL, _ nsPoint) uint64 {
	return 0
}

func firstRectForCharacterRange(self objc.ID, _ objc.SEL, rang nsRange, actualRange *nsRange) nsRect {
	if actualRange != nil {
		withIMEView(func(v lineView) {
			actualRange.location = uint(v.prefixLenInUTF16)
			// 0 seems to work correctly.
			// See https://developer.apple.com/documentation/appkit/nstextinputclient/firstrect(forcharacterrange:actualrange:)?language=objc
			// > If the length of aRange is 0 (as it would be if there is nothing selected at the insertion point),
			// > the rectangle coincides with the insertion point, and its width is 0.
			actualRange.length = 0
		})
	}

	window := self.Send(sel_window)
	frame := objc.Send[nsRect](self, sel_frame)
	return objc.Send[nsRect](window, sel_convertRectToScreen, frame)
}

func doCommandBySelector(_ objc.ID, _ objc.SEL, _ objc.SEL) {
	// Do nothing
}

func resignFirstResponder(self objc.ID, cmd objc.SEL) bool {
	theTextInputImpl.endIfNeeded()
	return objcutil.SendSuper[bool](self, class_EbitengineTextInputClient, cmd)
}
