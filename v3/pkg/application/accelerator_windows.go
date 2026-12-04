//go:build windows && !server

package application

import (
	"github.com/wailsapp/wails/v3/pkg/w32"
)

// Naming a key press is shared between the two backends deliberately. A
// binding is matched by string, so if the system webview backend and the CEF
// one named the same press differently, a binding that fires in a default
// build would go unnoticed in a CEF one - and nothing would report it. The
// macOS backend shares macAccelerator for the same reason.
//
// Where the two differ is only in where the modifiers come from: the system
// webview backend reads the live keyboard state, because a Win32 key message
// does not carry them, while CEF hands them over as part of the event it
// reports. The naming itself is here, once.

// windowsModifiers is which modifiers were held during a key press.
type windowsModifiers struct {
	Control bool
	Alt     bool
	Shift   bool
	Super   bool
}

// windowsModifiersFromKeyboardState reads which modifiers are held now. This
// is what a Win32 window procedure has to do: WM_KEYDOWN carries the key but
// not the modifiers.
func windowsModifiersFromKeyboardState() (windowsModifiers, bool) {
	var keyState [256]byte
	if !w32.GetKeyboardState(keyState[:]) {
		return windowsModifiers{}, false
	}
	return windowsModifiers{
		Control: keyState[w32.VK_CONTROL]&0x80 != 0,
		Alt:     keyState[w32.VK_MENU]&0x80 != 0,
		Shift:   keyState[w32.VK_SHIFT]&0x80 != 0,
		Super:   keyState[w32.VK_LWIN]&0x80 != 0 || keyState[w32.VK_RWIN]&0x80 != 0,
	}, true
}

// windowsKeyName names a virtual key the way a binding is written, or "" if
// the key has no name a binding could refer to.
func windowsKeyName(vkey uint) string {
	switch vkey {
	case w32.VK_CONTROL, w32.VK_MENU, w32.VK_SHIFT, w32.VK_LWIN, w32.VK_RWIN:
		// A modifier held on its own is not a key press to bind to.
		return ""
	}
	return VirtualKeyCodes[vkey]
}

// windowsAccelerator names a key press in the form a binding is stored under.
//
// Bindings are keyed by accelerator.String(), which is what both
// RegisterKeyBinding and processKeyBindingOptions store an application's
// bindings as, so a press has to be named the same way or it can never match
// one. That is also why this returns the canonical form rather than something
// parseAccelerator would read: the two are not the same string, and the
// canonical one is the one being compared.
//
// Empty if the key has no name, since a binding could not refer to it.
func windowsAccelerator(vkey uint, modifiers windowsModifiers) string {
	// Without a key there is nothing to bind to, and naming the press after
	// its modifiers alone produces something like "Ctrl" that matches nothing
	// and that parseAccelerator would reject if it ever came back round.
	key := windowsKeyName(vkey)
	if key == "" {
		return ""
	}

	acc := accelerator{Key: key}
	if modifiers.Control {
		acc.Modifiers = append(acc.Modifiers, ControlKey)
	}
	if modifiers.Alt {
		acc.Modifiers = append(acc.Modifiers, OptionOrAltKey)
	}
	if modifiers.Shift {
		acc.Modifiers = append(acc.Modifiers, ShiftKey)
	}
	if modifiers.Super {
		acc.Modifiers = append(acc.Modifiers, SuperKey)
	}
	return acc.String()
}
