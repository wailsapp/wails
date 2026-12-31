package fluidui

import (
	"fmt"
	"math"
	"reflect"
	"testing"
)

func contextFixture(t *testing.T) (*UI, *Widget) {
	t.Helper()
	ui := NewUI()
	ui.Viewport = Rect{0, 0, 772, 636}
	w := &Widget{ID: "context", Kind: ContextMenuKind, Bounds: Rect{32, 92, 300, 180}, PopupBounds: Rect{W: 240}, Options: contextMenuExampleOptions()}
	addWidget(t, ui, w)
	return ui, w
}

func menuClick(t *testing.T, ui *UI, depth, index int) {
	t.Helper()
	m := ui.selectMenu
	row := menuOptionRow(ui.menuPanelBounds(depth), m.options(ui.byID[m.owner], depth), index, m.panel(depth).scroll)
	ui.PointerDown(row.X+12, row.Y+row.H/2)
	ui.PointerUp(row.X+12, row.Y+row.H/2)
}

func TestContextMenuPointerAndKeyboardInvocation(t *testing.T) {
	ui, w := contextFixture(t)
	child := &Widget{ID: "child", Parent: w.ID, Kind: ButtonKind, Bounds: Rect{10, 10, 100, 32}, Disabled: true}
	addWidget(t, ui, child)
	var clicks int
	ui.OnEvent = func(e Event) {
		if e.Type == Click {
			clicks++
		}
	}
	ui.SecondaryPointerDown(54, 114)
	if ui.selectMenu == nil || ui.selectMenu.owner != w.ID || ui.selectMenu.active != -1 || clicks != 0 {
		t.Fatal("secondary press did not open the disabled descendant's enabled region without activation")
	}
	if got := ui.selectBounds(w); got.X != 56 || got.Y != 114 {
		t.Fatalf("pointer anchor: %+v", got)
	}
	ui.CloseSelect()
	child.Disabled = false
	ui.setFocus(child, true)
	ui.KeyDown(KeyF10, false)
	if ui.selectMenu != nil {
		t.Fatal("unmodified F10 opened a context menu")
	}
	ui.KeyDown(KeyF10, true)
	if ui.selectMenu == nil || ui.selectMenu.active != 1 || ui.focused != child.ID {
		t.Fatal("Shift+F10 failed to select first action or preserve invoking focus")
	}
	b := ui.worldBounds(child)
	if got := ui.selectBounds(w); got.X != b.X+2 || got.Y != b.Y+b.H {
		t.Fatalf("keyboard anchor: %+v", got)
	}
	ui.KeyDown(KeyTab, false)
	if ui.focused != child.ID || ui.selectMenu == nil {
		t.Fatal("Tab escaped the menu")
	}
	ui.KeyDown(KeyEscape, false)
	if ui.focused != child.ID {
		t.Fatal("dismissal lost invoking focus")
	}
	ui.KeyDown(KeyContextMenu, false)
	if ui.selectMenu == nil {
		t.Fatal("context-menu key did not open")
	}
	ui.CloseSelect()
	w.Disabled = true
	ui.SecondaryPointerDown(54, 114)
	ui.KeyDown(KeyContextMenu, false)
	if ui.selectMenu != nil {
		t.Fatal("disabled context ancestor opened")
	}
	if err := ui.OpenContextMenu(w.ID, 10, 10); err == nil {
		t.Fatal("programmatic opening ignored disabled state")
	}
}

func TestContextMenuNestedKeyboardAndSelection(t *testing.T) {
	ui, w := contextFixture(t)
	ui.setFocus(w, true)
	ui.KeyDown(KeyContextMenu, false)
	ui.TextInput("more")
	ui.KeyDown(KeyRight, false)
	if len(ui.selectMenu.levels) != 1 || ui.selectMenu.focusDepth != 1 || ui.selectMenu.panel(1).active != 0 {
		t.Fatal("Right did not enter submenu")
	}
	ui.TextInput("developer")
	ui.KeyDown(KeyEnter, false)
	if len(ui.selectMenu.levels) != 2 || ui.selectMenu.focusDepth != 2 {
		t.Fatal("Enter did not enter nested submenu")
	}
	ui.KeyDown(KeyLeft, false)
	if len(ui.selectMenu.levels) != 1 || ui.selectMenu.focusDepth != 1 || ui.selectMenu.panel(1).active != 3 {
		t.Fatal("Left did not restore parent submenu trigger")
	}
	ui.KeyDown(KeyRight, false)
	ui.KeyDown(KeyDown, false)
	var events []Event
	ui.OnEvent = func(e Event) {
		events = append(events, e)
		if e.Type == Click && ui.selectMenu != nil {
			t.Fatal("action callback saw an undismissed menu")
		}
	}
	ui.KeyDown(KeyEnter, false)
	if len(events) != 2 || events[0].Type != OpenChange || events[0].Value != false || events[1].Type != Click || events[1].Value != "source" {
		t.Fatalf("nested action events: %#v", events)
	}
	_ = ui.OpenContextMenu(w.ID, 292, 112)
	ui.openSubmenu(0, 5, true)
	ui.openSubmenu(1, 3, true)
	ui.KeyDown(KeyEscape, false)
	if ui.selectMenu != nil {
		t.Fatal("Escape should dismiss the complete Radix menu tree")
	}
}

