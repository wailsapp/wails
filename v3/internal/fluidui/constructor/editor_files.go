package constructor

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

const (
	followInterval = time.Second
	// followSettle is how soon a change is looked at again before acting on it, so
	// a save seen part way through is not reported as a mistake.
	followSettle = 200 * time.Millisecond
)

var errFileChanged = errors.New("the file changed on disk; press Save to choose which version to keep")

const designChanged = "Another program changed this file since it was loaded. Replace it with your design, or load the file and lose your unsaved edits?"

// fileFollower is what the editor knows of the files around the open project.
type fileFollower struct {
	next         time.Time
	seen, loaded string // stamps of the last look, and of the last reload
	conflict     bool   // the open file differs from the document, which has edits
	onDisk       bool   // the open file has been seen, so its absence means it was deleted
	problem      string // why the files on disk are not being shown
	reloaded     string // says what changed, once the rebuild it causes has finished
}

// ProjectStyle matches what the project draws at run time. Mode is "light" or "dark"
// when the project fixes its appearance, and otherwise "".
func ProjectStyle(project *viewdoc.Project, directory string) (style Style, mode string, err error) {
	settings, err := project.ThemeSettings()
	if err != nil {
		return Style{}, "", err
	}
	family, err := skins.Resolve(os.DirFS(directory), ".", settings.Family)
	if err != nil {
		return Style{}, "", err
	}
	if family, err = settings.Styled(family); err != nil {
		return Style{}, "", err
	}
	return Style{Skin: family.Skin, Light: family.Light, Dark: family.Dark}, fixedMode(settings.Mode), nil
}

// fileStamps describes the files Constructor follows, cheaply enough to compare
// every second. Only these are looked at, because a constructor.json can sit at
// the root of a whole application. Polling works on every platform and sees tools
// that save by rename.
func fileStamps(path string) string {
	directory := filepath.Dir(path)
	files := []string{path, filepath.Join(directory, viewdoc.ViewManifestFile)}
	if viewdoc.IsViewFile(path) {
		files = append(files, viewFilesBeside(path)...)
	}
	for _, folder := range []string{viewdoc.ComponentsDir, skins.ThemesDir} {
		entries, _ := os.ReadDir(filepath.Join(directory, folder))
		for _, entry := range entries {
			files = append(files, filepath.Join(directory, folder, entry.Name()))
		}
	}
	var state strings.Builder
	for _, file := range files {
		if info, err := os.Stat(file); err == nil {
			fmt.Fprintln(&state, file, info.ModTime().UnixNano(), info.Size())
		}
	}
	return state.String()
}

// followFiles reloads what other tools changed, once the files stop changing. A
// drag in progress waits, because a reload replaces the widget being dragged.
func (e *Editor) followFiles(now time.Time) {
	if now.Before(e.files.next) {
		return
	}
	if _, dragging := e.UI.DragState(); dragging {
		return
	}
	e.files.next = now.Add(followInterval)
	e.code.follow()
	current := fileStamps(e.Path)
	switch {
	case current != e.files.seen:
		e.files.seen = current
		e.files.next = now.Add(followSettle)
	case current != e.files.loaded:
		e.files.loaded = current
		e.reloadFiles()
	case e.files.conflict && !e.design().Dirty():
		e.reloadFiles()
	}
}

// reloadFiles reads everything again. What is broken keeps its last good state and
// is named in the status bar until it is fixed; the rest still updates.
func (e *Editor) reloadFiles() {
	e.onDesign(e.reloadDesignFiles)
	e.followComponentFile()
}

func (e *Editor) reloadDesignFiles() {
	e.refreshPicker() // a view may have appeared beside this one
	var reloaded, problems []string
	for _, reload := range []func() (string, error){e.reloadComponents, e.reloadView, e.reloadStyle, e.reloadManifest} {
		what, err := reload()
		if err != nil {
			problems = append(problems, err.Error())
		} else if what != "" {
			reloaded = append(reloaded, what)
		}
	}
	e.files.problem = strings.ReplaceAll(strings.Join(problems, " · "), "\n", " ")
	if len(reloaded) > 0 {
		e.files.reloaded = "Reloaded " + strings.Join(reloaded, ", ")
		// The Inspector is rebuilt, and someone may be typing in it.
		if focus := e.UI.Focused(); strings.HasPrefix(focus, "property:") || strings.HasPrefix(focus, "style:") {
			e.inspectorFocus = focus
		}
	}
}

func (e *Editor) reloadComponents() (string, error) {
	components, err := viewdoc.LoadProjectComponents(os.DirFS(filepath.Dir(e.Path)), ".")
	if err != nil {
		return "", err
	}
	if maps.EqualFunc(components, viewdoc.CurrentProjectComponents(), func(a, b *viewdoc.ProjectComponent) bool { return reflect.DeepEqual(a, b) }) {
		return "", nil
	}
	viewdoc.UseProjectComponents(components)
	e.refresh()
	return "components", nil
}

// reloadView follows the open file. The comparison is with the document's last
// saved form, so Constructor's own writes and mere reformatting change nothing.
func (e *Editor) reloadView() (string, error) {
	e.files.conflict = false
	name := filepath.Base(e.Path)
	data, err := os.ReadFile(e.Path)
	if errors.Is(err, fs.ErrNotExist) {
		if e.files.onDisk {
			return "", fmt.Errorf("%s was deleted from disk: Save writes it again", name)
		}
		return "", nil // a new project, which Save writes for the first time
	}
	if err != nil {
		return "", err
	}
	e.files.onDisk = true
	if e.Document.matchesFile(data) {
		return "", nil
	}
	if e.Document.Dirty() {
		e.files.conflict = true
		return "", fmt.Errorf("%s changed on disk: your unsaved edits are kept, and Save asks before replacing it", name)
	}
	if err := e.reloadDocument(); err != nil {
		return "", fmt.Errorf("%s not reloaded: %w", name, err)
	}
	return name, nil
}

