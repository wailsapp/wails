//go:build cef && !server && !darwin && !windows && !linux

package application

import "errors"

// No CEF build outside macOS has a dialog implementation yet. The Windows
// dialogs in dialogs_windows.go are plain Win32 rather than webview-specific,
// so they can be shared with a CEF build the way the macOS ones already are.

func (c *cefApp) showAboutDialog(name string, description string, icon []byte) {
	c.app.warning("about dialogs are not yet supported in CEF mode")
}

func newDialogImpl(d *MessageDialog) messageDialogImpl {
	return &cefDialog{dialog: d}
}

type cefDialog struct {
	dialog *MessageDialog
}

func (d *cefDialog) show() {
	globalApplication.warning("message dialogs are not yet supported in CEF mode")
}

func newOpenFileDialogImpl(d *OpenFileDialogStruct) openFileDialogImpl {
	return &cefOpenFileDialog{}
}

type cefOpenFileDialog struct{}

func (d *cefOpenFileDialog) show() (chan string, error) {
	ch := make(chan string, 1)
	close(ch)
	return ch, errors.New("file dialogs are not yet supported in CEF mode")
}

func newSaveFileDialogImpl(d *SaveFileDialogStruct) saveFileDialogImpl {
	return &cefSaveFileDialog{}
}

type cefSaveFileDialog struct{}

func (d *cefSaveFileDialog) show() (chan string, error) {
	ch := make(chan string, 1)
	close(ch)
	return ch, errors.New("file dialogs are not yet supported in CEF mode")
}
