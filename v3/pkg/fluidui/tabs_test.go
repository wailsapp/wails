package fluidui

import (
	"reflect"
	"testing"
)

func tabsFixture(t *testing.T, options *TabsOptions) (*UI, *Widget) {
	t.Helper()
	ui := NewUI()
	if options == nil {
		options = &TabsOptions{Value: "a"}
	}
	root := &Widget{ID: "tabs", Kind: TabsKind, Tabs: options, Flex: &FlexStyle{Width: Px(360), Height: Px(200)}}
	addWidget(t, ui, root)
	addWidget(t, ui, &Widget{ID: "list", Kind: TabsListKind, Parent: root.ID})
	for _, value := range []string{"a", "disabled", "hidden", "b"} {
		addWidget(t, ui, &Widget{ID: "tab-" + value, Kind: TabKind, Parent: "list", Choice: value, Text: value,
			Disabled: value == "disabled", Hidden: value == "hidden", Bounds: Rect{W: 70, H: 29}})
	}
	for _, value := range []string{"a", "b"} {
		addWidget(t, ui, &Widget{ID: "panel-" + value, Kind: TabsContentKind, Parent: root.ID, Choice: value,
			Flex: &FlexStyle{Direction: Column, Gap: 6}})
		addWidget(t, ui, &Widget{ID: "input-" + value, Kind: InputKind, Parent: "panel-" + value, Text: value,
			Bounds: Rect{W: 220, H: 36}})
	}
	addWidget(t, ui, &Widget{ID: "after", Kind: ButtonKind, Bounds: Rect{400, 300, 80, 36}})
	if err := ui.Layout(Rect{W: 600, H: 400}); err != nil {
		t.Fatal(err)
	}
	return ui, root
}

func TestTabsCompositionSwitchesRetainedPanelsAtomically(t *testing.T) {
	ui, root := tabsFixture(t, nil)
	if !ui.byID["tab-a"].Checked || ui.byID["tab-b"].Checked || ui.visible(ui.byID["input-b"]) {
		t.Fatal("initial value did not associate trigger and panel")
	}
	if _, err := ui.TabsValue("missing"); err == nil {
		t.Fatal("unknown root was accepted")
	}
	var changes []string
	root.OnEvent = func(e Event) {
		if e.Type != Change {
			return
		}
		changes = append(changes, e.Value.(string))
		if e.ID != root.ID || e.Group != root.ID || root.Tabs.Value != e.Value || ui.byID["tab-a"].Checked || !ui.byID["tab-b"].Checked || ui.available(ui.byID["input-a"]) || !ui.available(ui.byID["input-b"]) {
			t.Fatal("callback saw stale selection or panel state")
		}
	}
	ui.setFocus(ui.byID["input-a"], true)
	ui.TextInput(" retained")
	if err := ui.SetTabsValue(root.ID, "b"); err != nil {
		t.Fatal(err)
	}
	if ui.focused != "tab-b" {
		t.Fatalf("focus remained in closing panel: %q", ui.focused)
	}
	if ui.byID["input-a"].Hidden || ui.byID["panel-a"].Hidden || ui.byID["input-a"].Text != "a retained" {
		t.Fatal("selection rewrote retained state or caller visibility")
	}
	if err := ui.SetTabsValue(root.ID, "b"); err != nil || !reflect.DeepEqual(changes, []string{"b"}) {
		t.Fatalf("same-value update emitted duplicate Change: %v, %v", changes, err)
	}
	if err := ui.SetTabsValue(root.ID, "unknown"); err == nil || root.Tabs.Value != "b" {
		t.Fatal("invalid choice mutated selection")
	}
	root.OnEvent = nil
	if err := ui.SetTabsValue(root.ID, "a"); err != nil {
		t.Fatal(err)
	}
	if ui.byID["input-a"].Text != "a retained" || !ui.available(ui.byID["input-a"]) {
		t.Fatal("reactivated panel lost its editor")
	}
	if value, ok := ui.GroupValue(root.ID); !ok || value != "a" {
		t.Fatalf("GroupValue compatibility = %q, %v", value, ok)
	}
}

