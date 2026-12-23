//go:build windows || (darwin && !ios) || (linux && !android)

package ui

import (
	"math"
	"testing"
)

func TestHostedWindowsKeepSeparateInputAndGameContexts(t *testing.T) {
	u := &UserInterface{}
	if err := u.init(); err != nil {
		t.Fatal(err)
	}
	first := &hostedWindow{backend: &hostBackend{UserInterface: u}, context: &context{screenWidth: 400}}
	second := &hostedWindow{backend: &hostBackend{UserInterface: u}, context: &context{screenWidth: 700}}
	first.backend.state = HostFrame{Width: 400, Height: 300, Focused: true}
	second.backend.state = HostFrame{Width: 700, Height: 500}
	first.backend.applyInput(HostInput{Kind: "key", Key: int(KeyA), Down: true})
	second.backend.applyInput(HostInput{Kind: "key", Key: int(KeyB), Down: true})
	for _, current := range []*hostedWindow{first, second, first, second} {
		current.activate()
		if u.context != current.context {
			t.Fatal("window activation replaced another game's retained context")
		}
		if u.IsFocused() != current.backend.state.Focused {
			t.Fatal("focus belongs to the wrong window")
		}
		width, _ := u.Window().Size()
		if width != int(current.backend.state.Width) {
			t.Fatal("window command/metrics backend not switched")
		}
		var state InputState
		u.readInputState(&state)
		if current == first {
			if state.KeyPressedTimes[KeyA] == 0 || state.KeyPressedTimes[KeyB] != 0 {
				t.Fatal("second window input leaked into first")
			}
		} else if state.KeyPressedTimes[KeyB] == 0 || state.KeyPressedTimes[KeyA] != 0 {
			t.Fatal("first window input leaked into second")
		}
	}
	first.backend.applyInput(HostInput{Kind: "focus-lost"})
	if !second.backend.keys[KeyB] {
		t.Fatal("one window losing focus released another window's keys")
	}
	first.closed = true
	first.activate()
	if u.context != second.context {
		t.Fatal("closed window became active again")
	}
}

func TestHostedWindowsRouteTheSingleNativeTextSession(t *testing.T) {
	previous := hostedTextInput
	t.Cleanup(func() { hostedTextInput = previous })
	u := &UserInterface{}
	first := &hostedWindow{backend: &hostBackend{UserInterface: u}, context: &context{}}
	second := &hostedWindow{backend: &hostBackend{UserInterface: u}, context: &context{}}
	var committed string
	first.backend.setHostedTextInputHandlers(nil, func(text string) { committed += text }, func() bool { return true })
	second.activate()
	second.backend.applyInput(HostInput{Kind: "text", Text: "second"})
	first.activate()
	first.backend.applyInput(HostInput{Kind: "text", Text: "first"})
	if committed != "secondfirst" {
		t.Fatalf("focus-switched text commits lost: %q", committed)
	}
	if len(first.backend.input.Runes) != 0 || len(second.backend.input.Runes) != 0 {
		t.Fatal("native commits duplicated as raw input")
	}
}

type frameTestHost struct {
	Host
	frames []HostFrame
}

func (h *frameTestHost) NextFrame() HostFrame {
	f := h.frames[0]
	h.frames = h.frames[1:]
	return f
}

func TestHostedWindowFrameStateAndActivation(t *testing.T) {
	saved := hostedWindows
	hostedWindows = map[*hostedWindow]struct{}{}
	t.Cleanup(func() { hostedWindows = saved })
	u := &UserInterface{}
	if err := u.init(); err != nil {
		t.Fatal(err)
	}
	host := &frameTestHost{frames: []HostFrame{
		{Width: 300, Height: 200, Scale: math.NaN()},
		{PixelWidth: 40, PixelHeight: 30, Input: []HostInput{{Kind: "text", Text: "kept"}}},
		{PixelWidth: 0, PixelHeight: 30},
		{Closed: true},
	}}
	first := newHostedWindow(&hostBackend{UserInterface: u, host: host}, nil)
	if u.context != first.context {
		t.Fatal("the first window was not activated")
	}
	second := newHostedWindow(&hostBackend{UserInterface: u, host: host}, nil)
	if u.context != first.context {
		t.Fatal("a window created during another's frame switched the active window")
	}
	state, err := second.beginFrame()
	if err != nil || u.context != second.context || state.Scale != 1 || second.backend.snapshot().Width != 300 {
		t.Fatalf("frame did not select and record its window: %+v, %v", state, err)
	}
	capture, err := second.captureImage()
	if err != nil || capture.Bounds().Dx() != 40 || len(second.backend.queuedInput) != 1 {
		t.Fatalf("capture lost its size or the input drained while measuring: %v", err)
	}
	if _, err := second.captureImage(); err == nil {
		t.Fatal("captured an empty window")
	}
	if _, err := second.beginFrame(); err != RegularTermination {
		t.Fatalf("closed host did not end the window: %v", err)
	}
	second.closed = true
	if _, err := second.beginFrame(); err == nil {
		t.Fatal("a closed window drew a frame")
	}
}
