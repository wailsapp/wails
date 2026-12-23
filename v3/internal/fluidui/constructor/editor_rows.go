package constructor

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A list of records is a slice of structs, each row a copy of the list's child. It
// is what a list should be whenever two rows could say the same thing, because a row
// is then told apart by its key and not by its text. The Go comes first, so this file
// keeps a person on that route from the menu to the row key.

// rowStruct is the struct a kind names: Note, for []Note.
func rowStruct(kind string) string { return strings.TrimPrefix(kind, "[]") }

// fieldsOf finds what a struct holds, from any property of it or the manifest's list
// of structs nothing holds yet.
func (m *ViewManifest) fieldsOf(name string) []ViewField {
	if m == nil {
		return nil
	}
	if i := slices.IndexFunc(m.Structs, func(s ViewStruct) bool { return s.Name == name }); i >= 0 {
		return m.Structs[i].Fields
	}
	for _, property := range m.Properties {
		if rowStruct(property.Type) == name && len(property.Fields) > 0 {
			return property.Fields
		}
	}
	return nil
}

// rowKeyField chooses what identifies a row: id, then uuid or guid, then the struct's
// own ID such as noteID, then any field ending in ID, then key or slug. A field that
// only looks like text is never chosen, however unique it may be today: that is how
// two notes called the same thing come to be one row. So no such field gives "".
func rowKeyField(structName string, fields []ViewField) string {
	has := func(accept func(field ViewField) bool) string {
		for _, field := range fields {
			if accept(field) {
				return field.Name
			}
		}
		return ""
	}
	lower := func(field ViewField) string { return strings.ToLower(field.Name) }
	for _, accept := range []func(ViewField) bool{
		func(f ViewField) bool { return lower(f) == "id" },
		func(f ViewField) bool { return lower(f) == "uuid" || lower(f) == "guid" },
		func(f ViewField) bool { return lower(f) == strings.ToLower(structName)+"id" },
		func(f ViewField) bool {
			return strings.HasSuffix(f.Name, "ID") || strings.HasSuffix(f.Name, "Id") || strings.HasSuffix(f.Name, "_id")
		},
		func(f ViewField) bool { return lower(f) == "key" || lower(f) == "slug" },
	} {
		if name := has(accept); name != "" {
			return name
		}
	}
	return ""
}

// rowLabelField chooses what a new row shows.
func rowLabelField(fields []ViewField, key string) string {
	for _, want := range []string{"title", "name", "label", "subject"} {
		if i := slices.IndexFunc(fields, func(f ViewField) bool { return strings.EqualFold(f.Name, want) }); i >= 0 {
			return fields[i].Name
		}
	}
	if i := slices.IndexFunc(fields, func(f ViewField) bool { return f.Type == viewdoc.KindString && f.Name != key }); i >= 0 {
		return fields[i].Name
	}
	if len(fields) > 0 {
		return fields[0].Name
	}
	return ""
}

// singular turns a property's name into the name of what it holds.
func singular(name string) string {
	switch {
	case strings.HasSuffix(name, "ies") && len(name) > 3:
		return name[:len(name)-3] + "y"
	case strings.HasSuffix(name, "xes"), strings.HasSuffix(name, "ches"), strings.HasSuffix(name, "shes"), strings.HasSuffix(name, "sses"):
		return name[:len(name)-2]
	case strings.HasSuffix(name, "s") && !strings.HasSuffix(name, "ss") && len(name) > 1:
		return name[:len(name)-1]
	}
	return name + "Row"
}

// plural turns a struct's name into a name for rows of it.
func plural(name string) string {
	switch {
	case strings.HasSuffix(name, "y") && !strings.ContainsAny(name[len(name)-2:len(name)-1], "aeiou"):
		return name[:len(name)-1] + "ies"
	case strings.HasSuffix(name, "x"), strings.HasSuffix(name, "ch"), strings.HasSuffix(name, "sh"), strings.HasSuffix(name, "ss"):
		return name + "es"
	}
	return name + "s"
}

