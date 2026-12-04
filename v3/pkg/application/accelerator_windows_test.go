//go:build windows && !server

package application

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/w32"
)

// A key press has to be named the same way whichever backend saw it, or a
// binding that fires in a default build goes unnoticed in a CEF one. Both call
// windowsAccelerator, so what it produces is what a binding is matched
// against.
//
// What it has to match is the form an application's bindings are stored under:
// RegisterKeyBinding and processKeyBindingOptions both key them by
// accelerator.String(). So the test that matters is not whether a name can be
// parsed, but whether it is the same string the application's own binding
// ended up as.

func TestWindowsAcceleratorNamesPresses(t *testing.T) {
	tests := []struct {
		name string
		vkey uint
		mods windowsModifiers
		want string
	}{
		{"a plain letter", 'A', windowsModifiers{}, "A"},
		{"ctrl and a letter", 'S', windowsModifiers{Control: true}, "Ctrl+S"},
		{"alt and a letter", 'F', windowsModifiers{Alt: true}, "Alt+F"},
		{"shift and a letter", 'Z', windowsModifiers{Shift: true}, "Shift+Z"},
		{"the windows key", 'L', windowsModifiers{Super: true}, "Win+L"},
		{"a function key", w32.VK_F5, windowsModifiers{}, "F5"},
		{"escape", w32.VK_ESCAPE, windowsModifiers{}, "ESCAPE"},
		{"a digit", '4', windowsModifiers{}, "4"},
		{
			"every modifier at once",
			'P',
			windowsModifiers{Control: true, Alt: true, Shift: true, Super: true},
			"Alt+Ctrl+Shift+Win+P",
		},
		{
			"the order is fixed, not the order they were pressed",
			'P',
			windowsModifiers{Super: true, Shift: true, Alt: true, Control: true},
			"Alt+Ctrl+Shift+Win+P",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := windowsAccelerator(test.vkey, test.mods); got != test.want {
				t.Errorf("the press was named %q, want %q", got, test.want)
			}
		})
	}
}

// A modifier held on its own is not a binding. Naming it after its modifiers
// alone produces something like "Ctrl" that matches nothing, which is the
// same mistake #6032 fixed on macOS - it is available here too.
func TestWindowsAcceleratorIgnoresModifierOnlyPresses(t *testing.T) {
	for _, test := range []struct {
		name string
		vkey uint
	}{
		{"control", w32.VK_CONTROL},
		{"alt", w32.VK_MENU},
		{"shift", w32.VK_SHIFT},
		{"left windows key", w32.VK_LWIN},
		{"right windows key", w32.VK_RWIN},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := windowsAccelerator(test.vkey, windowsModifiers{Control: true})
			if got != "" {
				t.Errorf("holding %s on its own was named %q, which is not a binding", test.name, got)
			}
		})
	}
}

// A key with no name cannot be bound to, so it must not be named at all
// rather than producing something that matches nothing.
func TestWindowsAcceleratorIgnoresUnnamedKeys(t *testing.T) {
	// 0x07 is undefined in the virtual key table.
	if got := windowsAccelerator(0x07, windowsModifiers{Control: true}); got != "" {
		t.Errorf("an unnamed key was named %q", got)
	}
}

// The property that decides whether a binding ever fires: the name a press is
// given has to be the string the application's binding was stored under. This
// registers a binding the way an application would and checks the press lands
// on it.
func TestPressesMatchRegisteredBindings(t *testing.T) {
	tests := []struct {
		binding string
		vkey    uint
		mods    windowsModifiers
	}{
		{"ctrl+s", 'S', windowsModifiers{Control: true}},
		{"alt+f4", w32.VK_F4, windowsModifiers{Alt: true}},
		{"shift+ctrl+p", 'P', windowsModifiers{Shift: true, Control: true}},
		{"cmdorctrl+q", 'Q', windowsModifiers{Control: true}},
		{"super+l", 'L', windowsModifiers{Super: true}},
		{"option+t", 'T', windowsModifiers{Alt: true}},
		{"escape", w32.VK_ESCAPE, windowsModifiers{}},
		{"f11", w32.VK_F11, windowsModifiers{}},
	}

	for _, test := range tests {
		t.Run(test.binding, func(t *testing.T) {
			// Exactly what RegisterKeyBinding stores the callback under.
			acc, err := parseAccelerator(test.binding)
			if err != nil {
				t.Fatalf("an application could not even register %q: %s", test.binding, err)
			}
			registered := acc.String()

			pressed := windowsAccelerator(test.vkey, test.mods)
			if pressed != registered {
				t.Errorf("a binding registered as %q is stored as %q, but the press is named %q, so it never fires",
					test.binding, registered, pressed)
			}
		})
	}
}

// Every name the key table can produce should be one an application is able to
// register, or the key is unreachable: a press is named but no binding can be
// written that matches it. Reported rather than asserted, because the gaps are
// in the shared key table and predate either backend.
func TestReachableKeyNames(t *testing.T) {
	var unreachable []string
	for vkey, name := range VirtualKeyCodes {
		if windowsKeyName(vkey) == "" {
			continue
		}
		if _, err := parseAccelerator(name); err != nil {
			unreachable = append(unreachable, name)
		}
	}
	if len(unreachable) > 0 {
		t.Logf("%d key names cannot be registered as bindings, so presses of them match nothing: %v",
			len(unreachable), unreachable)
	}
}
