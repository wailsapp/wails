package viewdoc

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A list with a child repeats it, once for each row of a slice of structs. The
// child is the row template, and {row.title} in any of its string properties or
// style values is that row's Title. It is a plain split: there is no expression
// language, and a name the row does not have stays as it is written, where it can be
// seen. A property that takes a choice, a number or a colour, and a style value, is
// checked once the row has filled it in: one it cannot take is left out, so the
// component shows its default, and the row says so. See RowValueIssues.

const (
	rowOpen = "{row."
	// sampleRows is how many rows Constructor's canvas shows, the first of which is
	// the template to edit.
	sampleRows = 3
	// maxSampleRows is the most the sampleRows property can show, which keeps a canvas
	// from filling with what is only there to look like the application.
	maxSampleRows = 24
)

// TwinRow finds the first text that two rows share. A list of text knows a row only by
// what it says, so such rows are one choice. A list that nobody chooses from can repeat
// itself freely.
func TwinRow(items []string) string {
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		if seen[item] {
			return item
		}
		seen[item] = true
	}
	return ""
}

// TwinRowMessage says what two rows with the same text mean, and what to do instead.
func TwinRowMessage(text string) string {
	return fmt.Sprintf("two rows say %q, and a list of text knows a row only by what it says, so they are one choice. Bind rows to a slice of a struct and name its ID in rowKey", text)
}

