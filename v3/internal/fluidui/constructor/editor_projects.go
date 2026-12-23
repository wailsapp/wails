package constructor

import (
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"os"
	"path/filepath"
	"strings"
)

func (e *Editor) mountProjectDialogs() error {
	if err := e.add(&fluidui.Widget{ID: "editor:project-dialog", Kind: fluidui.DialogKind, Text: "Project", Content: "Open a saved design or save the current design to a new path.", Dialog: &fluidui.DialogOptions{ContentID: "editor:project-body", FooterID: "editor:project-footer"}, Open: false}); err != nil {
		return err
	}
	if err := e.add(&fluidui.Widget{ID: "editor:project-body", Parent: "editor:project-dialog", Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: 480, H: 194}, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12}}); err != nil {
		return err
	}
	if err := e.add(&fluidui.Widget{ID: "editor:project-path-label", Parent: "editor:project-body", Kind: fluidui.TextKind, Text: "Project file path", Bounds: fluidui.Rect{W: 480, H: 20}}); err != nil {
		return err
	}
	if err := e.add(&fluidui.Widget{ID: "editor:project-path", Parent: "editor:project-body", Kind: fluidui.InputKind, Placeholder: "/path/to/constructor.json", Bounds: fluidui.Rect{W: 480, H: 34}, OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Change || ev.Type == fluidui.Commit {
			e.projectPathDraft = fmt.Sprint(ev.Value)
		}
	}}); err != nil {
		return err
	}
	if err := e.add(&fluidui.Widget{ID: "editor:recent-projects", Parent: "editor:project-body", Kind: fluidui.SelectKind, Placeholder: "Recent projects", Bounds: fluidui.Rect{W: 480, H: 34}, OnEvent: func(ev fluidui.Event) {
		if ev.Type != fluidui.Change {
			return
		}
		e.projectPathDraft = fmt.Sprint(ev.Value)
		e.widgets["editor:project-path"].Text = e.projectPathDraft
	}}); err != nil {
		return err
	}
	if err := e.add(&fluidui.Widget{ID: "editor:folder-projects", Parent: "editor:project-body", Kind: fluidui.SelectKind, Placeholder: "Projects in folder · use Browse to scan", Bounds: fluidui.Rect{W: 480, H: 34}, OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Change {
			e.projectPathDraft = fmt.Sprint(ev.Value)
			e.widgets["editor:project-path"].Text = e.projectPathDraft
		}
	}}); err != nil {
		return err
	}
	if err := e.add(&fluidui.Widget{ID: "editor:project-footer", Parent: "editor:project-dialog", Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: 480, H: 38}, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8}}); err != nil {
		return err
	}
	for _, button := range []struct {
		id, text string
		action   func()
	}{
		{"editor:project-browse", "Browse", e.browseProjects},
		{"editor:project-open", "Open", e.openProjectFromDialog},
		{"editor:project-save-as", "Save As", e.saveAsFromDialog},
		{"editor:project-cancel", "Cancel", func() { _ = e.UI.CloseOverlay("editor:project-dialog") }},
	} {
		if err := e.add(&fluidui.Widget{ID: button.id, Parent: "editor:project-footer", Kind: fluidui.ButtonKind, Text: button.text, Variant: fluidui.Outline, Bounds: fluidui.Rect{W: 104, H: 34}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				button.action()
			}
		}}); err != nil {
			return err
		}
	}

	if err := e.add(&fluidui.Widget{ID: "editor:dirty-dialog", Kind: fluidui.AlertDialogKind, Text: "Unsaved changes", Content: "Save your changes before switching projects?", AlertDialog: &fluidui.AlertDialogOptions{FooterID: "editor:dirty-footer", CancelID: "editor:dirty-cancel"}}); err != nil {
		return err
	}
	if err := e.add(&fluidui.Widget{ID: "editor:dirty-footer", Parent: "editor:dirty-dialog", Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: 420, H: 38}, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8}}); err != nil {
		return err
	}
	for _, button := range []struct{ id, text, choice string }{
		{"editor:dirty-save", "Save all", "save"},
		{"editor:dirty-discard", "Discard", "discard"},
		{"editor:dirty-cancel", "Cancel", "cancel"},
	} {
		choice := button.choice
		if err := e.add(&fluidui.Widget{ID: button.id, Parent: "editor:dirty-footer", Kind: fluidui.ButtonKind, Text: button.text, Variant: fluidui.Outline, Bounds: fluidui.Rect{W: 112, H: 34}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.resolvePendingOpen(choice)
			}
		}}); err != nil {
			return err
		}
	}
	if err := e.add(&fluidui.Widget{ID: "editor:overwrite-dialog", Kind: fluidui.AlertDialogKind, Text: "Replace existing project?", Content: "This file already exists. Replace it with the current design?", AlertDialog: &fluidui.AlertDialogOptions{FooterID: "editor:overwrite-footer", CancelID: "editor:overwrite-cancel"}}); err != nil {
		return err
	}
	if err := e.add(&fluidui.Widget{ID: "editor:overwrite-footer", Parent: "editor:overwrite-dialog", Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: 320, H: 38}, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8}}); err != nil {
		return err
	}
	for _, button := range []struct {
		id, text  string
		overwrite bool
	}{
		{"editor:overwrite-replace", "Replace", true},
		{"editor:overwrite-cancel", "Cancel", false},
	} {
		overwrite := button.overwrite
		if err := e.add(&fluidui.Widget{ID: button.id, Parent: "editor:overwrite-footer", Kind: fluidui.ButtonKind, Text: button.text, Variant: fluidui.Outline, Bounds: fluidui.Rect{W: 112, H: 34}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.resolveSaveAs(overwrite)
			}
		}}); err != nil {
			return err
		}
	}
	return e.mountFileChangeDialog()
}

