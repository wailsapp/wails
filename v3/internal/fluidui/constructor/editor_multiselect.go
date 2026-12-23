package constructor

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"reflect"
	"slices"
)

func (e *Editor) buildMultiInspector(parent string, width float64) error {
	ids := e.Document.SelectedIDs()
	nodes := make([]*viewdoc.Node, 0, len(ids))
	for _, id := range ids {
		if n := e.Document.Node(id); n != nil {
			nodes = append(nodes, n)
		}
	}
	root := &fluidui.Widget{ID: "editor:inspector", Parent: parent, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{X: 12, Y: 10, W: width}, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(width)}}
	defs := []*fluidui.Widget{root}
	defs = append(defs,
		&fluidui.Widget{ID: "inspector:title", Parent: root.ID, Kind: fluidui.TextKind, Text: fmt.Sprintf("%d components selected", len(nodes)), Size: 17, Weight: 600, Flex: absolute(0, 0, width, 26)},
		&fluidui.Widget{ID: "inspector:type", Parent: root.ID, Kind: fluidui.TextKind, Text: "Common properties · changes apply to every selected component", Size: 10, Flex: absolute(0, 28, width, 30)},
	)
	y := 66.0
	alignmentEnabled := e.sameParent(nodes)
	defs = append(defs, &fluidui.Widget{ID: "inspector:multi:alignment-title", Parent: root.ID, Kind: fluidui.TextKind, Text: "Align within parent", Size: 12, Weight: 600, Flex: absolute(0, y, width, 20)})
	y += 23
	for i, choice := range []struct{ value, label string }{{"start", "Start"}, {"center", "Centre"}, {"end", "End"}} {
		value := choice.value
		defs = append(defs, &fluidui.Widget{ID: "inspector:multi:align:" + value, Parent: root.ID, Kind: fluidui.ButtonKind, Text: choice.label, Variant: fluidui.Outline, Disabled: !alignmentEnabled, Tooltip: "Set cross-axis alignment for selected siblings", Flex: absolute(float64(i)*(width/3), y, width/3-4, 30), OnEvent: func(ev fluidui.Event) {
			if ev.Type != fluidui.Click || !alignmentEnabled {
				return
			}
			e.report(e.alignSelected(ids, value))
		}})
	}
	y += 34
	if !alignmentEnabled {
		defs = append(defs, &fluidui.Widget{ID: "inspector:multi:alignment-note", Parent: root.ID, Kind: fluidui.TextKind, Text: "Align is available only for siblings in one layout container.", Size: 10, Flex: absolute(0, y, width, 32)})
		y += 34
	}
	if slices.ContainsFunc(nodes, func(n *viewdoc.Node) bool { return n.Locked }) {
		defs = append(defs, &fluidui.Widget{ID: "inspector:multi:locked-note", Parent: root.ID, Kind: fluidui.TextKind, Text: "Locked components cannot be edited as a group.", Size: 10, Flex: absolute(0, y, width, 24)})
		y += 28
	}
	defs = append(defs, &fluidui.Widget{ID: "inspector:multi:properties", Parent: root.ID, Kind: fluidui.TextKind, Text: "Properties", Size: 12, Weight: 600, Flex: absolute(0, y, width, 20)})
	y += 24
	for _, spec := range e.commonMultiProperties(nodes) {
		defs = append(defs, e.multiPropertyWidget(root.ID, nodes, spec, false, &y, width)...)
	}
	defs = append(defs, &fluidui.Widget{ID: "inspector:multi:style", Parent: root.ID, Kind: fluidui.TextKind, Text: "Style", Size: 12, Weight: 600, Flex: absolute(0, y, width, 20)})
	y += 24
	for _, key := range []string{"width", "height", "min-width", "min-height", "max-width", "padding", "gap", "margin", "background", "color", "border-radius", "border-width", "border-color", "overflow", "font-size", "font-weight", "opacity", "flex-grow", "align-items", "justify-content"} {
		defs = append(defs, e.multiPropertyWidget(root.ID, nodes, viewdoc.PropertySpec{Key: key, Label: key, Type: "string"}, true, &y, width)...)
	}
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

