package fluidui

import (
	"testing"
)

type memClipboard struct{ text string }

func (c *memClipboard) ReadText() (string, error) { return c.text, nil }
func (c *memClipboard) WriteText(s string) error  { c.text = s; return nil }

func TestShowcaseShowsLiveDemoAndItsSource(t *testing.T) {
	app := NewUI()
	clip := &memClipboard{}
	app.Clipboard = clip
	src := "func demo() {\n\tx := 1\n}"
	demo := idNewText("demo-text", "live", TextProps{})
	if err := app.AddTree(Showcase(app, "sc", ShowcaseProps{Title: "Demo", Description: "d", Demo: demo, Source: src})); err != nil {
		t.Fatal(err)
	}
	if w, ok := app.Lookup("sc::code"); !ok || w.Text != "func demo() {\n    x := 1\n}" {
		t.Fatalf("code tab text = %q", w.Text)
	}
	if w, ok := app.Lookup("demo-text"); !ok || w.Text != "live" {
		t.Fatal("the live demo is not mounted in the preview")
	}
	if err := app.Layout(Rect{W: 900, H: 700}); err != nil {
		t.Fatal(err)
	}
	click := func(id string) {
		b, ok := app.Bounds(id)
		if !ok || b.W <= 0 {
			t.Fatalf("%s is not laid out: %+v", id, b)
		}
		x, y := b.X+b.W/2, b.Y+b.H/2
		app.PointerMove(x, y)
		app.PointerDown(x, y)
		app.PointerUp(x, y)
	}
	click("sc::tabs::tab:code") // Copy lives on the Code tab
	if err := app.Layout(Rect{W: 900, H: 700}); err != nil {
		t.Fatal(err)
	}
	click("sc::copy")
	if clip.text != src {
		t.Fatalf("Copy wrote %q, want the demo source %q", clip.text, src)
	}
	if w, _ := app.Lookup("sc::copied"); w.Text != "Copied to clipboard" {
		t.Fatalf("status = %q", w.Text)
	}
}

func TestSidebarSelectionAndCollapse(t *testing.T) {
	var picked []string
	sb, err := NewSourceList("sb", SourceListProps{
		Sections: []SourceListSection{
			{Title: "A", Items: []SourceListItem{{ID: "one", Title: "One"}, {ID: "two", Title: "Two"}}},
			{Title: "B", Items: []SourceListItem{{ID: "three", Title: "Three"}}},
		},
		OnSelect: func(id string) { picked = append(picked, id) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if sb.Selected() != "one" {
		t.Fatalf("default selection = %q", sb.Selected())
	}
	sb.Select("three")
	sb.Select("three") // no change: no callback
	sb.Select("missing")
	if sb.Selected() != "three" || len(picked) != 1 || picked[0] != "three" {
		t.Fatalf("selected=%q picked=%v", sb.Selected(), picked)
	}
	sb.Toggle()
	if !sb.Collapsed() {
		t.Fatal("Toggle did not collapse")
	}
	sb.SetCollapsed(false)
	if sb.Collapsed() {
		t.Fatal("SetCollapsed(false) did not expand")
	}
	if _, err := NewSourceList("dup", SourceListProps{Sections: []SourceListSection{{Items: []SourceListItem{{ID: "x"}, {ID: "x"}}}}}); err == nil {
		t.Fatal("duplicate item IDs must be rejected")
	}
	if _, err := NewSourceList("empty", SourceListProps{}); err == nil {
		t.Fatal("an empty sidebar must be rejected")
	}
}
