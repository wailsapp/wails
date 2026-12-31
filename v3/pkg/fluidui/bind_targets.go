package fluidui

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// complete fills in what the toolkit supplies for the target's name and type.
func (t *Target[T]) complete() error {
	t.builtIn()
	if t.Apply == nil {
		return fmt.Errorf("the toolkit has no %s of this type, so the target needs Apply", t.Name)
	}
	if show := t.Show; show != nil {
		apply := t.Apply
		t.Apply = func(view *UI, control *Widget, value T) error { return apply(view, control, show(value)) }
	}
	return nil
}

// builtIn fills in the toolkit's own Apply, Read and Later for a target with no Apply.
func (t *Target[T]) builtIn() {
	if t.Apply != nil {
		return
	}
	switch target := any(t).(type) {
	case *Target[string]:
		switch t.Name {
		case "value":
			target.Apply, target.Read = applyValue, readValue
		case "text", "label":
			target.Apply = applyText
		case "title":
			target.Apply = applyTitle
		case "description":
			target.Apply = applyDescription
		case "src":
			target.Apply = applyImageSource
		case "error":
			target.Apply = applyError
		case "morph state":
			target.Apply = applyMorphState
		case "motion variant":
			target.Apply = applyMotionVariant
		}
	case *Target[bool]:
		switch t.Name {
		case "checked":
			target.Apply, target.Read = applyChecked, readChecked
		case "enabled":
			target.Apply = applyEnabled
		case "visible":
			target.Apply = applyVisible
		case "open":
			target.Apply, target.Read, target.Later = applyOpen, readOpen, true
		}
	case *Target[float64]:
		if t.Name == "value" {
			target.Apply, target.Read = applyNumber, readNumber
		}
	case *Target[[]string]:
		if t.Name == "items" {
			target.Apply, target.Read = applyItems, readItems
		}
	case *Target[[]SelectOption]:
		if t.Name == "options" {
			target.Apply = applyOptions
		}
	}
}

// capability is what a target asks of a control. A float64 "value" is a number, which
// is not what a string "value" needs, so neither lands on the other's control and
// does nothing.
func (t *Target[T]) capability() string {
	if _, number := any(t).(*Target[float64]); number && t.Name == "value" {
		return "number"
	}
	return t.Name
}

// bindable reports what each built-in target can reach of a widget on its own: by
// its kind, or by the controller of a stateful widget. A group's root is plain flex,
// so bindableGroup covers those.
func bindable(name string, w *Widget) bool {
	kind, controller := w.Kind, controllerOf(w)
	switch name {
	case "value":
		switch controller.(type) {
		case *TreeView, *Sidebar:
			return true
		}
		switch kind {
		case InputKind, TextareaKind, SelectKind, TabsKind, ComboboxKind, CommandKind, InputOTPKind, TimePickerKind,
			DatePickerKind, CalendarKind, DropdownKind, ContextMenuKind:
			return true
		}
	case "error":
		return isTextEntry(w) || kind == DatePickerKind
	case "number":
		return kind == SliderKind || kind == CarouselKind || kind == ProgressKind
	case "checked":
		return kind == CheckboxKind || kind == SwitchKind || kind == ToggleKind
	case "text", "label":
		if _, ok := controller.(textController); ok {
			return true
		}
		if isTypography(w) {
			return true
		}
		switch kind {
		case TextKind, LabelKind, BadgeKind, ButtonKind, AlertKind, KbdKind, ToggleKind, DropdownKind, TextareaKind:
			return true
		}
	case "title", "description":
		return hasTitle(kind)
	case "items":
		if _, ok := controller.(*TagInput); ok {
			return true
		}
		switch kind {
		case SelectKind, DropdownKind, ContextMenuKind, ComboboxKind, CommandKind:
			return true
		}
	case "options":
		switch kind {
		case SelectKind, DropdownKind, ContextMenuKind:
			return true
		}
	case "open":
		switch kind {
		case DialogKind, SheetKind, AlertDialogKind, PopoverKind, HoverCardKind, CollapsibleKind:
			return true
		}
	case "src":
		return kind == ImageKind || kind == AvatarKind
	case "enabled", "visible", "morph state":
		return true
	case "motion variant":
		return w.Motion != nil
	}
	return false
}

// bindableGroup reports what a group of the given kind of member can bind. Any group
// holds a value. Only an accordion opens.
func bindableGroup(name string, member Kind) bool {
	return name == "value" && member != "" || name == "open" && member == AccordionKind
}

func isTypography(w *Widget) bool { return w.component != nil && w.component.name == typographyName }

