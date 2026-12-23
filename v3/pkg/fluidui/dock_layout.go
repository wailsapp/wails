package fluidui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"io"
	"maps"
	"slices"
	"strings"
	"time"
)

// DockAxis is the direction in which a split allocates space to its children.
type DockAxis string

const (
	DockHorizontal DockAxis = "horizontal"
	DockVertical   DockAxis = "vertical"
)

// DockNode is either a tab group (Tabs and Active), or a binary split (Axis,
// Ratio, First and Second). IDs remain stable when ancestors are normalised.
// Ratio is the first child's share of the available space, excluding the divider.
// FirstSize or SecondSize instead keeps that child at a size in logical pixels as
// the workspace resizes, so that a side column stays put and the middle gives way.
type DockNode struct {
	ID     string    `json:"id"`
	Tabs   []string  `json:"tabs,omitempty"`
	Active string    `json:"active,omitempty"`
	Axis   DockAxis  `json:"axis,omitempty"`
	Ratio  float64   `json:"ratio,omitempty"`
	First  *DockNode `json:"first,omitempty"`
	Second *DockNode `json:"second,omitempty"`
	// FirstSize wins when both are set.
	FirstSize  float64 `json:"firstSize,omitempty"`
	SecondSize float64 `json:"secondSize,omitempty"`
	// AutoHide reduces a docked tab group to a strip that gives its neighbours the
	// space, until the pointer or the keyboard brings the group out over them. It
	// belongs to the group, as the header and the place in a split do. It has no
	// effect on a group with no neighbours, or while the group floats.
	AutoHide bool `json:"autoHide,omitempty"`
}

// DockFloat is an in-app floating tab group, not a native operating-system
// window. Bounds are fractions of the workspace, so layouts survive DPI changes.
type DockFloat struct {
	Group          *DockNode `json:"group"`
	Bounds         Rect      `json:"bounds"`
	PreviousBounds *Rect     `json:"previousBounds,omitempty"`
	// Origin is where Redock returns the group. Nil docks it beside the layout.
	Origin *DockOrigin `json:"origin,omitempty"`
}

// DockOrigin remembers a floating group's former place. Target is the group or
// split it sat beside, or the group it was a tab of when Edge is centre.
type DockOrigin struct {
	Target string   `json:"target,omitempty"`
	Edge   DockEdge `json:"edge,omitempty"`
	Index  int      `json:"index,omitempty"`
	// Ratio, FirstSize and SecondSize restore the split the group left.
	Ratio      float64 `json:"ratio,omitempty"`
	FirstSize  float64 `json:"firstSize,omitempty"`
	SecondSize float64 `json:"secondSize,omitempty"`
}

// DockHidden remembers a group's former location. If its neighbour no longer
// exists, Reopen docks the group beside the surviving root.
type DockHidden struct {
	Group          *DockNode `json:"group"`
	Target         string    `json:"target,omitempty"`
	Index          int       `json:"index,omitempty"`
	Edge           DockEdge  `json:"edge,omitempty"`
	Bounds         *Rect     `json:"bounds,omitempty"`
	PreviousBounds *Rect     `json:"previousBounds,omitempty"`
	// Origin and TabOrder reunite individually reopened tabs in their original order.
	Origin   string   `json:"origin,omitempty"`
	TabOrder []string `json:"tabOrder,omitempty"`
	// Ratio restores the removed split when its neighbour still exists.
	Ratio float64 `json:"ratio,omitempty"`
	// FloatOrigin keeps a closed floating group's way back to its dock.
	FloatOrigin *DockOrigin `json:"floatOrigin,omitempty"`
	// Unlisted leaves the group out of the Closed tabs list, for panels an
	// application has withdrawn rather than the person closed.
	Unlisted bool `json:"unlisted,omitempty"`
}

// DockLayout contains only layout state. Application content is registered
// separately and is never serialised or recreated by RestoreJSON.
type DockLayout struct {
	Version       int          `json:"version"`
	Root          *DockNode    `json:"root,omitempty"`
	Floating      []DockFloat  `json:"floating,omitempty"`
	Hidden        []DockHidden `json:"hidden,omitempty"`
	Frame         string       `json:"frame,omitempty"`
	PreviousFrame string       `json:"previousFrame,omitempty"`
	// Pins lists, by panel, the actions shown as header buttons. A panel with no
	// entry uses DockPanel.Pins; an empty entry means the person removed them all.
	Pins map[string][]string `json:"pins,omitempty"`
}