// setEntry rewrites one entry of a map stored in Node.Extra: see setNodeEntry.
func setEntry(n *viewdoc.Node, field, name string, value any) error {
	entries := map[string]json.RawMessage{}
	if raw, ok := n.Extra[field]; ok {
		if err := json.Unmarshal(raw, &entries); err != nil {
			return fmt.Errorf("%s cannot be edited: %w", field, err)
		}
	}
	if entries == nil { // the field was null
		entries = map[string]json.RawMessage{}
	}
	if value == nil {
		delete(entries, name)
	} else {
		data, err := json.Marshal(value)
		if err != nil {
			return err
		}
		entries[name] = data
		if n.Type == "list" && slices.Contains(rowPickEntries, name) {
			if n.Props == nil {
				n.Props = map[string]any{}
			}
			n.Props["selectable"] = true
		}
	}
	if len(entries) == 0 {
		delete(n.Extra, field)
		return nil
	}
	data, err := json.Marshal(entries)
	if err != nil {
		return err
	}
	if n.Extra == nil {
		n.Extra = map[string]json.RawMessage{}
	}
	n.Extra[field] = data
	return nil
}

// canHold says whether a node can take a child of a type. A list only ever takes its
// row, and needs rows for that: a second child would never be drawn, and a first child
// on a list of text would quietly replace what it shows. A component clicked in the
// Library with a list selected therefore lands beside the list.
func canHold(parent *viewdoc.Node, childType string) bool {
	if !viewdoc.CanContain(parent.Type, childType) {
		return false
	}
	if parent.Type != "list" {
		return true
	}
	bindings, _ := parent.Bindings()
	return bindings["rows"].Source != "" && len(parent.Children) == 0
}

// BindRows connects a list to rows of a struct as one undoable edit, so that nothing
// is left half way: the key, a row to repeat if it has none, and the end of the text
// form it replaces. An empty key or field leaves that for the person to choose.
func (d *Document) BindRows(id, source, key, field string) error {
	return d.edit("Bind rows", func(next *Document) error {
		n, _ := next.activeNode(id)
		switch {
		case n == nil:
			return fmt.Errorf("component %q does not exist", id)
		case n.Type != "list":
			return fmt.Errorf("a %s has no rows", n.Type)
		case d.IsLocked(id):
			return fmt.Errorf("component %q is locked", id)
		}
		if err := setEntry(n, "bindings", "rows", viewdoc.Binding{Source: source, Mode: viewdoc.BindingOneWay}); err != nil {
			return err
		}
		for _, replaced := range []string{"items", "value"} {
			if err := setEntry(n, "bindings", replaced, nil); err != nil {
				return err
			}
		}
		if n.Props == nil {
			n.Props = map[string]any{}
		}
		n.Props["rowKey"] = key
		if len(n.Children) > 0 {
			return nil
		}
		row, err := viewdoc.NewNode("row", next.nextID("row"))
		if err != nil {
			return err
		}
		next.assignFreshIDsAndNames(row)
		n.Children = append(n.Children, row)
		text, err := viewdoc.NewNode("text", next.nextID("text"))
		if err != nil {
			return err
		}
		next.assignFreshIDsAndNames(text)
		if text.Props == nil {
			text.Props = map[string]any{}
		}
		text.Props["text"] = "Row"
		if field != "" {
			text.Props["text"] = rowReference(field)
		}
		row.Children = append(row.Children, text)
		return nil
	})
}

// BindSelected keeps a list's chosen row in a property. A selected row needs a key,
// so it brings one if the list has none.
func (d *Document) BindSelected(id, source, key string) error {
	return d.edit("Bind selected", func(next *Document) error {
		n, _ := next.activeNode(id)
		if n == nil {
			return fmt.Errorf("component %q does not exist", id)
		}
		if d.IsLocked(id) {
			return fmt.Errorf("component %q is locked", id)
		}
		if err := setEntry(n, "bindings", "selected", viewdoc.Binding{Source: source, Mode: viewdoc.BindingTwoWay}); err != nil {
			return err
		}
		if n.Props == nil {
			n.Props = map[string]any{}
		}
		if current, _ := n.Props["rowKey"].(string); current == "" && key != "" {
			n.Props["rowKey"] = key
		}
		return nil
	})
}

