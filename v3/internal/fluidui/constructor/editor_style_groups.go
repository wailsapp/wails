package constructor

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// The Style page's properties come in groups, each under a heading that folds it, so a
// page of twenty fields can be cut down to the few being worked on. A group is open
// until the person closes it, and what they open or close stays that way for the rest
// of the session, on every component. A folded heading says how many of its properties
// the component sets. "Show only set properties" lists just the ones with a value, with
// every group open, so a styled component's overrides fit on one screen. Nothing goes
// while it is being edited: a field listed because it had a value stays listed until
// the selection or the switch changes, so clearing it or undoing it does not take the
// row, and the keyboard, away.

// styleGroup is one heading on the Style page and the properties under it, in order.
type styleGroup struct {
	name string
	keys []string
}

// styleGroups are the Style page's groups. background is the Fill control.
var styleGroups = []styleGroup{
	{"Appearance", []string{"background", "opacity"}},
	{"Size", []string{"width", "height", "min-width", "min-height", "max-width"}},
	{"Spacing", []string{"padding", "gap", "margin"}},
	{"Text", []string{"color", "font-size", "font-weight"}},
	{"Border", []string{"border-radius", "border-width", "border-color"}},
	{"Layout", []string{"overflow", "flex-grow", "align-items", "justify-content"}},
}

const styleSetOnly = "style:only-set"

// styleGroupID is the ID of a group's heading.
func styleGroupID(group string) string { return "style:group:" + strings.ToLower(group) }

// styleListing is what the set-only list is showing, and for which selection, so that a
// field it listed stays while it is cleared.
type styleListing struct {
	key    string
	listed map[string]bool
}

// styleWidgets is the Style page under its switch: each group's heading and, when the
// group is open, its fields.
func (e *Editor) styleWidgets(parent string, node *viewdoc.Node, width float64, y *float64) []*fluidui.Widget {
	state := &e.inspectorState
	defs := e.styleSetOnlyWidgets(parent, width, y)
	if key := fmt.Sprint(state.styleSetOnly, e.Document.SelectedIDs()); key != state.styleListing.key || state.styleListing.listed == nil {
		state.styleListing = styleListing{key: key, listed: map[string]bool{}}
	}
	listed := func(key string) bool {
		if node.Style[key] != "" {
			state.styleListing.listed[key] = true
		}
		return state.styleListing.listed[key]
	}
	shown := 0
	for _, group := range styleGroups {
		set, keep := 0, 0
		for _, key := range group.keys {
			if node.Style[key] != "" {
				set++
			}
			if state.styleSetOnly && listed(key) {
				keep++
			}
		}
		if state.styleSetOnly && keep == 0 {
			continue
		}
		shown++
		open := state.styleSetOnly || e.styleGroupOpen(group.name)
		defs = append(defs, e.styleGroupHeading(parent, group, open, set, width, y)...)
		if !open {
			continue
		}
		for _, key := range group.keys {
			if state.styleSetOnly && !listed(key) {
				continue
			}
			if key == "background" {
				defs = append(defs, e.fillWidgets(parent, node, width, y)...)
				continue
			}
			defs = append(defs, e.propertyWidget(parent, node, styleField(key), node.Style[key], true, y, width)...)
		}
	}
	if state.styleSetOnly && shown == 0 {
		defs = append(defs, &fluidui.Widget{ID: styleSetOnly + ":empty", Parent: parent, Kind: fluidui.TextKind, Text: "No style properties are set. Turn off Show only set properties to add one.", Size: 11, Flex: absolute(0, *y, width, 36)})
		*y += 42
	}
	return defs
}

// styleGroupOpen reports whether a group shows its fields: always, until it is closed.
func (e *Editor) styleGroupOpen(group string) bool {
	open, chosen := e.inspectorState.styleOpen[group]
	return open || !chosen
}

// setStyleGroupOpen opens or closes a group, for every component, until it changes.
func (e *Editor) setStyleGroupOpen(group string, open bool) {
	if e.inspectorState.styleOpen == nil {
		e.inspectorState.styleOpen = map[string]bool{}
	}
	e.inspectorState.styleOpen[group] = open
}

// styleSetOnlyWidgets is the "Show only set properties" switch over the groups.
func (e *Editor) styleSetOnlyWidgets(parent string, width float64, y *float64) []*fluidui.Widget {
	label := "Show only set properties"
	defs := []*fluidui.Widget{
		{ID: styleSetOnly + ":label", Parent: parent, Kind: fluidui.TextKind, Text: label, Size: 11, Weight: 500, Flex: absolute(0, *y+1, width-46, 18)},
		{ID: styleSetOnly, Parent: parent, Kind: fluidui.SwitchKind, Checked: e.inspectorState.styleSetOnly, Tooltip: "List only the style properties this component sets",
			Accessibility: &fluidui.AccessibilityOptions{Label: &label}, Flex: absolute(width-38, *y, 36, 20), OnEvent: func(ev fluidui.Event) {
				if ev.Type != fluidui.Change {
					return
				}
				on, _ := ev.Value.(bool)
				e.inspectorState.styleSetOnly = on
				e.inspectorFocus, e.inspectorDirty = styleSetOnly, true
			}},
	}
	*y += 30
	return defs
}

// styleGroupHeading is a group's heading: a button that folds it, which says whether it
// is open, and when folded how many of its properties are set. While only set properties
// are listed nothing folds, so the heading is words and not a button that does nothing.
func (e *Editor) styleGroupHeading(parent string, group styleGroup, open bool, set int, width float64, y *float64) []*fluidui.Widget {
	id := styleGroupID(group.name)
	rule := &fluidui.Widget{ID: id + ":rule", Parent: parent, Kind: fluidui.SeparatorKind, Flex: absolute(0, *y+2, width, 1)}
	*y += 8
	if e.inspectorState.styleSetOnly {
		heading := &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.TextKind, Text: group.name, Size: 12, Weight: 600, Flex: absolute(0, *y+4, width, 20)}
		*y += 30
		return []*fluidui.Widget{rule, heading}
	}
	text := group.name
	if !open && set > 0 {
		text = fmt.Sprintf("%s · %d set", group.name, set)
	}
	chevron, verb := lucide.ChevronDown, "Hide"
	if !open {
		chevron, verb = lucide.ChevronRight, "Show"
	}
	section := id + ":section"
	name := group.name
	root := &fluidui.Widget{ID: section, Parent: parent, Kind: fluidui.CollapsibleKind, Open: open, Flex: absolute(0, *y, width, 28), OnEvent: func(ev fluidui.Event) {
		if ev.Type != fluidui.OpenChange {
			return
		}
		now, _ := ev.Value.(bool)
		e.setStyleGroupOpen(name, now)
		e.inspectorFocus, e.inspectorDirty = id, true
	}}
	root.Flex.Direction = fluidui.Column
	header := &fluidui.Widget{ID: id, Parent: section, Kind: fluidui.ButtonKind, Variant: fluidui.Ghost, LabelStart: true, Text: text, Size: 12, Weight: 600,
		Icons: fluidui.IconSlots{Trailing: chevron}, Tooltip: fmt.Sprintf("%s the %s properties (%d)", verb, strings.ToLower(group.name), len(group.keys)), Trigger: section,
		Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(28), NoShrink: true}}
	*y += 36
	return []*fluidui.Widget{rule, root, header, {ID: section + ":content", Parent: section, Kind: fluidui.CollapsibleContentKind}}
}
