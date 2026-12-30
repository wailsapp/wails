package constructor

import (
	"cmp"
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

// GoCode changes a project's handwritten Go. Only cmd/constructor can run the CLI,
// so it supplies this; nil hides everything that would write code. Names are
// model.member, and view is the path of the open view file.
type GoCode interface {
	// AddProperty takes a plain kind, or a struct as Note or []Note, which it writes
	// if there is none.
	AddProperty(view, name, kind string) error
	// AddAction adds func() error, or func(row T) error for a struct named by takes.
	AddAction(view, name, takes string) error
	// RemoveProperty and RemoveAction refuse what a person changed or anything uses.
	// A kind also refuses a property that is no longer of it.
	RemoveProperty(view, name, kind string) error
	RemoveAction(view, name string) error
	// Uses says what those two would meet for each member of the view's model,
	// leaving the view itself out, off the UI goroutine.
	Uses(view string) ([]MemberUse, error)
	ReadMethod(view, name string) (MethodCode, error)
	WriteMethod(view, name, source, hash string) (MethodCode, error)
	// ReadFile returns a whole Go file, even one that does not parse. target is a
	// .go file, or a model or model.member for the file declaring it.
	ReadFile(view, target string) (FileCode, error)
	// WriteFile replaces a whole Go file. Text that does not parse is written, and
	// Problem says so.
	WriteFile(view, target, source, hash string) (FileCode, error)
	Where(view, name string) (SourceLocation, error)
	// Open shows a file in the system's editor, and says whether that went to the
	// line: the system's own choice of editor cannot be told to.
	Open(location SourceLocation) (atLine bool, err error)
	// Check compiles the project, off the UI goroutine.
	Check(view string) error
}

// SourceLocation is a line of a file.
type SourceLocation struct {
	File string
	Line int
}

// MethodCode is an action's source and the file version it came from.
type MethodCode struct {
	SourceLocation
	Source, Hash string
}

// MemberUse is what removing one of a model's members would meet.
type MemberUse struct {
	Name     string `json:"name"`
	Property bool   `json:"property"`
	// Used means something in the project reaches it.
	Used bool `json:"used"`
	// Refusal is why the removal would be refused, if it would.
	Refusal string `json:"refusal"`
}

// FileCode is a whole file, as MethodCode is a method, and what is wrong with it.
type FileCode struct {
	MethodCode
	Problem string
}

const (
	quickPopover = "editor:quick"
	quickTitle   = "editor:quick:title"
	quickNote    = "editor:quick:note"
	quickCommand = "editor:quick:command"

	quickEvent      = "quick:event:"
	quickBinding    = "quick:binding:"
	quickCode       = "quick:code:"
	quickDefinition = "quick:definition:"
	quickFile       = "quick:file"
	quickPause      = "quick:pause:"
	quickRowField   = "quick:rowfield"

	quickNew    = "new"
	quickNewOf  = "newof:"
	quickClear  = "clear"
	quickName   = "name:"
	quickRecord = "Items" // what rows are called until a person says otherwise

	// newChoice is the Inspector's "New…" entry. Like noChoice it cannot collide
	// with a manifest name.
	newChoice = "(new)"

	quickWidth    = 320
	quickRowLimit = 6
	quickRow      = 32
	quickHeader   = 54
)

// quickBind is one open popover: what it will map, and to what.
type quickBind struct {
	view      string
	nodeID    string
	event     bool
	target    string // a property, or an event
	kind      string // the property's kind
	takes     string // the struct a new action is given, or a row is made of
	rowField  bool   // choosing a field of the row, not a name in the manifest
	twoWay    bool
	title     string
	current   string
	suggested string
	query     string
	note      string // why the last attempt failed
	from      fluidui.Rect
}

func (e *Editor) goCode() bool {
	return e.Code != nil && viewdoc.IsViewFile(e.Path) && e.stage != stageComponent // a component takes values, and has no model
}

// SetCode connects the editor to the project's Go.
func (e *Editor) SetCode(code GoCode) {
	e.Code = code
	e.toolbarDirty = true
	e.refresh()
}

// modelName is the model paired with the open view.
func (e *Editor) modelName() string {
	return strings.TrimSuffix(filepath.Base(e.Path), viewdoc.ViewFileSuffix)
}

func (e *Editor) shortName(name string) string {
	return strings.TrimPrefix(name, e.modelName()+".")
}

// quickOptions puts what a control can do at the top of its menu, so wiring it up
// never goes by way of the Inspector.
func (e *Editor) quickOptions(id string) []fluidui.SelectOption {
	node := e.Document.Node(id)
	if node == nil || e.manifest == nil && !e.goCode() {
		return nil
	}
	locked := e.Document.IsLocked(id)
	bindings, _ := node.Bindings()
	events, _ := node.Events()
	var actions, content, state, code []fluidui.SelectOption
	var edits, definitions []string
	var pauses []fluidui.SelectOption
	seen := map[string]bool{}
	for _, event := range viewdoc.EventTargetsFor(node.Type) {
		if seen[event.Name] {
			continue
		}
		seen[event.Name] = true
		action := events[event.Name]
		actions = append(actions, fluidui.SelectOption{Value: quickEvent + event.Name, Label: "On " + event.Name + "…", Shortcut: e.shortName(action), Disabled: locked})
		if _, opens := viewdoc.OpenedView(action); action != "" && !opens && !slices.Contains(edits, action) {
			edits = append(edits, action)
		}
		if _, opens := viewdoc.OpenedView(action); action != "" && !opens && e.OnDebug != nil {
			pauses = append(pauses, fluidui.SelectOption{Value: quickPause + action, Label: "Pause when " + event.Name + " fires", Shortcut: e.shortName(action)})
		}
	}
	clear(seen)
	list := e.rowList(id)
	if prop := rowFieldProp(node.Type); list != nil && prop != "" {
		_, fields := e.rowFields(list)
		content = append(content, fluidui.SelectOption{Value: quickRowField, Label: "Show a row field…", Shortcut: shownRowField(node, prop), Disabled: locked || len(fields) == 0})
	}
	for _, target := range e.inspectorTargets(node) {
		if seen[target.Name] || !e.offersStructs(node, target, bindings) {
			continue
		}
		seen[target.Name] = true
		source := bindings[target.Name].Source
		entry := fluidui.SelectOption{Value: quickBinding + target.Name, Label: bindLabel(node.Type, target.Name), Shortcut: e.shortName(source), Disabled: locked || target.Name == "selected" && bindings["rows"].Source == ""}
		if target.Name == "enabled" || target.Name == "visible" {
			state = append(state, entry)
		} else {
			content = append(content, entry)
		}
		if source != "" && !slices.Contains(definitions, source) {
			definitions = append(definitions, source)
		}
	}
	// What a person chooses among comes before the choice, whatever the table's order.
	// A list is already in order, its records first.
	if node.Type != "list" {
		slices.SortStableFunc(content, func(a, b fluidui.SelectOption) int {
			return cmp.Compare(boolRank(b.Value == quickBinding+"items"), boolRank(a.Value == quickBinding+"items"))
		})
	}
	if e.goCode() {
		if len(actions) > 0 {
			code = append(code, e.codeRow("Edit code", quickCode, edits))
		}
		if len(content)+len(state) > 0 {
			code = append(code, e.codeRow("Go to definition", quickDefinition, definitions))
		}
		code = append(code, fluidui.SelectOption{Value: quickFile, Label: "Edit file", Shortcut: e.modelName() + ".go"})
	}
	var options []fluidui.SelectOption
	for _, group := range [][]fluidui.SelectOption{actions, content, state, code, pauses} {
		if len(group) > 0 {
			options = append(append(options, group...), fluidui.SelectOption{Kind: fluidui.MenuSeparator})
		}
	}
	return options
}

// codeRow is one row whatever it leads to, greyed for nothing and a submenu for
// several, so that wiring a control up does not move the rows of its menu. A menu
// opened near the foot of the window grows upwards, which would move the ones above.
func (e *Editor) codeRow(label, prefix string, names []string) fluidui.SelectOption {
	switch len(names) {
	case 0:
		return fluidui.SelectOption{Value: prefix, Label: label, Disabled: true}
	case 1:
		return fluidui.SelectOption{Value: prefix + names[0], Label: label, Shortcut: e.shortName(names[0])}
	}
	row := fluidui.SelectOption{Value: prefix, Label: label}
	for _, name := range names {
		row.Children = append(row.Children, fluidui.SelectOption{Value: prefix + name, Label: e.shortName(name)})
	}
	return row
}

// offersStructs says which of a list's two forms to offer. Rows are offered even in
// a project with no struct yet, because Bind rows is how it gets one: hiding them
// until the code has one is what leaves a person on a list of text. A list of rows has
// no text form to offer, as the two do not mix.
func (e *Editor) offersStructs(node *viewdoc.Node, target viewdoc.BindingTarget, bindings map[string]viewdoc.Binding) bool {
	if node.Type == "list" && bindings["rows"].Source != "" && (target.Name == "items" || target.Name == "value") {
		return false
	}
	if target.Kind != viewdoc.KindRows && target.Kind != viewdoc.KindRow {
		return true
	}
	return e.goCode() || e.manifest != nil && len(e.manifest.propertiesOf(target.Kind)) > 0
}

// bindLabel names a binding, and tells apart the two on a list of choices: they
// differ by a word, and one is a list of things while the other is one of them.
func bindLabel(nodeType, target string) string {
	rows, choice := "the choices", "the chosen one"
	if nodeType == "list" {
		rows, choice = "plain text", "the chosen text"
		switch target {
		case "rows":
			return "Bind rows (records)…"
		case "selected":
			return "Bind selected (the chosen record)…"
		}
	}
	switch {
	case target == "src":
		return "Bind src (the picture)…"
	case target == "delta":
		return "Bind delta (the change)…"
	case !slices.Contains([]string{"list", "select", "dropdown", "combobox", "command"}, nodeType):
	case target == "items":
		return "Bind items (" + rows + ")…"
	case target == "value":
		return "Bind value (" + choice + ")…"
	}
	return "Bind " + target + "…"
}

// quickAction runs a menu item from quickOptions.
func (e *Editor) quickAction(id, action string) {
	bounds, found := e.UI.Bounds("design-hit:" + id)
	if !found || bounds == (fluidui.Rect{}) {
		bounds, _ = e.layerBounds(id)
	}
	switch {
	case strings.HasPrefix(action, quickEvent):
		e.requestQuick(id, strings.TrimPrefix(action, quickEvent), true, bounds)
	case strings.HasPrefix(action, quickBinding):
		e.requestQuick(id, strings.TrimPrefix(action, quickBinding), false, bounds)
	case action == quickRowField:
		e.requestRowField(id, bounds)
	case strings.HasPrefix(action, quickCode):
		e.openCode(strings.TrimPrefix(action, quickCode))
	case strings.HasPrefix(action, quickDefinition):
		e.goToDefinition(strings.TrimPrefix(action, quickDefinition))
	case action == quickFile:
		e.editWholeFile(0)
	case strings.HasPrefix(action, quickPause):
		e.debug.pauseOnAction(strings.TrimPrefix(action, quickPause))
	case action == quickComponent:
		e.wizard.showMakeComponent(id)
	}
}

func (e *Editor) goToDefinition(name string) {
	if !e.goCode() {
		return
	}
	location, err := e.Code.Where(e.Path, name)
	if err != nil {
		e.Status = err.Error()
		return
	}
	e.code.openInEditor(location)
}

// requestQuick waits for Tick, because the menu that chose it has yet to give
// focus back, and that would dismiss a popover opened now.
func (e *Editor) requestQuick(id, target string, event bool, from fluidui.Rect) {
	node := e.Document.Node(id)
	if node == nil {
		return
	}
	q := &quickBind{view: e.Path, nodeID: id, event: event, target: target, from: from}
	if event {
		q.title = "On " + target
		actions, _ := node.Events()
		q.current = actions[target]
		if list := e.rowList(id); list != nil {
			q.takes, _ = e.rowFields(list)
		} else if node.Type == "list" && target == "click" {
			q.takes, _ = e.rowFields(node)
		}
	} else {
		q.title = "Bind " + target
		i := slices.IndexFunc(viewdoc.BindingTargetsFor(node.Type), func(t viewdoc.BindingTarget) bool { return t.Name == target })
		if i < 0 {
			return
		}
		binding := viewdoc.BindingTargetsFor(node.Type)[i]
		bindings, _ := node.Bindings()
		q.kind, q.twoWay, q.current = binding.Kind, binding.TwoWay, bindings[target].Source
		if target == "selected" {
			q.takes, _ = e.rowFields(node)
		}
	}
	e.code.pending = q
}

// requestRowField opens the popover on the fields of a control's row.
func (e *Editor) requestRowField(id string, from fluidui.Rect) {
	node := e.Document.Node(id)
	if node == nil {
		return
	}
	e.code.pending = &quickBind{view: e.Path, nodeID: id, rowField: true, target: rowFieldProp(node.Type), title: "Row field", current: shownRowField(node, rowFieldProp(node.Type)), from: from}
}

// requestQuickFrom opens the same popover from an Inspector dropdown.
func (e *Editor) requestQuickFrom(widget, id, target string, event bool) {
	bounds, _ := e.UI.Bounds(widget)
	e.requestQuick(id, target, event, bounds)
}

// offerNew adds the Inspector's way into the popover.
func (e *Editor) offerNew(options []fluidui.SelectOption) []fluidui.SelectOption {
	if !e.goCode() {
		return options
	}
	return append([]fluidui.SelectOption{{Value: newChoice, Label: "New…"}}, options...)
}

// quickNames lists what can be chosen, the open view's own names first.
func (e *Editor) quickNames(q *quickBind) []string {
	if e.manifest == nil {
		return nil
	}
	if q.rowField {
		var names []string
		for _, field := range e.quickFields(q) {
			names = append(names, field.Name)
		}
		return names
	}
	names := e.actionsFor(q.nodeID)
	if !q.event {
		names = e.propertiesFor(q.nodeID, viewdoc.BindingTarget{Name: q.target, Kind: q.kind})
	}
	if q.event && q.target == "click" {
		names = append(names, e.viewActions()...)
	}
	own := e.modelName() + "."
	slices.SortStableFunc(names, func(a, b string) int {
		return cmp.Compare(boolRank(strings.HasPrefix(b, own)), boolRank(strings.HasPrefix(a, own)))
	})
	return names
}

// quickFields lists the fields of the row a control is in.
func (e *Editor) quickFields(q *quickBind) []ViewField {
	_, fields := e.rowFields(e.rowList(q.nodeID))
	return fields
}

// actionsFor lists the actions a node can run: one that takes a struct needs a list
// of those to give it one.
func (e *Editor) actionsFor(nodeID string) []string {
	if e.manifest == nil {
		return nil
	}
	node := e.Document.Node(nodeID)
	list := e.rowList(nodeID)
	if list == nil && node != nil && node.Type == "list" {
		list = node
	}
	takes, _ := e.rowFields(list)
	return slices.DeleteFunc(slices.Clone(e.manifest.Actions), func(name string) bool {
		wanted := e.manifest.ActionArgs[name]
		return wanted != "" && wanted != takes
	})
}

// viewActions lists what shows the other views beside this one.
func (e *Editor) viewActions() []string {
	var actions []string
	for _, path := range e.otherViews() {
		actions = append(actions, viewdoc.OpenViewAction(strings.TrimSuffix(filepath.Base(path), viewdoc.ViewFileSuffix)))
	}
	return actions
}

// viewNames lists the views a control can show, including the open one.
func (e *Editor) viewNames() []string {
	names := []string{e.modelName()}
	for _, action := range e.viewActions() {
		view, _ := viewdoc.OpenedView(action)
		names = append(names, view)
	}
	return names
}

func boolRank(value bool) int {
	if value {
		return 1
	}
	return 0
}

// nameState says what the model already does with a name.
func (e *Editor) nameState(q *quickBind, name string) (compatible, taken bool) {
	if e.manifest == nil {
		return false, false
	}
	ref := e.modelName() + "." + lowerFirst(name)
	property, isProperty := e.manifest.property(ref)
	isAction := slices.Contains(e.manifest.Actions, ref)
	if q.event {
		return isAction, isProperty
	}
	fits := viewdoc.KindFits(q.kind, property.Type) && (q.target != "selected" || property.Type == q.takes)
	return isProperty && fits, isAction || isProperty && !fits
}

func lowerFirst(name string) string {
	if name == "" {
		return ""
	}
	runes := []rune(name)
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}

// suggestedName proposes a Go name from what the control says. A name that means
// something else is numbered, and one that fits is offered as it is.
func (e *Editor) suggestedName(q *quickBind) string {
	node := e.Document.Node(q.nodeID)
	if node == nil {
		return ""
	}
	base := goName(nodeLabel(node))
	if base == "" {
		base = goName(node.Type)
	}
	switch q.target {
	case "rows":
		if base == "List" {
			base = quickRecord
		}
	case "selected":
		base = "Selected"
	case "load":
		base = "Load" // what happens, whatever the page is called
	case "value", "checked", "text", "items", "open", "click", "submit":
	case "change":
		base += "Changed"
	default:
		base += goName(q.target)
	}
	name := base
	for i := 2; ; i++ {
		if _, taken := e.nameState(q, name); !taken {
			return name
		}
		name = fmt.Sprint(base, i)
	}
}

// nodeLabel is what a person sees a control as.
func nodeLabel(node *viewdoc.Node) string {
	for _, key := range []string{"label", "text", "title", "placeholder"} {
		if text, ok := node.Props[key].(string); ok && strings.TrimSpace(text) != "" {
			return text
		}
	}
	return cmp.Or(node.Name, node.Type)
}

// goName turns text into an exported Go name: "Display name" becomes DisplayName.
// Text with no letter to start on gives "".
func goName(text string) string {
	var b strings.Builder
	upper := true
	for _, r := range text {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			upper = true
			continue
		}
		if b.Len() == 0 && !unicode.IsLetter(r) {
			continue
		}
		if upper {
			r = unicode.ToUpper(r)
		}
		b.WriteRune(r)
		upper = false
	}
	if name := b.String(); token.IsExported(name) {
		return name
	}
	return ""
}

