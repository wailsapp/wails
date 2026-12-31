package fluidui

import (
	"testing"
	"time"
)

// An Item given OnClick or Do is used as a button is: by pointer, keyboard and
// screen reader. A plain Item stays text.
func TestPressableItem(t *testing.T) {
	builders := map[string]func(click func()) Element{
		"OnClick": func(click func()) Element { return Item("Backups").ID("item").OnClick(click) },
		"Do": func(click func()) Element {
			return Item("Backups").ID("item").Do(func() error { click(); return nil })
		},
		"OnEvent": func(click func()) Element {
			return Element{Widget: &Widget{ID: "item", Kind: ItemKind, Text: "Backups", OnEvent: elementAction(Click, click)}}
		},
	}
	// used checks that how clicked once. An action queued behind the click has
	// run only when the click's own has, so nothing is still on its way.
	used := func(t *testing.T, ui *UI, clicks chan struct{}, how string, want int) {
		t.Helper()
		settled := make(chan struct{})
		ui.Enqueue(Action{Run: func() error { close(settled); return nil }})
		select {
		case <-settled:
		case <-time.After(5 * time.Second):
			t.Fatalf("%s: the action queue did not settle", how)
		}
		if got := len(clicks); got != want {
			t.Fatalf("%s clicked %d times, want %d", how, got, want)
		}
	}
	focus := func(t *testing.T, ui *UI) {
		t.Helper()
		ui.KeyDown(KeyTab, false)
		if ui.Focused() != "item" {
			t.Fatalf("Tab focused %q", ui.Focused())
		}
	}
	press := func(ui *UI) {
		ui.PointerDown(20, 20)
		ui.PointerUp(20, 20)
	}
	ways := map[string]struct {
		use  func(t *testing.T, ui *UI)
		want int
	}{
		"press": {func(t *testing.T, ui *UI) {
			ui.PointerMove(20, 20)
			if got := ui.Cursor(); got != CursorPointer {
				t.Fatalf("cursor %v", got)
			}
			press(ui)
		}, 1},
		"Enter": {func(t *testing.T, ui *UI) { focus(t, ui); ui.KeyDown(KeyEnter, false) }, 1},
		"Space": {func(t *testing.T, ui *UI) { focus(t, ui); ui.KeyDown(KeySpace, false) }, 1},
		"screen reader": {func(t *testing.T, ui *UI) {
			n := accessibleNode(t, ui, "item")
			if n.Role != AccessibilityButton || n.Actions&(AccessibilityActivate|AccessibilityFocus) != AccessibilityActivate|AccessibilityFocus {
				t.Fatalf("role %q, actions %v", n.Role, n.Actions)
			}
			if !ui.PerformAccessibilityAction(n.ID, AccessibilityActivate) {
				t.Fatal("activation refused")
			}
		}, 1},
		"press while disabled": {func(t *testing.T, ui *UI) {
			ui.byID["item"].Disabled = true
			press(ui)
		}, 0},
	}
	for name, build := range builders {
		for how, way := range ways {
			t.Run(name+"/"+how, func(t *testing.T) {
				// Its own window and channel, so no other click can stand in.
				clicks := make(chan struct{}, 8)
				ui := NewUI()
				if err := ui.AddTree(build(func() { clicks <- struct{}{} })); err != nil {
					t.Fatal(err)
				}
				ui.byID["item"].Bounds = Rect{0, 0, 200, 60}
				way.use(t, ui)
				used(t, ui, clicks, how, way.want)
			})
		}
	}
}

func TestPlainItemIsNotPressable(t *testing.T) {
	ui := NewUI()
	if err := ui.AddTree(Item("Backups").ID("item")); err != nil {
		t.Fatal(err)
	}
	ui.byID["item"].Bounds = Rect{0, 0, 200, 60}
	ui.PointerMove(20, 20)
	if got := ui.Cursor(); got != CursorDefault {
		t.Fatalf("cursor %v", got)
	}
	ui.KeyDown(KeyTab, false)
	if ui.Focused() != "" {
		t.Fatalf("Tab focused %q", ui.Focused())
	}
	if n := accessibleNode(t, ui, "item"); n.Role != AccessibilityText || n.Actions != 0 {
		t.Fatalf("role %q, actions %v", n.Role, n.Actions)
	}
}
