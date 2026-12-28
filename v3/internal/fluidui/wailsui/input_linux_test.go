//go:build linux && (cgo || purego || fluidui) && !gtk3 && !android && !server

package wailsui

import (
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
)

// pressThroughIME offers a key to an input method that does what during says and
// answers taken, and returns what reaches the UI: "key" for the key itself,
// without the modifier states that go with every key, "text" and "composition".
func pressThroughIME(s *surface, keyval uint32, taken bool, during func()) []string {
	s.input = nil
	s.beginKeyFilter()
	if during != nil {
		during()
	}
	s.endKeyFilter(keyval, 0, 0, taken)
	key, _ := linuxKey(keyval)
	var got []string
	for _, e := range s.input {
		switch {
		case e.Kind != "key":
			got = append(got, e.Kind)
		case e.Key == int(key) && e.Down:
			got = append(got, "key")
		}
	}
	return got
}

func TestKeysTheInputMethodTypesStillReachTheUI(t *testing.T) {
	s := quietSurface()
	typed := func(text string) func() { return func() { s.text(text) } }
	compose := func(text string) func() { return func() { s.preedit(text, len(text)) } }
	commit := func(text string) func() {
		return func() { s.preedit("", 0); s.text(text) }
	}
	for _, step := range []struct {
		name   string
		keyval uint32
		taken  bool
		during func()
		want   []string
	}{
		{"space", ' ', true, typed(" "), []string{"key", "text"}},
		{"letter", 'f', true, typed("f"), []string{"key", "text"}},
		{"key the input method leaves", 0xff0d, false, nil, []string{"key"}},
		{"dead key", '\'', true, compose("´"), []string{"composition"}},
		{"key that ends a composition", 'e', true, commit("é"), []string{"composition", "text"}},
		{"key that starts a composition", 'n', true, compose("n"), []string{"composition"}},
		{"key within a composition", 'i', true, compose("ni"), []string{"composition"}},
		{"key that picks a candidate", ' ', true, commit("你"), []string{"composition", "text"}},
		{"key after a composition", ' ', true, typed(" "), []string{"key", "text"}},
		// An asynchronous method takes a press, and sends it again if unused.
		{"key still with the input method", 'a', true, nil, nil},
		{"the same key sent again", 'a', false, nil, []string{"key"}},
	} {
		got := pressThroughIME(s, step.keyval, step.taken, step.during)
		if !slices.Equal(got, step.want) {
			t.Errorf("%s: the UI heard %q, want %q", step.name, got, step.want)
		}
	}
}

func TestTextTypedBeforeAKeyStaysAheadOfIt(t *testing.T) {
	s := quietSurface()
	s.text("x")
	s.beginKeyFilter()
	s.text("y")
	s.endKeyFilter('y', 0, 0, true)
	first, last := s.input[0], s.input[len(s.input)-1]
	if first != (gpu.HostInput{Kind: "text", Text: "x"}) || last != (gpu.HostInput{Kind: "text", Text: "y"}) {
		t.Fatalf("input is %+v", s.input)
	}
}

// A drag resets the input method while its signals are ignored, so starting the
// drag has to end the composition itself.
func TestADragEndsTheComposition(t *testing.T) {
	s := quietSurface()
	s.preedit("ni", 2)
	s.input = nil
	if label := s.dragBegin("tab"); label != "Move tab" {
		t.Errorf("the drag is labelled %q", label)
	}
	if want := []gpu.HostInput{{Kind: "composition"}}; !slices.Equal(s.input, want) {
		t.Errorf("the drag sent %+v, want %+v", s.input, want)
	}
	got := pressThroughIME(s, ' ', true, func() { s.text(" ") })
	if want := []string{"key", "text"}; !slices.Equal(got, want) {
		t.Errorf("Space after the drag: the UI heard %q, want %q", got, want)
	}

	s.input = nil
	s.dragBegin("tab")
	if len(s.input) != 0 {
		t.Errorf("a drag with no composition sent %+v", s.input)
	}
}

// Shift changes what digit and punctuation keys type, and the UI still hears the
// key, as it does on the other desktops.
func TestShiftedSignsReachTheUI(t *testing.T) {
	const shift = 1 << 0
	for _, step := range []struct {
		name         string
		keyval, base uint32
		state        uint32
		want         gpu.Key
	}{
		{"Shift+1", '!', '1', shift, gpu.KeyDigit1},
		{"Shift+8 on a German layout", '(', '8', shift, gpu.KeyDigit8},
		{"Shift+/", '?', '/', shift, gpu.KeySlash},
		{"Shift+=", '+', '=', shift, gpu.KeyEqual},
		{"a plus key of its own", '+', '+', 0, gpu.KeyEqual},
		// German ß types "?" when shifted and has no key of its own.
		{"a sign over a letter", '?', 0x00df, shift, gpu.KeySlash},
		{"a sign with no known base", ':', 0, shift, gpu.KeySemicolon},
	} {
		for _, down := range []bool{true, false} {
			s := quietSurface()
			s.key(step.keyval, step.base, step.state, down)
			want := gpu.HostInput{Kind: "key", Key: int(step.want), Down: down}
			if !slices.Contains(s.input, want) {
				t.Errorf("%s (down %t): the UI did not hear %v: %+v", step.name, down, step.want, s.input)
			}
		}
	}

	// A press the input method only types from reaches the UI too.
	s := quietSurface()
	s.beginKeyFilter()
	s.text("!")
	s.endKeyFilter('!', '1', shift, true)
	if want := (gpu.HostInput{Kind: "key", Key: int(gpu.KeyDigit1), Down: true}); !slices.Contains(s.input, want) {
		t.Errorf("Shift+1 through the input method: %+v", s.input)
	}

	// Without Shift the base of a key is not used: AltGr+E types a euro sign,
	// which is not the letter e.
	s = quietSurface()
	s.key(0x20ac, 'e', 0, true)
	for _, e := range s.input {
		if e.Key == int(gpu.KeyE) && e.Down {
			t.Errorf("AltGr+E was heard as E: %+v", s.input)
		}
	}
}
