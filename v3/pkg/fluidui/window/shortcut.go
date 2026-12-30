package window

import (
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// acceleratorKeys renames the keys whose toolkit name is not an accelerator's.
var acceleratorKeys = map[fluidui.Key]string{
	fluidui.KeyPageUp:   "page up",
	fluidui.KeyPageDown: "page down",
	fluidui.KeyMinus:    "-",
	fluidui.KeyEqual:    "=",
}

// accelerator spells a key the way application.App.KeyBinding does. Super is the
// Command key on macOS and the Windows key on Windows.
func accelerator(key fluidui.Key, mods fluidui.Modifiers) string {
	var parts []string
	for _, modifier := range []struct {
		on   bool
		name string
	}{{mods.Control, "ctrl"}, {mods.Alt, "alt"}, {mods.Shift, "shift"}, {mods.Meta, "super"}} {
		if modifier.on {
			parts = append(parts, modifier.name)
		}
	}
	name, renamed := acceleratorKeys[key]
	if !renamed {
		name = string(key)
	}
	return strings.Join(append(parts, name), "+")
}

// runKeyBinding gives a key the toolkit left to what the application bound: a
// KeyBinding, or the accelerator of a menu item. A window draws its own content, so its
// keys reach this host and never the handlers a webview's keys go through.
func runKeyBinding(window *application.WebviewWindow, key fluidui.Key, mods fluidui.Modifiers) bool {
	return window.ProcessKeyBinding(accelerator(key, mods))
}
