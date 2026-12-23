package fluidui

func (e *RichTextEditor) editCommands() EditCommand {
	var commands EditCommand
	if e.document.Length() > 0 {
		commands |= EditSelectAll
	}
	if e.anchor != e.caret {
		commands |= EditCopy
		if !e.readOnly {
			commands |= EditCut
		}
	}
	if !e.readOnly {
		commands |= EditPaste
		if e.CanUndo() {
			commands |= EditUndo
		}
		if e.CanRedo() {
			commands |= EditRedo
		}
	}
	return commands
}

func (v *MarkdownView) editCommands() EditCommand {
	if v.layout == nil || v.layout.text == "" {
		return 0
	}
	commands := EditSelectAll
	if v.selAnchor != v.selCaret {
		commands |= EditCopy
	}
	return commands
}
