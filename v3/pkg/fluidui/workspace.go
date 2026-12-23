package fluidui

import (
	"encoding/base64"
	"time"
)

// The motion a workspace starts with, measured against panel moves that feel right:
// neighbours spend a third of a second making room, once the target has settled.
const (
	DockAnimationDuration = 320 * time.Millisecond
	DockDropSettle        = 150 * time.Millisecond
)

// Workspace retains panel content while users drag tabs, join them into
// groups, split, float or hide panels. Like the rest of the library, every
// operation and callback runs on the UI goroutine.
type Workspace struct {
	*DockWorkspace
	mountID string
}

// WorkspaceProps places a mounted workspace in the UI tree.
type WorkspaceProps struct {
	ID, Parent string
	Flex       FlexStyle
	// OnNewTab, when set, shows a "+" button after each group's last tab and
	// calls it with that group's ID. Typically it calls Workspace.AddPanel.
	OnNewTab func(group string)
}

// TabGroup is a leaf holding panel IDs; active is the selected one.
func TabGroup(id, active string, panels ...string) *DockNode {
	return &DockNode{ID: id, Active: active, Tabs: append([]string(nil), panels...)}
}

// HorizontalSplit places first left of second. ratio is first's share.
func HorizontalSplit(id string, ratio float64, first, second *DockNode) *DockNode {
	return &DockNode{ID: id, Axis: DockHorizontal, Ratio: ratio, First: first, Second: second}
}

// VerticalSplit places first above second. ratio is first's share.
func VerticalSplit(id string, ratio float64, first, second *DockNode) *DockNode {
	return &DockNode{ID: id, Axis: DockVertical, Ratio: ratio, First: first, Second: second}
}

// NewWorkspace validates the whole tree before anything is mounted. Each
// registered panel must appear in exactly one tab group.
func NewWorkspace(panels []DockPanel, root *DockNode) (*Workspace, error) {
	w, err := NewDockWorkspace(panels, DockLayout{Version: 1, Root: root})
	if err != nil {
		return nil, err
	}
	w.AnimationDuration, w.DropSettle = DockAnimationDuration, DockDropSettle
	return &Workspace{DockWorkspace: w}, nil
}

// Mount attaches the workspace with the UI skin's chrome. Colors follow the Theme.
// Content keeps its identity across moves.
func (w *Workspace) Mount(app *UI, props WorkspaceProps) error {
	chrome := *dockChrome(app, DockMountOptions{})
	chrome.NewTab = props.OnNewTab
	if err := w.DockWorkspace.Mount(app, DockMountOptions{ID: props.ID, Parent: props.Parent, Flex: props.Flex, Chrome: &chrome}); err != nil {
		return err
	}
	w.mountID = props.ID
	return nil
}

// GroupID is the UI widget ID of a mounted tab group, for Bounds, hit tests
// and automation. Valid after Mount.
func (w *Workspace) GroupID(group string) string {
	return w.mountID + "::group:" + base64.RawURLEncoding.EncodeToString([]byte(group))
}

// TabID is the UI widget ID of panel's tab button. Widget IDs are fixed when a
// panel is created, so it stays valid however the tab is moved. The close
// button is TabID(panel)+"::tabx".
func (w *Workspace) TabID(panel string) string { return w.PanelTabID(panel) }
