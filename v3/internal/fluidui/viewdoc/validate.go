package viewdoc

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/hints"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// ComponentTypes lists every component a file can name.
func ComponentTypes() []string {
	names := make([]string, 0, len(componentCatalog)+len(projectComponents))
	for _, spec := range Components() {
		names = append(names, spec.Type)
	}
	return names
}

// ValidateNode reports what a running application would ignore or misread in a
// built-in node: a property the component does not have, a value it would not
// honour, and a style it does not understand. A project component's use is
// checked by ExpandAll, and the type of a node by the caller.
func ValidateNode(n *Node) []Issue {
	return validateWhole(n, nil)
}

// ValidateRowNode is ValidateNode for a node of a list's row template. A value that
// names a field of the row, as {row.status}, is checked when a row fills it in: see
// RowValueIssues.
func ValidateRowNode(n *Node) []Issue {
	return validateWhole(n, func(value string) bool { return strings.Contains(value, rowOpen) })
}

func validateWhole(n *Node, filled func(string) bool) []Issue {
	issues := append(nodeKeyIssues(n), validateNode(n, filled)...)
	inside := map[string]bool{}
	n.Walk(func(node *Node) bool {
		inside[node.ID] = node != n
		return true
	})
	return append(issues, validateMotion(n, func(id string) bool { return inside[id] })...)
}

// The keys kept in Extra that mean something, beside the ones the model decodes.
// Constructor writes the project and window ones itself, and keeps them all
// whether or not a running view reads them.
var (
	projectExtraKeys = []string{"requires", "theme", "config", "services", "events", "rules", "menus", "database"}
	windowExtraKeys  = []string{"kind", "main", "minWidth", "minHeight", "hidden", "frameless", "alwaysOnTop", "resizable",
		"centered", "modal", "hideOnClose", "transparent", "disableMinimise", "disableMaximise"}
	nodeExtraKeys = []string{"bindings", "events", "with", EmitsKey, MotionKey}
)

// ValidateProject reports the keys of a project file and its windows that nothing
// reads, for the keys of nodes see ValidateNode. Extra keeps them, so a save cannot
// lose them, and they are notes so that a file from a newer tool still loads. A
// node's key is an error, like its properties, because a misspelt one loses
// something the view visibly asks for.
func ValidateProject(project *Project) []Issue {
	var issues []Issue
	for _, message := range unknownKeys(project.Extra, "project", projectKeys, projectExtraKeys) {
		issues = append(issues, Issue{Message: message, Note: true})
	}
	for _, window := range project.Windows {
		if window == nil {
			continue
		}
		for _, message := range unknownKeys(window.Extra, "window", windowKeys, windowExtraKeys) {
			issues = append(issues, Issue{Message: fmt.Sprintf("window %q: %s", window.ID, message), Note: true})
		}
	}
	return issues
}

func nodeKeyIssues(n *Node) []Issue {
	var issues []Issue
	for _, message := range unknownKeys(n.Extra, "node", nodeKeys, nodeExtraKeys) {
		issues = append(issues, Issue{NodeID: n.ID, Message: message})
	}
	return issues
}

func unknownKeys(extra map[string]json.RawMessage, kind string, fields, known []string) []string {
	valid := slices.Concat(fields, known)
	var messages []string
	for _, key := range sortedStringKeys(extra) {
		if slices.Contains(known, key) {
			continue
		}
		hint := hints.DidYouMean(key, valid)
		if hint == "" {
			hint = "; use " + strings.Join(valid, ", ")
		}
		messages = append(messages, fmt.Sprintf("%q is not a %s key%s", key, kind, hint))
	}
	return messages
}

