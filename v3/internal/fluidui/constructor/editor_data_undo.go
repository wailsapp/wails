package constructor

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// dataEdit is a change the Data tab made to a project's data files, and to what
// wails3 edit sync writes from them: the generated structs, views_gen.go, the
// manifest, and the views a renamed field was changed in. It is kept on a step of the
// view's history, as a configuration edit is, so that Undo and Redo reach it as they
// reach the design. A file that was not there is nil.
type dataEdit struct {
	label         string
	before, after map[string][]byte
}

// dataFolderFiles reads what a change to a data object can write: the views folder's own
// files and its data folder. Nothing in it is large.
func dataFolderFiles(dir string) map[string][]byte {
	files := map[string][]byte{}
	for _, folder := range []string{dir, filepath.Join(dir, dataobject.Folder)} {
		entries, err := os.ReadDir(folder)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.Type().IsRegular() {
				continue
			}
			path := filepath.Join(folder, entry.Name())
			if data, err := os.ReadFile(path); err == nil {
				files[path] = data
			}
		}
	}
	return files
}

// recordData runs change on the project's views folder and makes what it wrote one
// step of history. touchesViews says that it may rewrite view files, as renaming a
// field does: the open view is saved first, because the change reads the file, and
// what it writes there comes into the document without starting its history again.
func (e *Editor) recordData(label string, touchesViews bool, change func(dir string) (viewgen.Change, error)) (viewgen.Change, error) {
	dir := e.dataFolder()
	if dir == "" {
		return viewgen.Change{}, errors.New("data objects live in a views project; open a view file to edit them")
	}
	if touchesViews && e.Document.Dirty() {
		if err := e.SaveProject(e.Path); err != nil {
			return viewgen.Change{}, err
		}
	}
	before := dataFolderFiles(dir)
	done, err := change(dir)
	after := dataFolderFiles(dir)
	edit := &dataEdit{label: label, before: map[string][]byte{}, after: map[string][]byte{}}
	for _, path := range slices.Sorted(maps.Keys(mergeKeys(before, after))) {
		was, had := before[path]
		now, has := after[path]
		if had == has && bytes.Equal(was, now) {
			continue
		}
		edit.before[path], edit.after[path] = was, now
	}
	if len(edit.after) == 0 {
		return done, err
	}
	if err != nil {
		// A change that failed part way, say in the sync after its data file was
		// written, is put back whole, so that trying again starts where it did.
		for path, data := range edit.before {
			if restoreErr := putDataFile(path, data); restoreErr != nil {
				return done, errors.Join(err, restoreErr)
			}
		}
		e.LoadViewManifest(dir)
		return done, err
	}
	e.Document.Record(label, edit)
	if _, viewChanged := edit.after[e.Path]; viewChanged {
		e.adoptViewFile()
	}
	e.LoadViewManifest(dir)
	return done, err
}

func mergeKeys(a, b map[string][]byte) map[string]bool {
	keys := map[string]bool{}
	for key := range a {
		keys[key] = true
	}
	for key := range b {
		keys[key] = true
	}
	return keys
}

// followData puts the data files with the history, when Undo or Redo crosses one of
// the Data tab's edits. Files changed since by something else are all left alone,
// because putting some back would lose that change and leave the rest out of step.
func (e *Editor) followData(edit *dataEdit, undone bool) {
	from, to := edit.after, edit.before
	if !undone {
		from, to = edit.before, edit.after
	}
	for path, want := range from {
		current, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			current = nil
		} else if err != nil {
			e.Status = "Could not reach " + filepath.Base(path) + ": " + err.Error()
			return
		}
		if !bytes.Equal(current, want) {
			e.Status = filepath.Base(path) + " changed since " + edit.label + ", so the data files were left as they are"
			return
		}
	}
	dir := ""
	var written []string
	for _, path := range slices.Sorted(maps.Keys(to)) {
		dir = filepath.Dir(path)
		if filepath.Base(dir) == dataobject.Folder {
			dir = filepath.Dir(dir)
		}
		if err := putDataFile(path, to[path]); err != nil {
			// Half a step is worse than none: what was put back goes as it was.
			for _, done := range written {
				_ = putDataFile(done, from[done])
			}
			e.Status = "Could not " + strings.ToLower(strings.TrimSuffix(verbOf(undone), " ")) + " " + edit.label + ": " + err.Error()
			return
		}
		written = append(written, path)
	}
	if data, changed := to[e.Path]; changed && data != nil {
		e.Document.savedFrom(data)
	}
	e.dataObjects.drafts, e.dataObjects.problems = nil, nil
	if dir != "" {
		e.LoadViewManifest(dir)
	}
	e.inspectorDirty = true
	e.Status = verbOf(undone) + edit.label
}

func verbOf(undone bool) string {
	if undone {
		return "Undid "
	}
	return "Redid "
}

// putDataFile writes a file as it was, or takes it away when it was not there.
func putDataFile(path string, data []byte) error {
	if data == nil {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	return replaceFile(path, data)
}

// adoptViewFile brings into the document what a data change wrote to the open view,
// as one step with that change: the history stays, and the document matches its file.
func (e *Editor) adoptViewFile() {
	next, err := Load(e.Path)
	if err != nil {
		e.Status = filepath.Base(e.Path) + " was changed but could not be read again: " + err.Error()
		return
	}
	e.Document.Project = next.Project
	e.Document.markSaved()
	e.Document.Revision++
}

// savedFrom says that data, a view file's contents, is what the document's file holds.
func (d *Document) savedFrom(data []byte) {
	var project viewdoc.Project
	if json.Unmarshal(data, &project) != nil {
		return
	}
	if saved, err := json.Marshal(project); err == nil {
		d.saved = saved
	}
}

// dataFolder is the views folder of the open view, where its data files live, or
// nothing for a constructor.json project.
func (e *Editor) dataFolder() string {
	if !viewdoc.IsViewFile(e.Path) {
		return ""
	}
	return filepath.Dir(e.Path)
}

// dataChangeStatus says what a change did, and what it takes to see it.
func dataChangeStatus(done string, change viewgen.Change) string {
	status := done
	if change.Why != "" {
		status += ". " + strings.ToUpper(change.Why[:1]) + change.Why[1:]
	}
	if len(change.Problems) > 0 {
		status += ". " + strings.Join(change.Problems, "; ")
	}
	return status
}
