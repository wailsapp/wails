package automation

import (
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The pointer is the familiar arrow: a white head and tail inside a dark outline, its
// tip at (0,0), which is where the event lands. cursorArrow is the outline and
// cursorFace the white inside it, about 1.3 pixels in.
var (
	cursorArrow = [][2]float64{{0, 0}, {0, 21}, {5, 16.2}, {8.6, 24}, {12, 22.5}, {8.4, 14.8}, {15, 14.8}}
	cursorFace  = [][2]float64{{1.3, 3.1}, {1.3, 18}, {5.4, 13.9}, {9.2, 22.3}, {10.3, 21.8}, {6.4, 13.5}, {11.8, 13.5}}
)

// drawPointer draws the arrow with a soft shadow beneath it, so it reads on light and
// dark alike. A press shrinks it a little, as pointerScale says.
func (v *InputVisuals) drawPointer(r *fluidui.Renderer, f inputVisualFrame) {
	b := fluidui.Rect{X: v.x - 8, Y: v.y - 8, W: 40, H: 44}
	_ = r.WithComposition(b, fluidui.Composition{Opacity: f.cursorAlpha}, func() {
		r.Polygon(pointerPolygon(cursorArrow, v.x+1, v.y+1.5, f.cursorScale), feedbackColor(0, 0, 0, .28))
		r.Polygon(pointerPolygon(cursorArrow, v.x, v.y, f.cursorScale), color.NRGBA{R: 17, G: 17, B: 20, A: 255})
		r.Polygon(pointerPolygon(cursorFace, v.x, v.y, f.cursorScale), color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	})
}
