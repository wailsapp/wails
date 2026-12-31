package fluidui

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

// Element describes a retained widget and its children. Constructors configure
// existing Widget implementations; they do not introduce another rendering or
// event system. AddTree assigns each child's Parent from this hierarchy.
//
// Keep Widget to inspect or update advanced properties after registration. An
// Element, like a Widget, can be registered only once in a UI.
type Element struct {
	Widget   *Widget
	Children []Element
	err      error
	// build and spec support the fluent compound constructors (Dialog, Tabs,
	// ...): the element is a shell that modifiers fill in, and build produces
	// the real element when it is registered.
	build func(Element) Element
	spec  any
}

// WithBounds sets logical coordinates relative to the parent.
func (e Element) WithBounds(bounds Rect) Element {
	if e.Widget != nil {
		e.Widget.Bounds = bounds
	}
	return e
}

// WithFlex replaces the whole layout style; the style is copied. Fields you
// leave zero are reset, including Direction (Row) and Gap, so on an element
// whose constructor chose them, change one part at a time instead: WithWidth,
// WithHeight, or the builders such as Grow, Gap, Padding, Align and MinWidth,
// which keep the rest.
func (e Element) WithFlex(style FlexStyle) Element {
	if e.Widget != nil {
		e.Widget.Flex = &style
	}
	return e
}

// WithWidth sets only the element's width, keeping the rest of its layout style
// (including a container's Direction and Gap).
func (e Element) WithWidth(width Length) Element {
	return e.updateFlex(func(s *FlexStyle) { s.Width = width })
}

// WithHeight sets only the element's height, keeping the rest of its layout style.
func (e Element) WithHeight(height Length) Element {
	return e.updateFlex(func(s *FlexStyle) { s.Height = height })
}

func (e Element) updateFlex(update func(*FlexStyle)) Element {
	if e.Widget != nil {
		style := FlexStyle{}
		if e.Widget.Flex != nil {
			style = *e.Widget.Flex
		}
		update(&style)
		e.Widget.Flex = &style
	}
	return e
}

// WithBeforeLayout prepares responsive properties before the shared layout pass.
// UI.Viewport contains the new logical viewport; widget bounds still describe
// the previous layout. Existing component preparation runs first, then callbacks
// run in attachment order. Hidden or removed elements do not receive callbacks.
//
// The callback runs on the UI goroutine. Set valid layout properties or visibility;
// do not call Layout recursively or change the tree from this callback. It has
// the same lifetime as the element and does not run during painting.
func (e Element) WithBeforeLayout(prepare func(*UI, *Widget)) Element {
	if prepare == nil || e.Widget == nil {
		return e
	}
	if build := e.build; build != nil {
		e.build = func(shell Element) Element {
			return build(shell).WithBeforeLayout(prepare)
		}
		return e
	}
	if e.Widget.component == nil {
		e.Widget.component = &componentHooks{}
	}
	previous := e.Widget.component.beforeLayout
	e.Widget.component.beforeLayout = func(ui *UI, w *Widget) {
		if previous != nil {
			previous(ui, w)
		}
		prepare(ui, w)
	}
	return e
}

// WithTabStop restricts keyboard traversal using current state. FocusWidget
// respects this for ordinary controls; its explicit composite-focus exceptions
// (tabs, calendars and carousels) retain their existing behaviour.
// The predicate runs on the UI goroutine and must be pure. Existing component
// restrictions still apply; this does not enable otherwise noninteractive
// decorations or disable pointer input or descendants. Input hooks remain owned
// by their caller, including wrappers installed after construction.
func (e Element) WithTabStop(allowed func() bool) Element {
	if allowed == nil || e.Widget == nil {
		return e
	}
	if build := e.build; build != nil {
		e.build = func(shell Element) Element { return build(shell).WithTabStop(allowed) }
		return e
	}
	if e.Widget.component == nil {
		e.Widget.component = &componentHooks{}
	}
	previous := e.Widget.component.tabStop
	e.Widget.component.tabStop = func(ui *UI, w *Widget) bool {
		return (previous == nil || previous(ui, w)) && allowed()
	}
	return e
}

