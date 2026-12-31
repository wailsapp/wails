package fluidui

import (
	"fmt"
	"math"
	"slices"
)

// MessageScrollerOptions configures a vertical history of retained Elements.
// The default starts at the top. Follow starts at the latest message and follows
// incoming content until the reader scrolls away; reaching the tail resumes it.
// Gap defaults to 12 logical pixels and TailThreshold defaults to 2.
type MessageScrollerOptions struct {
	ID, Parent    string
	Bounds        Rect
	Flex          *FlexStyle
	Gap           float64
	Padding       Edges
	Follow        bool
	TailThreshold float64
	// MaxWidth caps the message column, centred in the scroller, so lines stay
	// readable in a wide window. Padding is inside it; the scroll area and its
	// scroll bar still span the full width. Zero means no cap.
	MaxWidth float64
	Messages []Element
	OnChange func(MessageScrollerState)
}

type MessageScrollerState struct {
	MessageIDs                         []string
	Offset                             ScrollOffset
	ContentHeight, ViewportHeight      float64
	FollowEnabled, Following, AtLatest bool
	Unseen                             int
}

// MessageScroller anchors reflow to the first visible message. Prepending
// history and resizing therefore preserve the reader's position instead of
// anchoring every reflow to the bottom. Call UI.Layout after changing content.
type MessageScroller struct {
	ui                                  *UI
	root, viewport, content             *Widget
	messages                            []string
	laidOut                             map[string]bool
	followEnabled, following            bool
	initialized, inLayout, programmatic bool
	pending, latest                     bool
	// away means the reader scrolled towards older messages and has not come
	// back to the very end. It stops following even inside the tail
	// threshold, so a slow swipe up is not snapped back a pixel at a time.
	away           bool
	lastY          float64
	target, anchor string
	anchorY        float64
	savedOffset    ScrollOffset
	// before and beforeAxis are the vertical offset and motion ahead of the layout, which
	// clamps them.
	before     float64
	beforeAxis scrollAxis
	threshold  float64
	unseen     int
	onChange   func(MessageScrollerState)
	lastState  MessageScrollerState
}

func (ui *UI) AddMessageScroller(options MessageScrollerOptions) (*MessageScroller, error) {
	return addMounted[*MessageScroller](ui, idNewMessageScroller(options.ID, options))
}

// NewMessageScroller is a conversation that keeps the reader's place as messages
// arrive. Options.ID is replaced by id. Use Into to reach its *MessageScroller.
func NewMessageScroller(options MessageScrollerOptions) Element {
	return idNewMessageScroller(placeholderID(), options)
}

// idNewMessageScroller is NewMessageScroller with the ID it is given.
func idNewMessageScroller(id string, options MessageScrollerOptions) Element {
	if id == "" {
		return failedElement(id, fmt.Errorf("message scroller requires an ID"))
	}
	if !finite(options.Gap) || options.Gap < 0 || !finite(options.TailThreshold) || options.TailThreshold < 0 || !finite(options.MaxWidth) || options.MaxWidth < 0 {
		return failedElement(id, fmt.Errorf("message gap, tail threshold and max width must be finite and nonnegative"))
	}
	gap, threshold := options.Gap, options.TailThreshold
	if gap == 0 {
		gap = 12
	}
	if threshold == 0 {
		threshold = 2
	}
	style := FlexStyle{Direction: Column, Width: Percent(100)}
	if options.Flex != nil {
		style = *options.Flex
		style.Direction = Column
	}
	s := &MessageScroller{ui: unmounted, followEnabled: options.Follow, following: options.Follow, threshold: threshold,
		laidOut: map[string]bool{}, onChange: options.OnChange}
	s.root = &Widget{ID: id, Parent: options.Parent, Kind: FlexKind, Bounds: options.Bounds, Flex: &style}
	s.root.component = &componentHooks{beforeLayout: func(*UI, *Widget) { s.beforeLayout() }, afterLayout: func(*UI, *Widget) { s.afterLayout() }}
	s.viewport = &Widget{ID: id + "::viewport", Parent: id, Kind: ScrollAreaKind, Bounds: Rect{W: 320, H: 320},
		Flex: &FlexStyle{Width: Percent(100), Grow: 1, Basis: Px(0), MinHeight: Px(40)}, OnEvent: func(e Event) {
			if e.Type == Scroll {
				s.scrolled()
			}
		}}
	s.content = &Widget{ID: id + "::content", Parent: s.viewport.ID, Kind: FlexKind,
		Flex: &FlexStyle{Direction: Column, Width: Percent(100), Gap: gap, Padding: options.Padding}}
	inner := Element{Widget: s.content}
	if options.MaxWidth > 0 {
		// A scroll area places its child at the start, so a full-width row
		// centres the capped column.
		s.content.Flex.MaxWidth = Px(options.MaxWidth)
		s.content.Parent = id + "::track"
		inner = Element{Widget: &Widget{ID: id + "::track", Parent: s.viewport.ID, Kind: FlexKind,
			Flex: &FlexStyle{Direction: Row, Width: Percent(100), Justify: JustifyCenter}}, Children: []Element{inner}}
	}
	tree := Element{Widget: s.root, Children: []Element{{Widget: s.viewport, Children: []Element{inner}}}}
	return mounted(tree, s, func(ui *UI) { s.ui = ui }, func(*UI) error { return s.Append(options.Messages...) })
}

