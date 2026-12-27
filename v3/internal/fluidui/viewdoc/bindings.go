package viewdoc

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// ViewManifestFile is the generated list of names a view may reference, stored
// beside the view files.
const ViewManifestFile = "views.manifest.json"

// Binding modes and value kinds as they appear in view files and the manifest.
const (
	BindingOneWay = "oneWay"
	BindingTwoWay = "twoWay"
	KindString    = "string"
	KindBool      = "bool"
	KindNumber    = "float64"
	KindList      = "[]string"
	// KindRows and KindRow are what a list's rows and selected bind: a slice of a
	// struct, and one struct. A manifest names the struct, as []Note and Note.
	KindRows = "[]row"
	KindRow  = "row"
)

// KindFits reports whether a property of the kind can bind a target that needs need.
func KindFits(need, kind string) bool {
	plain := kind == KindString || kind == KindBool || kind == KindNumber || kind == KindList
	switch need {
	case KindRows:
		return strings.HasPrefix(kind, "[]") && !plain
	case KindRow:
		return !strings.HasPrefix(kind, "[]") && !plain
	}
	return need == kind
}

// BindingTarget is a component property a view can bind to Go state.
type BindingTarget struct {
	Name   string   // key in a node's "bindings"
	Kind   string   // KindString, KindBool, KindNumber or KindList
	TwoWay bool     // whether the control can write the value back
	Types  []string // component types that have this property; nil means all
}

// EventTarget is a component event a view can map to an action.
type EventTarget struct {
	Name  string   // key in a node's "events"
	Types []string // component types that emit this event
}

// BindingTargets lists every bindable property. It is the shared table for the
// editor and the runtime: callers receive their own copy.
func BindingTargets() []BindingTarget {
	choosers := append(slices.Clone(choosingTypes), "input", "textarea", "search", "date", "color-picker")
	return append([]BindingTarget{
		{Name: "value", Kind: KindString, TwoWay: true, Types: choosers},
		{Name: "value", Kind: KindNumber, TwoWay: true, Types: []string{"slider"}},
		{Name: "value", Kind: KindNumber, Types: []string{"progress"}},
		{Name: "checked", Kind: KindBool, TwoWay: true, Types: []string{"checkbox", "switch"}},
		{Name: "open", Kind: KindBool, TwoWay: true, Types: []string{"dialog", "sheet", "accordion"}},
		{Name: "text", Kind: KindString, Types: []string{"heading", "text", "label", "link", "code", "badge", "output"}},
		{Name: "label", Kind: KindString, Types: []string{"button"}},
		{Name: "src", Kind: KindString, Types: []string{"image", "avatar"}},
		{Name: "value", Kind: KindString, Types: []string{"stat"}},
		{Name: "delta", Kind: KindString, Types: []string{"stat"}},
		{Name: "items", Kind: KindList, Types: []string{"list", "select", "dropdown", "toggle-group"}},
		{Name: "rows", Kind: KindRows, Types: []string{"list", "table", "stat", "chart"}},
		{Name: "selected", Kind: KindRow, TwoWay: true, Types: []string{"list", "table"}},
		{Name: "items", Kind: KindList, Types: []string{"chart", "menubar", "app-menu", "navigation-menu"}},
		{Name: "open", Kind: KindBool, TwoWay: true, Types: []string{"collapsible"}},
		{Name: "value", Kind: KindNumber, TwoWay: true, Types: []string{"carousel"}},
		{Name: "value", Kind: KindString, Types: []string{PagesType}},
		{Name: "value", Kind: KindString, TwoWay: true, Types: []string{"chart", "menubar", "navigation-menu", "resizable"}},
		{Name: "enabled", Kind: KindBool, Types: slices.Clone(interactiveTypes)},
		{Name: "error", Kind: KindString, Types: slices.Clone(validatedTypes)},
		{Name: "visible", Kind: KindBool},
		{Name: "state", Kind: KindString},
	}, interactiveBindingTargets()...)
}