func rowReference(field string) string { return "{row." + field + "}" }

// rowFieldProps are the properties that say what a control shows, in the order to
// try them. An image's or avatar's is its picture, which a field names as a path.
var rowFieldProps = []string{"text", "label", "title", "value", "description", "placeholder", "src"}

// rowFieldProp names the property of a component that a row's field should fill.
func rowFieldProp(typeName string) string {
	spec, ok := viewdoc.Component(typeName)
	if !ok {
		return ""
	}
	for _, key := range rowFieldProps {
		if slices.ContainsFunc(spec.Props, func(p viewdoc.PropertySpec) bool {
			return p.Key == key && (p.Type == "string" || p.Type == "text" || p.Type == "url")
		}) {
			return key
		}
	}
	return ""
}

// rowList is the list whose row template holds a node, if any does.
func (e *Editor) rowList(id string) *viewdoc.Node {
	for parent := e.Document.Parent(id); parent != nil; parent = e.Document.Parent(parent.ID) {
		if parent.Type == "list" {
			return parent
		}
	}
	return nil
}

// rowFields lists the fields of the rows a list is bound to, with the struct's name.
func (e *Editor) rowFields(list *viewdoc.Node) (string, []ViewField) {
	if list == nil || e.manifest == nil {
		return "", nil
	}
	bindings, _ := list.Bindings()
	property, found := e.manifest.property(bindings["rows"].Source)
	if !found {
		return "", nil
	}
	name := rowStruct(property.Type)
	if len(property.Fields) > 0 {
		return name, property.Fields
	}
	return name, e.manifest.fieldsOf(name)
}

// shownRowField is the field a property shows, when that is all it shows. A style
// value is named "style." and its name, as a binding of one is.
func shownRowField(node *viewdoc.Node, prop string) string {
	text, _ := node.Props[prop].(string)
	if key, style := strings.CutPrefix(prop, viewdoc.StyleBindingPrefix); style {
		text = node.Style[key]
	}
	if name, ok := strings.CutPrefix(text, "{row."); ok {
		if field, closed := strings.CutSuffix(name, "}"); closed && !strings.Contains(field, "}") {
			return field
		}
	}
	return ""
}

// setRowField makes a control show a field of its row.
func (e *Editor) setRowField(id, field string) {
	node := e.Document.Node(id)
	if node == nil {
		return
	}
	prop := rowFieldProp(node.Type)
	if prop == "" {
		return
	}
	e.report(e.Document.Update(id, "Show "+field, func(n *viewdoc.Node) {
		if n.Props == nil {
			n.Props = map[string]any{}
		}
		n.Props[prop] = rowReference(field)
	}))
	e.refresh()
	e.inspectorDirty = true
}

// rowLookTargets are what a row can choose of how a component in it looks: any
// property of choices, as a badge's variant, and the style values a binding can set.
func rowLookTargets(nodeType string) []string {
	spec, ok := viewdoc.Component(nodeType)
	if !ok || nodeType == "go-element" {
		return nil
	}
	var targets []string
	for _, field := range viewdoc.RuntimeProps(spec) {
		if field.Type == "select" {
			targets = append(targets, field.Key)
		}
	}
	for _, key := range viewdoc.BoundStyles() {
		targets = append(targets, viewdoc.StyleBindingPrefix+key)
	}
	return targets
}

// setRowLook makes a property or style value of a control in a row come from a field
// of the row, or with no field, takes it out so the default shows.
func (e *Editor) setRowLook(id, target, field string) {
	title := "Use " + field + " for " + lookLabel(target)
	if field == "" {
		title = "Stop using a row field for " + lookLabel(target)
	}
	e.report(e.Document.Update(id, title, func(n *viewdoc.Node) {
		if key, style := strings.CutPrefix(target, viewdoc.StyleBindingPrefix); style {
			if n.Style == nil {
				n.Style = map[string]string{}
			}
			if field == "" {
				delete(n.Style, key)
			} else {
				n.Style[key] = rowReference(field)
			}
			return
		}
		if n.Props == nil {
			n.Props = map[string]any{}
		}
		if field == "" {
			delete(n.Props, target)
		} else {
			n.Props[target] = rowReference(field)
		}
	}))
	e.rowLook.node, e.rowLook.target = "", ""
	e.refresh()
	e.inspectorDirty = true
}

