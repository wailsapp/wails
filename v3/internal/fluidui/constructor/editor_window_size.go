package constructor

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"strconv"
	"strings"
)

const maxEditorWindowDimension = 16384

func (e *Editor) windowSizeInspectorWidgets(parent string, width float64, y *float64) []*fluidui.Widget {
	window := e.Document.CurrentWindow()
	if window == nil {
		return nil
	}
	defs := []*fluidui.Widget{
		{ID: "settings:window-size-title", Parent: parent, Kind: fluidui.TextKind, Text: "Selected window", Size: 12, Weight: 600, Flex: absolute(0, *y, width, 24)},
	}
	*y += 29
	defs = append(defs, &fluidui.Widget{ID: "settings:window-size-name", Parent: parent, Kind: fluidui.TextKind, Text: fmt.Sprintf("%s · %s", window.Title, window.ID), Size: 10, Flex: absolute(0, *y, width, 18)})
	*y += 22
	defs = append(defs, e.windowTitleWidgets(parent, width, y, window)...)
	defs = append(defs, e.windowDimensionWidgets(parent, width, y, window)...)
	defs = append(defs, e.windowPresetWidgets(parent, width, y, window)...)
	return defs
}

// windowTitleWidgets edits what the window's title bar says, which is the name a
// person sees. It takes effect as a whole, as retitling rebuilds this panel.
func (e *Editor) windowTitleWidgets(parent string, width float64, y *float64, window *viewdoc.Window) []*fluidui.Widget {
	const id = "settings:window-title"
	shown := window.Title
	windowID := window.ID
	defs := []*fluidui.Widget{
		{ID: id + ":label", Parent: parent, Kind: fluidui.TextKind, Text: "Title", Size: 11, Weight: 500, Flex: absolute(0, *y, width, 18)},
		{ID: id, Parent: parent, Kind: fluidui.InputKind, Text: shown, Flex: absolute(0, *y+21, width, 32), OnEvent: func(ev fluidui.Event) {
			field, ok := e.UI.Lookup(id)
			if ok && (ev.Type == fluidui.Commit || ev.Type == fluidui.Blur) && field.Text != shown {
				shown = field.Text
				e.inspectorFocus = e.UI.Focused()
				e.report(e.Document.SetWindowTitle(windowID, field.Text))
				e.refreshPicker()
				e.inspectorDirty = true
			}
		}},
	}
	*y += 61
	return defs
}

func (e *Editor) windowDimensionWidgets(parent string, width float64, y *float64, window *viewdoc.Window) []*fluidui.Widget {
	const rowID = "settings:window-dimensions"
	row := &fluidui.Widget{ID: rowID, Parent: parent, Kind: fluidui.FlexKind, Flex: absolute(0, *y, width, 61)}
	row.Flex.Gap = 8
	defs := []*fluidui.Widget{row}
	fields := []struct {
		id, label string
		value     int
	}{
		{id: "settings:window-width", label: "Width", value: window.Width},
		{id: "settings:window-height", label: "Height", value: window.Height},
	}
	for _, field := range fields {
		fieldID := field.id
		columnID := rowID + ":" + strings.TrimPrefix(fieldID, "settings:window-")
		defs = append(defs, &fluidui.Widget{ID: columnID, Parent: rowID, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1, Basis: fluidui.Px(0), Height: fluidui.Percent(100), Gap: 3}})
		defs = append(defs,
			&fluidui.Widget{ID: fieldID + ":label", Parent: columnID, Kind: fluidui.TextKind, Text: field.label, Size: 11, Weight: 500, Flex: &fluidui.FlexStyle{Height: fluidui.Px(18), NoShrink: true}},
			&fluidui.Widget{ID: fieldID, Parent: columnID, Kind: fluidui.InputKind, Text: strconv.Itoa(field.value), Flex: &fluidui.FlexStyle{Height: fluidui.Px(32), NoShrink: true}, OnEvent: func(ev fluidui.Event) {
				if ev.Type == fluidui.Change {
					e.updateWindowDimension(window.ID, fieldID, fmt.Sprint(ev.Value))
				}
			}},
		)
	}
	*y += 61
	return defs
}

func (e *Editor) updateWindowDimension(windowID, fieldID, value string) {
	dimension, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || dimension < 1 || dimension > maxEditorWindowDimension {
		e.Status = fmt.Sprintf("Window %s must be a whole number between 1 and %d", strings.TrimPrefix(fieldID, "settings:window-"), maxEditorWindowDimension)
		return
	}
	window := e.Document.window(windowID)
	if window == nil {
		e.report(fmt.Errorf("window %q does not exist", windowID))
		return
	}
	width, height := window.Width, window.Height
	if fieldID == "settings:window-width" {
		width = dimension
	} else {
		height = dimension
	}
	e.report(e.Document.SetWindowSize(windowID, "Resize window", width, height))
}

func (e *Editor) windowPresetWidgets(parent string, width float64, y *float64, window *viewdoc.Window) []*fluidui.Widget {
	defs := []*fluidui.Widget{{ID: "settings:window-preset-label", Parent: parent, Kind: fluidui.TextKind, Text: "Viewport preset", Size: 11, Weight: 500, Flex: absolute(0, *y, width, 18)}}
	*y += 21
	options := []fluidui.SelectOption{{Value: "custom", Label: "Custom size"}}
	for _, preset := range windowSizePresets {
		options = append(options, fluidui.SelectOption{Value: preset.ID, Label: preset.Label})
	}
	choice := windowSizePresetFor(window.Width, window.Height)
	if choice == "" {
		choice = "custom"
	}
	windowID := window.ID
	defs = append(defs, &fluidui.Widget{ID: "settings:window-preset", Parent: parent, Kind: fluidui.SelectKind, Choice: choice, Options: options, Flex: absolute(0, *y, width, 32), Tooltip: "Resize the selected window to a common preview size", Accessibility: &fluidui.AccessibilityOptions{Label: ptr("Viewport preset")}, OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Change {
			e.applyWindowPreset(windowID, fmt.Sprint(ev.Value))
		}
	}})
	*y += 40
	defs = append(defs, &fluidui.Widget{ID: "settings:window-rotate", Parent: parent, Kind: fluidui.ButtonKind, Text: "Rotate orientation", Variant: fluidui.Outline, Tooltip: "Swap the selected window width and height", Flex: absolute(0, *y, width, 32), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Click {
			e.rotateWindow(windowID)
		}
	}})
	*y += 40
	defs = append(defs, &fluidui.Widget{ID: "settings:window-size-note", Parent: parent, Kind: fluidui.TextKind, Text: "Window sizes are logical pixels; mobile presets preview compact layouts.", Size: 9, Flex: absolute(0, *y, width, 30)})
	*y += 34
	return defs
}

func (e *Editor) applyWindowPreset(windowID, presetID string) {
	if presetID == "custom" {
		return
	}
	err := e.Document.ApplyWindowSizePreset(windowID, presetID)
	e.report(err)
	if err == nil {
		e.refresh()
	}
}

func (e *Editor) rotateWindow(windowID string) {
	err := e.Document.RotateWindow(windowID)
	e.report(err)
	if err == nil {
		e.refresh()
	}
}
