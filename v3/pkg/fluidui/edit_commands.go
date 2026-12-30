package fluidui

// EditCommand identifies a standard editing action; masks describe availability.
// Custom controls advertise these through Widget.EditCommands and handle the
// corresponding existing keyboard shortcut through their ordinary key handler.
type EditCommand uint16

const (
	EditSelectAll EditCommand = 1 << iota
	EditUndo
	EditRedo
	EditCut
	EditCopy
	EditPaste
)

const allEditCommands = EditSelectAll | EditUndo | EditRedo | EditCut | EditCopy | EditPaste

// EditCommandTarget is an immutable snapshot of one focused widget incarnation.
// Supports can be queried by native callbacks; dispatch and creation belong to
// the UI goroutine. Removed/reinserted controls cannot receive an old action.
type EditCommandTarget struct {
	owner    *UI
	widget   *Widget
	identity AccessibilityID
	commands EditCommand
}

func (target EditCommandTarget) Supports(command EditCommand) bool {
	return command != 0 && command&(command-1) == 0 && target.commands&command != 0
}

// CurrentEditTarget reads only the focused control, without building a UI tree.
func (ui *UI) CurrentEditTarget() EditCommandTarget {
	w := ui.byID[ui.focused]
	if w == nil || !ui.available(w) || ui.selectMenu != nil {
		return EditCommandTarget{}
	}
	commands := ui.editCommands(w)
	return EditCommandTarget{owner: ui, widget: w, identity: w.accessibilityID, commands: commands}
}

func (ui *UI) editCommands(w *Widget) EditCommand {
	var commands EditCommand
	if w.EditCommands != nil {
		commands = w.EditCommands() & allEditCommands
	} else if isTextEditor(w) {
		if w.Text != "" {
			commands |= EditSelectAll
		}
		if w.cursor != w.selectionAnchor {
			commands |= EditCopy | EditCut
		}
		commands |= EditPaste
		if history := w.editHistory; history != nil && history.text == w.Text {
			if len(history.undo) > 0 {
				commands |= EditUndo
			}
			if len(history.redo) > 0 {
				commands |= EditRedo
			}
		}
	}
	if w.Password {
		commands &^= EditCopy | EditCut
	}
	if ui.Clipboard == nil {
		commands &^= EditCopy | EditCut | EditPaste
	}
	return commands
}

// DispatchEditCommand revalidates focus, registration and availability, then
// follows the existing keyboard command route. Clipboard failures retain the
// keyboard API's error/event policy; hosts must not treat them as fatal errors.
func (ui *UI) DispatchEditCommand(target EditCommandTarget, command EditCommand) (bool, error) {
	if !ui.CanDispatchEditCommand(target, command) {
		return false, nil
	}
	key, modifiers := KeyA, Modifiers{Meta: true}
	switch command {
	case EditSelectAll:
	case EditUndo:
		key = KeyZ
	case EditRedo:
		key, modifiers.Shift = KeyZ, true
	case EditCut:
		key = KeyX
	case EditCopy:
		key = KeyC
	case EditPaste:
		key = KeyV
	default:
		return false, nil
	}
	return true, ui.KeyDownWithModifiers(key, modifiers)
}

// editKeyForFocus reports a key that is an edit the focused control can do now. It
// stays here rather than going to the host, whose menu runs it later: Select All sent
// round that way lands after the next key, and adds what was typed to the old text.
func (ui *UI) editKeyForFocus(key Key, modifiers Modifiers) bool {
	if (!modifiers.Control && !modifiers.Meta) || modifiers.Alt {
		return false
	}
	var command EditCommand
	switch key {
	case KeyA:
		command = EditSelectAll
	case KeyC:
		command = EditCopy
	case KeyX:
		command = EditCut
	case KeyV:
		command = EditPaste
	case KeyZ:
		command = EditUndo
		if modifiers.Shift {
			command = EditRedo
		}
	case KeyY:
		command = EditRedo
	}
	return ui.CurrentEditTarget().Supports(command)
}

// CanDispatchEditCommand revalidates a captured target on the UI goroutine.
func (ui *UI) CanDispatchEditCommand(target EditCommandTarget, command EditCommand) bool {
	return target.owner == ui && target.widget != nil && ui.byID[ui.focused] == target.widget &&
		target.widget.accessibilityID == target.identity && ui.CurrentEditTarget().Supports(command)
}
