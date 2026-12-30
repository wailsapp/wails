package fluidui

import (
	"slices"
	"testing"
)

func childIDs(ws []*Widget) []string {
	ids := make([]string, len(ws))
	for i, w := range ws {
		ids[i] = w.ID
	}
	return ids
}

func TestChildIndexAnswersAsTheScanDoes(t *testing.T) {
	ui := NewUI()
	for _, w := range []*Widget{
		{ID: "p", Kind: ScrollAreaKind, Bounds: Rect{W: 100, H: 100}}, {ID: "a", Parent: "p", Kind: CustomKind}, {ID: "x", Kind: CustomKind},
		{ID: "b", Parent: "p", Kind: CustomKind},
	} {
		if err := ui.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	scan := func(parent string) []string { return childIDs(ui.children(parent)) }
	ui.withChildIndex(func() {
		if got := scan("p"); !slices.Equal(got, []string{"a", "b"}) {
			t.Fatalf("children of p = %v", got)
		}
		if err := ui.Add(&Widget{ID: "c", Parent: "p", Kind: CustomKind}); err != nil {
			t.Fatal(err)
		}
		if got := scan("p"); !slices.Equal(got, []string{"a", "b", "c"}) {
			t.Fatalf("a widget added during the walk is missing: %v", got)
		}
		got := ui.children("p")
		got[0] = nil // (the caller's slice: the index must not change)
		if again := scan("p"); again[0] != "a" {
			t.Fatalf("a caller's change reached the index: %v", again)
		}
	})
	// a change made in place between walks is seen by the next walk
	ui.byID["x"].Parent = "p"
	ui.withChildIndex(func() {
		if got := scan("p"); !slices.Equal(got, []string{"a", "x", "b", "c"}) {
			t.Fatalf("a Parent set between walks is not seen: %v", got)
		}
		if got := scan(""); !slices.Equal(got, []string{"p"}) {
			t.Fatalf("roots = %v", got)
		}
	})
}
