package viewdoc

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	// popupPart names the overlay of a popover or hover-card node.
	popupPart  = "popup"
	panelInset = 17.
)

// otpPatterns maps an input-otp's pattern property to the engine's expressions.
var otpPatterns = map[string]string{"digits": fluidui.OTPDigits, "letters": fluidui.OTPLetters, "alphanumeric": fluidui.OTPAlphanumeric}

// toasterPlaceholder holds a toaster's place: the first toast adds the real one.
func (b *widgetCompiler) toasterPlaceholder(_ *Node, w *fluidui.Widget, p Props) {
	w.Hidden = !b.design
	if b.design {
		b.part(w, "placeholder", fluidui.LabelKind, "Toaster · "+p.str("position"), 24)
	}
}

func (b *widgetCompiler) contextMenu(_ *Node, w *fluidui.Widget, p Props) string {
	w.Flex.Gap = cssPixels(p.str("gap"), 8)
	if !b.design {
		b.adopt(w, fluidui.NewContextMenu(fluidui.ContextMenuProps{Options: selectOptions("dropdown", p.list("items"))}).ID(w.ID))
	}
	return w.ID
}

// captioned puts a label above a control, when it has one, and returns the
// widget that is the control.
func (b *widgetCompiler) captioned(w *fluidui.Widget, p Props) *fluidui.Widget {
	label := p.str("label")
	if label == "" {
		return w
	}
	caption := b.part(w, "label", fluidui.LabelKind, label, 22)
	control := b.part(w, "control", fluidui.FlexKind, "", 36)
	control.Disabled, control.Tooltip = w.Disabled, w.Tooltip
	if !b.design {
		fluidui.Element{Widget: caption}.For(control.ID)
	}
	return control
}

func (b *widgetCompiler) calendar(n *Node, w *fluidui.Widget, p Props) {
	dates, err := parseDates(p.str("value"))
	if err != nil {
		b.issueOn(n, "value", err.Error())
	}
	b.adopt(w, fluidui.NewCalendar(fluidui.CalendarProps{Options: fluidui.CalendarOptions{Mode: fluidui.CalendarSelectionMode(p.str("mode")), Selected: dates,
		MinDate: b.dateProp(n, p, "min"), MaxDate: b.dateProp(n, p, "max"), FixedWeeks: p.flag("fixedWeeks"),
		ShowWeekNumbers: p.flag("weekNumbers"), HideOutsideDays: p.flag("hideOutsideDays")}}).ID(w.ID))
	w.Flex.AlignSelf = fluidui.AlignStart
}

func (b *widgetCompiler) dateProp(n *Node, p Props, key string) time.Time {
	dates, err := parseDates(p.str(key))
	if err != nil {
		b.issueOn(n, key, err.Error())
	}
	if len(dates) == 0 {
		return time.Time{}
	}
	return dates[0]
}

// parseDates reads a calendar value: dates separated by commas.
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

func formatDates(dates []time.Time) string {
	text := make([]string, len(dates))
	for i, date := range dates {
		text[i] = date.Format(time.DateOnly)
	}
	return strings.Join(text, ",")
}

func (b *widgetCompiler) combobox(n *Node, w *fluidui.Widget, p Props) {
	control := b.captioned(w, p)
	options := uniqueChoices(p.list("options"))
	if len(options) != len(p.list("options")) {
		b.issueOn(n, "options", "Combobox options must have different values")
	}
	selected := p.str("value")
	if selected != "" && !slices.ContainsFunc(options, func(o fluidui.ComboboxOption) bool { return o.Value == selected }) {
		b.issueOn(n, "value", fmt.Sprintf("%q is not one of the options", selected))
		selected = ""
	}
	b.adopt(control, fluidui.NewCombobox(fluidui.ComboboxProps{Placeholder: p.str("placeholder"),
		Options: fluidui.ComboboxOptions{Options: options, Selected: selected, EmptyText: p.str("emptyText"), ShowClear: p.flag("clearable"), AutoHighlight: true}}).ID(control.ID))
	control.Flex.Height = fluidui.Px(skinSize(b.metrics().ControlHeight, 36))
}

// uniqueChoices reads `value|Label` lines, keeping the first of any repeats.
func uniqueChoices(list []string) []fluidui.ComboboxOption {
	options := make([]fluidui.ComboboxOption, 0, len(list))
	seen := map[string]bool{}
	for i, item := range list {
		value, label := OptionParts(item)
		if value == "" {
			value = strconv.Itoa(i)
		}
		if !seen[value] {
			seen[value] = true
			options = append(options, fluidui.ComboboxOption{Value: value, Text: label})
		}
	}
	return options
}

