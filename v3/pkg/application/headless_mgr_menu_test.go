//go:build !ios && !android

package application

import (
	"runtime"
	"slices"
	"testing"
)

func mgrSampleMenu() *Menu {
	menu := NewMenu()
	menu.Add("Plain").SetTooltip("tip")
	menu.AddSeparator()
	menu.AddCheckbox("Check", true)
	menu.AddRadio("R1", true)
	menu.AddRadio("R2", false)
	sub := menu.AddSubmenu("Sub")
	sub.Add("Inner").SetEnabled(false)
	sub.AddRadio("S1", false)
	sub.AddRadio("S2", true)
	menu.AddRadio("R3", false)
	menu.Add("Hidden").SetHidden(true)
	return menu
}

func TestHeadlessMgrMenuUpdateAndEditing(t *testing.T) {
	h := newHarness(t)
	menu := mgrSampleMenu()
	menu.Update()
	menu.Update()

	groups := map[string][]string{}
	var collect func(*Menu)
	collect = func(m *Menu) {
		for _, item := range m.items {
			if item.IsRadio() {
				names := []string{}
				for _, member := range item.radioGroupMembers {
					names = append(names, member.Label())
				}
				groups[item.Label()] = names
			}
			if item.IsSubmenu() {
				collect(item.GetSubmenu())
			}
		}
	}
	collect(menu)

	clone := menu.Clone()
	clone.SetLabel("clone")
	clone.FindByLabel("Inner").SetLabel("Changed")
	appended := NewMenuFromItems(NewMenuItem("First"), NewMenuItem("Second"))
	appended.Append(NewMenuFromItems(NewSubmenu("Third", NewMenuFromItems(NewMenuItem("Nested")))))
	appended.Append(nil)
	appended.Prepend(NewMenuFromItems(NewMenuItem("Zeroth")))

	h.snapshot("manager/menu_update_and_editing", map[string]any{
		"calls":       h.rec.Calls(),
		"radioGroups": groups,
		"original":    describeMenu(menu),
		"clone":       describeMenu(clone),
		"appended":    describeMenu(appended),
	})

	if menu.ItemAt(-1) != nil || menu.ItemAt(100) != nil || menu.ItemAt(0).Label() != "Plain" {
		t.Error("ItemAt bounds behaviour changed")
	}
	if menu.FindByLabel("absent") != nil {
		t.Error("FindByLabel found an absent label")
	}
	// Today Prepend, unlike Append, does not tolerate a nil menu.
	if !mgrPanics(func() { appended.Prepend(nil) }) {
		t.Error("Prepend(nil) no longer panics")
	}

	inner := menu.FindByLabel("Inner")
	menu.RemoveMenuItem(inner)
	if menu.FindByLabel("Inner") != nil {
		t.Error("RemoveMenuItem did not reach the submenu")
	}
}

func TestHeadlessMgrMenuRolesLookup(t *testing.T) {
	newHarness(t)
	menu := NewMenu()
	sub := menu.AddSubmenu("Sub")
	if got := sub.AddRole(Print); got != sub {
		t.Error("AddRole should return the receiver")
	}
	if item := menu.FindByRole(Print); item == nil || item.Label() != "Print" {
		t.Errorf("FindByRole in submenu = %v", item)
	}
	if menu.FindByRole(Quit) != nil {
		t.Error("FindByRole found an absent role")
	}
	before := len(menu.items)
	menu.AddRole(NoRole)
	if len(menu.items) != before {
		t.Error("NoRole added an item")
	}
}

func TestHeadlessMgrSectionHeader(t *testing.T) {
	newHarness(t)
	menu := NewMenu()
	menu.AddSectionHeader("Head")
	if !menuSectionHeadersSupported() {
		if len(menu.items) != 0 {
			t.Fatalf("unsupported platform added %d items", len(menu.items))
		}
		return
	}
	if len(menu.items) != 1 || menu.items[0].Enabled() || menu.items[0].itemType != sectionHeader {
		t.Errorf("section header = %+v", describeMenu(menu))
	}
}

