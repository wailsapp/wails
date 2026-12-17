package fluidui

import "fmt"

const (
	InputGroupKind       Kind = "input-group"
	InputGroupAddonKind  Kind = "input-group-addon"
	InputGroupTextKind   Kind = "input-group-text"
	InputGroupButtonKind Kind = "input-group-button"
)

type InputGroupAlign string

const (
	InputGroupInlineStart InputGroupAlign = "inline-start"
	InputGroupInlineEnd   InputGroupAlign = "inline-end"
	InputGroupBlockStart  InputGroupAlign = "block-start"
	InputGroupBlockEnd    InputGroupAlign = "block-end"
)

type InputGroupAddonOptions struct{ Align InputGroupAlign }
type InputGroupButtonSize string

const (
	InputGroupButtonXS     InputGroupButtonSize = "xs"
	InputGroupButtonSM     InputGroupButtonSize = "sm"
	InputGroupButtonIconXS InputGroupButtonSize = "icon-xs"
	InputGroupButtonIconSM InputGroupButtonSize = "icon-sm"
)

type InputGroupButtonOptions struct{ Size InputGroupButtonSize }

// Composition state is derived on each layout; caller-owned Flex styles and
// control state are never rewritten when an addon appears or disappears.
type inputGroupLayout struct {
	block, textarea, input, start, end, button, kbd bool
}

func inputGroupAlign(w *Widget) InputGroupAlign {
	if w.InputGroupAddon != nil && w.InputGroupAddon.Align != "" {
		return w.InputGroupAddon.Align
	}
	return InputGroupInlineStart
}
func inputGroupButtonSize(w *Widget) InputGroupButtonSize {
	if w.InputGroupButton != nil && w.InputGroupButton.Size != "" {
		return w.InputGroupButton.Size
	}
	return InputGroupButtonXS
}
func (ui *UI) validateInputGroup(w *Widget) error {
	if w.Kind == InputGroupAddonKind {
		p := ui.byID[w.Parent]
		if p == nil || p.Kind != InputGroupKind {
			return fmt.Errorf("input group addon requires an input group parent")
		}
		switch inputGroupAlign(w) {
		case InputGroupInlineStart, InputGroupInlineEnd, InputGroupBlockStart, InputGroupBlockEnd:
		default:
			return fmt.Errorf("invalid input group addon alignment")
		}
	}
	if w.Kind == InputGroupButtonKind {
		switch inputGroupButtonSize(w) {
		case InputGroupButtonXS, InputGroupButtonSM, InputGroupButtonIconXS, InputGroupButtonIconSM:
		default:
			return fmt.Errorf("invalid input group button size")
		}
	}
	return nil
}

func (ui *UI) prepareInputGroups() {
	for _, w := range ui.widgets {
		if w.Kind != InputGroupKind && w.Kind != InputGroupAddonKind {
			continue
		}
		state := inputGroupLayout{}
		for _, child := range ui.children(w.ID) {
			if child.Hidden {
				continue
			}
			switch child.Kind {
			case InputKind:
				state.input = true
			case TextareaKind:
				state.textarea = true
			case ButtonKind, InputGroupButtonKind:
				state.button = true
			case KbdKind:
				state.kbd = true
			case InputGroupAddonKind:
				switch inputGroupAlign(child) {
				case InputGroupInlineStart:
					state.start = true
				case InputGroupInlineEnd:
					state.end = true
				default:
					state.block = true
				}
			}
		}
		w.inputGroup = state
	}
}

