package window

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Unstarted Wails window records register lifecycle hooks without creating an
// OS window. All drag callbacks below exercise real retained UI/workspace code.
func managerTestWindow(t *testing.T, id string, panels []fluidui.DockPanel, layout fluidui.DockLayout) *workspaceWindow {
	t.Helper()
	workspace, err := fluidui.NewDockWorkspace(panels, layout)
	if err != nil {
		t.Fatal(err)
	}
	view := &View{UI: fluidui.NewUI()}
	if err := workspace.Mount(view.UI, fluidui.DockMountOptions{ID: id}); err != nil {
		t.Fatal(err)
	}
	if err := view.UI.Layout(fluidui.Rect{W: 900, H: 600}); err != nil {
		t.Fatal(err)
	}
	return &workspaceWindow{window: &Window{Native: application.NewWindow(application.WebviewWindowOptions{})}, view: view, workspace: workspace}
}

func managerTestSource(t *testing.T, id string, factory func(*fluidui.UI) (fluidui.DockContent, error)) *workspaceWindow {
	t.Helper()
	return managerTestWindow(t, id, []fluidui.DockPanel{{ID: "document", Content: fluidui.Input().ID("editor").Value("unsaved text"), Recreate: factory}},
		fluidui.DockLayout{Version: 1, Root: &fluidui.DockNode{ID: "documents", Tabs: []string{"document"}, Active: "document"}})
}

func managerPrepare(t *testing.T, entry *workspaceWindow) string {
	t.Helper()
	b, ok := entry.view.UI.Bounds(entry.workspace.PanelTabID("document"))
	if !ok {
		t.Fatal("document tab missing")
	}
	token := entry.view.DragDrop.Prepare(b.X+b.W/2, b.Y+b.H/2)
	if token == "" {
		t.Fatal("native prepare did not return a transfer token")
	}
	return token
}

func managerPreviewVisible(entry *workspaceWindow) bool {
	for _, widget := range entry.view.UI.Inspect() {
		if strings.HasSuffix(widget.ID, "::transfer-preview") {
			return !widget.Hidden
		}
	}
	return false
}

func TestWorkspaceWindowCancelledDragKeepsSourceAndRejectsForeignTokens(t *testing.T) {
	var failures []error
	m := NewWorkspaceWindows(nil, WorkspaceWindowOptions{OnError: func(err error) { failures = append(failures, err) }})
	source := managerTestSource(t, "source", func(*fluidui.UI) (fluidui.DockContent, error) {
		return fluidui.DockContent{Element: fluidui.Input().ID("editor")}, nil
	})
	target := managerTestWindow(t, "target", nil, fluidui.DockLayout{Version: 1})
	m.main = target
	m.bind(source)
	m.bind(target)
	before := source.workspace.Layout()
	token := managerPrepare(t, source)
	if target.view.DragDrop.Over("foreign-token", 400, 300) || target.view.DragDrop.Drop("foreign-token", 400, 300) {
		t.Fatal("unknown native payload was accepted")
	}
	if !target.view.DragDrop.Over(token, 400, 300) || !managerPreviewVisible(target) {
		t.Fatal("valid transfer did not preview")
	}
	drag := m.drags[token].drag
	source.view.DragDrop.End(token, false, true)
	if len(m.drags) != 0 || managerPreviewVisible(target) || !reflect.DeepEqual(before, source.workspace.Layout()) || len(failures) != 0 {
		t.Fatal("Escape changed content, leaked a token/preview, or created another window")
	}
	if err := drag.CommitTo(target.workspace, fluidui.DockTarget{Index: -1}); err == nil {
		t.Fatal("cancelled native token remained usable")
	}
	if target.view.DragDrop.Drop(token, 400, 300) {
		t.Fatal("ended token was accepted again")
	}
}

