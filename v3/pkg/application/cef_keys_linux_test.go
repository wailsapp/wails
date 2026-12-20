//go:build cef && !server && linux

package application

import "testing"

// A key binding is registered by name and matched by string. The name Wails
// derives from an option string and the name the CEF backend derives from an
// X11 key press have to be the same string, or a binding that works on the
// default Linux build silently does nothing under -tags cef.
//
// These cases are the ones that matter in practice: a bare function key, a
// letter with modifiers, and the modifier ordering, which String() sorts.
func TestCefAcceleratorMatchesRegisteredBinding(t *testing.T) {
	tests := []struct {
		name       string
		keyval     uint
		modifiers  uint
		registered string
	}{
		{"function key", 0xffc6, 0, "F9"},
		{"letter", 0x0061, 0, "a"},
		{"ctrl and shift", 0x006b, cefGdkControlMask | cefGdkShiftMask, "ctrl+shift+k"},
		{"modifiers in the other order", 0x006b, cefGdkControlMask | cefGdkShiftMask, "shift+ctrl+k"},
		{"alt", 0x0070, cefGdkAltMask, "alt+p"},
		{"return", 0xff0d, 0, "return"},
		{"escape", 0xff1b, 0, "escape"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := cefAcceleratorForKey(tt.keyval, tt.modifiers)
			if !ok {
				t.Fatalf("cefAcceleratorForKey(%#x, %#x) reported no name", tt.keyval, tt.modifiers)
			}

			acc, err := parseAccelerator(tt.registered)
			if err != nil {
				t.Fatalf("parseAccelerator(%q): %s", tt.registered, err)
			}
			want := acc.String()

			if got != want {
				t.Errorf("a binding registered as %q is stored as %q, but the key press is named %q - it would never match",
					tt.registered, want, got)
			}
		})
	}
}

// An unmapped keysym must report no name rather than an empty one, so that it
// is dropped instead of matching a binding registered with no key.
func TestCefAcceleratorRejectsUnknownKeys(t *testing.T) {
	if got, ok := cefAcceleratorForKey(0x0, 0); ok {
		t.Errorf("expected no name for an unmapped keysym, got %q", got)
	}
}