// validateNode leaves alone a value that filled says is filled in later: a
// {reference} in a component, whose values are only known where it is used, and a
// {row.field} in a row template.
func validateNode(n *Node, filled func(string) bool) []Issue {
	var issues []Issue
	report := func(property, format string, args ...any) {
		issues = append(issues, Issue{NodeID: n.ID, Property: property, Message: fmt.Sprintf(format, args...)})
	}
	for _, key := range sortedStringKeys(n.Style) {
		if filled != nil && filled(n.Style[key]) {
			continue
		}
		if message := styleProblem(n.Type, key, n.Style[key]); message != "" {
			report(key, "%s", message)
		} else if note := mutedBackgroundNote(key, n.Style[key]); note != "" {
			issues = append(issues, Issue{NodeID: n.ID, Property: key, Message: note, Note: true})
		}
	}
	spec, known := componentByType[n.Type]
	if !known {
		return issues
	}
	for _, key := range sortedStringKeys(n.Props) {
		value := n.Props[key]
		index := slices.IndexFunc(spec.Props, func(field PropertySpec) bool { return field.Key == key })
		if index < 0 {
			report(key, "%s", unknownProperty(spec, key))
			continue
		}
		if text, ok := value.(string); ok && filled != nil && filled(text) {
			continue
		}
		field := spec.Props[index]
		if reason, ignored := RuntimeIgnored(n.Type, key); ignored {
			if !sameValue(value, field.Default) && !sameValue(value, spec.Defaults[key]) && !empty(value) {
				report(key, "not available in view files: %s", reason)
			}
			continue
		}
		if message := valueProblem(n.Type, field, value); message != "" {
			report(key, "%s", message)
		}
	}
	return append(issues, UnboundRowsIssues(n)...) // table_bound.go
}

func empty(value any) bool { return value == nil || value == "" }

func sameValue(a, b any) bool { return reflect.DeepEqual(cloneValue(a), cloneValue(b)) }

func unknownProperty(spec ComponentSpec, key string) string {
	offered := RuntimeProps(spec)
	names := make([]string, len(offered))
	for i, field := range offered {
		names[i] = field.Key
	}
	if said, ok := nodeKeyProblem(key, names); ok {
		return said
	}
	if hint := hints.DidYouMean(key, names); hint != "" {
		return "unknown property" + hint
	}
	if len(names) == 0 {
		return "unknown property; a " + spec.Type + " has no properties"
	}
	return "unknown property; a " + spec.Type + " has " + strings.Join(names, ", ")
}

// valueProblem says what is wrong with a value for a catalogue property.
func valueProblem(typeName string, field PropertySpec, value any) string {
	if empty(value) {
		return "" // Unset: the component uses its default.
	}
	if typeName == "grid" && field.Key == GridColumnWidths {
		return columnWidthsProblem(value) // grid_columns.go: text or a list of numbers
	}
	switch field.Type {
	case "bool":
		if _, ok := value.(bool); !ok {
			return "must be true or false, not " + describe(value)
		}
	case "number":
		return numberProblem(field, value)
	case "string", "text", "url", "dbtable":
		if _, ok := value.(string); !ok {
			return "must be text, not " + describe(value)
		}
	case "select":
		return optionProblem(typeName, field, value)
	case "icon":
		return iconProblem(value)
	case "color":
		text, ok := value.(string)
		if !ok {
			return "must be a colour as text, not " + describe(value)
		}
		return colorProblem(text)
	case "css":
		return cssProblem(field, value)
	case "list":
		if message, ours := tableViewProblem(typeName, field.Key, value); ours { // table_view.go
			return message
		}
		return listProblem(value)
	case "json":
		if message, ours := tableViewProblem(typeName, field.Key, value); ours { // table_view.go
			return message
		}
		if message, ours := conditionProblem(field.Key, value); ours { // conditions_build.go
			return message
		}
		return rowsProblem(value)
	}
	return ""
}

// describe names a JSON value in a message.
func describe(value any) string {
	switch typed := value.(type) {
	case string:
		return fmt.Sprintf("the text %q", typed)
	case bool:
		return strconv.FormatBool(typed)
	case []any, []string:
		return "a list"
	case map[string]any:
		return "an object"
	}
	return fmt.Sprintf("the number %v", value)
}

func numeric(value any) (float64, bool) {
	kind := reflect.ValueOf(value)
	switch {
	case kind.CanFloat():
		return kind.Float(), true
	case kind.CanInt():
		return float64(kind.Int()), true
	}
	return 0, false
}

func numberProblem(field PropertySpec, value any) string {
	number, ok := numeric(value)
	if !ok {
		return "must be a number, not " + describe(value)
	}
	label := strconv.FormatFloat(number, 'f', -1, 64)
	switch {
	case field.Min != nil && field.Max != nil && (number < *field.Min || number > *field.Max):
		return fmt.Sprintf("must be from %v to %v, not %s", *field.Min, *field.Max, label)
	case field.Min != nil && number < *field.Min:
		return fmt.Sprintf("must be at least %v, not %s", *field.Min, label)
	case field.Max != nil && number > *field.Max:
		return fmt.Sprintf("must be at most %v, not %s", *field.Max, label)
	}
	return ""
}

