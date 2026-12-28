package fluidui

import "slices"

// textEditorState is the editable-text portion of a component snapshot. It holds
// text, directional selection, undo/redo history and logical scroll offsets.
// It contains no UI, renderer or host resources. IME preedit is not transferred.
// Capture and restore run on the UI goroutine; a snapshot can be restored more
// than once without sharing mutable history between editors.
type textEditorState struct {
	current          textEditSnapshot
	undo, redo       []textEditSnapshot
	scrollX, scrollY float64
	reveal           bool
}

func captureTextEditorState(w *Widget) textEditorState {
	state := textEditorState{current: editSnapshot(w)}
	if history := w.editHistory; history != nil && history.text == w.Text {
		state.undo, state.redo = slices.Clone(history.undo), slices.Clone(history.redo)
	}
	if p := w.textPresentation; p != nil {
		state.scrollX, state.scrollY, state.reveal = p.scrollX, p.scrollY, p.reveal
	}
	return state
}

func (ui *UI) restoreTextEditorState(w *Widget, state textEditorState) {
	w.Text, w.selectionAnchor, w.cursor = state.current.text, state.current.anchor, state.current.caret
	w.editHistory = &textEditHistory{text: w.Text, undo: slices.Clone(state.undo), redo: slices.Clone(state.redo)}
	w.textPresentation = nil
	ui.textEditResetColumn(w)
	if w.Kind != InputOTPKind {
		p := ui.textPresentationFor(w)
		p.scrollX, p.scrollY, p.reveal = state.scrollX, state.scrollY, state.reveal
		p.restoredScroll = true
	}
}