func (e *Editor) showProjectDialog() {
	e.projectPathDraft = e.Path
	e.widgets["editor:project-path"].Text = e.projectPathDraft
	selectWidget := e.widgets["editor:recent-projects"]
	selectWidget.Options = e.recentOptions()
	selectWidget.Choice = ""
	e.widgets["editor:folder-projects"].Options = nil
	e.widgets["editor:folder-projects"].Choice = ""
	if err := e.UI.OpenOverlay("editor:project-dialog"); err != nil {
		e.report(err)
	}
}

func (e *Editor) browseProjects() {
	path := strings.TrimSpace(e.projectPathDraft)
	if path == "" {
		path = e.Path
	}
	directory := path
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		directory = filepath.Dir(path)
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		e.report(fmt.Errorf("browse Constructor projects: %w", err))
		return
	}
	options := make([]fluidui.SelectOption, 0, min(len(entries), 50))
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".json") {
			continue
		}
		fullPath := filepath.Join(directory, entry.Name())
		if _, err := Load(fullPath); err != nil {
			continue
		}
		options = append(options, fluidui.SelectOption{Value: fullPath, Label: entry.Name()})
		if len(options) == 50 {
			break
		}
	}
	folder := e.widgets["editor:folder-projects"]
	folder.Options = options
	folder.Choice = ""
	if len(options) == 0 {
		folder.Placeholder = "No JSON projects found in " + directory
	} else {
		folder.Placeholder = "Projects in " + directory
	}
	if err := e.UI.Layout(e.bounds); err != nil {
		e.report(err)
	}
}

func (e *Editor) openProjectFromDialog() {
	if err := e.OpenProject(e.projectPathDraft); err != nil {
		e.report(err)
		return
	}
	_ = e.UI.CloseOverlay("editor:project-dialog")
}

func (e *Editor) saveAsFromDialog() {
	err := e.RequestSaveAs(e.projectPathDraft)
	if err != nil && !errors.Is(err, errFileChanged) {
		e.report(err)
		return
	}
	_ = e.UI.CloseOverlay("editor:project-dialog")
	if err != nil {
		e.askAboutFileChange()
	}
}

func (e *Editor) resolveSaveAs(overwrite bool) {
	path := e.pendingSaveAsPath
	if !overwrite {
		e.pendingSaveAsPath = ""
		_ = e.UI.CloseOverlay("editor:overwrite-dialog")
		return
	}
	if err := e.saveProjectAs(path, true); err != nil {
		e.report(err)
		return
	}
	e.pendingSaveAsPath = ""
	_ = e.UI.CloseOverlay("editor:overwrite-dialog")
}

