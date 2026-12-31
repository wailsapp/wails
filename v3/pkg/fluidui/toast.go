package fluidui

import (
	"fmt"
	"time"
)

type ToastPosition string

const (
	ToastBottomRight ToastPosition = ""
	ToastBottomLeft  ToastPosition = "bottom-left"
	ToastTopRight    ToastPosition = "top-right"
	ToastTopLeft     ToastPosition = "top-left"
)

type ToasterOptions struct {
	ID         string
	Position   ToastPosition
	MaxVisible int
}
type ToastOptions struct {
	ID, Title, Description string
	Variant                Variant
	Duration               time.Duration
	Persistent             bool
	ActionLabel            string
	OnAction               func()
	OnDismiss              func()
	// Details is longer text the notification keeps folded under a "Show
	// details" button: a disclosure, so assistive technology hears whether
	// it is open. The button reads "Hide details" while it is.
	Details string
	// Live is how a screen reader announces the toast as it appears: polite
	// by default, assertive for a Destructive toast.
	Live AccessibilityLive
}
type ToastState struct {
	ID, Title, Description string
	Remaining              time.Duration
	Visible                bool
}
type toastEntry struct {
	options   ToastOptions
	remaining float64
	shown     bool
	widget    *Widget
	last      float64
}
type Toaster struct {
	ui      *UI
	root    *Widget
	options ToasterOptions
	entries []*toastEntry
	next    uint64
	foot    float64
	area    func() Rect // SetArea (toast_area.go)
}

// KeepFootClear keeps toasts in a bottom corner this far above the window's foot, for
// a bar the application has put there. Zero gives the foot back.
func (t *Toaster) KeepFootClear(height float64) {
	if height < 0 || height != height {
		height = 0
	}
	t.foot = height
}

func (ui *UI) AddToaster(options ToasterOptions) (*Toaster, error) {
	return addMounted[*Toaster](ui, idNewToaster(options.ID, options))
}

// NewToaster shows notifications in a corner of the window. Put it directly in
// the root, last, so toasts draw above their siblings: it takes no space there.
// Options.ID is replaced by id. Use Into to reach its *Toaster, then call Add.
func NewToaster(options ToasterOptions) Element {
	return idNewToaster(placeholderID(), options)
}

// idNewToaster is NewToaster with the ID it is given.
func idNewToaster(id string, options ToasterOptions) Element {
	options.ID = id
	if options.MaxVisible == 0 {
		options.MaxVisible = 3
	}
	if options.MaxVisible < 1 || options.MaxVisible > 10 {
		return failedElement(id, fmt.Errorf("toaster MaxVisible must be between 1 and 10"))
	}
	switch options.Position {
	case ToastBottomRight, ToastBottomLeft, ToastTopRight, ToastTopLeft:
	default:
		return failedElement(id, fmt.Errorf("invalid toast position %q", options.Position))
	}
	t := &Toaster{ui: unmounted, options: options}
	w := &Widget{ID: id, Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Gap: 10, Width: Px(360), Height: Px(0)}}
	w.component = &componentHooks{beforeLayout: t.layout, step: t.step, stepPending: t.counting}
	t.root = w
	return mounted(Element{Widget: w}, t, func(ui *UI) { t.ui = ui }, nil)
}
func (t *Toaster) Root() *Widget { return t.root }

func validateToast(options ToastOptions) error {
	if options.Title == "" && options.Description == "" {
		return fmt.Errorf("toast requires title or description")
	}
	if options.Duration < 0 {
		return fmt.Errorf("toast duration must not be negative")
	}
	if (options.ActionLabel == "") != (options.OnAction == nil) {
		return fmt.Errorf("toast action requires a label and callback")
	}
	return nil
}

