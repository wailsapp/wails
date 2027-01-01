package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

func launchStudio(t *testing.T) *studio {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pipeline.flow.json")
	s, err := newStudio(true, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ui.Layout(fluidui.Rect{W: 1460, H: 920}); err != nil {
		t.Fatal(err)
	}
	return s
}

func click(t *testing.T, s *studio, id string) {
	t.Helper()
	w, ok := s.ui.Lookup(id)
	if !ok {
		t.Fatalf("widget %q is missing", id)
	}
	if w.OnEvent == nil {
		t.Fatalf("widget %q has no event callback", id)
	}
	w.OnEvent(fluidui.Event{Type: fluidui.Click, ID: id})
}

func change(t *testing.T, s *studio, id, value string) {
	t.Helper()
	w, ok := s.ui.Lookup(id)
	if !ok || w.OnEvent == nil {
		t.Fatalf("widget %q is missing its change callback", id)
	}
	w.OnEvent(fluidui.Event{Type: fluidui.Change, ID: id, Value: value})
}

func selectedNode(t *testing.T, s *studio) flow.Node {
	t.Helper()
	node, ok := flow.NodeByID(s.flow.Nodes(), s.selected)
	if !ok {
		t.Fatalf("selected node %q is missing", s.selected)
	}
	return node
}

func TestStudioInitialState(t *testing.T) {
	s := launchStudio(t)
	if s.flow == nil || s.flow.State().Nodes != 7 || s.flow.State().Edges != 8 {
		t.Fatalf("initial graph = %+v", s.flow.State())
	}
	for _, id := range []string{"canvas", "save-workflow", "load-workflow", "export-html", "reset-workflow",
		"add-trigger", "add-http", "add-transform", "add-branch", "add-database", "add-notify", "add-human",
		"node-title", "node-description", "node-badge", "node-icon", "node-accent", "duplicate-node", "delete-node", "focus-node"} {
		if _, ok := s.ui.Lookup(id); !ok {
			t.Fatalf("widget %q is missing", id)
		}
	}
	if s.selected != "trigger" || s.titleInput.Text != "Trigger" {
		t.Fatalf("initial inspector = %q / %q", s.selected, s.titleInput.Text)
	}
	if s.nodeName.Text != "Trigger" || s.status.Text == "" || s.counts.Text != "7 nodes · 8 edges" {
		t.Fatalf("chrome = name %q status %q counts %q", s.nodeName.Text, s.status.Text, s.counts.Text)
	}
	if s.saveState.Text != "Unsaved changes" {
		t.Fatalf("save state = %q", s.saveState.Text)
	}
	title, ok := s.ui.Lookup("canvas-panel::title")
	if !ok || title.Text != "Order pipeline" {
		t.Fatalf("panel title = %+v", title)
	}
}

func TestStudioPaletteAndInspector(t *testing.T) {
	s := launchStudio(t)
	click(t, s, "add-database")
	if nodes := len(s.flow.Nodes()); nodes != 8 {
		t.Fatalf("add step produced %d nodes", nodes)
	}
	if s.selected == "" || !strings.HasPrefix(s.selected, "database-") {
		t.Fatalf("new step selection = %q", s.selected)
	}
	if s.nodeName.Text != "Database" || s.titleInput.Text != "Database" {
		t.Fatalf("inspector did not follow selection: %q / %q", s.nodeName.Text, s.titleInput.Text)
	}
	if s.saveState.Text != "Unsaved changes" {
		t.Fatal("adding a node did not mark the document dirty")
	}
	change(t, s, "node-title", "Warehouse")
	node := selectedNode(t, s)
	if flow.NodeLabel(node) != "Warehouse" || s.nodeName.Text != "Warehouse" {
		t.Fatalf("live title edit = %q / %q", flow.NodeLabel(node), s.nodeName.Text)
	}
	change(t, s, "node-description", "orders archive")
	change(t, s, "node-badge", "ARCH")
	change(t, s, "node-icon", "server")
	change(t, s, "node-accent", "Green")
	node = selectedNode(t, s)
	data := nodeData(node)
	if data.Label != "Warehouse" || data.Description != "orders archive" || data.Badge != "ARCH" ||
		data.Icon != "server" || data.Accent != accentColor("Green") {
		t.Fatalf("inspector edits = %+v", data)
	}
	click(t, s, "duplicate-node")
	if nodes := len(s.flow.Nodes()); nodes != 9 {
		t.Fatalf("duplicate produced %d nodes", nodes)
	}
	if s.selected == "" || !strings.HasPrefix(s.selected, "database-") {
		t.Fatalf("duplicate selection = %q", s.selected)
	}
	if selectedNode(t, s).ID == node.ID {
		t.Fatal("duplicate reused the source ID")
	}
	click(t, s, "delete-node")
	if nodes := len(s.flow.Nodes()); nodes != 8 {
		t.Fatalf("delete left %d nodes", nodes)
	}
	if s.selected != "" {
		t.Fatalf("delete left selection %q", s.selected)
	}
	if !s.titleInput.Disabled || !s.deleteButton.Disabled {
		t.Fatal("inspector remained enabled after clearing selection")
	}
}

func TestStudioSaveAndLoadThroughUI(t *testing.T) {
	s := launchStudio(t)
	change(t, s, "node-title", "Entry point")
	s.flow.SetViewport(flow.Viewport{X: 31, Y: 47, Zoom: 1.4})
	s.flow.SelectNodes([]string{"route"})
	click(t, s, "save-workflow")
	if s.saveState.Text == "Unsaved changes" || !strings.HasPrefix(s.status.Text, "Saved ") {
		t.Fatalf("save chrome = %q / %q", s.saveState.Text, s.status.Text)
	}
	saved, err := loadWorkflowFile(s.path)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.Nodes) != 7 || saved.Viewport != (flow.Viewport{X: 31, Y: 47, Zoom: 1.4}) {
		t.Fatalf("saved document = %+v", saved)
	}
	if len(saved.SelectedNodes) != 1 || saved.SelectedNodes[0] != "route" {
		t.Fatalf("saved selection = %v", saved.SelectedNodes)
	}
	// Mutate the live graph, then load the saved snapshot back.
	click(t, s, "add-notify")
	if len(s.flow.Nodes()) != 8 {
		t.Fatal("precondition: added node missing")
	}
	s.flow.SetViewport(flow.Viewport{Zoom: 1})
	click(t, s, "load-workflow")
	if len(s.flow.Nodes()) != 7 || len(s.flow.Edges()) != 8 {
		t.Fatalf("load restored %d nodes / %d edges", len(s.flow.Nodes()), len(s.flow.Edges()))
	}
	if s.selected != "route" || s.saveState.Text == "Unsaved changes" || !strings.HasPrefix(s.status.Text, "Loaded ") {
		t.Fatalf("load chrome = selected %q state %q status %q", s.selected, s.saveState.Text, s.status.Text)
	}
	if s.flow.Viewport() != (flow.Viewport{X: 31, Y: 47, Zoom: 1.4}) {
		t.Fatalf("loaded viewport = %+v", s.flow.Viewport())
	}
	node, _ := flow.NodeByID(s.flow.Nodes(), "trigger")
	if flow.NodeLabel(node) != "Entry point" {
		t.Fatalf("loaded title = %q", flow.NodeLabel(node))
	}
}