// OpenProject requests a project switch. Dirty documents stay live while the
// user chooses save, discard, or cancel; the replacement is loaded before any
// editor state is changed.
func (e *Editor) OpenProject(path string) error {
	e.toStart = nil // a switch in place of the close the Start screen was waiting for
	path, err := normalizedProjectPath(path)
	if err != nil {
		return err
	}
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		if e.OpenFolder != nil {
			e.OpenFolder(path)
			return nil
		}
		if path = firstProjectView(path); path == "" {
			return errors.New("no view files in that folder")
		}
	}
	if current, err := normalizedProjectPath(e.Path); err == nil && current == path {
		return nil
	}
	if e.Unsaved() {
		e.pendingOpenPath, e.pendingClose = path, false
		return e.askAboutUnsaved("Save your changes before switching projects?")
	}
	return e.openProjectNow(path)
}

func (e *Editor) askAboutUnsaved(question string) error {
	e.widgets["editor:dirty-dialog"].Content = question
	return e.UI.OpenOverlay("editor:dirty-dialog")
}

// RequestClose is the window being asked to close. A document with unsaved
// changes stays open while the user chooses; Closing reports the outcome.
func (e *Editor) RequestClose() {
	e.toStart = nil // GoToStart sets it again once it has asked
	if !e.Unsaved() {
		e.closing = true
		return
	}
	e.pendingOpenPath, e.pendingClose = "", true
	_ = e.UI.CloseOverlay("editor:disk-dialog")
	e.report(e.askAboutUnsaved(strings.TrimSpace("Save your changes before closing? " + e.console.closeNotice())))
}

// Closing reports that the window may now close.
func (e *Editor) Closing() bool { return e.closing }

func (e *Editor) openProjectNow(path string) error {
	next, err := Load(path)
	if err != nil {
		return fmt.Errorf("open Constructor project: %w", err)
	}
	e.endComponent() // it belongs to the project being left
	leaving := e.frameKey()
	e.replaceDocument(next)
	e.SetPath(path)
	if e.frameKey() != leaving {
		e.leaveRuns()
	}
	if e.FollowFiles {
		e.reloadFiles()
		e.files.reloaded = ""
	}
	e.stageForProject()
	e.leaveEmptyCode()
	e.Status = "Opened " + path
	if err := e.rememberProject(path); err != nil {
		e.Status += " · recent list not updated: " + err.Error()
	}
	if e.OnProjectChange != nil {
		e.OnProjectChange(path)
	}
	e.tour.projectOpened()
	return nil
}

func (e *Editor) resolvePendingOpen(choice string) {
	path, closing := e.pendingOpenPath, e.pendingClose
	if choice == "cancel" {
		e.pendingOpenPath, e.pendingClose, e.toStart = "", false, nil
		_ = e.UI.CloseOverlay("editor:dirty-dialog")
		return
	}
	if choice == "save" && !e.saveEverything() {
		return
	}
	if choice != "save" && choice != "discard" {
		return
	}
	if closing {
		e.pendingClose, e.closing = false, true
		_ = e.UI.CloseOverlay("editor:dirty-dialog")
		return
	}
	if err := e.openProjectNow(path); err != nil {
		e.report(err)
		// The current document, path, and dirty prompt are retained so the user
		// can choose another action after a missing or invalid project.
		return
	}
	if e.code.panel != nil {
		e.code.closeAll() // Save left nothing unsaved in them; Discard meant what it said
	}
	e.pendingOpenPath = ""
	_ = e.UI.CloseOverlay("editor:dirty-dialog")
}

// saveEverything is the dialog's Save all, and the same save as everywhere else. What
// cannot be saved keeps the dialog open and says why, because going on would lose it.
// When another program changed a file both versions are still whole, and which to keep
// comes first: the close or switch waits to be asked for again.
func (e *Editor) saveEverything() bool {
	outcome := e.saveParts()
	if outcome.conflict() {
		e.pendingOpenPath, e.pendingClose, e.toStart = "", false, nil
		_ = e.UI.CloseOverlay("editor:dirty-dialog")
		if outcome.designConflict {
			e.saveResumes = outcome.codeConflict
			e.askAboutFileChange()
		} else {
			e.code.askAboutChange()
		}
		return false
	}
	if failure := outcome.failure(); failure != "" {
		e.widgets["editor:dirty-dialog"].Content = failure
		e.geometryDirty = true
		e.Status = strings.TrimPrefix(outcome.saved()+" · "+failure, " · ")
		return false
	}
	return true
}

