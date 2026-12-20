//go:build cef && !server && darwin

package application

// Dialogs on macOS are plain Cocoa - NSAlert, NSOpenPanel and NSSavePanel -
// and are not tied to the webview, so CEF builds share the implementation in
// dialogs_darwin.go. The only coupling is Window.NativeWindow, which returns
// the NSWindow the browser is hosted in and lets dialogs attach as sheets.

func (c *cefApp) showAboutDialog(name string, description string, icon []byte) {
	showAboutDialogNative(name, description, icon)
}
