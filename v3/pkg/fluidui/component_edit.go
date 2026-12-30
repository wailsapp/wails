package fluidui

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

// WidgetInfo is a value-only snapshot. Bounds are logical screen coordinates,
// including scrolling and transforms. Hidden includes ancestor visibility.
type WidgetInfo struct {
	ID            string  `json:"id"`
	Kind          Kind    `json:"kind"`
	Parent        string  `json:"parent"`
	Text          string  `json:"text"`
	Placeholder   string  `json:"placeholder"`
	Checked       bool    `json:"checked"`
	Indeterminate bool    `json:"indeterminate,omitempty"`
	Value         float64 `json:"value"`
	Open          bool    `json:"open"`
	Disabled      bool    `json:"disabled"`
	Hidden        bool    `json:"hidden"`
	Bounds        Rect    `json:"bounds"`
	Focused       bool    `json:"focused"`
	Hovered       bool    `json:"hovered"`
	// Scroll areas only: the content offset the area is heading for, and whether
	// smooth scrolling is still moving it. Bounds follow the offset as it moves.
	ScrollX   float64 `json:"scroll_x,omitempty"`
	ScrollY   float64 `json:"scroll_y,omitempty"`
	Scrolling bool    `json:"scrolling,omitempty"`
}

// Inspect returns widgets in insertion order, including generated children.
// Like other UI methods, call it on the application's update goroutine.
func (ui *UI) Inspect() []WidgetInfo {
	result := make([]WidgetInfo, 0, len(ui.widgets))
	for _, w := range ui.widgets {
		if ui.inParkedRow(w) {
			continue
		}
		info := WidgetInfo{
			ID: w.ID, Kind: w.Kind, Parent: w.Parent, Text: inspectedText(w),
			Placeholder: w.Placeholder, Checked: w.Checked, Indeterminate: w.Kind == CheckboxKind && w.Indeterminate, Value: w.Value,
			Open: w.Open, Disabled: !ui.enabled(w), Hidden: !ui.visible(w),
			Bounds: ui.screenBounds(w), Focused: ui.focused == w.ID, Hovered: ui.hover == w.ID,
		}
		if w.Kind == ScrollAreaKind {
			info.ScrollX, info.ScrollY, info.Scrolling = w.ScrollX, w.ScrollY, scrollMoving(w)
		}
		result = append(result, info)
	}
	return append(result, ui.inspectedMenu()...)
}

// Scrolling reports whether any scroll area is still moving: a wheel's smooth scroll
// that has not arrived, a fling, or an overscroll springing back. Call it on the
// update goroutine.
func (ui *UI) Scrolling() bool {
	for _, w := range ui.widgets {
		if w.Kind == ScrollAreaKind && scrollMoving(w) {
			return true
		}
	}
	return false
}

// inspectedMenu lists the rows of an open menu, which draws in an overlay of its own
// and has no widgets: without them a tool can only guess where a row is, as a menu
// near the foot of a window opens further up than the pointer.
func (ui *UI) inspectedMenu() []WidgetInfo {
	menu := ui.selectMenu
	if menu == nil {
		return nil
	}
	w := ui.byID[menu.owner]
	if w == nil {
		return nil
	}
	var rows []WidgetInfo
	for depth := 0; depth <= len(menu.levels); depth++ {
		options := menu.options(w, depth)
		bounds := ui.menuPanelBounds(depth)
		for index, option := range options {
			if option.Kind == MenuSeparator {
				continue
			}
			rows = append(rows, WidgetInfo{ID: fmt.Sprintf("%s::menu:%d:%d", w.ID, depth, index), Kind: MenuRowKind, Parent: w.ID, Text: option.Label, Disabled: option.Disabled,
				Bounds: ui.menuOptionRow(bounds, options, index, menu.panel(depth).scroll)})
		}
	}
	return rows
}

// inParkedRow reports whether a widget belongs to a list row waiting to be reused. It
// still holds the text of the last row it showed, which is nothing that exists.
func (ui *UI) inParkedRow(w *Widget) bool {
	for ; w != nil; w = ui.byID[w.Parent] {
		if w.parked {
			return true
		}
	}
	return false
}

