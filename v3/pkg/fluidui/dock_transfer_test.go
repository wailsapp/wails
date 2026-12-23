package fluidui

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

func transferDestination(t *testing.T, id string, populated bool) (*DockWorkspace, *UI) {
	t.Helper()
	var panels []DockPanel
	var root *DockNode
	if populated {
		panels = []DockPanel{{ID: "existing", Content: idInput("existing-input").Value("untouched")}}
		root = &DockNode{ID: "target", Tabs: []string{"existing"}, Active: "existing"}
	}
	w, err := NewDockWorkspace(panels, DockLayout{Version: 1, Root: root})
	if err != nil {
		t.Fatal(err)
	}
	app := NewUI()
	if err := w.Mount(app, DockMountOptions{ID: id}); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 800, H: 600}); err != nil {
		t.Fatal(err)
	}
	return w, app
}

func TestDockNativeTransferUsesFactoriesAndPreservesApplicationState(t *testing.T) {
	source, sourceUI := mountedDockFixture(t)
	destination, destinationUI := transferDestination(t, "other", true)
	initial := sourceUI.byID["editor-text"]
	if err := sourceUI.Focus(initial.ID); err != nil {
		t.Fatal(err)
	}
	sourceUI.TextInput(" changed")
	if err := sourceUI.SetSelection(initial.ID, 2, 6); err != nil {
		t.Fatal(err)
	}
	initial.ScrollX, initial.ScrollY = 7, 9
	removed, factories, mounted := 0, 0, 0
	initial.component = &componentHooks{removed: func(*UI, *Widget) { removed++ }}
	panel := source.panels["editor"]
	panel.Recreate = func(target *UI) (DockContent, error) {
		factories++
		if sourceUI.byID[initial.ID] != initial || removed != 0 {
			t.Fatal("source retired before factory")
		}
		element := idInput(initial.ID)
		return DockContent{Element: element, Mounted: func() error {
			mounted++
			if sourceUI.byID[initial.ID] != initial || removed != 0 {
				t.Fatal("source retired before destination initialised")
			}
			if target.byID[initial.ID] != element.Widget {
				t.Fatal("initialiser ran before destination registration")
			}
			return nil
		}}, nil
	}
	source.panels["editor"] = panel
	var events []DockEvent
	observe := func(e DockEvent) {
		events = append(events, e)
		if source.panels["editor"].ID != "" || destination.panels["editor"].ID == "" || sourceUI.byID[initial.ID] != nil || destinationUI.byID[initial.ID] == nil {
			t.Fatal("callback observed partial ownership")
		}
	}
	source.OnEvent, destination.OnEvent = observe, observe
	if err := source.TransferPanels(destination, []string{"editor", "preview"}, DockTarget{Node: "target", Index: -1}); err != nil {
		t.Fatal(err)
	}
	newEditor := destinationUI.byID[initial.ID]
	if factories != 1 || mounted != 1 || removed != 1 || newEditor == initial || newEditor.Text != initial.Text || newEditor.cursor != initial.cursor || newEditor.selectionAnchor != initial.selectionAnchor || newEditor.ScrollX != 7 || newEditor.ScrollY != 9 {
		t.Fatal("transferred editor lost application state or lifecycle")
	}
	if len(events) != 2 || events[0].Kind != DockTransferred || events[1].Kind != DockTransferred {
		t.Fatalf("transfer events = %+v", events)
	}
	if got := destination.layout.Root.Tabs; !slices.Equal(got, []string{"existing", "editor", "preview"}) {
		t.Fatalf("group order = %v", got)
	}
	if destinationUI.byID["existing-input"].Text != "untouched" {
		t.Fatal("transfer changed existing destination")
	}
	if err := destinationUI.Focus(initial.ID); err != nil {
		t.Fatal(err)
	}
	destinationUI.TextInput(" after")
	if newEditor.Text == initial.Text {
		t.Fatal("recreated editor is not interactive")
	}
}

