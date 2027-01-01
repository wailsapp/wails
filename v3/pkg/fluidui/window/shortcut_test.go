package window

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestKeysSpellTheirAccelerators(t *testing.T) {
	for _, test := range []struct {
		key  fluidui.Key
		mods fluidui.Modifiers
		want string
	}{
		{fluidui.KeyK, fluidui.Modifiers{Control: true}, "ctrl+k"},
		{fluidui.KeyF2, fluidui.Modifiers{}, "f2"},
		{fluidui.KeyS, fluidui.Modifiers{Meta: true, Shift: true}, "shift+super+s"},
		{fluidui.KeyPageDown, fluidui.Modifiers{Alt: true}, "alt+page down"},
		{fluidui.KeyMinus, fluidui.Modifiers{Control: true}, "ctrl+-"},
	} {
		if got := accelerator(test.key, test.mods); got != test.want {
			t.Errorf("%v: got %q, want %q", test.key, got, test.want)
		}
	}
}
