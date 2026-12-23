package fluidui

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func TestAPanelsToolbarSitsInItsTabStrip(t *testing.T) {
	paused, ran := true, ""
	w, err := NewDockWorkspace([]DockPanel{
		{ID: "debug", Title: "Debugger", Actions: []DockAction{
			{ID: "resume", Label: "Resume", Icon: lucide.Play, Shortcut: "F5", Disabled: func() bool { return !paused }, Run: func() error { ran = "resume"; return nil }},
			{ID: "pause", Label: "Pause", Icon: lucide.Pause, Disabled: func() bool { return paused }, Run: func() error { ran = "pause"; return nil }},
			{ID: "stop", Label: "Stop", Icon: lucide.Square, Run: func() error { ran = "stop"; return nil }},
		}, Toolbar: []string{"resume", "pause", "", "stop"}},
		{ID: "console", Title: "Console"},
	}, DockLayout{Version: 1, Root: &DockNode{ID: "bottom", Tabs: []string{"debug", "console"}, Active: "debug"}})
	if err != nil {
		t.Fatal(err)
	}
	app := NewUI()
	if err := w.Mount(app, DockMountOptions{ID: "dock", Flex: FlexStyle{Width: Px(900), Height: Px(300)}}); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 900, H: 300}); err != nil {
		t.Fatal(err)
	}
	tool := func(id string) *Widget { return app.byID[w.view.controlID("bottom", dockToolID(id))] }
	resume, pause, stop := tool("resume"), tool("pause"), tool("stop")
	if resume == nil || pause == nil || stop == nil {
		t.Fatal("the toolbar is missing")
	}
	last := app.worldBounds(w.view.panels["console"].trigger)
	if r := app.worldBounds(resume); r.X < last.X+last.W-8 || r.Y < last.Y-4 || r.Y+r.H > last.Y+last.H+8 {
		t.Fatalf("resume at %v is not in the strip after the last tab %v", r, last)
	}
	if p, s := app.worldBounds(pause), app.worldBounds(stop); s.X-(p.X+p.W) < dockToolRule {
		t.Fatal("the separator left no room")
	}
	if resume.Disabled || !pause.Disabled || resume.Tooltip != "Resume (F5)" {
		t.Fatalf("resume disabled %v, pause disabled %v, tip %q", resume.Disabled, pause.Disabled, resume.Tooltip)
	}
	b := app.worldBounds(resume)
	app.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	app.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	if ran != "resume" {
		t.Fatalf("a click ran %q", ran)
	}
	paused = false
	if err := app.Layout(Rect{W: 900, H: 300}); err != nil {
		t.Fatal(err)
	}
	if !resume.Disabled || pause.Disabled {
		t.Fatal("the buttons did not follow their actions' state")
	}
	if err := w.Select("console"); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 900, H: 300}); err != nil {
		t.Fatal(err)
	}
	if tool("resume") != nil {
		t.Fatal("another tab kept the debugger's toolbar")
	}
	// A narrow strip leaves what does not fit to the menu.
	narrow := NewUI()
	w2, err := NewDockWorkspace([]DockPanel{{ID: "debug", Title: "Debugger", Actions: []DockAction{{ID: "a", Label: "A", Icon: lucide.Play, Run: func() error { return nil }}, {ID: "b", Label: "B", Icon: lucide.Pause, Run: func() error { return nil }}, {ID: "c", Label: "C", Icon: lucide.Square, Run: func() error { return nil }}}, Toolbar: []string{"a", "b", "c"}}},
		DockLayout{Version: 1, Root: &DockNode{ID: "bottom", Tabs: []string{"debug"}, Active: "debug"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := w2.Mount(narrow, DockMountOptions{ID: "dock", Flex: FlexStyle{Width: Px(110), Height: Px(200)}}); err != nil {
		t.Fatal(err)
	}
	if err := narrow.Layout(Rect{W: 110, H: 200}); err != nil {
		t.Fatal(err)
	}
	if c := narrow.byID[w2.view.controlID("bottom", dockToolID("c"))]; c == nil || !c.Hidden {
		t.Fatal("a button past the strip's end shows")
	}
}
