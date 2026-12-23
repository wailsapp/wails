package gallery

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type inspectorNode struct {
	id, parent, name, kind string
	children               []string
	width, height, padding float64
	initialPadding         float64
	visible                bool
}

type inspectorDemo struct {
	demo            *Demo
	nodes           []inspectorNode
	selected        string
	outline         *fluidui.OutlineView
	properties      *fluidui.InspectorList
	breadcrumbs     fluidui.PathBar
	box             fluidui.BoxModelValues
	search          *fluidui.SearchField
	matches         []string
	paddingExpanded bool
}

func (d *Demo) inspectors() fluidui.Element {
	s := &inspectorDemo{demo: d, nodes: []inspectorNode{
		{id: "window", name: "Canvas document", kind: "Window", children: []string{"toolbar", "workspace"}, width: 1280, height: 800},
		{id: "toolbar", parent: "window", name: "Document tools", kind: "Toolbar", width: 1280, height: 44, initialPadding: 8},
		{id: "workspace", parent: "window", name: "Workspace", kind: "SplitPane", children: []string{"artboard", "layers", "properties"}, width: 1280, height: 756},
		{id: "artboard", parent: "workspace", name: "Artboard", kind: "Panel", width: 880, height: 680, initialPadding: 16},
		{id: "layers", parent: "workspace", name: "Layers", kind: "Panel", width: 280, height: 340, initialPadding: 12},
		{id: "properties", parent: "workspace", name: "Properties", kind: "Panel", width: 280, height: 340, initialPadding: 12},
	}}
	for i := range s.nodes {
		s.nodes[i].padding = s.nodes[i].initialPadding
		s.nodes[i].visible = true
	}
	d.inspector = s
	s.breadcrumbs.OnSelect = s.selectNode
	searchElement := fluidui.NewSearchField(fluidui.SearchFieldProps{
		Placeholder: "Find a node or type…", OnChange: s.find,
		OnNext: func() { s.nextMatch(1) }, OnPrevious: func() { s.nextMatch(-1) },
	}).ID("inspector-search").Into(&s.search)
	s.search.SetStatus(fmt.Sprintf("%d nodes", len(s.nodes)))
	panes := fluidui.NewFlex(fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 1},
		inspectorPane("inspector-outline-pane", "Outline"),
		inspectorPane("inspector-properties-pane", "Properties"),
		inspectorPane("inspector-box-pane", "Box model",
			fluidui.NewBoxModel(&s.box).ID("inspector-box"),
			fluidui.Text("Change padding or visibility in Properties.").ID("inspector-box-note").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})),
	).ID("inspector-panes")
	panes.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) { r.Fill(b, 0, r.Theme.Border) }
	return fluidui.NewCard(fluidui.CardProps{
		Title: "Inspectors", Description: "Search the document, inspect its nodes and adjust their geometry",
	}, searchElement, fluidui.NewPathBar(&s.breadcrumbs).ID("inspector-breadcrumbs"), panes).ID("inspectors").
		WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Basis: fluidui.Px(1080), MinWidth: fluidui.Px(260), Grow: 1})
}

func inspectorPane(id, title string, children ...fluidui.Element) fluidui.Element {
	header := fluidui.NewText(title, fluidui.TextProps{Truncate: true}).ID(id + "-title").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(28), NoShrink: true})
	pane := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Basis: fluidui.Px(260), MinWidth: fluidui.Px(240), Grow: 1, Height: fluidui.Px(270), Padding: fluidui.AllEdges(8)}, append([]fluidui.Element{header, dividerLine(id + "-divider")}, children...)...).ID(id)
	pane.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) { r.Fill(b, 0, r.Theme.Card) }
	return pane
}

func (d *Demo) addInspectors() error {
	s := d.inspector
	listFlex := &fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(0), MinWidth: fluidui.Px(0)}
	var err error
	s.outline, err = d.UI.AddOutlineView(fluidui.OutlineViewOptions{
		ID: "inspector-outline", Parent: "inspector-outline-pane", Source: s,
		Flex: listFlex, RowHeight: 26, Expanded: []string{"window", "workspace"},
		OnSelect: s.selectNode,
		OnExpand: func(_ string, _ bool) { s.selectNode(s.outline.Selected()) },
	})
	if err != nil {
		return err
	}
	outlineLabel := "Canvas document outline"
	s.outline.Root().Accessibility = &fluidui.AccessibilityOptions{Label: &outlineLabel}
	s.properties, err = d.UI.AddInspectorList(fluidui.InspectorListOptions{
		ID: "inspector-properties", Parent: "inspector-properties-pane", Flex: listFlex,
		RowHeight: 24, NameWidth: 74,
		OnToggle: func(id string, checked bool) {
			if id == "visible" {
				s.node(s.selected).visible = checked
				s.refresh()
				d.status(fmt.Sprintf("%s visibility: %t", s.node(s.selected).name, checked))
			}
		},
		OnExpand: s.expandProperty, OnAction: s.propertyAction,
		OnActivate: s.activateProperty,
		OnKey: func(id string, key fluidui.Key, _ fluidui.Modifiers) bool {
			if id != "padding" || (key != fluidui.KeyLeft && key != fluidui.KeyRight) {
				return false
			}
			s.paddingExpanded = key == fluidui.KeyRight
			s.refresh()
			return true
		},
	})
	if err != nil {
		return err
	}
	propertiesLabel := "Selected node properties"
	s.properties.Root().Accessibility = &fluidui.AccessibilityOptions{Label: &propertiesLabel}
	s.selectNode("artboard")
	return nil
}

