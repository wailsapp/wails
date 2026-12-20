package constructor

import (
	"errors"
	"fmt"
	"image/color"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/workspaces"
	"github.com/wailsapp/wails/v3/internal/modulename"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

const (
	newProjectDialogID = "editor:new-project-dialog"
	folderDialogID     = "editor:folder-dialog"
	newProjectWidth    = 460 // the form's
	newProjectHeight   = 344
	// The template is pictured to the left of the form, in the look chosen.
	newProjectPictureWide = 320
	newProjectPictureTall = 200
	newProjectFormX       = newProjectPictureWide + 24
	newProjectBodyWide    = newProjectFormX + newProjectWidth
	maxOutputLines        = 400
	maxFolderRows         = 200
)

// ProjectRequest is what the New Project dialog asks the host to create.
type ProjectRequest struct {
	Name, Folder, Template, Look string
	Git                          bool
}

// Path is the folder the project will occupy.
func (p ProjectRequest) Path() string {
	return filepath.Join(p.Folder, ProjectFolderName(p.Name))
}

var unsafeFolderName = regexp.MustCompile(`[^a-zA-Z0-9_.-]`)

// ProjectFolderName is the folder wails3 init makes for a name, which sanitises it.
func ProjectFolderName(name string) string {
	return unsafeFolderName.ReplaceAllString(strings.TrimSpace(name), "_")
}

type newProjectDialog struct {
	ProjectRequest
	problem string
	stage   int // index of the stage in progress, or -1 before the first
	output  []string
	failed  bool
	pick    func(string) // what the folder dialog is choosing for
	browsed string       // the folder it is showing
}

func (e *Editor) mountNewProjectDialog() error {
	field := func(id, label string, y float64) []*fluidui.Widget {
		return []*fluidui.Widget{{ID: id + "-label", Parent: "editor:new-form", Kind: fluidui.TextKind, Text: label, Size: 12, Weight: 500, Flex: absolute(0, y, newProjectWidth, 18)}}
	}
	input := func(id string, y, width float64, apply func(string)) *fluidui.Widget {
		return &fluidui.Widget{ID: id, Parent: "editor:new-form", Kind: fluidui.InputKind, Flex: absolute(0, y, width, 34), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Change || ev.Type == fluidui.Commit {
				apply(fmt.Sprint(ev.Value))
				e.validateNewProject()
			}
		}}
	}
	choice := func(id string, x, y float64, options []fluidui.SelectOption, apply func(string)) *fluidui.Widget {
		return &fluidui.Widget{ID: id, Parent: "editor:new-form", Kind: fluidui.SelectKind, Options: options, Flex: absolute(x, y, newProjectWidth/2-6, 34), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Change {
				apply(fmt.Sprint(ev.Value))
			}
		}}
	}
	dialog := &e.start.dialog
	templates := make([]fluidui.SelectOption, 0, len(e.start.Templates))
	for _, template := range e.start.Templates {
		if template.Tutorial {
			continue // a practice project is made by starting its tutorial
		}
		templates = append(templates, fluidui.SelectOption{Value: template.Name, Label: template.Title})
	}
	looks := []fluidui.SelectOption{{Value: skins.Borealis, Label: "Borealis"}, {Value: skins.Australis, Label: "Australis"}}
	widgets := []*fluidui.Widget{
		{ID: newProjectDialogID, Kind: fluidui.DialogKind, Text: "New project", Dialog: &fluidui.DialogOptions{ContentID: "editor:new-body", FooterID: "editor:new-footer", StayOpen: true},
			Flex: &fluidui.FlexStyle{Width: fluidui.Px(newProjectBodyWide + 50), MaxWidth: fluidui.Px(newProjectBodyWide + 50)}},
		{ID: "editor:new-body", Parent: newProjectDialogID, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: newProjectBodyWide, H: newProjectHeight}, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(newProjectBodyWide), Height: fluidui.Px(newProjectHeight)}},
		{ID: "editor:new-caption", Parent: "editor:new-body", Kind: fluidui.TextKind, Size: 12, Tone: fluidui.ToneMuted, Inert: true, Flex: absolute(0, newProjectPictureTall+10, newProjectPictureWide, 40)},
		{ID: "editor:new-form", Parent: "editor:new-body", Kind: fluidui.FlexKind, Flex: absolute(newProjectFormX, 0, newProjectWidth, newProjectHeight)},
		{ID: "editor:new-progress", Parent: "editor:new-body", Kind: fluidui.FlexKind, Hidden: true, Flex: absolute(newProjectFormX, 0, newProjectWidth, newProjectHeight)},
	}
	widgets = append(widgets, field("editor:new-name", "Name", 0)...)
	widgets = append(widgets, input("editor:new-name", 20, newProjectWidth, func(value string) { dialog.Name = value }))
	widgets = append(widgets, field("editor:new-folder", "Folder", 62)...)
	widgets = append(widgets,
		input("editor:new-folder", 82, newProjectWidth-102, func(value string) { dialog.Folder = value }),
		&fluidui.Widget{ID: "editor:new-browse", Parent: "editor:new-form", Kind: fluidui.ButtonKind, Text: "Browse…", Variant: fluidui.Outline, Flex: absolute(newProjectWidth-94, 82, 94, 34), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.showFolderDialog(dialog.Folder, func(path string) {
					dialog.Folder = path
					e.widgets["editor:new-folder"].Text = path
					e.validateNewProject()
				})
			}
		}},
		&fluidui.Widget{ID: "editor:new-path", Parent: "editor:new-form", Kind: fluidui.CustomKind, Size: 12, Flex: absolute(0, 122, newProjectWidth, 56), Paint: func(r *fluidui.Renderer, b fluidui.Rect) {
			e.paragraph(e.widgets["editor:new-path"].Text, 12, 400, func() color.NRGBA { return e.Theme.MutedForeground })(r, b)
		}},
	)
	widgets = append(widgets, field("editor:new-template", "Template", 182)...)
	widgets = append(widgets, &fluidui.Widget{ID: "editor:new-look-label", Parent: "editor:new-form", Kind: fluidui.TextKind, Text: "Look", Size: 12, Weight: 500, Flex: absolute(newProjectWidth/2+6, 182, newProjectWidth/2-6, 18)})
	widgets = append(widgets,
		choice("editor:new-template", 0, 202, templates, func(value string) {
			dialog.Template = value
			if index := slices.IndexFunc(e.start.Templates, func(template StartTemplate) bool { return template.Name == value }); index >= 0 {
				e.start.selected = index
			}
			e.showDialogPicture()
		}),
		choice("editor:new-look", newProjectWidth/2+6, 202, looks, func(value string) {
			dialog.Look = value
			e.showDialogPicture()
		}),
		&fluidui.Widget{ID: "editor:new-git-row", Parent: "editor:new-form", Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Position: fluidui.Absolute, Top: fluidui.Px(250), Left: fluidui.Px(0), Width: fluidui.Px(newProjectWidth), Height: fluidui.Px(24), Direction: fluidui.Row, AlignItems: fluidui.AlignCenter, Gap: 8}},
		&fluidui.Widget{ID: "editor:new-git", Parent: "editor:new-git-row", Kind: fluidui.CheckboxKind, Checked: true, Flex: &fluidui.FlexStyle{NoShrink: true}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Change {
				dialog.Git, _ = ev.Value.(bool)
			}
		}},
		fluidui.Element{Widget: &fluidui.Widget{ID: "editor:new-git-label", Parent: "editor:new-git-row", Kind: fluidui.LabelKind, Text: "Start a Git repository"}}.For("editor:new-git").Widget,
		&fluidui.Widget{ID: "editor:new-problem", Parent: "editor:new-form", Kind: fluidui.CustomKind, Size: 12, Flex: absolute(0, 282, newProjectWidth, 54), Paint: func(r *fluidui.Renderer, b fluidui.Rect) {
			e.paragraph(dialog.problem, 12, 500, func() color.NRGBA { return e.Theme.Destructive })(r, b)
		}},
		&fluidui.Widget{ID: "editor:new-output", Parent: "editor:new-progress", Kind: fluidui.TextareaKind, ReadOnly: true, Size: 12, Flex: absolute(0, 124, newProjectWidth, newProjectHeight-124)},
		&fluidui.Widget{ID: "editor:new-footer", Parent: newProjectDialogID, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: newProjectBodyWide, H: 38}, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8}},
	)
	for i := range e.start.Stages {
		widgets = append(widgets,
			&fluidui.Widget{ID: fmt.Sprintf("editor:new-mark:%d", i), Parent: "editor:new-progress", Kind: fluidui.TextKind, Size: 13, Flex: absolute(0, float64(i)*24, 20, 22)},
			&fluidui.Widget{ID: fmt.Sprintf("editor:new-stage:%d", i), Parent: "editor:new-progress", Kind: fluidui.TextKind, Size: 13, Flex: absolute(22, float64(i)*24, newProjectWidth-22, 22)})
	}
	for _, button := range []struct {
		id, text string
		width    float64
		variant  fluidui.Variant
		action   func()
	}{
		{"editor:new-create", "Create project", 132, fluidui.Default, e.createProject},
		{"editor:new-retry", "Retry", 104, fluidui.Default, e.retryProject},
		{"editor:new-cancel", "Cancel", 104, fluidui.Outline, e.closeNewProject},
	} {
		action := button.action
		widgets = append(widgets, &fluidui.Widget{ID: button.id, Parent: "editor:new-footer", Kind: fluidui.ButtonKind, Text: button.text, Variant: button.variant, Bounds: fluidui.Rect{W: button.width, H: 34}, OnEvent: func(ev fluidui.Event) {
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

func (e *Editor) showNewProjectDialog() {
	dialog := &e.start.dialog
	template := e.start.Templates[e.start.selected]
	dialog.Template = template.Name
	if dialog.Look == "" {
		dialog.Look = startLook
	}
	dialog.Git = e.widgets["editor:new-git"].Checked
	if dialog.Folder == "" {
		dialog.Folder = e.start.Folder
	}
	e.widgets["editor:new-name"].Text = dialog.Name
	e.widgets["editor:new-folder"].Text = dialog.Folder
	e.widgets["editor:new-template"].Choice = dialog.Template
	e.widgets["editor:new-look"].Choice = dialog.Look
	e.showNewProjectForm()
	e.validateNewProject()
	e.showDialogPicture()
	if err := e.UI.OpenOverlay(newProjectDialogID); err != nil {
		e.report(err)
	}
}

// showDialogPicture pictures the template chosen in the look chosen, so that what the
// dialog will make can be seen before it is made.
func (e *Editor) showDialogPicture() {
	template, look := e.start.Templates[e.start.selected], e.start.dialog.Look
	name := look
	for _, option := range e.widgets["editor:new-look"].Options {
		if option.Value == look {
			name = option.Label
		}
	}
	caption := e.widgets["editor:new-caption"]
	caption.Text = fmt.Sprintf("Picture of %s in %s", template.Title, name)
	at := fluidui.Rect{W: newProjectPictureWide, H: newProjectPictureTall}
	if err := e.mountStartPicture("editor:new-picture", "editor:new-body", template, look, at); err != nil {
		caption.Text = template.Title + " cannot be shown: " + err.Error()
	}
}

func (e *Editor) showNewProjectForm() {
	e.widgets[newProjectDialogID].Text = "New project"
	e.widgets["editor:new-form"].Hidden = false
	e.widgets["editor:new-progress"].Hidden = true
	e.widgets["editor:new-create"].Hidden = false
	e.widgets["editor:new-retry"].Hidden = true
	e.widgets["editor:new-cancel"].Hidden = false
	e.widgets["editor:new-cancel"].Text = "Cancel"
}

// validateNewProject says what is wrong as it is typed, and resolves what the
// dialog will create.
func (e *Editor) validateNewProject() {
	dialog := &e.start.dialog
	dialog.problem = dialog.ProjectRequest.problem(e.start.Toolkit)
	e.widgets["editor:new-problem"].Text = dialog.problem
	e.widgets["editor:new-create"].Disabled = dialog.problem != ""
	path := ""
	if strings.TrimSpace(dialog.Name) != "" && dialog.Folder != "" {
		path = "Creates " + dialog.Path()
	}
	e.widgets["editor:new-path"].Text = path
}

// problem is the first thing that stops the project being created.
func (p ProjectRequest) problem(toolkit string) string {
	name := strings.TrimSpace(p.Name)
	switch {
	case name == "":
		return "Give the project a name."
	case strings.HasPrefix(name, "."):
		return "A project name cannot start with a dot."
	case strings.Trim(ProjectFolderName(name), "_.-") == "":
		return "A project name needs a letter or a number."
	}
	if err := modulename.Check(modulename.FromName(name)); err != nil {
		return err.Error() + "."
	}
	switch {
	case strings.TrimSpace(p.Folder) == "":
		return "Choose a folder."
	case !filepath.IsAbs(p.Folder):
		return "Give the folder as a full path."
	}
	path := p.Path()
	if toolkit != "" && insideFolder(path, toolkit) {
		return fmt.Sprintf("%s is inside the toolkit checkout. Choose a folder outside %s.", path, toolkit)
	}
	// Retry empties the folder, which is only safe if it is known to hold nothing
	// but the failed attempt, so a folder that cannot be looked at stops here.
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrPermission) {
		return noPermission(p.Folder)
	}
	if err != nil {
		return ""
	}
	if !info.IsDir() {
		return path + " is a file."
	}
	entries, err := os.ReadDir(path)
	if errors.Is(err, fs.ErrPermission) {
		return noPermission(path)
	}
	if err != nil || len(entries) > 0 {
		return path + " already has files in it. Choose another name or folder."
	}
	return ""
}

func noPermission(folder string) string {
	return "You do not have permission to use " + folder + ". Choose another folder."
}

func (e *Editor) createProject() {
	dialog := &e.start.dialog
	e.validateNewProject()
	if dialog.problem != "" {
		return
	}
	dialog.Name = strings.TrimSpace(dialog.Name)
	e.beginCreate()
	request := dialog.ProjectRequest
	e.start.creating = &request
}

// closeNewProject takes a failed attempt with it, so that the same name is not
// then refused for the folder the failure left behind.
func (e *Editor) closeNewProject() {
	dialog := &e.start.dialog
	if dialog.failed && e.start.OnAbandon != nil {
		e.start.OnAbandon(dialog.ProjectRequest)
	}
	dialog.failed = false
	e.report(e.UI.CloseOverlay(newProjectDialogID))
}

func (e *Editor) retryProject() {
	e.beginCreate()
	e.start.OnRetry(e.start.dialog.ProjectRequest)
}

// beginCreate turns the dialog into a progress report.
func (e *Editor) beginCreate() {
	dialog := &e.start.dialog
	dialog.stage, dialog.failed, dialog.output = -1, false, nil
	e.widgets["editor:new-form"].Hidden = true
	e.widgets["editor:new-progress"].Hidden = false
	e.widgets["editor:new-create"].Hidden = true
	e.widgets["editor:new-retry"].Hidden = true
	e.widgets["editor:new-cancel"].Hidden = true
	e.widgets[newProjectDialogID].Text = "Creating " + dialog.Name
	e.showCreateProgress()
	e.reportBuild(e.UI.Layout(e.bounds))
}

// CreateProgress adds output from the running command.
func (e *Editor) CreateProgress(lines []string) {
	if e.start == nil || len(lines) == 0 {
		return
	}
	dialog := &e.start.dialog
	for _, line := range lines {
		for i, stage := range e.start.Stages {
			if i > dialog.stage && strings.Contains(line, stage) {
				dialog.stage = i
			}
		}
	}
	dialog.output = append(dialog.output, lines...)
	if extra := len(dialog.output) - maxOutputLines; extra > 0 {
		dialog.output = dialog.output[extra:]
	}
	e.showCreateProgress()
}

// CreateFailed shows why, and offers another go.
func (e *Editor) CreateFailed(err error) {
	if e.start == nil {
		return
	}
	dialog := &e.start.dialog
	dialog.failed = true
	// The command has already said why. Its exit status adds nothing to that.
	if len(dialog.output) == 0 || !strings.HasPrefix(err.Error(), "exit status") {
		dialog.output = append(dialog.output, err.Error())
	}
	e.widgets[newProjectDialogID].Text = dialog.Name + " was not created"
	e.widgets["editor:new-retry"].Hidden = false
	e.widgets["editor:new-cancel"].Hidden = false
	e.widgets["editor:new-cancel"].Text = "Close"
	e.showCreateProgress()
	if err := e.UI.OpenOverlay(newProjectDialogID); err != nil {
		e.report(err)
	}
	e.reportBuild(e.UI.Layout(e.bounds))
}

func (e *Editor) showCreateProgress() {
	dialog := &e.start.dialog
	for i, stage := range e.start.Stages {
		marker := ""
		switch {
		case i < dialog.stage:
			marker = "✓"
		case i == dialog.stage && dialog.failed:
			marker = "✕"
		case i == dialog.stage:
			marker = "…"
		}
		e.widgets[fmt.Sprintf("editor:new-mark:%d", i)].Text = marker
		e.widgets[fmt.Sprintf("editor:new-stage:%d", i)].Text = stage
	}
	output := e.widgets["editor:new-output"]
	output.Text = strings.Join(dialog.output, "\n")
	output.ScrollY = 1 << 20
}

func (e *Editor) mountFolderDialog() error {
	const width = 460
	widgets := []*fluidui.Widget{
		{ID: folderDialogID, Kind: fluidui.DialogKind, Text: "Choose a folder", Dialog: &fluidui.DialogOptions{ContentID: "editor:folder-body", FooterID: "editor:folder-footer"}},
		{ID: "editor:folder-body", Parent: folderDialogID, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: width, H: 330}, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(width), Height: fluidui.Px(330)}},
		{ID: "editor:folder-path", Parent: "editor:folder-body", Kind: fluidui.InputKind, Flex: absolute(0, 0, width, 34), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Commit {
				e.browseFolder(strings.TrimSpace(fmt.Sprint(ev.Value)))
			}
		}},
		{ID: "editor:folder-scroll", Parent: "editor:folder-body", Kind: fluidui.ScrollAreaKind, ScrollArea: workspaces.Firm(), Bounds: fluidui.Rect{W: width, H: 286}, Flex: absolute(0, 44, width, 286)},
		{ID: "editor:folder-rows", Parent: "editor:folder-scroll", Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(width)}},
		{ID: "editor:folder-footer", Parent: folderDialogID, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: width, H: 38}, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8}},
	}
	for _, button := range []struct {
		id, text string
		action   func()
	}{
		{"editor:folder-up", "Parent folder", func() { e.browseFolder(filepath.Dir(e.start.dialog.browsed)) }},
		{"editor:folder-choose", "Choose", e.chooseFolder},
		{"editor:folder-cancel", "Cancel", func() { _ = e.UI.CloseOverlay(folderDialogID) }},
	} {
		action := button.action
		widgets = append(widgets, &fluidui.Widget{ID: button.id, Parent: "editor:folder-footer", Kind: fluidui.ButtonKind, Text: button.text, Variant: fluidui.Outline, Bounds: fluidui.Rect{W: 120, H: 34}, OnEvent: func(ev fluidui.Event) {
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

// showFolderDialog browses inside the window: it needs no native dialog, which
// this build could not call, and it answers to automation like any other control.
func (e *Editor) showFolderDialog(from string, pick func(string)) {
	e.start.dialog.pick = pick
	if info, err := os.Stat(from); err != nil || !info.IsDir() {
		from, _ = os.UserHomeDir()
	}
	e.browseFolder(from)
	if err := e.UI.OpenOverlay(folderDialogID); err != nil {
		e.report(err)
	}
}

func (e *Editor) browseFolder(path string) {
	dialog := &e.start.dialog
	entries, err := os.ReadDir(path)
	if err != nil {
		e.widgets["editor:folder-path"].Text = dialog.browsed
		e.report(err)
		return
	}
	dialog.browsed = path
	e.widgets["editor:folder-path"].Text = path
	rows := &fluidui.Widget{ID: "editor:folder-rows", Parent: "editor:folder-scroll", Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(460)}}
	replacement := []*fluidui.Widget{rows}
	y := 0.
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		name := entry.Name()
		replacement = append(replacement, &fluidui.Widget{ID: fmt.Sprintf("editor:folder-row:%d", len(replacement)-1), Parent: rows.ID, Kind: fluidui.ButtonKind, Text: name, Size: 13, Variant: fluidui.Ghost, Flex: absolute(0, y, 446, 32), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.browseFolderSoon(filepath.Join(path, name))
			}
		}})
		y += 34
		if len(replacement) > maxFolderRows {
			break
		}
	}
	rows.Flex.Height = fluidui.Px(max(y, 1))
	e.widgets["editor:folder-scroll"].ContentHeight = y
	e.reportBuild(e.UI.Replace(rows.ID, replacement...))
	e.reportBuild(e.UI.Layout(e.bounds))
}

// browseFolderSoon waits out the click, because browsing replaces the row pressed.
func (e *Editor) browseFolderSoon(path string) {
	e.start.dialog.browsed = path
	e.start.dirty = true
	e.start.browsing = true
}

func (e *Editor) chooseFolder() {
	dialog := &e.start.dialog
	_ = e.UI.CloseOverlay(folderDialogID)
	if dialog.pick != nil {
		dialog.pick(dialog.browsed)
	}
}
