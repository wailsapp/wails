package viewdoc

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The accessibility checks: what a design leaves a screen reader without a name for,
// headings that do not make an outline, and text without enough contrast to read.

// Codes of the accessibility problems.
const (
	CodeAccessibleName = "accessibility.name"
	CodeControlLabel   = "accessibility.label"
	CodeHeadings       = "accessibility.headings"
	CodeContrast       = "accessibility.contrast"
	CodeExposedName    = "accessibility.exposed-name"
)

// The WCAG 2 AA contrast minimums, for ordinary and large text.
const (
	contrastNormal = 4.5
	contrastLarge  = 3.0
)

// labelledControls are the controls a person needs a label beside to know what they
// are for. Each of them has a label property of its own.
var labelledControls = map[string]bool{
	"input": true, "textarea": true, "select": true, "date": true, "slider": true,
	"radio-group": true, "toggle-group": true, "checkbox": true, "switch": true,
}

// headingSizes are the sizes a heading's level draws it at, from level 1.
var headingSizes = []float64{34, 28, 24, 20, 18, 16}

func init() { RegisterDesignCheck("accessibility", checkAccessibility) }

func checkAccessibility(project *Project, context *DesignContext) []Problem {
	var found []Problem
	for _, w := range project.Windows {
		c := accessChecker{window: w, theme: context.Theme, flagged: map[string]bool{}}
		if !context.Options.Views {
			// A label's for names its control in Constructor's own projects. A Wails
			// application ignores it, and validation says so.
			c.labelled = labelTargets(w.Root)
		}
		c.walk(w.Root, nil)
		c.headingOutline()
		if widgets, _, err := context.Compiled(w); err == nil {
			c.exposedNames(widgets)
		}
		found = append(found, c.problems...)
	}
	return found
}

type accessChecker struct {
	window   *Window
	theme    fluidui.Theme
	labelled map[string]bool
	flagged  map[string]bool
	headings []*Node
	content  bool
	problems []Problem
}

func (c *accessChecker) add(n *Node, code, property, message string, fixes ...Fix) {
	p := Problem{Code: code, Severity: SeverityWarning, Group: GroupAccessibility, Window: c.window.ID, Property: property, Message: message, Fixes: fixes}
	if n != nil {
		p.Node = n.ID
		c.flagged[n.ID] = true
	}
	c.problems = append(c.problems, p)
}

// labelTargets are the nodes a label component's for names, by ID or name.
func labelTargets(root *Node) map[string]bool {
	byName := map[string]string{}
	root.Walk(func(n *Node) bool {
		if n.Name != "" {
			byName[n.Name] = n.ID
		}
		return true
	})
	targets := map[string]bool{}
	root.Walk(func(n *Node) bool {
		if n.Type != "label" {
			return true
		}
		target := strings.TrimSpace(fmt.Sprint(n.Props["for"]))
		if id, ok := byName[target]; ok {
			target = id
		}
		// A label with nothing in it names nothing.
		if target != "" && (strings.TrimSpace(shownProps(n).str("text")) != "" || boundProp(n, "text")) {
			targets[target] = true
		}
		return true
	})
	return targets
}

// shownProps are a node's properties over its catalogue defaults, as it renders.
func shownProps(n *Node) Props {
	p := Props{}
	if spec, ok := Component(n.Type); ok {
		for k, v := range spec.Defaults {
			p[k] = v
		}
	}
	for k, v := range n.Props {
		p[k] = v
	}
	return p
}

// boundProp reports whether a property of a node takes its value from the model.
func boundProp(n *Node, key string) bool {
	bindings, err := n.Bindings()
	if err != nil {
		return false
	}
	_, ok := bindings[key]
	return ok
}

func valueFix(id, title, node, property, label, suggestion string) Fix {
	return Fix{ID: id, Title: title, Property: property, Value: &FixValue{Label: label, Suggestion: suggestion}, action: setPropFix{node: node, key: property}}
}

func (c *accessChecker) walk(n *Node, ancestors []*Node) {
	if n == nil {
		return
	}
	p := shownProps(n)
	c.names(n, p)
	if n.Type == "heading" {
		c.headings = append(c.headings, n)
	}
	if spec, ok := Component(n.Type); ok && !spec.Container {
		c.content = true
	}
	c.contrast(n, p, ancestors)
	ancestors = append(ancestors, n)
	for _, child := range n.Children {
		c.walk(child, ancestors)
	}
}

