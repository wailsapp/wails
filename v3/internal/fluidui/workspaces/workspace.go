// Package workspaces provides retained, native docking workspaces. Panel content
// stays mounted through tab changes, splitting, floating, hiding and zooming.
package workspaces

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"maps"
	"math"
	"slices"
	"strings"
	"time"
)

type Side string

const (
	Left   Side = "left"
	Right  Side = "right"
	Center Side = "center"
	Top    Side = "top"
	Bottom Side = "bottom"
)

type Panel struct {
	ID, Title string
	Side      Side
	// Beside names a panel listed before this one, whose tab group it joins in the
	// default arrangement instead of taking a place of its own.
	Beside string
	// Actions are the panel's own commands, first in its menu; Toolbar names those
	// shown as buttons in its tab strip while it is the tab chosen ("" separates).
	Actions []fluidui.DockAction
	Toolbar []string
	// Icon is drawn before the panel's name on its tab or title.
	Icon lucide.Icon
	// Header gives the panel a row of its own in its strip, which HeaderID names.
	Header bool
	// Fixed keeps the panel where the arrangement puts it: it cannot be dragged.
	Fixed bool
}
type PanelState struct {
	ID      string `json:"id"`
	Side    Side   `json:"side"`
	Visible bool   `json:"visible"`
}

// LayoutNode is either a tab group (Tabs, Active), or a split (Children,
// Vertical, Sizes). Sizes are relative shares, independent of window pixels.
// IDs are stable within a snapshot. Application content is keyed by panel ID.
// FirstSize or SecondSize keeps a two-part split's child at a size in pixels.
type LayoutNode struct {
	ID         string        `json:"id"`
	Tabs       []string      `json:"tabs,omitempty"`
	Active     string        `json:"active,omitempty"`
	Children   []*LayoutNode `json:"children,omitempty"`
	Vertical   bool          `json:"vertical,omitempty"`
	Sizes      []float64     `json:"sizes,omitempty"`
	FirstSize  float64       `json:"firstSize,omitempty"`
	SecondSize float64       `json:"secondSize,omitempty"`
	// AutoHide reduces a tab group to a strip until it is wanted. See SetAutoHide.
	AutoHide bool `json:"autoHide,omitempty"`
}

// FloatingGroup is a tab group over the docked layout. Older snapshots may hold
// nested splits here, which load as one group of their tabs. Bounds are relative
// to the workspace's top-left corner.
type FloatingGroup struct {
	Root   *LayoutNode  `json:"root"`
	Bounds fluidui.Rect `json:"bounds"`
	// Origin is where the group goes when it docks again.
	Origin *fluidui.DockOrigin `json:"origin,omitempty"`
	// Maximized holds the bounds a maximised float returns to, as fractions.
	Maximized *fluidui.Rect `json:"maximized,omitempty"`
}

// State can be persisted as JSON. Legacy snapshots without Root are migrated
// from Panels, Widths and Shares. Hidden panels retain their place in the tree.
type State struct {
	Panels   []PanelState        `json:"panels"`
	Widths   map[Side]float64    `json:"widths"`
	Shares   map[string]float64  `json:"shares"`
	Root     *LayoutNode         `json:"root,omitempty"`
	Floating []FloatingGroup     `json:"floating,omitempty"`
	ZoomPath []string            `json:"zoomPath,omitempty"`
	Pins     map[string][]string `json:"pins,omitempty"`
}

// Workspace keeps a State for a fluidui.DockWorkspace, which is the dock itself: panels,
// their headers, drags, floats and motion are all the toolkit's. What is here is
// what an application with stages needs on top: a layout it can write down as
// arrangements with side columns, and panels it can withdraw for now. Run it on the
// UI update goroutine. OnChange receives a detached persistence snapshot.
type Workspace struct {
	OnLayout func()
	OnChange func(State)
	// DefaultLayout is what Reset returns to, for an application whose first arrangement
	// is not one that Panel sides can describe. Nil is the arrangement the panels make.
	DefaultLayout func() State
	// Transition animates committed docking/zooming. Zero disables it;
	// UI.ReducedMotion takes precedence. Pointer resizing stays immediate.
	Transition fluidui.Transition
	app        *fluidui.UI
	id         string
	panels     []Panel
	state      State
	dock       *fluidui.DockWorkspace
	outer      fluidui.Rect // what Layout was given
	bounds     fluidui.Rect // what the panels have of it
	bare       bool
	serial     uint64
	withdrawn  map[string]bool
	projecting bool // a change of ours is on its way through the dock
}

