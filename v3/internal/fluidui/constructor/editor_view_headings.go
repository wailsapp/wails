package constructor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A table or list bound to a data-source's rows is headed by the heading directly
// before it in its parent, as an imported table's heading is: a heading of its own,
// which a screen reader lists and a person styles like any other. Its words say what
// the view keeps (datalogic.ViewHeading): This week's shifts, Pending leave requests,
// Tasks for the chosen project.
//
// The heading follows the view. When an edit changes what a view keeps, its rows, where,
// filterBy or filterValueFrom, a heading that reads as the view did before reads as it
// does now, in the same step of history, for a person in the Inspector and an agent in
// an editor command alike. A heading typed over is the person's, and is left alone; one
// taken away stays away, because nothing puts it back but a choice to:
//
//	heading-fill:<id>   heading-fill:shifts
//
// heads the view with what it keeps, putting a heading before it if it has none, at the
// level after the section it sits in.

func init() { registerEditorCommands((*Editor).viewHeadingCommands) }

// followHeadings is the Document's follow: after an edit of a view file, the headings of
// the views it changed read as they do now.
func (e *Editor) followHeadings(before, after *viewdoc.Project) {
	if e.Preview || !viewdoc.IsViewFile(e.Path) {
		return
	}
	followViewHeadings(filepath.Dir(e.Path), before, after)
}

// attachHeadings makes the document's edits follow its headings.
func (e *Editor) attachHeadings() {
	if e.Document != nil {
		e.Document.follow = e.followHeadings
	}
}

// followViewHeadings fills the heading of each bound view in after whose rows, where or
// filter the edit changed, if the heading reads as the view did before or says nothing.
// The data files are read only when a view changed.
func followViewHeadings(folder string, before, after *viewdoc.Project) {
	if before == nil || after == nil {
		return
	}
	for _, window := range after.Windows {
		if window == nil || window.Root == nil {
			continue
		}
		var earlier, later map[string]*viewdoc.Node
		var headings *viewHeadings
		walkWithParent(window.Root, nil, func(n, parent *viewdoc.Node, index int) {
			if !boundView(n) || parent == nil || index == 0 {
				return
			}
			heading := parent.Children[index-1]
			if heading.Type != "heading" {
				return
			}
			if earlier == nil {
				earlier, later = nodesOf(before), nodesOf(after)
			}
			was := earlier[n.ID]
			if was == nil || viewInputs(was, earlier) == viewInputs(n, later) {
				return
			}
			if headings == nil {
				headings = newViewHeadings(folder, window.Root)
			}
			current := strings.TrimSpace(textOf(heading))
			given := headings.of(was, earlier)
			if current != "" && current != given {
				return // typed over: the person's
			}
			if now := headings.of(n, later); now != "" && now != current {
				if heading.Props == nil {
					heading.Props = map[string]any{}
				}
				heading.Props["text"] = now
			}
		})
	}
}

// boundView reports a table or list bound to a data-source's rows.
func boundView(n *viewdoc.Node) bool {
	if n == nil || (n.Type != "table" && n.Type != "list") {
		return false
	}
	bindings, _ := n.Bindings()
	return strings.HasSuffix(bindings["rows"].Source, ".rows")
}

// viewInputs is what a view's heading reads, in one string to compare: its rows,
// where and filter, and the label and rows of the control it follows, whose nodes are
// nodes by ID.
func viewInputs(n *viewdoc.Node, nodes map[string]*viewdoc.Node) string {
	bindings, _ := n.Bindings()
	p := viewdoc.NodeProps(n)
	text := func(props map[string]any, key string) string {
		value, _ := props[key].(string)
		return strings.TrimSpace(value)
	}
	inputs := bindings["rows"].Source + "\x00" + text(p, "where") + "\x00" + text(p, "filterBy") + "\x00" + text(p, "filterValueFrom")
	if chooser := nodes[text(p, "filterValueFrom")]; chooser != nil {
		chooserBindings, _ := chooser.Bindings()
		inputs += "\x00" + text(viewdoc.NodeProps(chooser), "label") + "\x00" + chooserBindings["rows"].Source
	}
	return inputs
}

func textOf(n *viewdoc.Node) string {
	text, _ := viewdoc.NodeProps(n)["text"].(string)
	return text
}

// viewHeadings works out the headings of one window's views, from its data files.
type viewHeadings struct{ objects map[string]*dataobject.Object }

func newViewHeadings(folder string, root *viewdoc.Node) *viewHeadings {
	return &viewHeadings{objects: datalogic.PreviewObjects(os.DirFS(folder), ".", root)}
}

