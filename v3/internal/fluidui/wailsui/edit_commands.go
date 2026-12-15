//go:build (windows && !server) || darwin || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server && !gpuview) || (android && cgo)

package wailsui

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type editCommandGame interface {
	EditCommandAvailable(fluidui.EditCommand) bool
	QueueEditCommand(fluidui.EditCommand) bool
}

// editCommands are the Edit menu's commands the toolkit has. Delete has no command: a
// focused control takes it as the key it is.
var editCommands = map[application.EditAction]fluidui.EditCommand{
	application.EditCut: fluidui.EditCut, application.EditCopy: fluidui.EditCopy, application.EditPaste: fluidui.EditPaste,
	application.EditSelectAll: fluidui.EditSelectAll, application.EditUndo: fluidui.EditUndo, application.EditRedo: fluidui.EditRedo,
}

// menuEdit queues a command from the application's Edit menu for what has focus in game,
// and reports whether something can take it. wake starts the frame that runs it.
func menuEdit(game gpu.Game, action application.EditAction, wake func()) bool {
	command, known := editCommands[action]
	if !known {
		return false
	}
	edits, ok := game.(editCommandGame)
	if !ok || !edits.QueueEditCommand(command) {
		return false
	}
	wake()
	return true
}