// typographyHeading is the heading level of typography, or 0.
func typographyHeading(w *Widget) int {
	if !isTypography(w) {
		return 0
	}
	if cache, ok := w.component.state.(*typographyWrapCache); ok {
		return cache.headingLevel
	}
	return 0
}

// kindName is what an error calls a widget. CustomKind is how a widget is painted, not
// what it is, so it means nothing to someone who wrote NewTypography.
func kindName(w *Widget) string {
	switch {
	case w.component != nil && w.component.name != "":
		return w.component.name
	case w.Kind == CustomKind:
		return "custom element"
	}
	return string(w.Kind)
}

// textController is a stateful widget that shows text it is given.
type textController interface{ SetText(string) error }

func controllerOf(w *Widget) any {
	if w.mount == nil {
		return nil
	}
	return w.mount.controller
}

func isTextEntry(w *Widget) bool {
	return w.Kind == InputKind || w.Kind == TextareaKind || w.Kind == TimePickerKind
}

// isMember reports whether a widget belongs to the group with the given root. A
// breadcrumb's items have no group of their own, only their parent.
func isMember(w *Widget, root string) bool {
	switch w.Kind {
	case RadioKind, ToggleGroupKind, AccordionKind, PaginationKind, TabKind:
		return w.Group == root
	case BreadcrumbKind:
		return w.Parent == root
	}
	return false
}

// groupMembers lists the members of a group, in order.
func (ui *UI) groupMembers(id string) []*Widget {
	var members []*Widget
	for _, w := range ui.widgets {
		if isMember(w, id) {
			members = append(members, w)
		}
	}
	return members
}

// groupKind is the kind of a group's members, or empty if id is not a group.
func (ui *UI) groupKind(id string) Kind {
	if members := ui.groupMembers(id); len(members) > 0 {
		return members[0].Kind
	}
	return ""
}

// elementGroupKind is groupKind for an element not yet registered.
func elementGroupKind(e Element) Kind {
	id := e.Widget.ID
	var find func(Element) Kind
	find = func(parent Element) Kind {
		for _, child := range parent.Children {
			if child.Widget == nil {
				continue
			}
			if child.Widget.Kind != BreadcrumbKind && isMember(child.Widget, id) {
				return child.Widget.Kind
			}
			if child.Widget.Kind == BreadcrumbKind && parent.Widget == e.Widget {
				return BreadcrumbKind
			}
			if kind := find(child); kind != "" {
				return kind
			}
		}
		return ""
	}
	return find(e)
}

func applyValue(view *UI, w *Widget, value string) error {
	switch controller := controllerOf(w).(type) {
	case *TreeView:
		return controller.Select(value)
	case *Sidebar:
		return controller.SetActive(value)
	}
	switch w.Kind {
	case DropdownKind, ContextMenuKind:
		// These act on a pick and show no selection.
	case TimePickerKind:
		if value == "" || view.Focused() == w.ID {
			return nil // A time picker always shows a time, and the user owns a focused one.
		}
		chosen, err := parseTimeOfDay(value, TimePrecisionSecond)
		if err != nil {
			return err
		}
		return view.SetTimePickerValue(w.ID, chosen)
	case InputKind, TextareaKind:
		// The user owns a focused field. Replacing its text would disturb the
		// selection and any IME composition, so the latest value lands on blur, or
		// at the next edit, which is when landing is what the user needs.
		switch {
		case view.Focused() != w.ID:
			w.Text = value
		case view.landing && w.Text != value:
			view.cancelWidgetTextInput(w)
			w.Text = value
			w.cursor = utf8.RuneCountInString(value)
			w.selectionAnchor = w.cursor
		}
	case SelectKind:
		w.Choice = value
	case TabsKind:
		if value != "" {
			return view.SetTabsValue(w.ID, value)
		}
	case ComboboxKind:
		return view.SetComboboxSelection(w.ID, value)
	case CommandKind:
		if value != "" {
			return view.SetCommandSelected(w.ID, value)
		}
	case InputOTPKind:
		return view.SetInputOTPValue(w.ID, value)
	case DatePickerKind:
		dates, _ := parseDates(value) // a date that cannot be read selects nothing
		return view.SetDatePickerSelection(w.ID, dates...)
	case CalendarKind:
		return setCalendar(view, w.ID, value)
	default:
		members := view.groupMembers(w.ID)
		chosen := []string{value}
		if len(members) == 0 {
			return nil
		}
		if members[0].Multiple || members[0].Kind == AccordionKind {
			chosen = strings.Split(value, ",")
			for i := range chosen {
				chosen[i] = strings.TrimSpace(chosen[i])
			}
		}
		for _, member := range members {
			member.Checked = slices.Contains(chosen, member.Choice)
		}
	}
	return nil
}

