package constructor

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

const (
	// componentExtra is where a component's document holds everything of the file but
	// its tree: the project's extra fields go through history, so undo covers it.
	componentExtra    = "component"
	componentWindowID = "component"
	componentStageID  = "fluidui-component-stage"
	componentWidth    = 640
	componentHeight   = 400
)

// newComponentDocument puts a component on a page of its own, because the canvas,
// Inspector, Layers and history all work on a window with a page at its root. The page
// is the neutral stage: it is not part of the component and is never saved. extra is
// the project's, so that the component is seen in the project's look.
func newComponentDocument(component *viewdoc.ProjectComponent, extra map[string]json.RawMessage) (*Document, error) {
	page, err := viewdoc.NewNode("page", componentStageID)
	if err != nil {
		return nil, err
	}
	page.Name = "Stage"
	page.Props["padding"], page.Props["scroll"] = "32px", false
	project := viewdoc.NewProject()
	project.Name = component.Type
	project.Extra = maps.Clone(extra)
	if project.Extra == nil {
		project.Extra = map[string]json.RawMessage{}
	}
	if err := setComponentDetails(project, component); err != nil {
		return nil, err
	}
	if component.Root != nil {
		root, err := copyNode(component.Root)
		if err != nil {
			return nil, err
		}
		nameNodes(root)
		page.Children = []*viewdoc.Node{root}
	}
	project.Windows = []*viewdoc.Window{{ID: componentWindowID, Name: "component", Title: component.Type, Width: componentWidth, Height: componentHeight, Root: page}}
	doc, err := NewDocument(project)
	if err != nil {
		return nil, fmt.Errorf("%s cannot be shown: %w", component.Type, err)
	}
	if len(page.Children) > 0 {
		doc.Select(page.Children[0].ID, false)
	}
	return doc, nil
}

// nameNodes gives a node with no ID one, or a new one if another has it, because a
// component file may leave them out and the editor cannot without them.
func nameNodes(root *viewdoc.Node) {
	used := map[string]bool{componentStageID: true}
	root.Walk(func(n *viewdoc.Node) bool {
		if n.ID != "" && !used[n.ID] {
			used[n.ID] = true
			return true
		}
		base := n.ID
		if base == "" {
			base = n.Type
		}
		for i := 1; ; i++ {
			if id := base + "_" + strconv.Itoa(i); !used[id] {
				n.ID, used[id] = id, true
				return true
			}
		}
	})
}

func copyNode(node *viewdoc.Node) (*viewdoc.Node, error) {
	data, err := json.Marshal(node)
	if err != nil {
		return nil, err
	}
	copied := &viewdoc.Node{}
	if err := json.Unmarshal(data, copied); err != nil {
		return nil, err
	}
	return copied, nil
}

func setComponentDetails(project *viewdoc.Project, component *viewdoc.ProjectComponent) error {
	details := *component
	details.Root = nil
	data, err := json.Marshal(details)
	if err != nil {
		return err
	}
	project.Extra[componentExtra] = data
	return nil
}

func componentDetails(project *viewdoc.Project) (*viewdoc.ProjectComponent, error) {
	details := &viewdoc.ProjectComponent{}
	if err := json.Unmarshal(project.Extra[componentExtra], details); err != nil {
		return nil, err
	}
	details.Type = project.Name
	return details, nil
}

// componentStage is the page a component document holds its component on.
func (d *Document) componentStage() *viewdoc.Node { return d.Project.Windows[0].Root }

// component is what the document holds, as a file would. The root is nil on an empty
// stage, and shared with the document.
func (d *Document) component() (*viewdoc.ProjectComponent, error) {
	details, err := componentDetails(d.Project)
	if err != nil {
		return nil, err
	}
	if stage := d.componentStage(); len(stage.Children) > 0 {
		details.Root = stage.Children[0]
	}
	return details, nil
}

