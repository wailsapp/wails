package fluidui

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// SourceListItem is one destination in a sidebar section.
type SourceListItem struct {
	ID, Title string
	Icon      lucide.Icon
}

// SourceListSection groups items under a small muted heading, like Finder's
// Favorites / iCloud / Locations.
type SourceListSection struct {
	Title string
	Items []SourceListItem
}

// SourceListProps configures NewSourceList.
type SourceListProps struct {
	Sections []SourceListSection
	Selected string  // ID of the initially selected item; default is the first item
	Width    float64 // default 232
	// OnSelect runs on the UI goroutine after the selection changes.
	OnSelect func(id string)
}

// SourceList is a macOS-style source list: tinted sidebar surface, muted section
// headings, and rows with a blue icon and a rounded selection. It collapses
// completely (as in Finder) and is toggled by SourceListToggle.
type SourceList struct {
	// Element is the sidebar to place in a Row. When collapsed it takes no space.
	Element   Element
	root      *Widget
	rows      map[string]*Widget
	order     []string
	selected  string
	collapsed bool
	onSelect  func(string)

	panel *Widget // fixed-width content that slides inside root
	width float64 // fully open width
	// Slide state: shown is the current open width; the move runs from
	// `from` to the target over slideDuration, starting at `start`.
	shown, from float64
	start       float64
	sliding     bool
	pending     bool // a toggle waits for the next step to take its start time
}

const (
	sidebarRowHeight       = 30.0
	sourceListHeaderHeight = 26.0
	sidebarSlideSeconds    = 0.28
)

// NewSourceList builds the sidebar. IDs must be unique and non-empty.
func NewSourceList(id string, p SourceListProps) (*SourceList, error) {
	if p.Width <= 0 {
		p.Width = 232
	}
	s := &SourceList{rows: map[string]*Widget{}, onSelect: p.OnSelect, width: p.Width, shown: p.Width}
	var children []Element
	for si, section := range p.Sections {
		if section.Title != "" {
			children = append(children, sourceListHeader(fmt.Sprintf("%s::section:%d", id, si), section.Title))
		}
		for _, item := range section.Items {
			if item.ID == "" || s.rows[item.ID] != nil {
				return nil, fmt.Errorf("sidebar item ID %q is empty or repeated", item.ID)
			}
			item := item
			row := idNewButton(id+"::item:"+item.ID, item.Title, ButtonProps{Variant: Ghost, OnClick: func() { s.Select(item.ID) }}).
				WithFlex(FlexStyle{Height: Px(sidebarRowHeight), NoShrink: true, Width: Percent(100)})
			row.Widget.PaintControl = func(r *Renderer, w *Widget, st ControlState) bool {
				return paintSourceListRow(r, w, st, item.Icon, item.ID == s.selected)
			}
			s.rows[item.ID] = row.Widget
			s.order = append(s.order, item.ID)
			children = append(children, row)
		}
	}
	if len(s.order) == 0 {
		return nil, fmt.Errorf("sidebar needs at least one item")
	}
	s.selected = p.Selected
	if s.rows[s.selected] == nil {
		s.selected = s.order[0]
	}
	list := idNewFlex(id+"::list", FlexStyle{Direction: Column, Gap: 2, Padding: Edges{Top: 14, Right: 10, Bottom: 12, Left: 10}}, children...)
	scroll := idNewScrollArea(id+"::scroll", ScrollAreaProps{}, list).WithFlex(FlexStyle{Grow: 1, Width: Percent(100), MinHeight: Px(0)})
	// The panel keeps its full width while the outer root grows and shrinks, so
	// opening slides the sidebar in from the edge instead of squeezing its rows.
	panel := idNewFlex(id+"::panel", FlexStyle{Direction: Column, Width: Px(p.Width), Height: Percent(100), NoShrink: true}, scroll)
	root := idNewFlex(id, FlexStyle{Direction: Row, Width: Px(p.Width), Height: Percent(100), NoShrink: true}, panel)
	root.Widget.OnStep = s.step
	root.Widget.OnStepPending = func() bool { return s.sliding || s.pending }
	s.panel = panel.Widget
	s.panel.TransformTransition = &Transition{} // the slide already eases; a tween would trail the edge
	root.Widget.Paint = func(r *Renderer, b Rect) {
		t := r.Theme
		r.Fill(b, 0, workspaceMix(t.Sidebar, t.Muted, .5))
		r.Fill(Rect{X: b.X + b.W - 1, Y: b.Y, W: 1, H: b.H}, 0, t.SidebarBorder)
	}
	s.root = root.Widget
	s.Element = root
	return s, nil
}

// Selected is the ID of the selected item.
func (s *SourceList) Selected() string { return s.selected }

// Collapsed reports whether the sidebar is hidden.
func (s *SourceList) Collapsed() bool { return s.collapsed }

// Select selects an item and calls OnSelect when the selection changed.
func (s *SourceList) Select(id string) {
	if s.rows[id] == nil || id == s.selected {
		return
	}
	s.selected = id
	if s.onSelect != nil {
		s.onSelect(id)
	}
}

// SetCollapsed hides or shows the whole sidebar.
func (s *SourceList) SetCollapsed(collapsed bool) {
	if s.collapsed == collapsed {
		return
	}
	s.collapsed = collapsed
	s.from = s.shown
	s.root.Hidden = false // visible for the whole slide
	s.sliding, s.pending = true, true
}

