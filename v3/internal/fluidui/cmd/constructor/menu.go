package main

import (
	"runtime"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// menu is the application menu, native on every platform: the bar at the top of the
// screen on macOS, and the window's own on Windows and Linux. The editor has the list of
// commands and what each can do at the moment.
func (h *host) menu() *application.Menu {
	menu := h.app.NewMenu()
	if runtime.GOOS == "darwin" {
		menu.AddRole(application.AppMenu)
	}
	h.items = map[string]*application.MenuItem{}
	for _, group := range constructor.AppMenus() {
		sub := menu.AddSubmenu(group.Label)
		for _, command := range group.Commands {
			if command.Separator {
				sub.AddSeparator()
			}
			id := command.ID
			item := sub.Add(command.Label).OnClick(func(*application.Context) {
				h.post(func() {
					h.editor.RunMenuCommand(id)
					h.syncMenu() // the next tick could be a while off, and the menu may open first
				})
			})
			if keys := command.Accelerator(); keys != "" {
				item.SetAccelerator(keys)
			}
			h.items[id] = item
		}
	}
	if runtime.GOOS == "darwin" {
		menu.AddRole(application.WindowMenu)
	}
	return menu
}

// syncMenu gives the menu what the editor says about each command, when that changes.
func (h *host) syncMenu() {
	states := h.editor.MenuStates()
	for id, state := range states {
		item := h.items[id]
		if item == nil || h.states[id] == state {
			continue
		}
		item.SetLabel(state.Label).SetEnabled(!state.Disabled)
	}
	h.states = states
}

// chooseImage asks with the system's own dialog, and hands the answer to the editor's thread.
func (h *host) chooseImage(done func(string)) {
	go func() {
		path, err := h.app.Dialog.OpenFile().SetTitle("Choose an image").
			AddFilter("Images", "*.png;*.jpg;*.jpeg;*.gif;*.webp").PromptForSingleSelection()
		if err == nil && path != "" {
			h.post(func() { done(path) })
		}
	}()
}