// RowField reads a field of a row, which is a struct or a tool's stand-in for one.
func RowField(row any, name string) (string, bool) {
	if values, ok := row.(map[string]string); ok {
		value, known := values[name]
		return value, known
	}
	value := reflect.ValueOf(row)
	if value.Kind() == reflect.Pointer && !value.IsNil() {
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct {
		return "", false
	}
	field := value.FieldByNameFunc(func(candidate string) bool { return strings.EqualFold(candidate, name) })
	if !field.IsValid() || !field.CanInterface() {
		return "", false
	}
	switch value := field.Interface().(type) {
	case []string:
		return strings.Join(value, ", "), true
	case time.Time:
		// As a form's field shows it, and a data file's samples spell it.
		return dataobject.FormatTime(value), true
	case bool:
		// As the canvas and Preview show a data file's yes or no; an expression reads
		// Yes and No as yes and no.
		if value {
			return "Yes", true
		}
		return "No", true
	}
	return fmt.Sprint(field.Interface()), true
}

// FieldName is how a view spells a struct field: Title is title, and ID is id, as
// URLPath is urlPath. internal/viewgen spells them the same way.
func FieldName(name string) string {
	runes := []rune(name)
	for i, r := range runes {
		if !unicode.IsUpper(r) {
			break
		}
		if i > 0 && i+1 < len(runes) && unicode.IsLower(runes[i+1]) {
			break
		}
		runes[i] = unicode.ToLower(r)
	}
	return string(runes)
}

// RowText puts a row's fields into text.
func RowText(text string, field func(name string) (string, bool)) string {
	var out strings.Builder
	for {
		before, rest, found := strings.Cut(text, rowOpen)
		out.WriteString(before)
		if !found {
			return out.String()
		}
		name, after, closed := strings.Cut(rest, "}")
		if !closed {
			out.WriteString(rowOpen + rest)
			return out.String()
		}
		if value, known := field(name); known {
			out.WriteString(value)
		} else {
			out.WriteString(rowOpen + name + "}")
		}
		text = after
	}
}

// RowNames lists the fields a row template asks for, in its properties and its style.
func RowNames(template *Node) []string {
	var names []string
	template.Walk(func(n *Node) bool {
		for _, key := range sortedStringKeys(n.Props) {
			names = append(names, rowFieldsIn(n.Props[key])...)
		}
		for _, key := range sortedStringKeys(n.Style) {
			names = append(names, rowFieldsIn(n.Style[key])...)
		}
		return true
	})
	return names
}

// rowFieldsIn lists the fields a value asks for.
func rowFieldsIn(value any) []string {
	var names []string
	rowStrings(value, func(text string) string {
		RowText(text, func(name string) (string, bool) {
			names = append(names, name)
			return "", false
		})
		return text
	})
	return names
}

// RowFieldsOf lists the properties and style values of a node in a row template
// that name a field of the row, with the fields each names. A style value is keyed
// "style." and its name, as a binding of one is.
func RowFieldsOf(n *Node) map[string][]string {
	found := map[string][]string{}
	for key, value := range n.Props {
		if names := rowFieldsIn(value); len(names) > 0 {
			found[key] = names
		}
	}
	for key, value := range n.Style {
		if names := rowFieldsIn(value); len(names) > 0 {
			found[StyleBindingPrefix+key] = names
		}
	}
	return found
}

// HasRowField reports whether a value names a field of a row.
func HasRowField(value any) bool {
	text, ok := value.(string)
	return ok && strings.Contains(text, rowOpen)
}

// rowStrings runs change over the strings of a property's value.
func rowStrings(value any, change func(string) string) any {
	switch typed := value.(type) {
	case string:
		return change(typed)
	case []any:
		out := make([]any, len(typed))
		for i, item := range typed {
			out[i] = rowStrings(item, change)
		}
		return out
	}
	return value
}

// rowCopy copies a template, with what field says in place of each {row.name}.
// suffix keeps the IDs of a copy apart from the others.
func rowCopy(template *Node, suffix string, field func(string) (string, bool)) *Node {
	copied := *template
	copied.ID += suffix
	copied.Props = make(map[string]any, len(template.Props))
	for key, value := range template.Props {
		copied.Props[key] = rowStrings(value, func(text string) string { return RowText(text, field) })
	}
	if len(template.Style) > 0 {
		copied.Style = make(map[string]string, len(template.Style))
		for key, value := range template.Style {
			copied.Style[key] = RowText(value, field)
		}
	}
	copied.Children = make([]*Node, len(template.Children))
	for i, child := range template.Children {
		copied.Children[i] = rowCopy(child, suffix, field)
	}
	return &copied
}

// markRowPictures notes the images and avatars of a sample row whose picture is a
// row's field: the sample's stand-in names no file, which is nothing to report.
func (b *widgetCompiler) markRowPictures(template, copied *Node) {
	if template == nil || copied == nil {
		return
	}
	if source, _ := template.Props["src"].(string); strings.Contains(source, rowOpen) {
		if b.rowPictures == nil {
			b.rowPictures = map[*Node]bool{}
		}
		b.rowPictures[copied] = true
	}
	for i := range min(len(template.Children), len(copied.Children)) {
		b.markRowPictures(template.Children[i], copied.Children[i])
	}
}

// RowValueIssues checks what a row has put into a copy of its template, as the file's
// own values are checked: a choice must be one of the component's, a number a number,
// a colour a colour, and a style value what the style parser reads. A value that is
// not is left out of the copy, so the component shows its default, and an issue says
// so. An empty value is no value. quiet names the fields whose values are a tool's
// stand-ins, which are no mistake to report.
func RowValueIssues(template, copied *Node, quiet func(field string) bool) []Issue {
	var issues []Issue
	var walk func(template, copied *Node)
	walk = func(template, copied *Node) {
		if template == nil || copied == nil {
			return
		}
		report := func(property, problem string, fields []string) {
			if slices.ContainsFunc(fields, quiet) {
				return
			}
			issues = append(issues, Issue{NodeID: template.ID, Property: property, Note: true,
				Message: "from the row: " + problem + "; it shows its default"})
		}
		if spec, known := componentByType[template.Type]; known {
			for _, key := range sortedStringKeys(template.Props) {
				text, ok := template.Props[key].(string)
				if !ok || !strings.Contains(text, rowOpen) {
					continue
				}
				index := slices.IndexFunc(spec.Props, func(field PropertySpec) bool { return field.Key == key })
				if index < 0 {
					continue
				}
				field := spec.Props[index]
				value, _ := copied.Props[key].(string)
				typed, problem := rowValue(template.Type, field, value)
				switch {
				case problem != "":
					delete(copied.Props, key)
					report(key, problem, rowFieldsIn(text))
				case typed == nil:
					delete(copied.Props, key)
				default:
					copied.Props[key] = typed
				}
			}
		}
		for _, key := range sortedStringKeys(template.Style) {
			if !strings.Contains(template.Style[key], rowOpen) {
				continue
			}
			value := strings.TrimSpace(copied.Style[key])
			if value == "" {
				delete(copied.Style, key)
				continue
			}
			if problem := styleProblem(template.Type, key, value); problem != "" {
				delete(copied.Style, key)
				report(key, problem, rowFieldsIn(template.Style[key]))
			}
		}
		for i := range min(len(template.Children), len(copied.Children)) {
			walk(template.Children[i], copied.Children[i])
		}
	}
	walk(template, copied)
	return issues
}

// rowValue reads what a row put into a property as the property's kind of value. A
// nil value with no problem is no value at all: the default shows.
func rowValue(typeName string, field PropertySpec, text string) (any, string) {
	switch field.Type {
	case "string", "text", "url", "dbtable":
		return text, ""
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, ""
	}
	var value any = text
	switch field.Type {
	case "number":
		number, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, fmt.Sprintf("%q is not a number", text)
		}
		value = number
	case "bool":
		// Yes and No too, as RowField gives a bool field and a data file spells one.
		flag, err := strconv.ParseBool(text)
		if err != nil {
			var isBool bool
			if flag, isBool = tickValue(text); !isBool {
				return nil, fmt.Sprintf("%q is not true or false", text)
			}
		}
		value = flag
	case "list", "json":
		return nil, "a " + field.Key + " cannot come from one value"
	}
	if problem := valueProblem(typeName, field, value); problem != "" {
		return nil, problem
	}
	return value, ""
}