// proposed is the name New would use: what was typed, or the suggestion.
func (q *quickBind) proposed() string {
	if strings.TrimSpace(q.query) != "" {
		return goName(q.query)
	}
	return q.suggested
}

// quickItems is the popover's list. New comes first, so Enter takes the suggestion;
// a name that already fits becomes the offer instead of a second one.
func (e *Editor) quickItems(q *quickBind) []fluidui.CommandItem {
	var items []fluidui.CommandItem
	if e.goCode() && !q.rowField {
		name := q.proposed()
		compatible, taken := e.nameState(q, name)
		create := fluidui.CommandItem{ID: quickNew, Text: "New…", Value: "\x00new", Shortcut: name}
		switch {
		case name == "":
			create.Disabled, create.Shortcut = true, "Type a name"
		case compatible:
			create.Text, create.Shortcut = "Use existing", e.modelName()+"."+lowerFirst(name)
		case taken:
			create.Disabled, create.Shortcut = true, name+" is in use"
		case q.target == "rows" && !q.event:
			create.Shortcut = name + " of []" + singular(name)
		case q.target == "selected" && !q.event:
			create.Shortcut = name + " of " + q.takes
		}
		items = append(items, create)
		if q.target == "rows" && !q.event && e.manifest != nil {
			for _, record := range e.manifest.Structs {
				if record.Name == singular(name) {
					continue
				}
				items = append(items, fluidui.CommandItem{ID: quickNewOf + record.Name, Text: "New rows of " + record.Name, Value: "\x00new" + record.Name, Shortcut: plural(record.Name)})
			}
		}
	}
	if q.current != "" && !q.rowField {
		items = append(items, fluidui.CommandItem{ID: quickClear, Text: "Clear", Value: "\x00clear", Shortcut: e.shortName(q.current)})
	}
	names := e.quickNames(q)
	if q.current != "" && !slices.Contains(names, q.current) {
		names = append(names, q.current)
	}
	for _, name := range names {
		item := fluidui.CommandItem{ID: quickName + name, Text: name}
		if q.rowField {
			if i := slices.IndexFunc(e.quickFields(q), func(f ViewField) bool { return f.Name == name }); i >= 0 {
				item.Text = rowReference(name)
				item.Shortcut = e.quickFields(q)[i].Type
			}
		}
		if name == q.current {
			item.Shortcut = "current"
		}
		items = append(items, item)
	}
	return items
}