// DockPanel registers a stable content identity. Content is mounted once when
// the workspace is attached to a UI. Close hides it; Reopen retains its state.
type DockPanel struct {
	ID, Title string
	Content   Element
	// Recreate builds this panel's view for another UI from application-owned
	// state. Native-window transfers require it when Content is nonempty.
	// The source is still mounted while the factory and Mounted run, allowing
	// editing, selection and scroll state to be captured before it is retired.
	Recreate            func(destination *UI) (DockContent, error)
	MinWidth, MinHeight float64
	Unclosable          bool
	// Icon is passed to the retained tab's leading icon slot for its chrome to draw.
	Icon lucide.Icon
	// Fill gives Content the whole panel, for content that scrolls itself. Otherwise
	// it sits in a scroll area of the panel's.
	Fill bool
	// Actions are this panel's own commands, listed first in its header menu.
	Actions []DockAction
	// Pins are the actions shown as header buttons until the person changes them.
	// It may name the panel's Actions and the DockAction constants.
	Pins []string
	// Toolbar names Actions shown as buttons in the tab strip after the tabs while the
	// panel is its group's selected tab, as an IDE's tool window has its toolbar there.
	// An empty name is a separator. Buttons that do not fit are left to the menu.
	Toolbar []string
	// Header gives the panel room in its group's strip, after the tabs, for controls of
	// its own, as an editor has its open files there. The dock makes an empty row,
	// whose ID PanelHeaderID gives, for the application to fill; it shows while the
	// panel is its group's chosen tab. A panel alone in its group with a Header shows
	// no tab or title: what its Header holds says what it is.
	Header bool
	// Fixed keeps the panel where the layout puts it: it cannot be dragged, floated or
	// moved to another group, and neither can a group it is in. Other panels can still
	// be arranged around it, and dropped beside it.
	Fixed bool
}

type DockEventKind string

const (
	DockMoved       DockEventKind = "moved"
	DockSelected    DockEventKind = "selected"
	DockHiddenEvent DockEventKind = "hidden"
	DockReopened    DockEventKind = "reopened"
	DockResized     DockEventKind = "resized"
	DockNavigated   DockEventKind = "navigated"
	DockRestored    DockEventKind = "restored"
	DockAdded       DockEventKind = "added"
	DockTransferred DockEventKind = "transferred"
	DockPinned      DockEventKind = "pinned"
	DockAutoHidden  DockEventKind = "auto-hidden"
)

// DockEvent is emitted after a committed transaction. Layout is a deep copy;
// handlers may retain or modify it without changing the live workspace.
type DockEvent struct {
	Kind     DockEventKind
	PanelIDs []string
	Layout   DockLayout
}

// DockWorkspace owns the docking model. Like UI, use it on the UI goroutine.
// Failed operations are atomic and never invoke OnEvent.
type DockWorkspace struct {
	// shown is the bounds the workspace was last laid out in, from which a panel dropped
	// beside another keeps the size it had.
	shown Rect
	// AnimationDuration controls rearrangements, including drag previews; zero is immediate.
	// ReducedMotion disables animation, including transitions already running.
	AnimationDuration time.Duration
	ReducedMotion     bool
	// DropSettle is how long the pointer must rest on a new drop target before the
	// layout makes room for it, so that sweeping across panels moves nothing.
	// Zero makes room at once. Release always takes the target under the pointer.
	DropSettle time.Duration
	// TabClose puts a close button on each closable tab. The header menu always
	// has Close, so tabs lose nothing without one. See SetTabClose.
	TabClose      bool
	OnEvent       func(DockEvent)
	WindowActions *DockWindowActions
	windowMode    DockWindowMode
	bare          bool
	noControls    bool // see SetHeaderControls
	titleHeight   float64
	panels        map[string]DockPanel
	layout        DockLayout
	serial        uint64
	revision      uint64
	view          *dockView
}

