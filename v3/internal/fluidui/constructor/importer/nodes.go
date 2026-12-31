package importer

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// editorKeys are node keys that only Constructor's editor read: where a node's name
// came from, and whether a person chose it. A view has no use for them.
var editorKeys = map[string]bool{"templateName": true, "templateWords": true, "templateSample": true, "nameSet": true}

// viewNodeKeys are the node keys, beside the decoded ones, that a view file keeps.
var viewNodeKeys = map[string]bool{"bindings": true, "events": true, "with": true, viewdoc.EmitsKey: true, viewdoc.MotionKey: true}

// dataProperties are the properties, by component, that read or write a project's
// tables. "*" is every component. They are a Data converter's to carry over.
var dataProperties = map[string]map[string]bool{
	"*": {"visibleWhen": true, "enabledWhen": true},
	"table": {"source": true, "filterBy": true, "filterOp": true, "filterValue": true, "filterValueFrom": true, "filterEmpty": true,
		"filterEmptyText": true, "searchBox": true, "sortBy": true, "sortDesc": true, "rowLimit": true, "rowDelete": true, "rowEdit": true,
		"rowToggle": true, "where": true, "highlight": true, "columnFormats": true, "rowActions": true, "rowActionsSet": true,
		"rowActionsShowWhen": true, "rowActionsAdd": true, "rowActionIcons": true, "groupBy": true, "groupByPeriod": true},
	"list": {"source": true, "itemColumn": true, "filterBy": true, "filterOp": true, "filterValue": true, "filterValueFrom": true,
		"filterEmpty": true, "filterEmptyText": true, "searchBox": true, "sortBy": true, "sortDesc": true, "rowLimit": true, "where": true,
		"groupBy": true, "groupByPeriod": true},
	"chart":  {"source": true, "x": true, "bucket": true, "where": true, "sort": true, "order": true, "limit": true},
	"stat":   {"binding": true},
	"select": {"source": true},
	"text":   {"timer": true},
}

// noEquivalent says why views have nothing like a property, by component.
var noEquivalent = map[string]map[string]string{
	"*": {"remember": "only a control that keeps a value remembers it: " + strings.Join(viewdoc.RememberableTypes(), ", ")},
}

// dataReason is what a NeedsData note says about a property.
const dataReason = "it reads or writes the project's tables or rules, which become data objects"

// headingSizes are the font sizes of a Constructor heading's six size steps.
var headingSizes = [6]float64{34, 28, 24, 20, 18, 16}

// node converts n and what is inside it, or returns nil when it cannot be shown.
func (c *converter) node(view string, n *viewdoc.Node) *viewdoc.Node {
	out := &viewdoc.Node{ID: n.ID, Type: n.Type, Name: n.Name, Hidden: n.Hidden, Locked: n.Locked, Tooltip: n.Tooltip,
		Props: maps.Clone(n.Props), Style: maps.Clone(n.Style)}
	if out.Props == nil {
		out.Props = map[string]any{}
	}
	note := func(kind Kind, property, reason string) {
		c.note(Note{Kind: kind, View: view, Node: n.ID, Component: n.Type, Property: property, Reason: reason})
	}
	for _, key := range slices.Sorted(maps.Keys(n.Extra)) {
		switch {
		case editorKeys[key]:
		case viewNodeKeys[key]:
			if out.Extra == nil {
				out.Extra = map[string]json.RawMessage{}
			}
			out.Extra[key] = n.Extra[key]
		default:
			note(NoEquivalent, key, fmt.Sprintf("%q is not something a view's node has", key))
		}
	}
	if target, merged := c.labelled[n.ID]; merged {
		note(Converted, "for", "it is the label of "+target)
		return nil
	}
	if text, ok := c.labels[n.ID]; ok {
		out.Props["label"] = text
	}
	spec, known := viewdoc.Component(n.Type)
	if !known {
		note(Refused, "", "there is no such component, so the node and what it holds were left out")
		return nil
	}
	c.result.Notes = append(c.result.Notes, c.data.Node(view, out)...)
	if out.Type != n.Type {
		// The Data converter put a component of the views in its place, as a form
		// for a Database form.
		spec, known = viewdoc.Component(out.Type)
		if !known {
			note(Refused, "", "there is no such component, so the node and what it holds were left out")
			return nil
		}
	}
	if !viewdoc.RuntimeSupported(out.Type) {
		reason := viewdoc.RuntimeProblem(out.Type)
		if out.Type == "database-form" {
			note(NeedsData, "", "a database form edits a table's rows; a data-source form takes its place once the tables are data objects. It was left out")
		} else {
			note(Refused, "", reason+", so the node and what it holds were left out")
		}
		return nil
	}
	c.convertProps(view, spec, out, note)
	c.convertStyle(out, note)
	for _, child := range n.Children {
		if converted := c.node(view, child); converted != nil {
			out.Children = append(out.Children, converted)
		}
	}
	untitledForms(out)
	if len(out.Props) == 0 {
		out.Props = nil
	}
	if len(out.Style) == 0 {
		out.Style = nil
	}
	return c.headed(view, out)
}

