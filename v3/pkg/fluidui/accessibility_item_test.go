package fluidui

import (
	"testing"
	"time"
)

// An Item given OnClick or Do is used as a button is: by pointer, keyboard and
// screen reader. A plain Item stays text.
func TestPressableItem(t *testing.T) {
	clicks := make(chan struct{}, 8) // Do runs its action on another goroutine
	click := func() { clicks <- struct{}{} }
	for name, element := range map[string]Element{
		"OnClick": Item("Backups").ID("item").OnClick(click),
		"Do":      Item("Backups").ID("item").Do(func() error { click(); return nil }),
		"OnEvent": {Widget: &Widget{ID: "item", Kind: ItemKind, Text: "Backups", OnEvent: elementAction(Click, click)}},
	} {
		t.Run(name, func(t *testing.T) {
			ui := NewUI()
			if err := ui.AddTree(element); err != nil {
				t.Fatal(err)
			}
			ui.byID["item"].Bounds = Rect{0, 0, 200, 60}
			used := func(how string) {
				t.Helper()
				select {
				case <-clicks:
				case <-time.After(5 * time.Second):
					t.Fatalf("%s did not click", how)
				}
			}

			ui.PointerMove(20, 20)
			if got := ui.Cursor(); got != CursorPointer {
				t.Fatalf("cursor %v", got)
			}
			ui.PointerDown(20, 20)
			ui.PointerUp(20, 20)
			used("a press")

			ui.Blur()
			ui.KeyDown(KeyTab, false)
			if ui.Focused() != "item" {
				t.Fatalf("Tab focused %q", ui.Focused())
			}
			ui.KeyDown(KeyEnter, false)
			used("Enter")
			ui.KeyDown(KeySpace, false)
			used("Space")

			n := accessibleNode(t, ui, "item")
			if n.Role != AccessibilityButton || n.Actions&(AccessibilityActivate|AccessibilityFocus) != AccessibilityActivate|AccessibilityFocus {
				t.Fatalf("role %q, actions %v", n.Role, n.Actions)
			}
			if !ui.PerformAccessibilityAction(n.ID, AccessibilityActivate) {
				t.Fatal("activation refused")
			}
			used("activation")

			ui.byID["item"].Disabled = true
			ui.PointerDown(20, 20)
			ui.PointerUp(20, 20)
			time.Sleep(50 * time.Millisecond)
			if len(clicks) != 0 {
				t.Fatal("a disabled item was clicked")
			}
		})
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
