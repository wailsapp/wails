package fluidui

import "testing"

func TestTypedTabsManualOrientationAndRTL(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		ui := NewUI()
		orientation, next := TabsHorizontal, KeyLeft
		if vertical {
			orientation, next = TabsVertical, KeyDown
		}
		var values []string
		tabs := idNewTabs("tabs", TabsProps{Orientation: orientation, ActivationMode: TabsManual,
			Items:    []TabItem{{Value: "a", Text: "First"}, {Value: "disabled", Text: "Disabled", Disabled: true}, {Value: "b", Text: "Last"}},
			OnChange: func(value string) { values = append(values, value) },
		})
		if err := ui.AddTree(idNewDirection("rtl", RightToLeft, tabs).WithBounds(Rect{W: 500, H: 300})); err != nil {
			t.Fatal(err)
		}
		if err := ui.Focus("tabs::tab:a"); err != nil {
			t.Fatal(err)
		}
		ui.KeyDown(next, false)
		if value, _ := ui.TabsValue("tabs"); value != "a" || ui.Focused() != "tabs::tab:b" || len(values) != 0 {
			t.Fatalf("manual navigation changed selection or failed to skip disabled: %q %q %v", value, ui.Focused(), values)
		}
		ui.KeyDown(KeyEnter, false)
		if value, _ := ui.TabsValue("tabs"); value != "b" || len(values) != 1 || values[0] != "b" {
			t.Fatalf("activation: %q %v", value, values)
		}
	}
}

func TestTypedTabsValidationDoesNotMutateOptions(t *testing.T) {
	ui := NewUI()
	tabs := idNewTabs("tabs", TabsProps{Items: []TabItem{{Value: "a", Text: "A"}}})
	original := *tabs.Widget.Tabs
	if err := ui.AddTree(tabs, idButton("tabs", "Duplicate")); err == nil {
		t.Fatal("duplicate accepted")
	}
	if *tabs.Widget.Tabs != original || len(ui.widgets) != 0 {
		t.Fatal("failed registration mutated live tabs")
	}
}
