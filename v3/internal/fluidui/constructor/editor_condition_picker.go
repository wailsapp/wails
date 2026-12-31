package constructor

import (
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A component's Visible when and Enabled when are chosen in the Inspector rather than
// typed as JSON: what the condition reads, chosen from what the window has, then how
// it compares. Each choice writes the condition as viewdoc.Condition.Map gives it,
// which is what an agent writes with wails_view_write, so a person and an agent make
// the same file. A condition the pickers cannot read is left as JSON to put right.

// The kinds a condition picker offers, in its menu's order.
var conditionKinds = []struct{ kind, label string }{
	{"", "Always"},
	{viewdoc.ConditionRowCount, "Rows of a data-source"},
	{viewdoc.ConditionValue, "A component's value"},
	{viewdoc.ConditionChecked, "A box is ticked"},
	{viewdoc.ConditionWindow, "A window is open"},
}

// conditionFilterWords say a count condition's filters in the menu.
var conditionFilterWords = map[string]string{
	"": "is", "equals": "is", "notEquals": "is not", "contains": "contains", "greater": "is more than",
	"less": "is less than", "atLeast": "is at least", "atMost": "is at most", "empty": "is empty", "filled": "is filled in",
}

// conditionCompareWords say a comparison in the menu.
var conditionCompareWords = map[string]string{"==": "is", "!=": "is not", ">": "is more than", ">=": "is at least", "<": "is less than", "<=": "is at most"}

// conditionWidgets is the picker for one of a component's conditions, key being
// visibleWhen or enabledWhen.
func (e *Editor) conditionWidgets(parent string, node *viewdoc.Node, spec viewdoc.PropertySpec, value any, y *float64, width float64) []*fluidui.Widget {
	c, set, err := viewdoc.ParseCondition(value)
	if err != nil {
		return nil // the JSON field shows it, and validation says what is wrong
	}
	id := "property:" + spec.Key
	nodeID, key, locked := node.ID, spec.Key, e.Document.IsLocked(node.ID)
	choices := e.conditionChoices(node)
	defs := []*fluidui.Widget{{ID: id + ":kind:label", Parent: parent, Kind: fluidui.TextKind, Text: spec.Label, Tooltip: spec.Help, Size: 11, Weight: 500, Flex: absolute(0, *y, width, 18)}}
	*y += 21
	write := func(label string, next *viewdoc.Condition) error {
		return e.Document.Update(nodeID, label+" "+spec.Label, func(n *viewdoc.Node) {
			if next == nil {
				delete(n.Props, key)
				return
			}
			if n.Props == nil {
				n.Props = map[string]any{}
			}
			n.Props[key] = next.Map()
		})
	}
	kind := ""
	if set {
		kind = c.Kind
	}
	var kinds []fluidui.SelectOption
	for _, k := range conditionKinds {
		if k.kind == kind || choices.offers(k.kind) {
			kinds = append(kinds, fluidui.SelectOption{Value: nameChoice(k.kind), Label: k.label})
		}
	}
	defs = append(defs, e.bindingSelect(parent, id+":kind", nameChoice(kind), "Always", kinds, locked, width, y, func(chosen string) error {
		if chosen == kind {
			return nil
		}
		if chosen == "" {
			return write("Clear", nil)
		}
		start := choices.start(chosen, nodeID)
		return write("Set", &start)
	}))
	if !set {
		return defs
	}
	text := func(suffix, label, current, placeholder string, apply func(string) error) {
		e.addBindingLabel(&defs, parent, id+":"+suffix, label, width, y)
		field := &fluidui.Widget{ID: id + ":" + suffix, Parent: parent, Kind: fluidui.InputKind, Text: current, Placeholder: placeholder, Disabled: locked, Flex: absolute(0, *y, width, 32)}
		field.OnEvent = func(ev fluidui.Event) {
			if ev.Type == fluidui.Change {
				e.report(apply(strings.TrimSpace(fmt.Sprint(ev.Value))))
				e.inspectorFocus, e.inspectorDirty = field.ID, true
			}
		}
		named(field, spec.Label+", "+label) // Visible when and Enabled when each have one
		defs = append(defs, field)
		*y += 38
	}
	menu := func(suffix, label, current, placeholder string, options []fluidui.SelectOption, apply func(string) error) {
		e.addBindingLabel(&defs, parent, id+":"+suffix, label, width, y)
		picker := e.bindingSelect(parent, id+":"+suffix, nameChoice(current), placeholder, options, locked, width, y, apply)
		named(picker, spec.Label+", "+label)
		defs = append(defs, picker)
	}
	switch c.Kind {
	case viewdoc.ConditionRowCount:
		source := strings.TrimSuffix(c.Source, ".rows")
		menu("source", "Data-source", source, "Choose a data-source", nameOptions("Choose a data-source", choices.sources, source, missing), func(chosen string) error {
			next := c
			next.Source, next.FilterBy, next.FilterOp, next.FilterValue = chosen, "", "", ""
			return write("Change", &next)
		})
		fields := choices.fields[source]
		menu("filter-by", "Only rows whose", c.FilterBy, "Every row", nameOptions("Every row", fields, c.FilterBy, missing), func(chosen string) error {
			next := c
			next.FilterBy = chosen
			if chosen == "" {
				next.FilterOp, next.FilterValue = "", ""
			}
			return write("Change", &next)
		})
		if c.FilterBy != "" {
			var ops []fluidui.SelectOption
			for _, op := range viewdoc.ConditionFilterOps {
				ops = append(ops, fluidui.SelectOption{Value: op, Label: conditionFilterWords[op]})
			}
			op := c.FilterOp
			if op == "" {
				op = "equals"
			}
			menu("filter-op", c.FilterBy, op, "is", ops, func(chosen string) error {
				next := c
				next.FilterOp = chosen
				return write("Change", &next)
			})
			if op != "empty" && op != "filled" {
				text("filter-value", "Value", c.FilterValue, "Open", func(typed string) error {
					next := c
					next.FilterValue = typed
					return write("Change", &next)
				})
			}
		}
		text("where", "And where", c.Where, "due < today()", func(typed string) error {
			next := c
			next.Where = typed
			return write("Change", &next)
		})
		e.comparisonWidgets(&defs, parent, id, spec.Label, "How many", c.Compare, true, locked, width, y, func(compare viewdoc.Comparison) error {
			next := c
			next.Compare = compare
			return write("Change", &next)
		})
	case viewdoc.ConditionValue, viewdoc.ConditionChecked:
		options := choices.components
		if c.Kind == viewdoc.ConditionChecked {
			options = choices.boxes
		}
		menu("node", "Component", c.Node, "Choose a component", componentOptions(options, c.Node), func(chosen string) error {
			next := c
			next.Node = chosen
			return write("Change", &next)
		})
		if c.Kind == viewdoc.ConditionChecked {
			menu("checked", "When it is", fmt.Sprint(c.Want), "ticked", []fluidui.SelectOption{{Value: "true", Label: "ticked"}, {Value: "false", Label: "not ticked"}}, func(chosen string) error {
				next := c
				next.Want = chosen == "true"
				return write("Change", &next)
			})
			break
		}
		e.comparisonWidgets(&defs, parent, id, spec.Label, "Its value", c.Compare, false, locked, width, y, func(compare viewdoc.Comparison) error {
			next := c
			next.Compare = compare
			return write("Change", &next)
		})
	case viewdoc.ConditionWindow:
		menu("window", "Window of", c.Window, "Choose a view", nameOptions("Choose a view", choices.views, c.Window, missing), func(chosen string) error {
			next := c
			next.Window = chosen
			return write("Change", &next)
		})
		menu("open", "When it is", fmt.Sprint(c.Want), "open", []fluidui.SelectOption{{Value: "true", Label: "open"}, {Value: "false", Label: "closed"}}, func(chosen string) error {
			next := c
			next.Want = chosen == "true"
			return write("Change", &next)
		})
	}
	while := "Shown while "
	if key == viewdoc.PropEnabledWhen {
		while = "Usable while "
	}
	defs = append(defs, &fluidui.Widget{ID: id + ":says", Parent: parent, Kind: fluidui.TextKind, Text: while + c.Describe(), Size: 11, Flex: absolute(0, *y, width, 18)})
	*y += 26
	return defs
}

// comparisonWidgets choose a comparison: an operator, then what it compares with, a
// number for a count.
func (e *Editor) comparisonWidgets(defs *[]*fluidui.Widget, parent, id, property, label string, compare viewdoc.Comparison, count, locked bool, width float64, y *float64, apply func(viewdoc.Comparison) error) {
	var ops []fluidui.SelectOption
	for _, op := range viewdoc.ComparisonOps {
		ops = append(ops, fluidui.SelectOption{Value: op, Label: conditionCompareWords[op]})
	}
	e.addBindingLabel(defs, parent, id+":compare", label, width, y)
	op := e.bindingSelect(parent, id+":compare", compare.Op, "is", ops, locked, width/2-4, y, func(op string) error {
		next := compare
		next.Op = op
		return apply(next)
	})
	named(op, property+", "+label)
	*defs = append(*defs, op)
	*y -= 38 // the value sits beside the operator
	placeholder := "empty"
	if count {
		placeholder = "0"
	}
	field := &fluidui.Widget{ID: id + ":compare-value", Parent: parent, Kind: fluidui.InputKind, Text: compare.Text, Placeholder: placeholder, Disabled: locked, Flex: absolute(width/2+4, *y, width/2-4, 32)}
	named(field, property+", "+label+", compared with") // its label is the operator's, beside it
	field.OnEvent = func(ev fluidui.Event) {
		if ev.Type != fluidui.Change {
			return
		}
		literal := strings.TrimSpace(fmt.Sprint(ev.Value))
		next, err := viewdoc.ParseComparison(compare.Op + " " + quoteLiteral(literal, count))
		if err == nil && count && !next.Numeric {
			err = fmt.Errorf("a count compares with a number, such as 0")
		}
		if err == nil {
			err = apply(next)
		}
		e.report(err)
		e.inspectorFocus, e.inspectorDirty = field.ID, true
	}
	*defs = append(*defs, field)
	*y += 38
}

// quoteLiteral is what was typed as a comparison reads it: a count's number as it is,
// and anything else as text, so 2 compares with what a field holds whatever it is.
func quoteLiteral(typed string, count bool) string {
	if count {
		return typed
	}
	if typed == "" {
		return "''"
	}
	if strings.Contains(typed, "'") {
		return `"` + typed + `"`
	}
	return "'" + typed + "'"
}

func missing(name string) string { return name + " (missing)" }

// componentOptions offer the components a condition may read by name and type, and
// keep one that is no longer there choosable, so showing it never rewrites it.
func componentOptions(components []conditionComponent, current string) []fluidui.SelectOption {
	options := []fluidui.SelectOption{{Value: noChoice, Label: "Choose a component"}}
	found := current == ""
	for _, c := range components {
		options = append(options, fluidui.SelectOption{Value: c.id, Label: c.label})
		found = found || c.id == current
	}
	if !found {
		options = append(options, fluidui.SelectOption{Value: current, Label: missing(current)})
	}
	return options
}

type conditionComponent struct{ id, label string }

// conditionChoices are what a component's conditions can read in its window.
type conditionChoices struct {
	sources []string
	fields  map[string][]string // by data-source
	// components take a value, and boxes are ticked.
	components, boxes []conditionComponent
	views             []string
	self              string
}

func (c conditionChoices) offers(kind string) bool {
	switch kind {
	case viewdoc.ConditionRowCount:
		return len(c.sources) > 0
	case viewdoc.ConditionValue:
		return len(c.components) > 0
	case viewdoc.ConditionChecked:
		return len(c.boxes) > 0
	}
	return true
}

// start is the condition a kind starts as, over the first thing it can read.
func (c conditionChoices) start(kind, node string) viewdoc.Condition {
	switch kind {
	case viewdoc.ConditionRowCount:
		start := viewdoc.Condition{Kind: kind, Compare: viewdoc.Comparison{Op: ">", Text: "0", Numeric: true}}
		if len(c.sources) > 0 {
			start.Source = c.sources[0]
		}
		return start
	case viewdoc.ConditionValue:
		start := viewdoc.Condition{Kind: kind, Compare: viewdoc.Comparison{Op: "!="}}
		if len(c.components) > 0 {
			start.Node = c.components[0].id
		}
		return start
	case viewdoc.ConditionChecked:
		start := viewdoc.Condition{Kind: kind, Want: true}
		if len(c.boxes) > 0 {
			start.Node = c.boxes[0].id
		}
		return start
	}
	return viewdoc.Condition{Kind: viewdoc.ConditionWindow, Window: c.self, Want: true}
}

// valueTypes are the components whose value a condition compares, and boxTypes
// those that are ticked.
var (
	valueTypes = []string{"input", "textarea", "search", "select", "dropdown", "slider", "radio-group", "toggle-group", "date", "tabs", "combobox"}
	boxTypes   = []string{"checkbox", "switch", "toggle"}
)

// conditionChoices gathers what node's window has for its conditions to read.
func (e *Editor) conditionChoices(node *viewdoc.Node) conditionChoices {
	window := e.Document.CurrentWindow()
	choices := conditionChoices{fields: map[string][]string{}, self: e.conditionView()}
	if choices.self == "" && window != nil {
		choices.self = window.ID
	}
	choices.sources = viewdoc.DataSourceNames(window)
	objects, _ := viewgen.Objects(e.dataFolder())
	if window != nil && window.Root != nil {
		window.Root.Walk(func(n *viewdoc.Node) bool {
			if n == window.Root || n.ID == node.ID {
				return true
			}
			label := n.ID + " · " + n.Type
			if n.Name != "" && n.Name != n.ID {
				label = n.Name + " (" + n.ID + ") · " + n.Type
			}
			switch {
			case slices.Contains(boxTypes, n.Type):
				choices.boxes = append(choices.boxes, conditionComponent{n.ID, label})
				choices.components = append(choices.components, conditionComponent{n.ID, label})
			case slices.Contains(valueTypes, n.Type):
				choices.components = append(choices.components, conditionComponent{n.ID, label})
			case n.Type == viewdoc.DataSourceType:
				props := viewdoc.NodeProps(n)
				object, _ := props["object"].(string)
				name, _ := props["name"].(string)
				if name == "" {
					name = object + "s"
				}
				for _, o := range objects {
					if o.File == object {
						choices.fields[name] = objectNames(o)
					}
				}
			}
			return true
		})
	}
	if folder := e.dataFolder(); folder != "" {
		files, _ := filepath.Glob(filepath.Join(folder, "*"+viewdoc.ViewFileSuffix))
		for _, file := range files {
			choices.views = append(choices.views, viewdoc.ViewOfFile(file))
		}
		sort.Strings(choices.views)
	} else {
		for _, w := range e.Document.Project.Windows {
			choices.views = append(choices.views, w.ID)
		}
	}
	return choices
}

// objectNames are the names a view gives an object's fields and computed values.
func objectNames(o *dataobject.Object) []string {
	var names []string
	for _, f := range o.Fields {
		names = append(names, dataobject.ViewName(f.Name))
	}
	for _, c := range o.Computed {
		names = append(names, dataobject.ViewName(c.Name))
	}
	return names
}
