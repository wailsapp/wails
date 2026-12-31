package viewdoc

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Conditional visibility. Every component but a window's root has two Behaviour
// properties, visibleWhen and enabledWhen, each holding one small condition rather
// than code:
//
//	{"source": "tasks", "count": "== 0"}                         how many rows a data-source has
//	{"source": "tasks", "filterBy": "done", "filterValue": "No", "count": "> 0"}
//	{"source": "tasks", "where": "due < today()", "count": "> 0"}
//	{"node": "search", "value": "!= ''"}                          another component's value
//	{"node": "agree", "checked": true}                            a checkbox or switch
//	{"window": "settings", "open": true}                          a view's window being open
//
// The canvas, Preview, a development run and a shipped application all work a
// condition out with Condition.Holds, from the same row counts and control values, and
// apply it with ConditionRuntime, so they cannot disagree. The canvas dims a component
// whose visibleWhen does not hold rather than hiding it.

// The condition properties every component has.
const (
	PropVisibleWhen = "visibleWhen"
	PropEnabledWhen = "enabledWhen"
)

// Condition kinds.
const (
	ConditionRowCount = "count"   // how many rows a data-source has
	ConditionValue    = "value"   // another component's value
	ConditionChecked  = "checked" // a checkbox or switch being ticked
	ConditionWindow   = "window"  // a view's window being open
)

// ConditionFilterOps are the row filters a count condition accepts: a bound table's.
var ConditionFilterOps = []string{"equals", "notEquals", "contains", "greater", "less", "atLeast", "atMost", "empty", "filled"}

// ComparisonOps are the comparisons count and value conditions accept.
var ComparisonOps = []string{"==", "!=", ">", ">=", "<", "<="}

// Condition is a parsed visibleWhen or enabledWhen.
type Condition struct {
	Kind string
	// Source, FilterBy, FilterOp, FilterValue and Where choose the rows a count
	// condition counts, as a bound table's properties of the same names do. Source
	// is a data-source's name, tasks, or a name rows are bound by, tasks.rows.
	Source, FilterBy, FilterOp, FilterValue, Where string
	// Node is the component a value or checked condition reads.
	Node string
	// Window is the view whose window a window condition watches.
	Window string
	// Compare is a count or value condition's comparison.
	Compare Comparison
	// Want is the checked or open state a checked or window condition holds for.
	Want bool
}

// Comparison is an operator and a literal, written "== 0" or `!= ""`.
type Comparison struct {
	Op      string
	Text    string
	Number  float64
	Numeric bool
}

const conditionExample = `a condition is an object such as {"source": "tasks", "count": "== 0"}`

