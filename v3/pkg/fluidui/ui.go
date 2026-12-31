package fluidui

import (
	"context"
	"fmt"
	"image/color"
	"runtime/trace"
	"time"
	"weak"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
)

type Kind string

const (
	ButtonGroupKind          Kind = "button-group"
	ButtonGroupTextKind      Kind = "button-group-text"
	ButtonGroupSeparatorKind Kind = "button-group-separator"
	CommandKind              Kind = "command"
	SheetKind                Kind = "sheet"
	AlertDialogKind          Kind = "alert-dialog"
	ResizableKind            Kind = "resizable"
	resizableHandleKind      Kind = "resizable-handle"
	FlexKind                 Kind = "flex"
	CollapsibleKind          Kind = "collapsible"
	CollapsibleContentKind   Kind = "collapsible-content"
	ImageKind                Kind = "image"
	IconKind                 Kind = "icon"
	CarouselKind             Kind = "carousel"
	CalendarKind             Kind = "calendar"
	DatePickerKind           Kind = "date-picker"
	TimePickerKind           Kind = "time-picker"
	ButtonKind               Kind = "button"
	CheckboxKind             Kind = "checkbox"
	SwitchKind               Kind = "switch"
	InputKind                Kind = "input"
	SliderKind               Kind = "slider"
	ToggleKind               Kind = "toggle"
	RadioKind                Kind = "radio"
	TabKind                  Kind = "tab"
	AccordionKind            Kind = "accordion"
	TextareaKind             Kind = "textarea"
	SelectKind               Kind = "select"
	DropdownKind             Kind = "dropdown-menu"
	ScrollAreaKind           Kind = "scroll-area"
	DialogKind               Kind = "dialog"
	PopoverKind              Kind = "popover"
	LabelKind                Kind = "label"
	TextKind                 Kind = "text"
	BadgeKind                Kind = "badge"
	CardKind                 Kind = "card"
	SeparatorKind            Kind = "separator"
	ProgressKind             Kind = "progress"
	SkeletonKind             Kind = "skeleton"
	AlertKind                Kind = "alert"
	AvatarKind               Kind = "avatar"
	CustomKind               Kind = "custom"
	BreadcrumbKind           Kind = "breadcrumb"
	PaginationKind           Kind = "pagination-link"
	ToggleGroupKind          Kind = "toggle-group-item"
	KbdKind                  Kind = "kbd"
	SpinnerKind              Kind = "spinner"
	EmptyKind                Kind = "empty"
	ItemKind                 Kind = "item"
	dialogCloseKind          Kind = "dialog-close"
)

type EventType string

const (
	Click             EventType = "click"
	Change            EventType = "change"
	Commit            EventType = "commit"
	Focus             EventType = "focus"
	Blur              EventType = "blur"
	WindowFocus       EventType = "window-focus"
	Resize            EventType = "resize"
	OpenChange        EventType = "open-change"
	Scroll            EventType = "scroll"
	ClipboardError    EventType = "clipboard-error"
	CompositionChange EventType = "composition-change"
	Pull              EventType = "pull"
	Refresh           EventType = "refresh"
	// GutterClick is a press on a line number of a Textarea with LineMarks. Its
	// value is the number the line shows, an int.
	GutterClick EventType = "gutter-click"
	// GutterMenu is a secondary press on a line number of a Textarea with LineMarks,
	// for what can be done to that line's mark. Its value is the line's number.
	GutterMenu EventType = "gutter-menu"
)