// untitledForms takes the heading a Database form's title made away from the forms in
// a dialog or sheet with a title, which names them already: "New invoice" twice, in
// the title bar and over the fields, says it once too often.
func untitledForms(n *viewdoc.Node) {
	if n.Type != "dialog" && n.Type != "sheet" || strings.TrimSpace(text(n.Props["title"])) == "" {
		return
	}
	for _, child := range n.Children {
		child.Walk(func(form *viewdoc.Node) bool {
			if form.Type == "form" && len(form.Children) > 0 && form.Children[0].ID == form.ID+"-heading" {
				form.Children = form.Children[1:]
			}
			return form.Type != "dialog" && form.Type != "sheet"
		})
	}
}

// convertProps brings a node's properties into what its component has in a view.
func (c *converter) convertProps(view string, spec viewdoc.ComponentSpec, n *viewdoc.Node, note func(Kind, string, string)) {
	fields := map[string]viewdoc.PropertySpec{}
	for _, field := range spec.Props {
		fields[field.Key] = field
	}
	c.renamed(n, note)
	if text, ok := n.Props["heading"].(string); ok && (n.Type == "table" || n.Type == "list") {
		delete(n.Props, "heading")
		if text != "" {
			c.headings[n] = text
		}
	}
	hadSource := !emptyValue(n.Props["source"]) || n.Type == "stat" && !emptyValue(n.Props["binding"])
	// A table, chart or stat the Data converter bound to a data-source's rows sorts,
	// filters and adds up as what read its database table did, so those come across
	// (table_nodes.go).
	carried := boundProps(n)
	conditions := c.conditions(view, n, note) // conditions.go
	for _, key := range slices.Sorted(maps.Keys(n.Props)) {
		value := n.Props[key]
		field, has := fields[key]
		if (dataProperties["*"][key] || dataProperties[n.Type][key]) && !slices.Contains(carried, key) && !conditions[key] {
			if has && isDefault(value, field, spec) || !has && emptyValue(value) {
				delete(n.Props, key)
				continue
			}
			delete(n.Props, key)
			note(NeedsData, key, dataReason)
			continue
		}
		if !has {
			delete(n.Props, key)
			if emptyValue(value) {
				continue
			}
			reason, found := noEquivalent[n.Type][key]
			if !found {
				reason, found = noEquivalent["*"][key]
			}
			if !found {
				reason = "a " + spec.Type + " has no such property in a view"
			}
			note(NoEquivalent, key, reason)
			continue
		}
		if reason, ignored := viewdoc.RuntimeIgnored(n.Type, key); ignored {
			delete(n.Props, key)
			if !isDefault(value, field, spec) {
				note(Ignored, key, reason)
			}
			continue
		}
		if field.Type == "css" {
			if number, ok := value.(float64); ok {
				n.Props[key] = cssLength(number)
			}
		}
	}
	if hadSource {
		c.unsourced(n)
	}
}

// styleProperties are the style names a view understands.
var styleProperties = func() map[string]bool {
	known := map[string]bool{}
	for _, name := range viewdoc.StyleProperties() {
		known[name] = true
	}
	return known
}()

