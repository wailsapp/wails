package fluidui

import "image/color"

// Skin supplies the appearance of a component set without touching widget
// behaviour. State, layout, input, focus, editing, popups, docking and
// accessibility stay in UI; a skin only paints. Implement Skin (embed
// DefaultSkin to override a subset) and install it with UI.SetSkin.
//
// Resolution order for a leaf control is the widget's own PaintControl, then the
// skin, then the built-in Australis painter. Returning false from any painter
// falls through to the next. Callbacks run during rendering, receive a display
// copy of the widget, and must not mutate the UI or retain the copy.
type Skin interface {
	// PaintControl paints a leaf control, dispatching on w.Kind. Return true
	// when the control (including its focus treatment) has been fully drawn.
	PaintControl(*Renderer, *Widget, ControlState) bool
	// PaintFrame replaces an input, textarea or input-group frame. Returning true
	// keeps native text, selection, composition and caret paint.
	PaintFrame(*Renderer, *Widget, ControlState) bool
	// DockChrome styles workspace docking mounted afterwards without an explicit
	// DockMountOptions.Chrome. Nil keeps the default dock style.
	DockChrome() *DockChrome
	// PaintMenuSurface paints the panel behind select, dropdown and context
	// menu items (and submenus). Return true to replace the built-in surface.
	PaintMenuSurface(r *Renderer, bounds Rect, submenu bool) bool
	// PaintMenuItem paints one row, including separators. Popup geometry,
	// keyboard navigation, typeahead and submenus remain owned by UI.
	PaintMenuItem(r *Renderer, item MenuItemPaint) bool
	// PaintSurface paints the backing of overlays and containers described by
	// SurfaceKind: shadow, fill, border and (for tooltips) the arrow. Return
	// true to replace the built-in backing. Text and children are still laid
	// out and drawn by UI, except for Dialog and Popover, whose title and
	// description the skin draws when it claims them.
	//
	// Paint the box with Fill, FillVerticalGradient, Border or DrawSurface at exactly
	// surface.Bounds: that is how an application's Background, Border, Radius and
	// ClipContent find it, with no code in the skin. A fill at any other rectangle is
	// the skin's own decoration, and stays.
	PaintSurface(r *Renderer, surface *SurfacePaint) bool
	// PaintPart paints a sub-element of a composite widget (calendar days,
	// command rows, ...). Layout, hit testing and state stay with UI.
	PaintPart(r *Renderer, part *PartPaint) bool
	// Motion returns the skin's default transition timings. UI.UseSkinMotion
	// applies them; widgets and their behaviour do not change between skins.
	Motion() *MotionTheme
	// Metrics overrides the natural sizes of leaf controls. Zero fields keep
	// the built-in Australis size. Explicit FlexStyle sizes always win.
	Metrics() Metrics
}

// SelectionIndicatorSkin optionally tells UI which control kinds have a skin's
// own selection highlight. Shared indicator geometry remains
// available through UI.SelectionIndicator, but UI does not paint its built-in
// highlight. Skins without this interface retain the default shared highlight.
type SelectionIndicatorSkin interface {
	OwnsSelectionIndicator(Kind) bool
}

// LightingSkin optionally tells a tool such as Constructor that a skin draws
// Theme.Lights. Skins without it draw no light, and a theme's lights are kept but
// not seen. Experimental.
type LightingSkin interface {
	DrawsLight() bool
}

// Metrics lists the natural (auto) sizes a skin may change, in logical pixels.
// Component-set constructors use the same numbers instead of hard-coding them.
type Metrics struct {
	ControlHeight   float64 // input, select, combobox, date picker
	ButtonHeight    float64 // button, dropdown, pagination
	ToggleHeight    float64
	TabHeight       float64 // managed tab triggers
	TabListHeight   float64 // horizontal tab strip
	TabListGap      float64 // space between tab triggers
	TextSize        float64 // text that sets no Size
	DisabledOpacity float64 // disabled text, as a fraction of full opacity
	BadgeHeight     float64
	TextareaHeight  float64
	SliderHeight    float64
	ProgressHeight  float64
	CheckboxSize    float64 // checkbox is square
	RadioSize       float64 // radio is square; zero uses the built-in size
	MenuFontSize    float64 // popup menu labels when the widget sets no Size
	EditorFontSize  float64 // input and textarea text when the widget sets no Size
	SwitchWidth     float64
	SwitchHeight    float64
	// ControlRadius is the corner radius the set's own painters use for
	// controls and panels. UI itself takes corners from Theme.Radius; this is
	// the single place a set's painters and constructors read theirs.
	ControlRadius float64
	// Gap is the skin's spacing step. UI does not use it; component-set
	// constructors do.
	Gap float64
}

