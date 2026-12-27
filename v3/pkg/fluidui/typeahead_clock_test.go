package fluidui

import (
	"testing"
	"time"
)

// A prefix typed letter by letter stays one prefix while the injected clock
// stands still, however long the machine takes between letters, and a clock
// moved past a second starts a new search.
func TestTypeaheadClockKeepsAPrefixTogether(t *testing.T) {
	ui, w := typeaheadFixture(t)
	now := time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)
	ui.SetTypeaheadClock(func() time.Time { return now })
	for _, char := range []string{"n", "e", "w", " ", "z"} {
		ui.TextInput(char)
	}
	if w.Choice != "new-zealand" {
		t.Fatalf("a frozen clock split the prefix: choice=%s, want new-zealand", w.Choice)
	}

	now = now.Add(1100 * time.Millisecond)
	ui.TextInput("g")
	if w.Choice != "green" {
		t.Fatalf("a clock past a second should start a new search: choice=%s, want green", w.Choice)
	}
	now = now.Add(999 * time.Millisecond)
	ui.TextInput("r") // "gr" still matches Green: within the second
	if w.Choice != "green" {
		t.Fatalf("within a second the prefix should extend: choice=%s", w.Choice)
	}
	now = now.Add(time.Second)
	ui.TextInput("b")
	if w.Choice != "black" { // a fresh "b" cycles on from Green to the next b: Black
		t.Fatalf("after a second, b starts again: choice=%s, want black", w.Choice)
	}
}

// The open menu reads the same injected clock.
func TestTypeaheadClockDrivesOpenMenus(t *testing.T) {
	ui, _ := typeaheadFixture(t)
	wall := time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)
	ui.SetTypeaheadClock(func() time.Time { return wall })
	ui.KeyDown(KeySpace, false)
	if ui.selectMenu == nil {
		t.Fatal("Space did not open the select")
	}
	ui.TextInput("n")
	ui.TextInput("e")
	ui.TextInput("w")
	ui.TextInput(" ")
	ui.TextInput("z")
	if ui.selectMenu == nil || ui.selectMenu.active != 6 {
		t.Fatalf("open menu should rest on New Zealand (6) with a frozen clock: %+v", ui.selectMenu)
	}
	wall = wall.Add(1500 * time.Millisecond)
	ui.TextInput("g")
	if ui.selectMenu == nil || ui.selectMenu.active != 4 {
		t.Fatalf("a clock past a second should start a new search on Green (4)")
	}
}