func validDockPanel(panel DockPanel) error {
	if !finite(panel.MinWidth) || !finite(panel.MinHeight) || panel.MinWidth < 0 || panel.MinHeight < 0 {
		return fmt.Errorf("dock panel %q has invalid minimum size", panel.ID)
	}
	seen := make(map[string]bool, len(panel.Actions))
	for _, action := range panel.Actions {
		if strings.TrimSpace(action.ID) == "" || seen[action.ID] || dockBuiltinAction(action.ID) || action.Run == nil {
			return fmt.Errorf("dock panel %q action %q is unnamed, repeated, reserved or does nothing", panel.ID, action.ID)
		}
		seen[action.ID] = true
	}
	return nil
}

func NewDockWorkspace(panels []DockPanel, layout DockLayout) (*DockWorkspace, error) {
	w := &DockWorkspace{panels: make(map[string]DockPanel)}
	for _, panel := range panels {
		if strings.TrimSpace(panel.ID) == "" || w.panels[panel.ID].ID != "" {
			return nil, fmt.Errorf("dock panel ID %q is empty or repeated", panel.ID)
		}
		if err := validDockPanel(panel); err != nil {
			return nil, err
		}
		w.panels[panel.ID] = panel
	}
	if err := w.validate(layout); err != nil {
		return nil, err
	}
	w.layout = cloneDockLayout(layout)
	return w, nil
}

// AddPanel registers and mounts a new panel on a live workspace, then docks it
// at target (Center joins that group's tabs, edges split it; an empty Node
// docks beside the whole layout). The panel becomes active. It emits DockAdded,
// then DockReopened for the docking. On error nothing is registered.
func (w *DockWorkspace) AddPanel(panel DockPanel, target DockTarget) error {
	if strings.TrimSpace(panel.ID) == "" || w.panels[panel.ID].ID != "" {
		return fmt.Errorf("dock panel ID %q is empty or repeated", panel.ID)
	}
	if err := validDockPanel(panel); err != nil {
		return err
	}
	if !validDockEdge(target.Edge) {
		return fmt.Errorf("unknown dock edge %q", target.Edge)
	}
	layout := w.Layout()
	if target.Node != "" && dockGroup(&layout, target.Node) == nil {
		return fmt.Errorf("unknown dock target %q", target.Node)
	}
	if target.Node != "" && target.Edge == "" {
		target.Edge = DockCenter
	}
	index := target.Index
	if node := dockGroup(&layout, target.Node); node != nil && (index < 0 || index > len(node.Tabs)) {
		index = len(node.Tabs) // append
	}
	index = max(index, 0)
	group := &DockNode{ID: w.nodeID(&layout), Tabs: []string{panel.ID}, Active: panel.ID}
	w.panels[panel.ID] = panel
	if w.view != nil {
		if err := w.view.mountGroup(group); err != nil {
			delete(w.panels, panel.ID)
			return err
		}
	}
	layout.Hidden = append(layout.Hidden, DockHidden{Group: group, Target: target.Node, Edge: target.Edge, Index: index})
	if err := w.commit(layout, DockAdded, []string{panel.ID}); err != nil {
		delete(w.panels, panel.ID)
		return err
	}
	return w.Reopen(panel.ID)
}

func (w *DockWorkspace) Layout() DockLayout { return cloneDockLayout(w.layout) }

// RestoreLayout replaces the whole layout in one transaction, under the same
// rules as RestoreJSON. Content stays mounted.
func (w *DockWorkspace) RestoreLayout(layout DockLayout) error {
	return w.commit(cloneDockLayout(layout), DockRestored, nil)
}

// with is a workspace on another layout, for working out geometry.
func (w *DockWorkspace) with(layout DockLayout) *DockWorkspace {
	return &DockWorkspace{panels: w.panels, layout: layout, serial: w.serial, titleHeight: w.titleHeight, shown: w.shown}
}

func (w *DockWorkspace) SaveJSON() ([]byte, error) { return json.MarshalIndent(w.layout, "", "  ") }

