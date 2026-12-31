package viewgen

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/expr"
)

// Views name an object's fields and computed values in many places, and spell them as
// a view does or as a heading does: unit price, unit_price, unitPrice and UnitPrice are
// all the field UnitPrice. These are the places, so that a rename can follow a name
// into every one of them and a removal can say where it is still used. The
// compiler reads the same properties (viewdoc's ReadTableView, ReadListView,
// ReadStatView and ReadChartView, and datasource's Arrangement), and a test holds this
// list to theirs.

// nameKind is how a property names fields of the rows its node reads.
type nameKind int

const (
	// oneName is a field: "sortBy": "qty".
	oneName nameKind = iota
	// orderNames is a comma list, each with an optional leading -: "-qty, name".
	orderNames
	// listNames is a list of fields or headings, or one a line: ["Name", "Unit price"].
	listNames
	// anExpression reads fields by name: "where": "qty < reorder_level".
	anExpression
	// keyNames is an object by field: "columnFormats": {"price": "currency"}.
	keyNames
	// setNames is an object by button whose objects are by field, with an expression
	// each: "rowActionsSet": {"done": {"status": "'Done'"}}.
	setNames
	// expressionValues is an object of expressions: "rowActionsShowWhen": {"cancel":
	// "status != 'Cancelled'"}.
	expressionValues
	// itemsOf is a list of objects whose own properties name fields, as items says:
	// "highlight": [{"where": "qty = 0", "tone": "danger"}].
	itemsOf
)

// nameSite is a property that names fields of the rows its node reads.
type nameSite struct {
	prop  string
	kind  nameKind
	items []nameSite
}

// rowNameSites are the properties of each kind of node, by its type, that name fields
// and computed values of the object whose rows it reads. A property that holds an
// object or a list may hold it as JSON text, and is read either way.
var rowNameSites = map[string][]nameSite{
	dataSourceType: {{prop: "order", kind: orderNames}, {prop: "where", kind: anExpression}, {prop: "followsBy", kind: oneName}},
	"table": {
		{prop: "columns", kind: listNames}, {prop: "sortBy", kind: oneName}, {prop: "filterBy", kind: oneName},
		{prop: "rowKey", kind: oneName}, {prop: "where", kind: anExpression}, {prop: "columnFormats", kind: keyNames},
		{prop: "highlight", kind: itemsOf, items: []nameSite{{prop: "where", kind: anExpression}}},
		{prop: "rowActionsSet", kind: setNames}, {prop: "rowActionsShowWhen", kind: expressionValues},
		{prop: "groupBy", kind: oneName}, {prop: "groupTotal", kind: oneName},
	},
	"list": {
		{prop: "itemColumn", kind: oneName}, {prop: "sortBy", kind: oneName}, {prop: "filterBy", kind: oneName},
		{prop: "rowKey", kind: oneName}, {prop: "where", kind: anExpression},
		{prop: "groupBy", kind: oneName}, {prop: "groupTotal", kind: oneName},
	},
	"stat": {
		{prop: "column", kind: oneName}, {prop: "filterBy", kind: oneName}, {prop: "expression", kind: anExpression},
		{prop: "where", kind: anExpression},
	},
	"chart": {
		{prop: "x", kind: oneName}, {prop: "where", kind: anExpression},
		{prop: "series", kind: itemsOf, items: []nameSite{
			{prop: "column", kind: oneName}, {prop: "expression", kind: anExpression}, {prop: "where", kind: anExpression},
		}},
	},
}

// boundMembers are the members of a data-source that a binding follows with one of
// its fields: notes.current.title, notes.choices.status, and the records a reference
// chooses from, enrolments.options.student, which are by the field's name too.
var boundMembers = []string{"current", "choices", "options"}

// viewSpelling is the field a name in a view means, as viewdoc.FieldOf reads it: Unit
// price, unit_price and unitPrice are all unitPrice.
func viewSpelling(name string) string {
	words := strings.FieldsFunc(strings.TrimSpace(name), func(r rune) bool { return r == ' ' || r == '_' || r == '-' })
	var field strings.Builder
	for i, word := range words {
		if i == 0 {
			field.WriteString(dataobject.ViewName(word))
			continue
		}
		runes := []rune(word)
		runes[0] = unicode.ToUpper(runes[0])
		field.WriteString(string(runes))
	}
	return field.String()
}

// headingSpelling is the heading a table gives a field: unitPrice is Unit price.
func headingSpelling(field string) string {
	var out strings.Builder
	for i, r := range field {
		switch {
		case i == 0:
			out.WriteRune(unicode.ToUpper(r))
		case unicode.IsUpper(r):
			out.WriteRune(' ')
			out.WriteRune(unicode.ToLower(r))
		case r == '_':
			out.WriteRune(' ')
		default:
			out.WriteRune(r)
		}
	}
	return out.String()
}