func (b *widgetCompiler) command(n *Node, w *fluidui.Widget, p Props) {
	items := commandItems(p.list("items"))
	if len(items) != len(p.list("items")) {
		b.issueOn(n, "items", "Commands must have different values")
	}
	selected := p.str("value")
	if selected != "" && !slices.ContainsFunc(items, func(item fluidui.CommandItem) bool { return item.ID == selected }) {
		b.issueOn(n, "value", fmt.Sprintf("%q is not one of the commands", selected))
		selected = ""
	}
	b.adopt(w, fluidui.NewCommand(fluidui.CommandProps{Options: fluidui.CommandOptions{Items: items, Selected: selected, Placeholder: p.str("placeholder"), EmptyText: p.str("emptyText"), Loop: true}}).ID(w.ID))
	w.Flex.Height = fluidui.Px(p.num("height", 280))
}

func commandItems(list []string) []fluidui.CommandItem {
	options := uniqueChoices(list)
	items := make([]fluidui.CommandItem, len(options))
	for i, option := range options {
		items[i] = fluidui.CommandItem{ID: option.Value, Text: option.Text}
	}
	return items
}

func (b *widgetCompiler) toggle(w *fluidui.Widget, p Props) {
	b.adopt(w, fluidui.NewToggle(p.str("label"), fluidui.ToggleProps{Pressed: p.flag("checked"), Variant: variant(p.str("variant")), Icons: fluidui.IconSlots{Leading: renderIcon(p.str("icon"))}}).ID(w.ID))
	w.Flex.Height = fluidui.Px(controlSize(p.str("size"), b.metrics().ButtonHeight))
	w.Flex.AlignSelf = fluidui.AlignStart
}

func (b *widgetCompiler) inputOTP(n *Node, w *fluidui.Widget, p Props) {
	control := b.captioned(w, p)
	length := max(1, int(p.num("length", 6)))
	options := &fluidui.InputOTPOptions{MaxLength: length, Groups: evenGroups(length, int(p.num("groups", 1))), Pattern: otpPatterns[p.str("pattern")]}
	value := p.str("value")
	if !fluidui.ValidInputOTP(value, options) {
		b.issueOn(n, "value", fmt.Sprintf("%q does not fit this code", value))
		value = ""
	}
	b.adopt(control, fluidui.NewInputOTP(fluidui.InputOTPProps{Value: value, Options: *options}).ID(control.ID))
	control.Flex.Height = fluidui.Px(36)
	control.Flex.AlignSelf = fluidui.AlignStart
}

// evenGroups splits slots into groups whose sizes differ by at most one.
func evenGroups(slots, groups int) []int {
	groups = max(1, min(groups, slots))
	sizes := make([]int, groups)
	for i := range sizes {
		sizes[i] = slots / groups
		if i < slots%groups {
			sizes[i]++
		}
	}
	return sizes
}

// triggeredPanel builds a popover or hover card: a trigger in the page and an
// overlay anchored to it, which holds the children. In design mode the children
// stay in the page to edit.
func (b *widgetCompiler) triggeredPanel(n *Node, w *fluidui.Widget, p Props) string {
	w.Flex.Gap = cssPixels(p.str("gap"), 8)
	w.Flex.AlignSelf = fluidui.AlignStart
	trigger := b.part(w, "trigger", fluidui.ButtonKind, p.str("label"), skinSize(b.metrics().ButtonHeight, 36))
	trigger.Variant = variant(p.str("variant"))
	trigger.Flex.AlignSelf = fluidui.AlignStart
	if n.Type == "hover-card" {
		trigger.Variant = fluidui.Link
		trigger.Flex.Height = fluidui.Px(fluidui.TextLineHeight(14))
	}
	if b.design {
		w.Variant = fluidui.Outline
		return w.ID
	}
	popup := b.part(w, popupPart, fluidui.PopoverKind, p.str("title"), 0)
	popup.Content = p.str("description")
	popup.Open = p.flag("open")
	popup.Flex.Height = fluidui.Length{}
	width := p.num("width", 288)
	popup.Bounds.W = width
	side, align := fluidui.HoverCardSide(p.str("side")), fluidui.HoverCardAlign(p.str("align"))
	if n.Type == "hover-card" {
		openDelay := time.Duration(p.num("openDelay", 700)) * time.Millisecond
		closeDelay := time.Duration(p.num("closeDelay", 300)) * time.Millisecond
		popup.Kind = fluidui.HoverCardKind
		popup.HoverCard = &fluidui.HoverCardOptions{AnchorID: trigger.ID, Side: side, Align: align, OpenDelay: &openDelay, CloseDelay: &closeDelay}
	} else {
		popup.Popover = &fluidui.PopoverOptions{AnchorID: trigger.ID, Side: side, Align: align}
		popup.Flex.Width = fluidui.Px(width)
		trigger.Trigger = popup.ID
	}
	body := b.part(popup, "body", fluidui.FlexKind, "", 0)
	body.Flex.Height = fluidui.Length{}
	body.Flex.Width = fluidui.Px(width - 2*panelInset)
	body.Flex.Direction = fluidui.Column
	body.Flex.Gap = w.Flex.Gap
	body.Bounds.X, body.Bounds.Y = panelInset, panelHeadHeight(p)
	return body.ID
}