func TestStudioResetThemeExportAndDelete(t *testing.T) {
	s := launchStudio(t)
	click(t, s, "add-branch")
	if len(s.flow.Nodes()) != 8 {
		t.Fatal("precondition: branch missing")
	}
	click(t, s, "reset-workflow")
	if len(s.flow.Nodes()) != 7 || len(s.flow.Edges()) != 8 {
		t.Fatalf("reset graph = %d nodes / %d edges", len(s.flow.Nodes()), len(s.flow.Edges()))
	}
	if _, ok := s.ui.Lookup("canvas-panel::title"); !ok {
		t.Fatal("canvas title missing after reset")
	}
	themes := 0
	s.onTheme = func(bool) { themes++ }
	s.setDark(false)
	if s.dark || s.themeLabel.Text != "Light" || themes != 1 {
		t.Fatalf("theme switch = dark %t label %q calls %d", s.dark, s.themeLabel.Text, themes)
	}
	if w, ok := s.ui.Lookup("theme"); !ok || w.Checked {
		t.Fatal("theme switch widget did not follow the model")
	}
	click(t, s, "export-html")
	htmlPath := htmlExportPath(s.path)
	data, err := os.ReadFile(htmlPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<!doctype html>", "Order pipeline", "Trigger", "rf-viewport", "rf-minimap"} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("exported HTML is missing %q", want)
		}
	}
	if strings.Contains(string(data), "<script") {
		t.Fatal("exported HTML contains script")
	}
	s.flow.SelectNodes([]string{"trigger"})
	click(t, s, "delete-node")
	if len(s.flow.Nodes()) != 6 || len(s.flow.Edges()) != 6 {
		t.Fatalf("delete selection left %d nodes / %d edges", len(s.flow.Nodes()), len(s.flow.Edges()))
	}
	if s.status.Text != "Deleted selection" {
		t.Fatalf("delete status = %q", s.status.Text)
	}
}