// joinedSpelling writes a view spelling with sep between its words: unit_price.
func joinedSpelling(field string, sep rune) string {
	var out strings.Builder
	for i, r := range field {
		if unicode.IsUpper(r) && i > 0 {
			out.WriteRune(sep)
		}
		out.WriteRune(unicode.ToLower(r))
	}
	return out.String()
}

// aName is a field's or a computed value's names: its Go name and, which stays, its
// ID.
type aName struct {
	goName, id string
}

func (n aName) view() string { return dataobject.ViewName(n.goName) }

// means reports whether a view's name for something is this one. An ID is the one
// name no rename changes, so a name that is only the ID is not this name's to change.
func (n aName) means(written string) bool {
	written = strings.TrimSpace(written)
	if written == "" {
		return false
	}
	return written == n.goName || viewSpelling(written) == n.view()
}

// nameChange is a rename, from one name to another, of a field or a computed value.
type nameChange struct {
	from aName
	to   string // the new Go name
}

// spelled writes the new name the way the old one was written: as Go, as a view, as a
// heading, or with underscores or dashes.
func (c nameChange) spelled(written string) string {
	view := dataobject.ViewName(c.to)
	written = strings.TrimSpace(written)
	switch {
	case written == c.from.goName:
		return c.to
	case written == c.from.view():
		return view
	case strings.Contains(written, " "):
		return headingSpelling(view)
	case strings.Contains(written, "_"):
		return joinedSpelling(view, '_')
	case strings.Contains(written, "-"):
		return joinedSpelling(view, '-')
	}
	return view
}

// heading writes the new name as a table's column was written: a heading such as
// Unit price stays a heading, and a field's name stays one.
func (c nameChange) heading(written string) string {
	written = strings.TrimSpace(written)
	runes := []rune(written)
	if len(runes) > 0 && unicode.IsUpper(runes[0]) && strings.IndexFunc(string(runes[1:]), unicode.IsUpper) < 0 {
		return headingSpelling(dataobject.ViewName(c.to))
	}
	return c.spelled(written)
}

// nameUse is a place a view or a data file names a field or a computed value.
type nameUse struct {
	file, node, property string
	written              string
	// loose is {row...} text in no node that reads rows, in a view with a
	// data-source of the object, which may be this object's or not. broken is a name
	// in an expression that does not parse. A rename leaves either and says so, and a
	// removal counts it.
	loose, broken bool
}

// nameVisit is told each name of an object a view gives, and returns the text to put
// in its place, or false to leave it.
type nameVisit func(use nameUse, written string) (string, bool)

// rowText finds {row.title} in text.
var rowText = regexp.MustCompile(`\{row\.([^{}]+)\}`)

// viewNames walks a view's document, value, and visits every name it gives the fields
// and computed values of an object: those of its data-sources, whose names are
// sources. A node that reads rows of something else is not this object's, and neither
// is the {row...} text inside it. It returns the edits that write what visit gave.
func viewNames(file string, value any, object string, sources map[string]bool, visit nameVisit) jsonEdits {
	var edits jsonEdits
	own := hasSourceOf(value, object)
	var walk func(value any, path jsonPath, rows string)
	walk = func(value any, path jsonPath, rows string) {
		switch typed := value.(type) {
		case []any:
			for i, item := range typed {
				walk(item, path.with(i), rows)
			}
			return
		case map[string]any:
			id, isNode := typed["id"].(string)
			kind, typedNode := typed["type"].(string)
			if !isNode || !typedNode {
				for key, item := range typed {
					walk(item, path.with(key), rows)
				}
				return
			}
			props, _ := typed["props"].(map[string]any)
			reads := nodeRows(kind, props, typed["bindings"], object, sources)
			if reads != "" {
				rows = reads
			}
			if reads == object {
				for _, site := range rowNameSites[kind] {
					if raw, ok := props[site.prop]; ok {
						nodeSite(&edits, file, id, site, raw, path.with("props", site.prop), visit)
					}
				}
			}
			for key, prop := range props {
				switch rows {
				case object:
					if reads == object && slices.ContainsFunc(rowNameSites[kind], func(site nameSite) bool { return site.prop == key }) {
						// nodeSite visits it: {row...} in an expression's quotes is text it
						// compares, and is left, and a highlight's label is a template.
						break
					}
					rowTexts(&edits, nameUse{file: file, node: id, property: key}, prop, path.with("props", key), visit)
				case "":
					if own {
						rowTexts(&edits, nameUse{file: file, node: id, property: key, loose: true}, prop, path.with("props", key), visit)
					}
				}
				walk(prop, path.with("props", key), rows)
			}
			if bindings, ok := typed["bindings"].(map[string]any); ok {
				for target, raw := range bindings {
					binding, _ := raw.(map[string]any)
					source, _ := binding["source"].(string)
					parts := strings.Split(source, ".")
					if len(parts) != 3 || !sources[parts[0]] || !slices.Contains(boundMembers, parts[1]) {
						continue
					}
					use := nameUse{file: file, node: id, property: "bindings." + target, written: parts[2]}
					if text, ok := visit(use, parts[2]); ok {
						edits.value(path.with("bindings", target, "source"), parts[0]+"."+parts[1]+"."+text)
					}
				}
			}
			if children, ok := typed["children"].([]any); ok {
				for i, child := range children {
					walk(child, path.with("children", i), rows)
				}
			}
			for key, item := range typed {
				if key != "children" && key != "props" && key != "bindings" {
					walk(item, path.with(key), rows)
				}
			}
		}
	}
	walk(value, nil, "")
	return edits
}