// quickFilter always keeps New in view, and Clear below the matches.
func quickFilter(value, search string, _ []string) float64 {
	switch {
	case value == "\x00new":
		return 3
	case strings.HasPrefix(value, "\x00new"):
		return 2
	case value == "\x00clear":
		return .5
	}
	if strings.Contains(strings.ToLower(value), strings.ToLower(strings.TrimSpace(search))) {
		return 1
	}
	return 0
}

func (e *Editor) quickNoteText(q *quickBind) string {
	if q.note != "" {
		return q.note
	}
	if q.current != "" {
		return "Now " + q.current
	}
	if q.rowField {
		return "What this control shows in each row."
	}
	if node := e.Document.Node(q.nodeID); node != nil && node.Type == "list" && !q.event {
		switch q.target {
		case "items", "value":
			return "Same text, same row. Records need Bind rows."
		case "rows":
			return "Enter creates it, with an ID for each row."
		}
	}
	if e.goCode() {
		return "Enter creates it. Type to rename or filter."
	}
	return "Choose a name from the manifest."
}

func (e *Editor) openQuick(q *quickBind) error {
	if e.widgets[quickPopover] != nil {
		if err := e.UI.Remove(quickPopover); err != nil {
			return err
		}
		delete(e.widgets, quickPopover)
	}
	q.suggested = e.suggestedName(q)
	e.code.quick = q
	items := e.quickItems(q)
	height := quickHeader + 36 + float64(min(len(items), quickRowLimit))*quickRow + 8
	if err := e.add(&fluidui.Widget{ID: quickPopover, Kind: fluidui.PopoverKind, Bounds: e.quickBounds(q.from, height)}); err != nil {
		return err
	}
	widgets := []*fluidui.Widget{
		{ID: quickTitle, Parent: quickPopover, Kind: fluidui.TextKind, Text: q.title, Size: 13, Weight: 600, Bounds: fluidui.Rect{X: 12, Y: 10, W: quickWidth - 24, H: 20}},
		{ID: quickNote, Parent: quickPopover, Kind: fluidui.TextKind, Text: e.quickNoteText(q), Size: 11, Bounds: fluidui.Rect{X: 12, Y: 30, W: quickWidth - 24, H: 18}},
		{ID: quickCommand, Parent: quickPopover, Kind: fluidui.CommandKind, Bounds: fluidui.Rect{X: 1, Y: quickHeader, W: quickWidth - 2, H: height - quickHeader - 4}, Command: &fluidui.CommandOptions{Items: items, Placeholder: "Filter, or name a new one", EmptyText: "Nothing matches", Filter: quickFilter, DisableVimBindings: true}, OnEvent: e.quickEvent},
	}
	for _, w := range widgets {
		if err := e.add(w); err != nil {
			return err
		}
	}
	return e.UI.OpenOverlay(quickPopover)
}

