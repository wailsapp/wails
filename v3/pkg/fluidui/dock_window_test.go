package fluidui

import "testing"

func TestCompactWindowChromeRetainsContentAndRestoresTabs(t *testing.T) {
	w, err := NewDockWorkspace([]DockPanel{{ID: "one", Title: "Map", Content: idInput("value").Value("preserved")}}, DockLayout{Version: 1, Root: &DockNode{ID: "group", Tabs: []string{"one"}, Active: "one"}})
	if err != nil {
		t.Fatal(err)
	}
	app := NewUI()
	w.TabClose = true
	chrome := &DockChrome{TabBarHeight: 38, Tab: func(*Renderer, *Widget, ControlState) bool { return true }}
	if err = w.Mount(app, DockMountOptions{ID: "workspace", Chrome: chrome}); err != nil {
		t.Fatal(err)
	}
	layout := func() {
		t.Helper()
		if err := app.Layout(Rect{W: 600, H: 400}); err != nil {
			t.Fatal(err)
		}
	}
	layout()
	original := app.byID["value"]
	_ = app.Focus("value")
	app.TextInput(" edited")
	before := original.Text
	for _, mode := range []DockWindowMode{DockWindowCompact, DockWindowContentOnly, DockWindowWorkspace, DockWindowCompact} {
		if err = w.SetWindowMode(mode); err != nil {
			t.Fatal(err)
		}
		layout()
		if app.byID["value"] != original || original.Text != before {
			t.Fatal("mode change recreated or reset content")
		}
		v := w.view
		list := app.byID[v.groups["group"].ID+"::list"]
		if list.Hidden != (mode == DockWindowContentOnly) {
			t.Fatal("incorrect strip visibility")
		}
		if mode == DockWindowCompact {
			b := app.worldBounds(v.panels["one"].trigger)
			if !w.WindowDragAt(b.X+b.W/2, b.Y+b.H/2) {
				t.Fatal("compact title cannot move window")
			}
			menu := app.byID[v.controlID("group", "menu")]
			b = app.worldBounds(menu)
			if w.WindowDragAt(b.X+b.W/2, b.Y+b.H/2) {
				t.Fatal("menu button starts window move")
			}
			if !app.byID[v.panels["one"].trigger.ID+"::tabx"].Hidden {
				t.Fatal("compact header has duplicate close controls")
			}
			if err = w.OpenTabList(menu.ID); err != nil {
				t.Fatal(err)
			}
			if w.WindowDragAt(30, 20) {
				t.Fatal("open menu did not block native move")
			}
			app.CloseSelect()
		}
	}
	if err = w.AddPanel(DockPanel{ID: "two", Content: idText("other", "other")}, DockTarget{Node: "group", Index: -1}); err != nil {
		t.Fatal(err)
	}
	layout()
	if w.WindowMode() != DockWindowWorkspace || app.byID[w.PanelTabID("two")].Hidden {
		t.Fatal("second panel did not restore workspace chrome")
	}
	if w.WindowDragAt(40, 20) {
		t.Fatal("workspace tab starts native window move")
	}
}

func TestWorkspaceWindowMenuDispatch(t *testing.T) {
	w, app := mountedDockFixture(t)
	var panel string
	var mode DockWindowMode
	w.WindowActions = &DockWindowActions{Detach: func(p string, m DockWindowMode) error { panel, mode = p, m; return nil }}
	if err := w.OpenTabList(w.PanelTabID("editor")); err != nil {
		t.Fatal(err)
	}
	menu := app.byID[w.view.tabMenuID()]
	if err := validateSelect(menu); err != nil {
		t.Fatal(err)
	}
	var find func([]SelectOption) string
	find = func(options []SelectOption) string {
		for _, o := range options {
			if o.Label == "Detach as Compact Window" {
				return o.Value
			}
			if value := find(o.Children); value != "" {
				return value
			}
		}
		return ""
	}
	value := find(menu.Options)
	if value == "" {
		t.Fatal("missing explicit compact detach action")
	}
	w.view.activateListedTab(value)
	if panel == "" || mode != DockWindowCompact {
		t.Fatal("detach callback did not receive requested panel/mode")
	}
}

func TestWorkspaceHiddenWindowMenuRefreshesAndDispatches(t *testing.T) {
	w, app := mountedDockFixture(t)
	hidden := true
	shown := 0
	w.WindowActions = &DockWindowActions{HiddenWindows: func() []DockHiddenWindow {
		if !hidden {
			return nil
		}
		return []DockHiddenWindow{{Title: "Map, Inspector", Show: func() error {
			hidden = false
			shown++
			return nil
		}}}
	}}
	for pass := 0; pass < 2; pass++ {
		if err := w.OpenTabList(w.PanelTabID("editor")); err != nil {
			t.Fatal(err)
		}
		menu := app.byID[w.view.tabMenuID()]
		if err := validateSelect(menu); err != nil {
			t.Fatal(err)
		}
		found := false
		for _, option := range menu.Options {
			if option.Label == "Hidden windows" {
				found = true
				if len(option.Children) != 1 || option.Children[0].Label != "Map, Inspector" {
					t.Fatal("hidden window label missing")
				}
				w.view.activateListedTab(option.Children[0].Value)
			}
		}
		if found != (pass == 0) || shown != 1 {
			t.Fatal("menu did not restore once and refresh hidden windows")
		}
		app.CloseSelect()
	}
}