func New(app *fluidui.UI, id string, panels []Panel) (*Workspace, error) {
	if app == nil || strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("workspace requires a UI and an ID")
	}
	seen, centers := map[string]bool{}, 0
	for _, p := range panels {
		if p.ID == "" || seen[p.ID] || !validSide(p.Side) {
			return nil, fmt.Errorf("invalid or duplicate workspace panel %q", p.ID)
		}
		seen[p.ID] = true
		if p.Side == Center {
			centers++
		}
	}
	if centers != 1 {
		return nil, fmt.Errorf("workspace requires exactly one centre panel")
	}
	w := &Workspace{app: app, id: id, panels: append([]Panel(nil), panels...), withdrawn: map[string]bool{}, Transition: fluidui.Transition{Duration: fluidui.DockAnimationDuration.Seconds(), Easing: fluidui.EaseOut}}
	w.state = w.defaults()
	if err := w.mount(); err != nil {
		return nil, err
	}
	return w, nil
}

// mount gives each panel a host that stays its content's parent whatever the dock
// does with the panel, and the dock takes it from there.
func (w *Workspace) mount() error {
	if _, taken := w.app.Lookup(w.id); taken {
		return fmt.Errorf("workspace widget %q already exists", w.id)
	}
	panels := make([]fluidui.DockPanel, 0, len(w.panels))
	for _, p := range w.panels {
		if _, taken := w.app.Lookup(w.ContentID(p.ID)); taken {
			return fmt.Errorf("workspace widget %q already exists", w.ContentID(p.ID))
		}
		host := &fluidui.Widget{ID: w.ContentID(p.ID), Kind: fluidui.ScrollAreaKind, ScrollArea: Firm(), Bounds: fluidui.Rect{W: 4, H: 4}, Flex: &fluidui.FlexStyle{Grow: 1, Width: fluidui.Percent(100), MinHeight: fluidui.Px(0)}}
		panel := fluidui.DockPanel{ID: p.ID, Title: p.Title, Fill: true, Content: fluidui.Element{Widget: host}, Toolbar: p.Toolbar, Icon: p.Icon, Header: p.Header, Fixed: p.Fixed,
			Actions: append(slices.Clone(p.Actions), fluidui.DockAction{ID: "reset-layout", Label: "Reset layout", Icon: lucide.RotateCcw, Run: w.Reset, Last: true})}
		if p.Side == Center || p.Side == Bottom {
			panel.MinWidth = centerLeast
		}
		panels = append(panels, panel)
	}
	dock, err := fluidui.NewDockWorkspace(panels, w.project(w.state))
	if err != nil {
		return err
	}
	dock.DropSettle = fluidui.DockDropSettle
	dock.TabClose = true // each tab has its ×, as a browser's does
	dock.OnEvent = w.dockChanged
	w.dock = dock
	w.setMotion()
	// The host holds the workspace's place among the application's own widgets.
	if err := w.app.Add(&fluidui.Widget{ID: w.id, Kind: fluidui.ScrollAreaKind, ScrollArea: Firm(), Flex: absolute(fluidui.Rect{W: 4, H: 4}), Bounds: fluidui.Rect{W: 4, H: 4}}); err != nil {
		return err
	}
	return dock.Mount(w.app, fluidui.DockMountOptions{ID: w.id + "::dock", Parent: w.id, Flex: *absolute(fluidui.Rect{W: 4, H: 4})})
}

// Panel frames keep off the window's sides and the toolbar above them. The status
// bar has the frames' own bottom edge to sit against.
const (
	workspaceMargin    = 4
	workspaceTopMargin = 2
)

func absolute(b fluidui.Rect) *fluidui.FlexStyle {
	return &fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(b.X), Top: fluidui.Px(b.Y), Width: fluidui.Px(b.W), Height: fluidui.Px(b.H)}
}

func (w *Workspace) setMotion() {
	w.dock.AnimationDuration = time.Duration(w.Transition.Duration * float64(time.Second))
}