// SampleRowIssues checks a list's sampleRows against its row template: each field the
// template names should be in them, or the canvas shows a stand-in for it, and what
// they give must be what the template's properties and style can take.
func SampleRowIssues(list *Node) []Issue {
	if list == nil || len(list.Children) == 0 {
		return nil
	}
	samples, _ := NodeProps(list)["sampleRows"].([]any)
	if len(samples) == 0 {
		return nil
	}
	template := list.Children[0]
	var issues []Issue
	said := map[string]bool{}
	add := func(issue Issue) {
		key := issue.NodeID + "\x00" + issue.Property + "\x00" + issue.Message
		if !said[key] {
			said[key] = true
			issues = append(issues, issue)
		}
	}
	for _, name := range RowNames(template) {
		if !slices.ContainsFunc(samples, func(sample any) bool {
			row, _ := sample.(map[string]any)
			_, ok := row[name]
			return ok
		}) {
			add(Issue{NodeID: list.ID, Property: "sampleRows", Note: true,
				Message: fmt.Sprintf("no sample row has %q, so the canvas shows a stand-in for it", name)})
		}
	}
	for i, sample := range samples {
		row, _ := sample.(map[string]any)
		copied := rowCopy(template, "#"+strconv.Itoa(i+1), func(name string) (string, bool) {
			value, ok := row[name]
			return fmt.Sprint(value), ok
		})
		for _, issue := range RowValueIssues(template, copied, func(name string) bool { _, ok := row[name]; return !ok }) {
			issue.Message = fmt.Sprintf("sample row %d, %s", i+1, strings.TrimPrefix(issue.Message, "from the row: "))
			add(issue)
		}
	}
	return issues
}

// CompiledRow is one row, made from a template.
type CompiledRow struct {
	Element fluidui.Element
	byID    map[string]*fluidui.Widget
}

// Control returns the widget that takes input for a node of the template.
func (r CompiledRow) Control(node string) fluidui.Element {
	id := WidgetID(node)
	if control, ok := r.byID[id+"::control"]; ok {
		return fluidui.Element{Widget: control}
	}
	return fluidui.Element{Widget: r.byID[id]}
}

// CompileRow makes one row from a list's template. A row is what fluidui.List asks of its
// row function, so it is made of the same widgets as the rest of the view.
func CompileRow(template *Node, field func(string) (string, bool), options RenderOptions) (CompiledRow, []Issue, error) {
	options.Forms = nil
	b := widgetCompiler{options: options, seen: make(map[string]bool), databaseForms: NewDatabaseForms(), inRow: !options.StandInRows}
	copied := rowCopy(template, "", field)
	b.issues = append(b.issues, RowValueIssues(template, copied, func(string) bool { return options.StandInRows })...)
	if options.StandInRows {
		b.markRowPictures(template, copied)
	}
	root, err := b.node(copied, "")
	if err != nil {
		return CompiledRow{}, b.issues, err
	}
	b.orderParents()
	row := CompiledRow{byID: make(map[string]*fluidui.Widget, len(b.widgets))}
	children := map[string][]*fluidui.Widget{}
	for _, w := range b.widgets {
		row.byID[w.ID] = w
		children[w.Parent] = append(children[w.Parent], w)
	}
	var element func(*fluidui.Widget) fluidui.Element
	element = func(w *fluidui.Widget) fluidui.Element {
		e := fluidui.Element{Widget: w}
		for _, child := range children[w.ID] {
			e.Children = append(e.Children, element(child))
		}
		w.Parent = "" // The tree says where it goes, and the list renames it.
		return e
	}
	row.Element = element(root)
	return row, b.issues, nil
}