// panelHeadHeight is where a panel's children start, below the text it draws.
func panelHeadHeight(p Props) float64 {
	switch {
	case p.str("description") != "":
		return 72
	case p.str("title") != "":
		return 48
	}
	return panelInset
}

// OverlayID is the widget to open and close for a node.
func OverlayID(n *Node) string {
	if n.Type == "popover" || n.Type == "hover-card" {
		return WidgetID(n.ID) + "::" + popupPart
	}
	return WidgetID(n.ID)
}

// InteractiveEvent reads the value of an event from these components. handled
// is false when the component's events are read the ordinary way.
func InteractiveEvent(nodeType string, event fluidui.Event) (value any, reported, handled bool) {
	switch nodeType {
	case "calendar":
		selection, ok := event.Value.(fluidui.CalendarSelection)
		return formatDates(selection.Dates), ok && event.Type == fluidui.Change, true
	case "combobox":
		selection, ok := event.Value.(fluidui.ComboboxSelection)
		return selection.Value, ok && event.Type == fluidui.Change, true
	case "command":
		selection, ok := event.Value.(fluidui.CommandSelection)
		return selection.ID, ok && event.Type == fluidui.Commit, true
	case "context-menu":
		picked, ok := event.Value.(string)
		return picked, ok && event.Type == fluidui.Click, true
	}
	return nil, false, false
}

// setInteractiveItems replaces the entries of these components. It reports false
// for any other component.
func setInteractiveItems(view *fluidui.UI, n *Node, items []string) (bool, error) {
	id := WidgetID(n.ID)
	switch n.Type {
	case "combobox":
		if _, labelled := view.Lookup(id + "::control"); labelled {
			id += "::control"
		}
		return true, view.SetComboboxOptions(id, uniqueChoices(items))
	case "command":
		return true, view.SetCommandItems(id, commandItems(items))
	case "context-menu":
		menu, ok := view.Lookup(id)
		if !ok {
			return true, fmt.Errorf("node %q has no widget", n.ID)
		}
		if view.SelectOpen(id) {
			view.CloseSelect()
		}
		menu.Options = selectOptions("dropdown", items)
		return true, nil
	}
	return false, nil
}

// ToasterOf returns the options of a toaster node and how long its toasts show.
func ToasterOf(n *Node) (fluidui.ToasterOptions, time.Duration) {
	props := NodeProps(n)
	position := fluidui.ToastPosition(props.str("position"))
	if position == "bottom-right" {
		position = fluidui.ToastBottomRight
	}
	options := fluidui.ToasterOptions{ID: WidgetID(n.ID) + "::toasts", Position: position, MaxVisible: int(props.num("maxVisible", 3))}
	return options, time.Duration(props.num("duration", 5) * float64(time.Second))
}

func interactiveBindingTargets() []BindingTarget {
	return []BindingTarget{
		{Name: "value", Kind: KindString, TwoWay: true, Types: []string{"calendar", "combobox", "command", "input-otp"}},
		{Name: "checked", Kind: KindBool, TwoWay: true, Types: []string{"toggle"}},
		{Name: "open", Kind: KindBool, TwoWay: true, Types: []string{"popover", "hover-card"}},
		{Name: "items", Kind: KindList, Types: []string{"combobox", "command", "context-menu"}},
	}
}

// interactiveChangeTypes raise change; interactiveEnabledTypes take input.
var (
	interactiveChangeTypes  = []string{"calendar", "combobox", "command", "context-menu", "toggle", "input-otp"}
	interactiveEnabledTypes = []string{"calendar", "combobox", "command", "toggle", "input-otp", "popover"}
)
