package constructor

import (
	"errors"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/syntax"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// The kinds of file New can make, as wails3 edit new names them.
const (
	NewViewFile      = "view"
	NewComponentFile = "component"
	NewThemeFile     = "theme"
)

// ProjectFiles adds to a project what wails3 edit new adds. A host's GoCode offers
// it, because only cmd/constructor can run the CLI, and this keeps the one
// implementation there. New returns the file it made.
type ProjectFiles interface {
	New(view, kind, name string) (string, error)
}

const (
	dataFileMinHeight = 220
	dataFileShare     = .46
	dataFileMinCanvas = 150

	newFileDialog = "editor:add-file-dialog"
	newFileName   = "editor:add-file-name"
	newFileNote   = "editor:add-file-note"
	newFileWidth  = 420
	newFileHeight = 106

	fileBack    = "file:background"
	fileTitle   = "file:title"
	fileSave    = "file:save"
	fileClose   = "file:close"
	fileSource  = "file:source"
	fileMessage = "file:message"

	fileMessageHeight = 60
	fileIndent        = "  "
)

// dataFiles is what the editor holds for making and editing component and theme
// files: the kind the dialog is making, what waits for Tick, and the open panel.
type dataFiles struct {
	kind                string
	pendingFile, nextUp string // a file to open, and a view to switch to
	deleting            string // the component the delete dialog is about
	panel               *filePanel
}

type filePanel struct {
	path, shown string // the file, and its text when last read or written
	discard     bool   // Close has warned about unsaved text
	replace     bool   // Save has warned that the file changed on disk
}

func (e *Editor) projectFiles() ProjectFiles {
	if !e.goCode() {
		return nil
	}
	files, _ := e.Code.(ProjectFiles)
	return files
}

func (e *Editor) mountNewFileDialog() error {
	widgets := []*fluidui.Widget{
		{ID: newFileDialog, Kind: fluidui.DialogKind, Text: "New", Dialog: &fluidui.DialogOptions{ContentID: "editor:add-file-body", FooterID: "editor:add-file-footer", StayOpen: true}},
		{ID: "editor:add-file-body", Parent: newFileDialog, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: newFileWidth, H: newFileHeight}, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(newFileWidth), Height: fluidui.Px(newFileHeight)}},
		{ID: newFileName, Parent: "editor:add-file-body", Kind: fluidui.InputKind, Flex: absolute(0, 0, newFileWidth, 34), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Commit {
				e.createFile()
			}
		}},
		{ID: newFileNote, Parent: "editor:add-file-body", Kind: fluidui.CustomKind, Size: 12, Flex: absolute(0, 44, newFileWidth, 60), Paint: func(r *fluidui.Renderer, b fluidui.Rect) {
			e.paragraph(e.widgets[newFileNote].Text, 12, 400, func() color.NRGBA { return e.Theme.MutedForeground })(r, b)
		}},
		{ID: "editor:add-file-footer", Parent: newFileDialog, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: newFileWidth, H: 38}, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8}},
	}
	for _, button := range []struct {
		id, text string
		variant  fluidui.Variant
		action   func()
	}{
		{"editor:add-file-create", "Create", fluidui.Default, e.createFile},
		{"editor:add-file-cancel", "Cancel", fluidui.Outline, func() { e.report(e.UI.CloseOverlay(newFileDialog)) }},
	} {
		action := button.action
		widgets = append(widgets, &fluidui.Widget{ID: button.id, Parent: "editor:add-file-footer", Kind: fluidui.ButtonKind, Text: button.text, Variant: button.variant, Bounds: fluidui.Rect{W: 104, H: 34}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				action()
			}
		}})
	}
	for _, w := range widgets {
		if err := e.add(w); err != nil {
			return err
		}
	}
	return nil
}

func newFileAdvice(kind string) string {
	switch kind {
	case NewViewFile:
		return "One lowercase word, such as settings. It adds a Go type, so a running application rebuilds. A button shows it with the action open:settings."
	}
	return "Lowercase words joined by hyphens, such as brand. A running application picks it up without a rebuild. Choose it under Look."
}

