package viewdoc

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"encoding/json"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// EjectTypes says what the model's names are, from the manifest: a property's kind,
// the Go field behind each of a struct's names, and what an action is given.
type EjectTypes struct {
	Properties map[string]string
	Fields     map[string]map[string]string
	ActionArgs map[string]string
	Snapshots  map[string]bool
}

// ejector writes one view as Go: the constructors and modifiers a person would use,
// and no reference to any file. It only ever goes this way: the Go is not read back.
type ejector struct {
	model, receiver string
	types           EjectTypes
	imports         map[string]bool
	notes           []Issue
	rowType, row    string // the row in scope, inside a list
	// loaderSaid is whether a note has said where pictures load from.
	loaderSaid bool
	// helpers are the functions the view's Go needs beside it, by name: what turns a
	// row's word into a variant, as the view does.
	helpers map[string]string
}

// Eject writes a window as Go, as a function of the model that holds its state. The
// file it makes belongs to whoever ran it, so it says where it came from and not that
// it is generated: nothing will run again over it. Every note says what did not carry
// over, in the words a person needs, and each also stands as a TODO in the code.
//
// The Go is not formatted: viewtool does that, so that an application, which links
// this package and never calls this, does not link go/format as well.
func Eject(window *Window, source, packageName, model string, types EjectTypes) ([]byte, []Issue, error) {
	if window == nil || window.Root == nil {
		return nil, nil, fmt.Errorf("the view has no window")
	}
	e := &ejector{model: model, receiver: lowerName(model), types: types, imports: map[string]bool{"github.com/wailsapp/wails/v3/pkg/fluidui": true}}
	body := e.node(window.Root)
	var out strings.Builder
	fmt.Fprintf(&out, "// %s is the Go that %s became. It is yours now: nothing regenerates it.\n\npackage %s\n\nimport (\n", model+"View", source, packageName)
	paths := make([]string, 0, len(e.imports))
	for path := range e.imports {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		fmt.Fprintf(&out, "\t%q\n", path)
	}
	fmt.Fprintf(&out, ")\n\n// %sView builds the screen.\nfunc %sView(%s *%s) fluidui.Element {\n\treturn %s\n}\n", model, model, e.receiver, model, body)
	for _, name := range slices.Sorted(maps.Keys(e.helpers)) {
		out.WriteString("\n" + e.helpers[name])
	}
	return []byte(out.String()), e.notes, nil
}

func lowerName(name string) string {
	runes := []rune(name)
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}

