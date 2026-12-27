package constructor

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A constructor.json rule could follow a button press; a data file's rule follows the
// write the press makes. A view's form or button runs <source>.save, .delete or
// .remove on a data-source node, and the object's rules run on that write. The Rules
// tab says which of a project's controls set a rule off, so a person who thinks
// "when Save is pressed" finds the rule that follows it.

// viewWriter is a control in a view whose event writes records of an object.
type viewWriter struct {
	view, node, label string
	event, action     string
	writes            []string // create, update or delete
}

// writerWrites is what each action a data-source names writes.
var writerWrites = map[string][]string{
	"save":   {"create", "update"},
	"delete": {"delete"},
	"remove": {"delete"},
	"put":    {"update"},
	// An import saves each row as a new record: see editor_preview_csv.go.
	"importCSV": {"create"},
}

// viewWriters reads the views in dir for the controls that write records of the
// object in file. A view that does not read is left out: the Problems panel says why.
func viewWriters(dir, file string) []viewWriter {
	paths, _ := filepath.Glob(filepath.Join(dir, "*"+viewdoc.ViewFileSuffix))
	slices.Sort(paths)
	var found []viewWriter
	for _, path := range paths {
		content, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var view struct {
			Windows []struct {
				Root json.RawMessage `json:"root"`
			} `json:"windows"`
		}
		if json.Unmarshal(content, &view) != nil {
			continue
		}
		var nodes []writerNode
		for _, window := range view.Windows {
			nodes = appendWriterNodes(nodes, window.Root)
		}
		sources := map[string]bool{}
		for _, node := range nodes {
			if node.Type == viewdoc.DataSourceType && node.Props.Object == file {
				sources[viewdoc.FirstNonEmpty(node.Props.Name, node.ID)] = true
			}
		}
		name := strings.TrimSuffix(filepath.Base(path), viewdoc.ViewFileSuffix)
		for _, node := range nodes {
			for _, event := range slices.Sorted(maps.Keys(node.Events)) {
				source, action, ok := strings.Cut(node.Events[event], ".")
				if !ok || !sources[source] || writerWrites[action] == nil {
					continue
				}
				found = append(found, viewWriter{view: name, node: node.ID, label: viewdoc.FirstNonEmpty(node.Props.Label, node.Props.Text, node.button, node.ID),
					event: event, action: node.Events[event], writes: writerWrites[action]})
			}
			found = append(found, rowWriters(name, node, sources)...)
		}
	}
	return found
}

type writerNode struct {
	ID     string            `json:"id"`
	Type   string            `json:"type"`
	Events map[string]string `json:"events"`
	Props  struct {
		Object string `json:"object"`
		Name   string `json:"name"`
		Label  string `json:"label"`
		Text   string `json:"text"`
	} `json:"props"`
	Raw      viewdoc.Props `json:"-"`
	button   string        // the label of the first button in a form, which a person presses to submit it
	Bindings map[string]struct {
		Source string `json:"source"`
	} `json:"bindings"`
	Children []json.RawMessage `json:"children"`
}

func appendWriterNodes(nodes []writerNode, raw json.RawMessage) []writerNode {
	var node writerNode
	if len(raw) == 0 || json.Unmarshal(raw, &node) != nil {
		return nodes
	}
	var props struct {
		Props viewdoc.Props `json:"props"`
	}
	if json.Unmarshal(raw, &props) == nil {
		node.Raw = props.Props
	}
	at := len(nodes)
	nodes = append(nodes, node)
	for _, child := range node.Children {
		nodes = appendWriterNodes(nodes, child)
	}
	if node.Type == "form" {
		for _, inner := range nodes[at+1:] {
			if inner.Type == "button" && inner.Props.Label != "" {
				nodes[at].button = inner.Props.Label
				break
			}
		}
	}
	return nodes
}

// rowWriters are a table's row buttons that write the rows of one of sources: the
// tick boxes of rowToggle, Delete, and a rowActions button that writes rowActionsSet,
// as the original's row button running record.set did.
func rowWriters(view string, node writerNode, sources map[string]bool) []viewWriter {
	source, _, _ := strings.Cut(node.Bindings["rows"].Source, ".")
	if node.Type != "table" || !sources[source] {
		return nil
	}
	var found []viewWriter
	if toggle, _ := node.Raw["rowToggle"].(bool); toggle {
		found = append(found, viewWriter{view: view, node: node.ID, label: node.ID, event: "row tick box", action: source + ".put", writes: []string{"update"}})
	}
	buttons, err := viewdoc.ParseRowButtons(node.Raw)
	if err != nil {
		return found
	}
	for _, button := range buttons {
		switch {
		case button.Kind == viewdoc.RowDelete:
			found = append(found, viewWriter{view: view, node: node.ID, label: button.Label, event: "row button", action: source + ".remove", writes: []string{"delete"}})
		case button.Kind == viewdoc.RowCustom && len(button.Set) > 0:
			found = append(found, viewWriter{view: view, node: node.ID, label: button.Label, event: "row button", action: source + ".put", writes: []string{"update"}})
		}
	}
	return found
}

// writersText says which controls set off a rule that follows on, or nothing.
func writersText(writers []viewWriter, on []string) string {
	var parts []string
	for _, w := range writers {
		if slices.ContainsFunc(w.writes, func(write string) bool { return slices.Contains(on, write) }) {
			parts = append(parts, "“"+w.label+"” ("+w.event+" → "+w.action+") in "+w.view)
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return "Set off by " + strings.Join(parts, ", ")
}