// addRowLook offers the fields of a row for how a control in it looks: a badge's
// variant chosen by its status, or a colour. Each that comes from a field has a choice
// of its own, and one more choice starts another.
func (e *Editor) addRowLook(defs *[]*fluidui.Widget, parent string, node *viewdoc.Node, fields []ViewField, disabled bool, width float64, y *float64) {
	targets := rowLookTargets(node.Type)
	if len(targets) == 0 || len(fields) == 0 {
		return
	}
	id := node.ID
	var open []fluidui.SelectOption
	for _, target := range targets {
		current := shownRowField(node, target)
		if current == "" && !(e.rowLook.node == id && e.rowLook.target == target) {
			open = append(open, fluidui.SelectOption{Value: target, Label: lookLabel(target)})
			continue
		}
		options := []fluidui.SelectOption{{Value: noChoice, Label: "No field: the default"}}
		for _, field := range fields {
			options = append(options, fluidui.SelectOption{Value: field.Name, Label: fmt.Sprintf("%s (%s)", field.Name, field.Type)})
		}
		if current != "" && !slices.ContainsFunc(fields, func(f ViewField) bool { return f.Name == current }) {
			options = append(options, fluidui.SelectOption{Value: current, Label: current + " (missing)"})
		}
		widget := "inspector:rowlook:" + target
		e.addBindingLabel(defs, parent, widget, lookLabel(target)+" · row field", width, y)
		*defs = append(*defs, e.bindingSelect(parent, widget, nameChoice(current), "Choose a field", options, disabled, width, y, func(value string) error {
			e.setRowLook(id, target, value)
			return nil
		}))
	}
	if len(open) == 0 {
		return
	}
	e.addBindingLabel(defs, parent, "inspector:rowlook", "How it looks · from a row field", width, y)
	*defs = append(*defs, e.bindingSelect(parent, "inspector:rowlook", noChoice, "Choose what", append([]fluidui.SelectOption{{Value: noChoice, Label: "Choose what"}}, open...), disabled, width, y, func(target string) error {
		e.rowLook.node, e.rowLook.target = id, target
		return nil
	}))
}

// bindRows connects a list to a property, with the key and row a person would want.
func (e *Editor) bindRows(id, source string) error {
	property, _ := e.manifest.property(source)
	name := rowStruct(property.Type)
	fields := property.Fields
	if len(fields) == 0 {
		fields = e.manifest.fieldsOf(name)
	}
	key := rowKeyField(name, fields)
	// A key the person chose stays, as long as these rows have the field.
	if node := e.Document.Node(id); node != nil {
		if current, _ := node.Props["rowKey"].(string); slices.ContainsFunc(fields, func(f ViewField) bool { return f.Name == current }) {
			key = current
		}
	}
	err := e.Document.BindRows(id, source, key, rowLabelField(fields, key))
	if err == nil && key == "" {
		e.Status = name + " has no ID, so no row key was chosen. Add one: a row needs something that is not its text"
	}
	return err
}

// bindSelected keeps a list's chosen row in a property.
func (e *Editor) bindSelected(id, source string) error {
	name, fields := e.rowFields(e.Document.Node(id))
	return e.Document.BindSelected(id, source, rowKeyField(name, fields))
}

// applyBinding binds a target the way the target wants to be bound.
func (e *Editor) applyBinding(nodeID, target, source, mode string) error {
	node := e.Document.Node(nodeID)
	if node != nil && node.Type == "list" && source != "" && e.manifest != nil {
		switch target {
		case "rows":
			return e.bindRows(nodeID, source)
		case "selected":
			return e.bindSelected(nodeID, source)
		}
	}
	return e.Document.SetBinding(nodeID, target, source, mode)
}