// ParseCondition reads a visibleWhen or enabledWhen value: an object, or the same
// object as JSON text. set is false when value is empty, which means the property is
// not used.
func ParseCondition(value any) (c Condition, set bool, err error) {
	var fields map[string]any
	switch typed := value.(type) {
	case nil:
		return Condition{}, false, nil
	case map[string]any:
		fields = typed
	case string:
		text := strings.TrimSpace(typed)
		if text == "" {
			return Condition{}, false, nil
		}
		if err := json.Unmarshal([]byte(text), &fields); err != nil || fields == nil {
			return Condition{}, true, fmt.Errorf("%s", conditionExample)
		}
	default:
		return Condition{}, true, fmt.Errorf("%s", conditionExample)
	}
	if len(fields) == 0 {
		return Condition{}, false, nil
	}
	text := func(key string) (string, error) {
		raw, ok := fields[key]
		if !ok || raw == nil {
			return "", nil
		}
		switch v := raw.(type) {
		case string:
			return strings.TrimSpace(v), nil
		case float64, bool:
			return fmt.Sprint(v), nil
		}
		return "", fmt.Errorf("%s must be text", key)
	}
	flag := func(key string) (bool, error) {
		raw, ok := fields[key]
		if !ok || raw == nil {
			return true, nil
		}
		switch v := raw.(type) {
		case bool:
			return v, nil
		case string:
			if b, err := strconv.ParseBool(strings.TrimSpace(v)); err == nil {
				return b, nil
			}
		}
		return false, fmt.Errorf("%s must be true or false", key)
	}
	only := func(allowed ...string) error {
		var unknown []string
		for key := range fields {
			if !slices.Contains(allowed, key) {
				unknown = append(unknown, key)
			}
		}
		if len(unknown) == 0 {
			return nil
		}
		sort.Strings(unknown)
		return fmt.Errorf("unknown field %q; this condition takes %s", unknown[0], strings.Join(allowed, ", "))
	}
	var source, node, window string
	if source, err = text("source"); err != nil {
		return c, true, err
	}
	if node, err = text("node"); err != nil {
		return c, true, err
	}
	if window, err = text("window"); err != nil {
		return c, true, err
	}
	chosen := 0
	for _, named := range []string{source, node, window} {
		if named != "" {
			chosen++
		}
	}
	if chosen != 1 {
		return c, true, fmt.Errorf("a condition names one of source (a data-source), node (a component) or window (a view)")
	}
	switch {
	case source != "":
		if err := only("source", "count", "filterBy", "filterOp", "filterValue", "where"); err != nil {
			return c, true, err
		}
		c = Condition{Kind: ConditionRowCount, Source: source}
		for key, into := range map[string]*string{"filterBy": &c.FilterBy, "filterOp": &c.FilterOp, "filterValue": &c.FilterValue, "where": &c.Where} {
			if *into, err = text(key); err != nil {
				return c, true, err
			}
		}
		if c.FilterBy == "" && (c.FilterOp != "" || c.FilterValue != "") {
			return c, true, fmt.Errorf("filterOp and filterValue need filterBy, the field to filter")
		}
		if c.FilterOp != "" && !slices.Contains(ConditionFilterOps, c.FilterOp) {
			return c, true, fmt.Errorf("filterOp %q is not one of %s", c.FilterOp, strings.Join(ConditionFilterOps, ", "))
		}
		raw, ok := fields["count"]
		if !ok || raw == nil {
			return c, true, fmt.Errorf(`a row count condition needs count, such as "== 0" or "> 0"`)
		}
		if c.Compare, err = ParseComparison(raw); err != nil {
			return c, true, fmt.Errorf("count: %w", err)
		}
		if !c.Compare.Numeric {
			return c, true, fmt.Errorf(`count compares with a number, such as "== 0" or "> 0"`)
		}
	case node != "":
		if err := only("node", "value", "checked"); err != nil {
			return c, true, err
		}
		_, hasValue := fields["value"]
		_, hasChecked := fields["checked"]
		if hasValue == hasChecked {
			return c, true, fmt.Errorf(`a component condition sets value (such as "!= ''") or checked (true or false)`)
		}
		if hasChecked {
			c = Condition{Kind: ConditionChecked, Node: node}
			c.Want, err = flag("checked")
			return c, true, err
		}
		c = Condition{Kind: ConditionValue, Node: node}
		if c.Compare, err = ParseComparison(fields["value"]); err != nil {
			return c, true, fmt.Errorf("value: %w", err)
		}
	default:
		if err := only("window", "open"); err != nil {
			return c, true, err
		}
		c = Condition{Kind: ConditionWindow, Window: window}
		c.Want, err = flag("open")
		return c, true, err
	}
	return c, true, nil
}

