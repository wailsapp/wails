//go:build darwin
// +build darwin

package darwin

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v2/pkg/menu"
)

func TestReleaseMenuItemIDForgetsOnlyThatItem(t *testing.T) {
	first := &MenuItem{wailsMenuItem: &menu.MenuItem{Label: "first"}}
	second := &MenuItem{wailsMenuItem: &menu.MenuItem{Label: "second"}}
	firstID := createMenuItemID(first)
	secondID := createMenuItemID(second)
	defer releaseMenuItemID(secondID)

	releaseMenuItemID(firstID)

	if got := getMenuItemForID(firstID); got != nil {
		t.Errorf("released ID %d still maps to %q", firstID, got.wailsMenuItem.Label)
	}
	if got := getMenuItemForID(secondID); got != second {
		t.Errorf("ID %d no longer maps to its item after another ID was released", secondID)
	}
}

// A click queued before its item was freed must still run the item's callback;
// a click after that must not.
func TestMenuItemClickBeforeFreeIsHandled(t *testing.T) {
	clicks := make(chan struct{}, 2)
	item := &MenuItem{wailsMenuItem: &menu.MenuItem{
		Label: "item",
		Type:  menu.TextType,
		Click: func(*menu.CallbackData) { clicks <- struct{}{} },
	}}
	id := createMenuItemID(item)
	f := &Frontend{}

	if err := f.processMenuItemEvent(menuItemEvent{menuItemID: id}); err != nil {
		t.Fatalf("click before free: %v", err)
	}
	if err := f.processMenuItemEvent(menuItemEvent{menuItemID: id, freed: true}); err != nil {
		t.Fatalf("free: %v", err)
	}
	if err := f.processMenuItemEvent(menuItemEvent{menuItemID: id}); err == nil {
		t.Error("click after free: want an unknown ID error, got none")
	}

	select {
	case <-clicks:
	case <-time.After(5 * time.Second):
		t.Fatal("the click made before the item was freed did not run its callback")
	}
	select {
	case <-clicks:
		t.Error("the click made after the item was freed ran its callback")
	case <-time.After(200 * time.Millisecond):
	}
}