// insideScroll reports a widget that a scroll area holds.
func (b *widgetCompiler) insideScroll(parent string) bool {
	for depth := 0; parent != "" && depth <= len(b.widgets); depth++ {
		i := slices.IndexFunc(b.widgets, func(w *fluidui.Widget) bool { return w.ID == parent })
		if i < 0 {
			return false
		}
		if b.widgets[i].Kind == fluidui.ScrollAreaKind {
			return true
		}
		parent = b.widgets[i].Parent
	}
	return false
}

// rowList compiles a list with a row template. A running view puts the real
// fluidui.List inside w once its widgets are registered, as only a typed slice can make
// one. The canvas shows a few rows, the first of them the template itself.
func (b *widgetCompiler) rowList(n *Node, w *fluidui.Widget, p Props) {
	w.Flex.Gap = 0
	template := n.Children[0]
	if !b.design && !b.options.SampleRows {
		// In a page that scrolls, which is every page by default, the list is as tall
		// as its rows: see fluidui.List. Anywhere else it fills what it is given.
		if n.Style["height"] == "" && !b.insideScroll(w.Parent) {
			w.Flex.Grow, w.Flex.Basis, w.Flex.NoShrink = 1, fluidui.Px(0), false
			w.Flex.MinHeight = fluidui.Px(0)
		}
		w.Flex.AlignSelf = fluidui.AlignStretch
		if _, issues, err := CompileRow(template, func(string) (string, bool) { return "", true }, b.options); err == nil {
			b.issues = append(b.issues, issues...)
		} else {
			b.issueOn(n, "", err.Error())
		}
		return
	}
	samples, _ := p["sampleRows"].([]any)
	bindings, _ := n.Bindings()
	if rows := b.options.BoundRows[bindings["rows"].Source]; rows != nil && len(rows) == 0 && b.options.Waiting[bindings["rows"].Source] != "" {
		// Its rows follow a record nothing has chosen: it says what to choose, as the
		// app's list does.
		b.waitingText(w, b.options.Waiting[bindings["rows"].Source])
		return
	}
	if b.options.BoundRows[bindings["rows"].Source] != nil {
		samples = samples[:0:0]
		for _, row := range b.options.BoundRows[bindings["rows"].Source] {
			values := map[string]any{}
			for name, value := range row {
				values[name] = value
			}
			samples = append(samples, values)
		}
	}
	count := sampleRows
	if len(samples) > 0 {
		count = min(len(samples), maxSampleRows)
	}
	for i := range count {
		number, suffix := strconv.Itoa(i+1), ""
		if i > 0 {
			suffix = "#" + number
		}
		given := func(name string) (any, bool) {
			if i < len(samples) {
				row, _ := samples[i].(map[string]any)
				value, ok := row[name]
				return value, ok
			}
			return nil, false
		}
		sample := func(name string) (string, bool) {
			if value, ok := given(name); ok {
				return fmt.Sprint(value), true
			}
			return strings.ToUpper(name[:min(1, len(name))]) + name[min(1, len(name)):] + " " + number, true
		}
		copied := rowCopy(template, suffix, sample)
		// A field the sample rows do not give is a stand-in, which says nothing wrong.
		for _, issue := range RowValueIssues(template, copied, func(name string) bool {
			_, ok := given(name)
			return !ok
		}) {
			if !slices.Contains(b.issues, issue) {
				b.issues = append(b.issues, issue)
			}
		}
		b.markRowPictures(template, copied)
		if _, err := b.node(copied, w.ID); err != nil {
			b.issueOn(n, "", err.Error())
			return
		}
		if bound := b.options.BoundRows[bindings["rows"].Source]; !b.design && b.options.Rows != nil && i < len(bound) {
			b.options.Rows(WidgetID(copied.ID), bindings["rows"].Source, bound[i])
		}
	}
}
