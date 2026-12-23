package transitioneditor

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"strings"
	"time"
)

// PerformanceSnapshot is supplied by the host. Durations are CPU submission
// timings, not GPU completion times or an inferred display refresh rate.
type PerformanceSnapshot struct {
	Device                                     string
	Draws, Full, Partial, Retained             int
	RepaintedPixels, DrawCalls, TextureUploads uint64
	DrawP50, DrawP95                           time.Duration
}

func (e *Editor) SetView(view string) bool {
	switch view {
	case "properties", "transitions", "hierarchy", "computed", "source", "issues", "performance":
	default:
		return false
	}
	e.inspectionView = view
	e.propertiesVisible = view == "properties"
	e.refresh()
	return true
}
func (e *Editor) View() string { return e.inspectionView }

func (e *Editor) inspectionPanels() []fluidui.Element {
	refresh := fluidui.NewButton("Refresh snapshot", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
		if err := e.Refresh(); err != nil {
			e.fail(err)
		}
	}}).ID(e.id + "-inspection-refresh")
	e.controls["inspection-refresh"] = refresh.Widget
	search := fluidui.Input().ID(e.id + "-hierarchy-search").Placeholder("Find a widget…").OnChange(e.FilterHierarchy)
	e.controls["hierarchy-search"] = search.Widget
	host := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(260), Direction: fluidui.Column}).ID(e.id + "-hierarchy-host")
	panel := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, NoShrink: true}, search, host).ID(e.id + "-hierarchy")
	e.sections["inspection-hierarchy"] = panel.Widget
	result := []fluidui.Element{refresh, panel}
	for _, view := range []string{"computed", "source", "performance", "issues"} {
		view := view
		content := fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
			text := e.controls["inspection-"+view].Text
			r.Clip(b, 0, func() {
				for i, line := range strings.Split(text, "\n") {
					r.Text(fluidui.Rect{X: b.X, Y: b.Y + float64(i)*19*r.TextScale(), W: b.W, H: 19 * r.TextScale()}, line, 12, 400, r.Theme.Foreground, false)
				}
			})
		}).ID(e.id + "-inspection-" + view).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(220), NoShrink: true})
		e.controls["inspection-"+view] = content.Widget
		items := []fluidui.Element{content}
		if view == "source" {
			open := fluidui.NewButton("Open source", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
				snapshot, err := e.Inspection()
				if err == nil && e.options.OnOpenSource != nil {
					err = e.options.OnOpenSource(snapshot.Source)
				}
				if err != nil {
					e.fail(err)
				}
			}}).ID(e.id + "-source-open")
			copy := fluidui.NewButton("Copy location", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
				snapshot, err := e.Inspection()
				if err == nil {
					err = e.copyText(snapshot.Source.String())
				}
				if err != nil {
					e.fail(err)
				}
			}}).ID(e.id + "-source-copy")
			e.controls["source-open"], e.controls["source-copy"] = open.Widget, copy.Widget
			items = append(items, fluidui.NewFlex(fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 6}, open, copy).ID(e.id+"-source-actions"))
		}
		pane := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, NoShrink: true}, items...).ID(e.id + "-inspection-panel-" + view)
		e.sections["inspection-"+view] = pane.Widget
		result = append(result, pane)
	}
	return result
}

func (e *Editor) Inspection() (fluidui.ElementInspection, error) {
	if _, err := e.attachedWidget(e.selected); err != nil {
		return fluidui.ElementInspection{}, err
	}
	return e.attached.app.InspectElement(e.selected)
}
func (e *Editor) setInspectionText(view, text string) {
	w := e.controls["inspection-"+view]
	w.Text = text
	w.Flex.Height = fluidui.TextPx(float64(len(strings.Split(text, "\n")))*19 + 4)
	w.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityText, Label: stringPtr(text)}
}
func (e *Editor) refreshInspection() {
	if e.controls["inspection-refresh"] == nil {
		return
	}
	view := e.inspectionView
	if view == "" {
		view = "transitions"
	}
	e.controls["view"].Choice = view
	editing := view == "properties" || view == "transitions"
	e.sections["gate"].Hidden = !editing
	e.sections["morph"].Hidden = !editing || e.attached == nil
	e.sections["properties"].Hidden = e.attached == nil || view != "properties"
	e.sections["motion-panel"].Hidden = view != "transitions"
	for _, name := range []string{"hierarchy", "computed", "source", "performance", "issues"} {
		e.sections["inspection-"+name].Hidden = e.attached == nil || view != name
	}
	e.controls["inspection-refresh"].Hidden = e.attached == nil
	e.controls["source-open"].Disabled = true
	e.controls["source-copy"].Disabled = true
	snapshot, err := e.Inspection()
	if err != nil {
		for _, name := range []string{"computed", "source", "issues"} {
			e.setInspectionText(name, "Select a live element.")
		}
		return
	}
	e.setInspectionText("computed", computedDescription(snapshot))
	source := snapshot.Source.String()
	if snapshot.SourceOwner != "" && snapshot.SourceOwner != snapshot.ID {
		source += "\nAuthored container: " + snapshot.SourceOwner
	}
	if snapshot.Source.Function != "" {
		source += "\n" + snapshot.Source.Function
	}
	if snapshot.Source.File == "" {
		source += "\nUse AtSource() or WithSource() on an element."
	}
	e.setInspectionText("source", source)
	e.controls["source-open"].Disabled = snapshot.Source.File == "" || e.options.OnOpenSource == nil
	e.controls["source-copy"].Disabled = snapshot.Source.File == "" || !e.canCopy()
	e.setInspectionText("performance", "The host has not supplied frame counters.")
	if e.options.Performance != nil {
		p := e.options.Performance()
		e.setInspectionText("performance", fmt.Sprintf("%s\nSampled when refreshed\n\nDraws  %d\nFull  %d     Partial  %d\nRetained without drawing  %d\nPixels repainted  %d\nCPU submission p50  %s\nCPU submission p95  %s\nBackend submissions  %d\nTexture uploads  %d", p.Device, p.Draws, p.Full, p.Partial, p.Retained, p.RepaintedPixels, p.DrawP50, p.DrawP95, p.DrawCalls, p.TextureUploads))
	}
	nodes, err := e.attached.app.InspectTree(e.attached.root)
	if err != nil {
		e.setInspectionText("issues", err.Error())
		return
	}
	var issues []string
	for _, node := range nodes {
		if e.inspectorWidget(e.attached.app, node.ID) {
			continue
		}
		for _, issue := range node.Issues {
			issues = append(issues, issue.WidgetID+" · "+issue.Code, issue.Message, "")
		}
	}
	if len(issues) == 0 {
		issues = []string{"No layout or naming issues detected.", "Checks: empty hit areas, accessible names, surfaces."}
	}
	e.setInspectionText("issues", strings.Join(issues, "\n"))
	e.refreshHierarchy(nodes)
}

