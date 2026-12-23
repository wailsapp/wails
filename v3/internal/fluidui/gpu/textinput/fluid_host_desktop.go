//go:build windows || (darwin && !ios)

package textinput

import (
	"image"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/ui"
)

func (t *textInputImpl) startHosted(bounds image.Rectangle, textBeforeCaret string) (<-chan textInputState, func(), bool) {
	registered := ui.Get().SetHostedTextInputHandlers(func(text string, start, end int) {
		t.events.send(textInputState{Text: text, CompositionSelectionStartInBytes: start, CompositionSelectionEndInBytes: end, ReplacementStartInBytes: noReplacement, ReplacementEndInBytes: noReplacement, CommitKind: commitNone})
	}, func(text string) {
		if channel := commitHostedText(t.events, text); channel != nil {
			gpu.RunOnMainThread(func() { t.hosted.endIfChannel(channel) })
		}
	}, t.events.isOpen)
	if !registered {
		return nil, nil, false
	}
	bounds = caretBoundsInClientNativePixels(bounds)
	ch, _ := t.events.start()
	var endSelection func()
	gpu.RunOnMainThread(func() {
		endSelection = t.hosted.bind(ch, func() func() {
			return ui.Get().BeginHostedTextInputSelection(hostedCaretUTF16(textBeforeCaret))
		})
		ui.Get().HostedTextInputCaret(bounds.Min.X, bounds.Min.Y, bounds.Dx(), bounds.Dy())
	})
	return ch, func() { endHostedSession(t.events, ch, endSelection) }, true
}

func (t *textInputImpl) resetHosted() {
	gpu.RunOnMainThread(func() { ui.Get().ResetHostedTextInput() })
}

// Repeated bare Start calls can reuse one open event channel. Its native lease
// must survive those caret updates without resetting an in-progress preedit.
type hostedTextSession struct {
	channel      chan textInputState
	endSelection func()
}

func (s *hostedTextSession) bind(channel chan textInputState, begin func() func()) func() {
	if s.channel != channel {
		if s.endSelection != nil {
			s.endSelection()
		}
		s.channel = channel
		s.endSelection = begin()
	}
	return s.endSelection
}

func (s *hostedTextSession) endIfChannel(channel chan textInputState) {
	if s.channel == channel && s.endSelection != nil {
		s.endSelection()
	}
}

func commitHostedText(events *textInputEvents, text string) chan textInputState {
	events.m.Lock()
	channel := events.ch
	events.m.Unlock()
	if !events.send(textInputState{Text: text, ReplacementStartInBytes: noReplacement, ReplacementEndInBytes: noReplacement, CommitKind: commitRegular}) {
		return nil
	}
	endHostedChannel(events, channel)
	return channel
}

func endHostedSession(events *textInputEvents, channel chan textInputState, endSelection func()) {
	endHostedChannel(events, channel)
	endSelection()
}

func endHostedChannel(events *textInputEvents, channel chan textInputState) {
	events.m.Lock()
	if events.ch == channel {
		events.doEnd()
	}
	events.m.Unlock()
}

func hostedCaretUTF16(text string) int {
	length := 0
	for _, r := range text {
		length++
		if r > 0xffff {
			length++
		}
	}
	return length
}
