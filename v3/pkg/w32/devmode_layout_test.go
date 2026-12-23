//go:build windows

package w32

import (
	"testing"
	"unsafe"
)

// These are DEVMODEW's offsets in the Windows SDK. A field in the wrong place reads as a
// plausible number, and a refresh rate from one paces every window wrongly.
func TestDevmodeMatchesTheSDK(t *testing.T) {
	var d DEVMODE
	if got := unsafe.Sizeof(d); got != 220 {
		t.Errorf("DEVMODEW is 220 bytes, and this is %d", got)
	}
	for name, offsets := range map[string][2]uintptr{
		"dmSize":             {unsafe.Offsetof(d.DmSize), 68},
		"dmFields":           {unsafe.Offsetof(d.DmFields), 72},
		"dmDisplayFrequency": {unsafe.Offsetof(d.DmDisplayFrequency), 184},
	} {
		if offsets[0] != offsets[1] {
			t.Errorf("%s is at %d, and belongs at %d", name, offsets[0], offsets[1])
		}
	}
}