// Add queues a real notification and returns its stable ID. Timeouts pause
// while hovered or keyboard-focused. Queued entries only age when visible.
func (t *Toaster) Add(options ToastOptions) (string, error) {
	if t.ui.byID[t.root.ID] != t.root {
		return "", fmt.Errorf("toaster is no longer registered")
	}
	if err := validateToast(options); err != nil {
		return "", err
	}
	if options.ID == "" {
		t.next++
		options.ID = fmt.Sprintf("%s::toast:%d", t.root.ID, t.next)
	}
	for _, e := range t.entries {
		if e.options.ID == options.ID {
			return "", fmt.Errorf("duplicate toast ID %q", options.ID)
		}
	}
	if options.Duration == 0 {
		options.Duration = 5 * time.Second
	}
	e := &toastEntry{options: options, remaining: options.Duration.Seconds(), last: t.ui.AnimationTime}
	root := &Widget{ID: options.ID, Parent: t.root.ID, Kind: FlexKind, surface: popoverSurface, Flex: &FlexStyle{Direction: Column, Gap: 6, Padding: AllEdges(16), NoShrink: true}}
	root.Accessibility = toastAccessibility(options) // a live region (toast_live.go)
	e.widget = root
	root.component = &componentHooks{paint: func(r *Renderer, _ *Widget, b Rect) {
		if t.ui.skinSurface(r, &SurfacePaint{Kind: SurfaceToast, Bounds: b, Variant: e.options.Variant}) {
			return
		}
		r.shadow(b, r.Theme.Corner(RadiusLG), 12, alpha(rgb(0), .14))
		r.Fill(b, r.Theme.Corner(RadiusLG), r.Theme.Popover)
		border := r.Theme.Border
		if e.options.Variant == Destructive {
			border = r.Theme.Destructive
		}
		r.Border(b, r.Theme.Corner(RadiusLG), 1, border)
	}}
	root.component.removed = func(*UI, *Widget) { t.forget(e) }
	title := idNewTypography(options.ID+"::title", options.Title, TypographyProps{Style: SmallText})
	title.Widget.Hidden = options.Title == ""
	description := idNewTypography(options.ID+"::description", options.Description, TypographyProps{Style: MutedText})
	description.Widget.Hidden = options.Description == ""
	actions := Element{Widget: &Widget{ID: options.ID + "::actions", Kind: FlexKind, Flex: &FlexStyle{Direction: Row, Gap: 8, NoShrink: true}}}
	action := &Widget{ID: options.ID + "::action", Kind: ButtonKind, Text: options.ActionLabel, Variant: Outline, Hidden: options.OnAction == nil, Flex: &FlexStyle{Height: Px(28), NoShrink: true}}
	action.OnEvent = func(event Event) {
		if event.Type == Click && e.options.OnAction != nil {
			callback := e.options.OnAction
			_ = t.Dismiss(e.options.ID)
			callback()
		}
	}
	close := &Widget{ID: options.ID + "::close", Kind: ButtonKind, Text: "Dismiss", Variant: dismissVariant(options), Flex: &FlexStyle{Height: Px(28), NoShrink: true}}
	close.OnEvent = func(event Event) {
		if event.Type == Click {
			_ = t.Dismiss(e.options.ID)
		}
	}
	details, toggle := toastDetails(options)
	actions.Children = []Element{{Widget: action}, {Widget: toggle}, {Widget: close}}
	if err := t.ui.AddTree(Element{Widget: root, Children: []Element{title, description, details, actions}}); err != nil {
		return "", err
	}
	t.entries = append(t.entries, e)
	t.sync()
	return options.ID, nil
}

func (t *Toaster) Update(id string, options ToastOptions) error {
	if err := validateToast(options); err != nil {
		return err
	}
	if options.ID != "" && options.ID != id {
		return fmt.Errorf("toast update cannot change its ID")
	}
	for _, e := range t.entries {
		if e.options.ID != id {
			continue
		}
		title, description, action, close := t.ui.byID[id+"::title"], t.ui.byID[id+"::description"], t.ui.byID[id+"::action"], t.ui.byID[id+"::close"]
		details, detailsText, toggle := t.ui.byID[id+"::details"], t.ui.byID[id+"::details:text"], t.ui.byID[id+"::details:toggle"]
		if t.ui.byID[id] != e.widget || title == nil || description == nil || action == nil || close == nil || details == nil || detailsText == nil || toggle == nil {
			return fmt.Errorf("toast %q is no longer complete", id)
		}
		options.ID = id
		if options.Duration == 0 {
			options.Duration = 5 * time.Second
		}
		e.options = options
		e.widget.Accessibility = toastAccessibility(options) // toast_live.go
		e.remaining = options.Duration.Seconds()
		e.last = t.ui.AnimationTime
		title.Text, title.Hidden = options.Title, options.Title == ""
		description.Text, description.Hidden = options.Description, options.Description == ""
		action.Text, action.Hidden = options.ActionLabel, options.OnAction == nil
		close.Variant = dismissVariant(options)
		if action.Hidden && t.ui.focused == action.ID {
			t.ui.setFocus(close, true)
		}
		detailsText.Text = options.Details
		details.Hidden, toggle.Hidden = options.Details == "", options.Details == ""
		if toggle.Hidden && t.ui.focused == toggle.ID {
			t.ui.setFocus(close, true)
		}
		return nil
	}
	return fmt.Errorf("unknown toast %q", id)
}

