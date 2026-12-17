package viewdoc

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/hints"
)

// ComponentsDir holds a project's component files, inside its views directory.
const ComponentsDir = "components"

// ComponentExtension ends a component file's name. The rest of the name is the
// type a view uses.
const ComponentExtension = ".component.json"

// slotType marks where a component places the children given to it.
const slotType = "slot"

// ProjectProperty is a value a component accepts. Its inner nodes read it by
// writing {name} in a property or style.
type ProjectProperty struct {
	Name    string `json:"name"`
	Label   string `json:"label,omitempty"`
	Type    string `json:"type,omitempty"`
	Default any    `json:"default,omitempty"`
	Help    string `json:"help,omitempty"`
}

// ProjectComponent is a reusable component defined as data. It is built only
// from other components, so it needs no compiling and draws in every skin.
type ProjectComponent struct {
	Version     int    `json:"version"`
	Label       string `json:"label,omitempty"`
	Description string `json:"description,omitempty"`
	// Category is the Library section it is listed in, one of ComponentCategories.
	// Empty, or a section this version has not heard of, is the Project section.
	Category string            `json:"category,omitempty"`
	Props    []ProjectProperty `json:"props,omitempty"`
	// Events names the actions a user of the component can attach. An inner node
	// raises one with an event such as {"click": "{press}"}.
	Events []string `json:"events,omitempty"`
	Root   *Node    `json:"root"`
	// Type is the file's name.
	Type string `json:"-"`
}

// ComponentEvent is a component's own event as it happens: press on the
// stat-tile whose node is tiles/total.
type ComponentEvent struct {
	Component string `json:"component"`
	Node      string `json:"node"`
	Event     string `json:"event"`
}

// EmitsKey holds, on an expanded node, the component events each of its own
// events raises. Those fire whether or not any Go is connected to them.
const EmitsKey = "emits"

// ProjectComponents maps component types to their definitions.
type ProjectComponents map[string]*ProjectComponent

var componentType = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// ProjectCategory is the Library section a component is in unless it says otherwise.
const ProjectCategory = "project"

// ComponentCategories are the Library sections a project's component can go in.
var ComponentCategories = []string{ProjectCategory, "layout", "text", "inputs", "display"}

// CheckComponentName says what is wrong with a name for a component, which is its file
// name and the type a view uses. It knows nothing of the components already in a project.
func CheckComponentName(name string) error {
	if !componentType.MatchString(name) {
		return fmt.Errorf("the file name %q must be lowercase words joined by hyphens", name)
	}
	if _, builtIn := componentByType[name]; builtIn || name == slotType {
		return fmt.Errorf("%q is a built-in component; choose another file name", name)
	}
	return nil
}