func TestTabsOrientationAutomaticManualAndRovingFocus(t *testing.T) {
	for _, orientation := range []TabsOrientation{TabsHorizontal, TabsVertical} {
		for _, mode := range []TabsActivationMode{TabsAutomatic, TabsManual} {
			t.Run(string(orientation)+"/"+string(mode), func(t *testing.T) {
				ui, root := tabsFixture(t, &TabsOptions{Value: "a", Orientation: orientation, ActivationMode: mode})
				forward, ignored := KeyRight, KeyDown
				if orientation == TabsVertical {
					forward, ignored = KeyDown, KeyRight
				}
				ui.KeyDown(KeyTab, false)
				ui.KeyDown(ignored, false)
				if ui.focused != "tab-a" || root.Tabs.Value != "a" {
					t.Fatal("perpendicular arrow changed the tab set")
				}
				ui.KeyDown(forward, false)
				if ui.focused != "tab-b" {
					t.Fatalf("arrow did not skip unavailable tabs: %q", ui.focused)
				}
				if mode == TabsManual {
					if root.Tabs.Value != "a" {
						t.Fatal("manual focus activated a panel")
					}
					ui.KeyDown(KeyTab, false)
					if ui.focused != "panel-a" {
						t.Fatalf("Tab failed to enter selected content: %q", ui.focused)
					}
					ui.KeyDown(KeyTab, true)
					if ui.focused != "tab-b" {
						t.Fatal("manual list forgot its roving focus")
					}
					ui.KeyDown(KeyEnter, false)
				}
				if root.Tabs.Value != "b" {
					t.Fatal("activation failed")
				}
				ui.KeyDown(KeyTab, false)
				if ui.focused != "panel-b" {
					t.Fatalf("Tab skipped the active panel: %q", ui.focused)
				}
				ui.KeyDown(KeyTab, false)
				if ui.focused != "input-b" {
					t.Fatalf("Tab reached an inactive panel: %q", ui.focused)
				}
				ui.KeyDown(KeyTab, false)
				if ui.focused != "after" {
					t.Fatal("Tab failed to leave the tab set")
				}
				ui.setFocus(ui.byID["tab-b"], true)
				ui.KeyDown(forward, false)
				if ui.focused != "tab-a" {
					t.Fatal("navigation did not wrap")
				}
				ui.KeyDown(KeyEnd, false)
				if ui.focused != "tab-b" {
					t.Fatal("End did not reach last available trigger")
				}
				ui.KeyDown(KeyHome, false)
				ui.KeyDown(KeySpace, false)
				if ui.focused != "tab-a" || root.Tabs.Value != "a" {
					t.Fatal("Home or Space activation failed")
				}
			})
		}
	}
}

func TestTabsInactiveContentLeavesLayoutHitTestingAndCapture(t *testing.T) {
	ui, root := tabsFixture(t, nil)
	ui.byID["panel-a"].Flex.Height = Px(60)
	ui.byID["panel-b"].Flex.Height = Px(160)
	root.Flex.Height = Length{}
	root.Flex.Position = Absolute
	// A wrapper gives the root intrinsic height rather than viewport fill.
	addWidget(t, ui, &Widget{ID: "wrapper", Kind: FlexKind, Bounds: Rect{W: 400, H: 400}})
	root.Parent, root.parent = "wrapper", ui.byID["wrapper"]
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	oldHeight := root.Bounds.H
	a := ui.byID["input-a"]
	b := ui.worldBounds(a)
	ui.PointerDown(b.X+10, b.Y+10)
	if ui.focused != a.ID || ui.captured != a.ID {
		t.Fatal("fixture did not capture active input")
	}
	if err := ui.SetTabsValue(root.ID, "b"); err != nil {
		t.Fatal(err)
	}
	if ui.captured != "" || ui.textSelecting != "" || root.Bounds.H != oldHeight+100 {
		t.Fatalf("inactive content still affects capture/layout: %q %q height %v/%v", ui.captured, ui.textSelecting, oldHeight, root.Bounds.H)
	}
	if hit := ui.hit(b.X+10, b.Y+10); hit == a {
		t.Fatal("inactive editor remained hittable")
	}
	ui.PointerUp(b.X+10, b.Y+10)
	ui.byID["input-a"].Hidden = true
	if err := ui.SetTabsValue(root.ID, "a"); err != nil {
		t.Fatal(err)
	}
	if !ui.byID["input-a"].Hidden || ui.visible(a) {
		t.Fatal("activation overwrote caller Hidden")
	}
}