// SaveProject writes the current document and records the active path after a
// successful atomic save. It refuses to replace the open file if something else
// has changed it since.
func (e *Editor) SaveProject(path string) error {
	normalized, err := normalizedProjectPath(path)
	if err != nil {
		return err
	}
	if current, err := normalizedProjectPath(e.Path); err == nil && current == normalized && e.fileChanged() {
		return errFileChanged
	}
	return e.writeProject(normalized)
}

func (e *Editor) writeProject(path string) error {
	path, err := normalizedProjectPath(path)
	if err != nil {
		return err
	}
	current, currentErr := normalizedProjectPath(e.Path)
	changed := currentErr != nil || current != path
	if err := e.Document.Save(path); err != nil {
		return err
	}
	e.SetPath(path)
	e.Status = "Saved " + path
	if err := e.rememberProject(path); err != nil {
		e.Status += " · recent list not updated: " + err.Error()
	}
	if changed && e.OnProjectChange != nil {
		e.OnProjectChange(path)
	}
	return nil
}

// SaveProjectAs only changes the active path after the new file has been
// written successfully. Document.Save preserves unknown project fields.
func (e *Editor) SaveProjectAs(path string) error {
	return e.saveProjectAs(path, false)
}

// RequestSaveAs asks before replacing a different existing project. New paths
// and the current active path can be saved without a confirmation step.
func (e *Editor) RequestSaveAs(path string) error {
	normalized, err := normalizedProjectPath(path)
	if err != nil {
		return err
	}
	current, currentErr := normalizedProjectPath(e.Path)
	if currentErr == nil && current == normalized {
		return e.SaveProjectAs(normalized)
	}
	if _, err := os.Stat(normalized); err == nil {
		e.pendingSaveAsPath = normalized
		return e.UI.OpenOverlay("editor:overwrite-dialog")
	}
	return e.SaveProjectAs(normalized)
}

func (e *Editor) saveProjectAs(path string, overwrite bool) error {
	path, err := normalizedProjectPath(path)
	if err != nil {
		return err
	}
	current, currentErr := normalizedProjectPath(e.Path)
	if !overwrite && (currentErr != nil || current != path) {
		if _, statErr := os.Stat(path); statErr == nil {
			return fmt.Errorf("Save As target already exists")
		}
	}
	return e.SaveProject(path)
}

// SetRecentProjectsFile switches the recent-project preference file. This is
// useful to embed the editor with an application-owned configuration location.
func (e *Editor) SetRecentProjectsFile(path string) error {
	projects, err := ReadRecentProjects(path)
	if err != nil {
		return err
	}
	e.RecentProjectsFile = path
	e.RecentProjects = projects
	return nil
}

// RecordCurrentProject adds the active path to the persisted recent list. Hosts
// call this after successfully loading a project at launch.
func (e *Editor) RecordCurrentProject() error {
	return e.rememberProject(e.Path)
}

// recentOptions is the recent list for a menu, without what has gone. An entry stays
// in the file, because a folder on a disk that is not plugged in comes back.
func (e *Editor) recentOptions() []fluidui.SelectOption {
	options := make([]fluidui.SelectOption, 0, len(e.RecentProjects))
	for _, recent := range e.RecentProjects {
		if !recentFolderGone(recent) {
			options = append(options, fluidui.SelectOption{Value: recent, Label: filepath.Base(recent) + " · " + recent})
		}
	}
	return options
}