// WithChildren appends children in layout and paint order.
func (e Element) WithChildren(children ...Element) Element {
	e.Children = append(slices.Clone(e.Children), children...)
	return e
}

// WithMotion installs declarative motion on the element's root widget. It is
// also the seam that lets an HTML/ASMR surface use the shared renderer's wipe
// and transform composition.
func (e Element) WithMotion(spec *MotionSpec) Element {
	if e.Widget != nil {
		e.Widget.Motion = spec
	}
	return e
}

// WithLayoutGroup coordinates layout changes throughout this subtree. Stable
// widgets keep their displayed bounds on interruption; their text is never
// scaled. A nested group or a widget's LayoutTransition can override the timing.
// ReducedMotion, viewport resizing and SnapLayout still take effect immediately.
func (e Element) WithLayoutGroup(timing Transition) Element {
	if e.Widget != nil {
		e.Widget.LayoutGroup = &timing
	}
	return e
}

// AccessibleName is what assistive technology calls the element, in place of its
// text: the name of a button that shows only an icon, say. A tooltip is not a name.
// (Label is a Field's visible label, and names nothing else.)
func (e Element) AccessibleName(name string) Element {
	if build := e.build; build != nil {
		e.build = func(shell Element) Element { return build(shell).AccessibleName(name) }
		return e
	}
	return e.mutate(func(w *Widget) {
		a := AccessibilityOptions{}
		if w.Accessibility != nil {
			a = *w.Accessibility // a copy: options may be shared between widgets
		}
		a.Label = &name
		w.Accessibility = &a
	})
}

// WithTooltip adds a tooltip to the element's root widget.
func (e Element) WithTooltip(text string) Element {
	if e.Widget != nil {
		e.Widget.Tooltip = text
	}
	return e
}

// WithTooltipOptions configures placement, delay and hover behaviour of WithTooltip.
func (e Element) WithTooltipOptions(options TooltipOptions) Element {
	if e.Widget != nil {
		e.Widget.TooltipOptions = &options
	}
	return e
}

// WithOpacity applies opacity to the element and its rendered descendants as a
// group. It is the earlier form of Opacity; see Opacity for the overlay and
// native web view exceptions.
func (e Element) WithOpacity(opacity float64) Element {
	return e.Opacity(opacity)
}

// WithFontFamily selects a font for this element and descendants that do not
// explicitly select another family. Code typography uses bundled Ioskeley Mono Term.
func (e Element) WithFontFamily(family FontFamily) Element {
	if e.Widget != nil {
		e.Widget.FontFamily = family
	}
	return e
}

type elementEntry struct {
	widget *Widget
	parent string
}

func flattenElements(elements []Element, parent string, entries *[]elementEntry, seen map[*Widget]bool) error {
	return flattenElementsIn(nil, elements, parent, entries, seen)
}

// flattenElementsIn is flattenElements in a window that has the IDs taken reports, so
// that an element named by its place is given one it does not have.
func flattenElementsIn(taken func(string) bool, elements []Element, parent string, entries *[]elementEntry, seen map[*Widget]bool) error {
	r := newIDResolver(taken)
	start := len(*entries)
	if err := r.flatten(elements, parent, entries, seen); err != nil {
		return err
	}
	r.finish((*entries)[start:])
	return nil
}