func (s *MessageScroller) Root() *Widget { return s.root }

func (s *MessageScroller) alive() error {
	if s.ui.byID[s.root.ID] != s.root || s.ui.byID[s.content.ID] != s.content {
		return fmt.Errorf("message scroller %q has been removed", s.root.ID)
	}
	return nil
}

func (s *MessageScroller) Append(messages ...Element) error  { return s.add(false, messages) }
func (s *MessageScroller) Prepend(messages ...Element) error { return s.add(true, messages) }

func (s *MessageScroller) add(prepend bool, messages []Element) error {
	if err := s.alive(); err != nil {
		return err
	}
	if len(messages) == 0 {
		return nil
	}
	// Validate ownership before adjusting any root. AddTree validates all nested
	// IDs and generated children transactionally before registering the batch.
	var entries []elementEntry
	if err := flattenElements(messages, s.content.ID, &entries, map[*Widget]bool{}); err != nil {
		return err
	}
	parents, styles := make([]string, len(messages)), make([]*FlexStyle, len(messages))
	for i, element := range messages {
		w := element.Widget
		parents[i], styles[i] = w.Parent, w.Flex
		style := flexStyle(w)
		style.NoShrink, style.Order = true, 0
		w.Parent, w.Flex = s.content.ID, &style
	}
	start := len(s.ui.widgets)
	if err := s.ui.AddTree(messages...); err != nil {
		for i, element := range messages {
			element.Widget.Parent, element.Widget.Flex = parents[i], styles[i]
		}
		return err
	}
	if !s.pending {
		s.captureAnchor()
	}
	ids := make([]string, 0, len(messages))
	for _, element := range messages {
		ids = append(ids, element.Widget.ID)
	}
	if prepend {
		// Insertion order is also keyboard order. Move whole new subtrees ahead
		// of existing history, without changing any unrelated widget's order.
		insert := start
		if len(s.messages) > 0 {
			for i, w := range s.ui.widgets[:start] {
				if w.ID == s.messages[0] {
					insert = i
					break
				}
			}
		}
		added := slices.Clone(s.ui.widgets[start:])
		s.ui.widgets = append(s.ui.widgets[:start], make([]*Widget, len(added))...)
		copy(s.ui.widgets[insert+len(added):], s.ui.widgets[insert:start])
		copy(s.ui.widgets[insert:], added)
		s.ui.widgetsGen++
		s.messages = append(ids, s.messages...)
	} else {
		s.messages = append(s.messages, ids...)
		if s.initialized && !s.following {
			s.unseen += len(ids)
		}
	}
	s.pending = true
	return nil
}

func (s *MessageScroller) maximum() float64 {
	_, height := s.ui.scrollExtent(s.viewport)
	return max(0, height-s.ui.scrollViewport(s.viewport).H)
}

func (s *MessageScroller) atLatest() bool {
	return s.viewport.ScrollY >= s.maximum()-s.threshold
}

