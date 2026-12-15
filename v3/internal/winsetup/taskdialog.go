package winsetup

import "encoding/binary"

// dialogConfig is a TASKDIALOGCONFIG. commctrl.h declares it, and TASKDIALOG_BUTTON,
// inside #include <pshpack1.h>: packed to one byte on every Windows, so it is laid out
// by hand rather than as a Go struct, whose fields would be aligned. Pointers are the
// 64-bit Windows this installer is built for; text pointers are UTF-16 strings that
// the caller keeps alive while the dialog is up.
type dialogConfig struct {
	Parent, Instance                  uintptr
	Flags, CommonButtons              uint32
	Title, MainIcon, Instruction      uintptr
	Content                           uintptr
	ButtonCount                       uint32
	Buttons                           uintptr
	DefaultButton                     int32
	Verification, Expanded            uintptr
	ExpandedControl, CollapsedControl uintptr
	FooterIcon, Footer                uintptr
	Callback, CallbackData            uintptr
	Width                             uint32
}

// dialogConfigSize is sizeof(TASKDIALOGCONFIG) for 64-bit Windows.
const dialogConfigSize = 160

func (c dialogConfig) bytes() []byte {
	b := make([]byte, dialogConfigSize)
	at := 0
	u32 := func(v uint32) { binary.LittleEndian.PutUint32(b[at:], v); at += 4 }
	ptr := func(v uintptr) { binary.LittleEndian.PutUint64(b[at:], uint64(v)); at += 8 }
	u32(dialogConfigSize) // cbSize
	ptr(c.Parent)
	ptr(c.Instance)
	u32(c.Flags)
	u32(c.CommonButtons)
	ptr(c.Title)
	ptr(c.MainIcon)
	ptr(c.Instruction)
	ptr(c.Content)
	u32(c.ButtonCount)
	ptr(c.Buttons)
	u32(uint32(c.DefaultButton))
	u32(0) // cRadioButtons
	ptr(0) // pRadioButtons
	u32(0) // nDefaultRadioButton
	ptr(c.Verification)
	ptr(c.Expanded)
	ptr(c.ExpandedControl)
	ptr(c.CollapsedControl)
	ptr(c.FooterIcon)
	ptr(c.Footer)
	ptr(c.Callback)
	ptr(c.CallbackData)
	u32(c.Width)
	return b
}

// dialogButton is a TASKDIALOG_BUTTON, packed: an int and a text pointer.
type dialogButton struct {
	ID   int32
	Text uintptr
}

const dialogButtonSize = 12

func dialogButtons(buttons []dialogButton) []byte {
	b := make([]byte, dialogButtonSize*len(buttons))
	for i, button := range buttons {
		binary.LittleEndian.PutUint32(b[i*dialogButtonSize:], uint32(button.ID))
		binary.LittleEndian.PutUint64(b[i*dialogButtonSize+4:], uint64(button.Text))
	}
	return b
}

// Task dialog flags, buttons, notifications and messages, from commctrl.h.
const (
	tdfEnableHyperlinks    = 0x0001
	tdfAllowCancellation   = 0x0008
	tdfVerificationChecked = 0x0100
	tdfShowProgressBar     = 0x0200
	tdfCallbackTimer       = 0x0800
	tdfCanBeMinimized      = 0x8000
	tdfSizeToContent       = 0x01000000
	tdcbfCancel            = 0x0008
	tdcbfClose             = 0x0020
	idCancel               = 2
	idClose                = 8
	idOK                   = 1
	idYes                  = 6
	tdnCreated             = 0
	tdnNavigated           = 1
	tdnButtonClicked       = 2
	tdnHyperlinkClicked    = 3
	tdnTimer               = 4
	tdnVerificationClicked = 8
	wmUser                 = 0x0400
	tdmNavigatePage        = wmUser + 101
	tdmSetProgressBarRange = wmUser + 105
	tdmSetProgressBarPos   = wmUser + 106
	tdmSetElementText      = wmUser + 108
	tdmEnableButton        = wmUser + 111
	tdeContent             = 0
	tdeMainInstruction     = 3
	sFalse                 = 1 // a click that leaves the dialog open
)