// measure applies skin metrics to the built-in natural size of a leaf widget.
func (m Metrics) measure(w *Widget, width, height float64) (float64, float64) {
	pick := func(override, builtin float64) float64 {
		if override > 0 {
			return override
		}
		return builtin
	}
	switch w.Kind {
	case InputKind, SelectKind, ComboboxKind, DatePickerKind, TimePickerKind:
		height = pick(m.ControlHeight, height)
	case ButtonKind, DropdownKind, PaginationKind:
		height = pick(m.ButtonHeight, height)
	case ToggleKind, ToggleGroupKind:
		height = pick(m.ToggleHeight, height)
	case TabKind:
		height = pick(m.TabHeight, height)
	case BadgeKind:
		height = pick(m.BadgeHeight, height)
	case TextareaKind:
		height = pick(m.TextareaHeight, height)
	case SliderKind:
		height = pick(m.SliderHeight, height)
	case ProgressKind:
		height = pick(m.ProgressHeight, height)
	case CheckboxKind:
		width, height = pick(m.CheckboxSize, width), pick(m.CheckboxSize, height)
	case RadioKind:
		width, height = pick(m.RadioSize, width), pick(m.RadioSize, height)
	case SwitchKind:
		width, height = pick(m.SwitchWidth, width), pick(m.SwitchHeight, height)
	}
	return width, height
}

// PartKind identifies a sub-element of a composite widget.
type PartKind uint8

const (
	PartCalendarSurface  PartKind = iota // calendar background
	PartCalendarNav                      // previous/next month button
	PartCalendarDay                      // one day cell; skin draws the label
	PartCommandSurface                   // command palette background, search icon and divider
	PartCommandItem                      // command and combobox row backing; UI draws icon, label and shortcut
	PartChartFrame                       // chart frame behind the plotted series (paint-only backdrop)
	PartCarouselButton                   // previous/next button; NavDelta is the visual direction
	PartAccordionContent                 // expanded accordion panel backing; Label is its text
	PartOTPSlot                          // one-time-code slot backing; UI draws the character and caret
	PartDrawerGrip                       // drawer drag grip
	PartTreeRow                          // tree row backing; Selected, State.Focused, State.Disabled; Ink is the row text colour
	PartTableRow                         // data table row background; Selected rows are highlighted
	PartDropTarget                       // drag-and-drop highlight over a drop target
	PartScrollThumb                      // scroll bar thumb; Bounds is the thumb, Vertical its axis
	PartResizeHandle                     // resizable divider line; Bounds is the 1px line, Grip the optional grip
	PartTagChip                          // tag backing, State.Checked selection and focus; UI retains text and remove icon
	PartControlBody                      // a round control's body (a dial's cap, a slider handle): Fill, Edge, Radius; Raised when not pressed
)

// PartPaint describes the part being drawn. Unused fields are zero.
type PartPaint struct {
	Kind   PartKind
	Bounds Rect
	State  State
	// Pressed is pointer capture inside a composite button, such as a tag chip.
	Pressed bool
	// Label is the day number, command label or tag text for the corresponding part.
	Label string
	// Calendar day and navigation fields. Direction controls chevrons/range joins.
	Direction Direction
	// CustomContent means UI draws CalendarOptions.PaintDay after the backing;
	// the skin must omit its day label. RangeComplete joins the two endpoints.
	CustomContent, RangeComplete bool
	// ContentOpacity is an output for a calendar day's custom PaintDay content.
	// It starts at 1; a skin can match the content to its disabled backing.
	ContentOpacity float64
	Day            CalendarDayState
	Today, Outside bool
	Column         int // 0..6 within the week row
	NavDelta       int // -1 previous, +1 next
	// First and Last mark the ends of an OTP group (joined borders).
	First, Last bool
	// Vertical is true for a vertical scroll bar; for PartResizeHandle it is true
	// when the divider is horizontal (panels stacked vertically).
	Vertical bool
	// Grip is the optional resize grip rectangle (zero when the handle has none).
	Grip Rect
	// Selected marks the highlighted command row.
	Selected bool
	// Ink is an output for command rows and tag chips: UI's text/icon colour.
	Ink color.NRGBA
	// Fill, Edge and Radius are a PartControlBody's colours and corner, and Raised
	// asks for the skin's lifted material (false while it is pressed).
	Fill, Edge color.NRGBA
	Radius     float64
	Raised     bool
}

// SurfaceKind identifies a surface a skin may restyle.
type SurfaceKind uint8

const (
	SurfaceScrim      SurfaceKind = iota // full-viewport backdrop behind a modal
	SurfaceDialog                        // dialog box with title and description
	SurfacePopover                       // popover box with title and description
	SurfaceModalPanel                    // sheet, alert dialog or modal dialog backing
	SurfaceHoverCard                     // hover card backing
	SurfaceTooltip                       // tooltip bubble and arrow
	SurfaceTabsList                      // tab strip background
	SurfaceCard                          // card, and outlined flex containers
	SurfaceToast                         // toast; Variant is Destructive for error toasts
	SurfaceSidebar                       // sidebar background and edge
	SurfaceDrawer                        // drawer panel backing (the scrim is SurfaceScrim)
)