func TestContextMenuHoverDelayGraceAndNestedPointer(t *testing.T) {
	ui, w := contextFixture(t)
	_ = ui.OpenContextMenu(w.ID, 292, 112)
	ui.PointerMove(500, 270)
	ui.AnimationTime = .099
	ui.StepMenus()
	if len(ui.selectMenu.levels) != 0 {
		t.Fatal("submenu opened before 100ms")
	}
	ui.AnimationTime = .1
	ui.StepMenus()
	if len(ui.selectMenu.levels) != 1 {
		t.Fatal("submenu failed to open at 100ms")
	}
	if got := ui.menuPanelBounds(1); got != (Rect{529, 254, 196, 115}) {
		t.Fatalf("submenu geometry: %+v", got)
	}
	ui.PointerMove(520, 302)
	if len(ui.selectMenu.levels) != 1 || ui.selectMenu.active != 5 {
		t.Fatal("diagonal traversal collapsed submenu")
	}
	ui.PointerMove(540, 270)
	if ui.selectMenu.focusDepth != 1 || ui.selectMenu.panel(1).active != 0 {
		t.Fatal("pointer failed to enter submenu")
	}
	var selected any
	ui.OnEvent = func(e Event) {
		if e.Type == Click {
			selected = e.Value
		}
	}
	menuClick(t, ui, 1, 0)
	if selected != "save" || ui.selectMenu != nil {
		t.Fatalf("submenu click selected %v", selected)
	}
	_ = ui.OpenContextMenu(w.ID, 292, 112)
	ui.PointerMove(500, 270)
	ui.AnimationTime = .201
	ui.StepMenus()
	ui.PointerMove(520, 302)
	ui.AnimationTime = .502
	ui.PointerMove(521, 303)
	if len(ui.selectMenu.levels) != 0 || ui.selectMenu.active != 7 {
		t.Fatal("expired pointer grace retained stale submenu")
	}
}

func TestContextMenuNestedCheckboxRadioAndDisabled(t *testing.T) {
	ui, w := contextFixture(t)
	w.Options = []SelectOption{{Value: "sub", Label: "Sub", Children: []SelectOption{
		{Value: "disabled", Label: "Unavailable", Disabled: true},
		{Value: "check", Label: "Checked", Kind: MenuCheckbox},
		{Value: "one", Label: "One", Kind: MenuRadio, Group: "nested", Checked: true},
		{Value: "two", Label: "Two", Kind: MenuRadio, Group: "nested"},
	}}}
	var changes []MenuChange
	ui.OnEvent = func(e Event) {
		if e.Type == Change {
			changes = append(changes, e.Value.(MenuChange))
		}
	}
	_ = ui.OpenContextMenu(w.ID, 292, 112)
	ui.openSubmenu(0, 0, true)
	if ui.selectMenu.panel(1).active != 1 {
		t.Fatal("submenu autofocus did not skip disabled item")
	}
	menuClick(t, ui, 1, 0)
	if ui.selectMenu == nil || len(changes) != 0 {
		t.Fatal("disabled submenu item activated")
	}
	menuClick(t, ui, 1, 1)
	if !w.Options[0].Children[1].Checked || !reflect.DeepEqual(changes, []MenuChange{{Value: "check", Checked: true}}) {
		t.Fatalf("checkbox state/events: %#v", changes)
	}
	if ui.selectMenu == nil || len(ui.selectMenu.levels) != 1 || ui.selectMenu.focusDepth != 1 || ui.selectMenu.panel(1).active != 1 {
		t.Fatal("checkbox toggle dismissed or reset its submenu")
	}
	menuClick(t, ui, 1, 3)
	if w.Options[0].Children[2].Checked || !w.Options[0].Children[3].Checked || ui.selectMenu != nil {
		t.Fatal("nested radio group did not commit exclusive state and dismiss")
	}
	_ = ui.OpenContextMenu(w.ID, 292, 112)
	ui.openSubmenu(0, 0, true)
	w.Options[0].Disabled = true
	ui.KeyDown(KeyEnter, false)
	if len(changes) != 2 || len(ui.selectMenu.levels) != 0 {
		t.Fatal("disabled submenu ancestor retained actionable children")
	}
}