// alignAction starts the group menu's three alignments: what follows is the value.
const alignAction = "align:"

// inGroup reports whether id is one of several selected components.
func (e *Editor) inGroup(id string) bool {
	ids := e.Document.SelectedIDs()
	return len(ids) > 1 && slices.Contains(ids, id)
}

func (e *Editor) alignSelected(ids []string, value string) error {
	return e.Document.UpdateMany(ids, "Align selected components", func(n *viewdoc.Node) {
		if n.Style == nil {
			n.Style = map[string]string{}
		}
		n.Style["align-self"] = value
	})
}

// groupOptions is the menu for several selected components: what the document does
// with all of them at once. An entry this selection cannot have is disabled, as
// in the menu for one.
func (e *Editor) groupOptions() []fluidui.SelectOption {
	ids := e.Document.SelectedIDs()
	nodes := make([]*viewdoc.Node, 0, len(ids))
	fixed := false // one is the page, or locked, or holds something locked
	for _, id := range ids {
		n := e.Document.Node(id)
		nodes = append(nodes, n)
		fixed = fixed || n == nil || e.Document.Parent(id) == nil || e.Document.IsLocked(id) || hasLockedNode(n)
	}
	nested := slices.ContainsFunc(ids, func(id string) bool {
		for p := e.Document.Parent(id); p != nil; p = e.Document.Parent(p.ID) {
			if slices.Contains(ids, p.ID) {
				return true
			}
		}
		return false
	})
	siblings := e.sameParent(nodes)
	options := []fluidui.SelectOption{
		{Value: "properties", Label: "Edit properties"},
		{Value: "cut", Label: "Cut", Disabled: !e.canCut()},
		{Value: "copy", Label: "Copy", Disabled: !e.canCopy()},
		{Value: "paste", Label: "Paste", Disabled: !e.canPaste()},
		{Value: "duplicate", Label: "Duplicate", Disabled: !siblings || fixed},
		{Value: "up", Label: "Move earlier", Disabled: !siblings || fixed},
		{Value: "down", Label: "Move later", Disabled: !siblings || fixed},
		{Kind: fluidui.MenuSeparator},
	}
	for _, align := range []struct{ value, label string }{{"start", "start"}, {"center", "centre"}, {"end", "end"}} {
		options = append(options, fluidui.SelectOption{Value: alignAction + align.value, Label: "Align " + align.label, Disabled: !siblings})
	}
	return append(options, fluidui.SelectOption{Kind: fluidui.MenuSeparator}, fluidui.SelectOption{Value: "delete", Label: "Delete", Disabled: fixed || nested, Variant: fluidui.Destructive})
}

func (e *Editor) sameParent(nodes []*viewdoc.Node) bool {
	if len(nodes) < 2 {
		return false
	}
	first := e.Document.Parent(nodes[0].ID)
	if first == nil {
		return false
	}
	for _, node := range nodes {
		if node == nil {
			return false
		}
		p := e.Document.Parent(node.ID)
		if p == nil || p.ID != first.ID || e.Document.IsLocked(node.ID) {
			return false
		}
	}
	return !e.Document.IsLocked(first.ID)
}

