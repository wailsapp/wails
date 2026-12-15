//go:build linux && (cgo || purego || fluidui) && !gtk3 && !android && !server && !gpuview

package wailsui

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
)

// quietSurface takes input with no application to wake for a frame.
func quietSurface() *surface {
	s := &surface{}
	s.schedule.closed.Store(true)
	return s
}

func TestHostHandlesAreDistinctAndForgotten(t *testing.T) {
	first, second := newHostHandle("first"), newHostHandle("second")
	if first == second || first == 0 || second == 0 {
		t.Fatalf("handles %d and %d", first, second)
	}
	if hostHandle(first) != "first" || hostHandle(second) != "second" {
		t.Fatal("a handle gave back another's value")
	}
	deleteHostHandle(first)
	if hostHandle(first) != nil || hostHandle(second) != "second" {
		t.Fatal("deleting one handle did not leave exactly the other")
	}
	deleteHostHandle(second)
}

// GTK counts the preedit caret in characters, and the UI takes it in bytes.
func TestPreeditCaretIsConvertedToBytes(t *testing.T) {
	for _, tc := range []struct {
		text   string
		cursor int
		want   int
	}{{"abc", 2, 2}, {"日本語", 2, 6}, {"é!", 1, 2}, {"ab", 9, 2}, {"", 3, 0}} {
		s := quietSurface()
		s.preedit(tc.text, tc.cursor)
		got := s.input[len(s.input)-1]
		if got.Kind != "composition" || got.Text != tc.text || got.SelectionStart != tc.want || got.SelectionEnd != tc.want {
			t.Errorf("preedit(%q, %d) = %+v, want the caret at byte %d", tc.text, tc.cursor, got, tc.want)
		}
	}
}

func TestButtonReportsThePointerFirst(t *testing.T) {
	s := quietSurface()
	s.button(3, true, 10, 20)
	s.button(9, true, 1, 2) // a button the UI has no name for still moves the pointer
	want := []gpu.HostInput{
		{Kind: "pointer", X: 10, Y: 20}, {Kind: "button", Key: int(gpu.MouseButtonRight), Down: true},
		{Kind: "pointer", X: 1, Y: 2},
	}
	if len(s.input) != len(want) {
		t.Fatalf("input = %+v", s.input)
	}
	for i := range want {
		if s.input[i] != want[i] {
			t.Errorf("input[%d] = %+v, want %+v", i, s.input[i], want[i])
		}
	}
}

// Releasing a modifier must release it, though GDK's state still has it held.
func TestKeyCorrectsTheModifierStateOfItsOwnTransition(t *testing.T) {
	if err := hostAvailable(); err != nil {
		t.Skip(err)
	}
	down := func(input []gpu.HostInput, key gpu.Key) bool {
		for i := len(input) - 1; i >= 0; i-- {
			if input[i].Kind == "key" && input[i].Key == int(key) {
				return input[i].Down
			}
		}
		t.Fatalf("no event for key %v in %+v", key, input)
		return false
	}
	const rightControl, controlMask = 0xffe4, 1 << 2
	s := quietSurface()
	s.key(rightControl, 0, true)
	if !down(s.input, gpu.KeyControlLeft) || !down(s.input, gpu.KeyControlRight) {
		t.Fatalf("pressing right Control: %+v", s.input)
	}
	s.input = nil
	s.key(rightControl, controlMask, false)
	if down(s.input, gpu.KeyControlLeft) || down(s.input, gpu.KeyControlRight) {
		t.Fatalf("releasing right Control: %+v", s.input)
	}
	s.input = nil
	s.key('A', 1<<0, true) // an upper-case keyval is the key of its lower-case letter
	if !down(s.input, gpu.KeyA) || !down(s.input, gpu.KeyShiftLeft) {
		t.Fatalf("pressing Shift+A: %+v", s.input)
	}
}