// Change values are bool for checkable controls and accordions, float64 for
// sliders, string for text fields, and choice strings for radio, tab and select
// controls. Multiple toggle groups emit []string; checkable menu items emit
// MenuChange. OpenChange is overlay/menu visibility; Scroll carries ScrollOffset.
// CompositionChange carries TextComposition without committing the field value.
// Pull and Refresh carry PullState (Refresh fires once on an armed release).
type Event struct {
	Group string
	Type  EventType
	ID    string
	Value any
}
type Widget struct {
	// TabLeads marks the first tab in a dock's strip when the strip starts at its edge:
	// a skin has that tab meet the edge rather than foot into the strip.
	TabLeads  bool
	textScale float64
	metrics   *Metrics
	// pendingBinds are what an Element asked for, to connect once it is registered.
	pendingBinds []func(view *UI, id string) error
	// Source is optional author-supplied Go source metadata for the inspector.
	Source SourceLocation
	// TextInputSource supplies native composition for controller-owned editors.
	TextInputSource TextInputSource
	// EditCommands is a read-only availability query for custom controls. It runs
	// on the UI goroutine; existing key handlers execute advertised commands.
	EditCommands func() EditCommand
	// StateProvider transfers controller-owned state when this component is
	// recreated in another UI. Ordinary widget state is handled by UI itself.
	StateProvider ComponentStateProvider
	surface       themeSurface
	// Accessibility supplies optional semantics for native accessibility adapters.
	// The shared snapshot API does not itself install an OS screen-reader adapter.
	Accessibility   *AccessibilityOptions
	accessibilityID AccessibilityID
	// Theme overrides the complete palette for this widget and its descendants.
	// Nil inherits the nearest ancestor override, then the renderer's palette.
	// Copy a base Theme before changing individual colours.
	Theme *Theme
	// Recolor gives this widget and its descendants a colour of their own over the
	// palette they would otherwise draw with, Theme or the one they inherit. It is
	// read each time they draw, so a ThemeColor in it follows a change of theme,
	// skin or appearance at once, where a Theme made from the palette of the moment
	// keeps that palette's colours.
	Recolor *Recolor
	// Direction inherits from the nearest ancestor when empty, then defaults to
	// LeftToRight. Carousels, calendars and date-picker calendars use this setting.
	Direction Direction
	// CursorOverride supplies explicit pointer feedback for this widget. Nil
	// chooses the control's normal cursor; CursorDefault forces an arrow.
	CursorOverride *Cursor
	// Transform affects rendering and input without changing flex layout.
	// Origins are normalised to this widget's border box. Child widgets inherit
	// the transform; popup portals escape ancestor transforms.
	Transform *Transform
	// TransformTransition overrides the theme's layout timing for transforms.
	TransformTransition *Transition
	// Motion opts into declarative entrance, gesture and text motion. It
	// overrides Transform and TransformTransition while active. Nil keeps the
	// existing instant or theme-transition behaviour.
	Motion *MotionSpec
	// LayoutTransition overrides the theme's bounds/expansion timing.
	LayoutTransition *Transition
	// LayoutGroup supplies layout timing to this widget and its descendants.
	// The nearest group wins; an explicit LayoutTransition overrides it for one
	// widget. Portals do not inherit a group. Layout targets remain independent
	// of presentation, so changing several children needs only one Layout call.
	LayoutGroup *Transition
	// ComponentTransition animates the retained subtree without replacing controls.
	ComponentTransition *ComponentTransitionSpec
	componentVisual     *componentVisualState
	componentMorph      *componentMorphState
	// SceneKey pairs this component with the one of the same key on another page,
	// for a scene transition: see SceneTransition.
	SceneKey string
	scene    *scenePart
	// Presence overrides the theme's overlay enter/exit timing.
	Presence *Transition
	// PopupAnimation overrides the motion theme's menu entrance for this
	// select, dropdown or context menu.
	PopupAnimation PopupAnimation
	Loading        *LoadingOptions
	Transition     *Transition
	effects        *widgetEffects
	// Surface decorates containers and custom widgets. Nil retains the component's default surface.
	Surface *SurfaceStyle
	// SurfaceParts says which parts of Surface are this widget's own, on a widget that
	// paints a panel: the rest of the panel stays as the skin paints it, in whichever skin
	// and theme are showing. Zero means Surface replaces the panel whole. A widget with no
	// panel paints Surface as it stands.
	SurfaceParts SurfaceParts
	// PaintsPanel says that Paint draws this widget's panel, as a skin draws a Card's, so
	// that Surface works on it as it does on a Card. Paint is otherwise a decoration, over
	// Surface.
	PaintsPanel bool
	// ClipContent clips the children to the inside of the widget's rounded box. See
	// Element.ClipContent.
	ClipContent bool
	// clipShape is the box as last painted, for hit testing what ClipContent clips.
	clipShape panelShape
	// panelSkin is the panel as its painter last asked for it, for a morph to start from.
	panelSkin                     *SurfaceStyle
	Group, Choice, Content        string
	Hidden, Multiple, Collapsible bool
	ID                            string
	Kind                          Kind
	Bounds                        Rect
	// PresentationBounds supplies a live local rectangle for overlays which
	// follow another widget's animated geometry. It bypasses this widget's own
	// layout tween; Bounds remains the layout target. The rectangle is relative
	// to the parent's content origin, just like Bounds (screen coordinates for
	// a root widget). The callback must not mutate UI or query Bounds for this
	// widget, a descendant, or any other dependency that forms a cycle.
	PresentationBounds func() Rect
	// HitTest narrows where the widget takes input to a shape inside its bounds, for
	// something drawn across a large area that should only be there where it has ink: a
	// point it refuses goes on to whatever is beneath. x and y are from the widget's
	// corner. Nil takes the whole rectangle.
	HitTest func(x, y float64) bool
	Flex    *FlexStyle
	// Grid lays out this container's children in tracks. Flex still sizes the
	// container in its parent and supplies padding, gaps and alignment.
	Grid *GridStyle
	// GridCell places this widget when its parent has a Grid layout.
	GridCell GridCell
	// Baseline describes a custom painter's first text line for baseline layout.
	// Standard text controls provide their own default; boxes use a child or bottom edge.
	Baseline *TextBaseline
	// Glass replaces this widget's surface with Liquid Glass. It can be used on
	// any widget; content and children remain sharp inside rounded clipping.
	// Popup portals still escape ancestor clips. Nil keeps existing rendering.
	Glass             *GlassOptions
	preferred         Rect
	parked            bool // a list row waiting to be reused
	Text, Placeholder string
	// AllowResize shows a drag grip on a Textarea and lets the user change its height.
	AllowResize bool
	// LineNumbers shows source line numbers beside a Textarea's editable text.
	LineNumbers bool
	// LineNumberStart is the number of the first line, when the text is part of a
	// longer one. Zero means 1.
	LineNumberStart int
	// LineMarks shows marks beside a Textarea's line numbers, by the number a line
	// shows: a debugger's breakpoints and the line it has stopped at. A map, even an
	// empty one, keeps room for them, so the text does not move when the first comes,
	// and makes a press on a line number a GutterClick rather than a caret move.
	LineMarks map[int]LineMark
	// LineNotes are quiet words after a Textarea's lines, by the number a line shows:
	// a debugger's values beside the code that set them.
	LineNotes map[int]string
	// TextHighlights marks runs of an Input's or Textarea's text, such as the matches
	// of a search. They are drawn behind the text whether or not the field has focus.
	TextHighlights []TextHighlight
	// Tone and AccentColor recolour the widget. AccentColor wins when its alpha is non-zero.
	Tone        Tone
	AccentColor color.NRGBA
	labelFor    string // set by Element.For on a Label
	// Password masks the rendered text of an InputKind while retaining Text as
	// the editable application value.
	Password                   bool
	Variant                    Variant
	Disabled, Invalid, Checked bool
	// ReadOnly lets a text field be focused, scrolled, selected and copied, but
	// not edited. The application still sets Text.
	ReadOnly bool
	// Aside is muted words a Badge draws after its pill, in the same row (before
	// it in right-to-left text): the pill keeps the size its text gives it, and
	// the Badge is wider by the words and a gap. A bound total that waits for a
	// row says why beside its "—".
	Aside string
	// PillWidth, when above 0, is a Badge's pill width: a Badge set to a width
	// keeps that pill whether or not it has an Aside beside it.
	PillWidth float64
	// SelectOnFocus selects all of a single-line field's text when it takes
	// focus, by keyboard or by a press, so that what is typed replaces it, as a
	// NumberInput does. A later press in the focused field places the caret.
	SelectOnFocus bool

	number  *NumberInput // the control this field is the number of
	noCaret bool
	// Indeterminate displays and announces a mixed CheckboxKind selection.
	// Activation sets Checked and clears Indeterminate. Other kinds ignore it.
	Indeterminate bool
	// Inert excludes this subtree from input and focus without changing its
	// appearance. Editors can render real controls behind a selection overlay.
	Inert bool
	// SkipTab leaves the widget out of Tab and Shift+Tab, like HTML's
	// tabindex="-1": a pointer, FocusWidget and a widget's own arrow-key
	// handling can still focus it. Use it for a roving tab stop, where only
	// the current item of a strip is in the Tab order.
	SkipTab bool
	// Guide keeps a root widget and what is inside it above every dialog and
	// popover, and in reach while a modal one is open: it paints over them, takes
	// the pointer first, comes last in Tab order and stays in the accessibility
	// tree. It is for what has to go on talking to the person whatever is open, as
	// a guided tour's card does. With Inert it only paints. Menus, tooltips and
	// drags stay above it. It means nothing below the root.
	Guide bool
	// ShowAs draws a control in a state it is not in, for a picture of how it looks.
	ShowAs                *ShownState
	Value, Min, Max, Step float64
	Options               []SelectOption
	// MenuOptions, when set, builds Options as the menu opens (by pointer,
	// keyboard or OpenContextMenu), for a menu whose items are costly to keep
	// current; while it is closed, Options keeps the last set built.
	MenuOptions func() []SelectOption
	// FilterMenu makes typing in a Select's or Dropdown's open menu filter
	// each level by the typed text instead of jumping to the first row that
	// starts with it (menu_filter.go); a closed Select with the keyboard opens
	// on the first typed character to search.
	FilterMenu bool
	// OptionsAt gives a ContextMenuKind region its Options as the menu opens at a point,
	// for a region whose rows are not widgets of their own.
	OptionsAt                                     func(x, y float64) []SelectOption
	PopupBounds                                   Rect
	Parent, Trigger, CloseTarget                  string
	Open, HideClose                               bool
	ContentWidth, ContentHeight, ScrollX, ScrollY float64
	Size                                          float64
	// Truncate keeps a Text to one line, with an ellipsis when it does not fit.
	// Otherwise a Text wraps to its width.
	Truncate bool
	// TextAlign places each line of a Text across its width.
	TextAlign TextAlign
	Weight    int
	// textWrap holds a Text's wrapped lines.
	textWrap *textWrapState
	// columnRole is its part in a table's Columns, and commaBreaks a Text in a column
	// that wraps only after its commas (table_columns.go).
	columnRole  *columnRole
	commaBreaks bool
	// LabelStart puts a button's label at its start edge rather than its centre,
	// for a button that is a row of a list. Every skin honours it.
	LabelStart bool
	// Icons composes typed Lucide icons in supported component slots.
	Icons          IconSlots
	Icon, Tooltip  string
	TooltipBounds  Rect
	TooltipOptions *TooltipOptions
	Paint          func(*Renderer, Rect)
	// PaintKey, set with Paint, returns a hash of everything Paint draws from besides its
	// bounds and the renderer (application state it reads): it must change whenever that does.
	// What such a widget draws is then copied from the last frame while the key and the bounds
	// stay the same (ReuseBackend); a widget with Paint and no PaintKey is drawn every frame.
	PaintKey func() uint64
	// CullMargin opts a subtree into offscreen paint culling inside a scroll
	// area. A positive margin promises all its ordinary drawing, including
	// shadows and overflowing children, stays within that many logical pixels
	// of its bounds. Leave zero for unbounded drawing or paint side effects.
	// Layout, input, separate overlays and accessibility are unaffected.
	CullMargin float64
	// Glyph and IconOptions configure IconKind. Its natural size is 24×24.
	Glyph       lucide.Icon
	IconOptions IconOptions
	Image       *Bitmap
	// ImageSource names the picture of an Image or Avatar: a file or a data:image URL,
	// read by the UI's image loader (see UI.SetImageLoader) off the UI thread. Image is
	// what shows meanwhile, and it stays until the new picture has loaded. An Image
	// whose source has no picture, or none yet, shows a placeholder. It is read as
	// the widget is added; BindImage changes it after that.
	ImageSource          string
	ImageFit             ImageFit
	ImageRadius          float64
	ScrollArea           *ScrollAreaOptions
	scrollMotion         *scrollMotion
	scrollbar            *scrollbarActivity // the overlay bars' state (scrollbar_style.go)
	scrollTail           float64            // extent below the children, which a dialog's content area keeps
	Carousel             *CarouselOptions
	Calendar             *CalendarOptions
	DatePicker           *DatePickerOptions
	TimePicker           *TimePickerOptions
	Command              *CommandOptions
	Combobox             *ComboboxOptions
	Sheet                *SheetOptions
	AlertDialog          *AlertDialogOptions
	Resizable            *ResizableOptions
	InputOTP             *InputOTPOptions
	HoverCard            *HoverCardOptions
	ButtonGroup          *ButtonGroupOptions
	ButtonGroupSeparator *ButtonGroupSeparatorOptions
	InputGroupAddon      *InputGroupAddonOptions
	InputGroupButton     *InputGroupButtonOptions
	OnEvent              func(Event)
	// OnPointer receives captured pointer input in widget-local coordinates.
	// OnKey receives focused keyboard input before application shortcuts.
	// Return true to consume the input; false continues to ancestors and then
	// the built-in behaviour. Menus, overlays and active drags retain priority.
	OnPointer func(PointerEvent) bool
	OnKey     func(Key, Modifiers) bool
	// OnKeyUp receives a matching release for keys handled by OnKey. It also
	// follows ancestors while the widget keeps focus. Return true to consume.
	OnKeyUp func(Key, Modifiers) bool
	// OnStep advances a custom widget from UI.AnimationTime on the UI goroutine.
	// It runs for mounted widgets, including hidden ones, so custom timers can
	// settle when an ancestor becomes hidden; check UI.Visible when needed.
	// Return true when the widget needs a repaint.
	OnStep func(*UI, *Widget) bool
	// OnStepPending optionally reports timers owned by OnStep. Nil keeps idle
	// hosts polling; false allows event waiting once other work has settled.
	// OnStep still runs on every update, including input and invalidation.
	OnStepPending func() bool
	// Element.OnFrame runs only while in view and motion is enabled. Keep
	// it separate from OnStep, whose timers can run even when hidden.
	onFrame []func(float64) bool
	// svgPlay is how far an image's SVG animation has played.
	svgPlay svgPlayback
	// shimmer sweeps a highlight across the widget's text; see Element.Shimmer.
	// shimmerPhase is the step of the sweep last painted.
	shimmer      bool
	shimmerPhase float64

	Draggable bool
	DragType  string
	DragData  any
	DropTypes []string
	// DropOnSelf lets a drag land on the widget it started from, for one holding rows
	// that are not widgets of their own. CanDrop says which of them can take it.
	DropOnSelf bool
	CanDrop    func(DragEvent) bool
	DragPaint  func(*Renderer, Rect)
	FontFamily FontFamily
	Syntax     syntax.Language
	Tabs       *TabsOptions
	Chart      *ChartOptions
	honeycomb  *HoneycombOptions
	Graph      *ForceGraphOptions
	Map        *MapOptions
	Flow       *FlowOptions
	Dialog     *DialogOptions
	Popover    *PopoverOptions
	// DragBounds optionally places and sizes the pointer preview in logical
	// screen coordinates. Nil uses the label preview beside the pointer.
	// Nonfinite coordinates or nonpositive dimensions hide the preview.
	DragBounds func(DragEvent) Rect
	// DragWithin limits drop targets, edge scrolling and preview painting to
	// this container and its descendants. Empty leaves the drag unrestricted.
	DragWithin string
	// dragResizes says that a drag of this widget moves an edge and carries nothing, so
	// that what is under the pointer has no reason to scroll.
	dragResizes bool
	// DragNextTarget optionally chooses the next keyboard drop target. Empty
	// keeps the current target; returned IDs must still accept this drag.
	DragNextTarget func(reverse bool) string
	// Opacity applies to the widget and its rendered descendants as a group.
	// Content drawn in a separate overlay pass, such as an open popover, is not
	// part of that group. Nil is 1. Zero is invisible but retains layout, focus
	// and pointer interaction, except for native system web views: they publish
	// no visible region unless fully opaque, so their native browser is not shown.
	Opacity *float64
	// DragOpacity applies to both the default and custom pointer preview.
	// Nil is 0.65. DragPaint receives the preview bounds, with 32px for effects.
	DragOpacity *float64
	// DragPicture names a widget to carry as the pointer preview: a picture of it, taken
	// as the drag starts, with the point that was pressed staying under the pointer.
	// It lifts off with a shadow, at once under reduced motion. Nil DragOpacity is 0.92
	// here. It takes the place of DragBounds and DragPaint while the widget exists.
	DragPicture      string
	cursor           int
	selectionAnchor  int
	editHistory      *textEditHistory
	textPresentation *textPresentation
	textBoundaries   *textBoundaries
	syntaxPaint      *syntaxPaint
	selectSearch     *typeaheadSearch
	preferredColumn  int
	returnFocus      string
	parent           *Widget
	parentLookup     widgetParentLookup
	inputGroup       inputGroupLayout
	buttonGroup      *buttonGroupState
	component        *componentHooks
	// WindowDrag makes the widget a handle that moves the window. See Element.WindowDrag.
	WindowDrag     bool
	fileDrop       func([]string) error
	mount          *elementMount
	custom         *customElementBinding
	carouselMotion *carouselMotion

	// PaintControl optionally replaces a leaf control's appearance. It receives
	// a display copy with world bounds and inherited disabled state. Return false
	// to use the standard painter. Input, layout and focus remain owned by UI.
	// Paint callbacks must not mutate the UI or retain the display copy.
	PaintControl func(*Renderer, *Widget, ControlState) bool
	// PaintFrame replaces an input, textarea, or input group's frame. Returning
	// true preserves native editable text, selection, composition and caret paint
	// without drawing the standard frame. The widget is a display copy in world
	// coordinates; callbacks must not mutate it or retain it.
	PaintFrame func(*Renderer, *Widget, ControlState) bool
}

