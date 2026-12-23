package fluidui

import "fmt"

func (t *TreeView) CaptureComponentState() (any, error) { return t.State(), nil }

func (t *TreeView) RestoreComponentState(value any) error {
	state, ok := value.(TreeViewState)
	if !ok {
		return fmt.Errorf("invalid tree state")
	}
	expanded := make(map[string]bool, len(state.Expanded))
	for _, id := range state.Expanded {
		if !t.branch(id) {
			return fmt.Errorf("missing tree branch %q", id)
		}
		expanded[id] = true
	}
	for _, id := range []string{state.Selected, state.Focused} {
		if _, ok := t.nodes[id]; id != "" && !ok {
			return fmt.Errorf("missing tree node %q", id)
		}
	}
	t.expanded, t.selected, t.focused = expanded, state.Selected, state.Focused
	t.refresh()
	t.layout()
	return nil
}

type listTransferState struct{ selected, focused int }

func (l *VirtualList) CaptureComponentState() (any, error) {
	return listTransferState{l.selected, l.focused}, nil
}

func (l *VirtualList) RestoreComponentState(value any) error {
	state, ok := value.(listTransferState)
	if !ok || state.selected >= l.count || state.focused >= l.count {
		return fmt.Errorf("list contents do not match snapshot")
	}
	l.selected, l.focused = state.selected, state.focused
	return nil
}

type gridTransferState struct{ selected, focused string }

func (g *VirtualGrid) CaptureComponentState() (any, error) {
	return gridTransferState{g.selected, g.focused}, nil
}

func (g *VirtualGrid) RestoreComponentState(value any) error {
	state, ok := value.(gridTransferState)
	if !ok {
		return fmt.Errorf("invalid grid state")
	}
	for _, id := range []string{state.selected, state.focused} {
		if _, ok := g.ids[id]; id != "" && !ok {
			return fmt.Errorf("missing grid item %q", id)
		}
	}
	g.selected, g.focused = state.selected, state.focused
	return nil
}

type richTextTransferState struct {
	current    richTextSnapshot
	undo, redo []richTextSnapshot
}

func cloneRichTextHistory(history []richTextSnapshot) []richTextSnapshot {
	return append([]richTextSnapshot(nil), history...)
}

func (e *RichTextEditor) CaptureComponentState() (any, error) {
	return richTextTransferState{e.snapshot(), cloneRichTextHistory(e.history.undo), cloneRichTextHistory(e.history.redo)}, nil
}

func (e *RichTextEditor) RestoreComponentState(value any) error {
	state, ok := value.(richTextTransferState)
	if !ok {
		return fmt.Errorf("invalid rich text state")
	}
	e.cancelComposition()
	e.document = state.current.document
	e.anchor, e.caret, e.typingMarks = state.current.anchor, state.current.caret, state.current.marks
	e.typingAttributes = state.current.attributes
	e.revision++
	e.history = richTextHistory{cloneRichTextHistory(state.undo), cloneRichTextHistory(state.redo)}
	e.dirty, e.hasGoal = true, false
	return nil
}