func validSide(s Side) bool              { return s == Left || s == Right || s == Center || s == Bottom }
func finite(n float64) bool              { return !math.IsNaN(n) && !math.IsInf(n, 0) }
func (w *Workspace) key(s string) string { return w.id + "::" + s }
func (w *Workspace) panelIndex(id string) int {
	for i, p := range w.panels {
		if p.ID == id {
			return i
		}
	}
	return -1
}

// ContentID is the stable clipped host for application widgets. Its identity
// and parent never change, including when the panel is inactive or hidden.
func (w *Workspace) ContentID(id string) string {
	if w.panelIndex(id) < 0 {
		return ""
	}
	return w.key("content:" + id)
}

// TabID is the widget ID of a panel's tab, or "" before it is mounted.
func (w *Workspace) TabID(id string) string { return w.dock.PanelTabID(id) }

// HeaderID is the row a panel with a Header has in its strip, for its own controls, or
// "" before it is mounted.
func (w *Workspace) HeaderID(id string) string { return w.dock.PanelHeaderID(id) }

// SetTitle renames a panel's tab.
func (w *Workspace) SetTitle(id, title string) error {
	if w.panelIndex(id) < 0 {
		return fmt.Errorf("workspace panel %q does not exist", id)
	}
	return w.dock.SetTitle(id, title)
}

// ContentBounds returns target screen geometry, suitable for child layout.
// UI.Bounds returns animated presentation geometry instead.
func (w *Workspace) ContentBounds(id string) (fluidui.Rect, bool) {
	if w.panelIndex(id) < 0 {
		return fluidui.Rect{}, false
	}
	return w.dock.ContentBounds(id, w.bounds)
}

// Layout positions the workspace without changing the window viewport.
func (w *Workspace) Layout(bounds fluidui.Rect) error {
	for _, n := range []float64{bounds.X, bounds.Y, bounds.W, bounds.H} {
		if !finite(n) {
			return fmt.Errorf("workspace bounds must be finite")
		}
	}
	if bounds.W <= 0 || bounds.H <= 0 {
		return fmt.Errorf("workspace bounds must be positive")
	}
	if w.app.Viewport.W <= 0 || w.app.Viewport.H <= 0 {
		return fmt.Errorf("set the UI viewport before laying out a workspace")
	}
	w.outer = bounds
	inset := bounds
	if !w.bare {
		margin := min(workspaceMargin, bounds.W/4)
		inset.X, inset.W = bounds.X+margin, bounds.W-2*margin
		inset.Y, inset.H = bounds.Y+workspaceTopMargin, bounds.H-workspaceTopMargin
	}
	if inset == w.bounds {
		return nil
	}
	w.bounds = inset
	host, _ := w.app.Lookup(w.id)
	host.Bounds, host.Flex = w.bounds, absolute(w.bounds)
	host.ContentWidth, host.ContentHeight = w.bounds.W, w.bounds.H
	inner := fluidui.Rect{W: w.bounds.W, H: w.bounds.H}
	root, _ := w.app.Lookup(w.id + "::dock")
	root.Bounds, root.Flex = inner, absolute(inner)
	// The dock keeps a float as a fraction of the area it was given. The state keeps its
	// pixels, so a new area gets them again: a float restored while the area was small,
	// on the Start screen or in a small window, would otherwise grow with the area to
	// most of the window.
	if len(w.state.Floating) > 0 {
		transition := w.Transition
		w.Transition = fluidui.Transition{}
		err := w.commit()
		w.Transition = transition
		if err != nil {
			return err
		}
	}
	return w.app.Layout(w.app.Viewport)
}

// bottomShare is a Bottom panel's height against the centre panel's 1.
const bottomShare = .4

func (w *Workspace) defaults() State {
	s := State{Widths: map[Side]float64{Left: 248, Right: 296}, Shares: map[string]float64{}}
	for _, p := range w.panels {
		s.Panels = append(s.Panels, PanelState{p.ID, p.Side, true})
		s.Shares[p.ID] = 1
		if p.Side == Bottom {
			s.Shares[p.ID] = bottomShare
		}
	}
	s.Root = legacyTree(s)
	for _, p := range w.panels {
		if p.Beside != "" {
			tabBeside(s.Root, p.ID, p.Beside)
		}
	}
	return s
}
func (w *Workspace) visible(id string) bool {
	index := slices.IndexFunc(w.state.Panels, func(p PanelState) bool { return p.ID == id })
	return index >= 0 && w.state.Panels[index].Visible && !w.withdrawn[id]
}
func (w *Workspace) nextID() string {
	for {
		w.serial++
		id := fmt.Sprintf("node-%d", w.serial)
		if findNode(&w.state, id) == nil {
			return id
		}
	}
}

