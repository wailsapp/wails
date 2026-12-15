// Package constructor edits the Wails Constructor version-1 document with a
// native FluidUI. Project data outside the visual designer is retained verbatim.
package viewdoc

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"

	"github.com/wailsapp/wails/v3/internal/fluidui/hints"
)

const SchemaVersion = 1

type Project struct {
	Version int                        `json:"version"`
	Name    string                     `json:"name"`
	Windows []*Window                  `json:"windows"`
	Extra   map[string]json.RawMessage `json:"-"`
}

type Window struct {
	ID     string                     `json:"id"`
	Name   string                     `json:"name"`
	Title  string                     `json:"title"`
	Width  int                        `json:"width"`
	Height int                        `json:"height"`
	Root   *Node                      `json:"root"`
	Extra  map[string]json.RawMessage `json:"-"`
}

type Node struct {
	ID       string                     `json:"id"`
	Type     string                     `json:"type"`
	Name     string                     `json:"name,omitempty"`
	Props    map[string]any             `json:"props,omitempty"`
	Style    map[string]string          `json:"style,omitempty"`
	Children []*Node                    `json:"children,omitempty"`
	Hidden   bool                       `json:"hidden,omitempty"`
	Locked   bool                       `json:"locked,omitempty"`
	Tooltip  string                     `json:"tooltip,omitempty"`
	Extra    map[string]json.RawMessage `json:"-"`
	// Instance is the project component this node was expanded from, for what has to
	// know it once the file's own node has gone, such as a scene's pairs.
	Instance string `json:"-"`
}

var projectKeys = []string{"version", "name", "windows"}
var windowKeys = []string{"id", "name", "title", "width", "height", "root"}
var nodeKeys = []string{"id", "type", "name", "props", "style", "children", "hidden", "locked", "tooltip"}

func decodePreserved(data []byte, target any, keys []string) (map[string]json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, nestedError(data, err)
	}
	if err := json.Unmarshal(data, target); err != nil {
		return nil, nestedError(data, err)
	}
	for _, key := range keys {
		delete(fields, key)
	}
	return fields, nil
}

// nestedError records where a value starts, keeping the innermost when values nest.
func nestedError(data []byte, err error) error {
	var nested *hints.Nested
	if errors.As(err, &nested) {
		return err
	}
	return &hints.Nested{Raw: data, Err: err}
}

func encodePreserved(value any, extra map[string]json.RawMessage, keys []string) ([]byte, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	fields := make(map[string]json.RawMessage, len(extra)+len(keys))
	for k, v := range extra {
		fields[k] = v
	}
	for _, k := range keys {
		delete(fields, k)
	}
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	return orderedObject(fields, keys)
}

// orderedObject writes the known keys in their usual order so that a saved file
// stays readable. A key that holds the nested content goes last, after any others.
func orderedObject(fields map[string]json.RawMessage, keys []string) ([]byte, error) {
	nested := map[string]bool{"windows": true, "root": true, "children": true}
	order := make([]string, 0, len(fields))
	for _, key := range keys {
		if _, ok := fields[key]; ok && !nested[key] {
			order = append(order, key)
		}
	}
	extras := make([]string, 0, len(fields))
	for key := range fields {
		if !slices.Contains(keys, key) {
			extras = append(extras, key)
		}
	}
	slices.Sort(extras)
	order = append(order, extras...)
	for _, key := range keys {
		if _, ok := fields[key]; ok && nested[key] {
			order = append(order, key)
		}
	}
	var out bytes.Buffer
	out.WriteByte('{')
	for index, key := range order {
		if index > 0 {
			out.WriteByte(',')
		}
		name, err := json.Marshal(key)
		if err != nil {
			return nil, err
		}
		out.Write(name)
		out.WriteByte(':')
		out.Write(fields[key])
	}
	out.WriteByte('}')
	return out.Bytes(), nil
}