func readValue(view *UI, w *Widget, event Event) (string, bool) {
	switch {
	case w.Kind == DropdownKind || w.Kind == ContextMenuKind:
		picked, ok := event.Value.(string)
		return picked, ok && event.Type == Click
	case w.Kind == CommandKind:
		// Its search field is a part of it, and what is typed there is no choice.
		picked, ok := event.Value.(CommandSelection)
		return picked.ID, ok && event.Type == Commit
	case w.Kind == FlexKind && controllerOf(w) == nil:
		if item := view.byID[event.ID]; item != nil && item.Kind == BreadcrumbKind {
			return item.Choice, event.Type == Click
		}
		var chosen []string
		for _, member := range view.groupMembers(w.ID) {
			if member.Checked {
				chosen = append(chosen, member.Choice)
			}
		}
		return strings.Join(chosen, ","), event.Type == Change
	}
	reported, ok := event.Reported()
	value, isText := reported.(string)
	return value, ok && isText
}

func parseDates(value string) ([]time.Time, error) {
	var dates []time.Time
	for _, text := range strings.Split(value, ",") {
		if text = strings.TrimSpace(text); text == "" {
			continue
		}
		date, err := time.Parse(time.DateOnly, text)
		if err != nil {
			return nil, fmt.Errorf("%q is not a date; use YYYY-MM-DD", text)
		}
		dates = append(dates, date)
	}
	return dates, nil
}

func formatDates(selection CalendarSelection) string {
	text := make([]string, len(selection.Dates))
	for i, date := range selection.Dates {
		text[i] = date.Format(time.DateOnly)
	}
	return strings.Join(text, ",")
}

func setCalendar(view *UI, id, value string) error {
	dates, err := parseDates(value)
	if err != nil {
		return err
	}
	current, err := view.CalendarSelection(id)
	if err != nil || slices.EqualFunc(current.Dates, dates, time.Time.Equal) {
		return err
	}
	if err := view.SetCalendarSelection(id, dates...); err != nil {
		return err
	}
	if len(dates) == 0 {
		return nil
	}
	return view.SetCalendarMonth(id, dates[0])
}

func applyNumber(view *UI, w *Widget, value float64) error {
	if math.IsNaN(value) {
		return nil
	}
	switch w.Kind {
	case SliderKind:
		w.Value = max(w.Min, min(w.Max, value))
	case ProgressKind:
		w.Value = max(0, min(1, value))
	case CarouselKind:
		return view.SetCarouselIndex(w.ID, int(value))
	}
	return nil
}

func readNumber(_ *UI, _ *Widget, event Event) (float64, bool) {
	reported, ok := event.Reported()
	value, isNumber := reported.(float64)
	return value, ok && isNumber
}

func applyChecked(_ *UI, w *Widget, value bool) error {
	w.Checked = value
	return nil
}

func readChecked(_ *UI, _ *Widget, event Event) (bool, bool) {
	value, ok := event.Value.(bool)
	return value, ok && event.Type == Change
}

// hasTitle reports whether kind shows a title and a description of its own.
func hasTitle(kind Kind) bool {
	switch kind {
	case DialogKind, AlertDialogKind, SheetKind, PopoverKind, HoverCardKind:
		return true
	}
	return false
}

// applyTitle sets the title an overlay shows.
func applyTitle(_ *UI, w *Widget, value string) error {
	w.Text = value
	return nil
}

// applyDescription sets the description an overlay shows.
func applyDescription(_ *UI, w *Widget, value string) error {
	w.Content = value
	return nil
}

func applyText(_ *UI, w *Widget, value string) error {
	if controller, ok := controllerOf(w).(textController); ok {
		return controller.SetText(value)
	}
	w.Text = value
	return nil
}

// applyEnabled disables the headers of tabs and accordions. A disabled widget
// disables its subtree, and what they contain is the application's.
func applyEnabled(view *UI, w *Widget, value bool) error {
	group := view.groupKind(w.ID)
	if w.Kind == CollapsibleKind || w.Kind == TabsKind || w.Kind == FlexKind && (group == AccordionKind || group == TabKind) {
		for _, trigger := range view.widgets {
			if (trigger.Kind == TabKind || trigger.Kind == AccordionKind) && trigger.Group == w.ID || w.Kind == CollapsibleKind && trigger.Trigger == w.ID {
				trigger.Disabled = !value
			}
		}
		return nil
	}
	w.Disabled = !value
	// A labelled control's field shows as disabled along with it.
	if holder, labelled := strings.CutSuffix(w.ID, "::control"); labelled && view.byID[holder] != nil {
		view.byID[holder].Disabled = !value
	}
	return nil
}

