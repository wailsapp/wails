package viewdoc

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A binding can set how a component looks, as a row can: a choice such as a badge's
// variant, or a style value such as its background. See AppearanceTargets. The value
// is checked as the file's own would be, and one the component cannot take shows the
// default instead. An empty value shows what the file says, as an empty text does.

// AppearanceValue is what a node takes for a bound choice or style value: the node
// as it is to be shown, and what is wrong with the value, if anything is.
func AppearanceValue(n *Node, target, value string) (*Node, string) {
	next := *n
	next.Props, next.Style = maps.Clone(n.Props), maps.Clone(n.Style)
	value = strings.TrimSpace(value)
	if key, style := strings.CutPrefix(target, StyleBindingPrefix); style {
		if next.Style == nil {
			next.Style = map[string]string{}
		}
		switch problem := styleProblem(n.Type, key, value); {
		case value == "":
		case problem != "":
			delete(next.Style, key)
			return &next, problem
		default:
			next.Style[key] = value
		}
		return &next, ""
	}
	spec := componentByType[n.Type]
	index := slices.IndexFunc(spec.Props, func(field PropertySpec) bool { return field.Key == target })
	if index < 0 || value == "" {
		return &next, ""
	}
	if next.Props == nil {
		next.Props = map[string]any{}
	}
	typed, problem := rowValue(n.Type, spec.Props[index], value)
	if problem != "" {
		delete(next.Props, target)
		return &next, problem
	}
	if typed != nil {
		next.Props[target] = typed
	}
	return &next, ""
}

// ApplyAppearance shows a bound choice or style value on a node's widgets, in place:
// the node is compiled again with the value, and its widgets take on what that
// changes. What the node holds is left as it is. It returns what is wrong with the
// value, which then shows the default, for the caller to report.
func ApplyAppearance(view *fluidui.UI, n *Node, target, value string, options RenderOptions) (string, error) {
	next, problem := AppearanceValue(n, target, value)
	next.Children = nil // the look is the node's own
	compiled, _, err := CompileRow(next, func(string) (string, bool) { return "", false }, options)
	if err != nil {
		return problem, fmt.Errorf("node %q: %w", n.ID, err)
	}
	for id, fresh := range compiled.byID {
		if live, ok := view.Lookup(id); ok {
			takeLook(live, fresh, target)
		}
	}
	return problem, nil
}

// takeLook gives a live widget what a binding of target changes of a fresh one.
func takeLook(live, fresh *fluidui.Widget, target string) {
	switch strings.TrimPrefix(target, StyleBindingPrefix) {
	case "color":
		live.Recolor = fresh.Recolor
		if fresh.Paint != nil && live.Paint != nil {
			live.Paint = fresh.Paint
		}
	case "background", "border-color":
		live.Surface, live.SurfaceParts, live.Recolor = fresh.Surface, fresh.SurfaceParts, fresh.Recolor
	case "opacity":
		live.Opacity = fresh.Opacity
	case "width":
		if live.Flex != nil && fresh.Flex != nil {
			live.Flex.Width = fresh.Flex.Width
		}
	case "height":
		if live.Flex != nil && fresh.Flex != nil {
			live.Flex.Height = fresh.Flex.Height
		}
	default:
		live.Variant, live.Tone = fresh.Variant, fresh.Tone
	}
}