func (s *MessageScroller) captureAnchor() {
	s.anchor = ""
	s.savedOffset = ScrollOffset{s.viewport.ScrollX, s.viewport.ScrollY}
	if !s.initialized {
		return
	}
	view := s.ui.scrollViewport(s.viewport)
	for _, id := range s.messages {
		w := s.ui.byID[id]
		if w == nil || !s.laidOut[id] {
			continue
		}
		b := s.ui.worldBounds(w)
		b.Y += scrollVisualOffset(s.viewport).Y - s.viewport.ScrollY
		// Position first: visible walks up the tree, and in a long history
		// almost every message is out of view.
		if b.H > 0 && b.Y+b.H > view.Y && b.Y < view.Y+view.H && s.ui.visible(w) {
			s.anchor, s.anchorY = id, b.Y-view.Y
			return
		}
	}
}

func (s *MessageScroller) beforeLayout() {
	// Ignore clamping Scroll events from the enclosing layout pass. A viewport
	// resize must not be mistaken for the reader explicitly returning to tail.
	s.inLayout = true
	s.before, s.beforeAxis = s.viewport.ScrollY, scrollAxis{}
	if m := s.viewport.scrollMotion; m != nil {
		s.beforeAxis = m.y
	}
	if !s.pending {
		s.captureAnchor()
	}
}

func (s *MessageScroller) afterLayout() {
	x, y := s.savedOffset.X, s.savedOffset.Y
	switch {
	case s.target != "":
		if w := s.ui.byID[s.target]; w != nil {
			y = s.contentY(w)
		}
	case s.latest || s.following || !s.initialized && s.followEnabled:
		y = s.maximum()
	case s.anchor != "":
		if w := s.ui.byID[s.anchor]; w != nil && s.ui.visible(w) {
			s.keepPlace(s.contentY(w) - s.anchorY)
			x, y = s.viewport.ScrollX, s.viewport.ScrollY
		}
	}
	s.scrollTo(x, y)
	s.initialized, s.inLayout = true, false
	s.pending, s.latest, s.target, s.anchor = false, false, "", ""
	s.lastY = s.viewport.ScrollY
	s.following = s.followEnabled && s.atLatest() && !s.away
	if s.atLatest() {
		s.unseen = 0
	}
	clear(s.laidOut)
	alive := s.messages[:0]
	for _, id := range s.messages {
		if w := s.ui.byID[id]; w != nil && w.Parent == s.content.ID {
			alive = append(alive, id)
			s.laidOut[id] = true
		}
	}
	s.messages = alive
	s.notify()
}

func (s *MessageScroller) contentY(w *Widget) float64 {
	return s.ui.worldBounds(w).Y - s.ui.scrollViewport(s.viewport).Y + scrollVisualOffset(s.viewport).Y
}

// scrollTo moves the viewport. Re-anchoring where the reader already is does
// nothing: a programmatic scroll ends the gesture that owns the viewport, and
// layout runs between the events of a trackpad swipe, so moving in place would
// cut the swipe short after its first event.
func (s *MessageScroller) scrollTo(x, y float64) {
	limits := s.ui.scrollLimits(s.viewport)
	x, y = clamp(x, 0, limits.X), clamp(y, 0, limits.Y)
	if math.Abs(x-s.viewport.ScrollX) < 0.5 && math.Abs(y-s.viewport.ScrollY) < 0.5 {
		return
	}
	s.programmatic = true
	defer func() { s.programmatic = false }()
	_ = s.ui.ScrollTo(s.viewport.ID, x, y)
}