// equalTracks reads a grid template of equal tracks, such as "1fr 1fr" or
// "repeat(3, 1fr)", as how many there are.
var equalTracks = regexp.MustCompile(`^\s*(?:repeat\(\s*(\d+)\s*,\s*1fr\s*\)|((?:1fr\s*)+))\s*$`)

// repeatTracks is a repeat(n, tracks) in a grid template, which shareTracks spells out.
var repeatTracks = regexp.MustCompile(`repeat\(\s*(\d+)\s*,\s*([^()]+)\)`)

// shareTracks reads a grid template whose tracks are all shares of its width, such as
// "2fr 3fr" or "repeat(2, 1fr) 2fr", as a grid's column widths: "2:3", "1:1:2".
func shareTracks(template string) (string, bool) {
	template = repeatTracks.ReplaceAllStringFunc(template, func(repeat string) string {
		match := repeatTracks.FindStringSubmatch(repeat)
		count, _ := strconv.Atoi(match[1])
		return strings.Repeat(" "+match[2]+" ", min(count, 13))
	})
	tracks := strings.Fields(template)
	if len(tracks) == 0 {
		return "", false
	}
	for _, track := range tracks {
		if !strings.HasSuffix(strings.ToLower(track), "fr") {
			return "", false
		}
	}
	widths, err := viewdoc.ParseColumnWidths(strings.Join(tracks, " "))
	if err != nil || len(widths) == 0 {
		return "", false
	}
	return viewdoc.FormatColumnWidths(widths), true
}

// convertStyle keeps the style a view understands, and carries what it can of the
// rest.
func (c *converter) convertStyle(n *viewdoc.Node, note func(Kind, string, string)) {
	for _, key := range slices.Sorted(maps.Keys(n.Style)) {
		if styleProperties[key] {
			continue
		}
		value := n.Style[key]
		delete(n.Style, key)
		if key == "grid-template-columns" && n.Type == "grid" {
			if match := equalTracks.FindStringSubmatch(value); match != nil {
				count := len(strings.Fields(match[2]))
				if match[1] != "" {
					count, _ = strconv.Atoi(match[1])
				}
				if count > 0 {
					n.Props["columns"] = float64(count)
					note(Converted, "style."+key, fmt.Sprintf("%q is the grid's columns, %d", value, count))
					continue
				}
			}
			if widths, ok := shareTracks(value); ok && emptyValue(n.Props[viewdoc.GridColumnWidths]) {
				n.Props[viewdoc.GridColumnWidths] = widths
				note(Converted, "style."+key, fmt.Sprintf("%q is the grid's column widths, %s", value, widths))
				continue
			}
			note(NoEquivalent, "style."+key, fmt.Sprintf("%q: a grid's columns are shares of its width, as 2fr 3fr is; set columnWidths", value))
			continue
		}
		note(NoEquivalent, "style."+key, "a view's style has no "+key)
	}
}

// renamed carries properties that a view names, or writes, another way.
func (c *converter) renamed(n *viewdoc.Node, note func(Kind, string, string)) {
	props := n.Props
	switch n.Type {
	case "heading":
		size, set := props["size"]
		delete(props, "size")
		if !set {
			break
		}
		step := stepOf(size)
		if step == 0 || step == stepOf(props["level"]) || step == 2 && props["level"] == nil {
			break
		}
		if _, styled := n.Style["font-size"]; styled {
			break
		}
		if n.Style == nil {
			n.Style = map[string]string{}
		}
		n.Style["font-size"] = cssLength(headingSizes[step-1])
		note(Converted, "size", fmt.Sprintf("its size step %d is a font-size of %s; its level stays %v", step, n.Style["font-size"], cmpAny(props["level"], 2)))
	case "iconbutton":
		if label, ok := props["label"]; ok {
			delete(props, "label")
			if emptyValue(props["title"]) && !emptyValue(label) {
				props["title"] = label
				note(Converted, "label", "it is the icon button's title")
			}
		}
	case "chart":
		if kind, ok := props["kind"]; ok {
			delete(props, "kind")
			if _, set := props["chartType"]; !set {
				props["chartType"] = kind
			}
		}
		if rowsBound(n) {
			break // its series add up its rows (bound_stats.go)
		}
		labels, hasLabels := props["labels"]
		values, hasValues := props["values"]
		delete(props, "labels")
		delete(props, "values")
		if (hasLabels || hasValues) && emptyValue(props["source"]) {
			props["items"] = chartItems(listOf(labels), listOf(values))
		}
		name, hasName := props["seriesLabel"]
		delete(props, "seriesLabel")
		if !emptyValue(props["source"]) {
			// A chart that reads a table keeps its series as what to count.
			if series, set := props["series"]; set && !emptyValue(series) {
				delete(props, "series")
				note(NeedsData, "series", dataReason)
			}
		} else if hasName && !emptyValue(name) {
			props["series"] = []any{name}
		}
	}
}