func TestDockNativeTransferFailureLeavesSourceAndDestinationIntact(t *testing.T) {
	for _, failure := range []string{"unsupported", "factory", "duplicate-widget", "shared-widget", "mounted", "target", "duplicate-panel"} {
		t.Run(failure, func(t *testing.T) {
			source, sourceUI := mountedDockFixture(t)
			destination, destinationUI := transferDestination(t, "other", true)
			beforeSource, beforeDestination := source.Layout(), destination.Layout()
			sourceWidgets, destinationWidgets := len(sourceUI.widgets), len(destinationUI.widgets)
			editor := sourceUI.byID["editor-text"]
			events, disposed := 0, 0
			source.OnEvent = func(DockEvent) { events++ }
			destination.OnEvent = source.OnEvent
			panel := source.panels["editor"]
			panel.Recreate = func(target *UI) (DockContent, error) {
				if failure == "shared-widget" {
					return DockContent{Element: Element{Widget: editor}}, nil
				}
				if failure == "factory" {
					return DockContent{}, errors.New("factory failure")
				}
				id := "new-editor"
				if failure == "duplicate-widget" {
					id = "existing-input"
				}
				element := idNewFlex(id, FlexStyle{})
				element.Widget.component = &componentHooks{removed: func(*UI, *Widget) { disposed++ }}
				return DockContent{Element: element, Mounted: func() error {
					if failure == "mounted" {
						if err := target.AddChildTree(id, idInput("added-in-initializer")); err != nil {
							return err
						}
						return errors.New("initialiser failure")
					}
					return nil
				}}, nil
			}
			if failure == "unsupported" {
				panel.Recreate = nil
			}
			source.panels["editor"] = panel
			target := DockTarget{Node: "target", Index: -1}
			ids := []string{"editor"}
			if failure == "target" {
				target.Node = "missing"
			}
			if failure == "duplicate-panel" {
				ids = []string{"editor", "editor"}
			}
			if err := source.TransferPanels(destination, ids, target); err == nil {
				t.Fatal("invalid transfer succeeded")
			}
			if !reflect.DeepEqual(beforeSource, source.Layout()) || !reflect.DeepEqual(beforeDestination, destination.Layout()) || len(sourceUI.widgets) != sourceWidgets || len(destinationUI.widgets) != destinationWidgets || sourceUI.byID[editor.ID] != editor || events != 0 {
				t.Fatal("failed transfer changed live state")
			}
			if failure == "mounted" && disposed != 1 {
				t.Fatalf("rollback disposal calls = %d", disposed)
			}
			if err := destination.validate(destination.Layout()); err != nil {
				t.Fatal(err)
			}
			if err := destinationUI.Layout(destinationUI.Viewport); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestDockNativeGroupDragAndLocalDropRetainControls(t *testing.T) {
	w, app := mountedDockFixture(t)
	before := app.byID["editor-text"]
	bar := app.worldBounds(app.byID[w.view.groups["documents"].ID+"::list"])
	drag, err := w.BeginNativeDragAt(bar.X+bar.W-48, bar.Y+bar.H/2) // before the menu
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(drag.PanelIDs(), []string{"editor", "preview"}) {
		t.Fatal("title bar did not start a whole-group drag")
	}
	area := app.worldBounds(w.view.groups["terminal"])
	target, _, err := w.PreviewTransfer(drag, area.X+area.W/2, area.Y+area.H/2)
	if err != nil {
		t.Fatal(err)
	}
	if err := drag.CommitTo(w, target); err != nil {
		t.Fatal(err)
	}
	if app.byID[before.ID] != before || dockLocate(&w.layout, "editor").ID != "terminal" || dockLocate(&w.layout, "preview").ID != "terminal" {
		t.Fatal("same-window native group drop recreated or lost content")
	}
}

func TestDockNativeMountedClosedTabsTransferAndReopen(t *testing.T) {
	source, sourceUI := mountedDockFixture(t)
	sourceUI.byID["editor-text"].Text = "preserved closed document"
	destination, destinationUI := transferDestination(t, "other", false)
	panel := source.panels["editor"]
	panel.Recreate = func(*UI) (DockContent, error) {
		return DockContent{Element: idInput("editor-text")}, nil
	}
	source.panels["editor"] = panel
	if err := source.CloseGroup("documents"); err != nil {
		t.Fatal(err)
	}
	if err := source.TransferPanels(destination, []string{"editor", "preview"}, DockTarget{Index: -1}); err != nil {
		t.Fatal(err)
	}
	if destination.layout.Root != nil || len(destination.layout.Hidden) == 0 || destinationUI.Visible("editor-text") || sourceUI.byID["editor-text"] != nil {
		t.Fatal("hidden group transfer changed visibility or duplicated content")
	}
	if err := destination.Reopen("editor"); err != nil {
		t.Fatal(err)
	}
	if !destinationUI.Visible("editor-text") || destinationUI.byID["editor-text"].Text != "preserved closed document" {
		t.Fatal("closed native document did not reopen")
	}
}

func TestDockNativeTransferRejectsStaleFactoryCommit(t *testing.T) {
	source, _ := mountedDockFixture(t)
	destination, app := transferDestination(t, "other", false)
	panel := source.panels["editor"]
	panel.Recreate = func(*UI) (DockContent, error) {
		return DockContent{Element: idInput("copy"), Mounted: func() error { return source.Select("preview") }}, nil
	}
	source.panels["editor"] = panel
	before := len(app.widgets)
	if err := source.TransferPanels(destination, []string{"editor"}, DockTarget{Index: -1}); err == nil {
		t.Fatal("reentrant source edit was overwritten")
	}
	if source.layout.Root.Second.First.Active != "preview" || source.panels["editor"].ID == "" || len(destination.panels) != 0 || len(app.widgets) != before {
		t.Fatal("stale rollback lost source or retained destination")
	}
}

func TestDockNativeTransferClosedTabsRemainRecoverable(t *testing.T) {
	for _, allClosed := range []bool{false, true} {
		source := dockFixture(t)
		if err := source.Close("preview"); err != nil {
			t.Fatal(err)
		}
		if allClosed {
			if err := source.Close("editor"); err != nil {
				t.Fatal(err)
			}
		}
		destination, err := NewDockWorkspace(nil, DockLayout{Version: 1})
		if err != nil {
			t.Fatal(err)
		}
		if err := source.TransferPanels(destination, []string{"editor", "preview"}, DockTarget{Index: -1}); err != nil {
			t.Fatal(err)
		}
		if dockLocate(&destination.layout, "preview") != nil || len(destination.layout.Hidden) == 0 {
			t.Fatal("transfer reopened a closed tab")
		}
		if err := destination.Reopen("preview"); err != nil {
			t.Fatal(err)
		}
		if dockLocate(&destination.layout, "preview") == nil {
			t.Fatal("closed transferred tab cannot reopen")
		}
		if err := source.validate(source.Layout()); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDockNativeDragLifecycleAndPreview(t *testing.T) {
	source, sourceUI := mountedDockFixture(t)
	destination, targetUI := transferDestination(t, "other", false)
	panel := source.panels["editor"]
	panel.Recreate = func(*UI) (DockContent, error) { return DockContent{Element: idInput("recreated-editor")}, nil }
	source.panels["editor"] = panel
	b := sourceUI.worldBounds(sourceUI.byID[source.PanelTabID("editor")])
	x, y := b.X+b.W/2, b.Y+b.H/2
	sourceUI.PointerDown(x, y)
	drag, err := source.BeginNativeDragAt(x, y)
	if err != nil {
		t.Fatal(err)
	}
	sourceUI.CancelPointer() // native GTK capture/reset must not cancel the token
	ids := drag.PanelIDs()
	ids[0] = "mutated"
	if got := drag.PanelIDs(); !slices.Equal(got, []string{"editor"}) {
		t.Fatal("native token exposes its panel slice")
	}
	target, preview, err := destination.PreviewTransfer(drag, 400, 300)
	if err != nil {
		t.Fatal(err)
	}
	if preview.W != 800 || preview.H != 600 || destination.view.transferPreview.Hidden {
		t.Fatalf("missing native preview: %+v", preview)
	}
	if err := targetUI.Layout(targetUI.Viewport); err != nil {
		t.Fatal(err)
	}
	if destination.view.transferPreview.Bounds != preview {
		t.Fatalf("native preview lost geometry after layout: %+v", destination.view.transferPreview.Bounds)
	}
	if err := drag.CommitTo(destination, target); err != nil {
		t.Fatal(err)
	}
	if !destination.view.transferPreview.Hidden || targetUI.byID["recreated-editor"] == nil || source.panels["editor"].ID != "" {
		t.Fatal("native drop did not complete transfer")
	}
	if err := drag.CommitTo(destination, target); err == nil {
		t.Fatal("native token committed twice")
	}
}

func TestDockNativeDragControlsCancellationAndStaleness(t *testing.T) {
	source, app := mountedDockFixture(t)
	for _, id := range []string{source.view.controlID("documents", "menu"), "editor-text"} {
		b := app.worldBounds(app.byID[id])
		if _, err := source.BeginNativeDragAt(b.X+b.W/2, b.Y+b.H/2); err == nil {
			t.Fatalf("native drag stole control %s", id)
		}
	}
	b := app.worldBounds(app.byID[source.PanelTabID("editor")])
	for _, mode := range []string{"cancel", "stale"} {
		drag, err := source.BeginNativeDragAt(b.X+b.W/2, b.Y+b.H/2)
		if err != nil {
			t.Fatal(err)
		}
		if mode == "cancel" {
			drag.Cancel()
		} else if err := source.Select("files"); err != nil {
			t.Fatal(err)
		}
		if _, _, err := source.PreviewTransfer(drag, 100, 200); err == nil {
			t.Fatal("cancelled/stale native drag previewed")
		}
		if err := drag.CommitTo(source, DockTarget{Node: "tools", Index: -1}); err == nil {
			t.Fatal("cancelled/stale native drag committed")
		}
	}
}