func inputGroupFlexStyle(w *Widget, s *FlexStyle) {
	if w.Kind == InputGroupKind {
		s.AlignItems = AlignCenter
		if s.Width.Unit == AutoLength {
			if w.preferred.W > 0 {
				s.Width = Px(w.preferred.W)
			} else {
				s.Width = Percent(100)
			}
		}
		if s.Height.Unit == AutoLength && w.preferred.H > 0 {
			s.Height = Px(w.preferred.H)
		}
		if w.inputGroup.block {
			s.Direction = Column
		}
		if !w.inputGroup.block && !w.inputGroup.textarea && s.Height.Unit == AutoLength && w.preferred.H == 0 {
			s.Height = TextPx(36)
		}
	}
	if w.Kind == InputGroupAddonKind {
		s.AlignItems, s.NoShrink = AlignCenter, true
		if s.Gap == 0 {
			s.Gap = 8
		}
		s.Padding.Top += 6
		s.Padding.Bottom += 6
		align := inputGroupAlign(w)
		switch align {
		case InputGroupInlineStart:
			s.Order = -1000
			s.Padding.Left += 12
			if w.inputGroup.button {
				s.Margin.Left -= 7.2
			} else if w.inputGroup.kbd {
				s.Margin.Left -= 5.6
			}
		case InputGroupInlineEnd:
			s.Order = 1000
			s.Padding.Right += 12
			if w.inputGroup.button {
				s.Margin.Right -= 7.2
			} else if w.inputGroup.kbd {
				s.Margin.Right -= 5.6
			}
		case InputGroupBlockStart, InputGroupBlockEnd:
			s.Width = Percent(100)
			s.Padding.Left += 12
			s.Padding.Right += 12
			if align == InputGroupBlockStart {
				s.Order = -1000
				s.Padding.Top += 6
				if w.parent != nil && w.parent.inputGroup.input {
					s.Padding.Top -= 2
				}
			} else {
				s.Order = 1000
				s.Padding.Bottom += 6
				if w.parent != nil && w.parent.inputGroup.input {
					s.Padding.Bottom -= 2
				}
			}
		}
	}
	if w.parent != nil && w.parent.Kind == InputGroupKind && (w.Kind == InputKind || w.Kind == TextareaKind) {
		if s.Grow == 0 {
			s.Grow = 1
		}
		if w.parent.inputGroup.block {
			s.Width = Percent(100)
		} else if s.Basis.Unit == AutoLength {
			// flex-1 splits the remaining row equally even when inputs have
			// different intrinsic/preferred widths. Explicit bases still win.
			s.Basis = Px(0)
		}
	}
}

func (ui *UI) inputGroupOwner(w *Widget) *Widget {
	if w == nil {
		return nil
	}
	for p, depth := ui.byID[w.Parent], 0; p != nil && depth < len(ui.widgets); p, depth = ui.byID[p.Parent], depth+1 {
		if p.Kind == InputGroupKind {
			return p
		}
	}
	return nil
}

func (ui *UI) inputGroupInsets(w *Widget) (Edges, bool) {
	group := ui.inputGroupOwner(w)
	if group == nil || (w.Kind != InputKind && w.Kind != TextareaKind) {
		return Edges{}, false
	}
	insets := Edges{Top: 4, Right: 12, Bottom: 4, Left: 12}
	if w.Kind == TextareaKind {
		insets.Top, insets.Bottom = 12, 12
		return insets, true
	}
	// The control remains borderless through wrappers, but upstream's addon
	// padding variants deliberately target only direct input children.
	if w.Parent != group.ID {
		return insets, true
	}
	if group.inputGroup.start {
		insets.Left = 8
	}
	if group.inputGroup.end {
		insets.Right = 8
	}
	for _, child := range ui.children(group.ID) {
		if child.Kind != InputGroupAddonKind || child.Hidden {
			continue
		}
		switch inputGroupAlign(child) {
		case InputGroupBlockStart:
			insets.Bottom = 12
		case InputGroupBlockEnd:
			insets.Top = 12
		}
	}
	return insets, true
}

func (ui *UI) inputGroupState(w *Widget) State {
	s := State{Invalid: w.Invalid, Disabled: !ui.enabled(w)}
	if w.effects != nil {
		if !s.Disabled {
			s.Progress = &w.effects.progress
		}
		if w.effects.disabled.initialized {
			s.DisabledProgress = &w.effects.disabled.value
		}
	}
	ui.withChildIndex(func() {
		pending := ui.children(w.ID)
		for len(pending) > 0 {
			child := pending[len(pending)-1]
			pending = pending[:len(pending)-1]
			if !ui.visible(child) {
				continue
			}
			s.Invalid = s.Invalid || child.Invalid
			if (child.Kind == InputKind || child.Kind == TextareaKind) && ui.focused == child.ID && ui.enabled(child) {
				s.Focused = true
			}
			pending = append(pending, ui.children(child.ID)...)
		}
	})
	return s
}