// UI owns interaction state. All methods and callbacks run on the application's update goroutine.
type UI struct {
	// scenes are the scene transitions playing, by container; see ShowScene.
	scenes map[string]*sceneState
	// sceneSuppress leaves out what scenes do to pages, while drawing or measuring a
	// component flying between them.
	sceneSuppress bool
	// heldScrollbars says by axis, vertical first, which scroll areas show no bar for now:
	// see dockView.holdScrollbars.
	heldScrollbars   map[*Widget][2]bool
	touchActivation  *TouchActivation
	structuralStates map[string]*structuralStateRegistry
	morphStates      map[string]*morphStateRegistry
	textScale        float64
	locale           *Locale

	accessibility                                *accessibilityState
	typeaheadNow                                 func() time.Time // SetTypeaheadClock; nil reads the wall clock
	renderTheme                                  Theme
	elementPick                                  *elementPick
	removalObservers                             map[AccessibilityID][]*removalObserver
	bound                                        map[string][]boundEntry   // by widget ID
	forms                                        []*Forms                  // for a bound error, newest last
	flushers                                     []func() bool             // what else Flush runs
	quiet                                        int                       // a binding is writing to a control
	landing                                      bool                      // a binding is overriding a focused field, as an edit needs
	hostKeys                                     func(Key, Modifiers) bool // what the window host binds, after OnKey
	pointerModifiers                             Modifiers
	numberDrag                                   *NumberInput  // the field being dragged, once a press has become a drag
	accessibilityHold                            float64       // AnimationTime that panels arrive
	deferBinds                                   bool          // a tree is being registered
	staging                                      bool          // a copy used to validate, whose events are nobody's
	errorToaster                                 *Toaster      // shows action errors by default
	actionStall                                  time.Duration // replaces actionStallAfter in tests
	trace                                        uiTrace
	hasCustom                                    bool      // avoids custom-only scheduling/hit testing for existing hosts
	customEventQueue                             *[]func() // shared with atomic Element registration
	repaint                                      surfaceRepaint
	kids                                         childIndex
	orderIndex                                   map[string][]*Widget // see indexedChildren
	drawScale                                    float64              // the scale of the renderer that last drew the tree
	drawing                                      bool                 // drawPrepared is drawing the tree
	reuseKeys                                    map[*Widget]uint64   // the keys of the draw (reuse_key.go)
	reuseOwn                                     map[*Widget]uint64   // what each widget itself was in the last draw
	reuseFrame                                   uint64
	widgetsGen                                   uint64 // bumped when widgets are added, removed or reordered
	parentLookupOwner                            uint64
	skin                                         Skin
	effectsStarted, effectsReduced, effectsCaret bool
	inLayout, layoutSnap                         bool
	snapEffects                                  bool
	effectsViewport                              Rect
	menuExits                                    []menuExit
	exiting                                      []string
	motionExits                                  []string
	paintExit                                    string
	selections                                   map[selectionKey]*selectionEffect
	Motion                                       *MotionTheme
	metrics                                      Metrics
	// ReportsSecondaryRelease says the host calls SecondaryPointerUp, so a secondary
	// press can be held and dragged, as a workspace's panel is by its header, with its
	// context menu opened on the release instead.
	ReportsSecondaryRelease         bool
	ReducedMotion                   bool
	widgets                         []*Widget
	byID                            map[string]*Widget
	hover, focused, captured        string
	resizing                        bool
	windowFocused, windowFocusKnown bool
	resizeStartY, resizeHeight      float64
	resizeInverse                   affine
	focusVisible                    bool
	pressFocused                    string // what a pointer press last left focused
	OnEvent                         func(Event)
	// OnActionError hears an action that failed, panicked, stalled or was refused.
	// Set it before the window shows. It can run on any goroutine, the UI thread
	// included when a binding fails to apply, so it must not block. It returns true
	// to say it has told the user. Otherwise the user sees a toast, so a failure is
	// never only in a log. See ActionToast.
	OnActionError func(*ActionError) bool
	// OnKey handles application shortcuts after active menus, drags, overlays
	// and separator interactions. Return true to consume the key, or false to
	// retain normal focus navigation and text editing.
	OnKey func(Key, Modifiers) bool
	// OnKeyUp hears every key release, focus or no focus, and consumes nothing.
	OnKeyUp func(Key, Modifiers)
	// ArrangeFocusOrder optionally rearranges the order Tab and Shift+Tab visit
	// controls in. It receives every widget ID in tree order and returns them in
	// the order Tab should follow; IDs it leaves out keep their tree order after
	// the ones it returns, and unknown IDs are ignored. Tab still skips widgets
	// that are not tab stops, and popovers keep focus inside themselves. Called
	// on the UI goroutine for each Tab press; it must not change the UI.
	ArrangeFocusOrder func(ids []string) []string
	// QuietProgrammaticFocus stops focus that code moves from opening the
	// focused control's tooltip: FocusWidget, an overlay focusing its first
	// control as it opens, and focus returning when it closes. The focus ring
	// still shows. Tab, arrow-key navigation and NavigateFocus still open it.
	QuietProgrammaticFocus bool
	// quietFocusTooltip is set while code, not the keyboard, moves focus: the
	// focus ring still shows, but the control's tooltip does not open.
	quietFocusTooltip bool
	// keyboardTooltipFocus is the control whose tooltip keyboard focus opened.
	// Code focusing it again (after rebuilding it, say) keeps the tooltip.
	keyboardTooltipFocus string
	Clipboard            Clipboard
	// TransitionShaderValidator is installed by a GPU host, with SetTransitionShaderValidator,
	// to compile custom transition shaders.
	TransitionShaderValidator func(*TransitionShader) error
	// uncheckedShaders are widgets given a custom shader before there was a validator.
	uncheckedShaders           []string
	textSelecting              string
	textThumb                  string   // the Textarea whose scroll thumb is held
	textThumbGrab              float64  // where on the thumb it was taken
	hostTextEditing            bool     // the host edits text fields with the platform's own controls
	hostMarked                 hostMark // the composition of a host that keeps it as text
	textSelectAll              string   // a double-click selected this field's text: a drag held after it keeps the selection
	pressGaveFocus             string   // the field the press now under way gave focus to
	textClick                  textClickState
	selectMenu                 *selectMenu
	menuPointer                bool
	menuCapture                int
	pointerX, pointerY         float64
	pointerDownX, pointerDownY float64
	hasPointer                 bool
	pointerPressed             bool
	pointerActive              bool
	Viewport                   Rect
	// ModalArea, when it is set and reports true, is where a modal panel lays itself
	// out and dims what is behind it, in place of the whole Viewport. An editor showing
	// a window of a design keeps the window's dialogs and sheets over that window.
	ModalArea func(w *Widget) (area Rect, ok bool)
	// AnimationTime is elapsed seconds. Headless renderers leave it at zero;
	// native adapters advance it without modifying widget or interaction state.
	textInput     *TextInputSession
	AnimationTime float64
	// Scrollbars is how scroll areas draw their scrollbars (ScrollAreaOptions.Scrollbars
	// overrides it for one area). The zero value is a thin thumb, always shown.
	Scrollbars       ScrollbarStyle
	hasFlex          bool
	sizingContent    bool // measuring for a window that takes its size from its content
	flexMeasureCache map[flexMeasureKey]ElementSize
	flexScratch      *flexItemScratch
	heightFree       map[*Widget]heightFreeState // the walk's height-free answers (layout_height_free.go)
	columnPass       uint64                      // counts layouts, for tables' Columns (table_columns.go)
	// MeasureWidget optionally supplies natural border-box dimensions for leaves.
	MeasureWidget    func(*Widget) (float64, float64)
	rendererMeasurer weak.Pointer[rendererMeasurerBinding]
	// MeasureTextBaseline supplies the actual font's baseline within a line box.
	// GPU hosts install Renderer.MeasureTextBaseline alongside MeasureWidget.
	MeasureTextBaseline   func(FontFamily, float64, int, float64) float64
	overlays              []string
	raised                map[string]bool // raised layers in overlays (raised_layers.go)
	scrollDrag            *scrollDrag
	scrollGesture         *scrollGesture
	scrollChanged         bool
	scrollCancelled       bool // suppress explicit tails after cancellation, while allowing initial updates
	wheelModifiers        Modifiers
	wheelPrecise          bool // the scroll input being routed comes from a device that reports exact distances (a touchpad)
	scrollTouch           *scrollTouch
	fingerPressing        bool // the pointer press being routed is a finger's
	fingerLifting         bool // the pointer release being routed is a finger's
	outsidePointer        bool
	dismissedTooltip      string
	pinched               *Widget // what two fingers on a touchscreen move and zoom
	tooltipHoverAt        float64
	tooltipBlockedUntil   float64
	shownTooltip          string
	tooltipShown          string
	tooltipPointerPressed bool
	// TooltipTiming controls opening delays for attached tooltips.
	TooltipTiming TooltipTiming
	tooltip       tooltipState
	drag          *dragSession
	takingPicture bool // drawing a widget into a layer of its own
	settle        *dragSettle
	carouselDrag  *carouselDrag
	resizableDrag *resizableDrag
}

