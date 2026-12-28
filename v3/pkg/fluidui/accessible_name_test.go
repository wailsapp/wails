package fluidui

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func accessibilityNode(t *testing.T, view *UI, id string) AccessibilityNode {
	t.Helper()
	for _, n := range view.AccessibilityTree() {
		if n.WidgetID == id {
			return n
		}
	}
	t.Fatalf("no accessibility node for %q", id)
	return AccessibilityNode{}
}

// A split button: a button and a dropdown menu in a group. The menu's half shows only
// an icon, so AccessibleName names it; it opens a menu, which its node says.
func TestSplitButtonAccessibility(t *testing.T) {
	view := mountTree(t, idNewButtonGroup("split", ButtonGroupOptions{},
		idButton("save", "Save").OnClick(func() {}),
		idNewDropdownMenu("save-more", "", DropdownMenuProps{Options: []SelectOption{{Value: "as", Label: "Save As…"}}}).
			Icon("chevron-down").AccessibleName("More ways to save"),
	))
	view.Flush()
	more := accessibilityNode(t, view, "save-more")
	if more.Name != "More ways to save" || more.Popup != AccessibilityMenu || more.Role != AccessibilityButton {
		t.Fatalf("menu half: %+v", more)
	}
	if save := accessibilityNode(t, view, "save"); save.Name != "Save" || save.Popup != "" {
		t.Fatalf("button half: %+v", save)
	}
}

// AccessibleName names an icon-only button, keeps the rest of its accessibility
// options, and copies them, so a shared options value is not changed.
func TestAccessibleNameKeepsAndCopiesOptions(t *testing.T) {
	shared := &AccessibilityOptions{Description: "Closes the panel"}
	b := idButton("close", "")
	b.Widget.Accessibility = shared
	view := mountTree(t, b.AccessibleName("Close"), idField("name", idInput("name-input")).Label("Name").AccessibleName("Your name"))
	view.Flush()
	if n := accessibilityNode(t, view, "close"); n.Name != "Close" || n.Description != "Closes the panel" {
		t.Fatalf("close: %+v", n)
	}
	if shared.Label != nil {
		t.Fatal("the shared options were changed")
	}
	if n := accessibilityNode(t, view, "name"); n.Name != "Your name" {
		t.Fatalf("a field built later lost its name: %+v", n)
	}
}

// BindOptions keeps what BindItems cannot: icons, kinds, checks. A select whose choice
// has gone takes the first entry it can choose; entries that fail validation are refused.
func TestBindOptionsKeepsRichEntries(t *testing.T) {
	menu := NewProperty([]SelectOption{
		{Kind: MenuLabel, Label: "Fix with"},
		{Value: "a", Label: "Alpha", Kind: MenuRadio, Group: "agent", Checked: true, Icons: IconSlots{Leading: lucide.Asterisk}},
	})
	choices := NewProperty([]SelectOption{{Value: "x", Label: "X"}, {Value: "y", Label: "Y"}})
	view := mountTree(t,
		idNewDropdownMenu("agents", "", DropdownMenuProps{}).BindOptions(menu),
		idSelect("pick").BindOptions(choices),
	)
	view.Flush()
	got := widget(t, view, "agents").Options
	if len(got) != 2 || got[1].Icons.Leading != lucide.Asterisk || !got[1].Checked || got[0].Kind != MenuLabel {
		t.Fatalf("dropdown entries: %+v", got)
	}
	if c := widget(t, view, "pick").Choice; c != "x" {
		t.Fatalf("select chose %q", c)
	}
	choices.Set([]SelectOption{{Kind: MenuLabel, Label: "Letters"}, {Value: "y", Label: "Y", Disabled: true}, {Value: "z", Label: "Z"}})
	view.Flush()
	if c := widget(t, view, "pick").Choice; c != "z" {
		t.Fatalf("with its choice gone the select chose %q, want the first it can choose", c)
	}
	menu.Set([]SelectOption{{Value: "bad", Kind: "bogus"}})
	view.Flush()
	if got := widget(t, view, "agents").Options; len(got) != 2 {
		t.Fatalf("invalid entries replaced the menu: %+v", got)
	}
}

// An open menu stays open when its new entries are refused, and closes with the
// entries it showed when they are taken.
func TestBindOptionsClosesAnOpenMenuOnlyForEntriesItTakes(t *testing.T) {
	menu := NewProperty([]SelectOption{
		{Value: "open", Label: "Open"},
		{Value: "recent", Label: "Recent", Children: []SelectOption{{Value: "a", Label: "a.txt"}, {Value: "b", Label: "b.txt"}}},
	})
	view := mountTree(t, idNewDropdownMenu("file", "File", DropdownMenuProps{}).BindOptions(menu))
	view.Flush()
	if err := view.OpenMenu("file"); err != nil {
		t.Fatal(err)
	}
	menu.Set([]SelectOption{{Value: "bad", Kind: "bogus"}})
	view.Flush()
	if !view.SelectOpen("file") || len(widget(t, view, "file").Options) != 2 {
		t.Fatal("refused entries closed the menu or replaced its entries")
	}
	menu.Set([]SelectOption{{Value: "new", Label: "New"}})
	view.Flush()
	if view.SelectOpen("file") {
		t.Fatal("the menu stayed open with entries it never showed")
	}
	if got := widget(t, view, "file").Options; len(got) != 1 || got[0].Value != "new" {
		t.Fatalf("entries: %+v", got)
	}
}