func (e *Editor) commonMultiProperties(nodes []*viewdoc.Node) []viewdoc.PropertySpec {
	if len(nodes) == 0 {
		return nil
	}
	common := map[string]viewdoc.PropertySpec{
		"$name":    {Key: "$name", Label: "Name", Type: "string"},
		"$tooltip": {Key: "$tooltip", Label: "Tooltip", Type: "string"},
		"$hidden":  {Key: "$hidden", Label: "Hidden in preview", Type: "bool"},
	}
	for _, field := range e.offeredProps(nodes[0].Type) {
		if field.Type == "list" || field.Type == "json" || field.Type == "dbtable" || field.Type == "color" {
			continue
		}
		common[field.Key] = field
	}
	for _, node := range nodes[1:] {
		available := map[string]viewdoc.PropertySpec{}
		for _, field := range e.offeredProps(node.Type) {
			available[field.Key] = field
		}
		for key, original := range common {
			if key[0] == '$' {
				continue
			}
			field, ok := available[key]
			if !ok || field.Type != original.Type || !slices.Equal(field.Options, original.Options) {
				delete(common, key)
			}
		}
	}
	keys := make([]string, 0, len(common))
	for key := range common {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	result := make([]viewdoc.PropertySpec, 0, len(keys))
	for _, key := range keys {
		result = append(result, common[key])
	}
	return result
}

func (e *Editor) multiPropertyWidget(parent string, nodes []*viewdoc.Node, spec viewdoc.PropertySpec, style bool, y *float64, width float64) []*fluidui.Widget {
	values := make([]any, 0, len(nodes))
	ids := make([]string, 0, len(nodes))
	for _, node := range nodes {
		ids = append(ids, node.ID)
		var value any
		if style {
			value = node.Style[spec.Key]
		} else {
			switch spec.Key {
			case "$name":
				value = node.Name
			case "$tooltip":
				value = node.Tooltip
			case "$hidden":
				value = node.Hidden
			default:
				value = node.Props[spec.Key]
				if value == nil {
					value = spec.Default
				}
			}
		}
		values = append(values, value)
	}
	if len(values) == 0 {
		return nil
	}
	mixed := false
	for _, value := range values[1:] {
		if !reflect.DeepEqual(value, values[0]) {
			mixed = true
			break
		}
	}
	label := spec.Label
	if mixed {
		label += " · mixed"
	}
	id := "property:" + spec.Key
	if style {
		id = "style:" + spec.Key
	}
	defs := []*fluidui.Widget{{ID: id + ":label", Parent: parent, Kind: fluidui.TextKind, Text: label, Size: 11, Weight: 500, Flex: absolute(0, *y, width, 18)}}
	*y += 21
	w := &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.InputKind, Text: propertyText(values[0]), Tooltip: spec.Help, Flex: absolute(0, *y, width, 32)}
	if mixed {
		w.Text, w.Placeholder = "", "Mixed values"
	}
	switch spec.Type {
	case "bool":
		w.Kind, w.Text = fluidui.SwitchKind, ""
		w.Checked, _ = values[0].(bool)
		w.Flex = absolute(width-38, *y-20, 36, 20)
		*y -= 18
	case "select":
		w.Kind, w.Choice = fluidui.SelectKind, w.Text
		for _, option := range spec.Options {
			w.Options = append(w.Options, fluidui.SelectOption{Value: option, Label: option})
		}
	case "text":
		w.Kind = fluidui.TextareaKind
		w.Flex.Height = fluidui.Px(76)
		*y += 44
	}
	w.OnEvent = func(ev fluidui.Event) {
		if ev.Type != fluidui.Change {
			return
		}
		value, err := parseProperty(spec, ev.Value)
		if err == nil {
			err = e.Document.UpdateMany(ids, "Set "+spec.Label+" on selected components", func(n *viewdoc.Node) {
				if style {
					if n.Style == nil {
						n.Style = map[string]string{}
					}
					text := fmt.Sprint(value)
					if text == "" {
						delete(n.Style, spec.Key)
					} else {
						n.Style[spec.Key] = text
					}
					return
				}
				switch spec.Key {
				case "$name":
					n.Name = fmt.Sprint(value)
				case "$tooltip":
					n.Tooltip = fmt.Sprint(value)
				case "$hidden":
					n.Hidden = value.(bool)
				default:
					if n.Props == nil {
						n.Props = map[string]any{}
					}
					n.Props[spec.Key] = value
				}
			})
		}
		if err != nil {
			e.Status = spec.Label + ": " + err.Error()
		}
	}
	defs = append(defs, w)
	*y += 46
	return defs
}
