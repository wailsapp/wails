package nanoui

import "github.com/wailsapp/wails/v3/pkg/fluidui"

// ScrollbarThickness is the width of NanoUI's overlay scrollbar, in logical
// pixels. The native scroll area keeps its wider pointer target.
const ScrollbarThickness = 4

// Skin returns NanoUI's look as a skin. Install it with UI.SetSkin. It only
// contributes scrollbar paint; existing FluidUI and Nova components keep their
// own appearance.
func Skin() fluidui.Skin { return skin{} }

type skin struct{ fluidui.DefaultSkin }

func (skin) PaintPart(r *fluidui.Renderer, part *fluidui.PartPaint) bool {
	if part.Kind != fluidui.PartScrollThumb {
		return false
	}
	paintScrollThumb(r, part.Bounds, part.Vertical)
	return true
}

// paintScrollThumb matches NanoUI's quiet macOS-style indicator: a 4px rounded
// capsule inset from the native 7px thumb, using the muted system colour at half
// opacity. The inset leaves the native hit target intact.
func paintScrollThumb(r *fluidui.Renderer, b fluidui.Rect, vertical bool) {
	ink := r.Theme.MutedForeground
	ink.A = uint8(float64(ink.A)*.5 + .5)
	if vertical {
		if b.W <= 0 || b.H <= 4 {
			return
		}
		x := b.X + b.W - 2 - ScrollbarThickness
		r.Fill(fluidui.Rect{X: x, Y: b.Y + 2, W: ScrollbarThickness, H: b.H - 4}, ScrollbarThickness/2, ink)
		return
	}
	if b.H <= 0 || b.W <= 4 {
		return
	}
	y := b.Y + b.H - 2 - ScrollbarThickness
	r.Fill(fluidui.Rect{X: b.X + 2, Y: y, W: b.W - 4, H: ScrollbarThickness}, ScrollbarThickness/2, ink)
}