func (r *idResolver) flatten(elements []Element, parent string, entries *[]elementEntry, seen map[*Widget]bool) error {
	counts := map[string]int{}
	for _, element := range elements {
		if element.Widget != nil && !seen[element.Widget] {
			// A shell builds its parts from its ID, so it needs its final one first.
			r.name(element.Widget, parent, counts)
		}
		element = element.built()
		w := element.Widget
		if w == nil {
			return fmt.Errorf("element requires a widget")
		}
		if seen[w] {
			return fmt.Errorf("element %q is repeated or cyclic", w.ID)
		}
		if element.err != nil {
			return fmt.Errorf("element %q: %w", w.ID, element.err)
		}
		if w.FontFamily != "" && w.FontFamily != SansFont && w.FontFamily != MonospaceFont {
			return fmt.Errorf("element %q: unknown font family %q", w.ID, w.FontFamily)
		}
		seen[w] = true
		w.ID, w.Parent = r.apply(w.ID), r.apply(w.Parent)
		if parent != "" && w.Parent != "" && w.Parent != parent {
			return fmt.Errorf("element %q specifies parent %q inside %q", w.ID, w.Parent, parent)
		}
		owner := parent
		if owner == "" {
			owner = w.Parent
		}
		*entries = append(*entries, elementEntry{w, owner})
		if err := r.flatten(element.Children, w.ID, entries, seen); err != nil {
			return err
		}
	}
	return nil
}

// AddTree registers a collection of component trees. Registration order follows
// the tree, so parents are available before their children. IDs must be unique,
// including the IDs generated by compound components (such as "date::calendar").
//
// A separate validation pass checks the whole collection before the live UI is
// modified. Failed validation leaves both the UI and supplied elements intact.
// User event callbacks run only after successful registration. Custom measurement
// and filtering functions must be pure: validation can invoke them more than once.
// All calls, including AddTree, belong on the application's update goroutine.
func (ui *UI) AddTree(elements ...Element) error {
	return ui.addElementTree("", elements...)
}

// AddChildTree registers an element subtree under an existing container. It is
// the retained-tree counterpart to AddTree for generated rows, notifications
// and list items; the parent must already be mounted.
func (ui *UI) AddChildTree(parent string, elements ...Element) error {
	if ui == nil {
		return fmt.Errorf("cannot add elements to a nil UI")
	}
	if ui.byID[parent] == nil {
		return fmt.Errorf("unknown parent widget %q", parent)
	}
	return ui.addElementTree(parent, elements...)
}

func (ui *UI) addElementTree(parent string, elements ...Element) error {
	if ui == nil {
		return fmt.Errorf("cannot add elements to a nil UI")
	}
	var entries []elementEntry
	taken := func(id string) bool { return ui.byID[id] != nil }
	if err := flattenElementsIn(taken, elements, parent, &entries, make(map[*Widget]bool)); err != nil {
		return err
	}
	bindElements(ui, entries)
	trial := ui.elementTrial()
	for _, entry := range entries {
		w := cloneElementWidget(entry.widget)
		w.Parent, w.OnEvent = entry.parent, nil
		if err := trial.Add(w); err != nil {
			return fmt.Errorf("element %q: %w", w.ID, err)
		}
	}
	// Add performs initialisation that creates closures capturing its receiver.
	// Register on the live receiver after validation, rather than moving widgets
	// out of the trial UI and retaining callbacks bound to a detached receiver.
	restore, deliver := ui.deferElementEvents(entries)
	ui.deferBinds = true
	defer func() { ui.deferBinds = false }()
	for _, entry := range entries {
		entry.widget.Parent = entry.parent
		if err := ui.Add(entry.widget); err != nil {
			restore()
			return fmt.Errorf("element %q changed during registration: %w", entry.widget.ID, err)
		}
	}
	restore()
	if err := ui.finishElements(entries); err != nil {
		return err
	}
	deliver()
	ui.deferBinds = false
	var failure error
	for _, entry := range entries {
		failure = errors.Join(failure, ui.startBinds(entry.widget))
	}
	return failure
}