// AddWidgets atomically adds a flat, parent-before-child list. It copies the widget
// records and mutable component configuration; existing live widgets retain their
// pointers, state and callbacks. Validation errors leave the UI and supplied
// definitions unchanged. Generated children are included in the transaction.
// Removed controls receive no synthetic lifecycle events. Successful edits
// reflow the current viewport; retained controls may emit ordinary layout events.
// Call on the application's update goroutine.
func (ui *UI) AddWidgets(widgets ...*Widget) error {
	if len(widgets) == 0 {
		return nil
	}
	return ui.editTree("", widgets)
}

// Replace atomically replaces a widget and all its descendants, in the same
// insertion position. The first definition's empty ID and Parent inherit the
// target's values; nonempty values must match. Later definitions must descend
// from that root and follow their parents. Generated implementation children
// cannot be replaced independently; replace their public component owner.
// As with AddWidgets, definitions are copied. Removal does not emit UI events,
// but detached components still release resources through their removal hooks.
// A focused text field that comes back with the same ID and kind stays focused,
// and keeps its caret and selection if its text is the same. A pressed control
// that comes back enabled with the same ID and kind stays pressed, and the release
// acts as it does without the replacement. A press on a text editor, a custom
// component or a control that tracks its own parts, such as a calendar, ends.
func (ui *UI) Replace(id string, widgets ...*Widget) error {
	if id == "" || len(widgets) == 0 {
		return fmt.Errorf("replacement requires a widget ID and root widget")
	}
	return ui.editTree(id, widgets)
}

// RemoveTree atomically removes a widget and its descendants. Captures, focus,
// popups and pending effects that refer to removed widgets are cleared silently.
// Component removal hooks still release resources after detachment.
// Generated implementation children must be removed with their public owner.
func (ui *UI) RemoveTree(id string) error {
	if id == "" {
		return fmt.Errorf("removal requires a widget ID")
	}
	return ui.editTree(id, nil)
}

func (ui *UI) editTree(id string, definitions []*Widget) error {
	removed, index, err := ui.editRemoval(id)
	if err != nil {
		return err
	}
	prepared, err := ui.editDefinitions(id, definitions)
	if err != nil {
		return err
	}
	staged, err := ui.stageTreeEdit(removed, index, prepared, id)
	if err != nil {
		return err
	}
	ui.commitTreeEdit(staged, removed, definitions, prepared)
	for _, w := range prepared {
		ui.showImageSource(ui.byID[w.ID]) // validation added it to a UI that loads nothing
	}
	var failure error
	for i, definition := range definitions {
		if pending := definition.pendingBinds; len(pending) > 0 {
			definition.pendingBinds = nil
			prepared[i].pendingBinds = pending
			failure = errors.Join(failure, ui.startBinds(prepared[i]))
		}
	}
	return failure
}

func (ui *UI) editRemoval(id string) (map[string]bool, int, error) {
	removed := make(map[string]bool)
	index := len(ui.widgets)
	if id == "" {
		return removed, index, nil
	}
	w := ui.byID[id]
	if w == nil {
		return nil, 0, fmt.Errorf("unknown widget %q", id)
	}
	if ui.generatedEditChild(w) {
		return nil, 0, fmt.Errorf("%q is a generated child; edit its component owner", id)
	}
	for i, child := range ui.widgets {
		if ui.descendant(child, id) {
			removed[child.ID] = true
			index = min(index, i)
		}
	}
	return removed, index, nil
}

func (ui *UI) generatedEditChild(w *Widget) bool {
	if w.Kind == dialogCloseKind || w.Kind == resizableHandleKind || ui.carouselControl(w) {
		return true
	}
	for child, p := w, ui.byID[w.Parent]; p != nil; child, p = p, ui.byID[p.Parent] {
		if generatedChildAllowed(p, child) {
			return true
		}
	}
	return false
}

func (ui *UI) editDefinitions(id string, definitions []*Widget) ([]*Widget, error) {
	prepared := make([]*Widget, 0, len(definitions))
	for i, w := range definitions {
		if w == nil {
			return nil, fmt.Errorf("widget %d is nil", i)
		}
		copy := cloneEditWidget(w)
		if id != "" && i == 0 {
			target := ui.byID[id]
			if copy.ID != "" && copy.ID != id || copy.Parent != "" && copy.Parent != target.Parent {
				return nil, fmt.Errorf("replacement root must retain ID %q and parent %q", id, target.Parent)
			}
			copy.ID, copy.Parent = id, target.Parent
		}
		prepared = append(prepared, copy)
	}
	return prepared, nil
}

