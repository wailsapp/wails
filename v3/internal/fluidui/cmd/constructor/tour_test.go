package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const tourView = `{"version": 1, "requires": ["wails.native-views/1"], "name": "Home", "windows": [{"id": "main", "name": "Home", "title": "Home", "width": 400, "height": 300,
 "root": {"id": "content", "type": "page", "children": [{"id": "title", "type": "heading", "props": {"text": "Hello"}}]}}]}`

// tourWails3 puts a wails3 on PATH that makes the project init was asked for, or fails.
func tourWails3(t *testing.T, fail bool) (log string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in for wails3 is a shell script")
	}
	bin := t.TempDir()
	log = filepath.Join(bin, "called")
	body := fmt.Sprintf(`#!/bin/sh
echo "$@" >> %q
echo "Copying the template"
`, log)
	if fail {
		body += "echo 'nowhere to put it' >&2\nexit 1\n"
	} else {
		body += fmt.Sprintf(`mkdir -p "$5/$3/views"
echo 'module practice' > "$5/$3/go.mod"
cat > "$5/$3/views/home.view.json" <<'END'
%s
END
`, tourView)
	}
	if err := os.WriteFile(filepath.Join(bin, "wails3"), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return log
}

func tourHost(t *testing.T) (*host, string) {
	t.Helper()
	t.Setenv(constructor.StateEnv, t.TempDir())
	doc, err := constructor.NewDocument(viewdoc.NewProject())
	if err != nil {
		t.Fatal(err)
	}
	editor, err := constructor.NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	h := &host{editor: editor}
	h.tour = attachTour(h)
	return h, t.TempDir()
}

func (h *host) runTour(t *testing.T) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); h.tour.busy(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("wails3 never finished")
		}
		h.editor.Tick()
		h.tour.tick()
	}
	h.editor.Tick()
}

func TestTheTourMakesItsProjectWithWails3AndOpensIt(t *testing.T) {
	log := tourWails3(t, false)
	h, home := tourHost(t)
	h.editor.UseTour(constructor.TourOptions{Folder: home})
	h.editor.StartTour()
	h.runTour(t)
	called, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(called), "init -n tutorial-first-screen -d "+filepath.Join(home, "Constructor tutorials")+" -t tutorial-first-screen") || !strings.Contains(string(called), "--no-git") {
		t.Fatalf("wails3 was told %q", called)
	}
	status := h.editor.TourStatusNow()
	if !status.Active || status.Step != "button" || filepath.Base(status.Project) != "tutorial-first-screen" {
		t.Fatalf("status %+v, open %s", status, h.editor.Path)
	}
}

func TestATourProjectThatFailsSaysWhyAndLeavesAWayOn(t *testing.T) {
	tourWails3(t, true)
	h, home := tourHost(t)
	h.editor.UseTour(constructor.TourOptions{Folder: home})
	h.editor.StartTour()
	h.runTour(t)
	status := h.editor.TourStatusNow()
	if !status.Active || !status.Problem || !strings.Contains(strings.Join(status.Buttons, " "), "Try again") {
		t.Fatalf("status %+v", status)
	}
}

func TestAPersonsAgentGetsTheTourTools(t *testing.T) {
	a := &agentAutomation{own: true}
	found := 0
	for _, tool := range a.AutomationTools() {
		if constructor.IsTourTool(tool.Name) {
			found++
		}
	}
	if found != 2 {
		t.Fatalf("%d tour tools", found)
	}
}