// step advances the slide. Width changes go through flex layout every frame,
// so the content beside the sidebar reflows with it and never sits underneath.
func (s *SourceList) step(u *UI, _ *Widget) bool {
	if !s.sliding {
		return false
	}
	if s.pending {
		s.start, s.pending = u.AnimationTime, false
	}
	target := s.width
	if s.collapsed {
		target = 0
	}
	progress := 1.0
	if !u.ReducedMotion && sidebarSlideSeconds > 0 {
		progress = animations.Apply(animations.EaseOut, (u.AnimationTime-s.start)/sidebarSlideSeconds)
		if u.AnimationTime <= s.start && u.AnimationTime == 0 {
			progress = 1 // headless hosts have no clock
		}
	}
	if u.AnimationTime-s.start >= sidebarSlideSeconds {
		progress = 1
	}
	s.shown = s.from + (target-s.from)*progress
	if progress >= 1 {
		s.shown, s.sliding = target, false
		s.root.Hidden = s.collapsed
	}
	s.root.Flex.Width = Px(s.shown)
	u.SnapLayout() // the content must follow the moving edge in real time, not tween after it
	s.panel.Transform = nil
	if s.shown < s.width {
		s.panel.Transform = &Transform{X: s.shown - s.width}
	}
	return true
}

// Toggle collapses or expands the sidebar.
func (s *SourceList) Toggle() { s.SetCollapsed(!s.collapsed) }

// SourceListLayout places a sidebar beside its content in a full-size row. The
// sidebar's width changes every frame while it slides, so the content's own
// layout tween is turned off: left on, the content would trail the moving edge
// and the sidebar would pass over it.
func SourceListLayout(sidebar *SourceList, content Element) Element {
	return idSourceListLayout(placeholderID(), sidebar, content)
}

// idSourceListLayout is SourceListLayout with the ID it is given.
func idSourceListLayout(id string, sidebar *SourceList, content Element) Element {
	content.Widget.LayoutTransition = &Transition{}
	sidebar.root.LayoutTransition = &Transition{}
	sidebar.panel.LayoutTransition = &Transition{}
	return idNewFlex(id, FlexStyle{Direction: Row, Width: Percent(100), Height: Percent(100)}, sidebar.Element, content)
}

// SourceListToggle is the macOS sidebar button (the "sidebar.left" glyph) for a
// toolbar. It toggles sidebar and is available to keyboard users as a button.
func SourceListToggle(sidebar *SourceList) Element {
	return idSourceListToggle(placeholderID(), sidebar)
}

// idSourceListToggle is SourceListToggle with the ID it is given.
func idSourceListToggle(id string, sidebar *SourceList) Element {
	b := idNewButton(id, "", ButtonProps{Variant: Ghost, OnClick: sidebar.Toggle}).
		WithFlex(FlexStyle{Width: Px(34), Height: Px(30), NoShrink: true})
	b.Widget.Tooltip = "Show or hide the sidebar"
	b.Widget.PaintControl = func(r *Renderer, w *Widget, s ControlState) bool {
		t := r.Theme
		ink := t.MutedForeground
		if s.Hovered || s.Pressed || s.Focused {
			fill := workspaceMix(t.Foreground, t.Background, .92)
			if s.Pressed {
				fill = workspaceMix(t.Foreground, t.Background, .85)
			}
			r.Fill(w.Bounds, 6, fill)
			ink = t.Foreground
		}
		_ = r.DrawIcon(w.Bounds.Inset(6), lucide.PanelLeft, IconOptions{Color: ink, StrokeWidth: 1.75})
		return true
	}
	return b
}

func sourceListHeader(id, title string) Element {
	e := idNewCustom(id, func(r *Renderer, b Rect) {
		r.Text(Rect{X: b.X + 8, Y: b.Y + 6, W: b.W - 16, H: b.H - 6}, title, 11, 600, r.Theme.MutedForeground, false)
	})
	e.Widget.Flex = &FlexStyle{Height: Px(sourceListHeaderHeight), Width: Percent(100), NoShrink: true}
	return e
}

// paintSourceListRow draws the Finder-style row: blue icon, 13 pt label, and a
// rounded tint when selected (a lighter one on hover).
func paintSourceListRow(r *Renderer, w *Widget, s ControlState, icon lucide.Icon, selected bool) bool {
	t := r.Theme
	b := w.Bounds
	blue := workspaceAccent(t)
	switch {
	case selected:
		r.Fill(b, 7, workspaceMix(workspaceMix(t.Sidebar, t.Muted, .5), blue, .22))
	case s.Hovered || s.Pressed:
		r.Fill(b, 7, workspaceMix(workspaceMix(t.Sidebar, t.Muted, .5), t.Foreground, .06))
	}
	if s.Focused {
		r.Border(b, 7, 2, t.Ring)
	}
	x := b.X + 9
	if icon.Valid() {
		_ = r.DrawIcon(Rect{X: x, Y: b.Y + (b.H-16)/2, W: 16, H: 16}, icon, IconOptions{Color: blue, StrokeWidth: 1.75})
		x += 16 + 9
	}
	weight := 400
	if selected {
		weight = 500
	}
	r.Text(Rect{X: x, Y: b.Y, W: b.X + b.W - x - 6, H: b.H}, w.Text, 13, weight, t.Foreground, false)
	return true
}
