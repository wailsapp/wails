package fluidui

import "testing"

func TestTabsRemovalDuringCallbacksDoesNotNotifyReplacement(t *testing.T) {
	for _, event := range []EventType{Change, Focus, CompositionChange} {
		t.Run(string(event), func(t *testing.T) {
			ui, root := tabsFixture(t, nil)
			var changes []Event
			ui.OnEvent = func(e Event) {
				if e.Type == Change && e.ID == "tabs" {
					changes = append(changes, e)
				}
			}
			replace := func(e Event) {
				if e.Type != event {
					return
				}
				if err := ui.Remove("tabs"); err != nil {
					t.Fatal(err)
				}
				if err := ui.AddTree(idNewTabs("tabs", TabsProps{Items: []TabItem{{Value: "new", Text: "Replacement"}}})); err != nil {
					t.Fatal(err)
				}
			}
			switch event {
			case Change:
				root.OnEvent = replace
				if err := ui.SetTabsValue("tabs", "b"); err != nil {
					t.Fatal(err)
				}
			case Focus:
				ui.byID["tab-b"].OnEvent = replace
				ui.setFocus(ui.byID["tab-a"], true)
				ui.KeyDown(KeyRight, false)
			case CompositionChange:
				ui.Focus("input-a")
				session := ui.BeginTextInput()
				session.Update(TextComposition{Text: "日本", SelectionStart: 2, SelectionEnd: 2})
				ui.byID["input-a"].OnEvent = replace
				if err := ui.SetTabsValue("tabs", "b"); err != nil {
					t.Fatal(err)
				}
			}
			value, _ := ui.TabsValue("tabs")
			if value != "new" || len(changes) != 0 || ui.byID["tabs"] == root {
				t.Fatalf("old tabs touched replacement: value=%s changes=%v", value, changes)
			}
			if ui.Focused() != "" && ui.byID[ui.Focused()] == nil {
				t.Fatalf("removed tree restored stale focus: %q", ui.Focused())
			}
		})
	}
}

func TestTabsPopupCallbackCanRemoveAnotherPopup(t *testing.T) {
	ui, _ := tabsFixture(t, nil)
	for _, id := range []string{"first", "second"} {
		addWidget(t, ui, &Widget{ID: id, Kind: PopoverKind, Parent: "panel-a", Bounds: Rect{W: 160, H: 100}})
		addWidget(t, ui, &Widget{ID: id + "-input", Kind: InputKind, Parent: id, Bounds: Rect{W: 100, H: 36}})
		if err := ui.OpenOverlay(id); err != nil {
			t.Fatal(err)
		}
	}
	ui.byID["second"].OnEvent = func(e Event) {
		if e.Type == OpenChange && e.Value == false {
			if err := ui.Remove("first"); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := ui.SetTabsValue("tabs", "b"); err != nil {
		t.Fatal(err)
	}
	if len(ui.overlays) != 0 || ui.Focused() != "tab-b" {
		t.Fatalf("popup cleanup left stale state: %v %q", ui.overlays, ui.Focused())
	}
}

func TestTabsSwitchEndsCompositionAndRetainsCommittedDraft(t *testing.T) {
	ui, _ := tabsFixture(t, nil)
	if err := ui.Focus("input-a"); err != nil {
		t.Fatal(err)
	}
	session := ui.BeginTextInput()
	if !session.Update(TextComposition{Text: "日本", SelectionStart: 2, SelectionEnd: 2}) {
		t.Fatal("fixture did not compose")
	}
	var ended bool
	ui.byID["input-a"].OnEvent = func(e Event) {
		if e.Type == CompositionChange && e.Value == (TextComposition{}) {
			ended = true
		}
	}
	if err := ui.SetTabsValue("tabs", "b"); err != nil {
		t.Fatal(err)
	}
	if !ended || session.Valid() || session.Commit(TextInputCommit{Text: "stale"}) || ui.byID["input-a"].Text != "a" || ui.Focused() != "tab-b" {
		t.Fatal("tab switch retained a composition session or changed the committed draft")
	}
	if err := ui.SetTabsValue("tabs", "a"); err != nil {
		t.Fatal(err)
	}
	if !ui.available(ui.byID["input-a"]) || ui.byID["input-a"].Text != "a" {
		t.Fatal("reactivation did not retain the original editor")
	}
}

func TestTabsExplicitSelectionAndControlClick(t *testing.T) {
	ui, _ := tabsFixture(t, nil)
	ui.Focus("input-a")
	if err := ui.SetTabsValue("tabs", "disabled"); err != nil {
		t.Fatal(err)
	}
	if value, _ := ui.TabsValue("tabs"); value != "disabled" || ui.Focused() != "tab-a" {
		t.Fatalf("focus restoration replaced explicit selection: %q %q", value, ui.Focused())
	}
	b, _ := ui.Bounds("tab-b")
	ui.PointerDownWithModifiers(b.X+10, b.Y+10, Modifiers{Control: true})
	ui.PointerUp(b.X+10, b.Y+10)
	if value, _ := ui.TabsValue("tabs"); value != "disabled" || ui.Focused() != "tab-a" {
		t.Fatal("Control-click activated a tab")
	}
}

func TestTabsPointerKeepsCallbackSelection(t *testing.T) {
	for _, mode := range []TabsActivationMode{TabsAutomatic, TabsManual} {
		t.Run(string(mode), func(t *testing.T) {
			ui, root := tabsFixture(t, &TabsOptions{Value: "a", ActivationMode: mode})
			var redirected int
			root.OnEvent = func(e Event) {
				if e.Type == Change && e.Value == "b" {
					redirected++
					if err := ui.SetTabsValue("tabs", "a"); err != nil {
						t.Fatal(err)
					}
				}
			}
			clickElement(t, ui, "tab-b")
			if root.Tabs.Value != "a" || redirected != 1 {
				t.Fatalf("release reapplied a redirected selection: %q redirects=%d", root.Tabs.Value, redirected)
			}
		})
	}
}