// RestoreJSON rejects unknown fields, trailing values, oversized input, unknown
// panels, duplicate IDs, cycles/deep trees, nonfinite geometry and stale framing.
func (w *DockWorkspace) RestoreJSON(data []byte) error {
	if len(data) > 1<<20 {
		return fmt.Errorf("dock layout exceeds 1 MiB")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var layout DockLayout
	if err := decoder.Decode(&layout); err != nil {
		return fmt.Errorf("decode dock layout: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("dock layout must contain one JSON value")
	}
	return w.commit(layout, DockRestored, nil)
}

func (w *DockWorkspace) commit(layout DockLayout, kind DockEventKind, panels []string) error {
	if err := w.validate(layout); err != nil {
		return err
	}
	if w.view != nil {
		if err := w.view.prepare(layout); err != nil {
			return err
		}
	}
	if w.view != nil {
		w.view.beginMotion(layout, kind)
	}
	w.layout = cloneDockLayout(layout)
	w.revision++
	revision := w.revision
	if w.view != nil {
		w.view.sync()
	}
	if w.OnEvent != nil && w.revision == revision {
		w.OnEvent(DockEvent{Kind: kind, PanelIDs: append([]string(nil), panels...), Layout: w.Layout()})
	}
	return nil
}

type dockValidation struct {
	workspace *DockWorkspace
	nodes     map[string]bool
	panels    map[string]bool
}

func (w *DockWorkspace) validate(layout DockLayout) error {
	if layout.Version != 1 {
		return fmt.Errorf("unsupported dock layout version %d", layout.Version)
	}
	v := dockValidation{w, make(map[string]bool), make(map[string]bool)}
	if layout.Root != nil {
		if err := v.node(layout.Root, 0); err != nil {
			return err
		}
	}
	for _, floating := range layout.Floating {
		if err := validDockFloat(floating.Bounds); err != nil {
			return err
		}
		if err := validDockOrigin(floating.Origin); err != nil {
			return err
		}
		if floating.PreviousBounds != nil {
			if err := validDockFloat(*floating.PreviousBounds); err != nil {
				return err
			}
		}
		if err := v.group(floating.Group); err != nil {
			return err
		}
	}
	for _, hidden := range layout.Hidden {
		if !validDockEdge(hidden.Edge) {
			return fmt.Errorf("invalid hidden docking edge %q", hidden.Edge)
		}
		if !finite(hidden.Ratio) || hidden.Ratio < 0 || hidden.Ratio >= 1 {
			return fmt.Errorf("invalid hidden split ratio")
		}
		order := make(map[string]bool, len(hidden.TabOrder))
		for _, id := range hidden.TabOrder {
			if w.panels[id].ID == "" || order[id] {
				return fmt.Errorf("invalid hidden tab order")
			}
			order[id] = true
		}
		if hidden.Index < 0 {
			return fmt.Errorf("negative hidden tab index")
		}
		if hidden.Bounds != nil {
			if err := validDockFloat(*hidden.Bounds); err != nil {
				return err
			}
		}
		if err := validDockOrigin(hidden.FloatOrigin); err != nil {
			return err
		}
		if hidden.PreviousBounds != nil {
			if hidden.Bounds == nil {
				return fmt.Errorf("hidden maximised bounds require a floating origin")
			}
			if err := validDockFloat(*hidden.PreviousBounds); err != nil {
				return err
			}
		}
		if err := v.group(hidden.Group); err != nil {
			return err
		}
	}
	if len(v.panels) != len(w.panels) {
		return fmt.Errorf("dock layout must place every registered panel exactly once")
	}
	for id := range layout.Pins {
		if w.panels[id].ID == "" {
			return fmt.Errorf("pins name unknown dock panel %q", id)
		}
	}
	for _, id := range []string{layout.Frame, layout.PreviousFrame} {
		if id != "" && dockFind(layout.Root, id) == nil {
			return fmt.Errorf("dock frame %q is not a docked node", id)
		}
	}
	return nil
}

func (v *dockValidation) group(node *DockNode) error {
	if node == nil || node.Axis != "" {
		return fmt.Errorf("floating and hidden entries require a tab group")
	}
	return v.node(node, 0)
}

func (v *dockValidation) node(node *DockNode, depth int) error {
	if node == nil || depth > 64 || len(v.nodes) >= 4096 {
		return fmt.Errorf("dock tree is incomplete or exceeds its depth/node limit")
	}
	if strings.TrimSpace(node.ID) == "" || v.nodes[node.ID] {
		return fmt.Errorf("dock node ID %q is empty or repeated", node.ID)
	}
	v.nodes[node.ID] = true
	if node.Axis != "" {
		if (node.Axis != DockHorizontal && node.Axis != DockVertical) || !finite(node.Ratio) || node.Ratio <= 0 || node.Ratio >= 1 || len(node.Tabs) != 0 || node.Active != "" || !finite(node.FirstSize) || !finite(node.SecondSize) || node.FirstSize < 0 || node.SecondSize < 0 || node.AutoHide {
			return fmt.Errorf("invalid dock split %q", node.ID)
		}
		if err := v.node(node.First, depth+1); err != nil {
			return err
		}
		return v.node(node.Second, depth+1)
	}
	if len(node.Tabs) == 0 || node.First != nil || node.Second != nil || node.Ratio != 0 || node.FirstSize != 0 || node.SecondSize != 0 {
		return fmt.Errorf("invalid dock tab group %q", node.ID)
	}
	active := false
	for _, id := range node.Tabs {
		if w := v.workspace.panels[id]; w.ID == "" || v.panels[id] {
			return fmt.Errorf("dock panel %q is unknown or repeated", id)
		}
		v.panels[id] = true
		active = active || id == node.Active
	}
	if !active {
		return fmt.Errorf("dock group %q has no selected tab", node.ID)
	}
	return nil
}

func validDockFloat(bounds Rect) error {
	if !finite(bounds.X) || !finite(bounds.Y) || !finite(bounds.W) || !finite(bounds.H) || bounds.X < 0 || bounds.Y < 0 || bounds.W <= 0 || bounds.H <= 0 || bounds.X+bounds.W > 1.0000001 || bounds.Y+bounds.H > 1.0000001 {
		return fmt.Errorf("floating dock bounds must fit the normalised workspace")
	}
	return nil
}

func validDockOrigin(origin *DockOrigin) error {
	if origin == nil {
		return nil
	}
	if !validDockEdge(origin.Edge) || origin.Index < 0 || !finite(origin.Ratio) || origin.Ratio < 0 || origin.Ratio >= 1 || !finite(origin.FirstSize) || !finite(origin.SecondSize) || origin.FirstSize < 0 || origin.SecondSize < 0 {
		return fmt.Errorf("invalid floating origin")
	}
	return nil
}

func cloneDockOrigin(origin *DockOrigin) *DockOrigin {
	if origin == nil {
		return nil
	}
	copy := *origin
	return &copy
}

func cloneDockNode(node *DockNode) *DockNode {
	if node == nil {
		return nil
	}
	copy := *node
	copy.Tabs = append([]string(nil), node.Tabs...)
	copy.First, copy.Second = cloneDockNode(node.First), cloneDockNode(node.Second)
	return &copy
}

func cloneDockLayout(layout DockLayout) DockLayout {
	layout.Root = cloneDockNode(layout.Root)
	layout.Floating = append([]DockFloat(nil), layout.Floating...)
	for i := range layout.Floating {
		layout.Floating[i].Group = cloneDockNode(layout.Floating[i].Group)
		if bounds := layout.Floating[i].PreviousBounds; bounds != nil {
			copy := *bounds
			layout.Floating[i].PreviousBounds = &copy
		}
		layout.Floating[i].Origin = cloneDockOrigin(layout.Floating[i].Origin)
	}
	layout.Hidden = append([]DockHidden(nil), layout.Hidden...)
	for i := range layout.Hidden {
		layout.Hidden[i].Group = cloneDockNode(layout.Hidden[i].Group)
		layout.Hidden[i].TabOrder = append([]string(nil), layout.Hidden[i].TabOrder...)
		if bounds := layout.Hidden[i].Bounds; bounds != nil {
			copy := *bounds
			layout.Hidden[i].Bounds = &copy
		}
		if bounds := layout.Hidden[i].PreviousBounds; bounds != nil {
			copy := *bounds
			layout.Hidden[i].PreviousBounds = &copy
		}
		layout.Hidden[i].FloatOrigin = cloneDockOrigin(layout.Hidden[i].FloatOrigin)
	}
	layout.Pins = maps.Clone(layout.Pins)
	for id, pins := range layout.Pins {
		layout.Pins[id] = slices.Clone(pins)
	}
	return layout
}

func dockFind(node *DockNode, id string) *DockNode {
	if node == nil || node.ID == id {
		return node
	}
	if found := dockFind(node.First, id); found != nil {
		return found
	}
	return dockFind(node.Second, id)
}