// hasSourceOf reports whether a view has a data-source of the object.
func hasSourceOf(value any, object string) bool {
	switch typed := value.(type) {
	case []any:
		return slices.ContainsFunc(typed, func(item any) bool { return hasSourceOf(item, object) })
	case map[string]any:
		if kind, _ := typed["type"].(string); kind == dataSourceType {
			if props, _ := typed["props"].(map[string]any); props != nil && props["object"] == object {
				return true
			}
		}
		for _, item := range typed {
			if hasSourceOf(item, object) {
				return true
			}
		}
	}
	return false
}

// nodeRows is the object whose rows a node reads: a data-source's own, or that of the
// data-source its rows are bound to. It is "-" for rows of something else, and ""
// for a node that reads no rows.
func nodeRows(kind string, props map[string]any, bindings any, object string, sources map[string]bool) string {
	if kind == dataSourceType {
		if named, _ := props["object"].(string); named == object {
			return object
		}
		return "-"
	}
	all, _ := bindings.(map[string]any)
	reads := ""
	for _, target := range sortedKeys(all) {
		binding, _ := all[target].(map[string]any)
		source, _ := binding["source"].(string)
		name, member, _ := strings.Cut(source, ".")
		switch {
		case member == "rows" && sources[name]:
			return object
		case target == "rows" && source != "", member == "rows":
			reads = "-"
		}
	}
	return reads
}

// nodeSite visits the names one property of a node gives.
func nodeSite(edits *jsonEdits, file, node string, site nameSite, raw any, path jsonPath, visit nameVisit) {
	use := nameUse{file: file, node: node, property: site.prop}
	if text, isText := raw.(string); isText && site.kind >= keyNames {
		// An object or a list given as JSON text.
		trimmed := strings.TrimSpace(text)
		if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
			if updated, changed := editJSONText(text, func(value any, inner *jsonEdits) {
				structuredSite(inner, use, site, value, nil, visit)
			}); changed {
				edits.value(path, updated)
			}
		}
		return
	}
	switch site.kind {
	case oneName:
		if text, ok := raw.(string); ok {
			use.written = text
			if updated, ok := visit(use, text); ok {
				edits.value(path, updated)
			}
		}
	case orderNames:
		if text, ok := raw.(string); ok {
			if updated, changed := orderRenamed(use, text, visit); changed {
				edits.value(path, updated)
			}
		}
	case listNames:
		switch typed := raw.(type) {
		case string:
			lines := strings.Split(typed, "\n")
			changed := false
			for i, line := range lines {
				use.written = line
				if updated, ok := visit(use, line); ok {
					lines[i], changed = updated, true
				}
			}
			if changed {
				edits.value(path, strings.Join(lines, "\n"))
			}
		case []any:
			for i, item := range typed {
				if text, ok := item.(string); ok {
					use.written = text
					if updated, ok := visit(use, text); ok {
						edits.value(path.with(i), updated)
					}
				}
			}
		}
	case anExpression:
		if text, ok := raw.(string); ok {
			if updated, changed := expressionRenamed(use, text, visit); changed {
				edits.value(path, updated)
			}
		}
	default:
		structuredSite(edits, use, site, raw, path, visit)
	}
}

