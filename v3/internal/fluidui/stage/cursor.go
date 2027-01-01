package stage

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func applyCursor(cursor fluidui.Cursor) {
	shapes := [...]gpu.CursorShapeType{
		gpu.CursorShapeDefault, gpu.CursorShapeText, gpu.CursorShapePointer,
		gpu.CursorShapeMove, gpu.CursorShapeMove, gpu.CursorShapeEWResize,
		gpu.CursorShapeNSResize, gpu.CursorShapeNESWResize,
		gpu.CursorShapeNWSEResize, gpu.CursorShapeCrosshair, gpu.CursorShapeNotAllowed,
	}
	shape := gpu.CursorShapeDefault
	if int(cursor) < len(shapes) {
		shape = shapes[cursor]
	}
	gpu.SetCursorShape(shape)
}
