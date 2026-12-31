package constructor

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	deleteDialog = "component:delete-dialog"
	deleteFooter = "component:delete-footer"
	deleteCancel = "component:delete-cancel"
	deleteGo     = "component:delete-go"
)

// componentUse is one file that uses a component.
type componentUse struct {
	path  string
	count int
}

// componentDeletion is what a delete changed on disk, kept on its step of the view's
// history. A file that held nothing afterwards has no after.
type componentDeletion struct {
	name  string
	files []deletedFile
}

type deletedFile struct {
	path          string
	before, after []byte
}

func countUses(root *viewdoc.Node, name string) int {
	count := 0
	root.Walk(func(n *viewdoc.Node) bool {
		if n.Type == name {
			count++
		}
		return true
	})
	return count
}

func countWindowUses(project *viewdoc.Project, name string) int {
	count := 0
	for _, window := range project.Windows {
		count += countUses(window.Root, name)
	}
	return count
}

// componentUses finds everywhere a component is used. A file that cannot be read might
// use it, which is why that is an error and not a file with no uses: deleting on a guess
// is how a view breaks.
func (e *Editor) componentUses(name string) ([]componentUse, error) {
	var uses []componentUse
	open, err := filepath.Abs(e.Path)
	if err != nil {
		return nil, err
	}
	for _, path := range viewFilesBeside(e.Path) {
		var project *viewdoc.Project
		if absolute, err := filepath.Abs(path); err == nil && absolute == open {
			project = e.design().Project
		} else {
			doc, err := Load(path)
			if err != nil {
				return nil, fmt.Errorf("%s cannot be read, so it may use %s: fix it first", filepath.Base(path), name)
			}
			project = doc.Project
		}
		if count := countWindowUses(project, name); count > 0 {
			uses = append(uses, componentUse{path, count})
		}
	}
	for other, component := range viewdoc.CurrentProjectComponents() {
		if other == name {
			continue
		}
		if count := countUses(component.Root, name); count > 0 {
			uses = append(uses, componentUse{e.componentPath(other), count})
		}
	}
	slices.SortFunc(uses, func(a, b componentUse) int { return strings.Compare(a.path, b.path) })
	return uses, nil
}

// deleteBlocked is why a component cannot be deleted now, in words.
func (e *Editor) deleteBlocked(name string, uses []componentUse) string {
	if viewdoc.CurrentProjectComponents()[name] == nil {
		if _, builtIn := viewdoc.Component(name); builtIn {
			return name + " is built into Wails, so it cannot be deleted."
		}
		return "This project has no component " + name + "."
	}
	if c := e.component; c != nil && c.name != name && countUses(c.doc.componentStage(), name) > 0 {
		return c.name + " is open and uses " + name + ": close it first."
	}
	open, _ := filepath.Abs(e.Path)
	for _, use := range uses {
		if path, _ := filepath.Abs(use.path); path == open {
			if e.design().Dirty() {
				return filepath.Base(e.Path) + " uses " + name + " and has unsaved changes: save it first."
			}
			var conflict bool
			e.onDesign(func() { conflict = e.fileChanged() })
			if conflict {
				return filepath.Base(e.Path) + " changed on disk: load or replace it first."
			}
		}
	}
	return ""
}

// usesSentence says where a component is used, by name and how many times.
func usesSentence(uses []componentUse) string {
	total := 0
	var parts []string
	for _, use := range uses {
		total += use.count
		parts = append(parts, fmt.Sprintf("%d in %s", use.count, filepath.Base(use.path)))
	}
	times := "times"
	if total == 1 {
		times = "time"
	}
	return fmt.Sprintf("It is used %d %s: %s.", total, times, strings.Join(parts, ", "))
}

// deleteQuestion is what the confirmation says, before anything happens.
func deleteQuestion(name string, uses []componentUse, unsaved bool) string {
	gone := "Its file leaves views/components."
	if len(uses) == 0 {
		gone = "Nothing uses it. " + gone
	} else {
		gone = usesSentence(uses) + " Those places will go on showing what they show now: each use becomes a plain copy of its controls, which no longer follows the component. " + gone
	}
	if unsaved {
		gone += " Your unsaved changes to it go too."
	}
	return gone + " Undo in Design brings it all back until you close Constructor. After that it cannot be undone here."
}