// EventTargets lists every event a view can map to an action. A dropdown's click
// is the item picked, since opening its menu chooses nothing. A page's load runs
// once, when its view first opens in a running application; no action runs in
// Constructor, so it has no effect on the canvas or in Preview.
func EventTargets() []EventTarget {
	return []EventTarget{
		{Name: "click", Types: []string{"button", "iconbutton", "link", "dropdown", "breadcrumb", "list", "theme-toggle"}},
		{Name: "change", Types: append([]string{"input", "textarea", "search", "checkbox", "switch", "select", "dropdown", "slider",
			"radio-group", "toggle-group", "date", "color-picker", "tabs", "pagination", "list",
			"carousel", "chart", "collapsible", "menubar", "app-menu", "navigation-menu", "resizable"}, interactiveChangeTypes...)},
		{Name: "submit", Types: []string{"form"}},
		{Name: "load", Types: []string{"page"}},
	}
}

// openViewPrefix begins the action that shows another view in its own window:
// open:settings shows settings.view.json. It is built in, because a view must be
// reachable without changing main.go, and Register already holds every model.
const openViewPrefix = "open:"

// OpenViewAction is the action that shows a view.
func OpenViewAction(view string) string { return openViewPrefix + view }

// OpenedView returns the view an action shows, if that is what it does.
func OpenedView(action string) (string, bool) { return strings.CutPrefix(action, openViewPrefix) }

// InteractiveTypes lists the components that take input.
func InteractiveTypes() []string { return slices.Clone(interactiveTypes) }

var (
	interactiveTypes = append([]string{"button", "iconbutton", "link", "input", "textarea", "search", "checkbox", "switch",
		"select", "dropdown", "slider", "radio-group", "toggle-group", "date", "color-picker", "tabs",
		"pagination", "breadcrumb", "list", "accordion", "theme-toggle",
		"carousel", "chart", "collapsible", "menubar", "app-menu", "navigation-menu", "resizable"}, interactiveEnabledTypes...)
	// choosingTypes report a single chosen item as a string. For tabs it is the
	// tab's node ID, and for a multiple toggle-group a comma-separated list.
	choosingTypes = []string{"select", "dropdown", "radio-group", "toggle-group", "tabs", "pagination", "breadcrumb", "list"}
)

// BindingTargetsFor lists what can be bound on a component type, including
// the properties of a project component, and the choices and style values that
// set how a built-in one looks: see AppearanceTargets.
func BindingTargetsFor(nodeType string) []BindingTarget {
	var targets []BindingTarget
	if component, ok := projectComponents[nodeType]; ok {
		for _, property := range component.Props {
			targets = append(targets, component.bindingTarget(property, nil))
		}
	}
	// The window root is always shown, so nothing can hide it.
	spec, _ := Component(nodeType)
	for _, target := range BindingTargets() {
		if target.Types == nil && !spec.RootOnly || slices.Contains(target.Types, nodeType) {
			targets = append(targets, target)
		}
	}
	for _, target := range AppearanceTargets(nodeType) {
		if !slices.ContainsFunc(targets, func(t BindingTarget) bool { return t.Name == target.Name }) {
			targets = append(targets, target)
		}
	}
	return targets
}

// builtInTarget finds what a property means on a built-in component. A name can
// mean different things on different components, so the entries are tried in order.
func builtInTarget(name, nodeType string) (BindingTarget, bool) {
	if target, ok := builtInPlainTarget(name, nodeType); ok {
		return target, true
	}
	return AppearanceTarget(name, nodeType)
}

// StyleBindingPrefix begins the binding of a style value: "style.background" binds
// a node's background, as {row.colour} in its style fills it from a row.
const StyleBindingPrefix = "style."

// boundStyles are the style values a binding can set, which are the ones that say how
// a component looks rather than where it goes. A row can fill in any style value,
// since a row is made anew for its value.
var boundStyles = []string{"color", "background", "border-color", "width", "height", "opacity"}

