//go:build js

package textinput

import (
	"image"
	"syscall/js"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/ui"
)

// Use observed visible space rather than an estimated keyboard height. When a
// browser already pans far enough, the existing caret transform adds no shift.
// Desktop, inactive input and pinch zoom keep their existing browser behavior.
func readVirtualKeyboard() (bool, image.Rectangle, bool) {
	viewport := js.Global().Get("visualViewport")
	if !viewport.Truthy() || !isVirtualKeyboard() {
		return false, image.Rectangle{}, false
	}
	active := document.Get("activeElement")
	editor := document.Call("getElementById", "ebitengine-textinput")
	canvas := ui.Get().BrowserCanvas()
	if !editor.Truthy() || !active.Equal(editor) || !canvas.Truthy() {
		return false, image.Rectangle{}, false
	}
	bounds := canvas.Call("getBoundingClientRect")
	region, known := browserVisibleRegion(
		browserViewport{viewport.Get("offsetLeft").Float(), viewport.Get("offsetTop").Float(),
			viewport.Get("width").Float(), viewport.Get("height").Float(), viewport.Get("scale").Float()},
		browserCanvas{bounds.Get("left").Float(), bounds.Get("top").Float(),
			bounds.Get("width").Float(), bounds.Get("height").Float(),
			image.Pt(canvas.Get("width").Int(), canvas.Get("height").Int())})
	return known && region.Max.Y < canvas.Get("height").Int(), region, known
}