// reloadDocument replaces the document with the file. History starts again,
// because an undo would restore a state that ignores the file's changes.
func (e *Editor) reloadDocument() error {
	next, err := Load(e.Path)
	if err != nil {
		return err
	}
	next.keepPlace(e.Document)
	e.replaceDocument(next)
	if e.OnProjectChange != nil {
		e.OnProjectChange(e.Path)
	}
	return nil
}

func (e *Editor) replaceDocument(next *Document) {
	e.Document = next
	e.attachHeadings()
	e.revision = next.Revision
	e.invalidateSimulation("")
	e.projectWidgetsChanged()
}

// reloadStyle follows the theme family and the appearance the file fixes, both of
// which belong to the canvas: the chrome is the desktop's, or the toolbar's.
func (e *Editor) reloadStyle() (string, error) {
	style, mode, err := ProjectStyle(e.Document.Project, filepath.Dir(e.Path))
	if err != nil {
		return "", err
	}
	if mode == e.fileMode && reflect.DeepEqual(style, e.style) {
		return "", nil
	}
	e.style, e.fileMode = style, mode
	e.wearChrome()
	e.refresh()
	return "theme", nil
}

func (e *Editor) reloadManifest() (string, error) {
	manifest, err := ReadViewManifest(filepath.Dir(e.Path))
	if reflect.DeepEqual(manifest, e.manifest) && fmt.Sprint(err) == fmt.Sprint(e.manifestErr) {
		return "", err
	}
	e.manifest, e.manifestErr = manifest, err
	e.code.askUses()
	e.refresh() // what a control's menu offers depends on it
	return "bindings", err
}

// statusProblem is what is wrong for as long as it stays wrong, which the Status
// messages of ordinary actions must not hide.
func (e *Editor) statusProblem() string {
	if e.canvasErr != nil {
		return strings.TrimPrefix(e.files.problem+" · "+e.canvasErr.Error(), " · ")
	}
	return e.files.problem
}

func (e *Editor) statusLine() string {
	if e.start != nil {
		return "Toolkit: " + e.start.Toolkit
	}
	if problem := e.statusProblem(); problem != "" {
		return problem + " · " + e.Status
	}
	return e.Status
}

// fileChanged reports whether saving would replace something this document has
// not seen. It reads the file, because the last poll may be a second old.
func (e *Editor) fileChanged() bool {
	data, err := os.ReadFile(e.Path)
	return err == nil && !e.Document.matchesFile(data)
}

func (e *Editor) mountFileChangeDialog() error {
	if err := e.add(&fluidui.Widget{ID: "editor:disk-dialog", Kind: fluidui.AlertDialogKind, Text: "File changed on disk", Content: designChanged, AlertDialog: &fluidui.AlertDialogOptions{FooterID: "editor:disk-footer", CancelID: "editor:disk-cancel"}}); err != nil {
		return err
	}
	if err := e.add(&fluidui.Widget{ID: "editor:disk-footer", Parent: "editor:disk-dialog", Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: 420, H: 38}, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8}}); err != nil {
		return err
	}
	for _, button := range []struct{ id, text string }{{"replace", "Replace file"}, {"load", "Load file"}, {"cancel", "Cancel"}} {
		choice := button.id
		if err := e.add(&fluidui.Widget{ID: "editor:disk-" + button.id, Parent: "editor:disk-footer", Kind: fluidui.ButtonKind, Text: button.text, Variant: fluidui.Outline, Bounds: fluidui.Rect{W: 124, H: 34}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.resolveFileChange(choice)
			}
		}}); err != nil {
			return err
		}
	}
	return nil
}

func (e *Editor) askAboutFileChange() {
	e.code.conflict = false
	e.openDiskDialog(designChanged)
}

// openDiskDialog asks which version to keep; the view and the code panel share it.
func (e *Editor) openDiskDialog(question string) {
	e.widgets["editor:disk-dialog"].Content = question
	if err := e.UI.OpenOverlay("editor:disk-dialog"); err != nil {
		e.report(err)
	}
}

func (e *Editor) resolveFileChange(choice string) {
	_ = e.UI.CloseOverlay("editor:disk-dialog")
	defer e.resumeSave(choice)
	if e.code.conflict {
		e.code.conflict = false
		e.resolveCodeChange(choice)
		return
	}
	var err error
	switch choice {
	case "replace":
		err = e.writeProject(e.Path)
	case "load":
		if err = e.reloadDocument(); err == nil {
			e.Status = "Loaded " + filepath.Base(e.Path)
		}
	default:
		return
	}
	if err != nil {
		e.report(err)
	}
	e.reloadFiles()
}

// keepPlace carries the window and selection of the document this replaces, for
// the parts that still exist. The window's root stands in for a lost selection.
func (d *Document) keepPlace(previous *Document) {
	if slices.ContainsFunc(d.Project.Windows, func(w *viewdoc.Window) bool { return w.ID == previous.WindowID }) {
		d.WindowID = previous.WindowID
	}
	d.Select(d.CurrentWindow().Root.ID, false)
	ids := slices.DeleteFunc(previous.SelectedIDs(), func(id string) bool { return id == previous.Selected })
	if previous.Selected != "" {
		ids = append(ids, previous.Selected) // the last selected is primary
	}
	found := false
	for _, id := range ids {
		if n, _ := d.activeNode(id); n != nil {
			d.Select(id, found)
			found = true
		}
	}
}
