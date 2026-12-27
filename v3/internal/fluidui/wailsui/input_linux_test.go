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
	s.endKeyFilter(keyval, 0, taken)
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
	s.endKeyFilter('y', 0, true)
	first, last := s.input[0], s.input[len(s.input)-1]
	if first != (gpu.HostInput{Kind: "text", Text: "x"}) || last != (gpu.HostInput{Kind: "text", Text: "y"}) {
		t.Fatalf("input is %+v", s.input)
	}
}
