package constructor

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"strings"
)

func (e *Editor) key(key fluidui.Key, mods fluidui.Modifiers) bool {
	if e.tour.key(key) {
		return true
	}
	if e.commandPaletteKey(key, mods) {
		return true
	}
	if e.start != nil {
		return false // nothing here is a document, and Escape must not unzoom the canvas
	}
	if e.debug.key(key, mods) || e.problemKey(key, mods) || e.stageKey(key, mods) || e.canvasKey(key, mods) || e.codeKey(key, mods) || e.fileKey(key, mods) {
		return true
	}
	if key == fluidui.KeyEscape && e.cancelWireDrag() {
		return true
	}
	if key == fluidui.KeyEscape && e.resizing() {
		e.cancelResize()
		return true
	}
	if e.Workspace.HandleKey(key, mods) {
		return true
	}
	primary := mods.Meta || mods.Control
	if primary && key == fluidui.KeyS {
		if mods.Shift {
			e.showProjectDialog()
		} else {
			e.saveAll()
		}
		return true
	}
	if primary && key == fluidui.KeyO {
		e.showProjectDialog()
		return true
	}
	if e.Preview {
		// Undo and Redo step through what was done in Preview's data, unless a field
		// has the focus, whose typing they undo.
		focus := e.focusedWidget().Kind
		typing := focus == fluidui.InputKind || focus == fluidui.TextareaKind
		return primary && !typing && e.previewRun.running() && (key == fluidui.KeyZ || key == fluidui.KeyY) && e.documentShortcut(key, mods.Shift)
	}
	if e.canvasTabKey(key, mods) {
		return true
	}
	focus := e.focusedWidget()
	textInput := focus.Kind == fluidui.InputKind || focus.Kind == fluidui.TextareaKind
	if textInput {
		return false
	}
	if primary && e.documentShortcut(key, mods.Shift) {
		return true
	}

	canvas := focus.ID == "" || strings.HasPrefix(focus.ID, "design-hit:") || focus.ID == layersTree
	if !canvas {
		return false
	}
	if e.canvasNavigationKey(key, mods, focus.ID) {
		return true
	}
	if key == fluidui.KeySpace && focus.ID != layersTree && e.onCanvas() && !e.Preview {
		e.canvas.SetGrab(true)
		return true
	}
	if primary && !mods.Shift && !mods.Alt && e.componentKeys() {
		// The Edit menu's Cut, Copy and Paste come here too, so the two cannot differ.
		switch {
		case key == fluidui.KeyC && e.canCopy():
			e.copyComponents()
			return true
		case key == fluidui.KeyX && e.canCut():
			e.cutComponents()
			return true
		case key == fluidui.KeyV && e.canPaste():
			e.pasteComponents()
			return true
		}
	}
	if primary && key == fluidui.KeyD {
		e.contextAction(e.Document.Selected, "duplicate")
		return true
	}
	if key == fluidui.KeyDelete || key == fluidui.KeyBackspace {
		e.contextAction(e.Document.Selected, "delete")
		return true
	}
	if mods.Alt && (key == fluidui.KeyUp || key == fluidui.KeyDown) {
		action := "up"
		if key == fluidui.KeyDown {
			action = "down"
		}
		e.contextAction(e.Document.Selected, action)
		return true
	}
	// Layers has the arrows for its own rows.
	if !primary && !mods.Alt && !mods.Shift && focus.ID != layersTree && e.componentKeys() {
		if action := e.arrowMove(key); action != "" {
			e.contextAction(e.Document.Selected, action)
			return true
		}
	}
	return false
}

// stageKey goes to a stage from anywhere, a field included.
func (e *Editor) stageKey(key fluidui.Key, mods fluidui.Modifiers) bool {
	if !mods.Meta && !mods.Control || mods.Shift || mods.Alt {
		return false
	}
	for _, s := range e.navStages() {
		if s.key == key {
			e.ShowStage(s.id)
			return true
		}
	}
	return false
}

// focusedID is the ID of the widget with focus, or "" when none has it. It asks the
// interface directly: focusedWidget describes every widget to find the one.
func (e *Editor) focusedID() string {
	id := e.UI.Focused()
	if _, ok := e.UI.Lookup(id); !ok {
		return ""
	}
	return id
}

func (e *Editor) focusedWidget() fluidui.WidgetInfo {
	for _, w := range e.UI.Inspect() {
		if w.Focused {
			return w
		}
	}
	return fluidui.WidgetInfo{}
}

func (e *Editor) documentShortcut(key fluidui.Key, shift bool) bool {
	switch key {
	case fluidui.KeyZ:
		if shift {
			e.redo()
		} else {
			e.undo()
		}
	case fluidui.KeyY:
		e.redo()
	default:
		return false
	}
	e.refresh()
	return true
}

// arrowMove is what a bare arrow does to the selection: "up" for earlier and "down"
// for later among its siblings, along the way its layout runs, so the key matches
// what is seen. The arrows across the layout do nothing.
func (e *Editor) arrowMove(key fluidui.Key) string {
	parent := e.Document.Parent(e.Document.Selected)
	if parent == nil {
		return ""
	}
	across, reversed := flowsAcross(parent.Type) || parent.Type == "grid", false
	switch parent.Style["flex-direction"] {
	case "row":
		across = true
	case "row-reverse":
		across, reversed = true, true
	case "column":
		across = false
	case "column-reverse":
		across, reversed = false, true
	}
	earlier, later := fluidui.KeyUp, fluidui.KeyDown
	if across {
		earlier, later = fluidui.KeyLeft, fluidui.KeyRight
	}
	if reversed {
		earlier, later = later, earlier
	}
	switch key {
	case earlier:
		return "up"
	case later:
		return "down"
	}
	return ""
}
