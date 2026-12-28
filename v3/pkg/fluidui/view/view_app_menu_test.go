package view

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// An app menu's item, picked from its menu's submenu, fires change with Menu/Item.
func TestAnAppMenuPicksAnItem(t *testing.T) {
	picked := fluidui.NewProperty("")
	b := NewBindings()
	Bind(b, "t.picked", picked)
	h := mountNodes(t, b, `{"id": "m", "type": "app-menu", "props": {"items": ["File: New, Quit"], "showOnMac": true}, "events": {"change": "t.fire"}}`)
	id := viewdoc.WidgetID("m")
	h.press(id)
	if !h.native.UI.SelectOpen(id) {
		t.Fatal("the menu did not open")
	}
	for _, key := range []fluidui.Key{fluidui.KeyRight, fluidui.KeyEnter} {
		h.native.UI.KeyDown(key, false)
	}
	h.expectFired("t.fire")
}