func NewUI() *UI {
	return &UI{renderTheme: NeutralLight(), byID: make(map[string]*Widget), TooltipTiming: TooltipTiming{SkipDelay: 300 * time.Millisecond}}
}

func (ui *UI) Add(w *Widget) error {
	if err := ui.add(w); err != nil {
		return err
	}
	// Under wails3 dev, a widget added to a window kept across a rebuild.
	widgetAdded(ui, w)
	return nil
}

func (ui *UI) add(w *Widget) error {
	if w == nil || w.ID == "" {
		return fmt.Errorf("widget requires an ID")
	}
	if ui.byID[w.ID] != nil {
		return fmt.Errorf("duplicate widget ID %q", w.ID)
	}
	if len(w.pendingBinds) > 0 && !ui.deferBinds {
		defer ui.startBindsOf(w)
	}
	if err := validateDirection(w.Direction); err != nil {
		return err
	}
	if err := ui.validateParent(w); err != nil {
		return err
	}
	if err := ui.validateResizableChild(w); err != nil {
		return err
	}
	if err := validateGrid(w); err != nil {
		return err
	}
	if err := validateFlex(w.Flex); err != nil {
		return err
	}
	if err := validateWidgetEffects(w); err != nil {
		return err
	}
	if err := validateGlass(w); err != nil {
		return err
	}
	if err := validateTooltip(w); err != nil {
		return err
	}
	switch w.Kind {
	case TabsKind, TabsListKind, TabsContentKind, TabKind:
		if err := ui.validateTabs(w); err != nil {
			return err
		}
	case ChartKind:
		if err := validateChart(w); err != nil {
			return err
		}
	case honeycombKind:
		if err := validateHoneycomb(w); err != nil {
			return err
		}
	case ForceGraphKind:
		if err := validateForceGraph(w); err != nil {
			return err
		}
	case MapKind:
		if err := validateMap(w); err != nil {
			return err
		}
	case FlowKind:
		if err := validateFlow(w); err != nil {
			return err
		}
	case ComboboxKind:
		if err := ui.validateCombobox(w); err != nil {
			return err
		}
	case InputOTPKind:
		if err := validateInputOTP(w); err != nil {
			return err
		}
	case HoverCardKind:
		if err := ui.validateHoverCard(w); err != nil {
			return err
		}
	case ButtonGroupKind, ButtonGroupTextKind, ButtonGroupSeparatorKind:
	case InputGroupKind, InputGroupAddonKind, InputGroupTextKind, InputGroupButtonKind:
		if err := ui.validateInputGroup(w); err != nil {
			return err
		}
	case tooltipContentKind:
		w.Open = false
	case FlexKind, ButtonKind, CheckboxKind, SwitchKind, InputKind, TextareaKind, ToggleKind, dialogCloseKind,
		LabelKind, TextKind, BadgeKind, CardKind, SeparatorKind, ProgressKind, SkeletonKind, AlertKind, AvatarKind, CustomKind, BreadcrumbKind,
		KbdKind, SpinnerKind, EmptyKind, ItemKind, ImageKind, IconKind:
	case CommandKind:
		if err := ui.validateCommand(w); err != nil {
			return err
		}
	case SheetKind, AlertDialogKind:
		if err := ui.validateModalPanel(w); err != nil {
			return err
		}
	case ResizableKind:
		if err := validateResizable(w); err != nil {
			return err
		}
	case resizableHandleKind:
	case CollapsibleKind, CollapsibleContentKind:
		if err := ui.validateCollapsible(w); err != nil {
			return err
		}
	case DatePickerKind:
		if err := ui.validateDatePicker(w); err != nil {
			return err
		}
	case TimePickerKind:
		if err := validateTimePicker(w); err != nil {
			return err
		}
	case CalendarKind:
		if err := validateCalendar(w); err != nil {
			return err
		}
		if err := ui.validateCalendarNavigation(w); err != nil {
			return err
		}
	case CarouselKind:
		if err := validateCarousel(w); err != nil {
			return err
		}
		if ui.byID[w.ID+"::previous"] != nil || ui.byID[w.ID+"::next"] != nil {
			return fmt.Errorf("carousel control ID already exists")
		}
	case PopoverKind:
		if err := ui.validatePopover(w); err != nil {
			return err
		}
	case DialogKind:
		if err := ui.validateDialog(w); err != nil {
			return err
		}
	case ScrollAreaKind:
		if err := validateScrollArea(w); err != nil {
			return err
		}
	case RadioKind, AccordionKind, ToggleGroupKind, PaginationKind:
		if err := ui.validateGroup(w); err != nil {
			return err
		}
	case SliderKind:
		if w.Max <= w.Min || w.Step <= 0 {
			return fmt.Errorf("slider requires Max > Min and Step > 0")
		}
	case SelectKind, DropdownKind, ContextMenuKind:
		if err := validateSelect(w); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported widget kind %q", w.Kind)
	}
	if w.custom != nil {
		ui.hasCustom = true
	}
	if isFlexContainer(w) || w.custom != nil {
		ui.hasFlex = true
	}
	w.textScale = ui.TextScale()
	w.metrics = &ui.metrics
	w.preferred = w.Bounds
	if anchoredPopover(w) {
		if w.Parent == "" {
			w.Parent = ui.byID[w.Popover.AnchorID].Parent
		}
		ui.hasFlex = true
	}
	w.parent = ui.byID[w.Parent]
	w.cursor = len([]rune(w.Text))
	w.selectionAnchor = w.cursor
	w.preferredColumn = -1
	w.accessibilityID = AccessibilityID(accessibilitySequence.Add(1))
	ui.widgets = append(ui.widgets, w)
	ui.widgetsGen++
	ui.byID[w.ID] = w
	ui.localizeWidget(w, ui.Locale())
	if w.Kind == ComboboxKind {
		if err := ui.initCombobox(w); err != nil {
			return err
		}
	}
	if w.Kind == InputOTPKind {
		initInputOTP(w)
	}
	if w.Kind == HoverCardKind {
		ui.initHoverCard(w)
		w.parent = ui.byID[w.Parent]
	}
	if w.Kind == CommandKind {
		if err := ui.initCommand(w); err != nil {
			return err
		}
	}
	if isModalPanel(w) {
		if err := ui.initModalPanel(w); err != nil {
			return err
		}
	}
	if w.Kind == ResizableKind {
		ui.hasFlex = true
		if err := ui.initResizable(w); err != nil {
			return err
		}
	}
	if p := ui.byID[w.Parent]; p != nil && p.Kind == ResizableKind && w.Kind != resizableHandleKind {
		if err := ui.syncResizable(p); err != nil {
			return err
		}
	}

	if w.Kind == DatePickerKind {
		if err := ui.initDatePicker(w); err != nil {
			return err
		}
	}
	if w.Kind == TimePickerKind {
		if err := ui.initTimePicker(w); err != nil {
			return err
		}
	}
	if w.Kind == CalendarKind {
		ui.hasFlex = true
		ui.initCalendar(w)
		w.Calendar.textScale = ui.TextScale()
		if err := ui.initCalendarNavigation(w); err != nil {
			return err
		}
	}
	if w.Kind == CarouselKind {
		ui.hasFlex = true
		if err := ui.initCarousel(w); err != nil {
			return err
		}
	}
	if w.Kind == DialogKind && !w.HideClose {
		if err := ui.Add(&Widget{ID: w.ID + "::close", Parent: w.ID, Kind: dialogCloseKind, CloseTarget: w.ID, Bounds: Rect{w.Bounds.W - 34, 16, 16, 16}}); err != nil {
			return err
		}
	}
	if isOverlay(w) && w.Open {
		ui.overlays = append(ui.overlays, w.ID)
	}
	ui.localizeWidget(w, defaultLocale)
	ui.showImageSource(w)
	return nil
}