// of is the heading of view n, whose window's nodes are nodes by ID, or "" for none.
func (h *viewHeadings) of(n *viewdoc.Node, nodes map[string]*viewdoc.Node) string {
	bindings, _ := n.Bindings()
	name, _ := strings.CutSuffix(bindings["rows"].Source, ".rows")
	object := h.objects[name]
	if object == nil {
		return ""
	}
	p := viewdoc.NodeProps(n)
	text := func(props map[string]any, key string) string {
		value, _ := props[key].(string)
		return strings.TrimSpace(value)
	}
	view := datalogic.HeadingView{Where: text(p, "where")}
	if from := text(p, "filterValueFrom"); from != "" {
		view.Follows = true
		var by *dataobject.Field
		if field, found := object.Field(text(p, "filterBy")); found {
			by = field
		}
		if chooser := nodes[from]; chooser != nil {
			var chosen *dataobject.Object
			if boundView(chooser) {
				chooserBindings, _ := chooser.Bindings()
				source, _ := strings.CutSuffix(chooserBindings["rows"].Source, ".rows")
				chosen = h.objects[source]
			}
			view.Chosen = datalogic.ChosenWords(chosen, text(viewdoc.NodeProps(chooser), "label"), by)
		}
	}
	return datalogic.ViewHeading(object, view)
}

// nodesOf are a project's nodes by ID.
func nodesOf(project *viewdoc.Project) map[string]*viewdoc.Node {
	nodes := map[string]*viewdoc.Node{}
	for _, window := range project.Windows {
		if window == nil || window.Root == nil {
			continue
		}
		window.Root.Walk(func(n *viewdoc.Node) bool {
			nodes[n.ID] = n
			return true
		})
	}
	return nodes
}

// walkWithParent visits every node under n with its parent and its place in it.
func walkWithParent(n, parent *viewdoc.Node, visit func(n, parent *viewdoc.Node, index int)) {
	for i, child := range n.Children {
		visit(child, n, i)
		walkWithParent(child, n, visit)
	}
}

func (e *Editor) viewHeadingCommands() []EditorCommand {
	node := e.Document.Node(e.Document.Selected)
	if !boundView(node) || e.Preview || !viewdoc.IsViewFile(e.Path) {
		return nil
	}
	window := e.Document.CurrentWindow()
	if window == nil {
		return nil
	}
	heading := newViewHeadings(filepath.Dir(e.Path), window.Root).of(node, nodesOf(e.Document.Project))
	if heading == "" {
		return nil
	}
	id := node.ID
	return []EditorCommand{{
		ID: "heading-fill:" + id, Title: "Head " + id + " with “" + heading + "”", Group: CommandGroupActions,
		Keywords: []string{"heading", "title", "name", "label", heading},
		Run:      func() { e.report(e.Document.HeadView(id, heading)) },
	}}
}

// HeadView gives view id the heading text, as one step of history: the heading before
// it reads text, or a new heading is put before it, a level below the section it sits
// in.
func (d *Document) HeadView(id, text string) error {
	return d.edit("Fill heading", func(next *Document) error {
		n, parent := next.locate(id)
		if n == nil || parent == nil {
			return fmt.Errorf("component %q does not exist", id)
		}
		index := childIndex(parent, id)
		if index > 0 && parent.Children[index-1].Type == "heading" {
			heading := parent.Children[index-1]
			if heading.Props == nil {
				heading.Props = map[string]any{}
			}
			heading.Props["text"] = text
			return nil
		}
		if err := next.accepts(parent, "heading"); err != nil {
			return err
		}
		heading, err := viewdoc.NewNode("heading", next.nextID(id+"-heading"))
		if err != nil {
			return err
		}
		next.assignFreshIDsAndNames(heading)
		if heading.Props == nil {
			heading.Props = map[string]any{}
		}
		heading.Props["text"] = text
		heading.Props["level"] = float64(sectionLevel(next.Project, id) + 1)
		return insertNode(parent, heading, index)
	})
}

// sectionLevel is the level of the heading a view sits under: the last before it in
// reading order that does not head a view of its own, or 1 when there is none, for a
// window's heading to come.
func sectionLevel(project *viewdoc.Project, id string) int {
	level := 1
	for _, window := range project.Windows {
		found := false
		walkWithParent(window.Root, nil, func(n, parent *viewdoc.Node, index int) {
			if found {
				return
			}
			if n.ID == id {
				found = true
				return
			}
			if n.Type != "heading" || index+1 < len(parent.Children) && boundView(parent.Children[index+1]) {
				return
			}
			if value, ok := viewdoc.NodeProps(n)["level"].(float64); ok && value >= 1 {
				level = int(value)
			} else {
				level = 1
			}
		})
		if found {
			return min(level, 5)
		}
		level = 1
	}
	return min(level, 5)
}

// boundReplaces leaves out of the Inspector the rows a table or list holds as text,
// once its rows are bound to a data-source's: they show nothing there, and a field of
// sample names that does nothing only misleads. Unbound again, they are back.
func boundReplaces(node *viewdoc.Node, key string) bool {
	if !boundView(node) {
		return false
	}
	return node.Type == "table" && key == "rows" || node.Type == "list" && key == "items"
}
