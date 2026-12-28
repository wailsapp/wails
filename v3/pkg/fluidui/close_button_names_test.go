package fluidui

import "testing"

// A button that shows only a symbol is read by what it does, not by the symbol.
func TestNotificationDismissButtonIsNamed(t *testing.T) {
	view := mountTree(t, idNewNotification("note", NotificationProps{Title: "Saved"}))
	view.Flush()
	if n := accessibilityNode(t, view, "note::dismiss"); n.Name != "Dismiss notification" {
		t.Fatalf("dismiss button is read as %q", n.Name)
	}
}

func TestDockTabCloseAndNewTabButtonsAreNamed(t *testing.T) {
	w, err := NewWorkspace([]DockPanel{{ID: "a", Title: "Notes", Content: idNewText("a-body", "a", TextProps{})}}, TabGroup("g", "a", "a"))
	if err != nil {
		t.Fatal(err)
	}
	w.SetTabClose(true)
	ui := NewUI()
	if err := w.Mount(ui, WorkspaceProps{ID: "ws", OnNewTab: func(string) {}}); err != nil {
		t.Fatal(err)
	}
	layout := func() {
		t.Helper()
		if err := ui.Layout(Rect{W: 1200, H: 800}); err != nil {
			t.Fatal(err)
		}
	}
	layout()
	if n := accessibilityNode(t, ui, w.GroupID("g")+"::add"); n.Name != "New tab" {
		t.Fatalf("new tab button is read as %q", n.Name)
	}
	close := w.TabID("a") + "::tabx"
	if n := accessibilityNode(t, ui, close); n.Name != "Close Notes" {
		t.Fatalf("close button is read as %q", n.Name)
	}
	if err := w.SetTitle("a", "Draft"); err != nil {
		t.Fatal(err)
	}
	layout()
	if n := accessibilityNode(t, ui, close); n.Name != "Close Draft" {
		t.Fatalf("after renaming the tab, its close button is read as %q", n.Name)
	}
}