// headed puts a table's or list's heading above it, which a view states as a
// heading of its own.
func (c *converter) headed(view string, n *viewdoc.Node) *viewdoc.Node {
	if n.Type != "table" && n.Type != "list" {
		return n
	}
	text := c.headings[n]
	if text == "" {
		return n
	}
	heading := &viewdoc.Node{ID: c.newID(n.ID + "-heading"), Type: "heading", Props: map[string]any{"text": text, "level": float64(3)}}
	// A hidden table hides its heading with it: the pair is hidden, not the table.
	group := &viewdoc.Node{ID: c.newID(n.ID + "-group"), Type: "column", Props: map[string]any{"gap": "8px"}, Hidden: n.Hidden, Children: []*viewdoc.Node{heading, n}}
	n.Hidden = false
	if n.Style != nil {
		// What placed the table in its parent places the pair.
		for _, key := range []string{"flex", "flex-grow", "width", "height", "min-height"} {
			if value, ok := n.Style[key]; ok {
				if group.Style == nil {
					group.Style = map[string]string{}
				}
				group.Style[key] = value
			}
		}
	}
	c.note(Note{Kind: Converted, View: view, Node: n.ID, Component: n.Type, Property: "heading", Reason: fmt.Sprintf("it is the heading %s above it, in the column %s", heading.ID, group.ID)})
	return group
}

// levels gives the heading over a table, a list or a form the level after the
// project's own heading before it, and any heading that skips a level the level after
// the one before it, keeping the size each drew at, so a view's outline has no gaps:
// under a page's level 1 the tables' headings are each a 2. A heading of the
// project's own that skipped one is noted.
func (c *converter) levels(view string, root *viewdoc.Node) {
	previous, owned := 0, 0
	root.Walk(func(n *viewdoc.Node) bool {
		if n.Type != "heading" {
			return true
		}
		level := stepOf(n.Props["level"])
		if level == 0 {
			level = 2
		}
		want := level
		if previous > 0 {
			want = min(want, previous+1)
		}
		if !c.own[n.ID] && owned > 0 {
			want = min(want, owned+1)
		}
		if want != level {
			if n.Style == nil {
				n.Style = map[string]string{}
			}
			if _, styled := n.Style["font-size"]; !styled {
				n.Style["font-size"] = cssLength(headingSizes[level-1])
			}
			n.Props["level"] = float64(want)
			if c.own[n.ID] {
				c.note(Note{Kind: Converted, View: view, Node: n.ID, Component: n.Type, Property: "level",
					Reason: fmt.Sprintf("its level %d skipped a level after the heading before it, so it is level %d; its size stays %s", level, want, n.Style["font-size"])})
			}
		}
		if c.own[n.ID] {
			owned = want
		}
		previous = want
		return true
	})
}

// unsourced leaves a table, list, chart or stat that read a table with nothing in it,
// rather than the catalogue's sample rows or number, until a Data converter fills it.
func (c *converter) unsourced(n *viewdoc.Node) {
	switch n.Type {
	case "table":
		if columns, ok := n.Props["columns"].([]any); ok {
			headings := make([]any, len(columns))
			for i, column := range columns {
				text := fmt.Sprint(column)
				if label, _, found := strings.Cut(text, "="); found {
					text = strings.TrimSpace(label)
				}
				headings[i] = text
			}
			n.Props["columns"] = headings
		}
		if _, set := n.Props["rows"]; !set {
			n.Props["rows"] = []any{}
		}
	case "list":
		if _, set := n.Props["items"]; !set {
			n.Props["items"] = []any{}
		}
	case "chart":
		if _, set := n.Props["items"]; !set {
			n.Props["items"] = []any{}
		}
	case "stat":
		n.Props["value"] = "—"
	}
}

