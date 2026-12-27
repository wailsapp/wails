package viewdoc

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Remembered values. A slider, switch, checkbox, input, textarea, select, radio group
// or toggle group with remember set keeps its value between launches: a running
// application saves it, by node, in the folder it keeps its data in, and builds the
// component with it next time (RenderOptions.Remembered), so the first frame and the
// view's conditions already read it. Preview keeps the values for as long as the editor
// is open. A password field never remembers its value; the canvas says so instead.

// PropRemember is the property that keeps a component's value between launches.
const PropRemember = "remember"

// RememberedFile is the file an application keeps its remembered values in, beside
// data.db in the folder data.OpenApp keeps its database in.
const RememberedFile = "remembered.json"

// RememberedPath is where an application whose module is module keeps its remembered
// values on this computer: under the user's configuration folder, in a folder named by
// the last part of the module path, as a running application names it.
func RememberedPath(module string) (string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	parts := strings.Split(strings.TrimSpace(module), "/")
	name := parts[len(parts)-1]
	if name == "" || name == "." || name == ".." {
		return "", fmt.Errorf("%q names no application folder", module)
	}
	return filepath.Join(config, name, RememberedFile), nil
}

// rememberedValueProps are the types that can remember their value, and the property
// their value starts from.
var rememberedValueProps = map[string]string{
	"slider": "value", "switch": "checked", "checkbox": "checked",
	"input": "value", "textarea": "value", "select": "value",
	"radio-group": "value", "toggle-group": "value",
}

// RememberableTypes lists the component types that accept remember, sorted.
func RememberableTypes() []string { return slices.Sorted(maps.Keys(rememberedValueProps)) }

// rememberProperties gives each type that can keep its value the remember property.
func rememberProperties(components []ComponentSpec) []ComponentSpec {
	for i := range components {
		if rememberedValueProps[components[i].Type] == "" {
			continue
		}
		help := "Keep the value between launches: the application saves it with its data and starts from it next time. Preview keeps it until Constructor closes."
		if components[i].Type == "input" {
			help += " A password field never keeps its value."
		}
		components[i].Props = append(components[i].Props, PropertySpec{Key: PropRemember, Label: "Remember between launches", Type: "bool", Group: "Behaviour", Default: false, Help: help})
	}
	return components
}

// RememberedProperty is the property a type's remembered value starts, and the
// binding target it is bound by: value, or checked for a checkbox or switch. It is ""
// for a type that cannot remember.
func RememberedProperty(typeName string) string { return rememberedValueProps[typeName] }

// RemembersValue reports whether n keeps its value between launches: it can, it has
// remember set, and it is not a password field.
func RemembersValue(n *Node) bool {
	if n == nil || rememberedValueProps[n.Type] == "" {
		return false
	}
	return NodeProps(n).flag(PropRemember) && !rememberedPassword(n)
}

func rememberedPassword(n *Node) bool {
	return n.Type == "input" && strings.TrimSpace(NodeProps(n).str("inputType")) == "password"
}

// RememberedNodes lists a window's components that keep their value between launches.
func RememberedNodes(window *Window) []*Node {
	var nodes []*Node
	if window == nil || window.Root == nil {
		return nil
	}
	window.Root.Walk(func(n *Node) bool {
		if RemembersValue(n) {
			nodes = append(nodes, n)
		}
		return true
	})
	return nodes
}

// rememberIssues says that a password field with remember set does not remember.
func rememberIssues(window *Window) []Issue {
	var issues []Issue
	if window == nil || window.Root == nil {
		return nil
	}
	window.Root.Walk(func(n *Node) bool {
		if rememberedValueProps[n.Type] != "" && NodeProps(n).flag(PropRemember) && rememberedPassword(n) {
			issues = append(issues, Issue{NodeID: n.ID, Property: PropRemember, Note: true,
				Message: "A password field doesn't remember its value between launches: it would be kept in a plain file. Turn Remember off"})
		}
		return true
	})
	return issues
}

// RememberedValue reads the value a remembered component holds now, as it is kept:
// true or false for a checkbox or switch, a number for a slider, and text otherwise,
// a multiple toggle group's choices joined by commas.
func RememberedValue(ui *fluidui.UI, n *Node) (any, bool) {
	if ui == nil || n == nil {
		return nil, false
	}
	root := WidgetID(n.ID)
	if _, ok := ui.Lookup(root); !ok {
		return nil, false
	}
	value := ReadConditionValue(ui, n.ID)
	switch n.Type {
	case "checkbox", "switch":
		return value.Checked, true
	case "slider":
		return value.Number, true
	}
	return value.Text, true
}

// UsableRememberedValue is value as n's property starts from it, and false when it no
// longer fits n: the wrong kind of value, or a choice n no longer offers. A slider's
// number is kept inside its range.
func UsableRememberedValue(n *Node, value any) (any, bool) {
	p := NodeProps(n)
	switch n.Type {
	case "checkbox", "switch":
		checked, ok := value.(bool)
		return checked, ok
	case "slider":
		number, ok := value.(float64)
		if !ok {
			return nil, false
		}
		if low, high := p.num("min", 0), p.num("max", 100); high > low {
			number = min(max(number, low), high)
		}
		return number, true
	}
	text, ok := value.(string)
	if !ok {
		return nil, false
	}
	switch n.Type {
	case "select", "radio-group", "toggle-group":
		if strings.TrimSpace(text) == "" {
			return text, true
		}
		var offered []string
		for _, item := range p.list("options") {
			value, _ := OptionParts(item)
			offered = append(offered, value)
		}
		for _, chosen := range strings.Split(text, ",") {
			if !slices.Contains(offered, chosen) {
				return nil, false
			}
		}
	}
	return text, true
}

// remembered puts the value a component remembers in its props, p.
func (b *widgetCompiler) remembered(n *Node, p Props) {
	value, ok := b.options.Remembered[n.ID]
	if !ok || !RemembersValue(n) {
		return
	}
	if value, ok = UsableRememberedValue(n, value); ok {
		p[rememberedValueProps[n.Type]] = value
	}
}