func (ui *UI) emit(w *Widget, t EventType, value any) {
	var invocationID AccessibilityID
	if t == Click {
		invocationID = ui.accessibilityClickSource(w)
	}
	if w != nil && w.Kind == TimePickerKind {
		switch t {
		case Change:
			if _, ok := value.(string); ok {
				// Text editing publishes a draft string. Applications only see
				// committed TimeOfDay changes.
				return
			}
		case Commit:
			if _, ok := value.(string); ok {
				_ = ui.commitTimePicker(w, true)
				return
			}
		}
	}
	if w.custom != nil {
		switch t {
		case Focus:
			ui.customEvent(w, CustomElementEvent{Kind: CustomFocus})
		case Blur:
			ui.customEvent(w, CustomElementEvent{Kind: CustomBlur})
		case WindowFocus:
			focused, _ := value.(bool)
			ui.customEvent(w, CustomElementEvent{Kind: CustomWindowFocus, WindowFocused: focused})
		}
	}
	e := Event{Type: t, ID: w.ID, Value: value, Group: w.Group}
	ui.deliver(w, e, nil)
	if t == Click {
		ui.recordAccessibilityInvocation(invocationID)
	}
}

// hit is the widget a press at x, y reaches.
func (ui *UI) hit(x, y float64) *Widget { return ui.hitFor(x, y, false) }