func TestHeadlessMgrMenuClearAndDestroy(t *testing.T) {
	h := newHarness(t)
	menu := NewMenu()
	item := menu.Add("rendered")
	menu.Update()
	menu.Clear()
	if getMenuItemByID(item.id) != item {
		t.Error("rendered menu dropped a just-cleared ID")
	}
	next := menu.Add("next")
	menu.Clear()
	if getMenuItemByID(item.id) != nil || getMenuItemByID(next.id) != next {
		t.Error("retired ID generations changed")
	}

	sub := menu.AddSubmenu("sub")
	child := sub.Add("child")
	parent := menu.items[0]
	parent.impl = &mockMenuItem{rec: h.rec, name: "sub"}
	child.impl = &mockMenuItem{rec: h.rec, name: "child"}
	child.SetAccelerator("Shift+d").OnClick(func(*Context) {})
	child.setContextData(&ContextMenuData{Data: "x"})
	h.rec.Take()
	menu.Destroy()
	if getMenuItemByID(next.id) != nil || getMenuItemByID(parent.id) != nil || getMenuItemByID(child.id) != nil {
		t.Error("Destroy left IDs registered")
	}
	if child.accelerator != nil || child.callback != nil || child.contextMenuData != nil || parent.submenu != nil {
		t.Error("Destroy left references on the items")
	}
	if want := []string{"menuitem:sub.destroy()", "menuitem:child.destroy()"}; !slices.Equal(h.rec.Calls(), want) {
		t.Errorf("calls = %v", h.rec.Calls())
	}
}

func TestHeadlessMgrMenuUpdateNoop(t *testing.T) {
	h := newHarness(t)
	h.app.running = false
	NewMenu().Update()
	globalApplication = nil
	NewMenu().Update()
	NewContextMenu("orphan").Destroy()
	globalApplication = h.app
	h.app.running = true
	if calls := h.rec.Calls(); len(calls) != 0 {
		t.Errorf("calls = %v", calls)
	}
	if _, ok := h.app.ContextMenu.Get("orphan"); ok {
		t.Error("menu registered with no application")
	}
}

func TestHeadlessMgrMenuItemSetters(t *testing.T) {
	h := newHarness(t)
	item := NewMenuItem("item")
	item.impl = &mockMenuItem{rec: h.rec, name: "i"}
	item.SetLabel("label").SetTooltip("tip").SetEnabled(false).SetChecked(true).
		SetHidden(true).SetBitmap([]byte{1, 2, 3}).SetRole(Cut).SetAccelerator("Shift+a")
	accel := item.GetAccelerator()
	item.RemoveAccelerator()
	item.RemoveAccelerator()

	radios := NewMenu()
	a := radios.AddRadio("a", true)
	b := radios.AddRadio("b", false)
	a.impl = &mockMenuItem{rec: h.rec, name: "a"}
	b.impl = &mockMenuItem{rec: h.rec, name: "b"}
	radios.processRadioGroups()
	b.SetChecked(true)

	h.snapshot("manager/menuitem_setters", map[string]any{
		"calls":       h.rec.Calls(),
		"accelerator": accel,
		"after":       item.GetAccelerator(),
		"role":        int(item.role),
		"checked":     []bool{a.Checked(), b.Checked()},
	})
	if !item.Hidden() || item.Enabled() || item.Tooltip() != "tip" || item.IsSeparator() || item.IsSubmenu() || item.IsCheckbox() || item.IsRadio() {
		t.Error("getters changed")
	}
	if !NewMenuItemSeparator().IsSeparator() || !NewMenuItemCheckbox("c", false).IsCheckbox() {
		t.Error("type predicates changed")
	}
}

func TestHeadlessMgrMenuItemInvalidAccelerator(t *testing.T) {
	h := newHarness(t)
	reports := mgrCaptureReports(h)
	item := NewMenuItem("x").SetAccelerator("Shift+q")
	item.SetAccelerator("nonsense+q")
	item.SetAccelerator("Shift+notakey")
	if item.GetAccelerator() != "Shift+Q" {
		t.Errorf("accelerator = %q", item.GetAccelerator())
	}
	h.snapshot("manager/menuitem_invalid_accelerator", reports.all())
}