// planLabels finds the labels that name a control with a label of its own, which
// a view states on the control: the label's text moves there, and the label goes.
func (c *converter) planLabels(root *viewdoc.Node) {
	byID := map[string]*viewdoc.Node{}
	root.Walk(func(n *viewdoc.Node) bool {
		byID[n.ID] = n
		return true
	})
	root.Walk(func(n *viewdoc.Node) bool {
		if n.Type != "label" {
			return true
		}
		target, _ := n.Props["for"].(string)
		text, _ := n.Props["text"].(string)
		control := byID[target]
		if control == nil || text == "" || c.labels[target] != "" {
			return true
		}
		spec, known := viewdoc.Component(control.Type)
		if !known || !slices.ContainsFunc(spec.Props, func(field viewdoc.PropertySpec) bool { return field.Key == "label" }) {
			return true
		}
		if control.Type == "search" {
			return true // a label beside a search stays there, as the source drew it, not above it
		}
		if emptyValue(control.Props["label"]) {
			c.labels[target] = text
			c.labelled[n.ID] = target
		}
		return true
	})
}

// newID is want, or want with a number after it, so that it is no node's yet.
func (c *converter) newID(want string) string {
	id := want
	for n := 2; c.ids[id]; n++ {
		id = fmt.Sprintf("%s-%d", want, n)
	}
	c.ids[id] = true
	return id
}

func chartItems(labels, values []string) []any {
	items := make([]any, 0, max(len(labels), len(values)))
	for i := range max(len(labels), len(values)) {
		label, value := "", "0"
		if i < len(labels) {
			label = labels[i]
		}
		if i < len(values) && strings.TrimSpace(values[i]) != "" {
			value = strings.TrimSpace(values[i])
		}
		items = append(items, label+": "+value)
	}
	return items
}

func listOf(value any) []string {
	switch value := value.(type) {
	case []any:
		out := make([]string, len(value))
		for i, item := range value {
			out[i] = fmt.Sprint(item)
		}
		return out
	case string:
		return strings.Split(value, "\n")
	}
	return nil
}

// stepOf reads a heading level or size step, 1 to 6, or 0.
func stepOf(value any) int {
	var number float64
	switch value := value.(type) {
	case float64:
		number = value
	case string:
		parsed, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return 0
		}
		number = parsed
	default:
		return 0
	}
	if number >= 1 && number <= 6 && number == math.Trunc(number) {
		return int(number)
	}
	return 0
}

func cmpAny(value, fallback any) any {
	if value == nil {
		return fallback
	}
	return value
}

func cssLength(number float64) string {
	return strconv.FormatFloat(number, 'f', -1, 64) + "px"
}

// isDefault reports a value that draws as no value does: the property's default,
// the component's, or nothing.
func isDefault(value any, field viewdoc.PropertySpec, spec viewdoc.ComponentSpec) bool {
	return emptyValue(value) || sameValue(value, field.Default) || sameValue(value, spec.Defaults[field.Key])
}

func sameValue(a, b any) bool { return reflect.DeepEqual(normal(a), normal(b)) }

// normal is a value as JSON reads it, so that a Go default compares with a file's.
func normal(value any) any {
	data, err := json.Marshal(value)
	if err != nil {
		return value
	}
	var out any
	if json.Unmarshal(data, &out) != nil {
		return value
	}
	return out
}

func emptyValue(value any) bool {
	switch value := value.(type) {
	case nil:
		return true
	case string:
		return value == ""
	case bool:
		return !value
	case float64:
		return value == 0
	case []any:
		return len(value) == 0
	case map[string]any:
		return len(value) == 0
	}
	return false
}