func TestTabsIndependentNestedAndLegacyScopes(t *testing.T) {
	ui, root := tabsFixture(t, nil)
	shared := &TabsOptions{Value: "a"}
	for _, id := range []string{"nested", "second"} {
		parent := ""
		if id == "nested" {
			parent = "panel-a"
		}
		addWidget(t, ui, &Widget{ID: id, Kind: TabsKind, Parent: parent, Tabs: shared})
		addWidget(t, ui, &Widget{ID: id + "-list", Kind: TabsListKind, Parent: id})
		for _, value := range []string{"a", "b"} {
			addWidget(t, ui, &Widget{ID: id + "-" + value, Kind: TabKind, Parent: id + "-list", Choice: value})
			addWidget(t, ui, &Widget{ID: id + "-panel-" + value, Kind: TabsContentKind, Parent: id, Choice: value})
		}
	}
	// A legacy group may use the same choice and group strings without merging
	// into a managed root. Its original event and keyboard behaviour remain intact.
	for _, value := range []string{"a", "b"} {
		addWidget(t, ui, &Widget{ID: "legacy-" + value, Kind: TabKind, Group: root.ID, Choice: value, Checked: value == "a"})
	}
	ui.setFocus(ui.byID["nested-a"], true)
	ui.KeyDown(KeyRight, false)
	if ui.byID["nested"].Tabs.Value != "b" || root.Tabs.Value != "a" || ui.byID["second"].Tabs.Value != "a" || shared.Value != "a" {
		t.Fatal("nested or shared-options selection leaked")
	}
	ui.setFocus(ui.byID["legacy-a"], true)
	ui.KeyDown(KeyRight, false)
	if ui.focused != "legacy-b" || !ui.byID["legacy-b"].Checked || root.Tabs.Value != "a" {
		t.Fatal("legacy selection crossed managed scope")
	}
	if err := ui.SetTabsValue(root.ID, "b"); err != nil {
		t.Fatal(err)
	}
	if ui.available(ui.byID["nested-b"]) || ui.byID["nested"].Tabs.Value != "b" || !ui.byID["legacy-b"].Checked {
		t.Fatal("outer switch destroyed nested state or touched legacy group")
	}
}

func TestTabsClosesOwnedPortalsAndRestoresFocus(t *testing.T) {
	for _, parent := range []string{"", "panel-a"} {
		t.Run("parent="+parent, func(t *testing.T) {
			ui, root := tabsFixture(t, nil)
			addWidget(t, ui, &Widget{ID: "popup", Kind: PopoverKind, Parent: parent, Bounds: Rect{400, 20, 160, 100}})
			addWidget(t, ui, &Widget{ID: "popup-input", Kind: InputKind, Parent: "popup", Bounds: Rect{5, 5, 140, 36}})
			ui.setFocus(ui.byID["input-a"], true)
			if err := ui.OpenOverlay("popup"); err != nil {
				t.Fatal(err)
			}
			if err := ui.SetTabsValue(root.ID, "b"); err != nil {
				t.Fatal(err)
			}
			if ui.byID["popup"].Open || ui.focused != "tab-b" || len(ui.overlays) != 0 {
				t.Fatalf("inactive panel portal survived: open %v focus %q stack %v", ui.byID["popup"].Open, ui.focused, ui.overlays)
			}
		})
	}
	ui, root := tabsFixture(t, nil)
	addWidget(t, ui, &Widget{ID: "select", Kind: SelectKind, Parent: "panel-a", Options: []SelectOption{{Value: "x", Label: "X"}}, Bounds: Rect{W: 100, H: 36}})
	if err := ui.OpenSelect("select"); err != nil {
		t.Fatal(err)
	}
	if err := ui.SetTabsValue(root.ID, "b"); err != nil {
		t.Fatal(err)
	}
	if ui.selectMenu != nil || ui.focused != "tab-b" {
		t.Fatal("inactive panel retained an open select")
	}
}

func TestTabsCallbacksKeepFinalSelectionAndRedirectedFocus(t *testing.T) {
	ui, root := tabsFixture(t, nil)
	var global []string
	root.OnEvent = func(e Event) {
		if e.Type == Change && e.Value == "b" {
			if err := ui.SetTabsValue(root.ID, "a"); err != nil {
				t.Fatal(err)
			}
		}
	}
	ui.OnEvent = func(e Event) {
		if e.Type == Change && e.ID == root.ID {
			global = append(global, e.Value.(string))
			if e.Value != root.Tabs.Value {
				t.Fatal("global callback received stale selected value")
			}
		}
	}
	if err := ui.SetTabsValue(root.ID, "b"); err != nil {
		t.Fatal(err)
	}
	if root.Tabs.Value != "a" || !reflect.DeepEqual(global, []string{"a"}) {
		t.Fatalf("reentrant value was overwritten: %s %v", root.Tabs.Value, global)
	}
	root.OnEvent, ui.OnEvent = nil, nil
	ui.byID["tab-b"].OnEvent = func(e Event) {
		if e.Type == Focus {
			ui.setFocus(ui.byID["after"], true)
		}
	}
	ui.setFocus(ui.byID["tab-a"], true)
	ui.KeyDown(KeyRight, false)
	if ui.focused != "after" || root.Tabs.Value != "a" {
		t.Fatal("arrow activation overwrote focus callback")
	}
}

