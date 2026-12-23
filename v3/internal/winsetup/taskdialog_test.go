package winsetup

import (
	"encoding/binary"
	"testing"
)

// The offsets are those of TASKDIALOGCONFIG packed to one byte on 64-bit Windows,
// where sizeof is 160. A mistake here is a crash or a blank dialog on Windows, so it is
// checked field by field.
func TestTheTaskDialogConfigIsLaidOutAsCommctrlPacksIt(t *testing.T) {
	c := dialogConfig{Parent: 0x11, Instance: 0x12, Flags: 0x13, CommonButtons: 0x14, Title: 0x15, MainIcon: 0x16, Instruction: 0x17, Content: 0x18, ButtonCount: 0x19, Buttons: 0x1a, DefaultButton: 0x1b, Verification: 0x1c, Expanded: 0x1d, ExpandedControl: 0x1e, CollapsedControl: 0x1f, FooterIcon: 0x20, Footer: 0x21, Callback: 0x22, CallbackData: 0x23, Width: 0x24}
	b := c.bytes()
	if len(b) != 160 {
		t.Fatalf("%d bytes", len(b))
	}
	u32 := func(at int) uint64 { return uint64(binary.LittleEndian.Uint32(b[at:])) }
	u64 := func(at int) uint64 { return binary.LittleEndian.Uint64(b[at:]) }
	for _, field := range []struct {
		name string
		at   int
		wide bool
		want uint64
	}{
		{"cbSize", 0, false, 160}, {"hwndParent", 4, true, 0x11}, {"hInstance", 12, true, 0x12},
		{"dwFlags", 20, false, 0x13}, {"dwCommonButtons", 24, false, 0x14}, {"pszWindowTitle", 28, true, 0x15},
		{"pszMainIcon", 36, true, 0x16}, {"pszMainInstruction", 44, true, 0x17}, {"pszContent", 52, true, 0x18},
		{"cButtons", 60, false, 0x19}, {"pButtons", 64, true, 0x1a}, {"nDefaultButton", 72, false, 0x1b},
		{"cRadioButtons", 76, false, 0}, {"pRadioButtons", 80, true, 0}, {"nDefaultRadioButton", 88, false, 0},
		{"pszVerificationText", 92, true, 0x1c}, {"pszExpandedInformation", 100, true, 0x1d},
		{"pszExpandedControlText", 108, true, 0x1e}, {"pszCollapsedControlText", 116, true, 0x1f},
		{"pszFooterIcon", 124, true, 0x20}, {"pszFooter", 132, true, 0x21}, {"pfCallback", 140, true, 0x22},
		{"lpCallbackData", 148, true, 0x23}, {"cxWidth", 156, false, 0x24},
	} {
		got := u32(field.at)
		if field.wide {
			got = u64(field.at)
		}
		if got != field.want {
			t.Errorf("%s at %d: %#x, want %#x", field.name, field.at, got, field.want)
		}
	}
	buttons := dialogButtons([]dialogButton{{ID: 1001, Text: 0xabc}, {ID: 1002, Text: 0xdef}})
	if len(buttons) != 24 || binary.LittleEndian.Uint32(buttons[12:]) != 1002 || binary.LittleEndian.Uint64(buttons[16:]) != 0xdef {
		t.Fatalf("buttons %x", buttons)
	}
}
