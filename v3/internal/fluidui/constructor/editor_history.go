package constructor

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func (e *Editor) buildHistoryInspector(parent string, width float64) error {
	root := &fluidui.Widget{ID: "editor:inspector", Parent: parent, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{X: 12, Y: 10, W: width}, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(width)}}
	defs := []*fluidui.Widget{root}
	y := 0.0
	defs = append(defs, e.inspectorTabs(root.ID, width, &y)...)
	defs = append(defs, historyTextWidget(root.ID, "history:summary", "Choose a named step to restore that design state.", 11, 34, 400, &y))
	defs = append(defs, e.historyEntryWidgets(root.ID, width, &y, e.Document.History())...)
	root.Bounds.X = 0
	root.Flex.Width = fluidui.Percent(100)
	fitInspectorFields(defs[1:])
	root.Flex.Height = fluidui.Px(y + 16)
	if err := e.installInspector(defs); err != nil {
		return err
	}
	if e.inspectorFocus != "" {
		e.UI.RestoreFocus(e.inspectorFocus)
		e.inspectorFocus = ""
	}
	return nil
}

func historyTextWidget(parent, id, text string, size, height float64, weight int, y *float64) *fluidui.Widget {
	widget := &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.TextKind, Text: text, Size: size, Weight: weight, Flex: absolute(0, *y, 0, height)}
	*y += height + 3
	return widget
}

func (e *Editor) historyEntryWidgets(parent string, width float64, y *float64, history DocumentHistory) []*fluidui.Widget {
	defs := []*fluidui.Widget{historyTextWidget(parent, "history:position", fmt.Sprintf("Current position · %d of %d", history.Position, history.Total), 12, 23, 600, y)}
	if history.Total == 0 {
		return append(defs, historyTextWidget(parent, "history:empty", "No edits yet. Changes will appear here.", 11, 36, 400, y))
	}
	if history.Position > 0 {
		defs = append(defs, e.historyStepButton(parent, "history:start", "Beginning of retained history", 0, width, y, false))
	}
	defs = append(defs, e.historyStepSection(parent, "history:past-title", "Past", history.Past, width, y, history.Position, false)...)
	defs = append(defs, e.historyStepSection(parent, "history:future-title", "Redo", history.Future, width, y, history.Position, true)...)
	return defs
}

func (e *Editor) historyStepSection(parent, titleID, title string, steps []HistoryStep, width float64, y *float64, current int, future bool) []*fluidui.Widget {
	if len(steps) == 0 {
		return nil
	}
	defs := []*fluidui.Widget{historyTextWidget(parent, titleID, title, 11, 21, 600, y)}
	for _, step := range steps {
		label := step.Label
		if label == "" {
			label = "Edit"
		}
		if future {
			label = "Redo · " + label
		} else if step.Position == current {
			label = "Current · " + label
		}
		defs = append(defs, e.historyStepButton(parent, fmt.Sprintf("history:step:%d", step.Position), label, step.Position, width, y, !future && step.Position == current))
	}
	return defs
}

func (e *Editor) historyStepButton(parent, id, label string, position int, width float64, y *float64, current bool) *fluidui.Widget {
	widget := &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.ButtonKind, Text: label, Variant: fluidui.Outline, Disabled: current, Tooltip: fmt.Sprintf("Jump to history position %d", position), Flex: absolute(0, *y, width, 32)}
	widget.OnEvent = func(ev fluidui.Event) {
		if ev.Type == fluidui.Click && e.Document.TravelHistory(position) {
			e.inspectorTab = "History"
			e.inspectorFocus = "inspector:tab:History"
			e.refresh()
		}
	}
	*y += 38
	return widget
}
