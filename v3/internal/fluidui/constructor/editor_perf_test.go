package constructor

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// perfProject builds a large project for the benchmarks and the performance guards:
// windows pages of about nodesPerWindow components each, made of repeated cards that
// mix containers, text, controls, a table, a list, stats and a divider, with styles on
// most of them. Ten pages of three hundred is the size the editor is held to.
func perfProject(tb testing.TB, windows, nodesPerWindow int) *viewdoc.Project {
	tb.Helper()
	p := viewdoc.NewProject()
	p.Name = "Perf"
	first := p.Windows[0]
	p.Windows = nil
	for wi := range windows {
		id := fmt.Sprintf("w%d", wi)
		root := perfNode(tb, "page", id+"_root")
		root.Children = nil
		count := 1
		for s := 0; count < nodesPerWindow; s++ {
			section := perfSection(tb, fmt.Sprintf("%s_s%d", id, s))
			root.Children = append(root.Children, section)
			section.Walk(func(*viewdoc.Node) bool { count++; return true })
		}
		w := &viewdoc.Window{ID: id, Name: fmt.Sprintf("Window %d", wi), Title: fmt.Sprintf("Window %d", wi), Width: first.Width, Height: first.Height, Root: root}
		p.Windows = append(p.Windows, w)
	}
	return p
}

// perfSection is one card of mixed content.
func perfSection(tb testing.TB, id string) *viewdoc.Node {
	n := func(typ, suffix string, props map[string]any, style map[string]string, children ...*viewdoc.Node) *viewdoc.Node {
		node := perfNode(tb, typ, id+"_"+suffix)
		for k, v := range props {
			node.Props[k] = v
		}
		if style != nil {
			node.Style = style
		}
		if children != nil {
			node.Children = children
		}
		return node
	}
	row := n("row", "row", nil, map[string]string{"gap": "8px", "align-items": "center"},
		n("button", "save", map[string]any{"text": "Save"}, nil),
		n("button", "cancel", map[string]any{"text": "Cancel", "variant": "outline"}, nil),
		n("input", "name", map[string]any{"label": "Name", "placeholder": "Your name"}, map[string]string{"flex-grow": "1"}),
		n("switch", "notify", map[string]any{"label": "Notify me"}, nil),
		n("select", "kind", map[string]any{"label": "Kind"}, nil))
	stats := n("grid", "stats", map[string]any{"columns": 3}, map[string]string{"gap": "12px"},
		n("stat", "stat1", map[string]any{"label": "Open", "value": "12"}, nil),
		n("stat", "stat2", map[string]any{"label": "Done", "value": "40"}, nil),
		n("stat", "stat3", map[string]any{"label": "Late", "value": "3"}, nil))
	return n("card", "card", nil, map[string]string{"padding": "16px", "gap": "12px"},
		n("heading", "title", map[string]any{"text": "Section " + id, "level": 2}, nil),
		n("text", "body", map[string]any{"text": "A paragraph of descriptive text that wraps across a couple of lines in a narrow column, as real designs do."}, map[string]string{"color": "#334155"}),
		row,
		stats,
		n("table", "table", map[string]any{"striped": true, "emptyText": "No items"}, map[string]string{"width": "100%"}),
		n("list", "list", map[string]any{"emptyText": "Nobody yet"}, nil),
		n("divider", "sep", nil, nil))
}

func perfNode(tb testing.TB, typ, id string) *viewdoc.Node {
	tb.Helper()
	node, err := viewdoc.NewNode(typ, id)
	if err != nil {
		tb.Fatal(err)
	}
	if node.Props == nil {
		node.Props = map[string]any{}
	}
	return node
}

// perfDocument opens a fresh document of the benchmark project. A benchmark measures
// what the editor does, without the tests' check that the kept encoding is current.
func perfDocument(tb testing.TB, windows, nodesPerWindow int) *Document {
	tb.Helper()
	if _, ok := tb.(*testing.B); ok {
		verifyDocumentEncoding = false
		tb.Cleanup(func() { verifyDocumentEncoding = true })
	}
	d, err := NewDocument(perfProject(tb, windows, nodesPerWindow))
	if err != nil {
		tb.Fatal(err)
	}
	return d
}