func (ui *UI) drawInputGroup(r *Renderer, w *Widget) {
	s := ui.inputGroupState(w)
	s.Disabled = !ui.enabled(w)
	copy := *w
	copy.Bounds = ui.worldBounds(w)
	copy.Disabled = s.Disabled
	if !ui.skinFrame(r, &copy, ControlState{State: s}) {
		r.inputFrameShape(copy.Bounds, s, ui.buttonGroupShape(w), func() {})
	}
	ui.drawTree(r, w.ID)
}

func (ui *UI) drawInputGroupText(r *Renderer, w *Widget, s State) {
	r.control(w.Bounds, 0, State{Disabled: s.Disabled, DisabledProgress: s.DisabledProgress}, func() {
		style := menuLabelStyle
		style.weight = inputGroupTextWeight(w)
		r.iconLabel(w.Bounds, w.Text, w.componentIcons(), style, r.Theme.MutedForeground)
	})
}

func (ui *UI) drawInputGroupButton(r *Renderer, w *Widget, s State) {
	if w.Icon != "" && (s.Disabled || s.DisabledProgress != nil) {
		opacity := s.DisabledOpacity(.5)
		s.DisabledProgress = nil
		if s.Disabled {
			s.Disabled, s.Hovered, s.Focused = false, false, false
			s.Progress = nil
		}
		r.WithOpacity(opacity, func() { ui.drawInputGroupButton(r, w, s) })
		return
	}
	radius := max(0, r.Theme.Corner(RadiusMD)-3)
	if size := inputGroupButtonSize(w); size == InputGroupButtonSM || size == InputGroupButtonIconSM {
		radius = r.Theme.Corner(RadiusMD)
	}
	v := w.Variant
	if v == "" {
		v = Ghost
	}
	icons := w.componentIcons()
	if ui.comboboxAuxiliary(w) && icons.Options.Color == nil {
		icons.Options.Color = r.Theme.MutedForeground
	}
	size, gap := inputGroupIconMetrics(w)
	r.buttonWithOptions(w.Bounds, w.Text, v, s, buttonRenderOptions{Radius: radius, NoShadow: true, Icons: icons, IconSize: size, IconGap: gap})
}

func inputGroupIconMetrics(w *Widget) (size, gap float64) {
	size, gap = 16, 4
	switch inputGroupButtonSize(w) {
	case InputGroupButtonXS:
		size = 14
	case InputGroupButtonSM:
		gap = 6
	}
	return size, gap
}

func (r *Renderer) inputGroupPartSize(w *Widget) (float64, float64) {
	width, _ := r.Measure(w.Text, 14, inputGroupTextWeight(w))
	if w.Kind == InputGroupTextKind {
		return width + w.componentIcons().extraWidth(w.Text, 16, 8), 20
	}
	width, _ = r.Measure(w.Text, 14, 500)
	size, gap := inputGroupIconMetrics(w)
	width += w.componentIcons().extraWidth(w.Text, size, gap)
	switch inputGroupButtonSize(w) {
	case InputGroupButtonSM:
		return width + 20, 32
	case InputGroupButtonIconXS:
		return 24, 24
	case InputGroupButtonIconSM:
		return 32, 32
	default:
		return width + 16, 24
	}
}

func inputGroupTextWeight(w *Widget) int {
	if w.Weight > 0 {
		return w.Weight
	}
	for parent := w.parent; parent != nil; parent = parent.parent {
		if parent.Kind == InputGroupAddonKind {
			return 500
		}
	}
	return 400
}

// Clicking decorative addons focuses the adjacent input; embedded buttons keep
// their own click and keyboard behaviour.
func (ui *UI) inputGroupPointerDown(x, y float64) bool {
	if hit := ui.hit(x, y); hit != nil && hit.Kind != InputGroupAddonKind {
		return false
	}
	order := ui.paintOrder()
	for i := len(order) - 1; i >= 0; i-- {
		addon := order[i]
		if addon.Kind != InputGroupAddonKind || !ui.available(addon) || !ui.pointVisible(addon, x, y) || !ui.containsPoint(addon, x, y) {
			continue
		}
		for _, child := range ui.focusOrder() {
			if child.Kind == InputKind && ui.descendant(child, addon.Parent) {
				if ui.available(child) {
					ui.setFocus(child, false)
					return true
				}
				return false
			}
		}
		return false
	}
	return false
}
