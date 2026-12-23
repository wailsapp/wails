package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/debug"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/internal/fluidui/projecthost"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/modulename"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// createStages are the lines wails3 init prints for a native template. They are
// repeated here because linking internal/templates would carry every web template
// into Constructor. A test holds the two together.
var createStages = []string{"Checking the toolkit", "Copying the template", "Resolving Go modules", "Starting a Git repository"}

// startSession is the Start screen's host: everything on it that runs a command
// or chooses a process. It lives here because pkg/fluidui links the constructor package.
type startSession struct {
	editor   *constructor.Editor
	wails3   projecthost.Command
	checkout string   // the checkout this process was built from, or "" for a release
	module   string   // the v3 module this process was built from: the checkout's, or the release's
	folder   string   // where the person ran wails3 constructor
	forward  []string // flags a relaunched Constructor keeps
	keep     bool     // remember the panel layout once a project opens
	note     string
	moved    string // the project note is about, when it can be fixed
	cache    string
	previews []constructor.StartTemplate
	job      *projecthost.Job
	creating constructor.ProjectRequest
	project  string // the project open in this process, kept in sync with its Go
}

type listedTemplate struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Preview     string `json:"preview"`
	Native      bool   `json:"native"`
	Example     bool   `json:"example"`
	Layout      bool   `json:"layout"`
	Tutorial    bool   `json:"tutorial"`
}

// group places a template on the Start screen: starters, then layouts, then examples.
func (t listedTemplate) group() int {
	switch {
	case t.Example:
		return 2
	case t.Layout:
		return 1
	}
	return 0
}

// prepareStart readies the Start screen when -start asked for it, and points opt
// at the first template's copy for the normal startup to load.
func prepareStart(opt *options) (*startSession, error) {
	if !opt.start {
		return nil, nil
	}
	if opt.wails3 == "" {
		return nil, errors.New("-start needs -wails3, because creating a project runs it")
	}
	if debug.ModuleDir == "" {
		return nil, errors.New("this Constructor was built without its source, so it has no templates to start from")
	}
	s := &startSession{wails3: projecthost.Command{Path: opt.wails3}, checkout: debug.LocalModulePath, module: debug.ModuleDir, folder: opt.folder, note: opt.note, moved: opt.moved, keep: opt.mcp == "", cache: previewCache(opt.state)}
	if opt.mcp != "" {
		s.forward = append(s.forward, "-mcp="+opt.mcp)
	}
	if opt.captureDir != "" {
		s.forward = append(s.forward, "-capture-dir="+opt.captureDir)
	}
	if opt.state != "" {
		s.forward = append(s.forward, "-state="+opt.state)
	}
	listed, err := s.listTemplates()
	if err != nil {
		return nil, err
	}
	for _, template := range listed {
		view, err := copyPreview(filepath.Join(s.module, "internal", "templates", template.Name), template.Preview, filepath.Join(s.cache, template.Name))
		if err != nil {
			return nil, fmt.Errorf("preview %s: %w", template.Name, err)
		}
		s.previews = append(s.previews, constructor.StartTemplate{Name: template.Name, Title: template.Title, Description: template.Description, View: view, Example: template.Example, Layout: template.Layout, Tutorial: template.Tutorial})
	}
	opt.project = s.previews[0].View
	return s, nil
}

func previewCache(state string) string {
	if state != "" {
		return filepath.Join(state, "templates")
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		cache = os.TempDir()
	}
	return filepath.Join(cache, "Wails", "Constructor", "templates")
}

// listTemplates asks the wails3 that will create the project what it can create.
func (s *startSession) listTemplates() ([]listedTemplate, error) {
	job, err := s.wails3.Start("", "init", "-l", "--json")
	if err != nil {
		return nil, fmt.Errorf("list templates: %w", err)
	}
	<-job.Done()
	lines, _ := job.Drain()
	output := strings.Join(lines, "\n")
	if err := job.Err(); err != nil {
		return nil, fmt.Errorf("list templates: %w\n%s", err, output)
	}
	listed, err := parseTemplates(output)
	if err != nil {
		return nil, fmt.Errorf("list templates: %w\n%s", err, output)
	}
	if len(listed) == 0 {
		return nil, errors.New("wails3 lists no native templates")
	}
	return listed, nil
}

// parseTemplates keeps the starters that can be previewed, smallest name first,
// which puts Blank at the top, then the layouts, with the examples after them all.
func parseTemplates(output string) ([]listedTemplate, error) {
	var listed []listedTemplate
	if err := json.Unmarshal([]byte(output), &listed); err != nil {
		return nil, err
	}
	listed = slices.DeleteFunc(listed, func(t listedTemplate) bool { return !t.Native || t.Preview == "" })
	slices.SortFunc(listed, func(a, b listedTemplate) int {
		if order := cmp.Compare(a.group(), b.group()); order != 0 {
			return order
		}
		return strings.Compare(a.Title, b.Title)
	})
	return listed, nil
}