// hitFor is hit, or with hover the widget the pointer is over, which can also be
// one that only shows a tooltip, as a StatusDot does, and lets presses through.
func (ui *UI) hitFor(x, y float64, hover bool) *Widget {
	order := ui.paintOrder()
	for i := len(order) - 1; i >= 0; i-- {
		w := order[i]
		if !hover && w.component != nil && w.component.hoverOnly {
			continue
		}
		if w.acceptsInput() && ui.available(w) && !(w.Kind == BreadcrumbKind && w.Checked) && ui.pointVisible(w, x, y) && ui.containsPoint(w, x, y) {
			return w
		}
	}
	return nil
}

func (ui *UI) setFocus(w *Widget, keyboard bool) {
	ui.setFocusWithTabs(w, keyboard, true)
}

func (ui *UI) setFocusWithTabs(w *Widget, keyboard, activateTabs bool) {
	if w != nil && w.custom != nil && !w.custom.options.Focusable {
		w = nil
	}
	defer ui.tooltipFocusChanged()
	ui.focusVisible = keyboard
	id := ""
	if w != nil {
		id = w.ID
	}
	if ui.focused == id {
		return
	}
	ui.interruptWheelBurst()
	ui.textInput.Cancel()
	var carousels []carouselFocusChange
	if keyboard && w != nil {
		if !ui.prepareCarouselFocus(w) {
			return
		}
		carousels = ui.revealCarouselFocus(w)
	}
	old := ui.byID[ui.focused]
	if old != nil && old.Kind == CalendarKind {
		old.Calendar.lastFocusedDate = old.Calendar.focusedDate
	}
	if old != nil && old.Kind == TimePickerKind && old != w {
		// Leaving the field commits a valid draft. An invalid draft stays
		// visible with Invalid set until the user corrects or reverts it.
		_ = ui.commitTimePicker(old, false)
	}
	if old != nil && (ui.tooltip.owner == old.ID || ui.tooltip.pending == old.ID) {
		ui.closeTooltip()
	}
	ui.focused = id
	if id != ui.keyboardTooltipFocus {
		ui.keyboardTooltipFocus = ""
	}
	if root := ui.managedTabs(w); root != nil {
		root.Tabs.roving = id
	}
	ui.textSelecting, ui.textThumb = "", ""
	ui.dismissedTooltip = ""
	if w != nil {
		ui.scrollIntoView(w)
		if w.Kind == InputOTPKind {
			ui.inputOTPFocus(w)
		}
		if w.Kind == InputKind || w.Kind == TextareaKind || w.Kind == TimePickerKind {
			p := ui.textPresentationFor(w)
			if !p.restoredScroll {
				p.reveal = true
			}
		}
		if w.SelectOnFocus && isSingleLineEditor(w) {
			w.selectionAnchor, w.cursor = 0, len([]rune(w.Text))
		}
	}
	if old != nil {
		ui.emit(old, Blur, nil)
	}
	if w != nil && ui.focused == id && ui.byID[id] == w {
		root := ui.managedTabs(w)
		var revision uint64
		if root != nil {
			revision = root.Tabs.revision
		}
		ui.emit(w, Focus, nil)
		if activateTabs && root != nil && root.Tabs.ActivationMode != TabsManual && ui.currentTabs(root, revision) && ui.byID[id] == w && ui.focused == id && ui.focusAvailable(w) {
			_ = ui.setTabsValue(root, w.Choice)
		}
	}
	ui.publishCarouselFocus(carousels)
	ui.hoverCardFocusChanged()
	ui.comboboxFocusChanged()
	ui.popoverFocusChanged()
	ui.tooltipFocusChanged()
}

func (ui *UI) PointerMove(x, y float64) {
	ui.pointerActive = true
	moved := !ui.hasPointer || x != ui.pointerX || y != ui.pointerY
	// Hosts may deliver this frame's wheel before updating pointer state. Do
	// not interrupt a burst which already started at the new coordinates.
	if g := ui.scrollGesture; moved && g != nil && (x != g.x || y != g.y) {
		ui.interruptWheelBurst()
	}

	ui.pointerX, ui.pointerY, ui.hasPointer = x, y, true
	if ui.elementPickMove(x, y) {
		return
	}
	if ui.tooltipPointerMove(x, y) {
		return
	}
	// Menus paint above the retained tree. Labels and component hooks beneath
	// them must not consume their hover; outside moves still reach menubars.
	if ui.selectMenu != nil {
		if depth, _ := ui.menuHit(x, y); depth >= 0 {
			if moved {
				ui.hoverSelect(x, y)
			}
			return
		}
	}
	if ui.componentPointer(pointerMove, x, y) {
		return
	}
	if ui.hoverCardPointerMove(x, y) {
		return
	}
	if ui.textPointerMove(x, y) {
		return
	}
	if ui.resizablePointerMove(x, y) {
		return
	}
	if ui.carouselPointerMove(x, y) {
		return
	}
	if ui.dragPointerMove(x, y) {
		return
	}
	if ui.scrollDrag != nil {
		ui.dragScroll(x, y)
		return
	}
	if ui.selectMenu != nil {
		if moved {
			ui.hoverSelect(x, y)
		}
		return
	}
	ui.comboboxPointerMove(x, y, moved)
	ui.commandPointerMove(x, y, moved)
	oldHover := ui.hover
	ui.hover = ""
	if w := ui.hitFor(x, y, true); w != nil {
		ui.hover = w.ID
	}
	if ui.hover != oldHover {
		ui.tooltipHoverAt = ui.AnimationTime
		// Moving the mouse elsewhere says nothing about the control keyboard focus
		// is on. Pointing at it does.
		if !ui.focusVisible || ui.dismissedTooltip != ui.focused || ui.hover == ui.focused {
			ui.dismissedTooltip = ""
		}
	}
	ui.hoverTooltip()
	ui.chartPointerMove(x, y)
	ui.honeycombPointerMove(x, y)
	ui.graphPointerMove(x, y)
	ui.mapPointerMove(x, y)
	ui.flowPointerMove(x, y)
	ui.customHoverMove(x, y)
	ui.componentHover(x, y)
	if ui.movePointerHandler(x, y) {
		return
	}
	if w := ui.byID[ui.captured]; w != nil && ui.available(w) && w.Kind == SliderKind {
		ui.slide(w, x, y)
	}
	if w := ui.byID[ui.captured]; w != nil && ui.available(w) && ui.resizing {
		ui.resize(w, x, y)
	}
}

func (ui *UI) PointerDown(x, y float64) { ui.PointerDownWithModifiers(x, y, Modifiers{}) }