// addRowField offers the fields of a row to a control inside a row template. A row
// is built from its value, so this is what binding means there.
func (e *Editor) addRowField(defs *[]*fluidui.Widget, parent string, node, list *viewdoc.Node, disabled bool, width float64, y *float64) {
	prop := rowFieldProp(node.Type)
	if prop == "" && len(rowLookTargets(node.Type)) == 0 {
		return
	}
	e.addBindingHeading(defs, parent, "inspector:rowfield:title", "Row field", width, y)
	_, fields := e.rowFields(list)
	if len(fields) == 0 {
		*defs = append(*defs, &fluidui.Widget{ID: "inspector:rowfield:note", Parent: parent, Kind: fluidui.TextKind, Text: "Bind the list's rows to choose a field.", Size: 11, Flex: absolute(0, *y, width, 20)})
		*y += 24
		return
	}
	options := []fluidui.SelectOption{{Value: noChoice, Label: "Choose a field"}}
	for _, field := range fields {
		options = append(options, fluidui.SelectOption{Value: field.Name, Label: fmt.Sprintf("%s (%s)", field.Name, field.Type)})
	}
	if prop != "" {
		current := shownRowField(node, prop)
		if current != "" && !slices.ContainsFunc(fields, func(f ViewField) bool { return f.Name == current }) {
			options = append(options, fluidui.SelectOption{Value: current, Label: current + " (missing)"})
		}
		id := node.ID
		*defs = append(*defs, e.bindingSelect(parent, "inspector:rowfield", nameChoice(current), "Choose a field", options, disabled, width, y, func(value string) error {
			if value != "" {
				e.setRowField(id, value)
			}
			return nil
		}))
	}
	e.addRowLook(defs, parent, node, fields, disabled, width, y)
}

// rowKeyWidgets makes a list's row key a choice among its fields, the ID-like first.
func (e *Editor) rowKeyWidgets(parent string, node *viewdoc.Node, spec viewdoc.PropertySpec, value any, y *float64, width float64) []*fluidui.Widget {
	name, fields := e.rowFields(node)
	if len(fields) == 0 {
		return nil
	}
	key := rowKeyField(name, fields)
	id := "property:" + spec.Key
	defs := []*fluidui.Widget{{ID: id + ":label", Parent: parent, Kind: fluidui.TextKind, Text: spec.Label, Size: 11, Weight: 500, Flex: absolute(0, *y, width, 18)}}
	*y += 21
	current := fmt.Sprint(value)
	if value == nil {
		current = ""
	}
	options := []fluidui.SelectOption{{Value: noChoice, Label: "Choose a field"}}
	for _, field := range fields {
		label := fmt.Sprintf("%s (%s)", field.Name, field.Type)
		if field.Name == key {
			label += " · suggested"
		}
		options = append(options, fluidui.SelectOption{Value: field.Name, Label: label})
	}
	nodeID := node.ID
	defs = append(defs, e.bindingSelect(parent, id, nameChoice(current), "Choose a field", options, e.Document.IsLocked(nodeID), width, y, func(value string) error {
		return e.Document.Update(nodeID, "Set Row key", func(n *viewdoc.Node) {
			if n.Props == nil {
				n.Props = map[string]any{}
			}
			n.Props["rowKey"] = value
		})
	}))
	return defs
}

// slotWidgets makes a go-element's slot a choice among the methods that can fill it.
func (e *Editor) slotWidgets(parent string, node *viewdoc.Node, spec viewdoc.PropertySpec, value any, y *float64, width float64) []*fluidui.Widget {
	if e.manifest == nil || len(e.manifest.Slots) == 0 {
		return nil
	}
	id := "property:" + spec.Key
	defs := []*fluidui.Widget{{ID: id + ":label", Parent: parent, Kind: fluidui.TextKind, Text: spec.Label, Size: 11, Weight: 500, Flex: absolute(0, *y, width, 18)}}
	*y += 21
	current, _ := value.(string)
	options := nameOptions("Choose a method", e.manifest.Slots, current, func(name string) string { return name + " (missing)" })
	nodeID := node.ID
	defs = append(defs, e.bindingSelect(parent, id, nameChoice(current), "Choose a method", options, e.Document.IsLocked(nodeID), width, y, func(value string) error {
		return e.Document.Update(nodeID, "Set Slot", func(n *viewdoc.Node) {
			if n.Props == nil {
				n.Props = map[string]any{}
			}
			n.Props["slot"] = value
		})
	}))
	return defs
}

