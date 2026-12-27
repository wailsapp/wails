package constructor

import (
	"image/color"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func (e *Editor) colorPropertyWidgets(parent string, node *viewdoc.Node, spec viewdoc.PropertySpec, value any, style bool, y *float64, width float64) []*fluidui.Widget {
	id := "property:" + spec.Key
	if style {
		id = "style:" + spec.Key
	}
	initial, ok := viewdoc.ParseColor(propertyText(value), e.designTheme())
	if !ok {
		initial = e.designTheme().Foreground
		if spec.Key == "background" {
			initial = e.designTheme().Background
		} else if spec.Key == "border-color" {
			initial = e.designTheme().Border
		}
	}
	nodeID := node.ID
	picker := fluidui.NewColorPicker(fluidui.ColorPickerOptions{Color: initial, Alpha: true, Compact: true, OnCommit: func(c color.NRGBA) {
		e.report(e.Document.Update(nodeID, "Set "+spec.Label, func(n *viewdoc.Node) {
			setColorProperty(n, spec.Key, fluidui.FormatHexColor(c, c.A != 255), style)
		}))
	}})
	defs := []*fluidui.Widget{{ID: id + ":label", Parent: parent, Kind: fluidui.TextKind, Text: spec.Label, Size: 11, Weight: 500, Flex: absolute(0, *y, width, 18)}}
	*y += 21
	fields := picker.Widgets(e.UI, id, parent)
	fields[0].Flex = absolute(0, *y, width, 32)
	fields[0].Flex.Direction, fields[0].Flex.Gap = fluidui.Row, 6
	fields[0].Disabled = e.Document.IsLocked(nodeID)
	for _, field := range fields {
		if field.ID == id+":hex" {
			e.typedColor(field, nodeID, spec, style, propertyText(value))
			// A page can have several colours, so each hex field says whose it is.
			named(field, spec.Label+" hex colour")
		}
	}
	defs = append(defs, fields...)
	defs = append(defs, &fluidui.Widget{ID: id + ":clear", Parent: id, Kind: fluidui.ButtonKind, Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: lucide.RotateCcw}, Tooltip: "Reset " + spec.Label, Flex: &fluidui.FlexStyle{Width: fluidui.Px(24), Height: fluidui.Px(32), NoShrink: true}, OnEvent: func(ev fluidui.Event) {
		if ev.Type != fluidui.Click {
			return
		}
		err := e.Document.Update(nodeID, "Reset "+spec.Label, func(n *viewdoc.Node) { setColorProperty(n, spec.Key, "", style) })
		e.report(err)
		if err == nil {
			e.inspectorFocus, e.inspectorDirty = id+":clear", true
		}
	}})
	*y += 46
	return defs
}

func setColorProperty(node *viewdoc.Node, key, value string, style bool) {
	if style && key == "background" {
		// Only the colour changes: a gradient or image over it stays as written.
		if parsed, err := viewdoc.ParseBackground(node.Style[key]); err == nil {
			parsed.Color = value
			value = parsed.String()
		}
	}
	if style {
		if value == "" {
			delete(node.Style, key)
			return
		}
		if node.Style == nil {
			node.Style = map[string]string{}
		}
		node.Style[key] = value
		return
	}
	if value == "" {
		delete(node.Props, key)
		return
	}
	if node.Props == nil {
		node.Props = map[string]any{}
	}
	node.Props[key] = value
}