func (e *Editor) showNewFile(kind string) {
	e.data.kind = kind
	e.widgets[newFileDialog].Text = "New " + kind
	e.widgets[newFileName].Text = ""
	e.widgets[newFileNote].Text = newFileAdvice(kind)
	if err := e.UI.OpenOverlay(newFileDialog); err != nil {
		e.report(err)
		return
	}
	e.reportBuild(e.UI.Focus(newFileName))
}

// createFile keeps the dialog open on a refusal, so the name can be corrected.
func (e *Editor) createFile() {
	files := e.projectFiles()
	if files == nil {
		return
	}
	state := &e.data
	path, err := files.New(e.Path, state.kind, strings.TrimSpace(e.widgets[newFileName].Text))
	if err != nil {
		e.widgets[newFileNote].Text = err.Error()
		e.Status = err.Error()
		return
	}
	e.report(e.UI.CloseOverlay(newFileDialog))
	e.files.next = time.Time{} // the Library follows the files
	e.inspectorDirty = true    // Look and the list of files are read as it is built
	if state.kind == NewViewFile {
		state.nextUp = path
		return
	}
	state.pendingFile = path
	if state.kind == NewThemeFile {
		e.Status = "Created " + filepath.Base(path) + ". Choose it under Look in the Project tab."
	}
}

// tickFiles does the work that must wait for the UI to be between events.
func (e *Editor) tickFiles() bool {
	state := &e.data
	changed := false
	if panel := state.panel; panel != nil && !strings.HasPrefix(panel.path, filepath.Dir(e.Path)+string(filepath.Separator)) {
		e.closeFile()
		changed = true
	}
	if path := state.pendingFile; path != "" {
		state.pendingFile = ""
		e.openDataFile(path)
		changed = true
	}
	if path := state.nextUp; path != "" {
		state.nextUp = ""
		if err := e.OpenProject(path); err != nil {
			e.report(err)
		}
		changed = true
	}
	return changed
}

// openDataFile shows a component or theme file beside the design.
func (e *Editor) openDataFile(path string) {
	if e.code.panel != nil {
		if e.code.dirty() {
			e.Status = "Save or close the method you are editing first"
			return
		}
		e.code.closeCode()
	}
	state := &e.data
	if state.panel != nil {
		if e.fileDirty() {
			e.Status = "Save or close " + filepath.Base(state.panel.path) + " first"
			return
		}
		e.closeFile()
	}
	data, err := os.ReadFile(path)
	if err != nil {
		e.report(err)
		return
	}
	state.panel = &filePanel{path: path, shown: string(data)}
	e.report(e.mountFile())
	e.Status = "Editing " + filepath.Base(path)
}

func (e *Editor) mountFile() error {
	panel := e.data.panel
	host := e.Workspace.ContentID("canvas")
	button := func(id, text string, variant fluidui.Variant, action func()) *fluidui.Widget {
		return &fluidui.Widget{ID: id, Parent: host, Kind: fluidui.ButtonKind, Text: text, Variant: variant, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				action()
			}
		}}
	}
	widgets := []*fluidui.Widget{
		{ID: fileBack, Parent: host, Kind: fluidui.CustomKind, Paint: paintCodeBackground},
		{ID: fileTitle, Parent: host, Kind: fluidui.TextKind, Text: filepath.Base(panel.path), Size: 12, Weight: 600},
		button(fileSave, "Save", fluidui.Default, e.saveFile),
		button(fileClose, "Close", fluidui.Ghost, e.requestCloseFile),
		{ID: fileSource, Parent: host, Kind: fluidui.TextareaKind, Text: panel.shown, FontFamily: fluidui.MonospaceFont, Syntax: syntax.JSON, LineNumbers: true},
		{ID: fileMessage, Parent: host, Kind: fluidui.CustomKind, Paint: e.paintFileMessage},
	}
	for _, w := range widgets {
		if err := e.add(w); err != nil {
			return err
		}
	}
	e.resizeContents()
	e.geometryDirty = true
	return e.UI.Focus(fileSource)
}