// ParseComparison reads "== 0", "> 2", `!= ""` or "== 'done'". A bare literal means
// ==, and a number means == that number. Quote text to compare it as text; unquoted
// words are text too.
func ParseComparison(value any) (Comparison, error) {
	switch typed := value.(type) {
	case float64:
		return Comparison{Op: "==", Number: typed, Numeric: true, Text: strconv.FormatFloat(typed, 'f', -1, 64)}, nil
	case bool:
		return Comparison{Op: "==", Text: strconv.FormatBool(typed)}, nil
	case string:
		text := strings.TrimSpace(typed)
		op := "=="
		for _, candidate := range []string{">=", "<=", "==", "!=", ">", "<", "="} {
			if strings.HasPrefix(text, candidate) {
				op, text = candidate, strings.TrimSpace(text[len(candidate):])
				break
			}
		}
		if op == "=" {
			op = "=="
		}
		if text == "" {
			return Comparison{}, fmt.Errorf("%q has no value to compare with; write '' for empty", strings.TrimSpace(typed))
		}
		if len(text) >= 2 && (text[0] == '\'' || text[0] == '"') && text[len(text)-1] == text[0] {
			return Comparison{Op: op, Text: text[1 : len(text)-1]}, nil
		}
		if number, err := strconv.ParseFloat(text, 64); err == nil && !math.IsNaN(number) && !math.IsInf(number, 0) {
			return Comparison{Op: op, Text: text, Number: number, Numeric: true}, nil
		}
		return Comparison{Op: op, Text: text}, nil
	}
	return Comparison{}, fmt.Errorf(`a comparison is text such as "== 0" or "!= ''"`)
}

// String writes the comparison back as ParseComparison reads it.
func (c Comparison) String() string {
	if c.Numeric {
		return c.Op + " " + c.Text
	}
	quote := "'"
	if strings.Contains(c.Text, "'") {
		quote = `"`
	}
	return c.Op + " " + quote + c.Text + quote
}

// holds reports whether left op literal is true. Numbers compare as numbers, also
// when left is text that reads as one; other values compare as text.
func (c Comparison) holds(text string, number float64, numeric bool) bool {
	if c.Numeric && !numeric {
		if parsed, err := strconv.ParseFloat(strings.TrimSpace(text), 64); err == nil {
			number, numeric = parsed, true
		}
	}
	order := 0
	if c.Numeric && numeric {
		switch {
		case number < c.Number:
			order = -1
		case number > c.Number:
			order = 1
		}
	} else {
		order = strings.Compare(strings.TrimSpace(text), c.Text)
	}
	switch c.Op {
	case "==":
		return order == 0
	case "!=":
		return order != 0
	case ">":
		return order > 0
	case ">=":
		return order >= 0
	case "<":
		return order < 0
	case "<=":
		return order <= 0
	}
	return false
}

var negatedOps = map[string]string{"==": "!=", "!=": "==", ">": "<=", ">=": "<", "<": ">=", "<=": ">"}

// Negate is the condition that holds exactly when c does not.
func (c Condition) Negate() Condition {
	switch c.Kind {
	case ConditionRowCount, ConditionValue:
		c.Compare.Op = negatedOps[c.Compare.Op]
	default:
		c.Want = !c.Want
	}
	return c
}

var filterOpWords = map[string]string{"": "is", "equals": "is", "notEquals": "is not", "contains": "contains", "greater": ">", "less": "<", "atLeast": ">=", "atMost": "<="}

// Describe is the condition in words, for the Inspector, the canvas and agents:
// "tasks row count == 0" or "search value != ”".
func (c Condition) Describe() string {
	switch c.Kind {
	case ConditionRowCount:
		filter := ""
		switch {
		case c.FilterBy == "":
		case c.FilterOp == "empty" || c.FilterOp == "filled":
			filter = " where " + c.FilterBy + " is " + c.FilterOp
		default:
			filter = " where " + c.FilterBy + " " + filterOpWords[c.FilterOp] + " '" + c.FilterValue + "'"
		}
		if c.Where != "" {
			filter += " where " + c.Where
		}
		return conditionSource(c.Source) + " row count" + filter + " " + c.Compare.String()
	case ConditionValue:
		return c.Node + " value " + c.Compare.String()
	case ConditionChecked:
		if c.Want {
			return c.Node + " is checked"
		}
		return c.Node + " is not checked"
	case ConditionWindow:
		if c.Want {
			return "window " + c.Window + " is open"
		}
		return "window " + c.Window + " is closed"
	}
	return ""
}

