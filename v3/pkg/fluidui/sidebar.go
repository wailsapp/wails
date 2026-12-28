package fluidui

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"slices"
	"unicode/utf8"
)

// SidebarItem is a navigation destination. Icon is an optional short glyph
// label used while collapsed; otherwise the first letter of Text is used.
type SidebarItem struct {
	Value, Text, Icon string
	Disabled          bool
}

type SidebarState struct {
	Active                  string
	Collapsed, Mobile, Open bool
}

// SidebarOptions composes one navigation tree with optional header/footer
// slots. On narrow viewports the same retained tree moves into a modal Sheet;
// input values and selected destinations survive the move. Width defaults to
// 256, CollapsedWidth to 56, and Breakpoint to 768 logical pixels.
type SidebarOptions struct {
	ID, Parent                        string
	Bounds                            Rect
	Flex                              *FlexStyle
	Items                             []SidebarItem
	Header, Footer                    []Element
	Active                            string
	Collapsed                         bool
	Width, CollapsedWidth, Breakpoint float64
	OnChange                          func(SidebarState)
	OnNavigate                        func(string)
}

type Sidebar struct {
	ui                                                *UI
	root, body, header, footer, sheet, toggle, scroll *Widget
	items                                             []SidebarItem
	buttons                                           []*Widget
	active                                            string
	collapsed, mobile                                 bool
	hasHeader, hasFooter                              bool
	width, collapsedWidth, breakpoint                 float64
	expandedWidth                                     Length
	onChange                                          func(SidebarState)
	onNavigate                                        func(string)
}

func (ui *UI) AddSidebar(options SidebarOptions) (*Sidebar, error) {
	s, err := addMounted[*Sidebar](ui, idNewSidebar(options.ID, options))
	if err != nil {
		return nil, err
	}
	if ui.Viewport.W > 0 && ui.Viewport.H > 0 {
		if err := ui.Layout(ui.Viewport); err != nil {
			_ = ui.Remove(s.root.ID)
			return nil, err
		}
	}
	return s, nil
}

// NewSidebar is collapsible navigation that becomes a sheet on narrow windows.
// Options.ID is replaced by id. Use Into to reach its *Sidebar.
func NewSidebar(options SidebarOptions) Element {
	return idNewSidebar(placeholderID(), options)
}

