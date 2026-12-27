package fluidui

import "testing"

func TestMenubarPopupFitsContentAndExpandedHitArea(t *testing.T) {
	ui, r, _ := drawerTestUI(t)
	var action string
	options := []SelectOption{
		{Value: "new", Label: "Create a new document", Shortcut: "Ctrl+N"},
		{Value: "sidebar", Label: "Show sidebar", Kind: MenuCheckbox, Checked: true},
	}
	_, err := ui.AddMenubar(MenubarOptions{ID: "menu", Menus: []MenubarMenu{
		{ID: "file", Label: "File", Items: options},
	}, OnAction: func(value string) { action = value }})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	if err := ui.OpenMenu("menu::file"); err != nil {
		t.Fatal(err)
	}
	b := ui.menuPanelBounds(0)
	label, _ := r.Measure(options[0].Label, 14, 400)
	shortcut, _ := r.Measure(options[0].Shortcut, 12, 400)
	shortcut += float64(len([]rune(options[0].Shortcut))) * 1.2
	if b.W < label+shortcut+16+26 {
		t.Fatalf("menu width %g cannot fit the label, shortcut and padding", b.W)
	}
	checkbox, _ := r.Measure(options[1].Label, 14, 400)
	if b.W < checkbox+24+26 {
		t.Fatalf("menu width %g cannot fit the checkbox label and gutter", b.W)
	}
	x, y := b.X+b.W-14, b.Y+21
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	if action != "new" || ui.selectMenu != nil {
		t.Fatalf("click in expanded menu area did not activate and dismiss: action=%q", action)
	}
}

func TestDropdownContentWidthRespectsBounds(t *testing.T) {
	ui, _, _ := drawerTestUI(t)
	w := &Widget{ID: "menu", Kind: DropdownKind, Bounds: Rect{700, 20, 60, 32},
		Options: []SelectOption{{Value: "long", Label: "A long menu item that needs a wider popup"}}}
	addWidget(t, ui, w)
	b := ui.selectBounds(w)
	if b.W <= 128 || b.X+b.W > ui.Viewport.W-8 {
		t.Fatalf("content width did not expand and shift at the viewport edge: %+v", b)
	}
	w.PopupBounds = Rect{20, 70, 140, 80}
	if got := ui.selectBounds(w); got != w.PopupBounds {
		t.Fatalf("explicit popup bounds changed: %+v", got)
	}
	w.PopupBounds = Rect{}
	ui.Viewport.W = 120
	if got := ui.selectBounds(w); got.X != 8 || got.W != 104 {
		t.Fatalf("menu escaped a narrow viewport: %+v", got)
	}
	ui.Viewport.W = 800
	w.Kind = SelectKind
	w.Options = []SelectOption{{Value: "short", Label: "Short"}} // a long label grows a select's menu too (select_menu_fit.go)
	if got := ui.selectBounds(w); got.W != 128 {
		t.Fatalf("dropdown sizing changed select width: %+v", got)
	}
}