// perfEditor opens the benchmark project in an editor at 1440x900 with the real text
// measurer, saved to a file as a project on disk is, and settles it.
func perfEditor(tb testing.TB, windows, nodesPerWindow int) *Editor {
	tb.Helper()
	e, err := NewEditor(perfDocument(tb, windows, nodesPerWindow), fluidui.NeutralLight())
	if err != nil {
		tb.Fatal(err)
	}
	r, err := testrender.New(1440, 900, 1, fluidui.NeutralLight())
	if err != nil {
		tb.Fatal(err)
	}
	e.UI.SetRendererMeasurer(r)
	e.Path = filepath.Join(tb.TempDir(), "constructor.json")
	if err := e.Document.Save(e.Path); err != nil {
		tb.Fatal(err)
	}
	if err := e.Layout(fluidui.Rect{W: 1440, H: 900}); err != nil {
		tb.Fatal(err)
	}
	perfSettle(e)
	return e
}

// perfSettle ticks until the editor stops changing, so a benchmark starts idle.
func perfSettle(e *Editor) {
	for i := 0; i < 20 && e.Tick(); i++ {
	}
}

// perfTarget is a text component in the middle of the current page.
func perfTarget(e *Editor) string {
	w := e.Document.CurrentWindow()
	return w.Root.Children[len(w.Root.Children)/2].Children[1].ID
}

// BenchmarkDocumentPropertyEdit is the document's share of a property edit: the copy,
// the change, the check and the undo step, with no editor.
func BenchmarkDocumentPropertyEdit(b *testing.B) {
	for _, size := range []struct{ windows, nodes int }{{1, 200}, {10, 300}} {
		b.Run(fmt.Sprintf("%dx%d", size.windows, size.nodes), func(b *testing.B) {
			d := perfDocument(b, size.windows, size.nodes)
			w := d.CurrentWindow()
			id := w.Root.Children[len(w.Root.Children)/2].Children[1].ID
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				if err := d.Update(id, "Set Text", func(n *viewdoc.Node) { n.Props["text"] = fmt.Sprint("Edit ", i) }); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkPropertyEdit is the whole of a property edit in the editor: the document's
// edit, then the frame that shows it (the canvas, Layers and the Inspector rebuilt and
// the window laid out).
func BenchmarkPropertyEdit(b *testing.B) {
	for _, size := range []struct{ windows, nodes int }{{1, 200}, {10, 300}} {
		b.Run(fmt.Sprintf("%dx%d", size.windows, size.nodes), func(b *testing.B) {
			e := perfEditor(b, size.windows, size.nodes)
			id := perfTarget(e)
			e.Document.Select(id, false)
			perfSettle(e)
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				if err := e.Document.Update(id, "Set Text", func(n *viewdoc.Node) { n.Props["text"] = fmt.Sprint("Edit ", i) }); err != nil {
					b.Fatal(err)
				}
				e.Tick()
			}
		})
	}
}

// BenchmarkStructuralEdit adds a component to a card and takes it away again, each with
// the frame that shows it: one op is the pair.
func BenchmarkStructuralEdit(b *testing.B) {
	e := perfEditor(b, 10, 300)
	w := e.Document.CurrentWindow()
	card := w.Root.Children[len(w.Root.Children)/2].ID
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		id, err := e.Document.Add(card, -1, "text")
		if err != nil {
			b.Fatal(err)
		}
		e.Tick()
		if err := e.Document.Remove(id); err != nil {
			b.Fatal(err)
		}
		e.Tick()
	}
}

// BenchmarkIdleTick is what a frame costs when nothing has changed: the window asks the
// editor for a tick each time it wakes.
func BenchmarkIdleTick(b *testing.B) {
	e := perfEditor(b, 10, 300)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		e.Tick()
	}
}

// BenchmarkCanvasRebuild is the canvas built again from the current page and laid out.
func BenchmarkCanvasRebuild(b *testing.B) {
	e := perfEditor(b, 10, 300)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		e.sceneDirty = true
		e.Tick()
	}
}
