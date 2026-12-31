package constructor

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/workspaces"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	inspectorHeadRoot = "editor:inspector-head"
	inspectorBody     = "editor:inspector-body"
	inspectorHeadTop  = 14 // the room above the control's name, under the panel's tab
)

// mountInspector divides the panel: what says which control this is and the tabs
// stay, and the fields scroll under them.
func (e *Editor) mountInspector() error {
	host := e.Workspace.ContentID("inspector")
	for _, w := range []*fluidui.Widget{
		{ID: inspectorHeadRoot, Parent: host, Kind: fluidui.FlexKind, Flex: absolute(0, 0, 230, 1)},
		{ID: inspectorBody, Parent: host, Kind: fluidui.ScrollAreaKind, ScrollArea: workspaces.Firm(), Bounds: fluidui.Rect{W: 230, H: 100}, Flex: absolute(0, 0, 230, 100), Accessibility: &fluidui.AccessibilityOptions{Label: &inspectorBodyName}},
		{ID: "editor:inspector", Parent: inspectorBody, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(230), Height: fluidui.Px(1500)}},
	} {
		if err := e.add(w); err != nil {
			return err
		}
	}
	return nil
}

// layoutInspector fits the two parts to the panel.
func (e *Editor) layoutInspector() {
	b, ok := e.Workspace.ContentBounds("inspector")
	if !ok {
		return
	}
	place(e.widgets[inspectorHeadRoot], 0, inspectorHeadTop, b.W, max(1, e.inspectorHead))
	place(e.widgets[inspectorBody], 0, inspectorHeadTop+e.inspectorHead, b.W, max(4, b.H-inspectorHeadTop-e.inspectorHead))
	e.placeInspectorTabs(e.panelWidth("inspector"))
}

// installInspector shows what a builder made, with the rows down to the end of the
// tabs in the part that stays. Those were placed from the top of the panel, so what
// follows them moves up by as much.
func (e *Editor) installInspector(defs []*fluidui.Widget) error {
	root := defs[0]
	nameInspectorControls(defs) // editor_inspector_names.go
	e.layoutInspector()
	head := []*fluidui.Widget{{ID: inspectorHeadRoot, Bounds: e.widgets[inspectorHeadRoot].Bounds, Parent: e.Workspace.ContentID("inspector"), Kind: fluidui.FlexKind, Flex: e.widgets[inspectorHeadRoot].Flex}}
	body := []*fluidui.Widget{root}
	for _, w := range defs[1:] {
		switch {
		case w.Parent != root.ID || w.Flex == nil || w.Flex.Position != fluidui.Absolute:
			body = append(body, w)
		case w.Flex.Top.Value < e.inspectorHead:
			w.Parent = inspectorHeadRoot
			head = append(head, w)
		default:
			w.Flex.Top = fluidui.Px(w.Flex.Top.Value - e.inspectorHead)
			body = append(body, w)
		}
	}
	if root.Flex != nil {
		root.Flex.Height = fluidui.Px(max(1, root.Flex.Height.Value-e.inspectorHead))
	}
	// One Inspector keeps a widget in the head that another keeps in the body,
	// under the same ID, so the head is emptied before either takes its own.
	if err := e.UI.Replace(inspectorHeadRoot, head[0]); err != nil {
		return err
	}
	e.widgets[inspectorHeadRoot] = head[0]
	if err := e.UI.Replace(root.ID, body...); err != nil {
		e.numberFields = nil
		return err
	}
	if err := e.UI.Replace(inspectorHeadRoot, head...); err != nil {
		return err
	}
	return e.mountNumbers()
}

// inspectorBodyName is what a screen reader calls the Inspector's scrolling page.
var inspectorBodyName = "Inspector page"