// idNewSidebar is NewSidebar with the ID it is given.
func idNewSidebar(id string, options SidebarOptions) Element {
	options.ID = id
	if options.Width == 0 {
		options.Width = 256
	}
	if options.CollapsedWidth == 0 {
		options.CollapsedWidth = 56
	}
	if options.Breakpoint == 0 {
		options.Breakpoint = 768
	}
	for _, dimension := range []float64{options.Width, options.CollapsedWidth, options.Breakpoint} {
		if !finite(dimension) || dimension <= 0 {
			return failedElement(id, fmt.Errorf("sidebar dimensions must be positive and finite"))
		}
	}
	if options.CollapsedWidth > options.Width {
		return failedElement(id, fmt.Errorf("sidebar collapsed width must not exceed expanded width"))
	}
	choices := make([]Choice, len(options.Items))
	for i, item := range options.Items {
		choices[i] = Choice{Value: item.Value, Text: item.Text, Disabled: item.Disabled}
	}
	if err := validateChoices(choices, nonemptyChoice(options.Active), false); err != nil {
		return failedElement(id, fmt.Errorf("sidebar: %w", err))
	}
	s := &Sidebar{ui: unmounted, items: slices.Clone(options.Items), active: options.Active, collapsed: options.Collapsed,
		width: options.Width, collapsedWidth: options.CollapsedWidth, breakpoint: options.Breakpoint,
		onChange: options.OnChange, onNavigate: options.OnNavigate, hasHeader: len(options.Header) > 0, hasFooter: len(options.Footer) > 0}
	for i := range s.items {
		if s.items[i].Text == "" {
			s.items[i].Text = s.items[i].Value
		}
	}
	style := FlexStyle{Direction: Column, Width: Px(options.Width), Height: Percent(100), Padding: AllEdges(8), Gap: 8, NoShrink: true}
	if options.Flex != nil {
		style = *options.Flex
		style.Direction = Column
		if style.Width.Unit == AutoLength {
			style.Width = Px(options.Width)
		}
	}
	s.expandedWidth = style.Width
	root := idNewFlex(options.ID, style).WithBounds(options.Bounds)
	s.root = root.Widget
	s.root.surface = sidebarSurface
	s.root.Parent = options.Parent
	s.root.PaintsPanel = true
	s.root.Paint = func(r *Renderer, bounds Rect) {
		if s.ui.skinSurface(r, &SurfacePaint{Kind: SurfaceSidebar, Bounds: bounds}) {
			return
		}
		r.Fill(bounds, 0, r.Theme.Sidebar)
		r.Fill(Rect{bounds.X + bounds.W - 1, bounds.Y, 1, bounds.H}, 0, r.Theme.SidebarBorder)
	}
	toggle := idNewButton(options.ID+"::toggle", "Collapse sidebar", ButtonProps{Variant: Ghost, IconOnly: true,
		Icons: IconSlots{Leading: lucide.PanelLeftClose}, OnClick: func() { _ = s.Toggle() }}).
		WithFlex(FlexStyle{Width: Px(32), Height: Px(32), NoShrink: true, AlignSelf: AlignEnd})
	s.toggle = toggle.Widget
	inline := idNewFlex(options.ID+"::body", FlexStyle{Direction: Column, Gap: 12, Grow: 1, Basis: Px(0)})
	s.body = inline.Widget
	header := idFlexColumn(options.ID+"::header", options.Header...).Gap(8).NoShrink()
	footer := idFlexColumn(options.ID+"::footer", options.Footer...).Gap(8).NoShrink()
	s.header, s.footer = header.Widget, footer.Widget
	header.Widget.Hidden, footer.Widget.Hidden = len(options.Header) == 0, len(options.Footer) == 0
	nav := idFlexColumn(options.ID + "::nav").Gap(4).Fluid()
	for _, item := range s.items {
		item := item
		button := idButton(options.ID+"::item:"+item.Value, item.Text).Variant(Ghost).Disabled(item.Disabled).OnClick(func() { s.navigate(item.Value) }).Height(Px(36)).NoShrink()
		s.buttons = append(s.buttons, button.Widget)
		nav = nav.WithChildren(button)
	}
	scroll := idScrollArea(options.ID+"::scroll", nav).WithFlex(FlexStyle{Grow: 1, Basis: Px(0), MinHeight: Px(3)})
	s.scroll = scroll.Widget
	inline = inline.WithChildren(header, scroll, footer)
	sheet := idSheet(options.ID + "::sheet").Edge(SheetLeft).Extent(options.Width).OnOpenChange(func(bool) { s.emitChange() }).built()
	s.sheet = sheet.Widget
	s.sheet.surface = sidebarSurface
	s.root.component = &componentHooks{
		beforeLayout: func(*UI, *Widget) { s.beforeLayout() },
		afterLayout:  func(*UI, *Widget) { s.afterLayout() },
	}
	return mounted(root.WithChildren(toggle, inline, sheet), s, func(ui *UI) {
		s.ui = ui
		s.expandedWidth = flexStyle(s.root).Width
	}, func(*UI) error {
		s.refreshButtons()
		return nil
	})
}

func (s *Sidebar) Root() *Widget { return s.root }

func (s *Sidebar) State() SidebarState {
	return SidebarState{Active: s.active, Collapsed: s.collapsed, Mobile: s.mobile, Open: s.sheet.Open}
}

func (s *Sidebar) registered() error {
	if s.ui.byID[s.root.ID] != s.root {
		return fmt.Errorf("sidebar is no longer registered")
	}
	return nil
}

// SetActive changes selection without invoking the navigation action callback.
func (s *Sidebar) SetActive(value string) error {
	if err := s.registered(); err != nil {
		return err
	}
	if value != "" && !s.hasItem(value) {
		return fmt.Errorf("unknown sidebar destination %q", value)
	}
	if s.active != value {
		s.active = value
		s.refreshButtons()
		s.emitChange()
	}
	return nil
}

func (s *Sidebar) hasItem(value string) bool {
	for _, item := range s.items {
		if item.Value == value {
			return true
		}
	}
	return false
}