// Map is the condition as a view file keeps it.
func (c Condition) Map() map[string]any {
	switch c.Kind {
	case ConditionRowCount:
		m := map[string]any{"source": c.Source, "count": c.Compare.String()}
		if c.FilterBy != "" {
			m["filterBy"] = c.FilterBy
			if c.FilterOp != "" {
				m["filterOp"] = c.FilterOp
			}
			if c.FilterOp != "empty" && c.FilterOp != "filled" {
				m["filterValue"] = c.FilterValue
			}
		}
		if c.Where != "" {
			m["where"] = c.Where
		}
		return m
	case ConditionValue:
		return map[string]any{"node": c.Node, "value": c.Compare.String()}
	case ConditionChecked:
		return map[string]any{"node": c.Node, "checked": c.Want}
	case ConditionWindow:
		return map[string]any{"window": c.Window, "open": c.Want}
	}
	return nil
}

// ConditionRows is the name a count condition's rows are bound by: tasks.rows for a
// data-source named tasks.
func ConditionRows(source string) string {
	source = strings.TrimSpace(source)
	if source == "" || strings.Contains(source, ".") {
		return source
	}
	return source + ".rows"
}

// conditionSource is a count condition's source as a person names it: tasks.
func conditionSource(source string) string {
	return strings.TrimSuffix(strings.TrimSpace(source), ".rows")
}

// ControlValue is what a value or checked condition reads from a component.
type ControlValue struct {
	Text    string
	Number  float64
	Numeric bool
	Checked bool
}

// CountRows counts the rows that pass a count condition's filter and where, as a
// table with the same properties shows them. eval may be nil, when no where can be
// worked out and every row passes it.
func (c Condition) CountRows(rows RowReader, eval Expressions) int {
	if c.FilterBy == "" && c.Where == "" {
		return rows.Count
	}
	view := TableView{FilterBy: fieldOf(c.FilterBy), FilterOp: c.FilterOp, FilterValue: c.FilterValue, Where: c.Where}
	return len(view.Rows(rows.Count, rows.Field, "", "", eval))
}

// Holds works out c from its input: the row count for a count condition, the
// component's value for a value or checked condition, and whether the window is open
// for a window condition.
func (c Condition) Holds(count int, value ControlValue, open bool) bool {
	switch c.Kind {
	case ConditionRowCount:
		return c.Compare.holds("", float64(count), true)
	case ConditionValue:
		return c.Compare.holds(value.Text, value.Number, value.Numeric)
	case ConditionChecked:
		return value.Checked == c.Want
	case ConditionWindow:
		return open == c.Want
	}
	return true
}

// ConditionBadge is the canvas's note for a component its own condition hides or
// disables now: "Hidden when tasks row count != 0".
func ConditionBadge(c Condition, enabled bool) string {
	if enabled {
		return "Disabled when " + c.Negate().Describe()
	}
	return "Hidden when " + c.Negate().Describe()
}

// NodeCondition is one component's valid visibleWhen or enabledWhen.
type NodeCondition struct {
	Node *Node
	// Property is PropVisibleWhen or PropEnabledWhen.
	Property  string
	Condition Condition
}

// NodeConditions lists a window's valid conditions, in tree order. The root is
// always shown, so a condition on it is not one.
func NodeConditions(window *Window) []NodeCondition {
	var list []NodeCondition
	if window == nil || window.Root == nil {
		return nil
	}
	window.Root.Walk(func(n *Node) bool {
		if n == window.Root {
			return true
		}
		for _, key := range []string{PropVisibleWhen, PropEnabledWhen} {
			if c, set, err := ParseCondition(n.Props[key]); set && err == nil {
				list = append(list, NodeCondition{Node: n, Property: key, Condition: c})
			}
		}
		return true
	})
	return list
}