func TestMenubarKeyboardHoverAndDisabledRovingFocus(t *testing.T) {
	ui, _, _ := drawerTestUI(t)
	var actions []string
	var changes []MenuChange
	m, err := ui.AddMenubar(MenubarOptions{ID: "menu", Menus: []MenubarMenu{
		{ID: "disabled", Label: "Disabled", Disabled: true},
		{ID: "edit", Label: "Edit", Items: []SelectOption{{Value: "copy", Label: "Copy"}, {Value: "checked", Label: "Check", Kind: MenuCheckbox}}},
		{ID: "view", Label: "View", Items: []SelectOption{{Value: "sub", Label: "Submenu", Children: []SelectOption{{Value: "child", Label: "Child"}}}, {Value: "about", Label: "About"}}},
	}, OnAction: func(value string) { actions = append(actions, value) }, OnChange: func(value MenuChange) { changes = append(changes, value) }})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.AddTree(idButton("outside", "Outside").WithBounds(Rect{20, 400, 100, 36}), idNewDropdownMenu("other", "Other", DropdownMenuProps{Options: []SelectOption{{Value: "unrelated", Label: "Unrelated"}}}).WithBounds(Rect{20, 450, 100, 36})); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyTab, false)
	if ui.Focused() != "menu::edit" {
		t.Fatalf("initial focus=%q", ui.Focused())
	}
	ui.KeyDown(KeyRight, false)
	ui.KeyDown(KeyDown, false)
	ui.KeyDown(KeyRight, false)
	if ui.selectMenu == nil || ui.selectMenu.owner != "menu::view" || ui.selectMenu.focusDepth != 1 {
		t.Fatal("Right did not enter native submenu")
	}
	ui.KeyDown(KeyLeft, false)
	ui.KeyDown(KeyEnd, false)
	if ui.selectMenu.owner != "menu::view" || ui.selectMenu.active != 1 {
		t.Fatal("End moved menubar instead of menu items")
	}
	ui.KeyDown(KeyEnter, false)
	if len(actions) != 1 || actions[0] != "about" {
		t.Fatalf("menu action=%v", actions)
	}
	if err := ui.Focus("menu::edit"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyDown, false)
	ui.KeyDown(KeyEnd, false)
	ui.KeyDown(KeyEnter, false)
	if len(changes) != 1 || changes[0].Value != "checked" || !changes[0].Checked {
		t.Fatalf("checkbox callback=%v", changes)
	}
	if ui.selectMenu == nil || ui.selectMenu.owner != "menu::edit" || ui.selectMenu.active != 1 || ui.Focused() != "menu::edit" {
		t.Fatal("checkbox toggle dismissed the menubar or lost its active item")
	}
	ui.KeyDown(KeySpace, false)
	if len(changes) != 2 || changes[1].Checked || ui.selectMenu == nil {
		t.Fatal("Space did not toggle the checkbox again in the open menubar")
	}
	if err := ui.OpenMenu("other"); err != nil {
		t.Fatal(err)
	}
	b, _ := ui.Bounds("menu::edit")
	ui.PointerMove(b.X+b.W/2, b.Y+b.H/2)
	if ui.selectMenu.owner != "other" {
		t.Fatal("menubar stole unrelated dropdown on hover")
	}
	ui.CloseSelect()
	if err := ui.OpenMenu("menu::edit"); err != nil {
		t.Fatal(err)
	}
	b, _ = ui.Bounds("menu::view")
	ui.PointerMove(b.X+b.W/2, b.Y+b.H/2)
	if ui.selectMenu.owner != "menu::view" {
		t.Fatal("hover did not switch own menu")
	}
	ui.KeyDown(KeyEscape, false)
	if ui.selectMenu != nil || ui.Focused() != "menu::view" {
		t.Fatal("Escape did not return to own trigger")
	}
	m.menus[2].Disabled = true
	if err := ui.Focus("outside"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyTab, true)
	if ui.Focused() != "menu::edit" {
		t.Fatal("disabling active menu removed menubar from Tab order")
	}
	ui.KeyDown(KeyDown, false)
	ui.KeyDown(KeyTab, false)
	if ui.selectMenu != nil || ui.Focused() != "outside" {
		t.Fatal("Tab did not close menu and leave menubar")
	}
}

func TestNavigationMenuHoverEscapeNestedMenusAndViewport(t *testing.T) {
	ui, _, _ := drawerTestUI(t)
	linkCalls := 0
	n, err := ui.AddNavigationMenu(NavigationMenuOptions{ID: "nav", Items: []NavigationItem{
		{ID: "disabled", Label: "Disabled", Disabled: true},
		{ID: "one", Label: "One", Content: []Element{idButton("one-link", "One link"), idNewDropdownMenu("inner", "Inner menu", DropdownMenuProps{Options: []SelectOption{{Value: "action", Label: "Action"}}})}},
		{ID: "two", Label: "Two", Content: []Element{idButton("two-link", "Two link")}},
		{ID: "direct", Label: "Direct", OnClick: func() { linkCalls++ }},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{10, 20, 260, 220}); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyTab, false)
	ui.KeyDown(KeyDown, false)
	if !n.popups[1].Open || ui.Focused() != "one-link" {
		t.Fatal("Down did not enter popup content")
	}
	if err := ui.Focus("inner"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnter, false)
	ui.KeyDown(KeyEscape, false)
	if ui.selectMenu != nil || !n.popups[1].Open || ui.Focused() != "inner" {
		t.Fatal("Escape closed navigation instead of nested dropdown")
	}
	b, _ := ui.Bounds("nav::two")
	ui.PointerMove(b.X+b.W/2, b.Y+b.H/2)
	if n.popups[1].Open || !n.popups[2].Open {
		t.Fatal("hover did not switch navigation content")
	}
	ui.KeyDown(KeyEscape, false)
	if n.popups[2].Open || ui.Focused() != "nav::two" {
		t.Fatalf("hover opened popup returned focus to wrong trigger: %q", ui.Focused())
	}
	ui.KeyDown(KeyRight, false)
	ui.KeyDown(KeyEnter, false)
	if linkCalls != 1 {
		t.Fatal("direct navigation action did not run")
	}
	if err := ui.Focus("nav::one"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyDown, false)
	p, _ := ui.Bounds(n.popups[1].ID)
	if p.X < 10 || p.Y < 20 || p.X+p.W > 270 || p.Y+p.H > 240 {
		t.Fatalf("popup outside viewport: %+v", p)
	}
	n.Close()
	n.triggers[1].Disabled = true
	ui.setFocus(nil, false)
	ui.KeyDown(KeyTab, false)
	if ui.Focused() != "nav::two" {
		t.Fatal("disabled active navigation item broke roving Tab")
	}
}
