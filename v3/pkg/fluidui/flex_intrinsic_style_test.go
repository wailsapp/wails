package fluidui

import (
	"reflect"
	"testing"
)

func TestFlexIntrinsicStyleLiveQueries(t *testing.T) {
	type box struct {
		id            string
		width, height float64
	}
	cases := []struct {
		name  string
		want  [][]box
		trace []string
	}{
		{"self", [][]box{{{"a", 60, 17}, {"b", 30, 17}}, {{"a", 90, 9}, {"b", 30, 17}}}, []string{"a", "b", "a", "b"}},
		{"sibling style", [][]box{{{"a", 60, 17}, {"b", 80, 40}}, {{"a", 60, 17}, {"b", 80, 40}}}, []string{"a", "b", "a", "b"}},
		{"sibling reparent", [][]box{{{"a", 60, 17}, {"b", 45, 17}}, {{"a", 60, 17}}, {{"b", 45, 17}, {"nested-leaf", 10, 17}}}, []string{"a", "b", "a", "b", "nested-leaf"}},
		{"nested reentry", [][]box{{{"a", 60, 17}, {"b", 30, 17}}, {{"a", 60, 23}, {"b", 30, 17}}}, []string{"a", "nested-leaf", "b", "a", "b"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := NewUI()
			root := &Widget{ID: "root", Kind: FlexKind, Flex: &FlexStyle{AlignItems: AlignStart}}
			a := &Widget{ID: "a", Kind: TextKind, Parent: "root", parent: root, Flex: &FlexStyle{Width: Px(60)}}
			b := &Widget{ID: "b", Kind: TextKind, Parent: "root", parent: root, Flex: &FlexStyle{Width: Px(30)}}
			nested := &Widget{ID: "nested", Kind: FlexKind, Flex: &FlexStyle{AlignItems: AlignStart}}
			leaf := &Widget{ID: "nested-leaf", Kind: TextKind, Parent: "nested", parent: nested, Flex: &FlexStyle{Width: Px(10)}}
			app.widgets = []*Widget{root, a, b, nested, leaf}
			app.byID = map[string]*Widget{"root": root, "a": a, "b": b, "nested": nested, "nested-leaf": leaf}
			read := func(parent *Widget) []box {
				var result []box
				for _, item := range app.flexItems(parent, 320, 140) {
					result = append(result, box{item.widget.ID, item.main, item.cross})
				}
				return result
			}
			var retained []*Widget
			var trace []string
			mutated := false
			app.MeasureWidget = func(w *Widget) (float64, float64) {
				retained = append(retained, w)
				trace = append(trace, w.ID)
				if w == a && !mutated {
					mutated = true
					switch tc.name {
					case "self":
						a.Flex.Width = Px(90)
						a.Flex.MaxHeight = Px(9)
					case "sibling style":
						b.Flex.Width = TextPx(40)
						b.Flex.Height = TextPx(20)
						b.textScale = 2
					case "sibling reparent":
						b.Parent = "nested"
						b.parent = nested
						b.Flex.Width = Px(45)
					case "nested reentry":
						if got, want := read(nested), []box{{"nested-leaf", 10, 17}}; !reflect.DeepEqual(got, want) {
							t.Fatalf("nested = %v, want %v", got, want)
						}
						a.Flex.MinHeight = Px(23)
					}
				}
				return 31, 17
			}
			got := [][]box{read(root), read(root)}
			if tc.name == "sibling reparent" {
				got = append(got, read(nested))
			}
			if !reflect.DeepEqual(got, tc.want) || !reflect.DeepEqual(trace, tc.trace) {
				t.Fatalf("boxes %v, want %v; callbacks %v, want %v", got, tc.want, trace, tc.trace)
			}
			for _, w := range retained {
				if app.byID[w.ID] != w {
					t.Fatal("measurement retained a copy instead of the original Widget")
				}
			}
			retained[0].Text = "retained argument"
			if a.Text != "retained argument" {
				t.Fatal("retained measurement argument lost source identity")
			}
		})
	}
}