func (ui *UI) stageTreeEdit(removed map[string]bool, index int, prepared []*Widget, root string) (*UI, error) {
	return ui.stageTreeEditRetained(removed, index, prepared, root, nil)
}

func (ui *UI) stageTreeEditRetained(removed map[string]bool, index int, prepared []*Widget, root string, retained map[string]*Widget) (*UI, error) {
	live := *ui
	stage := NewUI()
	stage.staging = true
	stage.Viewport, stage.AnimationTime = live.Viewport, live.AnimationTime
	stage.Motion, stage.ReducedMotion = live.Motion, live.ReducedMotion
	stage.skin, stage.textScale, stage.locale = live.skin, live.textScale, editCopy(live.locale)
	stage.MeasureWidget, stage.MeasureTextBaseline = live.MeasureWidget, live.MeasureTextBaseline
	stage.renderTheme = live.renderTheme
	stage.overlays = slices.DeleteFunc(slices.Clone(live.overlays), func(id string) bool { return removed[id] })
	if !removed[live.focused] {
		stage.focused, stage.focusVisible = live.focused, live.focusVisible
	}
	for _, w := range live.widgets {
		if !removed[w.ID] {
			copy := cloneEditWidget(w)
			stage.widgets = append(stage.widgets, copy)
			stage.byID[copy.ID] = copy
			stage.hasFlex = stage.hasFlex || isFlexKind(copy.Kind) || copy.Kind == ResizableKind || copy.Kind == CarouselKind || copy.Kind == CalendarKind || copy.Kind == HoverCardKind || isModalPanel(copy)
		}
	}
	for _, w := range stage.widgets {
		w.parent = stage.byID[w.Parent]
	}
	// Constructors install closures capturing their UI receiver. Temporarily use
	// the real receiver with isolated state, so committed callbacks point to the
	// live UI. All application callbacks are absent from this validation state.
	*ui = *stage
	defer func() { *ui = live }()
	count := len(ui.widgets)
	for _, w := range prepared {
		if retained[w.ID] != nil {
			// Complete retained components already own their generated children
			// and controllers. Reinitializing them would discard editing state.
			if ui.byID[w.ID] != nil {
				return nil, fmt.Errorf("duplicate retained widget %q", w.ID)
			}
			if err := ui.validateParent(w); err != nil {
				return nil, err
			}
			if err := ui.validateResizableChild(w); err != nil {
				return nil, err
			}
			w.parent = ui.byID[w.Parent]
			ui.widgets = append(ui.widgets, w)
			ui.byID[w.ID] = w
			ui.hasFlex = ui.hasFlex || isFlexKind(w.Kind) || w.Flex != nil
			widgetAdded(ui, w)
		} else {
			if err := ui.Add(w); err != nil {
				return nil, err
			}
		}
		if root != "" && !ui.descendant(w, root) {
			return nil, fmt.Errorf("replacement widget %q must descend from %q", w.ID, root)
		}
	}
	added := slices.Clone(ui.widgets[count:])
	ui.widgets = slices.Concat(ui.widgets[:index], added, ui.widgets[index:count])
	ui.widgetsGen++
	for _, w := range ui.widgets {
		if w.Kind == ResizableKind {
			if err := ui.syncResizable(w); err != nil {
				return nil, err
			}
			if err := ui.validateResizableLayout(w); err != nil {
				return nil, err
			}
		}
	}
	if ui.Viewport.W > 0 && ui.Viewport.H > 0 {
		if err := ui.Layout(ui.Viewport); err != nil {
			return nil, err
		}
	}
	result := *ui
	return &result, nil
}

