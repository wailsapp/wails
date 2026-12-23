//go:build js

package ui

import "syscall/js"

// BrowserCanvas returns the renderer-owned element to the internal IME bridge.
// It can be absent before browser UI initialization.
func (u *UserInterface) BrowserCanvas() js.Value { return canvas }

// DOM input positions use the viewport origin. A browser can scroll the canvas
// while revealing the hidden editor; subtract that translation before applying
// the existing device-scale, letterbox and keyboard-avoidance transform.
func (u *UserInterface) browserClientPositionToLogical(x, y, deviceScale float64) (float64, float64) {
	ox, oy := browserCanvasOrigin()
	return u.context.clientPositionToLogicalPosition(x-ox, y-oy, deviceScale)
}

func (u *UserInterface) browserLogicalPositionToClient(x, y, deviceScale float64) (float64, float64) {
	x, y = u.context.logicalPositionToClientPosition(x, y, deviceScale)
	ox, oy := browserCanvasOrigin()
	return x + ox, y + oy
}

func browserCanvasOrigin() (float64, float64) {
	if !canvas.Truthy() {
		return 0, 0
	}
	bounds := canvas.Call("getBoundingClientRect")
	return bounds.Get("left").Float(), bounds.Get("top").Float()
}