func TestHeadlessMgrMenuItemClone(t *testing.T) {
	newHarness(t)
	menu := NewMenu()
	item := menu.AddSubmenu("s")
	item.Add("c")
	original := menu.items[0]
	original.SetAccelerator("Shift+c")
	original.setContextData(&ContextMenuData{Data: "d", X: 1, Y: 2})
	clone := original.Clone()
	// Clones share the ID of their source and are not registered themselves.
	if clone.id != original.id || getMenuItemByID(clone.id) != original {
		t.Error("clone identity changed")
	}
	if clone.submenu == original.submenu || clone.accelerator == original.accelerator || clone.contextMenuData == original.contextMenuData {
		t.Error("clone shares nested state")
	}
	if clone.GetAccelerator() != "Shift+C" || clone.contextMenuData.Data != "d" || clone.submenu.items[0].contextMenuData.Data != "d" {
		t.Error("clone lost state")
	}
}

func TestHeadlessMgrMenuItemClicks(t *testing.T) {
	h := newHarness(t)
	type click struct {
		Label   string
		Checked bool
		Data    string
	}
	clicks := make(chan click, 1)
	record := func(ctx *Context) {
		clicks <- click{ctx.ClickedMenuItem().Label(), ctx.IsChecked(), ctx.ContextMenuData()}
	}
	menu := NewMenu()
	plain := menu.Add("plain").OnClick(record)
	check := menu.AddCheckbox("check", false).OnClick(record)
	r1 := menu.AddRadio("r1", true).OnClick(record)
	r2 := menu.AddRadio("r2", false).OnClick(record)
	menu.processRadioGroups()
	for _, item := range []*MenuItem{plain, check, r1, r2} {
		item.impl = &mockMenuItem{rec: h.rec, name: item.label}
	}
	menu.setContextData(&ContextMenuData{Data: "ctx"})

	got := []click{}
	for _, item := range []*MenuItem{plain, check, check, r2} {
		h.app.Menu.handleMenuItemClicked(item.id)
		got = append(got, mgrWait(t, clicks, "click"))
	}
	// An item with no callback still toggles.
	silent := menu.AddCheckbox("silent", false)
	silent.handleClick()

	h.snapshot("manager/menuitem_clicks", map[string]any{
		"clicks":  got,
		"calls":   h.rec.Calls(),
		"checked": []bool{check.Checked(), r1.Checked(), r2.Checked(), silent.Checked()},
	})

	reports := mgrCaptureReports(h)
	h.app.Menu.handleMenuItemClicked(^uint(0) >> 1)
	if all := reports.all(); len(all) != 1 {
		t.Errorf("reports = %v", all)
	}
}

func TestHeadlessMgrMenuManager(t *testing.T) {
	h := newHarness(t, func(o *Options) {
		o.Description = "desc"
		o.Icon = []byte{1, 2}
	})
	menu := h.app.NewMenu()
	menu.Add("A")
	h.app.Menu.Set(menu)
	if h.app.Menu.GetApplicationMenu() != menu || h.app.Menu.New() == nil {
		t.Error("menu manager accessors changed")
	}
	h.app.Menu.ShowAbout()

	// Before Run there is no platform application: the menu is only stored.
	h.app.impl = nil
	h.app.Menu.SetApplicationMenu(nil)
	h.app.Menu.ShowAbout()
	h.app.impl = h.plat
	if h.app.Menu.GetApplicationMenu() != nil {
		t.Error("menu not stored")
	}
	h.snapshot("manager/menu_manager", h.rec.Calls())
}

func TestHeadlessMgrContextMenus(t *testing.T) {
	h := newHarness(t)
	menu := NewContextMenu("one")
	menu.Add("A")
	menu.Update()
	unnamed := h.app.ContextMenu.New()
	h.app.ContextMenu.Add("two", unnamed)

	got, ok := h.app.ContextMenu.Get("one")
	if !ok || got != menu || len(h.app.ContextMenu.GetAll()) != 2 {
		t.Errorf("registry: ok=%v n=%d", ok, len(h.app.ContextMenu.GetAll()))
	}
	menu.Destroy()
	h.app.ContextMenu.Remove("two")
	h.app.ContextMenu.Remove("absent")
	if len(h.app.ContextMenu.GetAll()) != 0 {
		t.Error("menus not removed")
	}
	h.snapshot("manager/context_menu", h.rec.Calls())
}