// keepPlace moves the viewport along with content that changed above the reader, to y. The
// destination of a scroll in progress moves by the same amount, so that its gesture and
// velocity go on, as in restoreResizeScrollAnchors. A pull past an edge that new content
// moved away becomes a part of the scroll, or the pull would take all that follows.
func (s *MessageScroller) keepPlace(y float64) {
	w, limits := s.viewport, s.ui.scrollLimits(s.viewport)
	previous := ScrollOffset{w.ScrollX, w.ScrollY}
	from, axis := s.before, s.beforeAxis
	m := w.scrollMotion
	// Layout has clamped both to the new content already. If that does not explain where
	// they are, a layout callback scrolled.
	if w.ScrollY != clamp(from, 0, limits.Y) || m != nil && m.y.target != clamp(axis.target, 0, limits.Y) {
		from = w.ScrollY
		if m != nil {
			axis = m.y
		}
	}
	if y = clamp(y, 0, limits.Y); math.Abs(y-from) < 0.5 {
		y = clamp(from, 0, limits.Y)
	}
	w.ScrollY = y
	if m != nil {
		axis.target += y - from
		if axis.over < 0 && axis.target >= 0.5 || axis.over > 0 && axis.target <= limits.Y-0.5 {
			w.ScrollY = clamp(y+axis.over, 0, limits.Y)
			axis = scrollAxis{target: axis.target + axis.over, velocity: axis.velocity}
			m.refreshing = false
		}
		m.y = axis
	}
	s.ui.clampScroll(w)
	s.ui.publishScroll(w, previous)
}

func (s *MessageScroller) scrolled() {
	if s.inLayout || s.programmatic {
		return
	}
	y := s.viewport.ScrollY
	switch {
	case s.maximum()-y < 0.5:
		s.away = false
	case y < s.lastY-0.01:
		s.away = true
	}
	s.lastY = y
	s.following = s.followEnabled && s.atLatest() && !s.away
	if s.atLatest() {
		s.unseen = 0
	}
	s.latest, s.target = false, ""
	s.captureAnchor()
	s.pending = true
	s.notify()
}

// SetFollow enables or disables following. Enabling explicitly moves to latest;
// disabling leaves the current reading position unchanged.
func (s *MessageScroller) SetFollow(enabled bool) {
	if s.alive() != nil {
		return
	}
	s.followEnabled, s.following = enabled, false
	if enabled {
		s.JumpToLatest()
		return
	}
	s.latest = false
	s.notify()
}

func (s *MessageScroller) JumpToLatest() {
	if s.alive() != nil {
		return
	}
	s.followEnabled, s.following, s.latest, s.away = true, true, true, false
	s.target, s.unseen = "", 0
	if s.initialized {
		s.scrollTo(s.viewport.ScrollX, s.maximum())
	}
	s.notify()
}

// ScrollToMessage aligns the message's top with the viewport when possible.
// The request also survives an upcoming layout after append or prepend.
func (s *MessageScroller) ScrollToMessage(id string) error {
	if err := s.alive(); err != nil {
		return err
	}
	w := s.ui.byID[id]
	if w == nil || !slices.Contains(s.messages, id) {
		return fmt.Errorf("unknown message %q", id)
	}
	s.target, s.latest, s.following = id, false, false
	if s.initialized && s.laidOut[id] {
		s.scrollTo(s.viewport.ScrollX, s.contentY(w))
	}
	s.notify()
	return nil
}

func (s *MessageScroller) State() MessageScrollerState {
	state := s.state()
	state.MessageIDs = slices.Clone(state.MessageIDs)
	return state
}

// state is State sharing the scroller's own list of IDs, for comparison only.
func (s *MessageScroller) state() MessageScrollerState {
	_, height := s.ui.scrollExtent(s.viewport)
	return MessageScrollerState{MessageIDs: s.messages, Offset: ScrollOffset{s.viewport.ScrollX, s.viewport.ScrollY},
		ContentHeight: height, ViewportHeight: s.ui.scrollViewport(s.viewport).H,
		FollowEnabled: s.followEnabled, Following: s.following, AtLatest: s.atLatest(), Unseen: s.unseen}
}

func (s *MessageScroller) notify() {
	state, previous := s.state(), s.lastState
	if slices.Equal(state.MessageIDs, previous.MessageIDs) && state.Offset == previous.Offset &&
		state.ContentHeight == previous.ContentHeight && state.ViewportHeight == previous.ViewportHeight &&
		state.FollowEnabled == previous.FollowEnabled && state.Following == previous.Following && state.AtLatest == previous.AtLatest && state.Unseen == previous.Unseen {
		return
	}
	s.lastState = state
	s.lastState.MessageIDs = slices.Clone(state.MessageIDs)
	if s.onChange != nil {
		state.MessageIDs = slices.Clone(state.MessageIDs)
		s.onChange(state)
	}
}
