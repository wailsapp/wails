package main

import (
	"fmt"
	"os"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/internal/fluidui/projecthost"
)

// tourProjects makes the tour's practice project. The editor chooses where, and this
// runs wails3 init, because pkg/fluidui links the constructor package and it may run nothing.
type tourProjects struct {
	editor *constructor.Editor
	job    *projecthost.Job
}

func attachTour(h *host) *tourProjects {
	t := &tourProjects{editor: h.editor}
	h.editor.OnTourProject = t.make
	home, _ := os.UserHomeDir()
	interactive := h.opt.mcp == "" && h.opt.output == "" // nobody to read a dialog under automation or a shot
	h.editor.UseTour(constructor.TourOptions{Offer: h.opt.offerTour || interactive, Folder: home})
	h.editor.UseReleaseNotes(h.opt.releaseNotes || interactive && h.opt.frames == 0)
	return t
}

func (t *tourProjects) make(request constructor.ProjectRequest) {
	wails3, err := wails3Path()
	if err != nil {
		t.editor.TourProjectFailed(fmt.Errorf("The tutorial needs wails3 to make its project. %w", err))
		return
	}
	job, err := projecthost.Command{Path: wails3}.Start("", initArguments(request)...)
	if err != nil {
		t.editor.TourProjectFailed(err)
		return
	}
	t.job = job
}

// tick follows the running command, and reports whether anything changed.
func (t *tourProjects) tick() bool {
	if t.job == nil {
		return false
	}
	running := t.job.Running()
	lines, _ := t.job.Drain()
	for i, line := range lines {
		lines[i] = terminalCodes.ReplaceAllString(line, "")
	}
	t.editor.TourProgress(lines)
	if running {
		return len(lines) > 0
	}
	err := t.job.Err()
	t.job = nil
	if err != nil {
		t.editor.TourProjectFailed(err)
	} else {
		t.editor.TourProjectMade()
	}
	return true
}

// busy reports whether tick has work, so the window keeps waking for it.
func (t *tourProjects) busy() bool { return t.job != nil }

func (t *tourProjects) finish() {
	if t != nil && t.job != nil {
		t.job.Stop()
	}
}
