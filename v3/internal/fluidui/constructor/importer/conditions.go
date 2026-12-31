package importer

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A Constructor project's visibleWhen and enabledWhen are written as a view writes
// them, so each comes across when what it reads is in the view:
//
//	{"source": "tasks", "count": "== 0"}     the rows of the data-source of tasks, which the view gets
//	{"node": "agree", "checked": true}       the same, when agree is in the window
//	{"node": "search", "value": "!= ''"}     the same, when search is a control
//	{"window": "settings", "open": true}     the view the settings window became
//
// One that reads the row chosen in a table or a list stays behind with a note: a view's
// table and list choose no row a condition can read, so carried across it would hide
// or disable its component for good. remember is a view's too, on the controls that
// keep a value.

// conditions carries a node's visibleWhen and enabledWhen, and returns those it kept.
func (c *converter) conditions(view string, n *viewdoc.Node, note func(Kind, string, string)) map[string]bool {
	kept := map[string]bool{}
	for _, key := range []string{viewdoc.PropVisibleWhen, viewdoc.PropEnabledWhen} {
		condition, set, err := viewdoc.ParseCondition(n.Props[key])
		if !set || err != nil {
			continue // left to the property's note
		}
		reason := ""
		switch condition.Kind {
		case viewdoc.ConditionRowCount:
			counted, ok := c.data.(ConditionData)
			if !ok {
				continue
			}
			condition.Source, reason = counted.CountSource(view, condition)
		case viewdoc.ConditionValue, viewdoc.ConditionChecked:
			reason = c.readable(condition.Node)
		case viewdoc.ConditionWindow:
			name, found := c.views[condition.Window]
			if !found {
				reason = fmt.Sprintf("the project has no window %s", condition.Window)
			}
			condition.Window = name
		}
		if reason != "" {
			delete(n.Props, key)
			note(NeedsData, key, reason)
			continue
		}
		n.Props[key] = condition.Map()
		kept[key] = true
		note(Converted, key, "it holds when "+conditionWords(condition))
	}
	return kept
}

// readable says why a condition cannot read a component's value in a view, or
// nothing.
func (c *converter) readable(id string) string {
	target := c.nodes[id]
	switch {
	case target == nil:
		return fmt.Sprintf("it reads %s, which the window does not have", id)
	case c.labelled[id] != "":
		return fmt.Sprintf("it reads %s, a label that became %s's", id, c.labelled[id])
	case target.Type == "table" || target.Type == "list":
		return fmt.Sprintf("it reads the row chosen in the %s %s, and a view's %s chooses no row a condition can read: a condition on a control or a data-source's rows can take its place", target.Type, id, target.Type)
	}
	if _, known := viewdoc.Component(target.Type); !known || !viewdoc.RuntimeSupported(target.Type) {
		return fmt.Sprintf("it reads %s, a %s a view cannot show", id, target.Type)
	}
	return ""
}

// conditionWords says what a condition holds for, for its note.
func conditionWords(condition viewdoc.Condition) string {
	switch condition.Kind {
	case viewdoc.ConditionRowCount:
		return fmt.Sprintf("the rows of the data-source %s number %s", condition.Source, condition.Compare.String())
	case viewdoc.ConditionValue:
		return fmt.Sprintf("%s's value is %s", condition.Node, condition.Compare.String())
	case viewdoc.ConditionChecked:
		return fmt.Sprintf("%s is ticked: %v", condition.Node, condition.Want)
	}
	return fmt.Sprintf("the %s view's window is open: %v", condition.Window, condition.Want)
}

// CountSource is the data-source of the table a count condition counts, which the
// view now has, or why the condition cannot count its rows.
func (o *Objects) CountSource(view string, condition viewdoc.Condition) (string, string) {
	t := o.table(condition.Source)
	if t == nil || t.object == nil {
		return "", fmt.Sprintf("it counts the rows of %s, which became no data object", condition.Source)
	}
	if condition.FilterBy != "" {
		if _, _, found := t.heading(condition.FilterBy, condition.FilterBy); !found {
			return "", "its filter's field, " + t.missing(condition.FilterBy)
		}
	}
	if reason := t.unreadable(condition.Where); reason != "" {
		return "", "its where " + reason
	}
	o.use(view, t)
	return strings.TrimSpace(t.source), ""
}
