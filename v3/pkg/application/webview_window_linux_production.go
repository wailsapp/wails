//go:build linux && production && !devtools && !android && !server && !cef

package application

func (w *linuxWebviewWindow) openDevTools() {}

func (w *linuxWebviewWindow) enableDevTools() {}
