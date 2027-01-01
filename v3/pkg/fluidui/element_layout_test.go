package fluidui

import "testing"

func TestElementBeforeLayoutPreparesNewViewportAndPreservesHooks(t *testing.T) {
	app := NewUI()
	var calls []string
	root := idFlexRow("responsive", idButton("action", "Action"))
	root.Widget.component = &componentHooks{
		beforeLayout: func(*UI, *Widget) { calls = append(calls, "component") },
		afterLayout:  func(*UI, *Widget) { calls = append(calls, "after") },
	}
	root = root.WithBeforeLayout(func(app *UI, w *Widget) {
		calls = append(calls, "responsive")
		w.Flex.Padding = AllEdges(app.Viewport.W / 10)
	}).WithBeforeLayout(func(*UI, *Widget) { calls = append(calls, "second") })
	if err := app.AddTree(root); err != nil {
		t.Fatal(err)
	}
	for _, width := range []float64{400, 800} {
		calls = nil
		if err := app.Layout(Rect{W: width, H: 300}); err != nil {
			t.Fatal(err)
		}
		if got := root.Widget.Flex.Padding.Left; got != width/10 {
			t.Fatalf("new viewport not prepared: %g", got)
		}
		want := []string{"component", "responsive", "second", "after"}
		if len(calls) != len(want) {
			t.Fatalf("calls %v", calls)
		}
		for i := range want {
			if calls[i] != want[i] {
				t.Fatalf("calls %v", calls)
			}
		}
		child, _ := app.Bounds("action")
		if child.X != width/10 {
			t.Fatalf("callback missed current layout: %+v", child)
		}
	}
	root.Widget.Hidden = true
	calls = nil
	if err := app.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 0 {
		t.Fatalf("hidden callbacks: %v", calls)
	}
}

func TestElementBeforeLayoutSurvivesDeferredCompoundBuilder(t *testing.T) {
	app := NewUI()
	calls := 0
	e := idField("field", idInput("value")).WithBeforeLayout(func(*UI, *Widget) { calls++ }).Label("Name")
	if err := app.AddTree(e); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("deferred callback count %d", calls)
	}
}