// PointerDownWithModifiers supports Shift-click selection in text controls.
func (ui *UI) PointerDownWithModifiers(x, y float64, mods Modifiers) {
	defer func() { ui.pressFocused = ui.focused }()
	ui.keyboardTooltipFocus = ""
	ui.interruptWheelBurst()
	if ui.tooltipPointerDown(x, y) {
		return
	}
	tooltip := ui.tooltipOwner()
	if tooltip == nil {
		tooltip = ui.byID[ui.tooltip.pending]
	}
	ui.closeTooltip()
	defer ui.dismissTooltip(tooltip)
	ui.cancelPointerHandlers()
	ui.textSelecting, ui.textThumb = "", ""
	ui.CancelDrag()
	ui.cancelCarouselPointer()
	ui.cancelResizablePointer()
	ui.pointerX, ui.pointerY, ui.hasPointer = x, y, true
	ui.pointerDownX, ui.pointerDownY = x, y
	ui.pointerPressed = true
	ui.pointerActive = true
	if ui.elementPickDown(x, y) {
		return
	}
	if ui.selectMenu != nil {
		ui.selectPointerDown(x, y)
		return
	}
	if ui.componentPointer(pointerDown, x, y) {
		return
	}
	if ui.hoverCardPointerDown(x, y) {
		return
	}
	if ui.comboboxPointerDown(x, y) {
		return
	}
	if ui.overlayPointerDown(x, y) {
		return
	}
	if ui.resizablePointerDown(x, y) {
		return
	}
	if ui.scrollPointerDown(x, y) {
		return
	}
	if ui.commandPointerDown(x, y) {
		return
	}
	if ui.carouselPointerDown(x, y) {
		return
	}
	if ui.inputGroupPointerDown(x, y) {
		return
	}
	w := ui.hit(x, y)
	if ui.tabsPointerDown(w, x, y, mods) {
		return
	}
	ui.pressGaveFocus = ""
	if w == nil || !isOverlay(w) {
		before := ui.focused
		ui.setFocus(w, false)
		if w != nil && before != w.ID && ui.focused == w.ID {
			ui.pressGaveFocus = w.ID
		}
	}
	ui.captured = ""
	ui.resizing = false
	if w == nil {
		return
	}
	ui.captured = w.ID
	if ui.widgetPointer(w, PointerPress, x, y, mods) {
		return
	}
	b := ui.worldBounds(w)
	lx, ly := ui.inputPoint(w, x, y)
	if w.Kind == TextareaKind && w.AllowResize && ui.inputGroupOwner(w) == nil && lx >= b.X+b.W-12 && ly >= b.Y+b.H-12 {
		ui.resizing = true
		ui.resizeStartY, ui.resizeHeight = ly, w.Bounds.H
		ui.resizeInverse = ui.widgetMatrix(w, nil).inverted()
	}
	if w.Kind == SliderKind {
		ui.slide(w, x, y)
	}
	if w.Kind == CalendarKind {
		ui.calendarPointerDown(w, x, y)
	}
	if w.Kind == ChartKind && ui.chartPointerDown(w, x, y) {
		return
	}
	if w.Kind == honeycombKind && ui.honeycombPointerDown(w, x, y) {
		return
	}
	if w.Kind == ForceGraphKind && ui.graphPointerDown(w, x, y) {
		return
	}
	if !ui.resizing && ui.timePickerPointerDown(w, x, y) {
		return
	}
	if !ui.resizing && ui.textPointerDown(w, x, y, mods.Shift) {
		return
	}
	if !ui.resizing {
		ui.prepareDrag(w, x, y)
	}
}

func (ui *UI) PointerUp(x, y float64) {
	if ui.elementPickUp(x, y) {
		ui.pointerPressed = false
		return
	}
	if ui.tooltipPointerUp(x, y) {
		return
	}
	ui.pointerX, ui.pointerY, ui.hasPointer = x, y, true
	ui.pointerPressed = false
	ui.pointerActive = true
	// Release belongs to the menu that captured the press, even when that
	// press dismissed it or the pointer has since moved over another control.
	if ui.menuPointer {
		ui.selectPointerUp(x, y)
		return
	}
	if ui.selectMenu != nil {
		return
	}
	if ui.componentPointer(pointerUp, x, y) {
		return
	}
	if ui.hoverCardPointerUp(x, y) {
		return
	}
	if ui.textPointerUp(x, y) {
		return
	}
	if ui.resizablePointerUp(x, y) {
		return
	}
	if ui.carouselPointerUp(x, y) {
		return
	}
	if ui.drag != nil {
		if ui.drag.active {
			ui.dragPointerMove(x, y)
			ui.finishDrag(false)
			return
		}
		ui.drag = nil
	}
	if ui.outsidePointer {
		ui.outsidePointer = false
		return
	}
	if ui.scrollDrag != nil {
		ui.dragScroll(x, y)
		ui.scrollDrag = nil
		return
	}
	if ui.comboboxPointerUp(x, y) {
		return
	}
	if ui.commandPointerUp(x, y) {
		return
	}
	w := ui.byID[ui.captured]
	ui.captured = ""
	resizing := ui.resizing
	ui.resizing = false
	if w == nil {
		return
	}
	if !ui.available(w) {
		ui.widgetPointer(w, PointerCancel, x, y, Modifiers{})
		return
	}
	if ui.widgetPointer(w, PointerRelease, x, y, Modifiers{}) {
		return
	}
	if resizing {
		ui.resize(w, x, y)
		return
	}
	if w.Kind == SliderKind {
		ui.slide(w, x, y)
		ui.emit(w, Commit, w.Value)
		return
	}
	if w.Kind == CalendarKind {
		ui.calendarPointerUp(w, x, y)
		return
	}
	if w.Kind == ForceGraphKind {
		ui.graphPointerUp(w, x, y)
		return
	}
	if ui.hit(x, y) == w {
		if ui.managedTabs(w) != nil {
			ui.emit(w, Click, nil) // Selection already occurred on pointer press.
		} else {
			ui.activate(w)
		}
	}
}

// CancelPointer drops capture without a click, for focus loss or an interrupted touch.
func (ui *UI) CancelPointer() {
	ui.CancelElementPick()
	ui.tooltipPointerPressed = false
	if ui.tooltip.owner != "" {
		ui.dismissedTooltip = ui.tooltip.owner
	}
	ui.closeTooltip()
	ui.cancelPointerHandlers()
	ui.scrollTouch = nil
	ui.pinched = nil
	ui.CancelScroll()
	ui.pointerPressed = false
	ui.pointerActive = false
	ui.cancelHoverCardPointer()
	ui.cancelResizablePointer()
	ui.textSelecting, ui.textThumb = "", ""
	ui.CancelDrag()
	ui.cancelCarouselPointer()
	ui.captured = ""
	ui.hover = ""
	ui.resizing = false
	ui.menuPointer = false
	ui.cancelMenuPointer()
	ui.scrollDrag = nil
	ui.outsidePointer = false
}

func (ui *UI) resize(w *Widget, x, y float64) {
	// Keep the capture basis fixed as resizing moves a centred origin.
	_, y = ui.resizeInverse.point(x, y)
	height := max(64, ui.resizeHeight+y-ui.resizeStartY)
	if height != w.Bounds.H {
		ui.SnapLayout()
		w.Bounds.H = height
		if w.Flex != nil {
			// Layout recomputes Bounds from the flex style, so the new height
			// has to live there or the next frame snaps back.
			w.Flex.Height = Px(height)
		}
		ui.emit(w, Resize, w.Bounds)
	}
}

func (ui *UI) activate(w *Widget) {
	if w.Kind == BreadcrumbKind && w.Checked {
		return
	}
	ui.dismissTooltip(w)
	if w.Kind == DatePickerKind {
		ui.toggleDatePicker(w)
		ui.emit(w, Click, nil)
		return
	}
	if w.CloseTarget != "" {
		_ = ui.CloseOverlay(w.CloseTarget)
	}
	if target := ui.byID[w.Trigger]; target != nil {
		if target.Kind == CollapsibleKind {
			_ = ui.ToggleCollapsible(target.ID)
		} else {
			_ = ui.OpenOverlay(target.ID)
		}
	}
	if w.Kind == SelectKind || w.Kind == DropdownKind {
		ui.openSelect(w)
	}
	if w.Kind == RadioKind || w.Kind == TabKind || w.Kind == PaginationKind {
		ui.pick(w)
	}
	if w.Kind == AccordionKind {
		ui.expand(w)
	}
	if w.Kind == ToggleGroupKind {
		ui.toggleGroup(w)
	}
	if w.Kind == CheckboxKind || w.Kind == SwitchKind || w.Kind == ToggleKind {
		w.Checked = !w.Checked || w.Kind == CheckboxKind && w.Indeterminate
		w.Indeterminate = false
		ui.emit(w, Change, w.Checked)
	}
	ui.emit(w, Click, nil)
}

func (ui *UI) slide(w *Widget, x, y float64) {
	x, _ = ui.inputPoint(w, x, y)
	b := ui.worldBounds(w)
	span := b.W - 16
	if span <= 0 {
		return
	}
	fraction := clamp((x-b.X-8)/span, 0, 1)
	ui.setSlider(w, w.Min+fraction*(w.Max-w.Min))
}

func (ui *UI) Draw(r *Renderer) {
	ui.drawViewport(r, Rect{W: float64(r.width) / r.scale, H: float64(r.height) / r.scale})
}

// DrawViewport draws within an explicit logical layout area. Hosts whose GPU
// targets round fractional pixel dimensions up should pass their logical window
// bounds here, so padding pixels do not change layout or input coordinates.
// It does not change the renderer's scale or add a drawing clip.
func (ui *UI) DrawViewport(r *Renderer, viewport Rect) {
	if !validRenderBounds(viewport) {
		panic("invalid logical drawing viewport")
	}
	ui.Viewport = viewport
	ui.drawViewport(r, viewport)
}

