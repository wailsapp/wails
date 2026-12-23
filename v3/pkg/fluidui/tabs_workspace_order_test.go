package fluidui

import (
	"testing"
	"time"
)

func TestWorkspaceTabKeysFollowDocumentOrderAcrossSelectionAndReorder(t *testing.T) {
	for _, direction := range []Direction{LeftToRight, RightToLeft} {
		t.Run(string(direction), func(t *testing.T) {
			workspace, err := NewDockWorkspace([]DockPanel{{ID: "a"}, {ID: "b"}, {ID: "c"}}, DockLayout{
				Version: 1, Root: &DockNode{ID: "documents", Tabs: []string{"a", "b", "c"}, Active: "b"},
			})
			if err != nil {
				t.Fatal(err)
			}
			ui := NewUI()
			if err := workspace.Mount(ui, DockMountOptions{ID: "workspace", Chrome: &DockChrome{TabOverlap: 12}}); err != nil {
				t.Fatal(err)
			}
			workspace.view.root.Direction = direction
			workspace.AnimationDuration = 180 * time.Millisecond
			if err := ui.Layout(Rect{W: 700, H: 300}); err != nil {
				t.Fatal(err)
			}
			if err := ui.Focus(workspace.PanelTabID("b")); err != nil {
				t.Fatal(err)
			}
			forward, backward := KeyRight, KeyLeft
			if direction == RightToLeft {
				forward, backward = KeyLeft, KeyRight
			}
			press := func(key Key, want string) {
				t.Helper()
				if err := ui.KeyDownWithModifiers(key, Modifiers{}); err != nil {
					t.Fatal(err)
				}
				if ui.Focused() != workspace.PanelTabID(want) || workspace.Layout().Root.Active != want {
					t.Fatalf("key %v: focus %q, active %q; want %q", key, ui.Focused(), workspace.Layout().Root.Active, want)
				}
			}
			press(forward, "c")
			press(forward, "a")
			press(backward, "c")
			press(KeyHome, "a")
			press(KeyEnd, "c")

			// Reordering retains registration order and begins an animation from
			// the old positions. Neither may dictate the next keyboard target.
			if err := workspace.Dock("c", DockTarget{Node: "documents", Edge: DockCenter, Index: 0}); err != nil {
				t.Fatal(err)
			}
			if workspace.view.motion == nil {
				t.Fatal("fixture did not start a reorder transition")
			}
			press(forward, "a")
			press(forward, "b")
			press(KeyHome, "c")
			press(KeyEnd, "b")
		})
	}
}