func optionProblem(typeName string, field PropertySpec, value any) string {
	switch value.(type) {
	case []any, []string, map[string]any, bool:
		return "must be one of " + strings.Join(field.Options, ", ") + ", not " + describe(value)
	}
	text := fmt.Sprint(value)
	offered := RuntimeOptions(typeName, field)
	if slices.Contains(offered, text) {
		return ""
	}
	if reason, ignored := runtimeIgnoredOptions[typeName][field.Key][text]; ignored {
		return fmt.Sprintf("%q is not available in view files: %s; use one of %s", text, reason, strings.Join(offered, ", "))
	}
	return fmt.Sprintf("invalid value %q; use one of %s%s", text, strings.Join(offered, ", "), hints.DidYouMean(text, offered))
}

func iconProblem(value any) string {
	name, ok := value.(string)
	if !ok {
		return "must be an icon name, not " + describe(value)
	}
	if renderIcon(name).Valid() {
		return ""
	}
	names := IconNames()
	nearest := hints.Nearest(name, names)
	if nearest == "" {
		nearest = hints.NearestWords(name, names)
	}
	if nearest == "" {
		return fmt.Sprintf("unknown icon %q; wails3 edit list shows every icon", name)
	}
	return fmt.Sprintf("unknown icon %q; did you mean %s?", name, nearest)
}

// IconNames lists every icon a view can name, in order.
func IconNames() []string {
	var names []string
	for icon := range lucide.All() {
		names = append(names, icon.Name())
	}
	slices.Sort(names)
	return names
}

// cssProblem checks the lengths a component reads. Spacing has no percentage,
// because the compiler resolves it to pixels.
func cssProblem(field PropertySpec, value any) string {
	text, ok := value.(string)
	if !ok {
		return `must be text such as "16px", not ` + describe(value)
	}
	switch field.Key {
	case "padding":
		return edgesProblem(text, false)
	case "width", "height":
		return lengthProblem(text)
	}
	return pixelsProblem(text)
}

func lengthProblem(value string) string {
	if length, ok := parseLength(value); !ok || length.Value < 0 {
		return fmt.Sprintf(`%q is not a length; use a value such as 16px, 1rem, 50%% or auto`, value)
	}
	return ""
}

func pixelsProblem(value string) string {
	if length, ok := parseLength(value); !ok || length.Unit != fluidui.PixelLength {
		return fmt.Sprintf(`%q is not a size; use a value such as 16px or 1rem`, value)
	}
	return ""
}

func edgesProblem(value string, auto bool) string {
	parts := strings.Fields(value)
	if len(parts) > 4 {
		return fmt.Sprintf("%q has too many values; use one to four sizes", value)
	}
	for _, part := range parts {
		if part == "auto" && auto {
			continue
		}
		if message := pixelsProblem(part); message != "" {
			return message
		}
	}
	return ""
}

func listProblem(value any) string {
	switch typed := value.(type) {
	case string, []string:
	case []any:
		for i, item := range typed {
			if _, ok := item.(string); !ok {
				return fmt.Sprintf("entry %d must be text, not %s", i+1, describe(item))
			}
		}
	default:
		return "must be a list of text, not " + describe(value)
	}
	return ""
}

func rowsProblem(value any) string {
	rows, ok := value.([]any)
	if !ok {
		return "must be a list of rows, not " + describe(value)
	}
	for i, row := range rows {
		switch row.(type) {
		case []any, []string, string, map[string]any:
		default:
			return fmt.Sprintf("row %d must be a list of cells, not %s", i+1, describe(row))
		}
	}
	return ""
}

var (
	alignValues   = []string{"start", "flex-start", "end", "flex-end", "center", "stretch", "baseline"}
	justifyValues = []string{"start", "flex-start", "end", "flex-end", "center", "between", "space-between", "around", "space-around", "evenly", "space-evenly"}
	weightValues  = []string{"normal", "medium", "semibold", "bold", "100", "200", "300", "400", "500", "600", "700", "800", "900"}
)