// layoutFile places the panel as layoutCode does its own, which it gives way to,
// and returns the height it took from the canvas.
func (e *Editor) layoutFile(b fluidui.Rect) float64 {
	if e.data.panel == nil {
		return 0
	}
	height := max(dataFileMinHeight, min(b.H*dataFileShare, b.H-dataFileMinCanvas))
	top := b.H - height
	place := func(id string, x, y, width, height float64) {
		e.widgets[id].Bounds = fluidui.Rect{X: x, Y: top + y, W: max(0, width), H: max(0, height)}
	}
	place(fileBack, 0, 0, b.W, height)
	const gap, inset = 8, 12
	x := b.W - inset
	for _, id := range []string{fileClose, fileSave} {
		width := e.buttonWidth(e.widgets[id].Text)
		x -= width
		place(id, x, 4, width, 32)
		x -= gap
	}
	place(fileTitle, inset, 10, x-2*inset, 20)
	area := height - codeHeaderHeight - inset
	if e.widgets[fileMessage].Text != "" {
		area -= fileMessageHeight
	}
	place(fileSource, inset, codeHeaderHeight, b.W-2*inset, area)
	place(fileMessage, inset, codeHeaderHeight+area, b.W-2*inset, height-codeHeaderHeight-area)
	return height
}

func (e *Editor) paintFileMessage(r *fluidui.Renderer, b fluidui.Rect) {
	const size, weight, lineHeight = 11, 500, 16
	lines := r.WrapText(e.widgets[fileMessage].Text, b.W, size, weight)
	for i, line := range lines[:min(len(lines), 3)] {
		r.Text(fluidui.Rect{X: b.X, Y: b.Y + 6 + float64(i)*lineHeight, W: b.W, H: lineHeight}, line, size, weight, r.Theme.Destructive, false)
	}
}

func (e *Editor) setFileMessage(text string) {
	if w := e.widgets[fileMessage]; w != nil && w.Text != text {
		w.Text = text
		e.resizeContents()
		e.geometryDirty = true
	}
	if text != "" {
		e.Status = text
	}
}

// checkDataFile says what is wrong with a file's text, in the loader's own words,
// so a mistake is caught before it reaches a running application.
func checkDataFile(path string, data []byte) error {
	file := filepath.Base(path)
	if name, ok := strings.CutSuffix(file, viewdoc.ComponentExtension); ok {
		_, err := viewdoc.ParseProjectComponent(name, data)
		return err
	}
	if name, ok := strings.CutSuffix(file, skins.ThemeExtension); ok {
		_, err := skins.ParseTheme(name, data)
		return err
	}
	return fmt.Errorf("%s is not a component or theme file", file)
}

// saveFile writes the text once it would load. Whatever else changed the file
// since it was read gets one warning.
func (e *Editor) saveFile() {
	panel := e.data.panel
	if panel == nil {
		return
	}
	text := e.widgets[fileSource].Text
	if err := checkDataFile(panel.path, []byte(text)); err != nil {
		e.setFileMessage(err.Error())
		return
	}
	disk, err := os.ReadFile(panel.path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		e.setFileMessage(err.Error())
		return
	}
	if err == nil && string(disk) != panel.shown && !panel.replace {
		panel.replace = true
		e.setFileMessage(filepath.Base(panel.path) + " changed on disk. Press Save again to replace it with this text.")
		return
	}
	if err := replaceFile(panel.path, []byte(text)); err != nil {
		e.setFileMessage(err.Error())
		return
	}
	panel.shown, panel.replace, panel.discard = text, false, false
	e.setFileMessage("")
	e.files.next = time.Time{} // the canvas follows without waiting for the next look
	e.Status = "Saved " + filepath.Base(panel.path)
}

func (e *Editor) fileDirty() bool {
	panel := e.data.panel
	return panel != nil && e.widgets[fileSource].Text != panel.shown
}

func (e *Editor) requestCloseFile() {
	panel := e.data.panel
	if panel == nil {
		return
	}
	if e.fileDirty() && !panel.discard {
		panel.discard = true
		e.setFileMessage("This file has unsaved changes. Save them, or press Close again to discard them.")
		return
	}
	e.closeFile()
}