// copyPreview copies a template's view folder, leaving out what needs rendering
// or a compile: no Go runs in a preview. It returns the copied view.
func copyPreview(template, preview, target string) (string, error) {
	folder := filepath.Join(template, filepath.Dir(filepath.FromSlash(preview)))
	copied := filepath.Join(target, filepath.Base(folder))
	if err := os.RemoveAll(target); err != nil {
		return "", err
	}
	if err := copyPreviewFolder(folder, copied); err != nil {
		return "", err
	}
	// A preview kept outside the template shows the template's own pictures.
	assets := filepath.Join(template, "views", "assets")
	if _, err := os.Stat(assets); err == nil && folder != filepath.Join(template, "views") {
		if err := copyPreviewFolder(assets, filepath.Join(copied, "assets")); err != nil {
			return "", err
		}
	}
	return filepath.Join(copied, filepath.Base(preview)), nil
}

func copyPreviewFolder(folder, copied string) error {
	return filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(folder, path)
		if err != nil {
			return err
		}
		destination := filepath.Join(copied, relative)
		if entry.IsDir() {
			return os.MkdirAll(destination, 0o755)
		}
		if strings.HasSuffix(path, ".tmpl") || strings.HasSuffix(path, ".go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(destination, data, 0o644)
	})
}

// attach puts the Start screen on the editor.
func (s *startSession) attach(editor *constructor.Editor) error {
	s.editor = editor
	editor.OpenFolder = s.open
	folder := s.folder
	if folder == "" || strings.HasPrefix(folder+string(filepath.Separator), s.module+string(filepath.Separator)) || (s.checkout != "" && strings.HasPrefix(folder+string(filepath.Separator), s.checkout+string(filepath.Separator))) {
		folder, _ = os.UserHomeDir()
	}
	return editor.ShowStart(constructor.StartScreen{
		Templates: s.previews, Toolkit: s.checkout, Note: s.note, Moved: s.moved, Cache: s.cache, Folder: folder, Stages: createStages,
		OnOpen: s.open, OnCreate: s.create, OnRetry: s.retry, OnAbandon: s.abandon, OnPointAtToolkit: s.pointAtToolkit,
	})
}

func (s *startSession) create(request constructor.ProjectRequest) {
	s.creating = request
	job, err := s.wails3.Start("", initArguments(request)...)
	if err != nil {
		s.editor.CreateFailed(err)
		return
	}
	s.job = job
}

// retry clears what the failed attempt left, which is all the folder can hold: the
// dialog refuses a folder with anything in it.
func (s *startSession) retry(request constructor.ProjectRequest) {
	if err := os.RemoveAll(request.Path()); err != nil {
		s.editor.CreateFailed(plainRemoveError(request, err))
		return
	}
	s.create(request)
}

// abandon is retry for someone who has stopped trying.
func (s *startSession) abandon(request constructor.ProjectRequest) {
	if err := os.RemoveAll(request.Path()); err != nil {
		s.editor.Status = plainRemoveError(request, err).Error()
	}
}

func plainRemoveError(request constructor.ProjectRequest, err error) error {
	if errors.Is(err, fs.ErrPermission) {
		return fmt.Errorf("You do not have permission to clear %s. Choose another folder.", request.Path())
	}
	return err
}

func initArguments(request constructor.ProjectRequest) []string {
	arguments := []string{"init", "-n", request.Name, "-d", request.Folder, "-t", request.Template, "-mod", modulename.FromName(request.Name), "-productname", request.Name}
	if request.Look != "" {
		arguments = append(arguments, "--look", request.Look)
	}
	if !request.Git {
		arguments = append(arguments, "--no-git")
	}
	return arguments
}

// A terminal's colours and links mean nothing in a text box.
var terminalCodes = regexp.MustCompile(`\x1b\[[0-9;]*m|\x1b\]8;;[^\x1b]*\x1b\\`)

// tick follows the running command, and reports whether anything changed.
func (s *startSession) tick() bool {
	if s.job == nil {
		return false
	}
	running := s.job.Running()
	lines, _ := s.job.Drain()
	for i, line := range lines {
		lines[i] = terminalCodes.ReplaceAllString(line, "")
	}
	s.editor.CreateProgress(lines)
	if running {
		return len(lines) > 0
	}
	err := s.job.Err()
	s.job = nil
	if err != nil {
		s.editor.CreateFailed(err)
	} else {
		s.open(s.creating.Path())
	}
	return true
}