// names reports a control, image, link or heading a screen reader has nothing to call.
func (c *accessChecker) names(n *Node, p Props) {
	empty := func(key string) bool { return strings.TrimSpace(p.str(key)) == "" && !boundProp(n, key) }
	switch n.Type {
	case "button":
		if empty("label") {
			message := "Button has no label, so a screen reader announces it without a name. Set its label."
			if !empty("icon") {
				message = "Icon-only button has no accessible name. Give it a label, or use an icon button and set its title."
			}
			c.add(n, CodeAccessibleName, "label", message, valueFix(FixSetLabel, "Set its label", n.ID, "label", "Label", ""))
		}
	case "iconbutton":
		if empty("title") {
			c.add(n, CodeAccessibleName, "title", "Icon button has no accessible name. Set its title, which a screen reader reads and the tooltip shows.", valueFix(FixSetTitle, "Set its title", n.ID, "title", "Title", ""))
		}
	case "dropdown":
		if empty("label") {
			c.add(n, CodeAccessibleName, "label", "Dropdown menu has no label, so its button has no accessible name. Set its label.", valueFix(FixSetLabel, "Set its label", n.ID, "label", "Label", ""))
		}
	case "link":
		if empty("text") {
			c.add(n, CodeAccessibleName, "text", "Link has no text. Set its text to say where it goes.", valueFix(FixSetText, "Set its text", n.ID, "text", "Link text", ""))
		}
	case "heading":
		if empty("text") {
			c.add(n, CodeAccessibleName, "text", "Heading is empty. Give it text, or remove it.", valueFix(FixSetText, "Set its text", n.ID, "text", "Heading text", ""))
		}
	case "image":
		if empty("alt") {
			c.add(n, CodeAccessibleName, "alt", "Image has no alternative text. Set alt to describe what it shows.", valueFix(FixSetAlt, "Set its alternative text", n.ID, "alt", "What the image shows", ""))
		}
	}
	if !labelledControls[n.Type] || c.labelled[n.ID] || !empty("label") {
		return
	}
	name := strings.ToLower(componentName(n.Type))
	c.add(n, CodeControlLabel, "label", fmt.Sprintf("The %s has no label, so nobody can tell what it is for, and a screen reader cannot name it. Set its label. A placeholder is not a label.", name),
		valueFix(FixSetLabel, "Set its label", n.ID, "label", "Label", labelSuggestion(n, p)))
}

func componentName(typeName string) string {
	if spec, ok := Component(typeName); ok && spec.Label != "" {
		return spec.Label
	}
	return typeName
}

// labelSuggestion is a start on a control's label: its placeholder or its name.
func labelSuggestion(n *Node, p Props) string {
	if placeholder := strings.TrimSpace(strings.TrimSuffix(p.str("placeholder"), "…")); placeholder != "" {
		return placeholder
	}
	return n.Name
}

// headingOutline reports a window with content and no heading, and a heading that
// skips levels on the way down. A dialog is named by its title bar, so it needs none.
func (c *accessChecker) headingOutline() {
	if len(c.headings) == 0 {
		if c.content && c.window.Root != nil && c.window.Root.Type == "page" && !c.titled() {
			suggestion := c.window.Title
			if suggestion == "" {
				suggestion = c.window.Name
			}
			c.add(nil, CodeHeadings, "", fmt.Sprintf("Window %q has no heading. Add one at the top, so a screen-reader user can tell where they are.", cmpOr(c.window.Name, c.window.ID)),
				Fix{ID: FixAddHeading, Title: "Add a heading at the top", Value: &FixValue{Label: "Heading text", Suggestion: suggestion}, action: addHeadingFix{window: c.window.ID}})
		}
		return
	}
	previous := 0
	for _, h := range c.headings {
		p := shownProps(h)
		level := headingLevel(p)
		if previous > 0 && level > previous+1 {
			size := headingSize(h, p)
			c.add(h, CodeHeadings, "level", fmt.Sprintf("Heading level jumps from %d to %d. Use level %d so the outline has no gaps; its size stays %spx.", previous, level, previous+1, strconv.FormatFloat(size, 'f', -1, 64)),
				Fix{ID: FixSetHeadingLevel, Title: fmt.Sprintf("Make it level %d, keeping its size", previous+1), Property: "level", All: true, action: headingLevelFix{node: h.ID, level: previous + 1, size: size}})
		}
		previous = level
	}
}

// titled reports a window whose title bar names it, as a dialog's does.
func (c *accessChecker) titled() bool {
	found := false
	c.window.Root.Walk(func(n *Node) bool {
		if n.Type == "titlebar" && strings.TrimSpace(fmt.Sprint(n.Props["title"])) != "" {
			found = true
		}
		return !found
	})
	return found
}

