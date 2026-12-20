//go:build cef && !server && linux

package application

/*
#cgo pkg-config: gtk4
#include <gtk/gtk.h>
*/
import "C"

// The GDK modifier bits, lifted out of cgo so that the naming can be tested:
// Go does not allow cgo in a _test.go file, and the alternative is to hardcode
// the values in the test and lose the thing the test is checking.
var (
	cefGdkShiftMask   = uint(C.GDK_SHIFT_MASK)
	cefGdkControlMask = uint(C.GDK_CONTROL_MASK)
	cefGdkAltMask     = uint(C.GDK_ALT_MASK)
	cefGdkSuperMask   = uint(C.GDK_SUPER_MASK)
)

// cefAcceleratorForKey names a key press the way the default Linux build names
// it, so that a key binding registered by an application matches on both
// backends. The construction deliberately mirrors handleKeyPressed in
// linux_cgo.go, including the order the modifiers are appended in.
func cefAcceleratorForKey(keyval uint, modifiers uint) (string, bool) {
	var acc accelerator

	if modifiers&cefGdkShiftMask != 0 {
		acc.Modifiers = append(acc.Modifiers, ShiftKey)
	}
	if modifiers&cefGdkControlMask != 0 {
		acc.Modifiers = append(acc.Modifiers, ControlKey)
	}
	if modifiers&cefGdkAltMask != 0 {
		acc.Modifiers = append(acc.Modifiers, OptionOrAltKey)
	}
	if modifiers&cefGdkSuperMask != 0 {
		acc.Modifiers = append(acc.Modifiers, SuperKey)
	}

	keyString, ok := VirtualKeyCodes[keyval]
	if !ok {
		return "", false
	}
	acc.Key = keyString

	return acc.String(), true
}
