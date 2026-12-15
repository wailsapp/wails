package constructor

import (
	"bytes"
	"encoding/json"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// HistoryStep names one available document state. Position is the number of
// edits applied from the beginning of the retained history.
type HistoryStep struct {
	Position int
	Label    string
}

// DocumentHistory is a read-only view of the current undo/redo branch.
type DocumentHistory struct {
	Past, Future []HistoryStep
	Position     int
	Total        int
}

// History returns the available named steps in chronological order. Past
// contains edits already applied; Future contains edits available to redo.
func (d *Document) History() DocumentHistory {
	if d == nil {
		return DocumentHistory{}
	}
	history := DocumentHistory{Position: len(d.undo), Total: len(d.undo) + len(d.redo)}
	for i, step := range d.undo {
		history.Past = append(history.Past, HistoryStep{Position: i + 1, Label: step.label})
	}
	for i := len(d.redo) - 1; i >= 0; i-- {
		history.Future = append(history.Future, HistoryStep{Position: history.Position + len(d.redo) - i, Label: d.redo[i].label})
	}
	return history
}

// TravelHistory moves to a retained history position using the same snapshot
// restoration path as Undo and Redo. It returns false for an invalid position
// or when already at the requested state.
func (d *Document) TravelHistory(position int) bool {
	if d == nil || position < 0 || position > len(d.undo)+len(d.redo) || position == len(d.undo) {
		return false
	}
	for len(d.undo) > position {
		if !d.Undo() {
			return false
		}
	}
	for len(d.undo) < position {
		if !d.Redo() {
			return false
		}
	}
	return true
}

// ReplaceProject puts a whole project in place of the document's as one step of history,
// keeping the selection where the new project still has it.
func (d *Document) ReplaceProject(label string, project *viewdoc.Project) error {
	if err := viewdoc.CheckProject(project); err != nil {
		return err
	}
	data, err := json.Marshal(project)
	if err != nil {
		return err
	}
	return d.edit(label, func(next *Document) error {
		var owned viewdoc.Project
		if err := json.Unmarshal(data, &owned); err != nil {
			return err
		}
		next.Project = &owned
		if n, _ := next.activeNode(next.Selected); n == nil {
			next.WindowID = owned.Windows[0].ID
			next.Selected = owned.Windows[0].Root.ID
			next.Selection = []string{next.Selected}
		}
		return nil
	})
}

// Gesture runs an edit as part of the gesture named key, such as one drag of a field.
// All of a gesture's edits are one step of history, labelled as the first was, and a
// gesture that ends where it began leaves no step at all. EndGesture closes it.
func (d *Document) Gesture(key string, edit func()) {
	revision := d.Revision
	joined := d.gesture == key && len(d.undo) > 0
	edit()
	if d.Revision == revision {
		return
	}
	if joined {
		d.undo = d.undo[:len(d.undo)-1]
	}
	d.gesture = key
	if now, err := json.Marshal(d.Project); err == nil && bytes.Equal(now, d.undo[len(d.undo)-1].data) {
		d.undo = d.undo[:len(d.undo)-1]
		d.gesture = ""
	}
}

// EndGesture closes the open gesture, so that the next edit is a step of its own.
func (d *Document) EndGesture() { d.gesture = "" }
