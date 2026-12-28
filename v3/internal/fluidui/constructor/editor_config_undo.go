package constructor

import (
	"bytes"
	"os"
)

// configEdit is a change Deploy made to the project's configuration file. It is kept on
// a step of the view's history, so that Undo and Redo reach it as they reach the design.
type configEdit struct {
	path, label   string
	before, after []byte
}

// recordConfig runs write, which changes the configuration file at path, and makes what
// it changed a step of history. A file that was not there has nothing to go back to,
// and is written without one.
func (e *Editor) recordConfig(label, path string, write func() error) error {
	before, err := os.ReadFile(path)
	if err != nil || e.Document == nil {
		return write()
	}
	if err := write(); err != nil {
		return err
	}
	after, err := os.ReadFile(path)
	if err != nil || bytes.Equal(before, after) {
		return nil
	}
	e.Document.Record(label, &configEdit{path: path, label: label, before: before, after: after})
	return nil
}

// followConfig puts the file with the history, when Undo or Redo crosses one of its
// edits. A file changed since by something else is left alone, because putting it back
// would lose that change.
func (e *Editor) followConfig(edit *configEdit, undone bool) {
	from, to := edit.after, edit.before
	if !undone {
		from, to = edit.before, edit.after
	}
	name := configName(edit.path)
	current, err := os.ReadFile(edit.path)
	switch {
	case err != nil:
		e.Status = "Could not reach " + name + ": " + err.Error()
		return
	case bytes.Equal(current, to):
		return
	case !bytes.Equal(current, from):
		e.Status = name + " changed since " + edit.label + ", so it was left as it is"
		return
	}
	if err := replaceFile(edit.path, to); err != nil {
		e.report(err)
		return
	}
	e.deployDirty, e.targets.dirty = true, true
	verb := "Undid "
	if !undone {
		verb = "Redid "
	}
	e.Status = verb + edit.label + " in " + name
}
