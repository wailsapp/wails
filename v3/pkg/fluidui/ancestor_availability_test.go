package fluidui

import "testing"

func TestAvailabilityWalksObservePublicReparenting(t *testing.T) {
	cases := []struct {
		name      string
		configure func(*Widget, *Widget)
		match     func(*UI, *Widget) bool
	}{
		{"layout group", func(p, c *Widget) { p.LayoutGroup = &Transition{} }, func(u *UI, w *Widget) bool { return u.layoutGroup(w) != nil }},
		{"hover card", func(p, c *Widget) { p.Kind = HoverCardKind }, func(u *UI, w *Widget) bool { return u.inHoverCard(w) }},
		{"collapsed panel", func(p, c *Widget) {
			p.Kind = ResizableKind
			p.Resizable = &ResizableOptions{sizes: map[string]float64{c.ID: 0}}
		}, func(u *UI, w *Widget) bool { return !u.resizableAvailable(w) }},
		{"offscreen slide", func(p, c *Widget) {
			p.Kind = CarouselKind
			p.Bounds = Rect{W: 100, H: 100}
			c.Bounds = Rect{X: 200, W: 100, H: 100}
		}, func(u *UI, w *Widget) bool { return !u.carouselAvailable(w) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := NewUI()
			a := &Widget{ID: "a", Kind: FlexKind}
			b := &Widget{ID: "b", Kind: FlexKind}
			child := &Widget{ID: "child", Kind: FlexKind, Parent: "a"}
			leaf := &Widget{ID: "leaf", Kind: ButtonKind, Parent: "child"}
			for _, w := range []*Widget{a, b, child, leaf} {
				addWidget(t, app, w)
			}
			tc.configure(a, child)
			tc.match(app, leaf) // Warm the existing lookup before checking live mutations.
			if !tc.match(app, leaf) {
				t.Fatal("initial ancestor not found")
			}
			child.Parent = "b"
			if tc.match(app, leaf) {
				t.Fatal("reparent retained prior ancestor")
			}
			child.Parent = "missing"
			if tc.match(app, leaf) {
				t.Fatal("missing parent retained prior ancestor")
			}
			child.Parent = "a"
			if !tc.match(app, leaf) {
				t.Fatal("restored parent not found")
			}
			detached := *leaf
			if err := app.Replace("a", &Widget{Kind: FlexKind}); err != nil {
				t.Fatal(err)
			}
			if tc.match(app, &detached) {
				t.Fatal("registry replacement retained old ancestry")
			}
		})
	}
}