// listIssues reports what the running application would refuse about a list's rows,
// and what would quietly go wrong: a key that is not a field, or a row asking for one.
func listIssues(n *viewdoc.Node, manifest *ViewManifest) []bindingIssue {
	if n.Type != "list" || manifest == nil {
		return nil
	}
	var issues []bindingIssue
	bindings, _ := n.Bindings()
	report := func(name, format string, args ...any) {
		issues = append(issues, bindingIssue{"bindings", name, fmt.Sprintf(format, args...)})
	}
	rows, bound := bindings["rows"]
	_, selected := bindings["selected"]
	if selected && !bound {
		report("selected", "Bind rows first: only a list of rows has a selected row")
	}
	if !bound {
		if len(n.Children) > 0 {
			report("", "This list repeats what is inside it, so bind its rows")
		}
		return issues
	}
	if len(n.Children) == 0 {
		report("rows", "A list of rows needs a row: put one component inside it")
	}
	if _, also := bindings["items"]; also {
		report("items", "A list has rows or items, not both")
	}
	property, known := manifest.property(rows.Source)
	if !known {
		return issues
	}
	name, fields := rowStruct(property.Type), property.Fields
	if len(fields) == 0 {
		fields = manifest.fieldsOf(name)
	}
	key, _ := viewdoc.NodeProps(n)["rowKey"].(string)
	hasField := func(want string) bool {
		return slices.ContainsFunc(fields, func(f ViewField) bool { return strings.EqualFold(f.Name, want) })
	}
	switch {
	case key == "" && selected:
		report("selected", "Needs a row key: choose the field that identifies a row")
	case key == "":
		report("rows", "Choose a row key, or rows follow their position")
	case len(fields) > 0 && !hasField(key):
		report("rows", "%s has no field %q to use as the row key", name, key)
	}
	if source := bindings["selected"].Source; selected {
		if held, found := manifest.property(source); found && held.Type != name {
			report("selected", "%q holds a %s, but a row of this list is a %s", source, held.Type, name)
		}
	}
	if len(n.Children) > 1 {
		report("rows", "A row is one component: only the first of these is repeated. Put them in a Row")
	}
	if len(n.Children) > 0 && len(fields) > 0 {
		for _, asked := range viewdoc.RowNames(n.Children[0]) {
			if !hasField(asked) {
				report("rows", "A row of %q has no field %q", rows.Source, asked)
			}
		}
	}
	return issues
}

// addTextListSteer says what a list of text cannot do, where a person is about to
// rely on it, and offers the way out.
func (e *Editor) addTextListSteer(defs *[]*fluidui.Widget, parent string, node *viewdoc.Node, disabled bool, width float64, y *float64) {
	bindings, _ := node.Bindings()
	_, rows := bindings["rows"]
	_, items := bindings["items"]
	_, value := bindings["value"]
	if rows || !items && !value {
		return
	}
	if twin := viewdoc.TwinRow(viewdoc.RenderList(node.Props["items"])); twin != "" {
		e.addBindingError(defs, parent, "inspector:list:steer", fmt.Sprintf("Two rows say %q, and nothing can tell them apart. Bind rows to records instead.", twin), width, y)
	} else {
		*defs = append(*defs, &fluidui.Widget{ID: "inspector:list:steer", Parent: parent, Kind: fluidui.TextKind, Text: "Same text, same row. For records, bind rows.", Size: 11, Flex: absolute(0, *y, width, 20)})
		*y += 24
	}
	if !e.goCode() {
		return
	}
	nodeID := node.ID
	*defs = append(*defs, &fluidui.Widget{ID: "inspector:list:use-rows", Parent: parent, Kind: fluidui.ButtonKind, Text: "Bind rows (records)…", Variant: fluidui.Outline, Disabled: disabled, Flex: absolute(0, *y, width, 30), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Click {
			e.requestQuickFrom("inspector:list:use-rows", nodeID, "rows", false)
		}
	}})
	*y += 36
}