func (ui *UI) commitTreeEdit(staged *UI, removed map[string]bool, definitions, prepared []*Widget) {
	typing := ui.fieldBeingEdited(removed)
	press := ui.controlBeingPressed(removed)
	ui.clearRemovedInteraction(removed)
	old := ui.byID
	oldWidgets := ui.widgets
	var observers []*removalObserver
	for _, w := range oldWidgets {
		if removed[w.ID] {
			w.parentLookup = widgetParentLookup{}
			observers = append(observers, ui.takeRemovalObservers(w)...)
		}
	}
	ui.widgets = staged.widgets
	ui.widgetsGen++
	ui.byID = make(map[string]*Widget, len(ui.widgets))
	var added []*Widget
	for i, w := range ui.widgets {
		if previous := old[w.ID]; previous != nil && !removed[w.ID] {
			w = previous
			ui.widgets[i] = w
		} else {
			added = append(added, w)
			if w.effects != nil {
				// Validation measured without component hooks, so a new widget must not
				// ease from those bounds to its real ones.
				w.effects.layout = rectTween{}
			}
		}
		ui.byID[w.ID] = w
	}
	for _, w := range ui.widgets {
		w.parent = ui.byID[w.Parent]
	}
	for i, w := range prepared {
		restoreEditCallbacks(w, definitions[i])
	}
	for _, w := range added {
		// Under wails3 dev, a widget added to a window kept across a rebuild.
		widgetAdded(ui, w)
	}
	ui.resumePress(press) // Before the removal hooks, which may cancel the pointer.
	for _, w := range oldWidgets {
		if removed[w.ID] && w.component != nil && w.component.removed != nil {
			w.component.removed(ui, w)
		}
	}
	ui.hasFlex = staged.hasFlex
	ui.hasCustom = false
	for _, id := range staged.overlays {
		if old[id] == nil || removed[id] {
			ui.overlays = append(ui.overlays, id)
		}
	}
	if staged.focused != "" && (old[staged.focused] == nil || removed[staged.focused]) {
		ui.focused, ui.focusVisible = staged.focused, staged.focusVisible
	}
	ui.resumeEditing(typing)
	// Recompute only topology-derived state on retained components. Their
	// configuration pointers and callback closures keep their original identity.
	for _, w := range ui.widgets {
		if w.custom != nil {
			ui.hasCustom = true
			ui.hasFlex = true
		}
		if w.Kind == ResizableKind {
			_ = ui.syncResizable(w) // The identical topology was validated above.
		}
	}
	if ui.Viewport.W > 0 && ui.Viewport.H > 0 {
		_ = ui.Layout(ui.Viewport) // Configuration and constraints were validated above.
	}
	if press != nil && press.hovered && ui.captured == press.id && ui.hit(ui.pointerX, ui.pointerY) == ui.byID[press.id] {
		ui.hover = press.id // Needs the final bounds.
	}
	notifyRemoved(observers)
}