func TestWorkspaceWindowRejectedDropDoesNotFallBackToTearoff(t *testing.T) {
	failure := errors.New("destination initialisation failed")
	var failures []error
	m := NewWorkspaceWindows(nil, WorkspaceWindowOptions{OnError: func(err error) { failures = append(failures, err) }})
	source := managerTestSource(t, "source", func(*fluidui.UI) (fluidui.DockContent, error) {
		return fluidui.DockContent{Element: fluidui.Input().ID("copy"), Mounted: func() error { return failure }}, nil
	})
	target := managerTestWindow(t, "target", nil, fluidui.DockLayout{Version: 1})
	m.main = target
	m.bind(source)
	m.bind(target)
	before := source.workspace.Layout()
	token := managerPrepare(t, source)
	if target.view.DragDrop.Drop(token, 400, 300) {
		t.Fatal("failed destination initialisation accepted the drop")
	}
	if len(failures) != 1 || !errors.Is(failures[0], failure) {
		t.Fatalf("failure was not reported: %v", failures)
	}
	if !m.drags[token].failed {
		t.Fatal("rejected target was not distinguished from an outside release")
	}
	source.view.DragDrop.End(token, false, false)
	if len(failures) != 1 || len(m.drags) != 0 || !reflect.DeepEqual(before, source.workspace.Layout()) || len(workspaceWindowPanels(target.workspace.Layout())) != 0 {
		t.Fatal("failed drop launched a fallback tearoff or changed ownership")
	}
	if editor, ok := source.view.UI.Lookup("editor"); !ok || editor.Text != "unsaved text" {
		t.Fatal("failed drop lost unsaved content")
	}
}

func TestWorkspaceWindowCommittedDropIgnoresMisleadingNativeEnd(t *testing.T) {
	var failures []error
	m := NewWorkspaceWindows(nil, WorkspaceWindowOptions{OnError: func(err error) { failures = append(failures, err) }})
	source := managerTestSource(t, "source", func(*fluidui.UI) (fluidui.DockContent, error) {
		return fluidui.DockContent{Element: fluidui.Input().ID("editor").Value("unsaved text")}, nil
	})
	target := managerTestWindow(t, "target", nil, fluidui.DockLayout{Version: 1})
	// The primary source stays available after its last tab moves, so endpoint
	// closure cannot mask a mistaken second detach when GTK reports false.
	m.main = source
	m.bind(source)
	m.bind(target)
	token := managerPrepare(t, source)
	if !target.view.DragDrop.Drop(token, 400, 300) {
		t.Fatal("valid destination rejected the transfer")
	}
	if !m.drags[token].accepted || source.allowClose.Load() {
		t.Fatal("manager did not record its accepted transfer independently of native closure")
	}
	committed := target.workspace.Layout()
	source.view.DragDrop.End(token, false, false)
	if len(failures) != 0 || len(m.drags) != 0 || !reflect.DeepEqual(committed, target.workspace.Layout()) || len(workspaceWindowPanels(source.workspace.Layout())) != 0 {
		t.Fatal("misleading native End launched another detach or lost committed content")
	}
}

func TestWorkspaceWindowOutsideReleaseIgnoresNativeDeleteDataFlag(t *testing.T) {
	var failures []error
	// No application/renderer is created. An attempted tearoff reaches the
	// host's validation error, proving End chose creation despite native true.
	m := NewWorkspaceWindows(nil, WorkspaceWindowOptions{OnError: func(err error) { failures = append(failures, err) }})
	source := managerTestSource(t, "source", nil)
	m.main = source
	m.bind(source)
	token := managerPrepare(t, source)
	before := source.workspace.Layout()
	source.view.DragDrop.End(token, true, false)
	if len(failures) != 1 || len(m.drags) != 0 || !reflect.DeepEqual(before, source.workspace.Layout()) {
		t.Fatal("native delete-data flag suppressed outside tearoff or damaged the source after failed creation")
	}
}