// structuredSite visits the names of a property that is an object or a list.
func structuredSite(edits *jsonEdits, use nameUse, site nameSite, raw any, path jsonPath, visit nameVisit) {
	switch site.kind {
	case keyNames:
		object, _ := raw.(map[string]any)
		for key := range object {
			use.written = key
			if updated, ok := visit(use, key); ok {
				edits.key(path, key, updated)
			}
		}
	case setNames:
		buttons, _ := raw.(map[string]any)
		for button, writes := range buttons {
			fields, _ := writes.(map[string]any)
			for field, value := range fields {
				use.written = field
				if updated, ok := visit(use, field); ok {
					edits.key(path.with(button), field, updated)
				}
				if text, ok := value.(string); ok {
					if updated, changed := expressionRenamed(use, text, visit); changed {
						edits.value(path.with(button, field), updated)
					}
				}
			}
		}
	case expressionValues:
		conditions, _ := raw.(map[string]any)
		for key, value := range conditions {
			if text, ok := value.(string); ok {
				if updated, changed := expressionRenamed(use, text, visit); changed {
					edits.value(path.with(key), updated)
				}
			}
		}
	case itemsOf:
		items, _ := raw.([]any)
		for i, item := range items {
			fields, _ := item.(map[string]any)
			for _, inner := range site.items {
				if value, ok := fields[inner.prop]; ok {
					nested := use
					nested.property = use.property + "." + inner.prop
					nodeSite(edits, nested.file, nested.node, nameSite{prop: nested.property, kind: inner.kind}, value, path.with(i, inner.prop), visit)
				}
			}
			// The rest of an item, a highlight's label, may show the row's fields.
			for key, value := range fields {
				if !slices.ContainsFunc(site.items, func(inner nameSite) bool { return inner.prop == key }) {
					rowTexts(edits, use, value, path.with(i, key), visit)
				}
			}
		}
	}
}

// orderRenamed visits each name of a comma list, keeping a leading - and the spaces.
func orderRenamed(use nameUse, text string, visit nameVisit) (string, bool) {
	parts := strings.Split(text, ",")
	changed := false
	for i, part := range parts {
		trimmed := strings.TrimSpace(part)
		descending := strings.HasPrefix(trimmed, "-")
		name := strings.TrimPrefix(trimmed, "-")
		if name == "" {
			continue
		}
		use.written = name
		updated, ok := visit(use, name)
		if !ok {
			continue
		}
		if descending {
			updated = "-" + updated
		}
		lead := part[:strings.Index(part, trimmed)]
		parts[i] = lead + updated + part[len(lead)+len(trimmed):]
		changed = true
	}
	return strings.Join(parts, ","), changed
}

// expressionRenamed visits each name an expression reads from its row, found by
// parsing it, so that text in quotes, a function's name and a name read inside a
// total of another table are left alone.
func expressionRenamed(use nameUse, text string, visit nameVisit) (string, bool) {
	if strings.TrimSpace(text) == "" {
		return text, false
	}
	if _, err := expr.Parse(text); err != nil {
		// What a broken expression reads is a guess, so it is left as it is, and a
		// name in it that may be this one is said.
		use.broken = true
		_, _ = expr.Rewrite(text, func(path []string) (string, bool) {
			if len(path) == 2 && strings.EqualFold(path[0], "row") {
				path = path[1:]
			}
			if len(path) == 1 {
				use.written = path[0]
				visit(use, path[0])
			}
			return "", false
		})
		return text, false
	}
	updated, err := expr.RewriteUses(text, func(name expr.NameUse) (string, bool) {
		if len(name.Totals) > 0 || name.Table {
			return "", false
		}
		path := name.Path
		prefix := ""
		if len(path) == 2 && strings.EqualFold(path[0], "row") {
			prefix, path = path[0]+".", path[1:]
		}
		if len(path) != 1 || strings.EqualFold(path[0], "now") {
			return "", false
		}
		use.written = path[0]
		renamed, ok := visit(use, path[0])
		if !ok {
			return "", false
		}
		return prefix + renamed, true
	})
	if err != nil {
		return text, false
	}
	return updated, updated != text
}

// rowTexts visits the {row.title} names in a property's text, at any depth.
func rowTexts(edits *jsonEdits, use nameUse, value any, path jsonPath, visit nameVisit) {
	switch typed := value.(type) {
	case string:
		if !strings.Contains(typed, "{row.") {
			return
		}
		changed := false
		updated := rowText.ReplaceAllStringFunc(typed, func(found string) string {
			name := found[len("{row.") : len(found)-1]
			use.written = name
			renamed, ok := visit(use, name)
			if !ok || use.loose {
				return found
			}
			changed = true
			return "{row." + renamed + "}"
		})
		if changed {
			edits.value(path, updated)
		}
	case []any:
		for i, item := range typed {
			rowTexts(edits, use, item, path.with(i), visit)
		}
	case map[string]any:
		for inner, item := range typed {
			rowTexts(edits, use, item, path.with(inner), visit)
		}
	}
}

// decodeView reads a view's document for viewNames.
func decodeView(data []byte) (any, bool) {
	var value any
	if json.Unmarshal(data, &value) != nil {
		return nil, false
	}
	return value, true
}
