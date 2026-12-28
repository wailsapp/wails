package fluidui

import (
	"fmt"
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// CardStackCard is one retained card. ID is optional; an empty ID becomes
// "<stack-id>::card:<index>". Title and Description are painted above Content
// and also form the card's accessible label and description.
type CardStackCard struct {
	ID, Title, Description string
	Content                []Element
}

// CardStackProps configures a stack of ordered cards. The active card is the
// only interactive card; its neighbours remain visible behind it for context.
//
// Depth is the number of cards visible behind the active card. Zero uses the
// default of 3; a negative value shows only the active card. Cards are clamped
// to the available count. Height defaults to 240 logical pixels.
//
// Navigation wraps with Loop. Without it, Next and Previous stop at the ends.
// Motion defaults to a 220ms ease-out transform; ReducedMotion snaps instead.
// Controls can be hidden while keyboard and swipe navigation remain available.
type CardStackProps struct {
	Label         string
	Active        int
	Depth         int
	Height        float64
	Loop          bool
	HideControls  bool
	ReducedMotion bool
	Motion        *Transition
	OnChange      func(CardStackState)
}

// CardStackState describes the active position and navigation availability.
type CardStackState struct {
	Index, Count         int
	ActiveID, Title      string
	CanPrevious, CanNext bool
}

// CardStack is a retained card stack. Change it through its methods on the UI
// goroutine; Element mounts the stack.
const cardStackPeek = 6.

type CardStack struct {
	element Element
	root    *Widget
	cards   []*Widget
	ids     []string
	titles  []string
	props   CardStackProps
	active  int

	previous, next *Widget
	position       *Widget
	controls       *Widget
	content        [][]*Widget
	contentInert   [][]bool
	transition     Transition
	focused        bool
	dragStart      float64
	dragging       bool
}

// NewCardStack composes retained flex cards with a focusable stack root. The
// root exposes the active position and label as a group. Each visible card is
// a labelled group; its title and description text are omitted from the
// accessibility tree so labels are not repeated.
//
// Keyboard: Left/Up and Right/Down move between cards, Home/End jump to an end.
// Pointer: dragging the active card horizontally switches cards, and pressing
// a card behind the active one brings it forward. The generated previous and
// next controls provide ordinary button activation, including accessibility
// actions. Generated IDs are "<id>::card:<index>", "<id>::previous",
// "<id>::next", "<id>::position", "<id>::controls" and "<id>::focus-ring".
// Use Into to reach its *CardStack.
func NewCardStack(props CardStackProps, cards ...CardStackCard) Element {
	return idNewCardStack(placeholderID(), props, cards...)
}

// idNewCardStack is NewCardStack with the ID it is given.
func idNewCardStack(id string, props CardStackProps, cards ...CardStackCard) Element {
	s := &CardStack{props: props, transition: Transition{Duration: .22, Easing: EaseOut}}
	if props.Motion != nil {
		s.transition = *props.Motion
	}
	if props.ReducedMotion {
		s.transition = Transition{}
	}
	height := props.Height
	if height <= 0 {
		height = 240
	}
	s.setTitles(cards)
	s.normalizeActive(props.Active, len(cards))
	inset := float64(s.depth()) * cardStackPeek
	s.ids = make([]string, len(cards))
	children := make([]Element, 0, len(cards)+3)
	for i, card := range cards {
		cardID := card.ID
		if cardID == "" {
			cardID = fmt.Sprintf("%s::card:%d", id, i)
		}
		s.ids[i] = cardID
		title := s.titles[i]
		description := card.Description
		element := idNewFlex(cardID, FlexStyle{
			Direction: Column, Gap: 8,
			Padding:  Edges{Left: 18, Right: 18, Top: 18, Bottom: 58},
			Position: Absolute,
			Left:     Px(0), Right: Px(0), Top: Px(inset), Bottom: Px(inset),
		})
		if card.Title != "" {
			heading := idNewText(cardID+"::title", card.Title, TextProps{Size: 16, Weight: 600, Truncate: true})
			heading.Widget.Accessibility = &AccessibilityOptions{Role: AccessibilityPresentation}
			element = element.WithChildren(heading)
		}
		if card.Description != "" {
			caption := caption(cardID+"::description", card.Description)
			caption.Widget.Accessibility = &AccessibilityOptions{Role: AccessibilityPresentation}
			element = element.WithChildren(caption)
		}
		element = element.WithChildren(card.Content...)
		roots := make([]*Widget, 0, len(card.Content))
		inert := make([]bool, 0, len(card.Content))
		for _, child := range card.Content {
			if child.Widget != nil {
				roots = append(roots, child.Widget)
				inert = append(inert, child.Widget.Inert)
			}
		}
		s.content = append(s.content, roots)
		s.contentInert = append(s.contentInert, inert)
		element.Widget.Accessibility = &AccessibilityOptions{Role: AccessibilityGroup, Label: &title, Description: description}
		index := i
		element.Widget.OnPointer = func(event PointerEvent) bool { return s.cardPointer(index, event) }
		element.Widget.OnEvent = func(event Event) {
			switch event.Type {
			case Focus:
				s.focused = true
			case Blur:
				s.focused = false
			}
		}
		element.Widget.PaintsPanel = true
		element.Widget.Paint = func(r *Renderer, bounds Rect) { paintCardStackCard(r, bounds, s.active == index) }
		s.cards = append(s.cards, element.Widget)
		children = append(children, element)
	}

	ring := idNewCustom(id+"::focus-ring", func(r *Renderer, bounds Rect) {
		if s.focused {
			r.Border(bounds.Inset(1), 13, 2, r.Theme.Ring)
		}
	})
	ring.Widget.Flex = &FlexStyle{Position: Absolute, Left: Px(0), Right: Px(0), Top: Px(0), Bottom: Px(0), Order: 1500}

	s.previous = idNewButton(id+"::previous", "Previous card", ButtonProps{Variant: Ghost, OnClick: func() { s.Previous() }, Icons: IconSlots{Leading: lucide.ArrowLeft}, IconOnly: true}).Widget
	s.next = idNewButton(id+"::next", "Next card", ButtonProps{Variant: Ghost, OnClick: func() { s.Next() }, Icons: IconSlots{Leading: lucide.ArrowRight}, IconOnly: true}).Widget
	s.position = caption(id+"::position", "").Widget
	s.position.Flex = &FlexStyle{MinWidth: TextPx(28), Height: TextPx(28), Margin: Edges{Right: 6}, NoShrink: true}
	controls := idNewFlex(id+"::controls", FlexStyle{
		Position: Absolute, Right: Px(12), Bottom: Px(12),
		// The count has the room on its left that the arrows have inside their buttons.
		AlignItems: AlignCenter, Gap: 2, Padding: Edges{Top: 2, Right: 2, Bottom: 2, Left: 12}, Height: TextPx(36), NoShrink: true,
	}, Element{Widget: s.position}, Element{Widget: s.previous}, Element{Widget: s.next})
	controls.Widget.Flex.Order = 2000
	controls.Widget.Hidden = props.HideControls
	s.controls = controls.Widget
	controls.Widget.Accessibility = &AccessibilityOptions{Role: AccessibilityPresentation}
	controls.Widget.Paint = func(r *Renderer, bounds Rect) {
		r.Fill(bounds, 8, mixInk(r.Theme.Card, r.Theme.Background, .18))
		r.Border(bounds, 8, 1, r.Theme.Border)
	}

	children = append(children, ring, controls)
	root := idNewFlex(id, FlexStyle{Direction: Column, Width: Percent(100), Height: Px(height), MinWidth: Px(0), NoShrink: true}, children...)
	root.Widget.Accessibility = &AccessibilityOptions{
		Role:        AccessibilityGroup,
		Description: "Use the Left and Right arrow keys, drag the active card, or use the previous and next buttons to browse cards.",
	}
	root.Widget.OnKey = s.key
	root.Widget.OnEvent = func(event Event) {
		switch event.Type {
		case Focus:
			s.focused = true
		case Blur:
			s.focused = false
		}
	}
	s.root = root.Widget
	s.element = root
	s.apply()
	return mounted(root, s, nil, nil)
}

func (s *CardStack) setTitles(cards []CardStackCard) {
	s.titles = make([]string, len(cards))
	for i, card := range cards {
		if card.Title != "" {
			s.titles[i] = card.Title
		} else {
			s.titles[i] = fmt.Sprintf("Card %d", i+1)
		}
	}
}

func (s *CardStack) normalizeActive(active, count int) {
	if count == 0 {
		s.active = 0
		return
	}
	if s.props.Loop {
		s.active = (active%count + count) % count
		return
	}
	s.active = min(max(0, active), count-1)
}

// Active returns the zero-based active card index.
func (s *CardStack) Active() int { return s.active }

// State returns the current position and navigation availability.
func (s *CardStack) State() CardStackState {
	state := CardStackState{Index: s.active, Count: len(s.cards)}
	if state.Count > 0 {
		state.ActiveID = s.ids[s.active]
		state.Title = s.titles[s.active]
	}
	state.CanPrevious = state.Count > 1 && (s.props.Loop || s.active > 0)
	state.CanNext = state.Count > 1 && (s.props.Loop || s.active < state.Count-1)
	return state
}

// SetActive selects a card and reports whether the active position changed.
// Without Loop, the index is clamped to the available range.
func (s *CardStack) SetActive(index int) bool {
	if len(s.cards) == 0 {
		return false
	}
	if s.props.Loop {
		index = (index%len(s.cards) + len(s.cards)) % len(s.cards)
	} else {
		index = min(max(0, index), len(s.cards)-1)
	}
	if index == s.active {
		return false
	}
	s.active = index
	s.apply()
	if s.props.OnChange != nil {
		s.props.OnChange(s.State())
	}
	return true
}

// Next selects the following card. It reports whether the position changed.
func (s *CardStack) Next() bool {
	if len(s.cards) == 0 || !s.props.Loop && s.active == len(s.cards)-1 {
		return false
	}
	return s.SetActive(s.active + 1)
}

// Previous selects the preceding card. It reports whether the position changed.
func (s *CardStack) Previous() bool {
	if len(s.cards) == 0 || !s.props.Loop && s.active == 0 {
		return false
	}
	return s.SetActive(s.active - 1)
}

func (s *CardStack) key(key Key, mods Modifiers) bool {
	if mods.Control || mods.Meta || mods.Alt {
		return false
	}
	previous, next := KeyLeft, KeyRight
	if s.root.Direction == RightToLeft {
		previous, next = next, previous
	}
	switch key {
	case previous, KeyUp:
		return s.Previous()
	case next, KeyDown:
		return s.Next()
	case KeyHome:
		return s.SetActive(0)
	case KeyEnd:
		return s.SetActive(len(s.cards) - 1)
	}
	return false
}

func (s *CardStack) cardPointer(index int, event PointerEvent) bool {
	switch event.Phase {
	case PointerPress:
		if index != s.active {
			s.SetActive(index)
			return true
		}
		s.dragging, s.dragStart = true, event.X
		return true
	case PointerMove:
		return s.dragging
	case PointerRelease:
		if !s.dragging {
			return true
		}
		s.dragging = false
		switch distance := event.X - s.dragStart; {
		case distance <= -48:
			s.Next()
		case distance >= 48:
			s.Previous()
		}
		return true
	case PointerCancel:
		s.dragging = false
		return true
	}
	return false
}

func (s *CardStack) depth() int {
	depth := s.props.Depth
	if depth == 0 {
		depth = 3
	}
	return min(max(0, depth), max(0, len(s.cards)-1))
}

// slot returns a card's distance behind the active card, whether it sits above
// (-1) or below (+1), and whether Depth makes it visible.
func (s *CardStack) slot(index, count, depth int) (distance, direction int, visible bool) {
	if index == s.active {
		return 0, 0, true
	}
	if s.props.Loop && count > 1 {
		forward := (index - s.active + count) % count
		backward := (s.active - index + count) % count
		if forward <= backward {
			distance, direction = forward, -1
		} else {
			distance, direction = backward, 1
		}
	} else if index > s.active {
		distance, direction = index-s.active, -1
	} else {
		distance, direction = s.active-index, 1
	}
	return distance, direction, distance <= depth
}

func (s *CardStack) apply() {
	count, depth := len(s.cards), s.depth()
	for i, card := range s.cards {
		distance, direction, visible := s.slot(i, count, depth)
		card.Hidden = !visible
		scale := max(.55, 1-.045*float64(distance))
		originY, offset := .5, 0.
		if distance > 0 {
			if direction < 0 {
				originY, offset = 0, -cardStackPeek*float64(distance)
			} else {
				originY, offset = 1, cardStackPeek*float64(distance)
			}
		}
		card.Transform = &Transform{
			Y: offset, ScaleX: scale, ScaleY: scale,
			OriginX: .5, OriginY: originY,
		}
		card.TransformTransition = &s.transition
		card.Flex.Order = 1000 - distance
		for j, widget := range s.content[i] {
			widget.Inert = s.contentInert[i][j] || i != s.active
		}
	}
	if s.root == nil {
		return
	}
	label := s.accessibilityLabel()
	s.root.Accessibility.Label = &label
	state := s.State()
	s.previous.Disabled = !state.CanPrevious
	s.next.Disabled = !state.CanNext
	if count == 0 {
		s.position.Text = ""
		s.position.Hidden = true
		s.controls.Hidden = true
	} else {
		s.controls.Hidden = s.props.HideControls
		s.position.Text = fmt.Sprintf("%d / %d", s.active+1, count)
		s.position.Hidden = false
	}
}

func (s *CardStack) accessibilityLabel() string {
	label := s.props.Label
	if label == "" {
		label = "Card stack"
	}
	if len(s.cards) == 0 {
		return label + ", no cards"
	}
	return fmt.Sprintf("%s, card %d of %d: %s", label, s.active+1, len(s.cards), s.titles[s.active])
}

func paintCardStackCard(r *Renderer, bounds Rect, active bool) {
	fill, edge := mixInk(r.Theme.Card, r.Theme.Background, .18), mixInk(r.Theme.Border, r.Theme.Background, .30)
	if active {
		fill, edge = r.Theme.Card, r.Theme.Border
	}
	r.Shadow(Rect{X: bounds.X, Y: bounds.Y + 1, W: bounds.W, H: bounds.H}, 10, 4, color.NRGBA{A: 18})
	r.Fill(bounds, 10, fill)
	r.Border(bounds, 10, 1, edge)
}