func (p Project) MarshalJSON() ([]byte, error) {
	type plain Project
	return encodePreserved(plain(p), p.Extra, projectKeys)
}
func (p *Project) UnmarshalJSON(data []byte) error {
	type plain Project
	var value plain
	extra, err := decodePreserved(data, &value, projectKeys)
	if err == nil {
		*p = Project(value)
		p.Extra = extra
	}
	return err
}
func (w Window) MarshalJSON() ([]byte, error) {
	type plain Window
	return encodePreserved(plain(w), w.Extra, windowKeys)
}
func (w *Window) UnmarshalJSON(data []byte) error {
	type plain Window
	var value plain
	extra, err := decodePreserved(data, &value, windowKeys)
	if err == nil {
		*w = Window(value)
		w.Extra = extra
	}
	return err
}
func (n Node) MarshalJSON() ([]byte, error) {
	type plain Node
	return encodePreserved(plain(n), n.Extra, nodeKeys)
}
func (n *Node) UnmarshalJSON(data []byte) error {
	type plain Node
	var value plain
	extra, err := decodePreserved(data, &value, nodeKeys)
	if err == nil {
		*n = Node(value)
		n.Extra = extra
	}
	return err
}

// Walk visits a subtree in document order. Returning false skips that subtree.
func (n *Node) Walk(visit func(*Node) bool) {
	if n == nil || !visit(n) {
		return
	}
	for _, child := range n.Children {
		child.Walk(visit)
	}
}

// NewProject starts with a small, editable preferences window.
func NewProject() *Project {
	makeNode := func(kind, id, name string, props map[string]any, children ...*Node) *Node {
		n, _ := NewNode(kind, id)
		n.Name = name
		for k, v := range props {
			n.Props[k] = v
		}
		n.Children = children
		return n
	}
	heading := makeNode("heading", "heading", "Heading", map[string]any{"text": "Make yourself at home", "level": 2})
	intro := makeNode("text", "intro", "Introduction", map[string]any{"text": "A workspace that feels like yours. Adjust the essentials below.", "muted": true})
	name := makeNode("input", "display-name", "Display name", map[string]any{"label": "Display name", "placeholder": "Your name", "value": "Alex Morgan"})
	role := makeNode("select", "role", "Role", map[string]any{"label": "Your role", "options": []string{"Designer", "Developer", "Product manager"}, "value": "Designer"})
	notify := makeNode("switch", "notifications", "Notifications", map[string]any{"label": "Desktop notifications", "checked": true})
	card := makeNode("card", "preferences", "Preferences", map[string]any{"title": "Your preferences", "padding": "24px", "gap": "18px"}, name, role, notify)
	card.Style = map[string]string{"margin-top": "8px"}
	cancel := makeNode("button", "cancel", "Cancel", map[string]any{"label": "Cancel", "variant": "outline"})
	save := makeNode("button", "save", "Save changes", map[string]any{"label": "Save changes"})
	actions := makeNode("row", "actions", "Actions", map[string]any{"justify": "end", "gap": "10px"}, cancel, save)
	page := makeNode("page", "page", "Page", map[string]any{"padding": "32px", "gap": "14px"}, heading, intro, card, actions)
	return &Project{Version: SchemaVersion, Name: "Workspace", Windows: []*Window{{ID: "main", Name: "Preferences", Title: "Preferences", Width: 640, Height: 540, Root: page, Extra: map[string]json.RawMessage{"kind": json.RawMessage(`"main"`), "main": json.RawMessage(`true`), "resizable": json.RawMessage(`true`), "centered": json.RawMessage(`true`)}}}, Extra: map[string]json.RawMessage{"config": json.RawMessage(`{}`), "theme": json.RawMessage(`{"primary":"#5268e8","radius":8}`), "services": json.RawMessage(`[]`), "rules": json.RawMessage(`[]`), "events": json.RawMessage(`[]`), "menus": json.RawMessage(`[]`)}}
}