func (ui *UI) deferElementEvents(entries []elementEntry) (restore, deliver func()) {
	type callback struct {
		widget *Widget
		fn     func(Event)
	}
	var saved []callback
	var pending []func()
	previousCustomQueue := ui.customEventQueue
	ui.customEventQueue = &pending
	queue := func(fn func(Event)) func(Event) {
		return func(event Event) { pending = append(pending, func() { fn(event) }) }
	}
	for _, w := range ui.widgets {
		if w.OnEvent != nil {
			saved = append(saved, callback{w, w.OnEvent})
			w.OnEvent = queue(w.OnEvent)
		}
	}
	for _, entry := range entries {
		w := entry.widget
		if w.OnEvent != nil {
			saved = append(saved, callback{w, w.OnEvent})
			w.OnEvent = queue(w.OnEvent)
		}
	}
	global := ui.OnEvent
	if global != nil {
		ui.OnEvent = queue(global)
	}
	return func() {
			ui.customEventQueue = previousCustomQueue
			ui.OnEvent = global
			for _, callback := range saved {
				callback.widget.OnEvent = callback.fn
			}
		}, func() {
			for _, fn := range pending {
				fn()
			}
		}
}

func (ui *UI) elementTrial() *UI {
	trial := NewUI()
	trial.staging = true
	trial.Viewport, trial.AnimationTime = ui.Viewport, ui.AnimationTime
	trial.MeasureWidget = ui.MeasureWidget
	trial.hasFlex = ui.hasFlex
	trial.overlays = slices.Clone(ui.overlays)
	for _, original := range ui.widgets {
		w := cloneElementWidget(original)
		w.OnEvent = nil
		trial.widgets = append(trial.widgets, w)
		trial.byID[w.ID] = w
	}
	for _, w := range trial.widgets {
		w.parent = trial.byID[w.Parent]
	}
	return trial
}

