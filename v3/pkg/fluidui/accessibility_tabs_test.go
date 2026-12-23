package fluidui

import "testing"

func TestAccessibilityTabsExplicitFocus(t *testing.T) {
	for _, mode := range []TabsActivationMode{TabsAutomatic, TabsManual} {
		t.Run(string(mode), func(t *testing.T) {
			ui, root := tabsFixture(t, &TabsOptions{Value: "a", ActivationMode: mode})
			ui.FocusWidget("tab-a")
			b := accessibleNode(t, ui, "tab-b")
			if ui.tabStop(ui.byID["tab-b"]) {
				t.Fatal("unselected tab entered sequential order")
			}
			if b.Actions&AccessibilityFocus == 0 || !ui.PerformAccessibilityAction(b.ID, AccessibilityFocus) {
				t.Fatal("explicit focus rejected the unselected tab")
			}
			want := "b"
			if mode == TabsManual {
				want = "a"
			}
			if ui.Focused() != "tab-b" || root.Tabs.Value != want || !ui.tabStop(ui.byID["tab-b"]) || ui.tabStop(ui.byID["tab-a"]) {
				t.Fatalf("focus/selection/roving state: focus=%s value=%s", ui.Focused(), root.Tabs.Value)
			}
			ui.KeyDown(KeySpace, false)
			if root.Tabs.Value != "b" || !accessibleNode(t, ui, "tab-b").Focused {
				t.Fatal("Space did not activate explicitly focused tab")
			}
		})
	}
}

func TestAccessibilityTabsFocusRejectsUnavailableAndStale(t *testing.T) {
	for _, state := range []string{"disabled", "hidden", "inert", "removed", "replaced"} {
		t.Run(state, func(t *testing.T) {
			ui, _ := tabsFixture(t, nil)
			ui.FocusWidget("tab-a")
			b := accessibleNode(t, ui, "tab-b")
			switch state {
			case "disabled":
				ui.byID["tab-b"].Disabled = true
			case "hidden":
				ui.byID["tab-b"].Hidden = true
			case "inert":
				ui.byID["list"].Inert = true
			case "removed", "replaced":
				if err := ui.Remove("tab-b"); err != nil {
					t.Fatal(err)
				}
				if state == "replaced" {
					addWidget(t, ui, &Widget{ID: "tab-b", Kind: TabKind, Parent: "list", Choice: "b"})
				}
			}
			if ui.PerformAccessibilityAction(b.ID, AccessibilityFocus) || ui.Focused() != "tab-a" {
				t.Fatal("unavailable or stale tab accepted focus")
			}
		})
	}
}

func TestAccessibilityTabsFocusPreservesCallbackRedirect(t *testing.T) {
	ui, root := tabsFixture(t, nil)
	ui.FocusWidget("tab-a")
	b := accessibleNode(t, ui, "tab-b")
	ui.byID["tab-b"].OnEvent = func(e Event) {
		if e.Type == Focus {
			ui.FocusWidget("after")
		}
	}
	if ui.PerformAccessibilityAction(b.ID, AccessibilityFocus) || ui.Focused() != "after" || root.Tabs.Value != "a" {
		t.Fatal("explicit focus overwrote callback redirect")
	}
}

func TestAccessibilityLegacyTabExplicitFocus(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "a", Kind: TabKind, Group: "tabs", Choice: "a", Checked: true})
	addWidget(t, ui, &Widget{ID: "b", Kind: TabKind, Group: "tabs", Choice: "b"})
	b := accessibleNode(t, ui, "b")
	if !ui.PerformAccessibilityAction(b.ID, AccessibilityFocus) || ui.Focused() != "b" || !ui.byID["a"].Checked {
		t.Fatal("legacy focus changed selection or rejected tab")
	}
	ui.KeyDown(KeySpace, false)
	if !ui.byID["b"].Checked {
		t.Fatal("legacy activation missed focused tab")
	}
}

func TestAccessibilityTabsFocusRespectsModalScope(t *testing.T) {
	ui, _ := tabsFixture(t, nil)
	b := accessibleNode(t, ui, "tab-b")
	addWidget(t, ui, &Widget{ID: "dialog", Kind: DialogKind, HideClose: true, Bounds: Rect{W: 200, H: 100}})
	addWidget(t, ui, &Widget{ID: "inside", Parent: "dialog", Kind: ButtonKind})
	if err := ui.OpenOverlay("dialog"); err != nil {
		t.Fatal(err)
	}
	focused := ui.Focused()
	if ui.FocusWidget("tab-b") || ui.PerformAccessibilityAction(b.ID, AccessibilityFocus) || ui.Focused() != focused {
		t.Fatal("explicit tab focus escaped modal scope")
	}
}