func (s *inspectorDemo) node(id string) *inspectorNode {
	for i := range s.nodes {
		if s.nodes[i].id == id {
			return &s.nodes[i]
		}
	}
	return nil
}

func (s *inspectorDemo) Children(id string) []string {
	if id == "" {
		return []string{"window"}
	}
	if n := s.node(id); n != nil {
		return n.children
	}
	return nil
}

func (s *inspectorDemo) Parent(id string) string {
	if n := s.node(id); n != nil {
		return n.parent
	}
	return ""
}

func (s *inspectorDemo) Row(id string) fluidui.OutlineRow {
	n := s.node(id)
	text := n.name
	if !n.visible {
		text += " (hidden)"
	}
	return fluidui.OutlineRow{Text: text, Expandable: len(n.children) != 0}
}

func (s *inspectorDemo) selectNode(id string) {
	if s.node(id) == nil {
		return
	}
	s.selected = id
	s.outline.Select(id)
	s.outline.Reveal(id)
	s.breadcrumbs.Items = nil
	for n := s.node(id); n != nil; n = s.node(n.parent) {
		s.breadcrumbs.Items = append([]fluidui.PathStep{{ID: n.id, Text: n.name}}, s.breadcrumbs.Items...)
	}
	s.breadcrumbs.Active = id
	s.refresh()
	s.searchStatus()
}

func (s *inspectorDemo) refresh() {
	n := s.node(s.selected)
	padding := [4]float64{n.padding, n.padding, n.padding, n.padding}
	s.box = fluidui.BoxModelValues{Present: n.visible, Width: n.width, Height: n.height, Padding: padding, Border: [4]float64{1, 1, 1, 1}}
	rows := []fluidui.InspectorRow{
		{ID: "node", Kind: fluidui.InspectorHeader, Name: n.name, Action: "Reset"},
		{ID: "type", Name: "type", Value: n.kind, Indent: 1},
		{ID: "visible", Name: "visible", Value: fmt.Sprint(n.visible), Checkable: true, Checked: n.visible, Indent: 1, Syntax: true},
		{ID: "width", Name: "width", Value: fmt.Sprintf("%.0f px", n.width), Indent: 1},
		{ID: "height", Name: "height", Value: fmt.Sprintf("%.0f px", n.height), Indent: 1},
		{ID: "padding", Name: "padding", Value: fmt.Sprintf("%.0f px", n.padding), Expandable: true, Expanded: s.paddingExpanded, Action: "+4", Indent: 1},
	}
	if s.paddingExpanded {
		for _, edge := range []string{"top", "right", "bottom", "left"} {
			rows = append(rows, fluidui.InspectorRow{ID: "padding-" + edge, Name: edge, Value: fmt.Sprintf("%.0f px", n.padding), Indent: 2})
		}
	}
	s.properties.SetRows(rows)
	s.outline.Refresh()
}

func (s *inspectorDemo) expandProperty(id string) {
	if id == "padding" {
		s.paddingExpanded = !s.paddingExpanded
		s.refresh()
	}
}

func (s *inspectorDemo) activateProperty(id string) {
	if id == "visible" {
		n := s.node(s.selected)
		n.visible = !n.visible
		s.refresh()
	} else {
		s.expandProperty(id)
	}
}

func (s *inspectorDemo) propertyAction(id string) {
	n := s.node(s.selected)
	switch id {
	case "node":
		n.padding, n.visible = n.initialPadding, true
		s.demo.status("Reset " + n.name)
	case "padding":
		n.padding += 4
		s.demo.status(fmt.Sprintf("%s padding: %.0f px", n.name, n.padding))
	default:
		return
	}
	s.refresh()
}

func (s *inspectorDemo) find(query string) {
	query = strings.ToLower(strings.TrimSpace(query))
	s.matches = nil
	if query != "" {
		for _, n := range s.nodes {
			if strings.Contains(strings.ToLower(n.name+" "+n.kind), query) {
				s.matches = append(s.matches, n.id)
			}
		}
	}
	s.outline.SetHighlights(s.matches)
	if len(s.matches) > 0 {
		s.selectNode(s.matches[0])
	}
	s.searchStatus()
}

func (s *inspectorDemo) nextMatch(direction int) {
	if len(s.matches) == 0 {
		return
	}
	index := -1
	for i, id := range s.matches {
		if id == s.selected {
			index = i
			break
		}
	}
	if index < 0 && direction < 0 {
		index = 0
	}
	s.selectNode(s.matches[(index+direction+len(s.matches))%len(s.matches)])
}

func (s *inspectorDemo) searchStatus() {
	if strings.TrimSpace(s.search.Query()) == "" {
		s.search.SetStatus(fmt.Sprintf("%d nodes", len(s.nodes)))
		return
	}
	if len(s.matches) == 0 {
		s.search.SetStatus("No matches")
		return
	}
	current := 0
	for i, id := range s.matches {
		if id == s.selected {
			current = i + 1
			break
		}
	}
	s.search.SetStatus(fmt.Sprintf("%d of %d", current, len(s.matches)))
}
