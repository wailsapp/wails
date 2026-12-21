package fluidui

import (
	"image/color"
	"testing"
)

func TestPropertyListRowsAndSelection(t *testing.T) {
	app := NewUI()
	var selected, activated []string
	rows := []InspectorRow{
		{ID: "h", Kind: InspectorHeader, Name: ".card {", Trailing: "<style>"},
		{ID: "a", Name: "color", Value: "red", Swatch: &color.NRGBA{R: 255, A: 255}},
		{ID: "b", Name: "margin", Value: "8px", Strike: true, Expandable: true},
		{ID: "n", Kind: InspectorNote, Name: "}"},
	}
	p, err := app.AddInspectorList(InspectorListOptions{ID: "props", Bounds: Rect{W: 300, H: 120}, Rows: rows,
		OnSelect: func(id string) { selected = append(selected, id) }, OnActivate: func(id string) { activated = append(activated, id) }})
	if err != nil {
		t.Fatal(err)
	}
	if err = app.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	app.PointerMove(40, 30)
	app.PointerDown(40, 30)
	app.PointerUp(40, 30)
	if p.Selected() != "a" || len(selected) != 1 || p.Hovered() != "a" {
		t.Fatalf("selected %q hovered %q events %v", p.Selected(), p.Hovered(), selected)
	}
	if b := p.RowBounds("b"); b.H != 20 || b.Y != 40 {
		t.Fatalf("row bounds %+v", b)
	}
	p.SetRows(append([]InspectorRow{{ID: "x", Name: "display", Value: "flex"}}, rows...))
	if p.Selected() != "a" {
		t.Fatalf("SetRows lost the selection: %q", p.Selected())
	}
	if err := app.Focus("props"); err != nil {
		t.Fatal(err)
	}
	app.KeyDown(KeyEnter, false)
	if len(activated) != 1 || activated[0] != "a" {
		t.Fatalf("activated %v", activated)
	}
	r, err := newTestRenderer(400, 300, 1, NeutralDark())
	if err != nil {
		t.Skip(err)
	}
	app.Draw(r)
}

func TestPathBarsClick(t *testing.T) {
	app := NewUI()
	var picked string
	trail := &PathBar{Items: []PathStep{{"html", "html"}, {"body", "body"}, {"div", "div#hero"}}, Active: "div", OnSelect: func(id string) { picked = id }}
	if err := app.AddTree(idNewPathBar("crumbs", trail).WithBounds(Rect{W: 300, H: 24})); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 400, H: 100}); err != nil {
		t.Fatal(err)
	}
	r, err := newTestRenderer(400, 100, 1, NeutralDark())
	if err != nil {
		t.Skip(err)
	}
	app.Draw(r)
	if len(trail.edges) != 3 {
		t.Fatalf("edges after paint: %v", trail.edges)
	}
	x := trail.edges[0] + 4
	app.PointerDown(x, 12)
	app.PointerUp(x, 12)
	if picked != "body" {
		t.Fatalf("picked %q at x=%v edges %v", picked, x, trail.edges)
	}
}

func TestSearchFieldKeys(t *testing.T) {
	next, previous := 0, 0
	var field *SearchField
	fieldElement := idNewSearchField("find", SearchFieldProps{OnNext: func() { next++ }, OnPrevious: func() { previous++ }}).Into(&field)
	app := NewUI()
	if err := app.AddTree(fieldElement.WithBounds(Rect{W: 300, H: 36})); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 400, H: 100}); err != nil {
		t.Fatal(err)
	}
	if err := app.Focus(field.InputID()); err != nil {
		t.Fatal(err)
	}
	app.TextInput("hero")
	app.KeyDown(KeyEnter, false)
	app.KeyDown(KeyEnter, true)
	field.SetStatus("1 of 3")
	if next != 1 || previous != 1 || field.Query() != "hero" {
		t.Fatalf("next %d previous %d query %q", next, previous, field.Query())
	}
}