func goName(name string) string {
	runes := []rune(name)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// field names a Go field of a name as the manifest knows it.
func (e *ejector) field(structType, name string) string {
	if goField, known := e.types.Fields[structType][name]; known {
		return goField
	}
	return goName(name)
}

// reference writes the Ref behind a bound name: &m.Title, or a FieldOf for a field
// of a struct property. The first word is the model, which is the receiver.
func (e *ejector) reference(source string) string {
	parts := strings.Split(source, ".")
	if len(parts) < 2 {
		return strconv.Quote(source)
	}
	if len(parts) == 2 {
		return "&" + e.receiver + "." + goName(parts[1])
	}
	owner := parts[0] + "." + parts[1]
	structType := e.types.Properties[owner]
	kind := e.types.Properties[source]
	field := e.field(structType, parts[2])
	return fmt.Sprintf("fluidui.FieldOf[%s, %s](&%s.%s, func(value *%s) *%s { return &value.%s })", structType, kind, e.receiver, goName(parts[1]), structType, kind, field)
}

// text writes a string, or the expression that fills a row's fields into one.
func (e *ejector) text(value string) string {
	if e.row == "" || !strings.Contains(value, rowOpen) {
		return strconv.Quote(value)
	}
	var format strings.Builder
	var args []string
	rest := value
	for {
		before, after, found := strings.Cut(rest, rowOpen)
		format.WriteString(strings.ReplaceAll(before, "%", "%%"))
		if !found {
			break
		}
		name, tail, closed := strings.Cut(after, "}")
		if !closed {
			format.WriteString(rowOpen + after)
			break
		}
		format.WriteString("%v")
		args = append(args, e.row+"."+e.field(e.rowType, name))
		rest = tail
	}
	if format.String() == "%v" && len(args) == 1 {
		e.imports["fmt"] = true
		return "fmt.Sprint(" + args[0] + ")"
	}
	e.imports["fmt"] = true
	return fmt.Sprintf("fmt.Sprintf(%q, %s)", format.String(), strings.Join(args, ", "))
}

// variantName writes a catalogue variant.
func variantName(value string) string {
	switch value {
	case "secondary":
		return "fluidui.Secondary"
	case "outline":
		return "fluidui.Outline"
	case "ghost":
		return "fluidui.Ghost"
	case "danger", "destructive":
		return "fluidui.Destructive"
	case "link":
		return "fluidui.Link"
	}
	return ""
}

func stringList(items []string) string {
	quoted := make([]string, len(items))
	for i, item := range items {
		quoted[i] = strconv.Quote(item)
	}
	return strings.Join(quoted, ", ")
}

// options writes a list of `value|Label` lines as select options.
func options(items []string) string {
	entries := make([]string, len(items))
	for i, item := range items {
		value, label := OptionParts(item)
		entries[i] = fmt.Sprintf("{Value: %q, Label: %q}", value, label)
	}
	return "[]fluidui.SelectOption{" + strings.Join(entries, ", ") + "}"
}

// children writes a node's children as arguments.
// childList is children as the whole of an argument list.
func (e *ejector) childList(n *Node) string { return strings.TrimPrefix(e.children(n), ",") }

func (e *ejector) children(n *Node) string {
	parts := make([]string, len(n.Children))
	for i, child := range n.Children {
		parts[i] = e.node(child)
	}
	if len(parts) == 0 {
		return ""
	}
	return ",\n" + strings.Join(parts, ",\n") + ",\n"
}

// flex writes the catalogue's flex properties as modifiers.
func flexModifiers(p Props) string {
	var out strings.Builder
	if gap := cssPixels(p.str("gap"), 8); gap != 8 {
		fmt.Fprintf(&out, ".Gap(%g)", gap)
	}
	if padding := parseEdges(p.str("padding")); padding != (fluidui.Edges{}) {
		if padding.Top == padding.Right && padding.Right == padding.Bottom && padding.Bottom == padding.Left {
			fmt.Fprintf(&out, ".Padding(%g)", padding.Top)
		} else {
			fmt.Fprintf(&out, ".Padding(%g, %g, %g, %g)", padding.Top, padding.Right, padding.Bottom, padding.Left)
		}
	}
	return out.String()
}

// node writes one node and what is connected to it.
func (e *ejector) node(n *Node) string {
	p := NodeProps(n)
	id := strconv.Quote(n.ID)
	text := func(key string) string { return e.text(p.str(key)) }
	var code string
	switch n.Type {
	case "page", "column", "form", "tab", "sidebar", "aspect-ratio", "grid", "resizable", "carousel", "context-menu":
		code = "fluidui.FlexColumn(" + e.childList(n) + ").ID(" + id + ")" + flexModifiers(p)
		if n.Type != "page" && n.Type != "column" && n.Type != "form" && n.Type != "tab" {
			code = e.todo(n, "was a "+n.Type+"; it is a plain column here", code)
		}
	case "row", "toolbar", "titlebar", "statusbar":
		code = "fluidui.FlexRow(" + e.childList(n) + ").ID(" + id + ")" + flexModifiers(p)
	case "card":
		code = "fluidui.Card(" + e.childList(n) + ").ID(" + id + ")"
	case "scroll":
		code = "fluidui.ScrollArea(" + e.childList(n) + ").ID(" + id + ")"
	case "dialog", "sheet", "popover", "hover-card":
		code = "fluidui." + map[string]string{"dialog": "Dialog", "sheet": "Sheet", "popover": "Popover", "hover-card": "HoverCard"}[n.Type] + "(" + e.childList(n) + ").ID(" + id + ").Title(" + text("title") + ")"
	case PagesType:
		code = e.pages(n)
	case "tabs":
		code = "fluidui.Tabs().ID(" + id + ")"
		for _, tab := range Panes(n) {
			label := NodeProps(tab).str("label")
			code += fmt.Sprintf(".\nTab(%q, %s%s)", tab.ID, e.text(label), e.children(tab))
		}
		for _, child := range n.Children {
			if child.Type == "toolbar" {
				code += ".\nTabsToolbar(" + strings.TrimSuffix(strings.TrimPrefix(e.children(child), ",\n"), ",\n") + ")"
			}
		}
	case "heading", "text", "label", "code":
		code = "fluidui.Text(" + text("text") + ").ID(" + id + ")"
		if n.Type == "heading" {
			levels := []float64{34, 28, 24, 20, 18, 16}
			code += fmt.Sprintf(".FontSize(%g).Weight(600)", levels[max(0, min(5, int(p.num("level", 2))-1))])
		}
		// A Text wraps as the view's does; its lines are placed as the view's are.
		switch p.str("align") {
		case "center":
			code += ".TextAlign(fluidui.TextAlignCenter)"
		case "right":
			code += ".TextAlign(fluidui.TextAlignEnd)"
		}
		if p.flag("muted") {
			code += ".Tone(fluidui.ToneMuted)"
		}
	case "link":
		code = "fluidui.Button(" + text("text") + ").ID(" + id + ").Variant(fluidui.Link)"
	case "badge":
		code = e.badge(id, text("text"), p.str("variant"))
	case "button":
		code = "fluidui.Button(" + text("label") + ").ID(" + id + ")"
		if e.fromRow(p.str("variant")) {
			code += ".Variant(" + e.helper("viewVariant", viewVariantGo) + "(" + e.text(p.str("variant")) + "))"
		} else if look := variantName(p.str("variant")); look != "" {
			code += ".Variant(" + look + ")"
		}
	case "iconbutton":
		code = "fluidui.Button(\"\").ID(" + id + ").Icon(" + text("icon") + ")"
	case "input", "search", "textarea":
		code = "fluidui.Input().ID(" + id + ")"
		if n.Type == "textarea" {
			code = "fluidui.Textarea().ID(" + id + ")"
		}
		if value := p.str("placeholder"); value != "" {
			code += ".Placeholder(" + e.text(value) + ")"
		}
		if value := p.str("value"); value != "" {
			code += ".Value(" + e.text(value) + ")"
		}
		code = e.labelled(n, p, code)
	case "checkbox", "switch":
		code = "fluidui." + goName(n.Type) + "().ID(" + id + ")"
		if p.flag("checked") {
			code += ".Checked()"
		}
		code = e.labelled(n, p, code)
	case "slider":
		code = fmt.Sprintf("fluidui.NewSlider(fluidui.SliderProps{Value: %g, Min: %g, Max: %g, Step: %g}).ID(%s)", p.num("value", 50), p.num("min", 0), p.num("max", 100), p.num("step", 1), id)
		code = e.labelled(n, p, code)
	case "select":
		code = "fluidui.Select().ID(" + id + ").Options(" + options(p.list("options")) + ")"
		code = e.labelled(n, p, code)
	case "dropdown":
		code = "fluidui.NewDropdownMenu(" + text("label") + ", fluidui.DropdownMenuProps{Options: " + options(p.list("items")) + "}).ID(" + id + ")"
	case "date":
		code = "fluidui.NewDatePicker(fluidui.DatePickerProps{}).ID(" + id + ")"
		code = e.labelled(n, p, code)
	case "calendar":
		code = "fluidui.NewCalendar(fluidui.CalendarProps{}).ID(" + id + ")"
	case "toggle":
		code = "fluidui.Toggle(" + text("label") + ").ID(" + id + ")"
	case "progress":
		code = fmt.Sprintf("fluidui.NewProgress(%g).ID(%s)", p.num("value", 40)/max(1, p.num("max", 100)), id)
	case "spinner":
		code = "fluidui.NewSpinner().ID(" + id + ")"
	case "divider":
		code = "fluidui.NewSeparator().ID(" + id + ")"
	case "skeleton":
		code = "fluidui.NewSkeleton().ID(" + id + ")"
	case "alert":
		code = "fluidui.Alert(" + text("title") + ").ID(" + id + ").Description(" + text("message") + ")"
	case "avatar":
		code = "fluidui.Avatar().ID(" + id + ").Fallback(" + strconv.Quote(initials(p.str("name"))) + ")"
		if source := p.str("src"); source != "" {
			code = fmt.Sprintf("fluidui.NewAvatar(fluidui.AvatarProps{Fallback: %q, Source: %s, Fit: fluidui.ImageCover}).ID(%s)", initials(p.str("name")), e.text(source), id)
		}
		code = e.pictures(n, p, code)
	case "image":
		code = e.image(n, p)
	case "stat":
		code = e.stat(n, p)
	case "empty-state":
		code = "fluidui.Empty(" + text("title") + ").ID(" + id + ").Description(" + text("description") + ")"
	case "output", "event-log":
		code = "fluidui.Textarea().ID(" + id + ")"
	case "spacer":
		code = "fluidui.FlexColumn().ID(" + id + ").Grow(1)"
	case "list":
		code = e.list(n, p)
	case DataSourceType:
		return e.todo(n, "is data, not a control: datasource.Bind registers the same names in Go", `fluidui.FlexColumn().ID(`+id+`)`)
	case "go-element":
		slot := p.str("slot")
		if _, name, found := strings.Cut(slot, "."); found {
			return e.receiver + "." + goName(name) + "()"
		}
		return e.todo(n, "names no method for its Go", `fluidui.Text("").ID(`+id+`)`)
	default:
		code = e.todo(n, "has no one Go form: write it by hand", "fluidui.Text("+strconv.Quote(n.Type)+").ID("+id+")")
	}
	return e.connected(n, e.rowStyle(n, code))
}

// fromRow reports a value a row fills in.
func (e *ejector) fromRow(value string) bool { return e.row != "" && strings.Contains(value, rowOpen) }

// helper names a function the Go needs beside the view, and adds it once.
func (e *ejector) helper(name, code string) string {
	if e.helpers == nil {
		e.helpers = map[string]string{}
	}
	e.helpers[name] = code
	return name
}

// badgeLooks are a badge's words for its variant as Go, which badgeLook reads too.
var badgeLooks = map[string][2]string{
	"neutral": {"fluidui.Secondary", ""}, "accent": {"fluidui.Default", ""},
	"success": {"fluidui.Default", "fluidui.ToneSuccess"}, "warning": {"fluidui.Default", "fluidui.ToneWarning"},
}

// badge writes a badge with its variant. A badge's words are about status, and a row's
// is turned into a look as the view turns it.
func (e *ejector) badge(id, text, variant string) string {
	if e.fromRow(variant) {
		e.imports["fmt"] = true
		e.helper("viewVariant", viewVariantGo)
		return e.helper("viewBadge", viewBadgeGo) + "(" + id + ", " + text + ", " + e.text(variant) + ")"
	}
	look, tone := "fluidui.Secondary", ""
	if words, ok := badgeLooks[variant]; ok {
		look, tone = words[0], words[1]
	} else if named := variantName(variant); named != "" {
		look = named
	} else if variant != "" {
		look = "fluidui.Default"
	}
	code := "fluidui.NewBadge(" + text + ", " + look + ").ID(" + id + ")"
	if tone != "" {
		code += ".Tone(" + tone + ")"
	}
	return code
}

// viewVariantGo turns a word into a variant as a view does: one it does not know is
// the default.
const viewVariantGo = `// viewVariant is the variant a view's word names. One it does not know is the default.
func viewVariant(name string) fluidui.Variant {
	switch name {
	case "secondary", "outline", "ghost", "link":
		return fluidui.Variant(name)
	case "danger", "destructive":
		return fluidui.Destructive
	}
	return fluidui.Default
}
`

// viewBadgeGo is a badge whose variant is a word, as a view's is. It needs viewVariant.
const viewBadgeGo = `// viewBadge is a badge whose look is a view's word for it: neutral, accent, success,
// warning, or a variant. One it does not know is neutral, a badge's default.
func viewBadge(id, text, look string) fluidui.Element {
	switch look {
	case "accent", "primary":
		return fluidui.NewBadge(text, fluidui.Default).ID(id)
	case "success":
		return fluidui.NewBadge(text, fluidui.Default).ID(id).Tone(fluidui.ToneSuccess)
	case "warning":
		return fluidui.NewBadge(text, fluidui.Default).ID(id).Tone(fluidui.ToneWarning)
	case "secondary", "outline", "ghost", "link", "danger", "destructive":
		return fluidui.NewBadge(text, viewVariant(look)).ID(id)
	}
	return fluidui.NewBadge(text, fluidui.Secondary).ID(id)
}
`

// rowStyle says what of a row's style did not carry over: Go has no reader of a
// style value's text, so a colour or a size a row gives is the application's to set.
func (e *ejector) rowStyle(n *Node, code string) string {
	if e.row == "" {
		return code
	}
	for _, key := range sortedStringKeys(n.Style) {
		value := n.Style[key]
		if !strings.Contains(value, rowOpen) {
			continue
		}
		code = e.todo(n, fmt.Sprintf("took its %s from the row, %s: set it in Go, as with .Background or .Width", key, e.text(value)), code)
	}
	return code
}

// labelled puts a control's label beside it, as a person would with Field.
func (e *ejector) labelled(n *Node, p Props, code string) string {
	label := p.str("label")
	if label == "" {
		return code
	}
	field := "fluidui.Field(" + e.connected(n, code) + ").ID(" + strconv.Quote(n.ID+"-field") + ").Label(" + e.text(label) + ")"
	if p.flag("required") {
		field += ".Required()"
	}
	e.connectedDone(n)
	return field
}

// todo records what did not carry over, and leaves a comment where it is.
func (e *ejector) todo(n *Node, message, code string) string {
	e.notes = append(e.notes, Issue{NodeID: n.ID, Message: message, Note: true})
	return fmt.Sprintf("/* TODO: %s %s */ %s", n.ID, message, code)
}

// list writes a list: fluidui.List of a struct's rows with its template as the row
// function, or the plain text list it would otherwise be.
func (e *ejector) list(n *Node, p Props) string {
	id := strconv.Quote(n.ID)
	bindings, _ := n.Bindings()
	rows, typed := bindings["rows"]
	if !typed || len(n.Children) == 0 {
		var parts []string
		for i, item := range p.list("items") {
			parts = append(parts, fmt.Sprintf("fluidui.Text(%q).ID(%q)", item, fmt.Sprintf("%s-%d", n.ID, i)))
		}
		if len(parts) == 0 {
			return "fluidui.FlexColumn().ID(" + id + ")"
		}
		return "fluidui.FlexColumn(\n" + strings.Join(parts, ",\n") + ",\n).ID(" + id + ")"
	}
	rowType := strings.TrimPrefix(e.types.Properties[rows.Source], "[]")
	outerType, outerRow := e.rowType, e.row
	e.rowType, e.row = rowType, "row"
	body := e.node(n.Children[0])
	e.rowType, e.row = outerType, outerRow
	code := fmt.Sprintf("fluidui.List(%s, func(row %s) fluidui.Element {\nreturn %s\n}).ID(%s)", e.reference(rows.Source), rowType, body, id)
	if key := p.str("rowKey"); key != "" {
		code += fmt.Sprintf(".\nKey(func(row %s) string { return row.%s })", rowType, e.field(rowType, key))
	}
	if selected, ok := bindings["selected"]; ok {
		code += ".\nSelect(" + e.reference(selected.Source) + ")"
	}
	events, _ := n.Events()
	if action, ok := events["click"]; ok {
		_, method, _ := strings.Cut(action, ".")
		call := e.receiver + "." + goName(method)
		if e.types.ActionArgs[action] == "" {
			// An action that takes nothing runs when a row is chosen, as the view ran it:
			// Select has already given it the row.
			call = fmt.Sprintf("func(%s) error { return %s() }", rowType, call)
		}
		code += ".\nOnRow(" + call + ")"
	}
	return code + ".\nElement"
}

// bindMethods are the Element methods of the plain targets. An action goes through
// Do, and a list has said what it holds already.
var bindMethods = map[string]string{"text": "BindText", "label": "BindText", "enabled": "BindEnabled", "visible": "BindVisible", "open": "BindOpen", "items": "BindItems",
	"checked": "BindChecked", "error": "BindError", "src": "BindImage"}

// imageFits are the catalogue's fits as Go.
var imageFits = map[string]string{"cover": "fluidui.ImageCover", "contain": "fluidui.ImageContain", "fill": "fluidui.ImageFill", "none": "fluidui.ImageNone", "scale-down": "fluidui.ImageScaleDown"}

// image writes an image: its source, for the UI's loader to read off the UI thread, as
// the view's is, and the size a view gives a picture that changes.
func (e *ejector) image(n *Node, p Props) string {
	fields := []string{}
	if source := p.str("src"); source != "" {
		fields = append(fields, "Source: "+e.text(source))
	}
	fit := imageFits[p.str("fit")]
	if fit == "" {
		fit = "fluidui.ImageCover"
	}
	fields = append(fields, "Fit: "+fit)
	if p.flag("rounded") {
		fields = append(fields, "Radius: 8")
	}
	code := "fluidui.NewImage(fluidui.ImageProps{" + strings.Join(fields, ", ") + "}).ID(" + strconv.Quote(n.ID) + ")"
	bindings, _ := n.Bindings()
	_, bound := bindings["src"]
	if width := n.Style["width"]; strings.HasSuffix(width, "px") {
		code += fmt.Sprintf(".Width(fluidui.Px(%g))", cssPixels(width, 0))
	}
	if height := n.Style["height"]; strings.HasSuffix(height, "px") {
		code += fmt.Sprintf(".Height(fluidui.Px(%g))", cssPixels(height, 0))
	} else if bound || e.row != "" {
		code += ".Height(fluidui.Px(160))"
	}
	return e.pictures(n, p, code)
}

// pictures says once where a view's pictures came from, which Go has to say itself.
func (e *ejector) pictures(n *Node, p Props, code string) string {
	bindings, _ := n.Bindings()
	if _, bound := bindings["src"]; e.loaderSaid || p.str("src") == "" && !bound {
		return code
	}
	e.loaderSaid = true
	return e.todo(n, "loaded its picture from beside the view: a UI loads from the working directory unless given a loader, as with window.WithView(func(v *window.View) { v.UI.SetImageLoader(load) })", code)
}

// stat writes a stat as the column of texts it is, its value and change bound on their own.
func (e *ejector) stat(n *Node, p Props) string {
	bindings, _ := n.Bindings()
	part := func(name, code string) string {
		binding, bound := bindings[name]
		if !bound {
			return code
		}
		code += ".BindText(" + e.reference(binding.Source) + ")"
		if text := p.str(name); text != "" {
			code = e.todo(n, fmt.Sprintf("showed %q until %s had a value: set it from Go, or this starts empty", text, binding.Source), code)
		}
		return code
	}
	parts := []string{
		fmt.Sprintf("fluidui.Text(%s).ID(%q).Tone(fluidui.ToneMuted)", e.text(p.str("label")), n.ID+"-label"),
		part("value", fmt.Sprintf("fluidui.Text(%s).ID(%q).FontSize(32).Weight(600)", e.text(p.str("value")), n.ID+"-value")),
	}
	if _, bound := bindings["delta"]; bound || p.str("delta") != "" {
		parts = append(parts, part("delta", fmt.Sprintf("fluidui.Text(%s).ID(%q)", e.text(p.str("delta")), n.ID+"-delta")))
	}
	return "fluidui.Card(\n" + strings.Join(parts, ",\n") + ",\n).ID(" + strconv.Quote(n.ID) + ")"
}

// connectedDone marks a labelled control's connections as written: they went on the
// control inside its Field, and must not go on the Field too.
func (e *ejector) connectedDone(n *Node) {
	delete(n.Extra, "bindings")
	delete(n.Extra, "events")
}

// connected adds a node's bindings and events to its constructor.
func (e *ejector) connected(n *Node, code string) string {
	bindings, _ := n.Bindings()
	for _, target := range slices.Sorted(maps.Keys(bindings)) {
		switch method := bindMethods[target]; {
		case n.Type == "list" && (target == "rows" || target == "selected"):
		case n.Type == "stat" && (target == "value" || target == "delta"): // on its parts: see stat
		case n.Type == PagesType && target == "value": // fluidui.Pages takes it: see pages
		case method != "":
			code += "." + method + "(" + e.reference(bindings[target].Source) + ")"
			// A view shows its own text until the property has some, and Go shows the property.
			if text, ok := n.Props[target].(string); ok && text != "" && (target == "text" || target == "label" || target == "src") {
				code = e.todo(n, fmt.Sprintf("showed %q until %s had a value: set it from Go, or this starts empty", text, bindings[target].Source), code)
			}
		case target == "value" && e.types.Properties[bindings[target].Source] == KindNumber:
			code += ".BindNumber(" + e.reference(bindings[target].Source) + ")"
		case target == "value":
			code += ".BindValue(" + e.reference(bindings[target].Source) + ")"
		default:
			code = e.todo(n, "binds "+target+" to "+bindings[target].Source, code)
		}
	}
	events, _ := n.Events()
	for _, event := range slices.Sorted(maps.Keys(events)) {
		if n.Type == "list" && event == "click" {
			continue
		}
		code = e.event(n, event, events[event], code)
	}
	return e.motion(n, code)
}

func (e *ejector) event(n *Node, event, action, code string) string {
	if target, opens := OpenedView(action); opens {
		return e.todo(n, "opened the view "+target+": open a window from Go", code)
	}
	_, method, _ := strings.Cut(action, ".")
	call := e.receiver + "." + goName(method)
	var with map[string]string
	if raw, ok := n.Extra["with"]; ok {
		_ = json.Unmarshal(raw, &with)
	}
	switch {
	case e.types.Snapshots[action]:
		return code + ".DoWith(" + call + "())"
	case e.types.ActionArgs[action] != "" && e.row != "":
		return code + ".Do(func() error { return " + call + "(" + e.row + ") })"
	case with[event] != "":
		return code + ".DoWith(fluidui.With[" + e.types.ActionArgs[action] + "](" + e.reference(with[event]) + ", " + call + "))"
	}
	return code + ".Do(" + call + ")"
}