func TestContextMenuCollisionScrollAndResize(t *testing.T) {
	ui, w := contextFixture(t)
	ui.Viewport = Rect{20, 30, 500, 240}
	w.PopupBounds.W = 180
	w.Options = []SelectOption{{Value: "sub", Label: "Sub", SubmenuWidth: 160}}
	for i := 0; i < 20; i++ {
		w.Options[0].Children = append(w.Options[0].Children, SelectOption{Value: fmt.Sprint(i), Label: fmt.Sprintf("Action %02d", i)})
	}
	_ = ui.OpenContextMenu(w.ID, 320, 60)
	ui.openSubmenu(0, 0, true)
	root, sub := ui.menuPanelBounds(0), ui.menuPanelBounds(1)
	if sub.X >= root.X || sub.Y < 30 || sub.Y+sub.H > 270 {
		t.Fatalf("submenu failed left flip/vertical clamp: root%+v sub%+v", root, sub)
	}
	ui.Wheel(sub.X+20, sub.Y+20, 0, 160)
	if ui.selectMenu.panel(1).scroll != 160 || ui.selectMenu.scroll != 0 {
		t.Fatal("wheel scrolled the wrong level")
	}
	ui.KeyDown(KeyEnd, false)
	row := menuOptionRow(ui.menuPanelBounds(1), w.Options[0].Children, 19, ui.selectMenu.panel(1).scroll)
	if row.Y+row.H > sub.Y+sub.H-5 {
		t.Fatal("End did not reveal final nested option")
	}
	ui.Viewport = Rect{0, 0, 120, 100}
	ui.StepMenus()
	for depth := 0; depth <= len(ui.selectMenu.levels); depth++ {
		b := ui.menuPanelBounds(depth)
		if b.X < 0 || b.Y < 0 || b.X+b.W > 120 || b.Y+b.H > 100 {
			t.Fatalf("resize placed panel outside viewport: %+v", b)
		}
	}
}

func TestContextMenuScrollAndModalParent(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{0, 0, 600, 400}
	addWidget(t, ui, &Widget{ID: "outside", Kind: ContextMenuKind, Bounds: Rect{400, 20, 150, 100}, Options: []SelectOption{{Value: "outside", Label: "Outside"}}})
	addWidget(t, ui, &Widget{ID: "dialog", Kind: DialogKind, Bounds: Rect{40, 40, 300, 300}, Open: true})
	addWidget(t, ui, &Widget{ID: "scroll", Parent: "dialog", Kind: ScrollAreaKind, Bounds: Rect{20, 40, 220, 160}, ContentHeight: 600})
	w := &Widget{ID: "inside", Parent: "scroll", Kind: ContextMenuKind, Bounds: Rect{10, 100, 200, 60}, Options: []SelectOption{{Value: "inside", Label: "Inside"}}}
	addWidget(t, ui, w)
	_ = ui.ScrollTo("scroll", 0, 80)
	b := ui.worldBounds(w)
	ui.SecondaryPointerDown(b.X+10, b.Y+10)
	if ui.selectMenu == nil || ui.selectMenu.owner != w.ID {
		t.Fatal("scrolled modal context target did not open")
	}
	popup := ui.selectBounds(w)
	if popup.X != b.X+12 || popup.Y != b.Y+10 {
		t.Fatalf("scroll offsets applied twice to menu portal: %+v", popup)
	}
	ui.CloseSelect()
	ui.SecondaryPointerDown(430, 40)
	if ui.selectMenu != nil {
		t.Fatal("context menu behind a modal opened")
	}
	_ = ui.ScrollTo("scroll", 0, 300)
	ui.SecondaryPointerDown(b.X+10, b.Y+10)
	if ui.selectMenu != nil {
		t.Fatal("clipped scroll descendant opened at its old coordinates")
	}
}