func TestPropertyListCheckboxSwatchAndTriangle(t *testing.T) {
	app := NewUI()
	var toggled, swatched, expanded, selected []string
	rows := []InspectorRow{
		{ID: "a", Name: "color", Value: "red", Indent: 1, Checkable: true, Checked: true, Swatch: &color.NRGBA{R: 255, A: 255}},
		{ID: "b", Name: "margin", Value: "8px", Indent: 1, Checkable: true, Checked: false, Expandable: true},
	}
	p, err := app.AddInspectorList(InspectorListOptions{ID: "props", Bounds: Rect{W: 300, H: 120}, Rows: rows,
		OnSelect: func(id string) { selected = append(selected, id) },
		OnToggle: func(id string, on bool) {
			toggled = append(toggled, id)
			if on == rows[0].Checked && id == "a" {
				t.Errorf("toggle asked for the state the row already has")
			}
		},
		OnSwatch: func(id string, _ Rect) { swatched = append(swatched, id) },
		OnExpand: func(id string) { expanded = append(expanded, id) }})
	if err != nil {
		t.Fatal(err)
	}
	if err = app.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	r, err := newTestRenderer(400, 300, 1, NeutralDark())
	if err != nil {
		t.Skip(err)
	}
	// an unchecked row always draws its checkbox; a checked one only when hovered or selected
	app.PointerMove(100, 10)
	app.Draw(r)
	if p.hits[1].check.W == 0 || p.hits[0].check.W == 0 {
		t.Fatalf("checkboxes after hover: %+v", p.hits)
	}
	app.PointerMove(100, 200)
	app.Draw(r)
	if p.hits[0].check.W != 0 || p.hits[1].check.W == 0 {
		t.Fatalf("a checked row hides its checkbox when idle: %+v", p.hits)
	}
	click := func(x, y float64) { app.PointerMove(x, y); app.Draw(r); app.PointerDown(x, y); app.PointerUp(x, y) }
	click(p.hits[1].check.X+6, p.hits[1].check.Y+6)
	if len(toggled) != 1 || toggled[0] != "b" || len(selected) != 0 {
		t.Fatalf("checkbox press: toggled %v selected %v", toggled, selected)
	}
	app.Draw(r)
	click(p.hits[0].swatch.X+4, p.hits[0].swatch.Y+4)
	if len(swatched) != 1 || swatched[0] != "a" || len(selected) != 0 {
		t.Fatalf("swatch press: %v selected %v", swatched, selected)
	}
	app.Draw(r)
	click(p.hits[1].expand.X+8, p.hits[1].expand.Y+10)
	if len(expanded) != 1 || expanded[0] != "b" || len(selected) != 0 {
		t.Fatalf("triangle press: %v selected %v", expanded, selected)
	}
	// elsewhere on the row is an ordinary selection
	click(200, 30)
	if len(selected) != 1 || selected[0] != "b" {
		t.Fatalf("row press: %v", selected)
	}
}

func TestSyntaxSpans(t *testing.T) {
	pal := MarkupColors(NeutralDark())
	text := `{name: "ada", n: -12.5, ok: true, el: <p#x.a>, f: ƒ go(), c: [Circular], big: 12n, id9: null}`
	got := map[string]color.NRGBA{}
	for _, s := range syntaxSpans(text, pal) {
		got[text[s.Start:s.End]] = s.Color
	}
	for word, want := range map[string]color.NRGBA{`name`: pal.Property, `"ada"`: pal.String, `-12.5`: pal.Number, `true`: pal.Keyword, `<p#x.a>`: pal.Tag, `ƒ`: pal.Keyword, `[Circular]`: pal.Comment, `12n`: pal.Number, `null`: pal.Keyword} {
		if c, ok := got[word]; !ok || c != want {
			t.Errorf("%q: %v (found %v), want %v", word, c, ok, want)
		}
	}
	if _, ok := got["go"]; ok {
		t.Error("a function name was coloured")
	}
	if _, ok := got["9"]; ok {
		t.Error("a digit inside a word was coloured as a number")
	}
}

func TestPropertyListActionsAndKeys(t *testing.T) {
	app := NewUI()
	var acted, expanded, keys []string
	rows := []InspectorRow{
		{ID: "a", Name: "← ", Plain: true, Value: `{x: 1}`, Syntax: true, Expandable: true, Action: "Table"},
		{ID: "b", Name: "n", Value: "2", MutedName: true},
	}
	p, err := app.AddInspectorList(InspectorListOptions{ID: "props", Bounds: Rect{W: 300, H: 120}, Rows: rows,
		OnAction: func(id string) { acted = append(acted, id) }, OnExpand: func(id string) { expanded = append(expanded, id) },
		OnKey: func(id string, k Key, _ Modifiers) bool {
			keys = append(keys, id)
			return k == KeyRight
		}})
	if err != nil {
		t.Fatal(err)
	}
	if err = app.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	r, err := newTestRenderer(400, 300, 1, NeutralDark())
	if err != nil {
		t.Skip(err)
	}
	app.Draw(r) // the list learns where each row's action and triangle are
	hit := p.hits[0]
	if hit.action.W == 0 || hit.expand.W == 0 {
		t.Fatalf("hits %+v", hit)
	}
	press := func(b Rect) {
		x, y := b.X+b.W/2, b.Y+b.H/2
		app.PointerMove(x, y)
		app.PointerDown(x, y)
		app.PointerUp(x, y)
	}
	press(hit.action)
	if len(acted) != 1 || acted[0] != "a" || len(expanded) != 0 || p.Selected() == "a" {
		t.Fatalf("action: acted %v expanded %v selected %q", acted, expanded, p.Selected())
	}
	press(hit.expand)
	if len(expanded) != 1 || expanded[0] != "a" {
		t.Fatalf("expand: %v", expanded)
	}
	p.Select("b")
	_ = app.Focus("props")
	app.KeyDown(KeyRight, false)
	if len(keys) == 0 || keys[len(keys)-1] != "b" {
		t.Fatalf("keys %v", keys)
	}
}
