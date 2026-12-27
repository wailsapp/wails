package constructor

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// The canvas's own commands, undo, redo, zoom and preview, are in its panel's header,
// after its name, as a tool window has its toolbar: the navbar keeps to what every
// stage has, so it stays the same from one to the next.

const (
	canvasHeaderName  = "canvas:header:name"
	canvasHeaderSpace = "canvas:header:space"
)

var canvasHeaderOrder = map[string]int{"editor:undo": 1, "editor:redo": 2, "editor:zoom": 3, problemsButtonID: 4, "editor:preview": 5}

// inCanvasHeader puts one of the canvas's commands in its header, when it has one.
func (e *Editor) inCanvasHeader(w *fluidui.Widget) {
	order, ok := canvasHeaderOrder[w.ID]
	header := ""
	if e.Workspace != nil {
		header = e.Workspace.HeaderID("canvas")
	}
	if !ok || header == "" {
		return
	}
	if e.widgets[canvasHeaderName] == nil {
		icon, _ := lucide.Lookup("frame")
		name := &fluidui.Widget{ID: canvasHeaderName, Parent: header, Kind: fluidui.CustomKind, Flex: &fluidui.FlexStyle{Width: fluidui.Px(90), Height: fluidui.Px(26), NoShrink: true, Order: -1},
			Paint: func(r *fluidui.Renderer, b fluidui.Rect) {
				// On the Start screen it shows a template, not a project to edit.
				name := "Canvas"
				if e.start != nil {
					name = "Preview"
				}
				r.DrawIconLabel(fluidui.Rect{X: b.X + 8, Y: b.Y, W: b.W - 8, H: b.H}, name, fluidui.IconSlots{Leading: icon}, fluidui.TextProps{Size: 12, Weight: 600}, r.Theme.Foreground)
			}}
		space := &fluidui.Widget{ID: canvasHeaderSpace, Parent: header, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(1)}}
		e.reportBuild(e.add(name))
		e.reportBuild(e.add(space))
	}
	w.Parent = header
	width := 28.
	switch w.ID {
	case "editor:zoom":
		width = 82
	case problemsButtonID:
		width = problemsButtonWide
	}
	w.Flex = &fluidui.FlexStyle{Width: fluidui.Px(width), Height: fluidui.Px(26), NoShrink: true, Order: order}
}
