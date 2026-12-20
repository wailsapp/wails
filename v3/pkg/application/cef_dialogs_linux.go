//go:build cef && !server && linux

package application

/*
#cgo pkg-config: gtk4

#include <stdlib.h>
#include "cef_shim_linux.h"
*/
import "C"

import (
	"sync"
	"unsafe"
)

// Dialogs in a CEF build come from GTK4, the same source the default Linux
// build uses. None of that build's dialog code is reachable from here - it is
// tagged !cef - so this is a second implementation against the same API.
//
// GTK4's dialogs are asynchronous, so each call registers a request and returns
// at once; the answer arrives later through one of the exported callbacks
// below. That suits Wails, whose file dialogs already hand back a channel.

var (
	cefDialogLock      sync.Mutex
	cefDialogNextID    uint
	cefFileRequests    = map[uint]chan string{}
	cefMessageRequests = map[uint]func(int){}
)

func cefNextDialogID() uint {
	cefDialogLock.Lock()
	defer cefDialogLock.Unlock()
	cefDialogNextID++
	return cefDialogNextID
}

// cefDialogParent resolves the window a dialog should be attached to. Note that
// this is the window's GTK toplevel, not anything of CEF's: the dialog belongs
// to the application rather than to the browser inside it.
//
// A file dialog that was not attached to a window explicitly still needs a
// parent - GTK warns "GtkDialog mapped without a transient parent" and the
// window manager is left to place it - so it falls back to the window the user
// is looking at, which is what the message dialogs do.
func cefDialogParent(window Window) unsafe.Pointer {
	if window != nil {
		if w := cefWindowByID(window.ID()); w != nil {
			return w.handle
		}
	}
	return cefCurrentDialogParent()
}

// cefCurrentDialogParent is the parent for dialogs raised without a window of
// their own, which is the window the user is looking at.
func cefCurrentDialogParent() unsafe.Pointer {
	w := cefWindowByID(globalApplication.impl.getCurrentWindowID())
	if w == nil {
		return nil
	}
	return w.handle
}

// --- callbacks from GTK ---------------------------------------------------

//export goCefDialogButton
func goCefDialogButton(requestID C.uint, buttonIndex C.int) {
	cefDialogLock.Lock()
	callback := cefMessageRequests[uint(requestID)]
	delete(cefMessageRequests, uint(requestID))
	cefDialogLock.Unlock()

	if callback != nil {
		callback(int(buttonIndex))
	}
}

//export goCefFilePath
func goCefFilePath(requestID C.uint, path *C.char) {
	cefDialogLock.Lock()
	ch := cefFileRequests[uint(requestID)]
	cefDialogLock.Unlock()

	if ch != nil && path != nil {
		ch <- C.GoString(path)
	}
}

//export goCefFileDone
func goCefFileDone(requestID C.uint) {
	cefDialogLock.Lock()
	ch := cefFileRequests[uint(requestID)]
	delete(cefFileRequests, uint(requestID))
	cefDialogLock.Unlock()

	if ch != nil {
		// Closing rather than just stopping: PromptForMultipleSelection ranges
		// over this channel, and PromptForSingleSelection reads one value from
		// it - a cancelled dialog has to yield the empty string rather than
		// block forever.
		close(ch)
	}
}

// --- message dialogs ------------------------------------------------------

func newDialogImpl(d *MessageDialog) messageDialogImpl {
	return &cefDialog{dialog: d}
}

type cefDialog struct {
	dialog *MessageDialog
}

func (m *cefDialog) show() {
	buttons := m.dialog.Buttons
	if len(buttons) == 0 {
		buttons = []*Button{{Label: "OK", IsDefault: true}}
	}

	title := m.dialog.Title
	if title == "" {
		title = defaultTitles[m.dialog.DialogType]
	}

	cefShowMessageDialog(cefCurrentDialogParent(), title, m.dialog.Message,
		buttons, func(index int) {
			if index < 0 || index >= len(buttons) {
				return
			}
			if callback := buttons[index].Callback; callback != nil {
				go func() {
					defer handlePanic()
					callback()
				}()
			}
		})
}