// dismissVariant is quiet beside an action and outlined on its own, so its edge
// lines up with the text above it as an action's does.
func dismissVariant(options ToastOptions) Variant {
	if options.OnAction == nil {
		return Outline
	}
	return Ghost
}

func (t *Toaster) Dismiss(id string) error {
	for _, e := range t.entries {
		if e.options.ID != id {
			continue
		}
		if t.ui.byID[id] != e.widget {
			return fmt.Errorf("toast %q is no longer registered", id)
		}
		return t.ui.Remove(id)
	}
	return fmt.Errorf("unknown toast %q", id)
}

func (t *Toaster) forget(entry *toastEntry) {
	for i, e := range t.entries {
		if e != entry {
			continue
		}
		t.entries = append(t.entries[:i], t.entries[i+1:]...)
		t.sync()
		if e.options.OnDismiss != nil {
			e.options.OnDismiss()
		}
		return
	}
}

func (t *Toaster) State() []ToastState {
	result := make([]ToastState, len(t.entries))
	for i, e := range t.entries {
		result[i] = ToastState{e.options.ID, e.options.Title, e.options.Description, time.Duration(e.remaining * float64(time.Second)), e.shown}
	}
	return result
}
func (t *Toaster) sync() {
	for i, e := range t.entries {
		shown := i < t.options.MaxVisible && t.ui.byID[e.options.ID] == e.widget
		if shown && !e.shown {
			e.last = t.ui.AnimationTime
		}
		e.shown = shown
		if t.ui.byID[e.options.ID] == e.widget {
			e.widget.Hidden = !shown
		}
	}
}
func (t *Toaster) layout(ui *UI, _ *Widget) {
	if t.root.Parent != "" {
		t.root.Flex.Position = Absolute
	}
	area := t.stackArea(ui)
	margin := min(16, area.W/2)
	width := min(360, max(0, area.W-2*margin))
	height := 0.
	for _, e := range t.entries {
		if e.shown && ui.byID[e.options.ID] == e.widget {
			_, h := ui.intrinsic(ui.byID[e.options.ID], width, area.H)
			if height > 0 {
				height += 10
			}
			height += h
		}
	}
	x := area.X + area.W - width - margin
	y := area.Y + max(16, area.H-height-16-t.foot)
	if t.options.Position == ToastBottomLeft || t.options.Position == ToastTopLeft {
		x = area.X + margin
	}
	if t.options.Position == ToastTopLeft || t.options.Position == ToastTopRight {
		y = area.Y + 16
	}
	t.root.Flex.Width = Px(width)
	t.root.Flex.Height = Px(height)
	t.root.preferred.X = x
	t.root.preferred.Y = y
}

// counting reports a toast whose time is running out. Only then does the toaster need
// frames: one with no toasts, or only persistent ones, leaves the window asleep.
func (t *Toaster) counting(*UI, *Widget) bool {
	for _, e := range t.entries {
		if e.shown && !e.options.Persistent {
			return true
		}
	}
	return false
}

func (t *Toaster) step(ui *UI, _ *Widget) bool {
	changed := false
	type pending struct {
		entry *toastEntry
		shown bool
	}
	entries := make([]pending, len(t.entries))
	for i, e := range t.entries {
		entries[i] = pending{e, e.shown}
	}
	for _, pending := range entries {
		e := pending.entry
		delta := max(0, ui.AnimationTime-e.last)
		e.last = ui.AnimationTime
		if !pending.shown || !e.shown || e.options.Persistent {
			continue
		}
		w := ui.byID[e.options.ID]
		if w != e.widget || !ui.available(w) {
			continue
		}
		if ui.hasPointer && ui.worldBounds(w).Contains(ui.pointerX, ui.pointerY) || ui.descendant(ui.byID[ui.focused], w.ID) {
			continue
		}
		e.remaining = max(0, e.remaining-delta)
		if e.remaining == 0 {
			_ = t.Dismiss(e.options.ID)
			changed = true
		}
	}
	return changed
}