func TestTabsPortalCallbacksCanReselectOrOpenAnotherOverlay(t *testing.T) {
	for _, action := range []string{"reselect", "open-other"} {
		t.Run(action, func(t *testing.T) {
			ui, root := tabsFixture(t, nil)
			for _, id := range []string{"owned", "other"} {
				addWidget(t, ui, &Widget{ID: id, Kind: PopoverKind, Bounds: Rect{400, 20, 160, 100}})
				addWidget(t, ui, &Widget{ID: id + "-input", Kind: InputKind, Parent: id, Bounds: Rect{5, 5, 140, 36}})
			}
			ui.setFocus(ui.byID["input-a"], true)
			if err := ui.OpenOverlay("owned"); err != nil {
				t.Fatal(err)
			}
			ui.byID["owned"].OnEvent = func(e Event) {
				if e.Type == OpenChange && e.Value == false {
					var err error
					if action == "reselect" {
						err = ui.SetTabsValue(root.ID, "a")
					} else {
						err = ui.OpenOverlay("other")
					}
					if err != nil {
						t.Fatal(err)
					}
				}
			}
			var changes []string
			root.OnEvent = func(e Event) {
				if e.Type == Change {
					changes = append(changes, e.Value.(string))
				}
			}
			if err := ui.SetTabsValue(root.ID, "b"); err != nil {
				t.Fatal(err)
			}
			if action == "reselect" && (root.Tabs.Value != "a" || !reflect.DeepEqual(changes, []string{"a"})) {
				t.Fatalf("outer selection emitted stale Change: %s %v", root.Tabs.Value, changes)
			}
			if action == "open-other" && (!ui.byID["other"].Open || ui.focused != "other-input") {
				t.Fatalf("portal callback lost focus: %q", ui.focused)
			}
		})
	}
}

func TestTabsValidationDisabledAndEmptyValue(t *testing.T) {
	for _, w := range []*Widget{
		{ID: "bad", Kind: TabsKind, Tabs: &TabsOptions{Orientation: "diagonal"}},
		{ID: "bad", Kind: TabsKind, Tabs: &TabsOptions{ActivationMode: "hover"}},
		{ID: "bad", Kind: TabsListKind},
		{ID: "bad", Kind: TabsContentKind},
	} {
		if err := NewUI().Add(w); err == nil {
			t.Fatalf("accepted invalid tabs widget: %+v", w)
		}
	}
	ui, root := tabsFixture(t, nil)
	for _, w := range []*Widget{
		{ID: "bad", Kind: TabsListKind, Parent: root.ID},
		{ID: "bad", Kind: TabsContentKind, Parent: root.ID},
		{ID: "bad", Kind: TabsContentKind, Parent: root.ID, Choice: "a"},
		{ID: "bad", Kind: TabKind, Parent: "list", Choice: "a"},
		{ID: "bad", Kind: TabKind, Parent: "list", Choice: "c", Checked: true},
		{ID: "bad", Kind: TabKind, Parent: "list", Multiple: true},
		{ID: "bad", Kind: TabKind, Parent: "list", Group: "other"},
	} {
		if err := ui.Add(w); err == nil {
			t.Fatalf("accepted invalid child: %+v", w)
		}
	}
	root.Disabled = true
	ui.KeyDown(KeyTab, false)
	if ui.focused != "after" {
		t.Fatal("disabled root retained keyboard stops")
	}
	if err := ui.SetTabsValue(root.ID, "b"); err != nil || root.Tabs.Value != "b" {
		t.Fatalf("programmatic selection of disabled root failed: %v", err)
	}
	root.Disabled = false
	ui.setFocus(ui.byID["input-b"], true)
	if err := ui.SetTabsValue(root.ID, ""); err != nil {
		t.Fatal(err)
	}
	if ui.visible(ui.byID["input-a"]) || ui.visible(ui.byID["input-b"]) || ui.focused != "tab-a" {
		t.Fatal("empty selection retained a panel or stranded focus")
	}
}

