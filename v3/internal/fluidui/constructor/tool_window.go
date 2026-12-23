package constructor

import "github.com/wailsapp/wails/v3/pkg/fluidui"

// ToolWindowOptions is a small window of Constructor's own, beside the main one,
// that a host opens with Host.OpenWindow. The editor fills UI and keeps it up to date;
// the host shows it in the chrome's theme, as the main window is shown.
type ToolWindowOptions struct {
	Name, Title   string
	Width, Height int
	UI            *fluidui.UI
	// Closed is called on the UI thread when the person closes the window, or the
	// application does. It is not called for ToolWindow.Close.
	Closed func()
}

// ToolWindow is a window a host opened. Its methods are called on the UI thread.
type ToolWindow interface {
	SetTitle(title string)
	// Invalidate has the window draw what changed in its UI from outside it.
	Invalidate()
	// Focus brings the window forward, where the desktop lets it.
	Focus()
	Close()
}