// busy reports whether tick has work, so the window keeps waking for it.
func (s *startSession) busy() bool { return s.job != nil }

// open follows the design's rule: a project is always edited by its own toolkit.
func (s *startSession) open(path string) {
	info, err := os.Stat(path)
	if err != nil {
		s.editor.ShowStartNote(err.Error())
		return
	}
	folder := path
	if !info.IsDir() {
		folder = filepath.Dir(path)
	}
	found := viewgen.Locate(folder)
	switch {
	case found.Root != "":
		s.openProject(found.Root, path)
	case !info.IsDir():
		s.openHere(path) // a constructor.json has no module to answer to
	case found.Moved != "":
		s.editor.ShowMovedProject(found.Note, found.Moved)
	case found.Note != "":
		s.editor.ShowStartNote(found.Note)
	default:
		s.editor.ShowStartNote(filepath.Base(path) + " has no go.mod and views folder, so it is not a project.")
	}
}

// pointAtToolkit makes a moved project this toolkit's, then opens it as usual.
func (s *startSession) pointAtToolkit(project string) {
	if s.checkout == "" {
		s.editor.ShowMovedProject("This Constructor comes from a Wails release, which has no checkout to point the project at. Remove the replace line from the project's go.mod to build it against the release.", project)
		return
	}
	if _, err := viewgen.PointAtToolkit(project, s.checkout); err != nil {
		s.editor.ShowMovedProject(err.Error(), project)
		return
	}
	s.editor.ShowStartNote("")
	s.open(project)
}

func (s *startSession) openProject(root, path string) {
	target, err := viewgen.ToolkitTarget(root)
	if err != nil {
		s.editor.ShowStartNote(err.Error())
		return
	}
	if !sameFolder(target, s.module) {
		s.relaunch(root)
		return
	}
	s.syncProject(root)
	if !strings.HasSuffix(path, viewdoc.ViewFileSuffix) {
		view, err := viewgen.FirstView(root)
		if err != nil {
			s.editor.ShowStartNote(err.Error())
			return
		}
		path = view
	}
	s.project = root
	s.openHere(path)
}

// openHere leaves the Start screen for a file that is known to load, so that a bad
// one is explained there rather than leaving an empty editor.
func (s *startSession) openHere(path string) {
	if _, err := constructor.Load(path); err != nil {
		s.editor.ShowStartNote(err.Error())
		return
	}
	if err := s.editor.LeaveStart(); err != nil {
		s.editor.Status = err.Error()
		return
	}
	if s.keep {
		s.editor.KeepPanelLayout(constructor.DefaultPanelLayoutFile())
	}
	if err := s.editor.OpenProject(path); err != nil {
		s.editor.Status = err.Error()
	}
}

func sameFolder(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	realA, errA := filepath.EvalSymlinks(a)
	realB, errB := filepath.EvalSymlinks(b)
	return errA == nil && errB == nil && realA == realB
}

// relaunch hands the project to a Constructor built from its own toolkit.
func (s *startSession) relaunch(root string) {
	arguments := []string{"constructor", root}
	forward := s.forward
	if appearance := s.editor.ChosenAppearance(); appearance != "" {
		forward = append(forward[:len(forward):len(forward)], "-appearance="+appearance)
	}
	if len(forward) > 0 {
		arguments = append(append(arguments, "--"), forward...)
	}
	if err := s.wails3.Detach("", arguments...); err != nil {
		s.editor.ShowStartNote(err.Error())
		return
	}
	s.editor.RequestClose()
}

// projectChanged follows a switch to another project in this window.
func (s *startSession) projectChanged(path string) {
	if s.editor == nil || s.editor.Starting() {
		return
	}
	if root := viewgen.Locate(filepath.Dir(path)).Root; root != s.project {
		s.syncProject(s.project)
		s.syncProject(root)
		s.project = root
	}
}

func (s *startSession) syncProject(root string) {
	if root == "" {
		return
	}
	if _, err := viewgen.Sync(filepath.Join(root, "views")); err != nil {
		s.editor.Status = "Bindings not updated: " + err.Error()
	}
}

// finish runs when the window has closed.
func (s *startSession) finish() {
	if s.job != nil {
		s.job.Stop()
	}
	s.syncProject(s.project)
}

// startPollInterval is how often the window wakes while a command runs.
const startPollInterval = 50 * time.Millisecond

// windowName is what the title bar calls what is open.
func windowName(editor *constructor.Editor) string {
	if editor.Starting() {
		return "Start"
	}
	return editor.Document.Project.Name
}
