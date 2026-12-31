package viewdoc

import (
	"fmt"
	"io/fs"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/hints"
)

// A visibleWhen or enabledWhen that names a component, data-source or view the
// window does not have reads nothing, so it quietly holds or fails for good. This
// check finds each one and offers the name it most likely meant; the Problems panel,
// wails3 edit check and the MCP check list what it finds, and the fix rewrites the
// condition as an agent would write it.

// The codes of what checkConditions finds, and the fix it offers.
const (
	// CodeConditionComponent is a value or checked condition naming a component the
	// window does not have.
	CodeConditionComponent = "condition.component"
	// CodeConditionSource is a count condition naming a data-source the window does
	// not have.
	CodeConditionSource = "condition.source"
	// CodeConditionView is a window condition naming a view there is no file for.
	CodeConditionView = "condition.view"
	// FixConditionName points the condition at the name it most likely meant.
	FixConditionName = "use-name"
)

func init() { RegisterDesignCheck("conditions", checkConditions) }

func checkConditions(project *Project, context *DesignContext) []Problem {
	views := conditionViews(project, context.Options)
	var found []Problem
	for _, w := range project.Windows {
		if w.Root == nil {
			continue
		}
		var components []string
		w.Root.Walk(func(n *Node) bool { components = append(components, n.ID); return true })
		sources := DataSourceNames(w)
		for _, item := range NodeConditions(w) {
			c := item.Condition
			problem := func(code, message string, candidates []string, named string, rename func(string) Condition) {
				p := Problem{Code: code, Severity: SeverityError, Group: GroupLogic, Window: w.ID, Node: item.Node.ID, Property: item.Property, Message: message}
				if near := hints.Nearest(named, candidates); near != "" && near != named {
					p.Message += " Did you mean " + near + "?"
					p.Fixes = append(p.Fixes, SetPropFix(FixConditionName, "Use "+near, item.Node.ID, item.Property, rename(near).Map(), true))
				}
				found = append(found, p)
			}
			switch c.Kind {
			case ConditionValue, ConditionChecked:
				if c.Node == item.Node.ID || slices.Contains(components, c.Node) {
					continue // reading itself is the render check's
				}
				others := slices.DeleteFunc(slices.Clone(components), func(id string) bool { return id == item.Node.ID || id == w.Root.ID })
				problem(CodeConditionComponent, fmt.Sprintf("%s reads the component %s, which this window does not have, so it reads nothing.", item.Property, strconv.Quote(c.Node)),
					others, c.Node, func(near string) Condition { c.Node = near; return c })
			case ConditionRowCount:
				name := conditionSource(c.Source)
				if strings.Contains(name, ".") || slices.Contains(sources, name) {
					continue // rows bound by another name are the application's own
				}
				problem(CodeConditionSource, fmt.Sprintf("%s counts the rows of %s, which no data-source in this window is called, so it counts none.", item.Property, strconv.Quote(name)),
					sources, name, func(near string) Condition { c.Source = near; return c })
			case ConditionWindow:
				if views == nil || slices.Contains(views, c.Window) {
					continue
				}
				problem(CodeConditionView, fmt.Sprintf("%s watches the window of %s, and there is no view of that name, so it is never open.", item.Property, strconv.Quote(c.Window)),
					views, c.Window, func(near string) Condition { c.Window = near; return c })
			}
		}
	}
	return found
}

// conditionViews are the names a window condition may watch: the views beside a view
// file, settings for settings.view.json, or a project's windows. Nil is not known.
func conditionViews(project *Project, options DesignOptions) []string {
	if !options.Views {
		names := make([]string, 0, len(project.Windows))
		for _, w := range project.Windows {
			names = append(names, w.ID)
		}
		return names
	}
	if options.Data == nil {
		return nil
	}
	files, err := fs.Glob(options.Data, "*"+ViewFileSuffix)
	if err != nil || len(files) == 0 {
		return nil
	}
	names := make([]string, 0, len(files))
	for _, file := range files {
		names = append(names, ViewOfFile(file))
	}
	sort.Strings(names)
	return names
}

// DataSourceNames are the names a window's data-sources go by, tasks for one that
// names none and reads the task object, as the application names them.
func DataSourceNames(window *Window) []string {
	var names []string
	if window == nil || window.Root == nil {
		return nil
	}
	window.Root.Walk(func(n *Node) bool {
		if n.Type != DataSourceType {
			return true
		}
		props := NodeProps(n)
		name, _ := props["name"].(string)
		if name == "" {
			object, _ := props["object"].(string)
			if object == "" {
				return true
			}
			name = object + "s"
		}
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
		return true
	})
	return names
}