func TestHeadlessMgrKeyBindings(t *testing.T) {
	h := newHarness(t)
	w := h.window(WebviewWindowOptions{Name: "main"})
	log := &mgrLog{}
	kb := h.app.KeyBinding

	kb.Add("Shift+A", func(window Window) { log.add("binding A in " + window.Name()) })
	kb.Add("Shift+N", nil)
	// Add stores the string verbatim, while the platforms report the
	// normalised spelling, so this binding never matches a real key press.
	kb.Add("shift+b", func(Window) { log.add("binding b") })

	clicked := make(chan string, 4)
	click := func(ctx *Context) { clicked <- ctx.ClickedMenuItem().Label() }
	itemA := NewMenuItem("menu A").SetAccelerator("Shift+a").OnClick(click)
	itemM := NewMenuItem("menu M").SetAccelerator("Shift+m").OnClick(click)
	kb.addMenuBinding(itemA)
	kb.addMenuBinding(itemM)

	results := map[string]bool{}
	for _, key := range []string{"Shift+A", "Shift+B", "Shift+N", "Shift+Z"} {
		results[key] = kb.Process(key, w)
	}
	results["Shift+M"] = kb.Process("Shift+M", w)
	log.add("menu click: " + mgrWait(t, clicked, "menu binding"))

	all := kb.GetAll()
	slices.SortFunc(all, func(a, b *KeyBinding) int {
		if a.Accelerator < b.Accelerator {
			return -1
		}
		return 1
	})
	names := []string{}
	for _, binding := range all {
		names = append(names, binding.Accelerator)
		if binding.Accelerator == "Shift+M" {
			binding.Callback(w)
			log.add("GetAll click: " + mgrWait(t, clicked, "GetAll callback"))
		}
	}

	// Removing a different item under the same chord keeps the binding.
	kb.removeMenuBinding(NewMenuItem("other").SetAccelerator("Shift+m"))
	results["M after foreign removal"] = kb.Process("Shift+M", w)
	mgrWait(t, clicked, "menu binding")
	kb.removeMenuBinding(itemM)
	results["M after removal"] = kb.Process("Shift+M", w)
	kb.Remove("Shift+A")
	results["A after removal"] = kb.Process("Shift+A", w)

	h.snapshot("manager/key_bindings", map[string]any{
		"handled": results,
		"log":     log.all(),
		"all":     names,
	})
}

func TestHeadlessMgrKeyBindingWindowEvent(t *testing.T) {
	h := newHarness(t)
	w := h.window(WebviewWindowOptions{Name: "main"})
	reports := mgrCaptureReports(h)
	h.app.KeyBinding.handleWindowKeyEvent(&windowKeyEvent{windowId: w.ID(), acceleratorString: "Shift+A"})
	h.app.KeyBinding.handleWindowKeyEvent(&windowKeyEvent{windowId: 999, acceleratorString: "Shift+A"})
	h.snapshot("manager/key_binding_window_event", map[string]any{
		"calls":   h.rec.Calls(),
		"reports": reports.all(),
	})
}

func TestHeadlessMgrAcceleratorParsing(t *testing.T) {
	// Only spellings that render the same on every platform.
	type result struct {
		Input, Output, Error string
	}
	results := []result{}
	for _, input := range []string{
		"a", "A", "plus", "F1", "f35", "Forward Delete", "page up", "numlock", " ",
		"Shift+a", "SHIFT+Escape", "Shift+Shift+x", "Shift+plus",
		"", "f36", "ab", "é", "\x01", "Shift+", "Hyper+a", "Shift++", "a+Shift",
	} {
		r := result{Input: input}
		accel, err := parseAccelerator(input)
		if err != nil {
			r.Error = err.Error()
		} else {
			r.Output = accel.String()
		}
		results = append(results, r)
	}
	assertSnapshot(t, "manager/accelerator_parsing", results)

	// The rendered form of "plus" cannot be parsed back.
	accel, err := parseAccelerator("Shift+plus")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parseAccelerator(accel.String()); err == nil {
		t.Errorf("%q now round-trips", accel.String())
	}

	// CmdOrCtrl and Ctrl are distinct modifiers that render alike off macOS.
	both, err := parseAccelerator("CmdOrCtrl+Ctrl+a")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"linux": "Ctrl+Ctrl+A", "windows": "Ctrl+Ctrl+A", "darwin": "Cmd+Ctrl+A"}[runtime.GOOS]
	if want != "" && both.String() != want {
		t.Errorf("String() = %q, want %q", both.String(), want)
	}
}