// SurfacePaint is passed by pointer so a skin can set Ink.
type SurfacePaint struct {
	Kind               SurfaceKind
	Bounds             Rect
	Title, Description string
	Variant            Variant
	// Owner is DialogKind, AlertDialogKind or SheetKind for SurfaceModalPanel;
	// Side is the sheet edge.
	Owner Kind
	Side  SheetSide
	// TooltipSide and Anchor place the arrow for SurfaceTooltip.
	TooltipSide TooltipSide
	Anchor      Rect
	// Ink is an output: the text colour UI uses on this surface (tooltip text).
	// The zero value keeps the built-in colour.
	Ink color.NRGBA
}

// MenuItemPaint describes a menu row for a skin. State.Focused marks the active
// row (or the row whose submenu is open), Checked the selected option.
type MenuItemPaint struct {
	Bounds   Rect
	Option   SelectOption
	State    State
	Owner    Kind // SelectKind, DropdownKind or ContextMenuKind
	FontSize float64
}

// DefaultSkin paints nothing, so every control uses the built-in Australis look.
// Embed it in a custom skin to implement only the parts that differ.
type DefaultSkin struct{}

func (DefaultSkin) PaintControl(*Renderer, *Widget, ControlState) bool { return false }
func (DefaultSkin) PaintFrame(*Renderer, *Widget, ControlState) bool   { return false }
func (DefaultSkin) DockChrome() *DockChrome                            { return nil }
func (DefaultSkin) PaintMenuSurface(*Renderer, Rect, bool) bool        { return false }
func (DefaultSkin) PaintMenuItem(*Renderer, MenuItemPaint) bool        { return false }
func (DefaultSkin) PaintSurface(*Renderer, *SurfacePaint) bool         { return false }
func (DefaultSkin) PaintPart(*Renderer, *PartPaint) bool               { return false }
func (DefaultSkin) Metrics() Metrics                                   { return Metrics{} }
func (DefaultSkin) Motion() *MotionTheme                               { return DefaultMotion() }

// SetSkin installs a skin for every widget in this UI. Nil restores the
// built-in look. Docking reads the skin when a workspace is mounted.
func (ui *UI) SetSkin(s Skin) {
	ui.skin = s
	ui.metrics = Metrics{}
	if s != nil {
		ui.metrics = s.Metrics()
	}
}

// Skin returns the installed skin, or nil for the built-in look.
func (ui *UI) Skin() Skin { return ui.skin }

// UseSkinMotion turns on the skin's transitions unless UI.Motion is already set.
// Window hosts call it, so motion is on by default; ReducedMotion still wins.
func (ui *UI) UseSkinMotion() {
	if ui.Motion != nil {
		return
	}
	if ui.skin == nil {
		ui.Motion = DefaultMotion()
		return
	}
	ui.Motion = ui.skin.Motion()
}

func (ui *UI) skinControl(r *Renderer, w *Widget, s ControlState) bool {
	return ui.skin != nil && ui.skin.PaintControl(r, w, s)
}

func (ui *UI) skinFrame(r *Renderer, w *Widget, s ControlState) bool {
	if w.PaintFrame != nil {
		return w.PaintFrame(r, w, s)
	}
	return ui.skin != nil && ui.skin.PaintFrame(r, w, s)
}

// skinSurface reports whether the skin replaced the built-in backing.
func (ui *UI) skinSurface(r *Renderer, s *SurfacePaint) bool {
	return ui.skin != nil && ui.skin.PaintSurface(r, s)
}

func (ui *UI) drawScrim(r *Renderer, w *Widget) {
	b := ui.modalViewport(r, w)
	if !ui.skinSurface(r, &SurfacePaint{Kind: SurfaceScrim, Bounds: b}) {
		r.DialogOverlay(b)
	}
}

func (ui *UI) skinPart(r *Renderer, p *PartPaint) bool {
	return ui.skin != nil && ui.skin.PaintPart(r, p)
}

func (ui *UI) skinMeasure(w *Widget, width, height float64) (float64, float64) {
	if ui.skin != nil {
		width, height = ui.skin.Metrics().measure(w, width, height)
	}
	if textSizedControl(w) {
		height *= ui.TextScale()
	}
	return width, height
}

// paintCard draws a card backing, preferring the skin.
func (ui *UI) paintCard(r *Renderer, b Rect) {
	if !ui.skinSurface(r, &SurfacePaint{Kind: SurfaceCard, Bounds: b}) {
		r.Card(b)
	}
}

// skinSize reads a metric of the skin the widget's UI uses, or builtin if the
// skin leaves it unset.
func (w *Widget) skinSize(metric func(Metrics) float64, builtin float64) float64 {
	if w.metrics != nil {
		if value := metric(*w.metrics); value > 0 {
			return value
		}
	}
	return builtin
}

// textSize is the widget's own size, then the skin's, then zero for built-in.
func (w *Widget) textSize() float64 {
	if w.Size > 0 {
		return w.Size
	}
	return w.skinSize(func(m Metrics) float64 { return m.TextSize }, 0)
}
