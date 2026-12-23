//go:build windows || (darwin && !ios) || (linux && !android)

package ui

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/hostscroll"
	"testing"
)

func TestHostedInputEdgesAndFocusLoss(t *testing.T) {
	b := &hostBackend{UserInterface: &UserInterface{}}
	b.applyInput(HostInput{Kind: "key", Key: int(KeyA), Down: true})
	keyPressed := b.input.KeyPressedTimes[KeyA]
	b.applyInput(HostInput{Kind: "key", Key: int(KeyA), Down: true})
	if b.input.KeyPressedTimes[KeyA] != keyPressed {
		t.Fatal("autorepeat fabricated keydown edge")
	}
	b.applyInput(HostInput{Kind: "button", Key: int(MouseButton0), Down: true})
	buttonPressed := b.input.MouseButtonPressedTimes[MouseButton0]
	b.applyInput(HostInput{Kind: "button", Key: int(MouseButton0), Down: true})
	if b.input.MouseButtonPressedTimes[MouseButton0] != buttonPressed {
		t.Fatal("duplicate button fabricated edge")
	}
	b.applyInput(HostInput{Kind: "focus-lost"})
	if b.keys[KeyA] || b.buttons[MouseButton0] || b.input.KeyReleasedTimes[KeyA] <= keyPressed || b.input.MouseButtonReleasedTimes[MouseButton0] <= buttonPressed {
		t.Fatal("focus loss retained capture/input")
	}
	b.applyInput(HostInput{Kind: "key", Key: int(KeyA), Down: true})
	if b.input.KeyPressedTimes[KeyA] <= keyPressed {
		t.Fatal("new keydown after focus loss discarded")
	}
}
func TestHostedScrollPreservesPhaseAndLegacyWheel(t *testing.T) {
	hostscroll.AppendTo(nil)
	b := &hostBackend{UserInterface: &UserInterface{}}
	want := []hostscroll.Event{{Precise: true, Phase: 1}, {DeltaY: -12.5, Precise: true, Phase: 4}, {Precise: true, Phase: 8}, {Precise: true, MomentumPhase: 1, DeltaY: -27.5}, {Precise: true, MomentumPhase: 8}}
	for _, e := range want {
		b.applyInput(HostInput{Kind: "scroll", Scroll: e})
	}
	got := hostscroll.AppendTo(nil)
	if len(got) != len(want) {
		t.Fatalf("gesture boundaries lost: %v", got)
	}
	for i, e := range got {
		if e != want[i] {
			t.Fatalf("event changed: %+v", e)
		}
	}
	if b.input.WheelY != -1 {
		t.Fatalf("legacy wheel double/scaled: %v", b.input.WheelY)
	}
	var out InputState
	b.readInputState(&out)
	if out.WheelY != -1 || b.input.WheelY != 0 {
		t.Fatal("legacy wheel not drained once")
	}
}

func TestHostedInputMethodCommitAndComposition(t *testing.T) {
	b := &hostBackend{UserInterface: &UserInterface{}}
	var commits []string
	var preedit string
	active := true
	b.setHostedTextInputHandlers(func(text string, start, end int) {
		preedit = text
		if start != 0 || end != 3 {
			t.Fatalf("UTF8 composition range changed: %d,%d", start, end)
		}
	}, func(text string) { commits = append(commits, text); active = false }, func() bool { return active })
	b.applyInput(HostInput{Kind: "composition", Text: "日", SelectionStart: 0, SelectionEnd: 3})
	b.applyInput(HostInput{Kind: "text", Text: "日"})
	if preedit != "日" || len(commits) != 1 || commits[0] != "日" {
		t.Fatalf("input method event lost: %q %v", preedit, commits)
	}
	var input InputState
	b.readInputState(&input)
	if len(input.Runes) != 0 {
		t.Fatal("committed IME text duplicated in input chars")
	}
	// One native frame can contain several commits. The first ends the current
	// composition, but the remaining commits must still reach the Composer queue.
	b.applyInput(HostInput{Kind: "text", Text: "本"})
	if len(commits) != 2 || commits[1] != "本" {
		t.Fatal("second commit in the same frame dropped")
	}
}

func TestHostedShortcutBetweenTextBatches(t *testing.T) {
	b := &hostBackend{UserInterface: &UserInterface{}}
	var text string
	b.setHostedTextInputHandlers(nil, func(s string) { text += s }, func() bool { return true })
	b.queuedInput = []HostInput{
		{Kind: "text", Text: "old"},
		{Kind: "key", Key: int(KeyControlLeft), Down: true},
		{Kind: "key", Key: int(KeyA), Down: true},
		{Kind: "key", Key: int(KeyA)},
		{Kind: "key", Key: int(KeyControlLeft)},
		{Kind: "text", Text: "new"},
		{Kind: "text", Text: " text"},
	}
	b.consumeInput()
	if text != "old" || b.keys[KeyControlLeft] {
		t.Fatal("shortcut overtook preceding text")
	}
	// A render without an Update must not overwrite the unread snapshot.
	b.consumeInput()
	if b.keys[KeyControlLeft] {
		t.Fatal("pending shortcut advanced before the game read its input")
	}
	var input InputState
	b.readInputState(&input)
	b.consumeInput()
	if !b.keys[KeyControlLeft] || !b.keys[KeyA] || text != "old" {
		t.Fatal("shortcut snapshot did not retain its modifiers before subsequent text")
	}
	b.readInputState(&input)
	b.consumeInput()
	if b.keys[KeyControlLeft] || b.keys[KeyA] || text != "oldnew text" || len(b.queuedInput) != 0 {
		t.Fatal("text after shortcut was lost, reordered or split unnecessarily")
	}
}

func TestHostedClickPrecedesTextForItsNewTarget(t *testing.T) {
	b := &hostBackend{UserInterface: &UserInterface{}}
	b.queuedInput = []HostInput{{Kind: "button", Key: int(MouseButton0), Down: true}, {Kind: "button", Key: int(MouseButton0)}, {Kind: "text", Text: "typed"}}
	b.consumeInput()
	if !b.buttons[MouseButton0] || len(b.input.Runes) != 0 {
		t.Fatal("text reached the previous target before pointer focus")
	}
	var input InputState
	b.readInputState(&input)
	b.consumeInput()
	if b.buttons[MouseButton0] || len(b.input.Runes) != 0 {
		t.Fatal("button release did not have its own snapshot")
	}
	b.readInputState(&input)
	b.consumeInput()
	if string(b.input.Runes) != "typed" {
		t.Fatal("text following the click was lost")
	}
}
