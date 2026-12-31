package constructor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

const (
	quickComponent      = "component"
	editComponentAction = "edit-component"
)

// maxNameWords is the most words of a control's text that make a sensible name. Beyond
// that the text is a sentence, and the name says what it is instead.
const maxNameWords = 3

// componentNames gives out names that are not yet taken.
type componentNames map[string]bool

func (taken componentNames) unique(name string) string {
	candidate := name
	for i := 2; taken[candidate]; i++ {
		candidate = name + "-" + strconv.Itoa(i)
	}
	taken[candidate] = true
	return candidate
}

var nameWord = regexp.MustCompile(`[A-Za-z0-9]+`)

// nameFrom makes a property or event name from text a person wrote, or gives role.
func nameFrom(text, role string) string {
	words := nameWord.FindAllString(text, -1)
	if len(words) == 0 || len(words) > maxNameWords || strings.ContainsFunc(text, func(r rune) bool { return r > 127 }) {
		return role
	}
	name := strings.ToLower(strings.Join(words, "-"))
	if name[0] < 'a' {
		return role
	}
	return name
}

// componentMaker takes a control apart into what a component holds and what its use
// supplies, so that the use behaves as the control did.
type componentMaker struct {
	component  *viewdoc.ProjectComponent
	properties componentNames
	events     componentNames
	byAction   map[string]string // an action used twice is one event
	byBinding  map[string]string // and a binding used twice one property
	bindings   map[string]json.RawMessage
	actions    map[string]string
}

// componentFrom turns a control and what is in it into a component, and into what takes
// its place. Each piece of text becomes a property named after it, with the design's text
// as its default, so that what is reused can say something else each time. What was
// wired stays wired: the component raises an event or takes a property for it, and the
// use connects that to the same action or source.
func componentFrom(node *viewdoc.Node) (*viewdoc.ProjectComponent, *viewdoc.Node, error) {
	data, err := json.Marshal(node)
	if err != nil {
		return nil, nil, err
	}
	root := &viewdoc.Node{}
	if err := json.Unmarshal(data, root); err != nil {
		return nil, nil, err
	}
	root.Name, root.Tooltip, root.Hidden, root.Locked = "", "", false, false
	m := &componentMaker{
		component: &viewdoc.ProjectComponent{Version: viewdoc.SchemaVersion, Root: root}, properties: componentNames{}, events: componentNames{},
		byAction: map[string]string{}, byBinding: map[string]string{}, bindings: map[string]json.RawMessage{}, actions: map[string]string{},
	}
	var failure error
	root.Walk(func(n *viewdoc.Node) bool {
		if err := m.take(n); err != nil {
			failure = err
		}
		return failure == nil
	})
	if failure != nil {
		return nil, nil, failure
	}
	use := &viewdoc.Node{Extra: map[string]json.RawMessage{}}
	if len(m.bindings) > 0 {
		if use.Extra["bindings"], err = json.Marshal(m.bindings); err != nil {
			return nil, nil, err
		}
	}
	if len(m.actions) > 0 {
		if use.Extra["events"], err = json.Marshal(m.actions); err != nil {
			return nil, nil, err
		}
	}
	return m.component, use, nil
}

func (m *componentMaker) take(n *viewdoc.Node) error {
	bound, err := m.takeBindings(n)
	if err != nil {
		return err
	}
	if err := m.takeEvents(n); err != nil {
		return err
	}
	for _, key := range []string{"text", "label", "title"} {
		text, ok := n.Props[key].(string)
		if !ok || text == "" || strings.Contains(text, "{") || bound[key] {
			continue
		}
		role := key
		if key == "text" && n.Type != "text" {
			role = n.Type
		}
		name := m.properties.unique(nameFrom(text, role))
		m.component.Props = append(m.component.Props, viewdoc.ProjectProperty{Name: name, Default: text})
		n.Props[key] = "{" + name + "}"
	}
	return nil
}

func (m *componentMaker) takeBindings(n *viewdoc.Node) (map[string]bool, error) {
	raw, ok := n.Extra["bindings"]
	if !ok {
		return nil, nil
	}
	delete(n.Extra, "bindings")
	var bindings map[string]json.RawMessage
	if err := json.Unmarshal(raw, &bindings); err != nil {
		return nil, fmt.Errorf("%s: bindings must map properties to a source and mode", n.ID)
	}
	bound := map[string]bool{}
	for _, target := range slices.Sorted(maps.Keys(bindings)) {
		var binding viewdoc.Binding
		if err := json.Unmarshal(bindings[target], &binding); err != nil {
			return nil, fmt.Errorf("%s: %s: %w", n.ID, target, err)
		}
		bound[target] = true
		key := string(bindings[target])
		name, seen := m.byBinding[key]
		if !seen {
			name = m.properties.unique(nameFrom(lastPart(binding.Source), target))
			m.byBinding[key] = name
			m.bindings[name] = bindings[target]
			property := viewdoc.ProjectProperty{Name: name}
			if value, has := n.Props[target]; has {
				property.Default = value
			}
			m.component.Props = append(m.component.Props, property)
		}
		if n.Props == nil {
			n.Props = map[string]any{}
		}
		n.Props[target] = "{" + name + "}"
	}
	return bound, nil
}

func (m *componentMaker) takeEvents(n *viewdoc.Node) error {
	raw, ok := n.Extra["events"]
	if !ok {
		return nil
	}
	var events map[string]string
	if err := json.Unmarshal(raw, &events); err != nil {
		return fmt.Errorf("%s: events must map events to action names", n.ID)
	}
	for _, event := range slices.Sorted(maps.Keys(events)) {
		action := events[event]
		name, seen := m.byAction[action]
		if !seen {
			name = m.events.unique(nameFrom(lastPart(action), "press"))
			m.byAction[action] = name
			m.actions[name] = action
			m.component.Events = append(m.component.Events, name)
		}
		events[event] = "{" + name + "}"
	}
	encoded, err := json.Marshal(events)
	if err != nil {
		return err
	}
	n.Extra["events"] = encoded
	return nil
}

// lastPart is a source or action without what it belongs to: save from home.save.
func lastPart(name string) string { return name[strings.LastIndex(name, ".")+1:] }

// makeComponent writes the component and puts it where the control was. Nothing in the
// document changes unless the file is one the project can load, and Undo brings the
// control back. The file stays: it is in the Library by then.
func (e *Editor) makeComponent(path string, node *viewdoc.Node, details *viewdoc.ProjectComponent) error {
	component, use, err := componentFrom(node)
	if err != nil {
		return err
	}
	component.Label, component.Description, component.Category = details.Label, details.Description, details.Category
	data, err := json.MarshalIndent(component, "", "  ")
	if err != nil {
		return err
	}
	name := strings.TrimSuffix(filepath.Base(path), viewdoc.ComponentExtension)
	if _, err := viewdoc.ParseProjectComponent(name, data); err != nil {
		return err
	}
	if !bytes.HasSuffix(data, []byte("\n")) {
		data = append(data, '\n')
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	if _, err := e.reloadComponents(); err != nil {
		return err
	}
	return e.Document.ReplaceWithComponent(node.ID, name, use.Extra)
}