func (e *Editor) mountDeleteDialog() error {
	widgets := []*fluidui.Widget{
		{ID: deleteDialog, Kind: fluidui.AlertDialogKind, Text: "Delete component", AlertDialog: &fluidui.AlertDialogOptions{FooterID: deleteFooter, CancelID: deleteCancel}},
		{ID: deleteFooter, Parent: deleteDialog, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: 420, H: 38}, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8}},
		{ID: deleteCancel, Parent: deleteFooter, Kind: fluidui.ButtonKind, Text: "Cancel", Variant: fluidui.Outline, Bounds: fluidui.Rect{W: 96, H: 34}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.reportBuild(e.UI.CloseOverlay(deleteDialog))
			}
		}},
		{ID: deleteGo, Parent: deleteFooter, Kind: fluidui.ButtonKind, Text: "Delete", Variant: fluidui.Destructive, Bounds: fluidui.Rect{W: 180, H: 34}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.confirmDelete()
			}
		}},
	}
	for _, w := range widgets {
		if err := e.add(w); err != nil {
			return err
		}
	}
	return nil
}

// askToDeleteComponent is every Delete button. It says what will happen, and does nothing.
func (e *Editor) askToDeleteComponent(name string) {
	dialog, button := e.widgets[deleteDialog], e.widgets[deleteGo]
	uses, err := e.componentUses(name)
	problem := ""
	if err != nil {
		problem = err.Error()
	} else {
		problem = e.deleteBlocked(name, uses)
	}
	dialog.Text = "Delete " + name + "?"
	button.Hidden = problem != ""
	if problem != "" {
		dialog.Text = name + " cannot be deleted yet"
		dialog.Content = problem
	} else {
		c := e.component
		dialog.Content = deleteQuestion(name, uses, c != nil && c.name == name && c.doc.Dirty())
		button.Text = "Delete"
		if len(uses) > 0 {
			button.Text = "Copy into place, delete"
		}
	}
	e.data.deleting = name
	e.reportBuild(e.UI.OpenOverlay(deleteDialog))
}

func (e *Editor) confirmDelete() {
	e.reportBuild(e.UI.CloseOverlay(deleteDialog))
	if err := e.deleteComponent(e.data.deleting, true); err != nil {
		e.Status = err.Error()
	}
}

// inlinedFile is a file with each use of a component replaced by what it stands for.
func inlinedFile(path, name string) (deletedFile, error) {
	before, err := os.ReadFile(path)
	if err != nil {
		return deletedFile{}, err
	}
	var after []byte
	if viewdoc.IsViewFile(path) {
		doc, err := Load(path)
		if err != nil {
			return deletedFile{}, err
		}
		for _, window := range doc.Project.Windows {
			if _, err := viewdoc.CurrentProjectComponents().Inline(window.Root, name); err != nil {
				return deletedFile{}, err
			}
		}
		if after, err = json.MarshalIndent(doc.Project, "", "  "); err != nil {
			return deletedFile{}, err
		}
	} else {
		other := strings.TrimSuffix(filepath.Base(path), viewdoc.ComponentExtension)
		component, err := viewdoc.ParseProjectComponent(other, before)
		if err != nil {
			return deletedFile{}, err
		}
		if _, err := viewdoc.CurrentProjectComponents().Inline(component.Root, name); err != nil {
			return deletedFile{}, err
		}
		if after, err = json.MarshalIndent(component, "", "  "); err != nil {
			return deletedFile{}, err
		}
	}
	return deletedFile{path, before, append(after, '\n')}, nil
}

// deleteComponent takes a component out of the project. Without inline it refuses while
// anything uses it. Every other file is written before the component's goes, so that at
// no moment does a running application read a view naming something that is not there,
// and a failure part way puts back what it had done.
func (e *Editor) deleteComponent(name string, inline bool) error {
	uses, err := e.componentUses(name)
	if err != nil {
		return err
	}
	if problem := e.deleteBlocked(name, uses); problem != "" {
		return errors.New(problem)
	}
	if len(uses) > 0 && !inline {
		return fmt.Errorf("%s Pass inline_uses to replace each use with a copy of its controls", usesSentence(uses))
	}
	path := e.componentPath(name)
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if c := e.component; c != nil && c.name == name {
		e.endComponent()
	}
	deletion := &componentDeletion{name: name}
	open, _ := filepath.Abs(e.Path)
	inOpen := false
	for _, use := range uses {
		if absolute, _ := filepath.Abs(use.path); absolute == open {
			inOpen = true
			continue
		}
		file, err := inlinedFile(use.path, name)
		if err != nil {
			return fmt.Errorf("%s: %w", filepath.Base(use.path), err)
		}
		deletion.files = append(deletion.files, file)
	}
	e.onDesign(func() { err = e.deleteOnDesign(deletion, inOpen, path, data) })
	if err != nil {
		return err
	}
	e.files.next = zeroTime
	if _, err := e.reloadComponents(); err != nil {
		return err
	}
	e.refresh()
	e.Status = "Deleted " + name + ". Undo brings it back."
	return nil
}