func applyVisible(view *UI, w *Widget, value bool) error {
	if isOverlay(w) {
		return applyOpen(view, w, value)
	}
	if w.ComponentTransition != nil {
		return view.SetComponentVisible(w.ID, value)
	}
	if w.Motion != nil {
		view.setVisibleAnimated(w, value)
	} else {
		w.Hidden = !value
	}
	// A tab's panel takes its button with it.
	if tab := view.byID[w.ID+"::tab"]; tab != nil {
		tab.Hidden = !value
	}
	return nil
}

// applyError puts a message on a field of any of the UI's forms.
func applyError(view *UI, w *Widget, message string) error {
	for _, forms := range view.forms {
		if forms.fields[w.ID] != nil {
			forms.SetFieldMessage(w.ID, message)
		}
	}
	return nil
}

func applyOpen(view *UI, w *Widget, value bool) error {
	switch {
	case w.Kind == FlexKind:
		openAccordion(view.groupMembers(w.ID), value)
		return nil
	case w.Kind == CollapsibleKind:
		return view.SetCollapsibleOpen(w.ID, value)
	case value:
		return view.OpenOverlay(w.ID)
	}
	return view.CloseOverlay(w.ID)
}

// openAccordion closes every section, or opens the first if none is open.
func openAccordion(sections []*Widget, open bool) {
	if !open {
		for _, section := range sections {
			section.Checked = false
		}
		return
	}
	if slices.ContainsFunc(sections, func(section *Widget) bool { return section.Checked }) {
		return
	}
	if first := slices.IndexFunc(sections, func(section *Widget) bool { return !section.Disabled }); first >= 0 {
		sections[first].Checked = true
	}
}

func readOpen(view *UI, w *Widget, event Event) (bool, bool) {
	if w.Kind == FlexKind {
		open := slices.ContainsFunc(view.groupMembers(w.ID), func(section *Widget) bool { return section.Checked })
		return open, event.Type == Change
	}
	value, ok := event.Value.(bool)
	return value, ok && event.Type == OpenChange
}

func readItems(_ *UI, _ *Widget, event Event) ([]string, bool) {
	state, ok := event.Value.(TagInputState)
	return state.Tags, ok && event.Type == Change
}

// applyOptions replaces a menu's entries whole. Entries that fail validation leave
// the old ones in place, and an open menu stays open; otherwise an open menu closes
// first, so it leaves with the entries it showed.
func applyOptions(view *UI, w *Widget, options []SelectOption) error {
	next := cloneSelectOptions(options)
	choice := w.Choice
	if w.Kind == SelectKind && !slices.ContainsFunc(next, func(o SelectOption) bool { return optionSelectable(o) && o.Value == choice }) {
		choice = ""
		if i := slices.IndexFunc(next, optionSelectable); i >= 0 {
			choice = next[i].Value
		}
	}
	before, chose := w.Options, w.Choice
	w.Options, w.Choice = next, choice
	err := validateSelect(w)
	w.Options, w.Choice = before, chose
	if err != nil {
		return err
	}
	if view.SelectOpen(w.ID) {
		view.CloseSelect()
	}
	w.Options, w.Choice = next, choice
	return nil
}

func applyItems(view *UI, w *Widget, items []string) error {
	if controller, ok := controllerOf(w).(*TagInput); ok {
		return controller.SetTags(items)
	}
	switch w.Kind {
	case ComboboxKind:
		options := make([]ComboboxOption, len(items))
		for i, item := range items {
			options[i] = ComboboxOption{Value: item, Text: item}
		}
		return view.SetComboboxOptions(w.ID, options)
	case CommandKind:
		entries := make([]CommandItem, len(items))
		for i, item := range items {
			entries[i] = CommandItem{ID: item, Text: item}
		}
		return view.SetCommandItems(w.ID, entries)
	}
	if view.SelectOpen(w.ID) {
		view.CloseSelect()
	}
	w.Options = make([]SelectOption, len(items))
	for i, item := range items {
		w.Options[i] = SelectOption{Value: item, Label: item}
	}
	if w.Kind == SelectKind && !slices.Contains(items, w.Choice) {
		w.Choice = ""
		if len(items) > 0 {
			w.Choice = items[0]
		}
	}
	return nil
}