func TestStudioLoadFailuresPreserveGraph(t *testing.T) {
	s := launchStudio(t)
	s.flow.SelectNodes([]string{"trigger"})
	beforeNodes, beforeEdges := len(s.flow.Nodes()), len(s.flow.Edges())
	if err := os.WriteFile(s.path, []byte(`{"app":"flow-studio","version":1,"nodes":`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.loadWorkflow(); err == nil {
		t.Fatal("malformed workflow loaded")
	}
	if len(s.flow.Nodes()) != beforeNodes || len(s.flow.Edges()) != beforeEdges {
		t.Fatal("failed load mutated the graph")
	}
	if err := os.WriteFile(s.path, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.loadWorkflow(); err == nil {
		t.Fatal("wrong-version workflow loaded")
	}
	if s.selected != "trigger" {
		t.Fatalf("failed load changed selection to %q", s.selected)
	}
}

func TestStudioKeyboardShortcutsAndPathErrors(t *testing.T) {
	s := launchStudio(t)
	if s.onKey(fluidui.KeyS, fluidui.Modifiers{}) {
		t.Fatal("plain S was treated as a shortcut")
	}
	if !s.onKey(fluidui.KeyS, fluidui.Modifiers{Control: true}) {
		t.Fatal("Ctrl+S was not handled")
	}
	if _, err := os.Stat(s.path); err != nil {
		t.Fatalf("Ctrl+S did not save: %v", err)
	}
	if !s.onKey(fluidui.KeyO, fluidui.Modifiers{Meta: true}) {
		t.Fatal("Cmd+O was not handled")
	}
	if !s.onKey(fluidui.KeyE, fluidui.Modifiers{Control: true}) {
		t.Fatal("Ctrl+E was not handled")
	}
	if _, err := os.Stat(htmlExportPath(s.path)); err != nil {
		t.Fatalf("Ctrl+E did not export HTML: %v", err)
	}
	s.path = ""
	if err := s.saveWorkflow(); err == nil {
		t.Fatal("empty save path accepted")
	}
	s.path = filepath.Join(t.TempDir(), "standalone.json")
	if err := s.exportHTML(); err != nil {
		t.Fatalf("HTML export failed: %v", err)
	}
}

func TestHTMLExportPath(t *testing.T) {
	tests := map[string]string{
		"pipeline.flow.json": "pipeline.flow.html",
		"dir/pipeline.json":  "dir/pipeline.html",
		"workflow":           "workflow.html",
		defaultSavePath:      "flow-studio.workflow.html",
		"":                   "flow-studio.workflow.html",
	}
	for input, want := range tests {
		if got := htmlExportPath(input); got != want {
			t.Fatalf("htmlExportPath(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestStudioEmptyPathDefaults(t *testing.T) {
	s, err := newStudio(true, "")
	if err != nil {
		t.Fatal(err)
	}
	if s.path != defaultSavePath {
		t.Fatalf("default path = %q", s.path)
	}
}

func TestStudioMinimumWindowLayout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pipeline.flow.json")
	s, err := newStudio(true, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ui.Layout(fluidui.Rect{W: 1040, H: 720}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"canvas", "tools", "inspector", "footer", "status"} {
		bounds, ok := s.ui.Bounds(id)
		if !ok || bounds.W <= 0 || bounds.H <= 0 {
			t.Fatalf("%s bounds = %+v, ok=%t", id, bounds, ok)
		}
	}
	canvas, _ := s.ui.Bounds("canvas")
	if canvas.W < 350 || canvas.H < 400 {
		t.Fatalf("flow canvas is too small at the minimum window: %+v", canvas)
	}
	inspector, _ := s.ui.Bounds("inspector")
	if inspector.W < 200 {
		t.Fatalf("inspector collapsed: %+v", inspector)
	}
}

func TestStudioPathInputAndThemeRoundTrip(t *testing.T) {
	s := launchStudio(t)
	alt := filepath.Join(t.TempDir(), "from-sidebar.flow.json")
	change(t, s, "workflow-path", alt)
	if s.path != alt {
		t.Fatalf("path input did not update the model: %q", s.path)
	}
	click(t, s, "save-workflow")
	if _, err := os.Stat(alt); err != nil {
		t.Fatalf("save button did not use the edited path: %v", err)
	}
	var themeCalls []bool
	s.onTheme = func(dark bool) { themeCalls = append(themeCalls, dark) }
	s.setDark(false)
	click(t, s, "save-workflow")
	document, err := loadWorkflowFile(alt)
	if err != nil {
		t.Fatal(err)
	}
	if document.Theme != "light" {
		t.Fatalf("saved theme = %q", document.Theme)
	}
	s.setDark(true)
	themeCalls = nil
	if err := s.loadWorkflow(); err != nil {
		t.Fatal(err)
	}
	if s.dark || s.themeLabel.Text != "Light" {
		t.Fatalf("loaded theme = dark %t label %q", s.dark, s.themeLabel.Text)
	}
	if len(themeCalls) != 1 || themeCalls[0] {
		t.Fatalf("load theme callbacks = %v", themeCalls)
	}
}