// styleProblem says what the compiler would ignore or misread in a style.
func styleProblem(typeName, key, value string) string {
	switch key {
	case "width", "height", "min-width", "min-height", "max-width", "max-height", "flex-basis":
		return lengthProblem(value)
	case "padding":
		return edgesProblem(value, false)
	case "margin":
		return edgesProblem(value, true)
	case "margin-top", "margin-right", "margin-bottom", "margin-left", "padding-top", "padding-right", "padding-bottom", "padding-left",
		"gap", "row-gap", "column-gap", "font-size", "border-width", "border-radius":
		return pixelsProblem(value)
	case "opacity", "flex-grow", "flex-shrink":
		if _, err := strconv.ParseFloat(strings.TrimSpace(value), 64); err != nil {
			return fmt.Sprintf("%q is not a number", value)
		}
	case "align-self", "align-items":
		return choiceProblem(value, alignValues)
	case "justify-content":
		return choiceProblem(value, justifyValues)
	case "flex-direction":
		return choiceProblem(value, []string{"row", "column", "row-reverse", "column-reverse"})
	case "flex-wrap":
		return choiceProblem(value, []string{"nowrap", "wrap", "wrap-reverse"})
	case "font-weight":
		return choiceProblem(value, weightValues)
	case "text-align":
		return choiceProblem(value, []string{"left", "center", "right"})
	case "overflow":
		return overflowProblem(typeName, value)
	case "background":
		return backgroundProblem(typeName, value)
	case "background-size":
		return backgroundSizeProblem(value)
	case "background-repeat":
		return choiceProblem(value, []string{"repeat", "no-repeat", "repeat-x", "repeat-y"})
	case "background-position":
		return backgroundPositionProblem(value)
	case "background-color", "color", "border-color":
		return colorProblem(value)
	case "border":
		parts := strings.Fields(value)
		if value == "none" {
			return ""
		}
		if len(parts) < 3 || pixelsProblem(parts[0]) != "" {
			return fmt.Sprintf(`%q is not a border; use a value such as "1px solid #cccccc" or none`, value)
		}
		if _, ok := parseColor(strings.Join(parts[2:], " "), fluidui.Theme{}); !ok {
			return fmt.Sprintf("%q has no colour the renderer can read", value)
		}
	case "box-shadow":
		if _, ok := parseShadows(value, fluidui.Theme{}); !ok && value != "none" {
			return fmt.Sprintf(`%q is not a shadow; use a value such as "0 2px 8px #00000022"`, value)
		}
	case "flex":
	default:
		return "unknown style property" + styleHint(key)
	}
	return ""
}

// overflowProblem allows what clips a container's children to its corners. A scroll area
// clips what it holds anyway, whatever this says.
func overflowProblem(typeName, value string) string {
	if typeName == "scroll" || value == "visible" {
		return ""
	}
	if !slices.Contains(overflowValues, value) {
		return fmt.Sprintf("%q is not drawn; use hidden to clip children to the corners, or a Scroll area to scroll them", value)
	}
	if spec, known := Component(typeName); known && !spec.Container {
		return "only a component with children has anything to clip"
	}
	return ""
}

func choiceProblem(value string, valid []string) string {
	if slices.Contains(valid, value) {
		return ""
	}
	return fmt.Sprintf("invalid value %q; use one of %s%s", value, strings.Join(valid, ", "), hints.DidYouMean(value, valid))
}

// CheckComponent reports the mistakes inside a component definition, so one that
// no view uses yet is still checked. Values naming its properties are checked
// where it is used. The receiver holds the project's other components.
func (c ProjectComponents) CheckComponent(component *ProjectComponent) []Issue {
	var issues []Issue
	component.Root.Walk(func(node *Node) bool {
		named := *node
		if named.ID == "" {
			named.ID = node.Type
		}
		issues = append(issues, nodeKeyIssues(&named)...)
		if node.Type == slotType {
			return true
		}
		if inner, project := c[node.Type]; project {
			for _, key := range sortedStringKeys(node.Props) {
				if !inner.declares(key) {
					issues = append(issues, Issue{NodeID: named.ID, Property: key, Message: fmt.Sprintf("component %q has no property %q%s", inner.Type, key, hints.DidYouMean(key, inner.propertyNames()))})
				}
			}
			return true
		}
		if _, known := componentByType[node.Type]; !known {
			issues = append(issues, Issue{NodeID: named.ID, Property: "type", Message: fmt.Sprintf("unknown component %q%s", node.Type, ComponentTypeHint(node.Type, sortedStringKeys(c)...))})
			return true
		}
		if !RuntimeSupported(node.Type) {
			issues = append(issues, Issue{NodeID: named.ID, Message: fmt.Sprintf("component %q is not supported at runtime: %s", node.Type, RuntimeProblem(node.Type))})
		}
		issues = append(issues, validateNode(&named, reference.MatchString)...)
		return true
	})
	return issues
}

func (c *ProjectComponent) propertyNames() []string {
	names := make([]string, len(c.Props))
	for i, property := range c.Props {
		names[i] = property.Name
	}
	return names
}
