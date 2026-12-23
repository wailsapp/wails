//go:build darwin && !ios

package wailsui

import (
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

var nativeEditActions = []struct {
	selector string
	command  fluidui.EditCommand
}{
	{"selectAll:", fluidui.EditSelectAll}, {"undo:", fluidui.EditUndo}, {"redo:", fluidui.EditRedo},
	{"cut:", fluidui.EditCut}, {"copy:", fluidui.EditCopy}, {"paste:", fluidui.EditPaste},
}

func editCommandMethods() []objc.MethodDef {
	methods := make([]objc.MethodDef, 0, len(nativeEditActions)+1)
	for _, action := range nativeEditActions {
		methods = append(methods, objc.MethodDef{Cmd: sel(action.selector), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
			if host := viewSurface(self); host != nil && !host.closed {
				if game, ok := host.session.Game.(editCommandGame); ok && game.QueueEditCommand(action.command) {
					host.schedule.wake()
				}
			}
		}})
	}
	methods = append(methods, objc.MethodDef{Cmd: sel("validateUserInterfaceItem:"), Fn: func(self objc.ID, _ objc.SEL, item objc.ID) bool {
		host := viewSurface(self)
		if host == nil || host.closed {
			return false
		}
		game, ok := host.session.Game.(editCommandGame)
		if !ok {
			return false
		}
		selector := objc.Send[objc.SEL](item, sel("action"))
		for _, action := range nativeEditActions {
			if selector == sel(action.selector) {
				return game.EditCommandAvailable(action.command)
			}
		}
		return false
	}})
	return methods
}