// componentFile is the document as a file, in the bytes the loader will read. Each
// reason it could not load is said in words, because a file that does not parse stops
// every component in the project from loading.
func (d *Document) componentFile() ([]byte, error) {
	component, err := d.component()
	if err != nil {
		return nil, err
	}
	if component.Root == nil {
		return nil, errors.New("there is nothing in this component yet: add a control to it first")
	}
	if len(d.componentStage().Children) > 1 {
		return nil, errors.New("a component is one control: put these in a Column or a Row, so that they are one")
	}
	root, err := copyNode(component.Root)
	if err != nil {
		return nil, err
	}
	root.Name, root.Tooltip, root.Hidden, root.Locked = "", "", false, false
	component.Root = root
	component.Version = viewdoc.SchemaVersion
	data, err := json.MarshalIndent(component, "", "  ")
	if err != nil {
		return nil, err
	}
	if _, err := viewdoc.ParseProjectComponent(component.Type, data); err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// editDetails changes what the file says besides its tree, as one undoable step.
func (d *Document) editDetails(label string, change func(*viewdoc.ProjectComponent) error) error {
	return d.edit(label, func(next *Document) error {
		details, err := componentDetails(next.Project)
		if err != nil {
			return err
		}
		if err := change(details); err != nil {
			return err
		}
		return setComponentDetails(next.Project, details)
	})
}

// SetComponentTree replaces everything in the component. It goes through the document
// so that one Undo takes it back, however much it changed.
func (d *Document) SetComponentTree(label string, root *viewdoc.Node) error {
	return d.edit(label, func(next *Document) error {
		copied, err := copyNode(root)
		if err != nil {
			return err
		}
		nameNodes(copied)
		next.componentStage().Children = []*viewdoc.Node{copied}
		next.Selected, next.Selection = copied.ID, []string{copied.ID}
		return nil
	})
}

// ExposeProperty makes a property of an inner node something each use can set. What the
// node says now is the default, so nothing changes until a use says otherwise.
func (d *Document) ExposeProperty(id, key, name, label string) error {
	return d.edit("Expose "+key, func(next *Document) error {
		node := next.Node(id)
		if node == nil || node.ID == componentStageID {
			return fmt.Errorf("there is no control %q in this component", id)
		}
		details, err := componentDetails(next.Project)
		if err != nil {
			return err
		}
		if name == "" {
			name = nameFrom(key, key)
		}
		if !propertyName.MatchString(name) {
			return fmt.Errorf("%q cannot name a property: use letters, digits and hyphens, starting with a letter", name)
		}
		if _, whole := wholeProperty(node.Props[key]); whole {
			return fmt.Errorf("%s of %s is already exposed", key, id)
		}
		property := viewdoc.ProjectProperty{Name: name, Label: label, Default: node.Props[key]}
		if property.Default == nil {
			if field, known := offeredField(node.Type, key); known {
				property.Default = field.Default
			}
		}
		if !slices.ContainsFunc(details.Props, func(p viewdoc.ProjectProperty) bool { return p.Name == name }) {
			details.Props = append(details.Props, property)
		}
		if node.Props == nil {
			node.Props = map[string]any{}
		}
		node.Props[key] = "{" + name + "}"
		return setComponentDetails(next.Project, details)
	})
}

func offeredField(typeName, key string) (viewdoc.PropertySpec, bool) {
	spec, known := viewdoc.Component(typeName)
	if !known {
		return viewdoc.PropertySpec{}, false
	}
	index := slices.IndexFunc(spec.Props, func(p viewdoc.PropertySpec) bool { return p.Key == key })
	if index < 0 {
		return viewdoc.PropertySpec{}, false
	}
	return spec.Props[index], true
}

// RemoveProperty stops exposing a property. What used it goes back to saying its
// default, so that the component looks as it did.
func (d *Document) RemoveProperty(name string) error {
	return d.edit("Remove "+name, func(next *Document) error {
		details, err := componentDetails(next.Project)
		if err != nil {
			return err
		}
		index := slices.IndexFunc(details.Props, func(p viewdoc.ProjectProperty) bool { return p.Name == name })
		if index < 0 {
			return fmt.Errorf("this component has no property %q", name)
		}
		value := details.Props[index].Default
		reference := "{" + name + "}"
		next.componentStage().Walk(func(n *viewdoc.Node) bool {
			for key, held := range n.Props {
				text, ok := held.(string)
				switch {
				case !ok:
				case text == reference && value == nil:
					delete(n.Props, key)
				case text == reference:
					n.Props[key] = value
				case strings.Contains(text, reference):
					n.Props[key] = strings.ReplaceAll(text, reference, fmt.Sprint(value))
				}
			}
			for key, text := range n.Style {
				n.Style[key] = strings.ReplaceAll(text, reference, fmt.Sprint(value))
			}
			return true
		})
		details.Props = slices.Delete(details.Props, index, index+1)
		return setComponentDetails(next.Project, details)
	})
}

// SetPropertyDefault changes what a use says when it says nothing.
func (d *Document) SetPropertyDefault(name string, value any) error {
	return d.editDetails("Change "+name, func(details *viewdoc.ProjectComponent) error {
		index := slices.IndexFunc(details.Props, func(p viewdoc.ProjectProperty) bool { return p.Name == name })
		if index < 0 {
			return fmt.Errorf("this component has no property %q", name)
		}
		details.Props[index].Default = value
		return nil
	})
}

// RaiseEvent has an inner control raise one of the component's own events, which a use
// connects to an action. It fires with no Go written.
func (d *Document) RaiseEvent(id, event, name string) error {
	return d.edit("Raise "+name, func(next *Document) error {
		node := next.Node(id)
		if node == nil || node.ID == componentStageID {
			return fmt.Errorf("there is no control %q in this component", id)
		}
		if !propertyName.MatchString(name) {
			return fmt.Errorf("%q cannot name an event: use letters, digits and hyphens, starting with a letter", name)
		}
		details, err := componentDetails(next.Project)
		if err != nil {
			return err
		}
		if !slices.Contains(details.Events, name) {
			details.Events = append(details.Events, name)
		}
		events := map[string]string{}
		if raw, ok := node.Extra["events"]; ok {
			if err := json.Unmarshal(raw, &events); err != nil {
				return fmt.Errorf("%s: events must map events to action names", id)
			}
		}
		events[event] = "{" + name + "}"
		data, err := json.Marshal(events)
		if err != nil {
			return err
		}
		if node.Extra == nil {
			node.Extra = map[string]json.RawMessage{}
		}
		node.Extra["events"] = data
		return setComponentDetails(next.Project, details)
	})
}

// RemoveEvent stops raising a component event, and whatever inside raised it.
func (d *Document) RemoveEvent(name string) error {
	return d.edit("Remove "+name, func(next *Document) error {
		details, err := componentDetails(next.Project)
		if err != nil {
			return err
		}
		index := slices.Index(details.Events, name)
		if index < 0 {
			return fmt.Errorf("this component has no event %q", name)
		}
		var failure error
		next.componentStage().Walk(func(n *viewdoc.Node) bool {
			raw, ok := n.Extra["events"]
			if !ok {
				return true
			}
			events := map[string]string{}
			if err := json.Unmarshal(raw, &events); err != nil {
				failure = err
				return false
			}
			maps.DeleteFunc(events, func(_, action string) bool { return action == "{"+name+"}" })
			delete(n.Extra, "events")
			if len(events) > 0 {
				if n.Extra["events"], err = json.Marshal(events); err != nil {
					failure = err
				}
			}
			return failure == nil
		})
		if failure != nil {
			return failure
		}
		details.Events = slices.Delete(details.Events, index, index+1)
		return setComponentDetails(next.Project, details)
	})
}

// AddSlot marks where a use's children go, at the end of a container.
func (d *Document) AddSlot(parentID string) error {
	return d.edit("Add slot", func(next *Document) error {
		parent := next.Node(parentID)
		if parent == nil || parent.ID == componentStageID {
			return errors.New("choose the container its children should go in")
		}
		if spec, known := viewdoc.Component(parent.Type); !known || !spec.Container {
			return fmt.Errorf("%s cannot hold children: choose a container", parent.Type)
		}
		stage := next.componentStage()
		slot := false
		stage.Walk(func(n *viewdoc.Node) bool {
			slot = slot || n.Type == viewdoc.SlotType
			return !slot
		})
		if slot {
			return errors.New("this component already has a slot")
		}
		node := &viewdoc.Node{ID: next.nextID(viewdoc.SlotType), Type: viewdoc.SlotType}
		parent.Children = append(parent.Children, node)
		next.Selected, next.Selection = node.ID, []string{node.ID}
		return nil
	})
}

// wholeProperty is the property a value entirely is, as {name}.
func wholeProperty(value any) (string, bool) {
	text, ok := value.(string)
	if !ok || !propertyReference.MatchString(text) {
		return "", false
	}
	return strings.Trim(text, "{}"), true
}