// quickBounds hangs the popover under what it belongs to, and above it when that
// would leave the window.
func (e *Editor) quickBounds(from fluidui.Rect, height float64) fluidui.Rect {
	viewport := e.UI.Viewport
	x := min(from.X, viewport.X+viewport.W-quickWidth-8)
	y := from.Y + from.H + 4
	if y+height > viewport.Y+viewport.H-8 {
		y = max(viewport.Y+8, from.Y-height-4)
	}
	return fluidui.Rect{X: max(viewport.X+8, x), Y: y, W: quickWidth, H: height}
}

func (e *Editor) quickEvent(ev fluidui.Event) {
	q := e.code.quick
	if q == nil {
		return
	}
	switch value := ev.Value.(type) {
	case fluidui.CommandState:
		if value.Query != q.query {
			q.query, q.note = value.Query, ""
			e.widgets[quickNote].Text = e.quickNoteText(q)
			e.report(e.UI.SetCommandItems(quickCommand, e.quickItems(q)))
		}
	case fluidui.CommandSelection:
		if ev.Type == fluidui.Commit {
			e.quickCommit(q, value.ID)
		}
	}
}

func (e *Editor) quickCommit(q *quickBind, id string) {
	switch {
	case q.rowField && id == quickClear:
	case q.rowField:
		e.setRowField(q.nodeID, strings.TrimPrefix(id, quickName))
	case id == quickClear:
		e.quickApply(q, "")
	case id == quickNew:
		if !e.quickCreate(q, "") {
			return
		}
	case strings.HasPrefix(id, quickNewOf):
		if !e.quickCreate(q, strings.TrimPrefix(id, quickNewOf)) {
			return
		}
	default:
		e.quickApply(q, strings.TrimPrefix(id, quickName))
	}
	e.code.quick = nil
	e.report(e.UI.CloseOverlay(quickPopover))
	if e.code.written != "" {
		e.Status, e.code.written = e.code.written, ""
	}
}

