//go:build darwin && !ios && !server && !purego

package application

import (
	"testing"

	"github.com/ebitengine/purego/objc"
)

// RemoveAccelerator must clear what AppKit matches on, not only the Go field:
// the NSMenuItem keyEquivalent and its modifier mask. It hands the native item
// no key at all, which must not reach NSString as a NULL C string. Runs on
// macOS (AppKit).
func TestMenuItemRemoveAcceleratorClearsKeyEquivalent(t *testing.T) {
	item := NewMenuItem("Save")
	item.impl = newMenuItemImpl(item)
	native := objc.ID(item.impl.(*macosMenuItem).nsMenuItem)
	t.Cleanup(func() { item.Destroy() })

	keyLength := func() uint {
		key := objc.Send[objc.ID](native, objc.RegisterName("keyEquivalent"))
		return objc.Send[uint](key, objc.RegisterName("length"))
	}
	mask := func() uint {
		return objc.Send[uint](native, objc.RegisterName("keyEquivalentModifierMask"))
	}

	item.SetAccelerator("CmdOrCtrl+Shift+s")
	if keyLength() == 0 {
		t.Fatal("SetAccelerator left no keyEquivalent on the NSMenuItem")
	}
	if mask() == 0 {
		t.Fatal("SetAccelerator left no modifier mask on the NSMenuItem")
	}

	item.RemoveAccelerator()
	if n := keyLength(); n != 0 {
		t.Fatalf("after RemoveAccelerator keyEquivalent has %d characters, want none", n)
	}
	if m := mask(); m != 0 {
		t.Fatalf("after RemoveAccelerator modifier mask = %#x, want 0", m)
	}
	if item.GetAccelerator() != "" {
		t.Fatalf("GetAccelerator after RemoveAccelerator = %q, want empty", item.GetAccelerator())
	}
}