func (e *Editor) closeFile() {
	for _, id := range []string{fileBack, fileTitle, fileSave, fileClose, fileSource, fileMessage} {
		delete(e.widgets, id)
		e.report(e.UI.Remove(id))
	}
	e.data.panel = nil
	e.resizeContents()
	e.geometryDirty = true
}

// fileKey gives the source field the keys of a text editor.
func (e *Editor) fileKey(key fluidui.Key, mods fluidui.Modifiers) bool {
	if e.data.panel == nil || e.focusedWidget().ID != fileSource {
		return false
	}
	switch {
	case (mods.Meta || mods.Control) && key == fluidui.KeyS:
		e.saveFile()
	case key == fluidui.KeyTab && !mods.Shift:
		e.UI.TextInput(fileIndent)
	case key == fluidui.KeyEnter && !mods.Shift:
		_, caret, _ := e.UI.Selection(fileSource)
		e.UI.TextInput("\n" + nextFileIndent(e.widgets[fileSource].Text, caret))
	default:
		return false
	}
	return true
}

// nextFileIndent is the indent of the line after the one holding the caret.
func nextFileIndent(text string, caret int) string {
	runes := []rune(text)
	before := string(runes[:min(caret, len(runes))])
	line := before[strings.LastIndexByte(before, '\n')+1:]
	indent := line[:len(line)-len(strings.TrimLeft(line, " "))]
	if trimmed := strings.TrimRight(line, " "); strings.HasSuffix(trimmed, "{") || strings.HasSuffix(trimmed, "[") {
		indent += fileIndent
	}
	return indent
}

// dataFilesIn lists the files of a kind in a folder, by name.
func dataFilesIn(folder, extension string) []string {
	entries, _ := os.ReadDir(folder)
	var files []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), extension) {
			files = append(files, filepath.Join(folder, entry.Name()))
		}
	}
	slices.Sort(files)
	return files
}

// projectFileWidgets is the Project tab's way to add to the project and to reach
// what it holds, so none of it needs a terminal.
func (e *Editor) projectFileWidgets(parent string, width float64, y *float64) []*fluidui.Widget {
	if !viewdoc.IsViewFile(e.Path) {
		return nil
	}
	var defs []*fluidui.Widget
	heading := func(id, text string) {
		defs = append(defs, &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.TextKind, Text: text, Size: 12, Weight: 600, Flex: absolute(0, *y, width, 24)})
		*y += 27
	}
	action := func(id, text string, variant fluidui.Variant, run func()) {
		defs = append(defs, &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.ButtonKind, Text: text, Variant: variant, Flex: absolute(0, *y, width, 32), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				run()
			}
		}})
		*y += 38
	}
	folder := filepath.Dir(e.Path)
	heading("settings:files", "Project files")
	if e.projectFiles() != nil {
		action("settings:new-"+NewViewFile, "New view…", fluidui.Outline, func() { e.showNewFile(NewViewFile) })
	}
	if e.componentsAvailable() {
		action("settings:new-"+NewComponentFile, "New component…", fluidui.Outline, e.showComponentWizard)
	}
	if e.projectFiles() != nil {
		action("settings:new-"+NewThemeFile, "New theme…", fluidui.Outline, func() { e.showNewFile(NewThemeFile) })
	}
	for _, path := range dataFilesIn(filepath.Join(folder, viewdoc.ComponentsDir), viewdoc.ComponentExtension) {
		name := strings.TrimSuffix(filepath.Base(path), viewdoc.ComponentExtension)
		action("settings:edit:"+filepath.Base(path), "Edit "+name, fluidui.Ghost, func() { e.editComponentFile(name) })
	}
	for _, path := range dataFilesIn(filepath.Join(folder, skins.ThemesDir), skins.ThemeExtension) {
		name := strings.TrimSuffix(filepath.Base(path), skins.ThemeExtension)
		action("settings:edit:"+filepath.Base(path), "Edit "+name, fluidui.Ghost, func() { e.data.pendingFile = path })
	}
	*y += 8
	return defs
}