// Snapshot returns an independent copy of the entire layout tree.
func (w *Workspace) Snapshot() State { return cloneState(w.state) }
func cloneState(s State) State {
	s.Panels = append([]PanelState(nil), s.Panels...)
	widths, shares := map[Side]float64{}, map[string]float64{}
	for k, v := range s.Widths {
		widths[k] = v
	}
	for k, v := range s.Shares {
		shares[k] = v
	}
	s.Widths, s.Shares = widths, shares
	s.Root = cloneNode(s.Root)
	s.Floating = append([]FloatingGroup(nil), s.Floating...)
	for i := range s.Floating {
		s.Floating[i].Root = cloneNode(s.Floating[i].Root)
	}
	s.ZoomPath = append([]string(nil), s.ZoomPath...)
	s.Pins = maps.Clone(s.Pins)
	for id, pins := range s.Pins {
		s.Pins[id] = slices.Clone(pins)
	}
	return s
}

// Restore validates before changing any widgets, including cycles, duplicate
// panels, malformed splits and invalid floating geometry.
func (w *Workspace) Restore(s State) error {
	return w.restore(s, w.Transition)
}

func (w *Workspace) restore(s State, timing fluidui.Transition) error {
	if err := w.validateState(s); err != nil {
		return err
	}
	if s.Root == nil && len(s.Floating) == 0 {
		s.Root = legacyTree(s)
	}
	old := w.state
	w.state = cloneState(s)
	transition := w.Transition
	w.Transition = timing
	err := w.commit()
	w.Transition = transition
	if err != nil {
		w.state = old
		return err
	}
	w.changed()
	return nil
}
func (w *Workspace) validateState(s State) error {
	if len(s.Panels) != len(w.panels) || len(s.Widths) != 2 || len(s.Shares) != len(w.panels) {
		return fmt.Errorf("workspace state does not match registered panels")
	}
	for _, side := range []Side{Left, Right} {
		n, ok := s.Widths[side]
		if !ok || !finite(n) || n < 80 || n > 2000 {
			return fmt.Errorf("invalid workspace width for %s", side)
		}
	}
	seen := map[string]bool{}
	for _, p := range s.Panels {
		if err := w.validatePanelState(p, s, seen); err != nil {
			return err
		}
		seen[p.ID] = true
	}
	if s.Root == nil && len(s.Floating) == 0 {
		if len(s.ZoomPath) > 0 {
			return fmt.Errorf("zoom state requires a layout tree")
		}
		return nil
	}
	return validateTree(s, seen)
}
func (w *Workspace) validatePanelState(p PanelState, s State, seen map[string]bool) error {
	i := w.panelIndex(p.ID)
	if i < 0 || seen[p.ID] || !validSide(p.Side) {
		return fmt.Errorf("invalid workspace panel %q", p.ID)
	}
	if (w.panels[i].Side == Center) != (p.Side == Center) {
		return fmt.Errorf("centre marker must remain on the registered centre panel")
	}
	n, ok := s.Shares[p.ID]
	if !ok || !finite(n) || n <= 0 || n > 100 {
		return fmt.Errorf("invalid workspace share for %q", p.ID)
	}
	return nil
}

// Reset restores the initial arrangement immediately, including hidden groups.
func (w *Workspace) Reset() error {
	if w.DefaultLayout != nil {
		return w.restore(w.DefaultLayout(), fluidui.Transition{})
	}
	return w.restore(w.defaults(), fluidui.Transition{})
}
func (w *Workspace) changed() {
	if w.OnLayout != nil {
		w.OnLayout()
	}
	if w.OnChange != nil {
		w.OnChange(w.Snapshot())
	}
}

// Firm is how a workspace's panels scroll: to their ends and no further, without the
// elastic bounce of a touch screen, as an application's tool panels do.
func Firm() *fluidui.ScrollAreaOptions {
	return &fluidui.ScrollAreaOptions{HorizontalElasticity: fluidui.ScrollElasticNone, VerticalElasticity: fluidui.ScrollElasticNone}
}