func TestWorkspaceWindowClosingSourceCancelsDragAndOtherWindowPreview(t *testing.T) {
	m := NewWorkspaceWindows(nil, WorkspaceWindowOptions{})
	source := managerTestSource(t, "source", func(*fluidui.UI) (fluidui.DockContent, error) {
		return fluidui.DockContent{Element: fluidui.Input().ID("copy")}, nil
	})
	target := managerTestWindow(t, "target", nil, fluidui.DockLayout{Version: 1})
	m.main = target
	closed := 0
	source.view.Close = func() { closed++ }
	m.bind(source)
	m.bind(target)
	token := managerPrepare(t, source)
	drag := m.drags[token].drag
	if !target.view.DragDrop.Over(token, 400, 300) {
		t.Fatal("could not preview before source close")
	}
	source.view.Close()
	if closed != 1 || m.windows[source.view] != nil || m.drags[token] != nil || managerPreviewVisible(target) {
		t.Fatal("source close leaked a token, preview, or application view")
	}
	if err := drag.CommitTo(target.workspace, fluidui.DockTarget{Index: -1}); err == nil {
		t.Fatal("closed source token still transferred content")
	}
}

func TestWorkspaceWindowDockBackIncludesFloatingAndClosedTabs(t *testing.T) {
	m := NewWorkspaceWindows(nil, WorkspaceWindowOptions{})
	main := managerTestWindow(t, "main", nil, fluidui.DockLayout{Version: 1})
	panels := []fluidui.DockPanel{{ID: "left"}, {ID: "right"}, {ID: "floating"}, {ID: "closed"}}
	layout := fluidui.DockLayout{Version: 1, Root: &fluidui.DockNode{ID: "split", Axis: fluidui.DockHorizontal, Ratio: .4,
		First:  &fluidui.DockNode{ID: "left-group", Tabs: []string{"left"}, Active: "left"},
		Second: &fluidui.DockNode{ID: "right-group", Tabs: []string{"right"}, Active: "right"}},
		Floating: []fluidui.DockFloat{{Group: &fluidui.DockNode{ID: "float-group", Tabs: []string{"floating"}, Active: "floating"}, Bounds: fluidui.Rect{W: .5, H: .5}}},
		Hidden:   []fluidui.DockHidden{{Group: &fluidui.DockNode{ID: "closed-group", Tabs: []string{"closed"}, Active: "closed"}, Target: "left-group"}}}
	child := managerTestWindow(t, "child", panels, layout)
	m.main = main
	m.bind(main)
	m.bind(child)
	want := []string{"left", "right", "floating", "closed"}
	if got := workspaceWindowPanels(child.workspace.Layout()); !slices.Equal(got, want) {
		t.Fatalf("window collection lost panels: %v", got)
	}
	before := child.workspace.Layout()
	if err := child.workspace.WindowActions.Close(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, child.workspace.Layout()) || len(workspaceWindowPanels(main.workspace.Layout())) != 0 {
		t.Fatal("hiding a multi-panel window changed its splits, floats, or closed tabs")
	}
	if err := m.DockBack(child.view); err != nil {
		t.Fatal(err)
	}
	if len(workspaceWindowPanels(child.workspace.Layout())) != 0 || !child.allowClose.Load() {
		t.Fatal("returned child retained panels or could not close")
	}
	got := workspaceWindowPanels(main.workspace.Layout())
	if !slices.Equal(got, want) {
		t.Fatalf("docking back omitted panels: %v", got)
	}
	if len(main.workspace.Layout().Hidden) != 1 {
		t.Fatal("returning window reopened its closed tab")
	}
	if err := main.workspace.Reopen("closed"); err != nil {
		t.Fatal(err)
	}
}

func TestWorkspaceWindowWithOnlyClosedTabsStaysRecoverable(t *testing.T) {
	m := NewWorkspaceWindows(nil, WorkspaceWindowOptions{})
	child := managerTestWindow(t, "child", []fluidui.DockPanel{{ID: "closed"}}, fluidui.DockLayout{Version: 1,
		Hidden: []fluidui.DockHidden{{Group: &fluidui.DockNode{ID: "closed-group", Tabs: []string{"closed"}, Active: "closed"}}}})
	m.bind(child)
	m.closeIfEmpty(child)
	if child.allowClose.Load() {
		t.Fatal("closed-but-recoverable tabs were treated as an empty window")
	}
}