func computedDescription(n fluidui.ElementInspection) string {
	rect := func(r fluidui.Rect) string {
		return fmt.Sprintf("x %.1f · y %.1f · %.1f × %.1f", r.X, r.Y, r.W, r.H)
	}
	text := fmt.Sprintf("%s · %s\nParent  %s\n\nLayout  %s\nScreen  %s\nVisible region  %s\nVisible %t · Enabled %t · Focused %t\nChildren  %d\nScroll  %.1f, %.1f\nText  %s · %.1f px · weight %d\nRole  %s\nAccessible name  %s", n.ID, n.Kind, n.Parent, rect(n.Bounds), rect(n.Screen), rect(n.VisibleBounds), n.Visible, n.Enabled, n.Focused, len(n.Children), n.ScrollX, n.ScrollY, n.FontFamily, n.FontSize, n.FontWeight, n.Role, n.AccessibleName)
	if f := n.Flex; f != nil {
		text += fmt.Sprintf("\n\nRequested size  %s × %s\nGap  %.1f · Grow %.1f\nPadding  %.1f / %.1f / %.1f / %.1f\nMargin  %.1f / %.1f / %.1f / %.1f", propertyLength(f.Width), propertyLength(f.Height), f.Gap, f.Grow, f.Padding.Top, f.Padding.Right, f.Padding.Bottom, f.Padding.Left, f.Margin.Top, f.Margin.Right, f.Margin.Bottom, f.Margin.Left)
	}
	if n.Grid != nil {
		text += fmt.Sprintf("\nExplicit grid tracks  %d columns · %d rows", len(n.Grid.Columns), len(n.Grid.Rows))
	}
	return text
}

func (e *Editor) FilterHierarchy(query string) {
	e.controls["hierarchy-search"].Text = query
	if e.hierarchyQuery == "" && query != "" && e.hierarchy != nil {
		state := e.hierarchy.State()
		e.hierarchySaved = &state
	}
	e.hierarchyQuery = strings.TrimSpace(strings.ToLower(query))
	e.refreshInspection()
}
func (e *Editor) refreshHierarchy(inspected []fluidui.ElementInspection) {
	app := e.attached.app
	host, ok := app.Lookup(e.id + "-hierarchy-host")
	if !ok {
		return
	}
	keep := map[string]bool{}
	parents := map[string]string{}
	nodes := []fluidui.TreeNode{}
	for _, n := range inspected {
		if _, ok := e.values[n.ID]; !ok {
			continue
		}
		parent := n.Parent
		if _, ok := e.values[parent]; !ok {
			parent = ""
		}
		label := n.ID + " · " + string(n.Kind)
		if !n.Visible {
			label += " (hidden)"
		}
		nodes = append(nodes, fluidui.TreeNode{ID: n.ID, Parent: parent, Text: label, Branch: len(n.Children) > 0})
		parents[n.ID] = parent
		if e.hierarchyQuery == "" || strings.Contains(strings.ToLower(label+" "+n.AccessibleName), e.hierarchyQuery) {
			keep[n.ID] = true
		}
	}
	for id := range keep {
		for p := parents[id]; p != ""; p = parents[p] {
			keep[p] = true
		}
	}
	filtered := nodes[:0]
	for _, n := range nodes {
		if keep[n.ID] {
			filtered = append(filtered, n)
		}
	}
	existing, live := app.Lookup(e.id + "-hierarchy-tree")
	if e.hierarchy == nil || !live || existing != e.hierarchy.Root() {
		tree, err := app.AddTreeView(fluidui.TreeViewOptions{ID: e.id + "-hierarchy-tree", Parent: host.ID, Nodes: filtered, Flex: &fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(0)}, RowHeight: 26, OnSelect: func(id string) { e.SetTarget(id) }})
		if err != nil {
			e.fail(err)
			return
		}
		e.hierarchy = tree
	} else if err := e.hierarchy.SetNodes(filtered); err != nil {
		e.fail(err)
		return
	}
	if e.hierarchyQuery != "" {
		for _, n := range filtered {
			if n.Branch {
				_ = e.hierarchy.SetExpanded(n.ID, true)
			}
		}
	} else if e.hierarchySaved != nil {
		for _, id := range e.hierarchy.State().Expanded {
			_ = e.hierarchy.SetExpanded(id, false)
		}
		for _, id := range e.hierarchySaved.Expanded {
			_ = e.hierarchy.SetExpanded(id, true)
		}
		e.hierarchySaved = nil
	}
	if keep[e.selected] {
		_ = e.hierarchy.Select(e.selected)
	}
}
