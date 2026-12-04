//go:build darwin && !ios && production && !devtools && !server && !purego && !cef

package application

func (w *macosWebviewWindow) enableDevTools() {}
func (w *macosWebviewWindow) openDevTools()   {}