func (e *Editor) rememberProject(path string) error {
	// Nothing in the temporary folder is a project the person will come back to, and a
	// test run by hand puts its projects there.
	if e.isPreviewCopy(path) || e.RecentProjectsFile == userRecentProjectsFile() && inTemporaryFolder(path) {
		return nil
	}
	// A tutorial's practice project is found under Tutorials, not among their own.
	if strings.Contains(filepath.ToSlash(path), "/"+tutorialFolder+"/") {
		return nil
	}
	e.RecentProjects = prependRecentProject(e.RecentProjects, recentEntry(path))
	err := WriteRecentProjects(e.RecentProjectsFile, e.RecentProjects)
	if widget := e.widgets["editor:recent-projects"]; widget != nil {
		widget.Options = e.recentOptions()
	}
	return err
}

func (e *Editor) projectWidgetsChanged() {
	e.refreshPicker()
	e.refresh()
}

// viewChoice marks a picker value as a view file rather than a window of the open
// one. Window IDs cannot hold it: they are identifiers.
const viewChoice = "view:"

// refreshPicker lists the open file's windows, then the views beside it.
func (e *Editor) refreshPicker() {
	window := e.widgets["editor:window"]
	if window == nil || e.stage == stageComponent {
		return
	}
	options := make([]fluidui.SelectOption, 0, len(e.Document.Project.Windows))
	for _, w := range e.Document.Project.Windows {
		options = append(options, fluidui.SelectOption{Value: w.ID, Label: e.windowLabel(w)})
	}
	for _, path := range e.otherViews() {
		options = append(options, fluidui.SelectOption{Value: viewChoice + path, Label: filepath.Base(path)})
	}
	window.Options = options
	window.Choice = e.Document.WindowID
	// With nothing else to go to there is nothing to choose: it says what is open.
	window.Kind, window.Text = fluidui.SelectKind, ""
	if len(options) == 1 {
		window.Kind, window.Text = fluidui.TextKind, options[0].Label
		window.Size, window.Weight = 13, 600
	}
}

// windowLabel names a window and, when the list also holds view files, the file
// it is in: a title alone beside file names reads as a different kind of thing.
func (e *Editor) windowLabel(w *viewdoc.Window) string {
	if !viewdoc.IsViewFile(e.Path) || w.Title != "" && len(e.otherViews()) == 0 {
		return w.Title
	}
	file := filepath.Base(e.Path)
	if w.Title == "" {
		return file
	}
	return w.Title + " · " + file
}

// otherViews lists the view files sharing a folder with the open one.
func (e *Editor) otherViews() []string {
	if !viewdoc.IsViewFile(e.Path) {
		return nil
	}
	var views []string
	for _, path := range viewFilesBeside(e.Path) {
		if filepath.Base(path) != filepath.Base(e.Path) {
			views = append(views, path)
		}
	}
	return views
}

func viewFilesBeside(path string) []string {
	directory := filepath.Dir(path)
	entries, _ := os.ReadDir(directory)
	var views []string
	for _, entry := range entries {
		if !entry.IsDir() && viewdoc.IsViewFile(entry.Name()) {
			views = append(views, filepath.Join(directory, entry.Name()))
		}
	}
	return views
}

func (e *Editor) pick(choice string) {
	if path, ok := strings.CutPrefix(choice, viewChoice); ok {
		if err := e.OpenProject(path); err != nil {
			e.report(err)
		}
		return
	}
	e.Document.WindowID = choice
	e.Document.Select(e.Document.CurrentWindow().Root.ID, false)
	e.refresh()
}

func normalizedProjectPath(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", fmt.Errorf("project path cannot be empty")
	}
	if path == "~" || strings.HasPrefix(path, "~/") || strings.HasPrefix(path, "~\\") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		path = filepath.Join(home, strings.TrimLeft(path[1:], `/\\`))
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.Clean(absolute), nil
}

// leaveRuns puts away what the Console and the Timeline hold of the project being left:
// its output and what it made, and its recording. Left showing, they spoke for the next
// project, and a second tour found Package done without packaging anything.
func (e *Editor) leaveRuns() {
	c := &e.console
	if c.job == nil {
		e.console.clearAll()
		c.headline, c.result, c.reported, c.made, c.issues = consoleIdle, "", "", nil, nil
	}
	e.clearState()
	t := &e.timeline
	if t.log != nil || t.filter != "" {
		e.timeline.clearTimeline()
		if w := e.widgets["editor:timeline-filter"]; w != nil {
			w.Text = ""
		}
		e.timeline.setFilter(t.kind, "")
	}
}
