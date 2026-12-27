package viewdoc

import (
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Fields in a row. A field that draws its label above itself, as a labelled input,
// select or date does, has its box below that label. A row centres its children, so
// a button beside such fields was centred on label and box together and sat higher
// than the boxes. A row of labelled fields, left to centre its children, lines them
// up at the top instead, so the labels and the boxes line up, and starts each control
// of a known height with no label above it lower by the label's height, centred on
// the boxes: a button, an unlabelled field, a tick box. A message under a field, when
// it shows, then grows the field downwards and moves nothing beside it.

// fieldLabelBlock is the height above a labelled field's box: its 22px label line
// and the 8px gap a node's column keeps under it (labeledControl).
const fieldLabelBlock = 30

// labelAboveTypes are the controls whose label is drawn above them.
var labelAboveTypes = map[string]bool{
	"input": true, "search": true, "textarea": true, "date": true, "slider": true,
	"select": true, "radio-group": true, "toggle-group": true,
}

// labelledField reports whether n is a field with its label above it.
func labelledField(n *Node) bool {
	return n != nil && labelAboveTypes[n.Type] && strings.TrimSpace(NodeProps(n).str("label")) != ""
}

// unlabelledHeight is the height of a control drawn with nothing above it, when it is
// known: a button, a field without a label, a tick box or a switch.
func (b *widgetCompiler) unlabelledHeight(n *Node) (float64, bool) {
	p := NodeProps(n)
	if strings.TrimSpace(p.str("helpText")) != "" {
		return 0, false
	}
	label := strings.TrimSpace(p.str("label"))
	switch n.Type {
	case "button", "iconbutton":
		return controlSize(p.str("size"), b.metrics().ButtonHeight), true
	case "dropdown":
		return b.fieldBoxHeight(), true
	case "input", "search", "date", "select":
		if label == "" {
			return b.fieldBoxHeight(), true
		}
	case "checkbox", "switch":
		return 22, true // its label line beside it, or the line it would have
	}
	return 0, false
}

// fieldBoxHeight is the height of a single-line field's box.
func (b *widgetCompiler) fieldBoxHeight() float64 { return skinSize(b.metrics().ControlHeight, 36) }

// alignWithFields lines a row's controls up with the boxes of the labelled fields in
// it, as above. w is the row's widget. A row that aligns its children some other way,
// by its align or an align-items style, keeps that.
func (b *widgetCompiler) alignWithFields(n *Node, w *fluidui.Widget, p Props) {
	if align := strings.TrimSpace(p.str("align")); n.Type != "row" || (align != "" && align != "center") || strings.TrimSpace(n.Style["align-items"]) != "" {
		return
	}
	if w.Flex == nil || w.Flex.Direction != fluidui.Row || !slices.ContainsFunc(n.Children, labelledField) {
		return
	}
	w.Flex.AlignItems = fluidui.AlignStart
	ids := map[string]*Node{}
	for _, child := range n.Children {
		ids[WidgetID(child.ID)] = child
	}
	for _, candidate := range b.widgets {
		child := ids[candidate.ID]
		if child == nil || candidate.Parent != w.ID || candidate.Flex == nil || strings.TrimSpace(child.Style["align-self"]) != "" {
			continue
		}
		height, known := b.unlabelledHeight(child)
		if !known {
			continue
		}
		candidate.Flex.AlignSelf = fluidui.AlignStart
		candidate.Flex.Margin.Top += fieldLabelBlock + (b.fieldBoxHeight()-height)/2
	}
}