func copyElementValue[T any](value *T) *T {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func cloneSelectOptions(options []SelectOption) []SelectOption {
	return cloneSelectOptionsAtDepth(options, 0)
}

func cloneSelectOptionsAtDepth(options []SelectOption, depth int) []SelectOption {
	result := slices.Clone(options)
	// Keep invalid deep/cyclic input bounded until validateSelect reports its
	// existing maximum-depth error. No child at this depth can be registered.
	if depth > 32 {
		return result
	}
	for i := range result {
		result[i].Children = cloneSelectOptionsAtDepth(result[i].Children, depth+1)
	}
	return result
}

// The trial owns every mutable option collection touched by Add, layout and
// initial-open handling. Bitmaps and callbacks are immutable references here;
// interaction caches are rebuilt locally rather than sharing live edit state.
func cloneElementWidget(original *Widget) *Widget {
	if original == nil {
		return nil
	}
	w := *original
	w.custom = nil
	w.pendingBinds = nil
	w.parentLookup = widgetParentLookup{}
	w.parent, w.editHistory, w.textPresentation, w.buttonGroup = nil, nil, nil, nil
	w.Flex = copyElementValue(w.Flex)
	w.Grid = cloneGrid(w.Grid)
	w.Baseline = copyElementValue(w.Baseline)
	w.Opacity, w.DragOpacity = copyElementValue(w.Opacity), copyElementValue(w.DragOpacity)
	w.Options, w.DropTypes = cloneSelectOptions(w.Options), slices.Clone(w.DropTypes)
	w.Carousel = copyElementValue(w.Carousel)
	w.Tabs = copyElementValue(w.Tabs)
	w.Calendar = cloneElementCalendar(w.Calendar)
	w.DatePicker = copyElementValue(w.DatePicker)
	if w.DatePicker != nil {
		w.DatePicker.Calendar = *cloneElementCalendar(&w.DatePicker.Calendar)
	}
	w.TimePicker = copyElementValue(w.TimePicker)
	w.Command = cloneElementCommand(w.Command)
	w.Chart = copyElementValue(w.Chart)
	if w.Chart != nil {
		w.Chart.Labels, w.Chart.Colors = slices.Clone(w.Chart.Labels), slices.Clone(w.Chart.Colors)
		w.Chart.Series = slices.Clone(w.Chart.Series)
		for i := range w.Chart.Series {
			w.Chart.Series[i].Values = slices.Clone(w.Chart.Series[i].Values)
		}
		w.Chart.Nodes = cloneChartNodes(w.Chart.Nodes)
		w.Chart.Min, w.Chart.Max = copyElementValue(w.Chart.Min), copyElementValue(w.Chart.Max)
		w.Chart.Selection, w.Chart.hover = copyElementValue(w.Chart.Selection), copyElementValue(w.Chart.hover)
	}
	w.honeycomb = copyElementValue(w.honeycomb)
	if w.honeycomb != nil {
		w.honeycomb.Tiles, w.honeycomb.Colors = slices.Clone(w.honeycomb.Tiles), slices.Clone(w.honeycomb.Colors)
		w.honeycomb.Min, w.honeycomb.Max = copyElementValue(w.honeycomb.Min), copyElementValue(w.honeycomb.Max)
		w.honeycomb.Selection, w.honeycomb.hover = copyElementValue(w.honeycomb.Selection), copyElementValue(w.honeycomb.hover)
	}
	w.Combobox = copyElementValue(w.Combobox)
	if w.Combobox != nil {
		w.Combobox.Options = slices.Clone(w.Combobox.Options)
		for i := range w.Combobox.Options {
			w.Combobox.Options[i].Keywords = slices.Clone(w.Combobox.Options[i].Keywords)
		}
		w.Combobox.model = cloneElementWidget(w.Combobox.model)
	}
	w.Sheet, w.AlertDialog = copyElementValue(w.Sheet), copyElementValue(w.AlertDialog)
	w.Resizable = copyElementValue(w.Resizable)
	if w.Resizable != nil {
		w.Resizable.Panels = maps.Clone(w.Resizable.Panels)
		w.Resizable.sizes, w.Resizable.expanded = maps.Clone(w.Resizable.sizes), maps.Clone(w.Resizable.expanded)
		w.Resizable.order = slices.Clone(w.Resizable.order)
	}
	w.InputOTP = copyElementValue(w.InputOTP)
	if w.InputOTP != nil {
		w.InputOTP.Groups = slices.Clone(w.InputOTP.Groups)
		w.InputOTP.OnComplete = nil
	}
	w.HoverCard = copyElementValue(w.HoverCard)
	w.Popover = copyElementValue(w.Popover)
	w.Dialog = copyElementValue(w.Dialog)
	w.TooltipOptions = copyElementValue(w.TooltipOptions)
	w.selectSearch = copyElementValue(w.selectSearch)
	if w.Popover != nil {
		w.Popover.SideOffset = copyElementValue(w.Popover.SideOffset)
	}
	if w.HoverCard != nil {
		w.HoverCard.SideOffset = copyElementValue(w.HoverCard.SideOffset)
		w.HoverCard.OpenDelay, w.HoverCard.CloseDelay = copyElementValue(w.HoverCard.OpenDelay), copyElementValue(w.HoverCard.CloseDelay)
		w.HoverCard.text = hoverCardText{}
	}
	w.ButtonGroup, w.ButtonGroupSeparator = copyElementValue(w.ButtonGroup), copyElementValue(w.ButtonGroupSeparator)
	w.InputGroupAddon, w.InputGroupButton = copyElementValue(w.InputGroupAddon), copyElementValue(w.InputGroupButton)
	return &w
}

func cloneElementCalendar(options *CalendarOptions) *CalendarOptions {
	c := copyElementValue(options)
	if c != nil {
		c.Selected = slices.Clone(c.Selected)
	}
	return c
}

func cloneElementCommand(options *CommandOptions) *CommandOptions {
	c := copyElementValue(options)
	if c != nil {
		c.Items, c.Groups = slices.Clone(c.Items), slices.Clone(c.Groups)
		for i := range c.Items {
			c.Items[i].Keywords = slices.Clone(c.Items[i].Keywords)
		}
		c.rows, c.visible = slices.Clone(c.rows), slices.Clone(c.visible)
	}
	return c
}