func (ui *UI) drawViewport(r *Renderer, viewport Rect) {
	r.skin = ui.skin
	ui.noteDrawScale(r)
	if ui.MeasureTextBaseline == nil {
		ui.MeasureTextBaseline = r.MeasureTextBaseline
	}
	if ui.hasFlex {
		if ui.MeasureWidget == nil {
			ui.SetRendererMeasurer(r)
		}
		if err := ui.Layout(viewport); err != nil {
			panic(err)
		}
	}
	if ui.Viewport.W <= 0 || ui.Viewport.H <= 0 {
		ui.Viewport = viewport
	}
	ui.layoutDatePickers()
	ui.layoutCommands()
	ui.layoutComboboxes()
	ui.layoutPopovers()
	ui.StepHoverCards()
	ui.StepMenus()
	ui.StepEffects()
	ui.prepareTextPresentation(r, viewport.W)
	ui.drawPrepared(r)
}

// DrawPrepared draws a tree already arranged by Layout. Call Layout again after
// changing widget geometry, content, or visibility, and Update to advance timers.
// Native adapters use this to share one layout between input and rendering.
func (ui *UI) DrawPrepared(r *Renderer) {
	if trace.IsEnabled() {
		defer trace.StartRegion(context.Background(), "fluidui.draw").End()
	}
	ui.noteDrawScale(r)
	ui.StepEffects()
	ui.prepareTextPresentation(r, ui.Viewport.W)
	ui.drawPrepared(r)
}

func (ui *UI) drawPrepared(r *Renderer) {
	if trace.IsEnabled() {
		defer trace.StartRegion(context.Background(), "fluidui.draw-tree").End()
	}
	ui.renderTheme = r.Theme
	ui.childIndexOn()
	ui.drawing = true
	clear(ui.reuseKeys)
	ui.reuseFrame++
	defer func() { ui.childIndexOff(); ui.drawing = false }()
	ui.repaint.begin()
	ui.drawTree(r, "")
	ui.drawSharedMorphs(r, "")
	ui.drawExits(r)
	for _, id := range ui.overlays {
		if w := ui.byID[id]; ui.visible(w) {
			if ui.raised[id] {
				ui.drawRaisedLayer(r, w)
				continue
			}
			ui.drawNode(r, w)
			ui.drawSharedMorphs(r, id)
		}
	}
	ui.drawGuides(r)
	ui.drawMenuExits(r)
	ui.drawSelectMenu(r)
	ui.drawTooltip(r)
	if ui.drag != nil && ui.drag.active {
		ui.drawDrag(r)
	}
	ui.drawDragSettle(r)
	ui.repaint.end(r, ui.paintsAboveTree())
}

func (ui *UI) drawControl(r *Renderer, w *Widget) {
	r.skin = ui.skin
	defer ui.applyTone(r, w)()
	var display *Widget
	if scope, ok := r.gpu.(gpuSynchronousScopes); r.gpu == nil || ok && scope.SynchronousDrawingScopes(r.gpu) {
		display = controlDisplayCopies.Get().(*Widget)
		defer releaseControlDisplay(display)
	} else {
		display = new(Widget)
	}
	*display = *ui.textRenderDisplay(w)
	display.Bounds = ui.worldBounds(w)
	display.Disabled = !ui.enabled(w)
	w = display
	s := State{Hovered: !w.Disabled && ui.hover == w.ID, Focused: !w.Disabled && ui.focused == w.ID && ui.focusVisible, Disabled: w.Disabled, Invalid: w.Invalid, Checked: w.Checked, Indeterminate: w.Kind == CheckboxKind && w.Indeterminate, GlassSurface: w.Glass != nil}
	if key, ok := ui.selectionGroup(w); ok {
		s.sharedIndicator = ui.selections[key] != nil
	}
	if w.effects != nil && !s.Disabled {
		s.Progress = &w.effects.progress
	}
	if w.effects != nil && w.effects.disabled.initialized {
		s.DisabledProgress = &w.effects.disabled.value
	}
	if w.Kind == CheckboxKind && w.effects != nil && w.effects.indeterminate.initialized {
		s.IndeterminateProgress = &w.effects.indeterminate.value
	}
	cs := ControlState{State: s, Pressed: ui.captured == w.ID && ui.pointerPressed && s.Hovered && !s.Disabled}
	if shown := w.ShowAs; shown != nil && !s.Disabled {
		cs.Hovered, cs.Focused, cs.Pressed, cs.Progress = shown.Hovered, shown.Focused, shown.Pressed, nil
	}
	if w.Kind == TabKind {
		if root := ui.managedTabs(w); root != nil {
			cs.Vertical = tabsVertical(root)
		}
	}
	if w.Kind == ToggleGroupKind {
		cs.Joins = ui.toggleGroupJoins(w)
	} else {
		cs.Joins = ui.buttonGroupJoins(w)
	}
	if w.PaintControl != nil && w.PaintControl(r, w, cs) || w.PaintControl == nil && ui.skinControl(r, w, cs) {
		ui.noteSurface(r, w)
		return
	}
	if w.acceptsInput() && isDecoration(w.Kind) && s.Focused {
		r.Border(w.Bounds.Inset(-3), 6, 3, alpha(r.Theme.Ring, .5))
	}
	switch w.Kind {
	case ChartKind:
		ui.drawChart(r, w, s)
	case honeycombKind:
		ui.drawHoneycomb(r, w, s)
	case ForceGraphKind:
		ui.drawForceGraph(r, w, s)
	case MapKind:
		ui.drawMap(r, w, s)
	case FlowKind:
		ui.drawFlow(r, w, s)
	case ContextMenuKind:
		ui.drawContextMenuTarget(r, w, s)
	case InputOTPKind:
		ui.drawInputOTP(r, w, s)
	case InputGroupTextKind:
		ui.drawInputGroupText(r, w, s)
	case InputGroupButtonKind:
		ui.drawInputGroupButton(r, w, s)
	case ButtonGroupTextKind:
		ui.drawButtonGroupText(r, w)
	case ButtonGroupSeparatorKind:
		ui.drawButtonGroupSeparator(r, w)
	case CommandKind:
		ui.drawCommand(r, w)
	case DatePickerKind:
		ui.drawDatePicker(r, w, s)
	case TimePickerKind:
		ui.drawTimePicker(r, w, s)
	case CalendarKind:
		ui.drawCalendar(r, w)
	case ButtonKind:
		ui.drawGroupedButton(r, w, s)
	case CheckboxKind:
		r.Checkbox(w.Bounds, s)
	case SwitchKind:
		r.Switch(w.Bounds, s)
	case InputKind:
		s.Focused = ui.focused == w.ID
		if !ui.drawCommandInput(r, w, s) {
			ui.drawTextControl(r, w, s)
		}
	case SliderKind:
		r.Slider(w.Bounds, (w.Value-w.Min)/(w.Max-w.Min), s)
	case ToggleKind:
		r.ToggleWithIcons(w.Bounds, w.Text, w.Variant, s, w.componentIcons())
	case ToggleGroupKind:
		r.toggleShaped(w.Bounds, w.Text, w.Variant, s, w.componentIcons(), ui.toggleGroupShape(w))
	case PaginationKind:
		variant := Ghost
		if w.Checked {
			variant = Outline
		}
		r.ButtonWithIcons(w.Bounds, w.Text, variant, s, w.componentIcons())
	case BreadcrumbKind:
		r.BreadcrumbWithIcons(w.Bounds, w.Text, w.Checked, s, w.componentIcons())
	case RadioKind:
		r.Radio(w.Bounds, s)
	case TabKind:
		ui.drawTabTrigger(r, w, s)
	case AccordionKind:
		ui.drawAccordion(r, w, s)
	case TextareaKind:
		s.Focused = ui.focused == w.ID
		ui.drawTextControl(r, w, s)
	case SelectKind:
		if ui.selectMenu != nil && ui.selectMenu.owner == w.ID {
			s.Focused = false
		}
		ui.drawGroupedSelect(r, w, s)
	case DropdownKind:
		ui.drawGroupedButton(r, w, s)
	default:
		ui.drawDecoration(r, w, s)
	}
}
