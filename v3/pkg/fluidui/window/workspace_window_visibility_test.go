package window

import (
	"reflect"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestWorkspaceWindowCloseHidesAndRestoresSameContent(t *testing.T) {
	// Show needs an application record, but no native event loop is started.
	application.New(application.Options{})
	m := NewWorkspaceWindows(nil, WorkspaceWindowOptions{})
	main := managerTestWindow(t, "main", nil, fluidui.DockLayout{Version: 1})
	child := managerTestSource(t, "child", nil)
	m.main = main
	m.bind(main)
	m.bind(child)
	if err := m.SetMode(child.view, WindowCompact); err != nil {
		t.Fatal(err)
	}
	before := child.workspace.Layout()
	editor, _ := child.view.UI.Lookup("editor")
	if err := child.workspace.WindowActions.Close(); err != nil {
		t.Fatal(err)
	}
	if child.hiddenAt == 0 || child.allowClose.Load() || m.available(child) || len(workspaceWindowPanels(main.workspace.Layout())) != 0 {
		t.Fatal("close destroyed or docked the detached window")
	}
	if err := m.Hide(main.view); err == nil {
		t.Fatal("hid the recovery window")
	}
	hidden := main.workspace.WindowActions.HiddenWindows()
	if len(hidden) != 1 || hidden[0].Title != "document" {
		t.Fatalf("hidden window missing from recovery menu: %+v", hidden)
	}
	if err := hidden[0].Show(); err != nil {
		t.Fatal(err)
	}
	restored, _ := child.view.UI.Lookup("editor")
	if !m.available(child) || len(m.hiddenWindows()) != 0 || restored != editor || restored.Text != "unsaved text" || !reflect.DeepEqual(before, child.workspace.Layout()) || child.workspace.WindowMode() != WindowCompact {
		t.Fatal("restore changed ownership, content, layout, or presentation")
	}
	// Repeated recovery from a menu snapshot is harmless; disposed views fail.
	if err := hidden[0].Show(); err != nil {
		t.Fatal(err)
	}
	child.view.Close()
	if err := hidden[0].Show(); err == nil {
		t.Fatal("stale recovery revived a disposed view")
	}
}

func TestWorkspaceWindowHideCancelsDragAndRejectsHiddenTargets(t *testing.T) {
	m := NewWorkspaceWindows(nil, WorkspaceWindowOptions{})
	main := managerTestWindow(t, "main", nil, fluidui.DockLayout{Version: 1})
	source := managerTestSource(t, "source", func(*fluidui.UI) (fluidui.DockContent, error) {
		return fluidui.DockContent{Element: fluidui.Input().ID("editor")}, nil
	})
	target := managerTestWindow(t, "target", nil, fluidui.DockLayout{Version: 1})
	m.main = main
	m.bind(main)
	m.bind(source)
	m.bind(target)
	token := managerPrepare(t, source)
	if !target.view.DragDrop.Over(token, 400, 300) {
		t.Fatal("missing initial preview")
	}
	if err := m.Hide(target.view); err != nil {
		t.Fatal(err)
	}
	if target.view.DragDrop.Over(token, 400, 300) || target.view.DragDrop.Drop(token, 400, 300) || managerPreviewVisible(target) {
		t.Fatal("hidden target accepted a drop or retained a preview")
	}
	drag := m.drags[token].drag
	if err := m.Hide(source.view); err != nil {
		t.Fatal(err)
	}
	source.view.DragDrop.End(token, false, false)
	if len(m.drags) != 0 || source.view.DragDrop.Prepare(50, 20) != "" {
		t.Fatal("hidden source retained a native drag")
	}
	if err := drag.CommitTo(main.workspace, fluidui.DockTarget{Index: -1}); err == nil {
		t.Fatal("hidden source's cancelled drag transferred content")
	}
	if err := m.DockBack(source.view); err != nil {
		t.Fatal(err)
	}
	if len(workspaceWindowPanels(main.workspace.Layout())) != 1 || !source.allowClose.Load() || len(m.hiddenWindows()) != 1 {
		t.Fatal("explicit return did not retire hidden source")
	}
}

func TestWorkspaceHiddenWindowsAreDistinctAndCloseWithApplication(t *testing.T) {
	m := NewWorkspaceWindows(nil, WorkspaceWindowOptions{})
	main := managerTestWindow(t, "main", nil, fluidui.DockLayout{Version: 1})
	m.main = main
	m.bind(main)
	first := managerTestSource(t, "first", nil)
	second := managerTestSource(t, "second", nil)
	for _, entry := range []*workspaceWindow{first, second} {
		m.bind(entry)
		if err := m.Hide(entry.view); err != nil {
			t.Fatal(err)
		}
	}
	hidden := m.hiddenWindows()
	if len(hidden) != 2 || hidden[0].Title == hidden[1].Title {
		t.Fatal("same-title windows are indistinguishable")
	}
	order := second.hiddenAt
	if err := m.Hide(second.view); err != nil || second.hiddenAt != order {
		t.Fatal("repeated hide reordered the list")
	}
	m.closeAll()
	if !first.allowClose.Load() || !second.allowClose.Load() || !main.allowClose.Load() || len(m.hiddenWindows()) != 0 {
		t.Fatal("application shutdown left recoverable windows alive")
	}
	if err := hidden[0].Show(); err == nil {
		t.Fatal("recovery accepted during application shutdown")
	}
}