func (s *Sidebar) SetCollapsed(collapsed bool) error {
	if err := s.registered(); err != nil {
		return err
	}
	if s.collapsed == collapsed {
		return nil
	}
	s.collapsed = collapsed
	if err := s.reflow(); err != nil {
		return err
	}
	s.refreshButtons()
	s.emitChange()
	return nil
}

// Toggle collapses the desktop rail or opens/closes its mobile sheet.
func (s *Sidebar) Toggle() error {
	if s.mobile {
		if s.sheet.Open {
			return s.Close()
		}
		return s.Open()
	}
	return s.SetCollapsed(!s.collapsed)
}

// Open expands the desktop rail; on mobile it opens the modal sheet and moves
// focus into its existing controls.
func (s *Sidebar) Open() error {
	if err := s.registered(); err != nil {
		return err
	}
	if !s.mobile {
		return s.SetCollapsed(false)
	}
	return s.ui.OpenOverlay(s.sheet.ID)
}

func (s *Sidebar) Close() error {
	if err := s.registered(); err != nil {
		return err
	}
	if !s.mobile {
		return s.SetCollapsed(true)
	}
	return s.ui.CloseOverlay(s.sheet.ID)
}

func (s *Sidebar) navigate(value string) {
	if err := s.SetActive(value); err != nil {
		return
	}
	if s.mobile {
		_ = s.Close()
	}
	if s.onNavigate != nil {
		s.onNavigate(value)
	}
}

func (s *Sidebar) emitChange() {
	if s.onChange != nil {
		s.onChange(s.State())
	}
	if s.registered() == nil {
		s.ui.emit(s.root, Change, s.State())
	}
}

func (s *Sidebar) refreshButtons() {
	compact := s.collapsed && !s.mobile
	s.header.Hidden, s.footer.Hidden = !s.hasHeader || compact, !s.hasFooter || compact
	for i, button := range s.buttons {
		item := s.items[i]
		button.Text = item.Text
		if compact {
			button.Text = item.Icon
			if button.Text == "" {
				letter, _ := utf8.DecodeRuneInString(item.Text)
				button.Text = string(letter)
			}
		}
		button.LabelStart = !compact
		button.Variant = Ghost
		if item.Value == s.active {
			button.Variant = Secondary
		}
	}
	s.toggle.Text, s.toggle.Tooltip, s.toggle.Icons = "Collapse sidebar", "Collapse sidebar", IconSlots{Leading: lucide.PanelLeftClose}
	if s.collapsed || s.mobile {
		s.toggle.Text, s.toggle.Tooltip, s.toggle.Icons = "Expand sidebar", "Expand sidebar", IconSlots{Leading: lucide.PanelLeftOpen}
	}
}

func (s *Sidebar) beforeLayout() {
	mobile := s.ui.Viewport.W < s.breakpoint
	changed := s.mobile != mobile
	s.mobile = mobile
	s.body.Parent, s.body.parent = s.root.ID, s.root
	s.body.Flex.Height = Length{}
	s.root.Flex.Width = s.expandedWidth
	if s.collapsed || mobile {
		s.root.Flex.Width = Px(s.collapsedWidth)
	}
	if mobile {
		s.body.Parent, s.body.parent = s.sheet.ID, s.sheet
		s.body.Flex.Height = Percent(100)
	} else if s.sheet.Open {
		_ = s.ui.CloseOverlay(s.sheet.ID)
	}
	s.refreshButtons()
	if focused := s.ui.byID[s.ui.focused]; focused != nil && s.ui.descendant(focused, s.root.ID) && !s.ui.visible(focused) {
		s.ui.setFocus(s.toggle, s.ui.focusVisible)
	}
	if changed {
		s.emitChange()
	}
}

func (s *Sidebar) afterLayout() {
	if !s.mobile {
		return
	}
	width, height := modalInnerSize(s.sheet)
	s.body.Bounds = Rect{X: 12, Y: 48, W: max(0, width-24), H: max(0, height-60)}
	s.ui.layoutFlex(s.body)
	s.ui.clampScroll(s.scroll)
}

func (s *Sidebar) reflow() error {
	if s.ui.Viewport.W <= 0 || s.ui.Viewport.H <= 0 {
		return nil
	}
	return s.ui.Layout(s.ui.Viewport)
}