// cefShowMessageDialog puts an alert on screen and reports which button was
// pressed, or -1 if it was dismissed without one.
func cefShowMessageDialog(parent unsafe.Pointer, title, message string,
	buttons []*Button, onButton func(int)) {

	requestID := cefNextDialogID()
	cefDialogLock.Lock()
	cefMessageRequests[requestID] = onButton
	cefDialogLock.Unlock()

	// GTK is only safe to touch on the main thread, and the CEF message loop is
	// what drives it.
	InvokeAsync(func() {
		cTitle := C.CString(title)
		cMessage := C.CString(message)
		defer C.free(unsafe.Pointer(cTitle))
		defer C.free(unsafe.Pointer(cMessage))

		// A NULL-terminated argv-style array, which is what
		// gtk_alert_dialog_set_buttons takes.
		labels := make([]*C.char, len(buttons)+1)
		defaultButton, cancelButton := C.int(-1), C.int(-1)
		for i, button := range buttons {
			labels[i] = C.CString(button.Label)
			if button.IsDefault {
				defaultButton = C.int(i)
			}
			if button.IsCancel {
				cancelButton = C.int(i)
			}
		}
		defer func() {
			for i := range buttons {
				C.free(unsafe.Pointer(labels[i]))
			}
		}()

		C.wails_cef_dialog_message(parent, C.uint(requestID), cTitle, cMessage,
			(**C.char)(unsafe.Pointer(&labels[0])), C.int(len(buttons)),
			defaultButton, cancelButton)
	})
}

// showAboutDialog is an ordinary information dialog. The default Linux build
// draws its own so that it can show an icon; GtkAlertDialog has no icon, so the
// icon argument is ignored here rather than a different dialog being invented.
func (c *cefApp) showAboutDialog(name string, description string, icon []byte) {
	title := name
	if title == "" {
		title = defaultTitles[InfoDialogType]
	}
	cefShowMessageDialog(cefCurrentDialogParent(), title, description,
		[]*Button{{Label: "OK", IsDefault: true}}, nil)
}

// --- file dialogs ---------------------------------------------------------

func newOpenFileDialogImpl(d *OpenFileDialogStruct) openFileDialogImpl {
	return &cefOpenFileDialog{dialog: d}
}

type cefOpenFileDialog struct {
	dialog *OpenFileDialogStruct
}

func (m *cefOpenFileDialog) show() (chan string, error) {
	d := m.dialog
	buttonText := d.buttonText
	if buttonText == "" {
		buttonText = "_Open"
	}
	return cefShowFileDialog(cefDialogParent(d.window), d.title, buttonText,
		d.directory, "", d.filters, false, d.allowsMultipleSelection,
		d.canChooseDirectories)
}

func newSaveFileDialogImpl(d *SaveFileDialogStruct) saveFileDialogImpl {
	return &cefSaveFileDialog{dialog: d}
}

type cefSaveFileDialog struct {
	dialog *SaveFileDialogStruct
}

func (m *cefSaveFileDialog) show() (chan string, error) {
	d := m.dialog
	buttonText := d.buttonText
	if buttonText == "" {
		buttonText = "_Save"
	}
	return cefShowFileDialog(cefDialogParent(d.window), d.title, buttonText,
		d.directory, d.filename, d.filters, true, false, false)
}

// cefShowFileDialog covers all five shapes GtkFileDialog offers. The channel is
// buffered so that a dialog reporting many paths cannot block the main thread
// on a caller that has not started reading yet.
func cefShowFileDialog(parent unsafe.Pointer, title, acceptLabel, directory,
	filename string, filters []FileFilter, save, multiple, folder bool,
) (chan string, error) {

	requestID := cefNextDialogID()
	results := make(chan string, 100)

	cefDialogLock.Lock()
	cefFileRequests[requestID] = results
	cefDialogLock.Unlock()

	InvokeAsync(func() {
		cTitle := C.CString(title)
		cAccept := C.CString(acceptLabel)
		cDirectory := C.CString(directory)
		cFilename := C.CString(filename)
		defer C.free(unsafe.Pointer(cTitle))
		defer C.free(unsafe.Pointer(cAccept))
		defer C.free(unsafe.Pointer(cDirectory))
		defer C.free(unsafe.Pointer(cFilename))

		var names, patterns []*C.char
		var namesPtr, patternsPtr **C.char
		if len(filters) > 0 {
			names = make([]*C.char, len(filters))
			patterns = make([]*C.char, len(filters))
			for i, filter := range filters {
				names[i] = C.CString(filter.DisplayName)
				patterns[i] = C.CString(filter.Pattern)
			}
			defer func() {
				for i := range filters {
					C.free(unsafe.Pointer(names[i]))
					C.free(unsafe.Pointer(patterns[i]))
				}
			}()
			namesPtr = (**C.char)(unsafe.Pointer(&names[0]))
			patternsPtr = (**C.char)(unsafe.Pointer(&patterns[0]))
		}

		C.wails_cef_dialog_file(parent, C.uint(requestID), cTitle, cAccept,
			cDirectory, cFilename, namesPtr, patternsPtr, C.int(len(filters)),
			cefBool(save), cefBool(multiple), cefBool(folder))
	})

	return results, nil
}

func cefBool(value bool) C.int {
	if value {
		return 1
	}
	return 0
}
