package fluidui

import "testing"

// TestMenuDetailWidensAndDescribes: a menu row's Detail widens its menu, up
// to menuDetailMaxWidth, and is what a screen reader hears after the label
// when the row has no shortcut.
func TestMenuDetailWidensAndDescribes(t *testing.T) {
	ui := &UI{}
	plain := []SelectOption{{Value: "a", Label: "On hand"}}
	detailed := []SelectOption{{Value: "a", Label: "On hand", Detail: "sum(movements.qty where direction = 'In') - sum(movements.qty where direction = 'Out')"}}
	narrow, wide := ui.menuNaturalWidth(plain, 14), ui.menuNaturalWidth(detailed, 14)
	if wide <= narrow || wide > narrow+menuDetailMaxWidth+menuDetailGap+1 {
		t.Errorf("widths %v plain, %v with detail", narrow, wide)
	}
	if got := menuOptionDescription(detailed[0]); got != detailed[0].Detail {
		t.Errorf("description %q", got)
	}
	if got := menuOptionDescription(SelectOption{Shortcut: "⌘K", Detail: "x"}); got != "⌘K" {
		t.Errorf("a detail gives way to the shortcut: %q", got)
	}
}
