package main

import (
	"log"
	"os/exec"
	"path/filepath"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/internal/fluidui/projecthost"
)

// startCommand is the wails3 that can open the Start screen, or "".
func (h *host) startCommand() string {
	if h.opt.wails3 != "" {
		return h.opt.wails3
	}
	path, err := exec.LookPath("wails3")
	if err != nil {
		return ""
	}
	return path
}

// showStart opens the Start screen in place of the project that has just closed, as
// wails3 constructor --start does: New Project begins beside the project, and the
// state folder and the chosen appearance go with it.
func (h *host) showStart(examples bool) {
	wails3 := h.startCommand()
	if wails3 == "" {
		return
	}
	project, err := constructor.ProjectDirectory(h.editor.Path)
	if err != nil {
		project = filepath.Dir(h.editor.Path)
	}
	if err := (projecthost.Command{Path: wails3}).Detach("", startScreenArguments(project, h.opt.state, h.editor.ChosenAppearance(), h.opt.mcp, examples)...); err != nil {
		log.Printf("Start screen: %v", err)
	}
}

// startScreenArguments are what wails3 is asked, with what follows -- for Constructor.
func startScreenArguments(project, state, appearance, mcp string, examples bool) []string {
	arguments := []string{"constructor", "--start", project}
	var forward []string
	if state != "" {
		forward = append(forward, "-state="+state)
	}
	if appearance != "" {
		forward = append(forward, "-appearance="+appearance)
	}
	if mcp != "" {
		forward = append(forward, "-mcp="+mcp)
	}
	if examples {
		forward = append(forward, "-examples")
	}
	if len(forward) > 0 {
		arguments = append(append(arguments, "--"), forward...)
	}
	return arguments
}