// BoundStyles lists the style values a binding can set.
func BoundStyles() []string { return slices.Clone(boundStyles) }

// boundChoices are the properties of choices a binding can set, with the components
// whose own widgets show them. Each changes only how a component looks, so a running
// view can show a new one in place. Tabs and a popover show a variant on widgets made
// from their children, which a binding does not reach, and a theme toggle's variant is
// what it is made of. A row can fill in any property, since a row is made anew for its
// value.
var boundChoices = map[string][]string{
	"variant": {"badge", "button", "iconbutton", "alert", "toggle", "toggle-group", "dropdown"},
}

// AppearanceTargets lists what a binding can set of how a built-in component looks:
// its variant, where it has one, and the style values in BoundStyles. They are
// one-way, and checked as the file's own values are: a value the component cannot
// take shows its default, and is reported.
func AppearanceTargets(nodeType string) []BindingTarget {
	spec, known := componentByType[nodeType]
	if !known || spec.RootOnly || nodeType == DataSourceType || nodeType == "go-element" {
		return nil
	}
	var targets []BindingTarget
	for _, field := range RuntimeProps(spec) {
		if field.Type == "select" && slices.Contains(boundChoices[field.Key], nodeType) {
			targets = append(targets, BindingTarget{Name: field.Key, Kind: KindString, Types: []string{nodeType}})
		}
	}
	for _, key := range boundStyles {
		targets = append(targets, BindingTarget{Name: StyleBindingPrefix + key, Kind: KindString, Types: []string{nodeType}})
	}
	return targets
}

// AppearanceTarget finds a binding of how a component looks by name.
func AppearanceTarget(name, nodeType string) (BindingTarget, bool) {
	for _, target := range AppearanceTargets(nodeType) {
		if target.Name == name {
			return target, true
		}
	}
	return BindingTarget{}, false
}

// IsAppearanceTarget reports a binding that sets how a component looks.
func IsAppearanceTarget(name, nodeType string) bool {
	if _, plain := builtInPlainTarget(name, nodeType); plain {
		return false
	}
	_, ok := AppearanceTarget(name, nodeType)
	return ok
}

// builtInPlainTarget finds a property in the table of BindingTargets.
func builtInPlainTarget(name, nodeType string) (BindingTarget, bool) {
	for _, target := range BindingTargets() {
		if target.Name == name && (target.Types == nil || slices.Contains(target.Types, nodeType)) {
			return target, true
		}
	}
	return BindingTarget{}, false
}

// EventTargetsFor lists the events a component type raises.
func EventTargetsFor(nodeType string) []EventTarget {
	var events []EventTarget
	if component, ok := projectComponents[nodeType]; ok {
		for _, name := range component.Events {
			events = append(events, EventTarget{Name: name, Types: []string{nodeType}})
		}
	}
	for _, event := range EventTargets() {
		if slices.Contains(event.Types, nodeType) {
			events = append(events, event)
		}
	}
	return events
}

// Binding connects a node property to a manifest property. Field order is the
// order view files are written in.
type Binding struct {
	Source string `json:"source"`
	Mode   string `json:"mode"`
}

// Bindings decodes the node's "bindings" field.
func (n *Node) Bindings() (map[string]Binding, error) {
	raw, ok := n.Extra["bindings"]
	if !ok {
		return nil, nil
	}
	var bindings map[string]Binding
	if err := json.Unmarshal(raw, &bindings); err != nil {
		return nil, fmt.Errorf("bindings must map properties to a source and mode")
	}
	return bindings, nil
}

// Events decodes the node's "events" field.
func (n *Node) Events() (map[string]string, error) {
	raw, ok := n.Extra["events"]
	if !ok {
		return nil, nil
	}
	var events map[string]string
	if err := json.Unmarshal(raw, &events); err != nil {
		return nil, fmt.Errorf("events must map events to action names")
	}
	return events, nil
}