func TestWorkspaceWindowDetachWaitsForSuccessfulHostInitialization(t *testing.T) {
	for _, outcome := range []string{"success", "view-failure", "closed-before-update", "source-closing"} {
		t.Run(outcome, func(t *testing.T) {
			failure := errors.New("view initialisation failed")
			var failures []error
			m := NewWorkspaceWindows(nil, WorkspaceWindowOptions{OnError: func(err error) { failures = append(failures, err) }})
			factories, updates, closed := 0, 0, 0
			source := managerTestSource(t, "source", func(*fluidui.UI) (fluidui.DockContent, error) {
				factories++
				return fluidui.DockContent{Element: fluidui.Input().ID("editor").Value("unsaved text"), Mounted: func() error {
					if outcome == "view-failure" {
						return failure
					}
					return nil
				}}, nil
			})
			target := managerTestWindow(t, "target", nil, fluidui.DockLayout{Version: 1})
			target.view.Update = func() bool { updates++; return false }
			target.view.Close = func() { closed++ }
			m.main = source
			m.bind(source)
			token := managerPrepare(t, source)
			transfer := m.drags[token]
			delete(m.drags, token) // End retires the transport token before creating a window.
			before := source.workspace.Layout()
			m.stageDetached(target, transfer)
			if factories != 0 || !reflect.DeepEqual(before, source.workspace.Layout()) || len(workspaceWindowPanels(target.workspace.Layout())) != 0 {
				t.Fatal("source moved before renderer/layout initialisation")
			}
			if outcome == "closed-before-update" {
				target.view.Close()
			}
			if outcome == "source-closing" {
				source.allowClose.Store(true)
			}
			changed := target.view.Update()
			if outcome == "success" {
				if !changed || factories != 1 || updates != 1 || len(failures) != 0 || len(workspaceWindowPanels(source.workspace.Layout())) != 0 || !slices.Equal(workspaceWindowPanels(target.workspace.Layout()), []string{"document"}) {
					t.Fatal("initialised host did not commit exactly one transfer")
				}
				if target.view.Update() == true || factories != 1 || updates != 2 {
					t.Fatal("original updater was not restored after transfer")
				}
				if source.allowClose.Load() {
					t.Fatal("detaching last primary tab closed its docking destination")
				}
				return
			}
			if changed || updates != 0 || !target.allowClose.Load() || !reflect.DeepEqual(before, source.workspace.Layout()) || len(workspaceWindowPanels(target.workspace.Layout())) != 0 {
				t.Fatal("unsuccessful host initialisation retired source content")
			}
			if outcome == "view-failure" && (len(failures) != 1 || !errors.Is(failures[0], failure)) {
				t.Fatalf("view failure was not reported: %v", failures)
			}
			if outcome == "closed-before-update" && (factories != 0 || closed != 1 || m.windows[target.view] != nil) {
				t.Fatal("startup cleanup retained a view or initialised after disposal")
			}
			if err := transfer.drag.CommitTo(target.workspace, fluidui.DockTarget{Index: -1}); err == nil {
				t.Fatal("failed startup token remained usable")
			}
		})
	}
}

