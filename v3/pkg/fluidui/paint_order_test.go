package fluidui

import (
	"fmt"
	"slices"
	"testing"
)

func TestPaintOrderTracksLiveStyleAndStableTies(t *testing.T) {
	app := NewUI()
	addWidget(t, app, &Widget{ID: "parent", Kind: FlexKind})
	a := &Widget{ID: "a", Parent: "parent", Kind: ButtonKind}
	b := &Widget{ID: "b", Parent: "parent", Kind: ButtonKind, Flex: &FlexStyle{Order: 1}}
	c := &Widget{ID: "c", Parent: "parent", Kind: ButtonKind}
	for _, w := range []*Widget{a, b, c} {
		addWidget(t, app, w)
	}
	check := func(want ...string) {
		t.Helper()
		if got := childIDs(app.paintChildren("parent")); !slices.Equal(got, want) {
			t.Fatalf("order=%v want=%v", got, want)
		}
	}
	check("a", "c", "b")
	b.Flex.Order = -1
	check("b", "a", "c")
	b.Flex = nil
	check("a", "b", "c")
	c.Flex = &FlexStyle{Order: -1}
	check("c", "a", "b")
	c.Parent = ""
	check("a", "b")
	c.Parent = "parent"
	check("c", "a", "b")
}

func TestPaintOrderPreservesInputAddonOverrides(t *testing.T) {
	app := NewUI()
	addWidget(t, app, &Widget{ID: "group", Kind: InputGroupKind})
	field := &Widget{ID: "field", Kind: InputKind, Parent: "group"}
	first := &Widget{ID: "first", Kind: InputGroupAddonKind, Parent: "group", Flex: &FlexStyle{Order: 2000}}
	second := &Widget{ID: "second", Kind: InputGroupAddonKind, Parent: "group", InputGroupAddon: &InputGroupAddonOptions{Align: InputGroupInlineEnd}, Flex: &FlexStyle{Order: -2000}}
	for _, w := range []*Widget{field, first, second} {
		addWidget(t, app, w)
	}
	for _, align := range []InputGroupAlign{InputGroupInlineStart, InputGroupInlineEnd, InputGroupBlockStart, InputGroupBlockEnd} {
		first.InputGroupAddon = &InputGroupAddonOptions{Align: align}
		want := []string{"first", "field", "second"}
		if align == InputGroupInlineEnd || align == InputGroupBlockEnd {
			want = []string{"field", "first", "second"}
		}
		if got := childIDs(app.paintChildren("group")); !slices.Equal(got, want) {
			t.Fatalf("align=%s order=%v want=%v", align, got, want)
		}
	}
}

func BenchmarkPaintOrderSiblings(b *testing.B) {
	for _, ordered := range []bool{true, false} {
		b.Run(fmt.Sprintf("alreadyOrdered%t", ordered), func(b *testing.B) {
			app := NewUI()
			if err := app.Add(&Widget{ID: "parent", Kind: FlexKind}); err != nil {
				b.Fatal(err)
			}
			source := make([]*Widget, 32)
			for i := range source {
				order := 0
				if !ordered {
					order = (i*11)%7 - 3
				}
				source[i] = &Widget{ID: fmt.Sprint(i), Kind: ButtonKind, Flex: &FlexStyle{Order: order}}
			}
			work := make([]*Widget, len(source))
			b.ReportAllocs()
			for b.Loop() {
				copy(work, source)
				app.orderPaintChildren("parent", work)
			}
		})
	}
}