// LoadProjectComponents reads every component file beneath dir. A project with
// no components directory has none.
func LoadProjectComponents(fsys fs.FS, dir string) (ProjectComponents, error) {
	folder := path.Join(dir, ComponentsDir)
	entries, err := fs.ReadDir(fsys, folder)
	if errors.Is(err, fs.ErrNotExist) {
		return ProjectComponents{}, nil
	}
	if err != nil {
		return nil, err
	}
	components := ProjectComponents{}
	for _, entry := range entries {
		name, ok := strings.CutSuffix(entry.Name(), ComponentExtension)
		if !ok || entry.IsDir() {
			continue
		}
		file := path.Join(folder, entry.Name())
		data, err := fs.ReadFile(fsys, file)
		if err != nil {
			return nil, err
		}
		component, err := ParseProjectComponent(name, data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		components[name] = component
	}
	return components, nil
}

// ParseProjectComponent reads one component file.
func ParseProjectComponent(name string, data []byte) (*ProjectComponent, error) {
	if err := CheckComponentName(name); err != nil {
		return nil, err
	}
	var component ProjectComponent
	if err := json.Unmarshal(data, &component); err != nil {
		return nil, errors.New("invalid JSON at " + hints.JSON(data, err))
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(data, &fields) == nil {
		known := []string{"version", "label", "description", "category", "props", "events", "root"}
		for _, key := range sortedStringKeys(fields) {
			if !slices.Contains(known, key) {
				return nil, fmt.Errorf("unknown key %q%s", key, hints.DidYouMean(key, known))
			}
		}
	}
	if component.Version != SchemaVersion {
		return nil, fmt.Errorf("version must be %d", SchemaVersion)
	}
	if component.Root == nil || component.Root.Type == "" {
		return nil, errors.New("root must be a node with a type")
	}
	if component.Root.Type == slotType {
		return nil, errors.New("root cannot be a slot")
	}
	var hollow bool
	component.Root.Walk(func(node *Node) bool {
		hollow = hollow || slices.Contains(node.Children, nil)
		return !hollow
	})
	if hollow {
		return nil, errors.New("children cannot be null")
	}
	seen := map[string]bool{}
	for _, property := range component.Props {
		if property.Name == "" {
			return nil, errors.New("every property needs a name")
		}
		if seen[property.Name] {
			return nil, fmt.Errorf("property %q is declared twice", property.Name)
		}
		seen[property.Name] = true
	}
	component.Type = name
	if err := component.checkReferences(); err != nil {
		return nil, err
	}
	return &component, nil
}

// checkReferences catches a misspelt {name}, which would otherwise display as
// literal text.
func (c *ProjectComponent) checkReferences() error {
	var problem error
	check := func(text string, names []string) {
		for _, match := range reference.FindAllStringSubmatch(text, -1) {
			if problem == nil && !slices.Contains(names, match[1]) {
				problem = fmt.Errorf("{%s} does not name a declared property or event%s", match[1], hints.DidYouMean(match[1], names))
			}
		}
	}
	c.Root.Walk(func(node *Node) bool {
		for _, value := range node.Props {
			if text, ok := value.(string); ok {
				check(text, c.propertyNames())
			}
		}
		for _, value := range node.Style {
			check(value, c.propertyNames())
		}
		var events map[string]string
		if raw, ok := node.Extra["events"]; ok && json.Unmarshal(raw, &events) == nil {
			for _, action := range events {
				check(action, c.Events)
			}
		}
		return problem == nil
	})
	return problem
}

// HasSlot reports whether the component accepts children.
func (c *ProjectComponent) HasSlot() bool {
	found := false
	c.Root.Walk(func(node *Node) bool {
		found = found || node.Type == slotType
		return !found
	})
	return found
}

func (c *ProjectComponent) declares(property string) bool {
	return slices.ContainsFunc(c.Props, func(p ProjectProperty) bool { return p.Name == property })
}

// bindingTarget is what binding the property means, for the editor and for lists.
// A binding reaches every inner node the property feeds, so it can only be two-way
// if they all are. active is the chain of components already being read.
func (c *ProjectComponent) bindingTarget(property ProjectProperty, active []string) BindingTarget {
	target := BindingTarget{Name: property.Name, Kind: KindString}
	fed, ok := c.feeds(property.Name, append(slices.Clone(active), c.Type))
	if ok {
		target.Kind, target.TwoWay = fed.Kind, fed.TwoWay
	}
	if property.Type != "" {
		target.Kind = BindingKind(property.Type)
	}
	return target
}

// feeds finds what {name} supplies inside the component.
func (c *ProjectComponent) feeds(name string, active []string) (BindingTarget, bool) {
	var found BindingTarget
	matched := false
	c.Root.Walk(func(node *Node) bool {
		for _, key := range sortedStringKeys(node.Props) {
			if inner, whole := wholeReference(node.Props[key]); !whole || inner != name {
				continue
			}
			target, ok := innerTarget(node.Type, key, active)
			if !ok {
				continue
			}
			if !matched {
				found = target
			}
			found.TwoWay = found.TwoWay && target.TwoWay
			matched = true
		}
		return true
	})
	return found, matched
}

// innerTarget is what a property means on a node inside a component: a binding
// target where there is one, otherwise the type of the plain property.
func innerTarget(nodeType, key string, active []string) (BindingTarget, bool) {
	if component, ok := projectComponents[nodeType]; ok {
		index := slices.IndexFunc(component.Props, func(p ProjectProperty) bool { return p.Name == key })
		if index < 0 || slices.Contains(active, nodeType) {
			return BindingTarget{}, false
		}
		return component.bindingTarget(component.Props[index], active), true
	}
	if target, ok := builtInTarget(key, nodeType); ok {
		return target, true
	}
	spec := componentByType[nodeType]
	index := slices.IndexFunc(spec.Props, func(field PropertySpec) bool { return field.Key == key })
	if index < 0 {
		return BindingTarget{}, false
	}
	return BindingTarget{Name: key, Kind: BindingKind(spec.Props[index].Type)}, true
}

// BindingKind turns a type from a component file or the catalogue into a value kind.
func BindingKind(propertyType string) string {
	switch propertyType {
	case KindBool:
		return KindBool
	case "number", KindNumber:
		return KindNumber
	case "list", KindList:
		return KindList
	}
	return KindString
}

// propertyType turns a value kind into the type the Inspector and lists show.
func propertyType(kind string) string {
	switch kind {
	case KindNumber:
		return "number"
	case KindList:
		return "list"
	}
	return kind
}

// bindingOnly reports a key that a built-in component takes only from a binding,
// such as enabled, so no value can be written to it.
func bindingOnly(nodeType, key string) bool {
	spec, known := componentByType[nodeType]
	if !known || slices.ContainsFunc(spec.Props, func(field PropertySpec) bool { return field.Key == key }) {
		return false
	}
	_, bindable := builtInTarget(key, nodeType)
	return bindable
}

// bindableNames lists what a use of the component can bind: its properties, and
// what the node at its root takes as a whole.
func (c *ProjectComponent) bindableNames(rootType string) []string {
	names := c.propertyNames()
	for _, target := range BindingTargets() {
		if _, ok := builtInTarget(target.Name, rootType); ok && !slices.Contains(names, target.Name) {
			names = append(names, target.Name)
		}
	}
	return names
}

// Expand returns a copy of root with every project component replaced by the
// nodes it stands for. The result holds only built-in types. An expanded node
// keeps its ID, and its inner nodes are named beneath it, so inner IDs are stable
// and cannot collide when a component is used twice.
func (c ProjectComponents) Expand(root *Node) (*Node, error) {
	return c.expand(root, nil, nil)
}

// Inline replaces each use of a component in a tree with a plain copy of what it stands
// for, so that the tree looks and behaves the same with the component gone. What was
// connected stays connected. It reports how many uses there were.
func (c ProjectComponents) Inline(root *Node, name string) (int, error) {
	component, ok := c[name]
	if !ok {
		return 0, fmt.Errorf("there is no component %q", name)
	}
	count := 0
	var visit func(*Node) error
	visit = func(node *Node) error {
		for _, child := range node.Children {
			if err := visit(child); err != nil {
				return err
			}
		}
		if node.Type != name {
			return nil
		}
		copied, err := component.instantiate(node, nil)
		if err != nil {
			return fmt.Errorf("node %q: %w", node.ID, err)
		}
		copied.Walk(func(n *Node) bool {
			n.ID = strings.ReplaceAll(n.ID, "/", "-")
			delete(n.Extra, EmitsKey)
			return true
		})
		*node = *copied
		count++
		return nil
	}
	return count, visit(root)
}

// ExpandAll is Expand for a tool that lists every problem. A mistake in how a
// component is used becomes an Issue and expansion carries on without that part.
// The error is only for what leaves nothing to expand, such as a component that
// contains itself.
func (c ProjectComponents) ExpandAll(root *Node) (*Node, []Issue, error) {
	var issues []Issue
	expanded, err := c.expand(root, nil, &issues)
	return expanded, issues, err
}

func (c ProjectComponents) expand(node *Node, active []string, issues *[]Issue) (*Node, error) {
	expanded := node
	if component, ok := c[node.Type]; ok {
		if slices.Contains(active, node.Type) {
			return nil, fmt.Errorf("component %q contains itself through %s", node.Type, strings.Join(active, " > "))
		}
		active = append(slices.Clone(active), node.Type)
		var err error
		if expanded, err = component.instantiate(node, issues); err != nil {
			return nil, fmt.Errorf("node %q: %w", node.ID, err)
		}
		if _, nested := c[expanded.Type]; nested {
			return c.expand(expanded, active, issues) // its root is a component as well
		}
	}
	copied := *expanded
	copied.Children = make([]*Node, 0, len(expanded.Children))
	for _, child := range expanded.Children {
		built, err := c.expand(child, active, issues)
		if err != nil {
			return nil, err
		}
		copied.Children = append(copied.Children, built)
	}
	return &copied, nil
}

// instance is what one use of a component supplies to its inner nodes.
type instance struct {
	component *ProjectComponent
	values    map[string]any
	bindings  map[string]json.RawMessage
	events    map[string]string
	forwarded map[string][]ComponentEvent // from a component enclosing this one
	id        string
	children  []*Node
	used      map[string]bool
}

func (c *ProjectComponent) instantiate(use *Node, issues *[]Issue) (*Node, error) {
	// problem stops the expansion, unless the caller is collecting them.
	problem := func(property, message string) error {
		if issues == nil {
			return errors.New(message)
		}
		*issues = append(*issues, Issue{NodeID: use.ID, Property: property, Message: message})
		return nil
	}
	if issues != nil {
		// Expansion drops the keys of the node it replaces, so this is the last look.
		*issues = append(*issues, nodeKeyIssues(use)...)
	}
	in := instance{component: c, values: map[string]any{}, children: use.Children, used: map[string]bool{}, id: use.ID}
	for _, property := range c.Props {
		in.values[property.Name] = property.Default
		if property.Default == nil {
			in.values[property.Name] = ""
		}
	}
	for _, name := range sortedStringKeys(use.Props) {
		if !c.declares(name) {
			if err := problem(name, fmt.Sprintf("component %q has no property %q%s", c.Type, name, hints.DidYouMean(name, c.propertyNames()))); err != nil {
				return nil, err
			}
			continue
		}
		in.values[name] = use.Props[name]
	}
	if raw, ok := use.Extra["bindings"]; ok {
		if err := json.Unmarshal(raw, &in.bindings); err != nil {
			return nil, errors.New("bindings must map properties to a source and mode")
		}
	}
	if raw, ok := use.Extra["events"]; ok {
		if err := json.Unmarshal(raw, &in.events); err != nil {
			return nil, errors.New("events must map events to action names")
		}
	}
	if raw, ok := use.Extra[EmitsKey]; ok {
		if err := json.Unmarshal(raw, &in.forwarded); err != nil {
			return nil, err
		}
	}
	root, err := in.copyNode(c.Root, use.ID, true)
	if err != nil {
		return nil, err
	}
	if len(root) != 1 {
		return nil, errors.New("root must be a single node")
	}
	result := root[0]
	result.ID, result.Name, result.Hidden, result.Tooltip = use.ID, use.Name, use.Hidden, use.Tooltip
	result.Instance = c.Type
	if motion, ok := use.Extra[MotionKey]; ok { // (how this use moves replaces how the component does)
		result.Extra[MotionKey] = motion
	}
	for key, value := range use.Style {
		if result.Style == nil {
			result.Style = map[string]string{}
		}
		result.Style[key] = value
	}
	for _, name := range sortedStringKeys(in.events) {
		if !slices.Contains(c.Events, name) {
			if err := problem(name, fmt.Sprintf("component %q has no event %q%s", c.Type, name, hints.DidYouMean(name, c.Events))); err != nil {
				return nil, err
			}
		}
	}
	// A binding that names no property of the component, such as visible, applies
	// to the component as a whole.
	for _, name := range sortedStringKeys(in.bindings) {
		if !in.used[name] {
			if c.declares(name) {
				if err := problem(name, fmt.Sprintf("nothing inside component %q shows property %q", c.Type, name)); err != nil {
					return nil, err
				}
				continue
			}
			_, builtIn := componentByType[result.Type]
			if _, bindable := builtInTarget(name, result.Type); issues != nil && builtIn && !bindable {
				valid := c.bindableNames(result.Type)
				*issues = append(*issues, Issue{NodeID: use.ID, Property: name, Message: fmt.Sprintf("component %q cannot bind this property; use one of %s%s",
					c.Type, strings.Join(valid, ", "), hints.DidYouMean(name, valid))})
				continue
			}
			if err := addBinding(result, name, in.bindings[name]); err != nil {
				return nil, err
			}
		}
	}
	return result, nil
}

func sortedStringKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// copyNode clones an inner node, returning several when the node is a slot.
func (in *instance) copyNode(node *Node, id string, isRoot bool) ([]*Node, error) {
	if node.Type == slotType {
		return in.children, nil
	}
	copied := *node
	copied.ID = id
	copied.Props, copied.Style, copied.Extra = nil, nil, map[string]json.RawMessage{}
	for key, value := range node.Extra {
		copied.Extra[key] = value
	}
	for key, value := range node.Style {
		if copied.Style == nil {
			copied.Style = map[string]string{}
		}
		text, _ := in.substitute(value).(string)
		copied.Style[key] = text
	}
	for key, value := range node.Props {
		resolved := fitValue(node.Type, key, in.substitute(value))
		if name, whole := wholeReference(value); whole {
			binding, bound := in.bindings[name]
			if bound {
				in.used[name] = true
				if err := addBinding(&copied, key, binding); err != nil {
					return nil, err
				}
			}
			// The component's default stays, for as long as the binding is empty. A
			// key that only binds has nowhere to keep a value. True is what enabled and
			// visible do anyway, but false would be ignored, so that is left to report.
			only := bindingOnly(node.Type, key)
			if empty(resolved) && bound || only && (bound || empty(resolved) || resolved == true) {
				continue
			}
		}
		if copied.Props == nil {
			copied.Props = map[string]any{}
		}
		copied.Props[key] = resolved
	}
	if err := in.copyEvents(&copied); err != nil {
		return nil, err
	}
	copied.Children = nil
	for index, child := range node.Children {
		name := child.ID
		if name == "" {
			name = fmt.Sprintf("%s-%d", child.Type, index)
		}
		built, err := in.copyNode(child, id+"/"+name, false)
		if err != nil {
			return nil, err
		}
		copied.Children = append(copied.Children, built...)
	}
	return []*Node{&copied}, nil
}

// fitValue turns a number or boolean into text where the inner property shows
// text: a whole reference keeps its type, and a component may declare a number.
func fitValue(typeName, key string, value any) any {
	switch value.(type) {
	case float64, bool:
	default:
		return value
	}
	index := slices.IndexFunc(componentByType[typeName].Props, func(field PropertySpec) bool { return field.Key == key })
	if index < 0 {
		return value
	}
	switch componentByType[typeName].Props[index].Type {
	case "string", "text", "url":
		return fmt.Sprint(value)
	}
	return value
}

// copyEvents connects inner events that name a component event. Every such event
// is also recorded in EmitsKey, so it fires with no action attached.
func (in *instance) copyEvents(node *Node) error {
	raw, ok := node.Extra["events"]
	if !ok {
		return nil
	}
	delete(node.Extra, "events")
	var events map[string]string
	if err := json.Unmarshal(raw, &events); err != nil {
		return errors.New("events must map events to action names")
	}
	connected := map[string]string{}
	emits := map[string][]ComponentEvent{}
	for event, action := range events {
		name, whole := wholeReference(action)
		if !whole {
			connected[event] = action
			continue
		}
		if !slices.Contains(in.component.Events, name) {
			return fmt.Errorf("component %q has no event %q", in.component.Type, name)
		}
		if target, ok := in.events[name]; ok {
			connected[event] = target
		}
		emits[event] = append([]ComponentEvent{{Component: in.component.Type, Node: in.id, Event: name}}, in.forwarded[name]...)
	}
	for key, value := range map[string]any{"events": connected, EmitsKey: emits} {
		if reflect.ValueOf(value).Len() == 0 {
			continue
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			return err
		}
		node.Extra[key] = encoded
	}
	return nil
}

func addBinding(node *Node, target string, binding json.RawMessage) error {
	bindings := map[string]json.RawMessage{}
	if raw, ok := node.Extra["bindings"]; ok {
		if err := json.Unmarshal(raw, &bindings); err != nil {
			return errors.New("bindings must map properties to a source and mode")
		}
	}
	bindings[target] = binding
	encoded, err := json.Marshal(bindings)
	if err != nil {
		return err
	}
	if node.Extra == nil {
		node.Extra = map[string]json.RawMessage{}
	}
	node.Extra["bindings"] = encoded
	return nil
}

var reference = regexp.MustCompile(`\{([A-Za-z][A-Za-z0-9_-]*)\}`)

func wholeReference(value any) (string, bool) {
	text, ok := value.(string)
	if !ok {
		return "", false
	}
	match := reference.FindStringSubmatch(text)
	if match == nil || match[0] != text {
		return "", false
	}
	return match[1], true
}

// substitute replaces {name} with a property. A value that is exactly one
// reference keeps its type, so numbers and booleans pass through.
func (in *instance) substitute(value any) any {
	if name, whole := wholeReference(value); whole {
		if resolved, ok := in.values[name]; ok {
			return resolved
		}
	}
	text, ok := value.(string)
	if !ok {
		return value
	}
	return reference.ReplaceAllStringFunc(text, func(match string) string {
		if resolved, ok := in.values[match[1:len(match)-1]]; ok {
			return fmt.Sprint(resolved)
		}
		return match
	})
}

// SlotType is the node that marks where a component places the children given to it.
const SlotType = slotType

// Expanded is the component as a view shows it with nothing supplied, its nodes named
// beneath id, for a preview of a component that is not in a file yet.
func (c *ProjectComponent) Expanded(id string) (*Node, error) {
	use := &Node{ID: id, Type: c.Type}
	if c.HasSlot() {
		use.Children = []*Node{{ID: id + "/children", Type: "text", Props: map[string]any{"text": slotSample, "muted": true}}}
	}
	return c.instantiate(use, nil)
}

// slotSample stands in for what a use of a component will put in its slot.
const slotSample = "Children go here"

// DesignRoot is the component's tree for its editor: each {name} filled in with its
// default, as a use with nothing supplied would be, and a slot standing as a line of
// text saying what it is. Unlike Expanded every node keeps its ID, because the editor
// finds what was pressed by those.
func (c *ProjectComponent) DesignRoot() *Node {
	in := instance{component: c, values: map[string]any{}}
	for _, property := range c.Props {
		in.values[property.Name] = property.Default
		if property.Default == nil {
			in.values[property.Name] = ""
		}
	}
	return in.designNode(c.Root)
}

func (in *instance) designNode(node *Node) *Node {
	if node.Type == slotType {
		return &Node{ID: node.ID, Type: "text", Props: map[string]any{"text": slotSample, "muted": true}}
	}
	copied := *node
	copied.Props, copied.Style = nil, nil
	for key, value := range node.Style {
		if copied.Style == nil {
			copied.Style = map[string]string{}
		}
		copied.Style[key], _ = in.substitute(value).(string)
	}
	for key, value := range node.Props {
		if copied.Props == nil {
			copied.Props = map[string]any{}
		}
		copied.Props[key] = fitValue(node.Type, key, in.substitute(value))
	}
	copied.Children = make([]*Node, 0, len(node.Children))
	for _, child := range node.Children {
		copied.Children = append(copied.Children, in.designNode(child))
	}
	return &copied
}

// Spec describes the component to the editor.
func (c *ProjectComponent) Spec() ComponentSpec {
	label := c.Label
	if label == "" {
		label = strings.ReplaceAll(c.Type, "-", " ")
		label = strings.ToUpper(label[:1]) + label[1:]
	}
	category := ProjectCategory
	if slices.Contains(ComponentCategories, c.Category) {
		category = c.Category
	}
	spec := ComponentSpec{
		Type: c.Type, Label: label, Category: category, Icon: "box", Description: c.Description,
		DefaultName: label, Container: c.HasSlot(), Runtime: true, Defaults: map[string]any{},
	}
	for _, property := range c.Props {
		kind := property.Type
		if kind == "" {
			kind = propertyType(c.bindingTarget(property, nil).Kind)
		}
		name := property.Label
		if name == "" {
			name = property.Name
		}
		spec.Props = append(spec.Props, PropertySpec{Key: property.Name, Label: name, Type: kind, Group: "Component", Help: property.Help, Default: property.Default})
		if property.Default != nil {
			spec.Defaults[property.Name] = property.Default
		}
	}
	return spec
}

// projectComponents are shown by the editor for the project it has open.
var projectComponents ProjectComponents

// UseProjectComponents makes a project's components available to the editor's
// Library, Inspector and canvas, replacing any set from another project.
func UseProjectComponents(components ProjectComponents) { projectComponents = components }

// CurrentProjectComponents is the set UseProjectComponents last installed.
func CurrentProjectComponents() ProjectComponents { return projectComponents }
