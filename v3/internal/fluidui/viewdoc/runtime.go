package viewdoc

import (
	"fmt"
	"image/color"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// ViewFileSuffix marks a project that a Wails application loads with pkg/fluidui.
const ViewFileSuffix = ".view.json"

// IsViewFile reports whether path is a Wails view rather than a Constructor
// project.
func IsViewFile(path string) bool { return strings.HasSuffix(path, ViewFileSuffix) }

// runtimeUnsupported names the components a running application cannot honour.
// It is the one list: pkg/fluidui refuses these, and the Library hides them from view
// files, so the editor never offers what the application would reject.
var runtimeUnsupported = map[string]string{
	"database-form": "needs a database, which views do not provide",
	"dropzone":      "native window hosts do not deliver desktop file drops",
}

const (
	databaseOnly = "it needs a database, which views do not provide"
	useStyle     = "use a border in the node's style"
)

// runtimeIgnored names, by component, the properties a running application does
// not honour. Like runtimeUnsupported it is the one list: the Inspector and wails3
// edit list leave them out of view files, and validation refuses a value other
// than the default. Plain constructor.json projects keep them.
var runtimeIgnored = map[string]map[string]string{
	"grid":            {"minColumnWidth": "auto-fit is not supported; set columns"},
	"card":            {"elevated": "a card's surface comes from the theme", "bordered": useStyle},
	"tabs":            {"align": "tabs always fill their row"},
	"scroll":          {"direction": "a scroll area scrolls whichever way its content overflows"},
	"toolbar":         {"bordered": useStyle, "sticky": "place the toolbar outside the scroll area instead"},
	"titlebar":        {"bordered": useStyle, "macInset": "it is platform-specific; a view file describes every platform"},
	"statusbar":       {"bordered": useStyle},
	"sidebar":         {"bordered": useStyle, "collapsible": "bind visible and hide it from Go"},
	"form":            {"preventDefault": "a native form has no page to leave"},
	"label":           {"for": "use the label property of the control itself"},
	"link":            {"external": "a link always opens in the system browser"},
	"search":          {"clearable": "the search field has no clear button", "autofocus": "focus is not set from a view file"},
	"avatar":          {"shape": "an avatar is always round"},
	"spinner":         {"label": "add a text beside the spinner"},
	"skeleton":        {"animated": "a skeleton does not animate"},
	"pagination":      {"labels": "pagination shows only page numbers"},
	"dropdown":        {"align": "the menu opens where the skin places it"},
	"window-controls": {"style": "it is platform-specific; a view file describes every platform"},
	"theme-toggle":    {"remember": "keep the choice in Go and call SetAppearance"},
	"output":          {"wrap": "output always wraps"},
	// A list bound to rows, with no row of its own, shows a field of each (list.go).
	"list": {"source": databaseOnly},
	// A table bound to rows sorts, filters and has row buttons of its own (table_view.go).
	"table": {"source": databaseOnly},
}

// runtimeIgnoredOptions names the options of a property that draw nothing of
// their own. It is read like runtimeIgnored.
var runtimeIgnoredOptions = map[string]map[string]map[string]string{
	"tabs": {"variant": {"pills": "it draws the same as segmented"}},
	"date": {"mode": {"datetime-local": "a date and a time are separate controls"}},
}

// RuntimeIgnored reports whether a running application ignores a property, and why.
func RuntimeIgnored(typeName, property string) (string, bool) {
	reason, ignored := runtimeIgnored[typeName][property]
	return reason, ignored
}

// RuntimeProps lists the properties a view file can use. Treat the result as
// immutable, like the catalogue it comes from.
func RuntimeProps(spec ComponentSpec) []PropertySpec {
	props := make([]PropertySpec, 0, len(spec.Props))
	for _, field := range spec.Props {
		if _, ignored := RuntimeIgnored(spec.Type, field.Key); ignored {
			continue
		}
		field.Options = RuntimeOptions(spec.Type, field)
		props = append(props, field)
	}
	return props
}

// RuntimeOptions lists the options of a property that a view file can use.
func RuntimeOptions(typeName string, field PropertySpec) []string {
	ignored := runtimeIgnoredOptions[typeName][field.Key]
	if len(ignored) == 0 {
		return field.Options
	}
	return slices.DeleteFunc(slices.Clone(field.Options), func(option string) bool {
		_, hidden := ignored[option]
		return hidden
	})
}

func markRuntime(components []ComponentSpec) []ComponentSpec {
	for i := range components {
		_, unsupported := runtimeUnsupported[components[i].Type]
		components[i].Runtime = !unsupported
	}
	return components
}

// RuntimeSupported reports whether an application can show a component.
func RuntimeSupported(typeName string) bool {
	spec, ok := Component(typeName)
	return ok && spec.Runtime
}

// RuntimeProblem explains why a known component cannot run.
func RuntimeProblem(typeName string) string { return runtimeUnsupported[typeName] }

// NodeProps merges a node's properties over its component's defaults, because
// a hand-written view may omit any of them.
func NodeProps(n *Node) Props {
	spec, _ := Component(n.Type)
	props := make(Props, len(spec.Defaults)+len(n.Props))
	maps.Copy(props, spec.Defaults)
	maps.Copy(props, n.Props)
	return props
}

// SetChoice selects value in a compiled radio-group, toggle-group, tabs, pagination
// or list node, without emitting events. The tabs value is the selected tab's node ID
// and a multiple toggle-group's value is comma-separated.
func SetChoice(view *fluidui.UI, n *Node, value string) {
	id := WidgetID(n.ID)
	switch n.Type {
	case "radio-group":
		for i := 0; ; i++ {
			option, ok := view.Lookup(fmt.Sprintf("%s::row%d::option%d", id, i, i))
			if !ok {
				return
			}
			option.Checked = option.Choice == value
		}
	case "toggle-group":
		if group, ok := view.Lookup(id); ok && ChoicesFromItems(n) {
			group.Choice = value // kept for options its items have yet to give
		}
		for i := 0; ; i++ {
			option, ok := view.Lookup(fmt.Sprintf("%s::option%d", id, i))
			if !ok {
				return
			}
			option.Checked = stringInList(option.Choice, strings.Split(value, ","))
		}
	case "tabs":
		if !slices.ContainsFunc(Panes(n), func(tab *Node) bool { return tab.ID == value }) {
			return
		}
		for _, tab := range Panes(n) {
			if button, ok := view.Lookup(WidgetID(tab.ID) + "::tab"); ok {
				button.Checked = tab.ID == value
			}
			_ = view.SetCollapsibleOpen(WidgetID(tab.ID), tab.ID == value)
		}
	case "pagination":
		props := NodeProps(n)
		if page, err := strconv.Atoi(value); err == nil {
			pages := max(1, int(props.num("pages", 10)))
			showPage(view, id, pages, max(1, min(pages, page)))
		}
	case "list":
		setListChoice(view, id, value)
	}
}

// pageWindow returns the page numbers to offer, at most five around current.
func pageWindow(pages, current int) []int {
	count := min(5, pages)
	first := max(1, min(current-2, pages-count+1))
	numbers := make([]int, count)
	for i := range numbers {
		numbers[i] = first + i
	}
	return numbers
}

func showPage(view *fluidui.UI, id string, pages, current int) {
	for slot, page := range pageWindow(pages, current) {
		if item, ok := view.Lookup(fmt.Sprintf("%s::page%d", id, slot)); ok {
			item.Text, item.Choice = strconv.Itoa(page), strconv.Itoa(page)
			item.Checked = page == current
		}
	}
}

// SetItems replaces the entries of a compiled select, dropdown or list. A list
// is recompiled in place, so options must be those the view was built with.
func SetItems(view *fluidui.UI, n *Node, items []string, options RenderOptions) error {
	id := WidgetID(n.ID)
	if handled, err := setInteractiveItems(view, n, items); handled {
		return err
	}
	if n.Type == "list" || recompiledOnItems(n.Type) {
		return replaceList(view, n, items, options)
	}
	if n.Type == "toggle-group" {
		return replaceChoices(view, n, items, options)
	}
	control, ok := view.Lookup(id + "::control")
	if !ok {
		control, ok = view.Lookup(id)
	}
	if !ok {
		return fmt.Errorf("node %q has no control", n.ID)
	}
	if view.SelectOpen(control.ID) {
		view.CloseSelect()
	}
	control.Options = selectOptions(n.Type, items)
	if n.Type == "select" && !slices.ContainsFunc(control.Options, func(o fluidui.SelectOption) bool { return o.Value == control.Choice }) {
		control.Choice = firstChoice(control)
	}
	return nil
}

// setListChoice marks the rows showing value. The list holds on to value, as the row
// may not exist yet: an application can choose a record before it adds it to the
// rows. A row of text is known by nothing but its text, so of rows that say the same
// thing every one is marked: that is what value says was chosen, and marking only the
// one pressed would claim the application can tell them apart when it cannot.
func setListChoice(view *fluidui.UI, id, value string) {
	if list, ok := view.Lookup(id); ok {
		list.Choice = value
	}
	for _, row := range listRows(view, id) {
		row.Checked = value != "" && row.Choice == value && row.Kind == fluidui.ButtonKind
	}
}

func listRows(view *fluidui.UI, id string) []*fluidui.Widget {
	var rows []*fluidui.Widget
	for i := 0; ; i++ {
		row, ok := view.Lookup(fmt.Sprintf("%s::item%d", id, i))
		if !ok {
			return rows
		}
		rows = append(rows, row)
	}
}

func replaceList(view *fluidui.UI, n *Node, items []string, options RenderOptions) error {
	live, ok := view.Lookup(WidgetID(n.ID))
	if !ok {
		return fmt.Errorf("node %q has no widget", n.ID)
	}
	next := *n
	next.Props = maps.Clone(n.Props)
	if next.Props == nil {
		next.Props = map[string]any{}
	}
	next.Props["items"], next.Props["source"] = items, ""
	next.Children = nil
	options.Design = false
	b := widgetCompiler{options: options, seen: make(map[string]bool), databaseForms: NewDatabaseForms()}
	root, err := b.node(&next, live.Parent)
	if err != nil {
		return err
	}
	// Layout and bound state belong to the live widget, a grid may have resized it.
	root.Flex, root.Hidden, root.Disabled = live.Flex, live.Hidden, live.Disabled
	chosen := live.Choice
	b.orderParents()
	if err := view.Replace(root.ID, b.widgets...); err != nil {
		return err
	}
	setListChoice(view, root.ID, chosen)
	return nil
}

// Slot names the Go a go-element shows.
func (p Props) Slot() (string, bool) {
	name, ok := p["slot"].(string)
	return name, ok
}

// NoChoices reports a radio or toggle group with no options: there is nothing to
// bind, and no group for the toolkit to find. A toggle-group whose items are bound
// has the options they give.
func NoChoices(n *Node) bool {
	return (n.Type == "radio-group" || n.Type == "toggle-group") && len(NodeProps(n).list("options")) == 0 && !ChoicesFromItems(n)
}

// ChoicesFromItems reports a toggle-group whose options are bound items, such as
// the records a form can pick many of (notes.picks.tags.options). Its options come
// and go as the items change, so its value is set and read here rather than by the
// toolkit's group: see SetChoice and ChosenOf.
func ChoicesFromItems(n *Node) bool {
	if n == nil || n.Type != "toggle-group" {
		return false
	}
	bindings, err := n.Bindings()
	_, bound := bindings["items"]
	return err == nil && bound
}

// ChosenOf is the value a toggle-group whose items are bound holds: its options that
// are on, by value, comma-separated, and the values set on it that no option of it
// shows yet. It keeps it, so that a value given before its option arrives shows once
// the option does.
func ChosenOf(view *fluidui.UI, n *Node) string {
	id := WidgetID(n.ID)
	multiple := Props(NodeProps(n)).flag("multiple")
	group, ok := view.Lookup(id)
	if !ok {
		return heldChoices(view, id, "", multiple)
	}
	group.Choice = heldChoices(view, id, group.Choice, multiple)
	return group.Choice
}

// heldChoices are the options of the toggle-group id that are on, and of kept, what
// was set on it, the values none of its options shows. A group that holds one choice
// holds an option that is on in place of what was kept.
func heldChoices(view *fluidui.UI, id, kept string, multiple bool) string {
	var chosen []string
	shown := map[string]bool{}
	for i := 0; ; i++ {
		option, ok := view.Lookup(fmt.Sprintf("%s::option%d", id, i))
		if !ok {
			break
		}
		shown[option.Choice] = true
		if option.Checked {
			chosen = append(chosen, option.Choice)
		}
	}
	if !multiple && len(chosen) > 0 {
		return strings.Join(chosen, ",")
	}
	for _, value := range strings.Split(kept, ",") {
		if value != "" && !shown[value] && !slices.Contains(chosen, value) {
			chosen = append(chosen, value)
		}
	}
	return strings.Join(chosen, ",")
}

// replaceChoices compiles a toggle-group again with items as its options, keeping
// what it shows chosen.
func replaceChoices(view *fluidui.UI, n *Node, items []string, options RenderOptions) error {
	live, ok := view.Lookup(WidgetID(n.ID))
	if !ok {
		return fmt.Errorf("node %q has no widget", n.ID)
	}
	// What the user turned on since anything read it, with what SetChoice and ChosenOf
	// keep for options yet to come.
	chosen := heldChoices(view, live.ID, live.Choice, Props(NodeProps(n)).flag("multiple"))
	next := *n
	next.Props = maps.Clone(n.Props)
	if next.Props == nil {
		next.Props = map[string]any{}
	}
	next.Props["options"], next.Props["value"] = items, chosen
	options.Design = false
	b := widgetCompiler{options: options, seen: make(map[string]bool), databaseForms: NewDatabaseForms()}
	root, err := b.node(&next, live.Parent)
	if err != nil {
		return err
	}
	root.Flex, root.Hidden, root.Disabled, root.Choice = live.Flex, live.Hidden, live.Disabled, chosen
	b.orderParents()
	return view.Replace(root.ID, b.widgets...)
}

// ProgressFraction converts a progress node's value to the widget's 0 to 1.
func ProgressFraction(n *Node, value float64) float64 {
	return max(0, min(1, value/max(1, NodeProps(n).num("max", 100))))
}

// ParseColor reads a colour property value.
func ParseColor(value string, theme fluidui.Theme) (color.NRGBA, bool) {
	return parseColor(value, theme)
}

// LinkTarget returns the address a link node opens, or "" when it has none that
// an application may hand to the system. Local files and custom schemes stay out,
// because following one could start a program.
func LinkTarget(n *Node) string {
	href := strings.TrimSpace(NodeProps(n).str("href"))
	target, err := url.Parse(href)
	if err != nil {
		return ""
	}
	switch strings.ToLower(target.Scheme) {
	case "http", "https", "mailto":
		return href
	}
	return ""
}

// Draggable reports whether a titlebar node moves its window.
func Draggable(n *Node) bool { return NodeProps(n).flag("draggable") }

// ThemeChoices are what a theme-toggle chooses between: following the system, or
// light or dark whatever it is.
var ThemeChoices = []string{"system", "light", "dark"}

// SetThemeIcon shows the choice a theme-toggle's icon is at: system, light or dark.
func SetThemeIcon(toggle *fluidui.Widget, choice string) {
	switch choice {
	case "system":
		toggle.Icons.Leading = lucide.Monitor
	case "dark":
		toggle.Icons.Leading = lucide.Moon
	default:
		toggle.Icons.Leading = lucide.Sun
	}
}

// themeMenu is the icon's menu of the choices, with the one it is at marked.
func themeMenu(choice string) []fluidui.SelectOption {
	options := make([]fluidui.SelectOption, 0, len(ThemeChoices))
	for _, value := range ThemeChoices {
		options = append(options, fluidui.SelectOption{Value: value, Label: strings.ToUpper(value[:1]) + value[1:], Kind: fluidui.MenuRadio, Group: "appearance", Checked: value == choice})
	}
	return options
}

// SetThemeToggle shows the choice a compiled theme-toggle is at, whichever variant
// it is: system, light or dark. A switch has two sides, and shows what is on screen.
func SetThemeToggle(view *fluidui.UI, id, choice string, dark bool) {
	if toggle, ok := view.Lookup(id); ok {
		switch toggle.Kind {
		case fluidui.SwitchKind:
			toggle.Checked = dark
		case fluidui.DropdownKind:
			SetThemeIcon(toggle, choice)
			for i := range toggle.Options {
				toggle.Options[i].Checked = toggle.Options[i].Value == choice
			}
		}
	}
	for _, side := range ThemeChoices {
		if part, ok := view.Lookup(id + "::" + side); ok {
			part.Checked = side == choice
		}
	}
}

// DateValue formats a date node's selection for binding.
func DateValue(selection fluidui.CalendarSelection) string {
	if len(selection.Dates) == 0 {
		return ""
	}
	return selection.Dates[0].Format(time.DateOnly)
}

// AppendLog adds an event to an event-log node's lines, keeping the node's limit.
// Events the node does not listen for leave lines as they are.
func AppendLog(n *Node, lines []string, event string, data any, now time.Time) []string {
	props := NodeProps(n)
	if want := props.str("event"); want != "" && want != "*" && want != event {
		return lines
	}
	line := event
	if props.flag("showData") && data != nil {
		line += " " + fmt.Sprint(data)
	}
	if props.flag("timestamps") {
		line = now.Format("15:04:05") + " " + line
	}
	lines = append(lines, line)
	if limit := int(props.num("maxItems", 0)); limit > 0 && len(lines) > limit {
		lines = lines[len(lines)-limit:]
	}
	return lines
}