func editCopy[T any](value *T) *T {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

// Only mutable component state is copied. Immutable images, paint callbacks and
// icon definitions can be shared; they are never invoked during validation.
func cloneEditWidget(w *Widget) *Widget {
	copy := *w
	copy.custom = nil
	copy.pendingBinds = nil
	copy.Accessibility = editCopy(w.Accessibility)
	if copy.Accessibility != nil {
		copy.Accessibility.Label = editCopy(w.Accessibility.Label)
		copy.Accessibility.LabelledBy = slices.Clone(w.Accessibility.LabelledBy)
		copy.Accessibility.DescribedBy = slices.Clone(w.Accessibility.DescribedBy)
	}
	copy.OnEvent = nil
	copy.OnPointer = nil
	copy.OnKey = nil
	copy.parent = nil
	copy.parentLookup = widgetParentLookup{}
	// A staging layout must not run closures capturing live controllers.
	// Retained components recover their original identity at commit; newly
	// supplied definitions have their hooks restored after validation.
	if w.component != nil {
		copy.component = &componentHooks{clip: w.component.clip, state: w.component.state}
	}
	copy.Flex = editCopy(w.Flex)
	copy.Grid = cloneGrid(w.Grid)
	copy.Baseline = editCopy(w.Baseline)
	copy.Tabs = editCopy(w.Tabs)
	copy.Dialog = editCopy(w.Dialog)
	copy.Popover = editCopy(w.Popover)
	copy.ScrollArea = editCopy(w.ScrollArea)
	copy.Theme = editCopy(w.Theme)
	copy.effects = editCopy(w.effects)
	copy.componentMorph = editCopy(w.componentMorph)
	copy.scrollMotion = editCopy(w.scrollMotion)
	// Motion geometry is immutable; only the clock and spring values are mutable.
	copy.carouselMotion = editCopy(w.carouselMotion)
	copy.textPresentation = editCopy(w.textPresentation)
	if copy.textPresentation != nil {
		copy.textPresentation.rows = slices.Clone(w.textPresentation.rows)
	}
	copy.Carousel = editCopy(w.Carousel)
	copy.Sheet = editCopy(w.Sheet)
	copy.AlertDialog = editCopy(w.AlertDialog)
	copy.InputOTP = editCopy(w.InputOTP)
	copy.HoverCard = editCopy(w.HoverCard)
	copy.TooltipOptions = editCopy(w.TooltipOptions)
	if copy.TooltipOptions != nil {
		copy.TooltipOptions.OpenDelay = editCopy(w.TooltipOptions.OpenDelay)
	}
	copy.Calendar = cloneEditCalendar(w.Calendar)
	copy.DatePicker = editCopy(w.DatePicker)
	if copy.DatePicker != nil {
		copy.DatePicker.Calendar = *cloneEditCalendar(&w.DatePicker.Calendar)
		copy.DatePicker.Format = nil
	}
	copy.Command = cloneEditCommand(w.Command)
	copy.Combobox = editCopy(w.Combobox)
	if copy.Combobox != nil {
		copy.Combobox.Filter = nil
		copy.Combobox.Options = slices.Clone(w.Combobox.Options)
		if w.Combobox.model != nil {
			copy.Combobox.model = cloneEditWidget(w.Combobox.model)
		}
	}
	copy.Resizable = editCopy(w.Resizable)
	if copy.Resizable != nil {
		copy.Resizable.Panels = maps.Clone(w.Resizable.Panels)
		copy.Resizable.sizes = maps.Clone(w.Resizable.sizes)
		copy.Resizable.expanded = maps.Clone(w.Resizable.expanded)
		copy.Resizable.order = slices.Clone(w.Resizable.order)
	}
	return &copy
}

func cloneEditCalendar(options *CalendarOptions) *CalendarOptions {
	copy := editCopy(options)
	if copy != nil {
		copy.Selected = slices.Clone(options.Selected)
		copy.DisabledDate = nil
	}
	return copy
}

func cloneEditCommand(options *CommandOptions) *CommandOptions {
	copy := editCopy(options)
	if copy != nil {
		copy.Filter = nil
		copy.Items = slices.Clone(options.Items)
		copy.Groups = slices.Clone(options.Groups)
		copy.rows = slices.Clone(options.rows)
		copy.visible = slices.Clone(options.visible)
	}
	return copy
}

func restoreEditCallbacks(w, definition *Widget) {
	w.custom = definition.custom
	w.component = definition.component
	w.OnEvent = definition.OnEvent
	w.OnPointer = definition.OnPointer
	w.OnKey = definition.OnKey
	if w.Command != nil && definition.Command != nil {
		w.Command.Filter = definition.Command.Filter
	}
	if w.Combobox != nil && definition.Combobox != nil {
		w.Combobox.Filter = definition.Combobox.Filter
	}
	if w.Calendar != nil && definition.Calendar != nil {
		w.Calendar.DisabledDate = definition.Calendar.DisabledDate
	}
	if w.DatePicker != nil && definition.DatePicker != nil {
		w.DatePicker.Format = definition.DatePicker.Format
		w.DatePicker.Calendar.DisabledDate = definition.DatePicker.Calendar.DisabledDate
	}
}

// editedField is a focused text field as a tree edit found it.
type editedField struct {
	id, text      string
	kind          Kind
	anchor, caret int
	focusVisible  bool
}

// fieldBeingEdited notes the focused text field an edit is about to remove. A tree
// rebuilt around someone typing must not take the field or the selection from them:
// the next key would go elsewhere, or add to text they had just selected to replace.
func (ui *UI) fieldBeingEdited(removed map[string]bool) *editedField {
	w := ui.byID[ui.focused]
	if w == nil || !removed[w.ID] || !isTextEditor(w) {
		return nil
	}
	normalizeSelection(w)
	return &editedField{id: w.ID, text: w.Text, kind: w.Kind, anchor: w.selectionAnchor, caret: w.cursor, focusVisible: ui.focusVisible}
}

// resumeEditing gives the field back, if it returned as the same kind of field and
// nothing else took focus.
func (ui *UI) resumeEditing(field *editedField) {
	if field == nil || ui.focused != "" {
		return
	}
	w := ui.byID[field.id]
	if w == nil || w.Kind != field.kind || !isTextEditor(w) || w.Disabled {
		return
	}
	ui.focused, ui.focusVisible = w.ID, field.focusVisible
	if w.Text == field.text {
		w.selectionAnchor, w.cursor = field.anchor, field.caret
		return
	}
	w.cursor = min(field.caret, len([]rune(w.Text)))
	w.selectionAnchor = w.cursor
}

// pressedControl is a control under a held pointer as a tree edit found it.
type pressedControl struct {
	id      string
	kind    Kind
	hovered bool
	touch   *scrollTouch
	drag    *dragSession // not started yet: a drag that has started holds no capture
}

// controlBeingPressed notes the pressed control an edit is about to remove. New data
// can arrive between the press and the release of a click, and a tree rebuilt from it
// must not lose the click.
func (ui *UI) controlBeingPressed(removed map[string]bool) *pressedControl {
	w := ui.byID[ui.captured]
	if w == nil || !removed[w.ID] || !ui.pointerPressed || ui.resizing || !pressSurvivesReplace(w) {
		return nil
	}
	if ui.carouselDrag != nil && ui.carouselDrag.childCapture == w {
		return nil // The press may be the start of a swipe, which follows the old widget.
	}
	return &pressedControl{id: w.ID, kind: w.Kind, hovered: ui.hover == w.ID, touch: ui.scrollTouch, drag: ui.drag}
}

// pressSurvivesReplace reports whether the capture is all there is to a press on w.
// The other widgets also keep what was pressed inside them, which goes with them.
func pressSurvivesReplace(w *Widget) bool {
	if w.custom != nil || isTextEditor(w) || w.component != nil && w.component.pointer != nil {
		return false
	}
	switch w.Kind {
	case CalendarKind, ChartKind, CommandKind, FlowKind, ForceGraphKind, MapKind, TimePickerKind, honeycombKind, resizableHandleKind:
		return false
	}
	return true
}

// resumePress gives the press back, if the control returned as the same kind and can
// still be used.
func (ui *UI) resumePress(press *pressedControl) {
	if press == nil {
		return
	}
	w := ui.byID[press.id]
	if w == nil || w.Kind != press.kind || !pressSurvivesReplace(w) || !ui.enabled(w) || press.drag != nil && !w.Draggable {
		return
	}
	ui.captured, ui.pointerPressed, ui.scrollTouch = w.ID, true, press.touch
	if press.drag != nil {
		ui.prepareDrag(w, press.drag.startX, press.drag.startY)
	}
}

func (ui *UI) clearRemovedInteraction(removed map[string]bool) {
	if removed[ui.tooltip.owner] {
		ui.closeTooltip()
	}
	for _, id := range []*string{&ui.hover, &ui.focused, &ui.textSelecting, &ui.tooltipShown, &ui.paintExit} {
		if removed[*id] {
			*id = ""
		}
	}
	if removed[ui.captured] {
		ui.captured, ui.resizing, ui.pointerPressed = "", false, false
		ui.scrollTouch = nil
	}
	ui.overlays = slices.DeleteFunc(ui.overlays, func(id string) bool { return removed[id] })
	ui.exiting = slices.DeleteFunc(ui.exiting, func(id string) bool { return removed[id] })
	ui.menuExits = slices.DeleteFunc(ui.menuExits, func(exit menuExit) bool { return removed[exit.owner] })
	if ui.selectMenu != nil {
		if removed[ui.selectMenu.owner] {
			ui.selectMenu, ui.menuPointer, ui.menuCapture = nil, false, 0
		} else if removed[ui.selectMenu.returnFocus] {
			ui.selectMenu.returnFocus = ""
		}
	}
	if ui.scrollDrag != nil && removed[ui.scrollDrag.owner] {
		ui.scrollDrag = nil
	}
	if ui.scrollGesture != nil && removed[ui.scrollGesture.owner] {
		ui.cancelScrollGesture()
		ui.scrollTouch = nil
	}
	if ui.carouselDrag != nil && removed[ui.carouselDrag.owner] {
		ui.carouselDrag = nil
	}
	if ui.resizableDrag != nil && removed[ui.resizableDrag.owner] {
		ui.resizableDrag = nil
	}
	if ui.drag != nil && (removed[ui.drag.event.Source] || removed[ui.drag.event.Target]) {
		ui.drag = nil
	}
	for key, selection := range ui.selections {
		if removed[key.parent] || selection.selected != nil && removed[selection.selected.ID] {
			delete(ui.selections, key)
		}
	}
	for _, w := range ui.widgets {
		if removed[w.returnFocus] {
			w.returnFocus = ""
		}
	}
}

// inspectedText keeps a password out of inspection, which tools and logs read.
func inspectedText(w *Widget) string {
	if w.Password {
		return ""
	}
	return w.Text
}