func TestContextMenuCallbacksAndPointerCapture(t *testing.T) {
	ui, w := contextFixture(t)
	other := &Widget{ID: "other", Kind: DropdownKind, Bounds: Rect{400, 20, 140, 36}, Options: []SelectOption{{Value: "other-action", Label: "Other"}}}
	addWidget(t, ui, other)
	w.OnEvent = func(e Event) {
		if e.Type == OpenChange && e.Value == true {
			ui.CloseSelect()
		}
	}
	_ = ui.OpenContextMenu(w.ID, 292, 112)
	if ui.selectMenu != nil {
		t.Fatal("opening callback dismissal was overwritten")
	}
	w.OnEvent = nil
	_ = ui.OpenContextMenu(w.ID, 292, 112)
	w.OnEvent = func(e Event) {
		if e.Type == OpenChange && e.Value == false {
			_ = ui.OpenMenu(other.ID)
		}
	}
	_ = ui.OpenContextMenu(w.ID, 100, 120)
	if ui.selectMenu == nil || ui.selectMenu.owner != other.ID {
		t.Fatal("replacement overwrote reentrant close callback")
	}
	w.OnEvent = nil
	ui.CloseSelect()
	_ = ui.OpenContextMenu(w.ID, 292, 112)
	ui.openSubmenu(0, 5, true)
	row := menuOptionRow(ui.menuPanelBounds(1), w.Options[5].Children, 0, 0)
	var clicks int
	ui.OnEvent = func(e Event) {
		if e.Type == Click {
			clicks++
		}
	}
	ui.PointerDown(row.X+10, row.Y+10)
	w.Options[5].Children[0].Value = "replacement"
	ui.PointerUp(row.X+10, row.Y+10)
	if clicks != 0 {
		t.Fatal("release activated a replacement option")
	}
	ui.PointerDown(row.X+10, row.Y+10)
	ui.CancelPointer()
	ui.PointerUp(row.X+10, row.Y+10)
	if clicks != 0 {
		t.Fatal("cancelled nested capture activated")
	}
	ui.PointerDown(700, 500)
	ui.PointerUp(700, 500)
	if ui.selectMenu != nil || clicks != 0 {
		t.Fatal("outside dismissal activated a menu action")
	}
}

func TestDropdownNestedMenuReusesContextMachinery(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "dropdown", Kind: DropdownKind, Bounds: Rect{20, 20, 160, 36}, Options: []SelectOption{{Value: "sub", Label: "Sub", Children: []SelectOption{{Value: "leaf", Label: "Leaf"}}}}}
	addWidget(t, ui, w)
	if err := ui.OpenMenu(w.ID); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyRight, false)
	var selected any
	ui.OnEvent = func(e Event) {
		if e.Type == Click {
			selected = e.Value
		}
	}
	ui.KeyDown(KeyEnter, false)
	if selected != "leaf" || ui.focused != w.ID || ui.selectMenu != nil {
		t.Fatal("nested dropdown lost selection/focus semantics")
	}
}

func TestContextMenuValidation(t *testing.T) {
	for _, options := range [][]SelectOption{
		{{Value: "same", Children: []SelectOption{{Value: "same"}}}},
		{{Value: "sub", Children: []SelectOption{{Value: ""}}}},
		{{Value: "sub", Disabled: true, Children: []SelectOption{{Value: "bad", Kind: "unknown"}}}},
		{{Value: "sub", Kind: MenuCheckbox, Children: []SelectOption{{Value: "child"}}}},
		{{Value: "sub", SubmenuWidth: math.NaN()}},
	} {
		if err := NewUI().Add(&Widget{ID: "invalid", Kind: ContextMenuKind, Options: options}); err == nil {
			t.Fatalf("accepted invalid menu tree: %#v", options)
		}
	}
	// A Select's options can nest (select_nested.go); its checkable rows
	// still can't.
	if err := NewUI().Add(&Widget{ID: "select", Kind: SelectKind, Options: []SelectOption{{Value: "sub", Children: []SelectOption{{Value: "child"}}}}}); err != nil {
		t.Fatalf("Select refused a submenu: %v", err)
	}
	if err := NewUI().Add(&Widget{ID: "select", Kind: SelectKind, Options: []SelectOption{{Value: "sub", Kind: MenuRadio, Children: []SelectOption{{Value: "child"}}}}}); err == nil {
		t.Fatal("Select accepted a radio row's children")
	}
	ui, w := contextFixture(t)
	if err := ui.OpenContextMenu(w.ID, math.Inf(1), 0); err == nil {
		t.Fatal("nonfinite invocation point accepted")
	}
}

func contextMenuExampleOptions() []SelectOption {
	return []SelectOption{
		{Kind: MenuLabel, Label: "Workspace", Inset: true},
		{Value: "back", Label: "Back", Inset: true},
		{Value: "forward", Label: "Forward", Inset: true, Disabled: true},
		{Kind: MenuSeparator},
		{Value: "bookmarks", Label: "Show bookmarks", Kind: MenuCheckbox, Checked: true},
		{Value: "tools", Label: "More tools", Inset: true, SubmenuWidth: 196, Children: []SelectOption{
			{Value: "save", Label: "Save page as…"},
			{Value: "shortcut", Label: "Create shortcut…"},
			{Kind: MenuSeparator},
			{Value: "developer", Label: "Developer tools", Children: []SelectOption{
				{Value: "inspect", Label: "Inspect"},
				{Value: "source", Label: "View source"},
			}},
		}},
		{Kind: MenuSeparator},
		{Value: "personal", Label: "Personal", Kind: MenuRadio, Group: "workspace", Checked: true},
		{Value: "team", Label: "Team", Kind: MenuRadio, Group: "workspace"},
		{Kind: MenuSeparator},
		{Value: "delete", Label: "Delete workspace", Inset: true, Variant: Destructive},
	}
}