// deleteOnDesign is the delete itself, as one step of the view's history.
func (e *Editor) deleteOnDesign(deletion *componentDeletion, inOpen bool, path string, data []byte) error {
	name := deletion.name
	label := "Delete " + name
	var viewBefore []byte
	if inOpen {
		var err error
		if viewBefore, err = os.ReadFile(e.Path); err != nil {
			return err
		}
		err = e.Document.edit(label, func(next *Document) error {
			for _, window := range next.Project.Windows {
				if _, err := viewdoc.CurrentProjectComponents().Inline(window.Root, name); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
	} else if err := e.Document.pushStep(label); err != nil {
		return err
	}
	e.Document.tagLastEdit(deletion)
	failed := func(err error) error {
		deletion.put(true)
		e.Document.Undo()
		e.Document.takeSteps()
		e.Document.dropRedo()
		return err
	}
	if inOpen {
		if err := e.Document.Save(e.Path); err != nil {
			return failed(err)
		}
		after, err := os.ReadFile(e.Path)
		if err != nil {
			return failed(err)
		}
		deletion.files = append(deletion.files, deletedFile{e.Path, viewBefore, after})
	}
	deletion.files = append(deletion.files, deletedFile{path: path, before: data})
	if err := deletion.put(false); err != nil {
		return failed(err)
	}
	return nil
}

// put writes one side of the delete, the component's file last going and first coming
// back. A file something else has changed since is left alone and said to be.
func (d *componentDeletion) put(undone bool) error {
	files := slices.Clone(d.files)
	if undone {
		slices.Reverse(files)
	}
	var left []string
	for _, file := range files {
		want, from := file.after, file.before
		if undone {
			want, from = file.before, file.after
		}
		current, err := os.ReadFile(file.path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			current = nil
		case err != nil:
			return err
		}
		if !bytes.Equal(current, want) && !bytes.Equal(current, from) {
			left = append(left, filepath.Base(file.path))
			continue
		}
		if want == nil {
			if err := os.Remove(file.path); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			continue
		}
		if err := replaceFile(file.path, want); err != nil {
			return err
		}
	}
	if len(left) > 0 {
		return fmt.Errorf("%s changed since, so it was left as it is", strings.Join(left, ", "))
	}
	return nil
}

// reached reports that a file of the delete holds what this side of it wrote.
func (d *componentDeletion) reached(path string, undone bool) bool {
	for _, file := range d.files {
		if file.path != path {
			continue
		}
		want := file.after
		if undone {
			want = file.before
		}
		current, err := os.ReadFile(path)
		return err == nil && bytes.Equal(current, want)
	}
	return false
}

// followDeletion puts the files with the history, when Undo or Redo crosses a delete.
func (e *Editor) followDeletion(deletion *componentDeletion, undone bool) {
	err := deletion.put(undone)
	// Only a view the delete rewrote has just been brought into line with the document.
	// Any other is as unsaved as it was, and calling it saved has the next look at the
	// files load it over the work.
	if deletion.reached(e.Path, undone) {
		e.Document.markSaved()
	}
	if _, reload := e.reloadComponents(); err == nil {
		err = reload
	}
	e.files.next = zeroTime
	e.refresh()
	switch {
	case err != nil:
		e.Status = err.Error()
	case undone:
		e.Status = "Brought back " + deletion.name
	default:
		e.Status = "Deleted " + deletion.name
	}
}

// ShowDeleteComponent asks about deleting a component, for a host's automation.
func (e *Editor) ShowDeleteComponent(name string) { e.askToDeleteComponent(name) }