func TestTabsPointerActivationAndManualFocusMemory(t *testing.T) {
	ui, root := tabsFixture(t, &TabsOptions{Value: "a", ActivationMode: TabsManual})
	ui.setFocus(ui.byID["tab-a"], true)
	ui.KeyDown(KeyRight, false)
	// A pointer press on a disabled tab must neither focus nor select it.
	disabled := ui.worldBounds(ui.byID["tab-disabled"])
	ui.PointerDown(disabled.X+10, disabled.Y+10)
	ui.PointerUp(disabled.X+10, disabled.Y+10)
	if root.Tabs.Value != "a" || ui.focused == "tab-disabled" {
		t.Fatal("disabled trigger activated")
	}
	a := ui.worldBounds(ui.byID["tab-a"])
	ui.PointerDown(a.X+10, a.Y+10)
	ui.PointerUp(a.X+10, a.Y+10)
	ui.KeyDown(KeyTab, false)
	ui.KeyDown(KeyTab, true)
	if ui.focused != "tab-a" {
		t.Fatalf("pointer-focused tab was not retained as the Tab stop: %q", ui.focused)
	}
	b := ui.worldBounds(ui.byID["tab-b"])
	ui.PointerDown(b.X+10, b.Y+10)
	ui.PointerUp(b.X+10, b.Y+10)
	if root.Tabs.Value != "b" || !ui.available(ui.byID["input-b"]) {
		t.Fatal("pointer did not activate manual tabs")
	}
}

func TestTabsCancelsSpecializedCaptures(t *testing.T) {
	for _, kind := range []Kind{ScrollAreaKind, CarouselKind, ResizableKind} {
		t.Run(string(kind), func(t *testing.T) {
			ui, root := tabsFixture(t, nil)
			child := &Widget{ID: "interactive", Kind: kind, Parent: "panel-a", Bounds: Rect{W: 280, H: 100}, Flex: &FlexStyle{Height: Px(100), NoShrink: true}}
			if kind == ScrollAreaKind {
				child.ContentHeight = 800
			}
			addWidget(t, ui, child)
			if kind == CarouselKind || kind == ResizableKind {
				addWidget(t, ui, &Widget{ID: "child-one", Kind: FlexKind, Parent: child.ID})
				addWidget(t, ui, &Widget{ID: "child-two", Kind: FlexKind, Parent: child.ID})
			}
			if err := ui.Layout(ui.Viewport); err != nil {
				t.Fatal(err)
			}
			b := ui.worldBounds(child)
			x, y := b.X+b.W/2, b.Y+b.H/2
			switch kind {
			case ScrollAreaKind:
				_, thumb, ok := ui.scrollBar(child, false)
				if !ok {
					t.Fatal("fixture has no scrollbar")
				}
				x, y = thumb.X+thumb.W/2, thumb.Y+thumb.H/2
			case ResizableKind:
				handle, _ := ui.Bounds(resizableHandleID(child, 0))
				x, y = handle.X+handle.W/2, handle.Y+handle.H/2
			}
			ui.PointerDown(x, y)
			if ui.scrollDrag == nil && ui.carouselDrag == nil && ui.resizableDrag == nil {
				t.Fatal("fixture did not capture")
			}
			if err := ui.SetTabsValue(root.ID, "b"); err != nil {
				t.Fatal(err)
			}
			if ui.scrollDrag != nil || ui.carouselDrag != nil || ui.resizableDrag != nil {
				t.Fatal("inactive panel retained specialised capture")
			}
		})
	}
}

func TestTabsInactivePanelsDoNotPaintGPUCommands(t *testing.T) {
	ui, root := tabsFixture(t, nil)
	painted := map[string]int{}
	for _, value := range []string{"a", "b"} {
		value := value
		addWidget(t, ui, &Widget{ID: "paint-" + value, Kind: CustomKind, Parent: "panel-" + value, Bounds: Rect{W: 80, H: 30}, Paint: func(r *Renderer, b Rect) {
			painted[value]++
			r.Fill(b, 0, r.Theme.Primary)
		}})
	}
	backend := &recordingGPU{width: 600, height: 400, scale: 1, opacity: 1}
	r, err := newGPURenderer(600, 400, 1, NeutralLight(), backend)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	ui.Draw(r)
	if painted["a"] != 1 || painted["b"] != 0 || backend.bitmaps != 0 {
		t.Fatalf("initial panels submitted incorrect paint: %v", painted)
	}
	if err := ui.SetTabsValue(root.ID, "b"); err != nil {
		t.Fatal(err)
	}
	ui.Draw(r)
	if painted["a"] != 1 || painted["b"] != 1 || backend.bitmaps != 0 {
		t.Fatalf("inactive panel painted or uploaded a CPU bitmap: %v", painted)
	}
}