func TestWorkspaceWindowRejectsClosingOrUnregisteredEndpoints(t *testing.T) {
	for _, endpoint := range []string{"source", "target"} {
		for _, disposition := range []string{"closing", "unregistered"} {
			t.Run(endpoint+"/"+disposition, func(t *testing.T) {
				m := NewWorkspaceWindows(nil, WorkspaceWindowOptions{})
				source := managerTestSource(t, "source", func(*fluidui.UI) (fluidui.DockContent, error) {
					return fluidui.DockContent{Element: fluidui.Input().ID("editor")}, nil
				})
				target := managerTestWindow(t, "target", nil, fluidui.DockLayout{Version: 1})
				m.main = source
				m.bind(source)
				m.bind(target)
				token := managerPrepare(t, source)
				if !target.view.DragDrop.Over(token, 400, 300) {
					t.Fatal("initial valid drag was rejected")
				}
				invalid := target
				if endpoint == "source" {
					invalid = source
				}
				if disposition == "closing" {
					invalid.allowClose.Store(true)
				} else {
					delete(m.windows, invalid.view)
				}
				if target.view.DragDrop.Over(token, 400, 300) || target.view.DragDrop.Drop(token, 400, 300) || managerPreviewVisible(target) {
					t.Fatal("closing/unregistered endpoint accepted content or retained its highlight")
				}
				if endpoint == "source" {
					b, _ := source.view.UI.Bounds(source.workspace.PanelTabID("document"))
					if source.view.DragDrop.Prepare(b.X+b.W/2, b.Y+b.H/2) != "" {
						t.Fatal("unavailable source created a new token")
					}
				}
				source.view.DragDrop.End(token, false, true)
				if !slices.Equal(workspaceWindowPanels(source.workspace.Layout()), []string{"document"}) || len(workspaceWindowPanels(target.workspace.Layout())) != 0 {
					t.Fatal("endpoint shutdown changed content ownership")
				}
			})
		}
	}
}

func TestWorkspaceWindowModesPreserveContentAndPromote(t *testing.T) {
	var modes []WindowMode
	m := NewWorkspaceWindows(nil, WorkspaceWindowOptions{OnModeChange: func(_ *View, mode WindowMode) { modes = append(modes, mode) }})
	main := managerTestWindow(t, "main", nil, fluidui.DockLayout{Version: 1})
	child := managerTestSource(t, "child", nil)
	m.main = main
	m.bind(main)
	m.bind(child)
	original, _ := child.view.UI.Lookup("editor")
	for _, mode := range []WindowMode{WindowCompact, WindowWorkspace, WindowCompact} {
		if err := m.SetMode(child.view, mode); err != nil {
			t.Fatal(err)
		}
		current, _ := child.view.UI.Lookup("editor")
		if current != original || current.Text != "unsaved text" || child.workspace.WindowMode() != mode {
			t.Fatal("mode switch lost content or presentation")
		}
		if child.view.WindowChrome.Frameless() != (mode == WindowCompact) {
			t.Fatal("native chrome did not follow mode")
		}
	}
	if err := m.SetMode(child.view, WindowContentOnly); err == nil {
		t.Fatal("accepted content-only without explicit application opt-in")
	}
	if err := m.SetMode(main.view, WindowCompact); err == nil {
		t.Fatal("changed primary window presentation")
	}
	if err := child.workspace.AddPanel(fluidui.DockPanel{ID: "two"}, fluidui.DockTarget{Node: "documents", Index: -1}); err != nil {
		t.Fatal(err)
	}
	child.view.Update()
	if child.mode != WindowWorkspace || modes[len(modes)-1] != WindowWorkspace {
		t.Fatal("adding a second tab did not restore application shell")
	}
	if err := m.SetMode(child.view, WindowCompact); err == nil {
		t.Fatal("accepted compact mode with multiple components")
	}
	if err := m.SetMode(child.view, WindowMode(99)); err == nil {
		t.Fatal("accepted unknown mode")
	}
}

func TestWorkspaceWindowDefaultModeAndContentOnlyOptIn(t *testing.T) {
	m := NewWorkspaceWindows(nil, WorkspaceWindowOptions{DefaultMode: WindowCompact, AllowContentOnly: true, OnModeChange: func(*View, WindowMode) {}})
	main := managerTestSource(t, "main", nil)
	m.main = main
	m.bind(main)
	token := managerPrepare(t, main)
	if m.drags[token].mode != WindowCompact {
		t.Fatal("native tearoff did not use application default")
	}
	main.view.DragDrop.End(token, false, true)
	child := managerTestSource(t, "child", nil)
	m.bind(child)
	if err := m.SetMode(child.view, WindowContentOnly); err != nil {
		t.Fatal(err)
	}
	if child.workspace.WindowMode() != WindowContentOnly || !child.view.WindowChrome.Frameless() {
		t.Fatal("content-only opt-in did not remove chrome")
	}
}