func cmpOr(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func headingLevel(p Props) int { return max(1, min(6, int(p.num("level", 2)))) }

// headingSize is the size a heading draws at.
func headingSize(n *Node, p Props) float64 {
	size := headingSizes[headingLevel(p)-1]
	if value := n.Style["font-size"]; value != "" {
		size = max(1, cssPixels(value, size))
	}
	return size
}

// contrast checks text against what it is painted on, when the design sets either
// colour itself. The theme's own pairs are the theme's to get right.
func (c *accessChecker) contrast(n *Node, p Props, ancestors []*Node) {
	switch n.Type {
	case "heading", "text", "label", "link", "code":
	default:
		return
	}
	if strings.TrimSpace(p.str("text")) == "" && !boundProp(n, "text") {
		return
	}
	ink, inkSet, ok := c.textColour(n, p)
	if !ok {
		return
	}
	background, backgroundSet, ok := c.backgroundColour(n, ancestors)
	if !ok || !(inkSet || backgroundSet) {
		return
	}
	size, weight := textMetrics(n, p)
	minimum := contrastNormal
	if size >= 24 || (size >= 18.66 && weight >= 700) {
		minimum = contrastLarge
	}
	ink = blend(ink, background)
	ratio := ContrastRatio(ink, background)
	if ratio+1e-9 >= minimum {
		return
	}
	var fixes []Fix
	if suggestion, ok := nearestContrastColour(ink, background, minimum); ok {
		value := hexColour(suggestion)
		fixes = append(fixes, Fix{ID: FixSetTextColour, Title: fmt.Sprintf("Use text colour %s (%.2f:1)", value, ContrastRatio(suggestion, background)), Property: "color", All: true, action: setStyleFix{node: n.ID, key: "color", value: value}})
	}
	c.add(n, CodeContrast, "color", fmt.Sprintf("Text contrast is %.2f:1 (%s on %s), below the WCAG AA minimum of %.1f:1 for text this size. Darken the text or lighten what is behind it.", ratio, hexColour(ink), hexColour(background), minimum), fixes...)
}

func (c *accessChecker) textColour(n *Node, p Props) (color.NRGBA, bool, bool) {
	if value := strings.TrimSpace(n.Style["color"]); value != "" {
		ink, ok := parseColor(value, c.theme)
		return ink, true, ok
	}
	switch {
	case n.Type == "link":
		return c.theme.Primary, false, true
	case p.flag("muted"):
		return c.theme.MutedForeground, false, true
	}
	return c.theme.Foreground, false, true
}

// backgroundColour lays the backgrounds set from the node outwards over the window's.
// One that is not a plain colour, such as a gradient, makes it unknown.
func (c *accessChecker) backgroundColour(n *Node, ancestors []*Node) (color.NRGBA, bool, bool) {
	var layers []color.NRGBA
	set := false
	chain := append([]*Node{n}, reversedNodes(ancestors)...)
	for _, node := range chain {
		value := strings.TrimSpace(node.Style["background"])
		if value == "" {
			value = strings.TrimSpace(node.Style["background-color"])
		}
		if value == "" || value == "transparent" || value == "none" {
			continue
		}
		fill, ok := parseColor(value, c.theme)
		if !ok {
			return color.NRGBA{}, true, false
		}
		set = true
		layers = append(layers, fill)
		if fill.A == 255 {
			break
		}
	}
	result := c.theme.Background
	result.A = 255
	for i := len(layers) - 1; i >= 0; i-- {
		result = blend(layers[i], result)
	}
	return result, set, true
}

func reversedNodes(nodes []*Node) []*Node {
	out := make([]*Node, len(nodes))
	for i, n := range nodes {
		out[len(nodes)-1-i] = n
	}
	return out
}

// textMetrics are the size and weight a text component draws with.
func textMetrics(n *Node, p Props) (float64, int) {
	size, weight := textSize(p.str("size")), fontWeight(p.str("weight"))
	switch n.Type {
	case "heading":
		size, weight = headingSizes[headingLevel(p)-1], 600
	case "label":
		weight = 500
	}
	if value := n.Style["font-size"]; value != "" {
		size = max(1, cssPixels(value, size))
	}
	if value := n.Style["font-weight"]; value != "" {
		weight = fontWeight(value)
	}
	return size, weight
}

// nearestContrastColour is the colour nearest ink, mixed towards black or white,
// whose contrast with background meets minimum. It keeps the hue the design chose,
// and moves it as little as the minimum needs.
func nearestContrastColour(ink, background color.NRGBA, minimum float64) (color.NRGBA, bool) {
	best, bestStep, found := color.NRGBA{}, 0, false
	for _, target := range []color.NRGBA{{A: 255}, {R: 255, G: 255, B: 255, A: 255}} {
		for step := 1; step <= 100; step++ {
			if found && step >= bestStep {
				break
			}
			t := float64(step) / 100
			mix := func(a, b uint8) uint8 { return uint8(math.Round(float64(a)*(1-t) + float64(b)*t)) }
			candidate := color.NRGBA{R: mix(ink.R, target.R), G: mix(ink.G, target.G), B: mix(ink.B, target.B), A: 255}
			if ContrastRatio(candidate, background)+1e-9 >= minimum {
				best, bestStep, found = candidate, step, true
				break
			}
		}
	}
	return best, found
}

// ContrastRatio is the WCAG 2 contrast ratio of two opaque colours, from 1, for the
// same colour, to 21, for black on white.
func ContrastRatio(a, b color.NRGBA) float64 {
	la, lb := relativeLuminance(a), relativeLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func relativeLuminance(c color.NRGBA) float64 {
	channel := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(c.R) + 0.7152*channel(c.G) + 0.0722*channel(c.B)
}

// blend lays a colour that may be see-through over an opaque one.
func blend(top, bottom color.NRGBA) color.NRGBA {
	if top.A == 255 {
		return top
	}
	a := float64(top.A) / 255
	mix := func(t, b uint8) uint8 { return uint8(math.Round(float64(t)*a + float64(b)*(1-a))) }
	return color.NRGBA{R: mix(top.R, bottom.R), G: mix(top.G, bottom.G), B: mix(top.B, bottom.B), A: 255}
}

func hexColour(c color.NRGBA) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

// exposedRoles are the roles a screen reader needs a name for, as a person would say
// them.
var exposedRoles = map[fluidui.AccessibilityRole]string{
	fluidui.AccessibilityButton: "button", fluidui.AccessibilityCheckbox: "checkbox", fluidui.AccessibilityRadio: "radio button",
	fluidui.AccessibilitySwitch: "switch", fluidui.AccessibilitySlider: "slider", fluidui.AccessibilityTextField: "text field",
	fluidui.AccessibilityTextArea: "text area", fluidui.AccessibilityComboBox: "combo box", fluidui.AccessibilityLink: "link",
	fluidui.AccessibilityImage: "image", fluidui.AccessibilityTab: "tab", fluidui.AccessibilityTreeItem: "tree item",
	fluidui.AccessibilityMenuBarItem: "menu", // a menu bar's title, which was a button
}

// exposedNames checks what the compiled window gives assistive technology: every
// control it can operate, and every image, must have a name. A component the design
// checks already reported is not reported again.
func (c *accessChecker) exposedNames(widgets []*fluidui.Widget) {
	tree := fluidui.NewUI()
	for _, w := range widgets {
		if err := tree.Add(w); err != nil {
			return
		}
	}
	reported := map[string]bool{}
	for _, node := range tree.AccessibilityTree() {
		role, checked := exposedRoles[node.Role]
		if !checked || strings.TrimSpace(node.Name) != "" {
			continue
		}
		id := designNodeID(node.WidgetID)
		if id == "" || c.flagged[id] || c.labelled[id] || reported[id] {
			continue
		}
		n, _ := findProjectNode(&Project{Windows: []*Window{c.window}}, id)
		if n == nil {
			continue
		}
		reported[id] = true
		var fixes []Fix
		if spec, known := Component(n.Type); known && exposedNameRemedy(node.Role) == "Set its label." &&
			slices.ContainsFunc(spec.Props, func(field PropertySpec) bool { return field.Key == "label" }) {
			fixes = append(fixes, valueFix(FixSetLabel, "Set its label", n.ID, "label", "Label", labelSuggestion(n, Props(NodeProps(n)))))
		}
		c.add(n, CodeExposedName, "", fmt.Sprintf("This %s gives screen readers %s with no name. %s", strings.ToLower(componentName(n.Type)), article(role), exposedNameRemedy(node.Role)), fixes...)
	}
}

func article(noun string) string {
	if strings.ContainsRune("aeiou", rune(noun[0])) {
		return "an " + noun
	}
	return "a " + noun
}

func exposedNameRemedy(role fluidui.AccessibilityRole) string {
	switch role {
	case fluidui.AccessibilityImage:
		return "Set its alt to describe what it shows."
	case fluidui.AccessibilityTextField, fluidui.AccessibilityTextArea, fluidui.AccessibilityComboBox:
		return "Set its label."
	}
	return "Give it a visible label or a title."
}

// designNodeID is the design node a compiled widget was made for.
func designNodeID(widgetID string) string {
	id, ok := strings.CutPrefix(widgetID, WidgetID(""))
	if !ok {
		return ""
	}
	id, _, _ = strings.Cut(id, "::")
	return id
}
