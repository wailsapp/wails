package fluidui

import (
	"fmt"
	"strings"
	"testing"
)

// treeData is a small markup-like tree: ids are paths, html > body > (div > p, span).
type treeData struct{ kids map[string][]string }

func testTree() *treeData {
	return &treeData{kids: map[string][]string{"": {"html"}, "html": {"body"}, "body": {"div", "span"}, "div": {"p"}}}
}

func (d *treeData) Children(id string) []string { return d.kids[id] }
func (d *treeData) Parent(id string) string {
	for p, kids := range d.kids {
		for _, k := range kids {
			if k == id {
				return p
			}
		}
	}
	return ""
}
func (d *treeData) Row(id string) OutlineRow {
	row := OutlineRow{Text: "<" + id + ">"}
	if len(d.kids[id]) > 0 {
		row.Expandable, row.Close, row.Summary = true, "</"+id+">", "…</"+id+">"
	}
	return row
}

func outlineFixture(t *testing.T, expanded ...string) (*UI, *OutlineView) {
	t.Helper()
	app := NewUI()
	o, err := app.AddOutlineView(OutlineViewOptions{ID: "outline", Bounds: Rect{W: 300, H: 200}, Source: testTree(), Expanded: expanded})
	if err != nil {
		t.Fatal(err)
	}
	if err = app.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	return app, o
}

func rowsOf(o *OutlineView) string {
	var parts []string
	for _, r := range o.rows {
		s := r.id
		if r.close {
			s = "/" + s
		}
		parts = append(parts, fmt.Sprintf("%s@%d", s, r.depth))
	}
	return strings.Join(parts, " ")
}

func TestOutlineFlattenAndSelect(t *testing.T) {
	_, o := outlineFixture(t, "html")
	if got := rowsOf(o); got != "html@0 body@1 /html@0" {
		t.Fatalf("rows: %s", got)
	}
	o.Select("p")
	if got := rowsOf(o); got != "html@0 body@1 div@2 p@3 /div@2 span@2 /body@1 /html@0" {
		t.Fatalf("rows after revealing p: %s", got)
	}
	if o.Selected() != "p" || !o.IsExpanded("div") {
		t.Fatalf("selected %q expanded(div)=%v", o.Selected(), o.IsExpanded("div"))
	}
	o.SetExpanded("body", false)
	if o.Selected() != "body" {
		t.Fatalf("collapsing the ancestor should keep the ancestor's row selected, got %q", o.Selected())
	}
	o.ExpandAll("html", 8)
	if len(o.rows) != 8 {
		t.Fatalf("expand all: %s", rowsOf(o))
	}
}

func TestOutlineKeyboard(t *testing.T) {
	app, o := outlineFixture(t, "html", "body")
	var selected []string
	o.onSelect = func(id string) { selected = append(selected, id) }
	o.Select("div")
	if err := app.Focus("outline"); err != nil {
		t.Fatal(err)
	}
	app.KeyDown(KeyRight, false) // opens div
	if !o.IsExpanded("div") {
		t.Fatal("right did not expand")
	}
	app.KeyDown(KeyRight, false) // moves to the first child
	app.KeyDown(KeyLeft, false)  // back to the parent
	app.KeyDown(KeyLeft, false)  // collapses it
	if fmt.Sprint(selected) != "[p div]" || o.IsExpanded("div") {
		t.Fatalf("selected %v expanded(div)=%v", selected, o.IsExpanded("div"))
	}
	app.KeyDown(KeyDown, false)
	if o.Selected() != "span" {
		t.Fatalf("down skipped to %q", o.Selected())
	}
}

func TestOutlineRefreshKeepsState(t *testing.T) {
	_, o := outlineFixture(t, "html", "body", "div")
	o.Select("p")
	data := o.source.(*treeData)
	data.kids["body"] = []string{"span", "div"}
	o.Refresh()
	if got := rowsOf(o); got != "html@0 body@1 span@2 div@2 p@3 /div@2 /body@1 /html@0" || o.Selected() != "p" {
		t.Fatalf("after refresh: %s selected %q", got, o.Selected())
	}
}

func TestOutlineRevealKeepsTheSelection(t *testing.T) {
	_, o := outlineFixture(t)
	o.Select("html")
	o.Reveal("p")
	for _, id := range []string{"html", "body", "div"} {
		if !o.IsExpanded(id) {
			t.Fatalf("%s did not open", id)
		}
	}
	if o.Selected() != "html" {
		t.Fatalf("Reveal moved the selection to %q", o.Selected())
	}
	if len(o.Expanded()) != 3 {
		t.Fatalf("expanded %v", o.Expanded())
	}
	o.Reveal("") // nothing to reveal
}
