package fluidui

import (
	"fmt"
	"testing"
)

func reflowScrollFixture(t *testing.T, kind string) (*UI, *Widget) {
	t.Helper()
	if kind == "list" {
		app, list, _ := listFixture(t, 1000)
		return app, list.Root()
	}
	if kind == "grid" {
		app, grid, _ := gridFixture(t, 1000, VirtualGridOptions{})
		return app, grid.Root()
	}
	app := NewUI()
	app.ReducedMotion = true
	var scroll *Widget
	var err error
	rows := make([]Element, 100)
	for i := range rows {
		rows[i] = idText(fmt.Sprint("row-", i), "A scrollable row").Height(Px(32)).NoShrink()
	}
	switch kind {
	case "tree":
		nodes := make([]TreeNode, 1000)
		for i := range nodes {
			nodes[i] = TreeNode{ID: fmt.Sprint(i), Text: "Row"}
		}
		var tree *TreeView
		tree, err = app.AddTreeView(TreeViewOptions{ID: "tree", Bounds: Rect{W: 220, H: 200}, Nodes: nodes})
		if tree != nil {
			scroll = tree.Root()
		}
	case "drawer":
		var drawer *Drawer
		drawer, err = app.AddDrawer(DrawerOptions{ID: "drawer", Open: true, Content: rows})
		if drawer != nil {
			scroll = drawer.content
		}
	case "sidebar":
		var sidebar *Sidebar
		items := make([]SidebarItem, 100)
		for i := range items {
			items[i] = SidebarItem{Value: fmt.Sprint(i), Text: "Scrollable item"}
		}
		sidebar, err = app.AddSidebar(SidebarOptions{ID: "sidebar", Items: items})
		if err == nil {
			err = app.Layout(Rect{W: 400, H: 300})
		}
		if err == nil {
			err = sidebar.Open()
		}
		if sidebar != nil {
			scroll = sidebar.scroll
		}
	case "navigation":
		var menu *NavigationMenu
		menu, err = app.AddNavigationMenu(NavigationMenuOptions{ID: "nav", Items: []NavigationItem{{ID: "rows", Label: "Rows", Content: rows}}})
		if err == nil {
			err = app.Layout(Rect{W: 400, H: 300})
		}
		if err == nil {
			menu.open(0)
			scroll = app.byID["nav::rows::viewport"]
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	if scroll == nil {
		t.Fatal("missing scroll fixture", kind)
	}
	if err := app.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	app.ReducedMotion = false
	return app, scroll
}

func TestScrollingSurvivesCollectionAndOverlayReflow(t *testing.T) {
	for _, kind := range []string{"list", "grid", "tree", "drawer", "sidebar", "navigation"} {
		for _, input := range []string{"wheel", "precise", "phased"} {
			t.Run(kind+"/"+input, func(t *testing.T) {
				app, scroll := reflowScrollFixture(t, kind)
				b, _ := app.Bounds(scroll.ID)
				for i := range 6 {
					phase := ScrollDelta
					if input == "phased" {
						phase = ScrollUpdate
						if i == 0 {
							phase = ScrollBegin
						}
					}
					before := scroll.ScrollY
					if !app.HandleScroll(ScrollInput{X: b.X + b.W/2, Y: b.Y + b.H/2, DeltaY: 24, Precise: input != "wheel", Phase: phase}) {
						t.Fatal("input was not handled", i)
					}
					// Every real frame lays out before the next wheel event. This
					// must bound the offset without cancelling gesture ownership.
					if err := app.Layout(app.Viewport); err != nil {
						t.Fatal(err)
					}
					app.StepScroll(1.0 / 60)
					if scroll.ScrollY <= before {
						t.Fatalf("scroll stopped at event %d: %g -> %g", i, before, scroll.ScrollY)
					}
				}
			})
		}
	}
}