func (e *Editor) quickApply(q *quickBind, name string) {
	var err error
	if q.event {
		err = e.Document.SetEvent(q.nodeID, q.target, name)
	} else {
		mode := viewdoc.BindingOneWay
		if q.twoWay {
			mode = viewdoc.BindingTwoWay
		}
		err = e.applyBinding(q.nodeID, q.target, name, mode)
	}
	e.report(err)
	e.refresh()
}

// quickCreate writes the Go, then maps the control to it as one undoable edit. The
// write starts a rebuild, so the view is saved with it: a rebuilt application
// reading the old file would not have the control connected.
func (e *Editor) quickCreate(q *quickBind, record string) bool {
	name, node := q.proposed(), e.Document.Node(q.nodeID)
	if node == nil {
		return true // the control went while the popover was open
	}
	if record != "" && strings.TrimSpace(q.query) == "" {
		name = plural(record)
	}
	if compatible, _ := e.nameState(q, name); compatible && record == "" {
		e.quickApply(q, e.modelName()+"."+lowerFirst(name))
		return true
	}
	kind := q.kind
	var takes string
	switch {
	case q.event:
		takes = q.takes
	case q.target == "rows":
		kind = "[]" + cmp.Or(record, singular(name))
	case q.target == "selected":
		kind = q.takes
	}
	gesture := &codeGesture{view: e.Path, ref: e.modelName() + "." + name, kind: kind, takes: takes}
	if err := e.addGesture(gesture); err != nil {
		q.note = err.Error()
		if note := e.widgets[quickNote]; note != nil { // the tutorial does this with no popover
			note.Text = q.note
		}
		e.Status = q.note
		return false
	}
	ref := gesture.ref
	e.LoadViewManifest(filepath.Dir(e.Path))
	steps := len(e.Document.undo)
	e.quickApply(q, e.modelName()+"."+lowerFirst(name))
	if len(e.Document.undo) > steps {
		e.Document.tagLastEdit(gesture)
	}
	e.syncCodePanel()
	e.code.written = "Added " + ref + " and connected it"
	if err := e.SaveProject(e.Path); errors.Is(err, errFileChanged) {
		e.code.written = "Added " + ref + "; the view changed on disk, so it is not saved yet"
		e.askAboutFileChange()
	} else if err != nil {
		e.code.written = "Added " + ref + ", but the view was not saved: " + err.Error()
	}
	return true
}
