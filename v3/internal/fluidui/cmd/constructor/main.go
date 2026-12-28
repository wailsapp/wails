// Command constructor is the native GPU workspace for version-1 Wails
// Constructor projects. Editing stays local until Save is pressed.
package main

import (
	"cmp"
	_ "embed"
	"flag"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/features"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// appIcon is the icon a new project starts with, until Constructor has one of its own.
//
//go:embed appicon.png
var appIcon []byte

type options struct {
	project, analyse, mcp, captureDir, output   string
	wails3, note, moved, folder, state, problem string
	appearance, stage, preview, targets         string
	autoHide, reveal, tour                      string
	macTopBar, releaseNotes                     bool
	wizard, component, remove                   string
	start, sizeAsked, examples                  bool
	frames, width, height                       int
	logoAt                                      float64
}

const minWidth, minHeight, maxWidth, maxHeight = 1060, 660, 2560, 1600

// smallestWidth and smallestHeight are what a screen too small for the minimum can get.
const smallestWidth, smallestHeight = 900, 600

func main() {
	// Constructor is FluidUI's editor: the wails3 it runs to list templates, make, build
	// and package projects needs FluidUI on, however Constructor itself was started.
	features.EnableFluidUI()
	var opt options
	flag.StringVar(&opt.project, "project", "constructor.json", "existing Constructor project or destination for a new project")
	flag.StringVar(&opt.analyse, "analyse", "", "read-only Wails project directory to inspect in the native Inspector")
	flag.StringVar(&opt.analyse, "analyze", "", "alias for -analyse")
	flag.BoolVar(&opt.start, "start", false, "show the Start screen instead of a project")
	flag.BoolVar(&opt.examples, "examples", false, "with -start, open the Start screen's Examples")
	flag.StringVar(&opt.wails3, "wails3", "", "the wails3 that started Constructor, which children use; defaults to the one on PATH")
	flag.StringVar(&opt.note, "note", "", "why the Start screen is showing instead of a project")
	flag.StringVar(&opt.moved, "moved", "", "the project that -note says cannot find its toolkit, which the Start screen offers to fix")
	flag.StringVar(&opt.folder, "folder", "", "where the Start screen creates projects by default")
	flag.StringVar(&opt.state, "state", "", "folder for the recent list, panel layout and template previews, instead of the user's; for automation")
	flag.StringVar(&opt.mcp, "mcp", "", "optional loopback MCP host:port; enables virtual input for automation")
	flag.StringVar(&opt.captureDir, "capture-dir", "", "MCP screenshot/video directory; empty creates a private temporary directory")
	flag.StringVar(&opt.output, "output", "", "save a native GPU PNG and exit")
	flag.StringVar(&opt.problem, "problem", "", "what is wrong with the project's Go code, for the Console")
	flag.StringVar(&opt.appearance, "appearance", "", "light or dark, overriding the desktop's as the toolbar's button does")
	flag.StringVar(&opt.stage, "stage", "", "open in design, code, test or deploy; for automation")
	flag.StringVar(&opt.targets, "targets", "", "open this page of Deploy's settings: a target, defaults or tools; for automation")
	flag.StringVar(&opt.preview, "preview", "", "open the Library's preview card on this component type; for automation")
	flag.StringVar(&opt.autoHide, "auto-hide", "", "set these panels, separated by commas, to auto-hide; for automation")
	flag.StringVar(&opt.reveal, "reveal", "", "bring this auto-hidden panel out; for automation")
	flag.StringVar(&opt.wizard, "wizard", "", "open New component on a step: how, source, details or connect; for automation")
	flag.BoolVar(&opt.macTopBar, "mac-top-bar", false, "lay the navbar out as on macOS, with room for the traffic lights, on any system; for documentation pictures")
	flag.BoolVar(&opt.releaseNotes, "release-notes", false, "show the release notes at start under -mcp or -output too, which otherwise leave them out; for automation")
	flag.StringVar(&opt.tour, "tour", "", "open the tutorial at this step, or step:state, as if those before it had been done; for automation")
	flag.StringVar(&opt.component, "component", "", "open this component of the project in the Component Editor, or a new one; for automation")
	flag.StringVar(&opt.remove, "delete", "", "open the confirmation for deleting this component; for automation")
	flag.IntVar(&opt.frames, "frames", 0, "exit after this many updates (0 runs until closed)")
	flag.IntVar(&opt.width, "width", 1440, "initial window width in logical pixels")
	flag.IntVar(&opt.height, "height", 900, "initial window height in logical pixels")
	flag.Float64Var(&opt.logoAt, "logo-at", -1, "hold the logo this many seconds into its animation; for comparing it with its file")
	flag.Parse()
	flag.Visit(func(set *flag.Flag) {
		opt.sizeAsked = opt.sizeAsked || set.Name == "width" || set.Name == "height"
	})
	if err := run(opt); err != nil {
		log.Fatal(err)
	}
}

func validateOptions(opt options) error {
	if opt.frames < 0 {
		return fmt.Errorf("frames must be nonnegative")
	}
	if opt.width < smallestWidth || opt.width > maxWidth || opt.height < smallestHeight || opt.height > maxHeight {
		return fmt.Errorf("window size must be between %dx%d and %dx%d", smallestWidth, smallestHeight, maxWidth, maxHeight)
	}
	if opt.project == "" {
		return fmt.Errorf("project path cannot be empty")
	}
	if opt.appearance != "" && opt.appearance != "light" && opt.appearance != "dark" {
		return fmt.Errorf("appearance must be light or dark")
	}
	return nil
}

func loadDocument(path string) (*constructor.Document, error) {
	doc, err := constructor.Load(path)
	if os.IsNotExist(err) {
		return constructor.NewDocument(viewdoc.NewProject())
	}
	return doc, err
}

func run(opt options) error {
	if err := validateOptions(opt); err != nil {
		return err
	}
	// One folder for everything remembered, however it was asked for.
	if opt.state == "" {
		opt.state = os.Getenv(constructor.StateEnv)
	} else if err := os.Setenv(constructor.StateEnv, opt.state); err != nil {
		return err
	}
	h := &host{opt: opt}
	h.app = application.New(application.Options{Name: windowClass, Icon: appIcon, ShouldQuit: h.shouldQuit,
		Mac:   application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		Linux: application.LinuxOptions{ProgramName: windowClass}})
	h.app.Menu.Set(h.menu())
	h.app.OnShutdown(h.finish)
	// The desktop's appearance and its screens can be asked about once the application is
	// running: before that, Env says light whatever the desktop is.
	h.app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		if err := h.prepare(); err != nil {
			h.app.QuitWithError(err)
			return
		}
		h.open()
	})
	defer h.finish()
	return h.app.Run()
}

// host is Constructor as a Wails application: its editor, in one window of a retained
// view, with the application's menu.
type host struct {
	opt     options
	app     *application.App
	window  *application.WebviewWindow
	view    *window.View
	editor  *constructor.Editor
	start   *startSession
	session *automation.Session
	runner  *projectRunner
	tour    *tourProjects
	stop    func() // ends automation
	once    sync.Once

	items  map[string]*application.MenuItem
	states map[string]constructor.CommandState

	toolsMu sync.Mutex
	tools   []*toolWindow // the editor's other windows, open

	holds   atomic.Bool // closing has something to ask
	closing atomic.Bool // what there was to ask has been answered
}

// windowClass is the application's name, which a Linux desktop goes by as well.
const windowClass = "Constructor"

func (h *host) prepare() error {
	opt := &h.opt
	start, err := prepareStart(opt)
	if err != nil {
		return err
	}
	h.start = start
	directory := filepath.Dir(opt.project)
	components, err := viewdoc.LoadProjectComponents(os.DirFS(directory), ".")
	if err != nil {
		return err
	}
	viewdoc.UseProjectComponents(components)
	doc, err := loadDocument(opt.project)
	if err != nil {
		return err
	}
	style, _, err := constructor.ProjectStyle(doc.Project, directory)
	if err != nil {
		return err
	}
	editor, err := constructor.NewEditorWithStyle(doc, style, h.app.Env.IsDarkMode())
	if err != nil {
		return err
	}
	h.editor = editor
	// The person's settings first, so that a flag on the command line overrides them.
	if file := settingsFile(opt.state); file != "" {
		if err := editor.SetSettingsFile(file); err != nil {
			log.Printf("settings: %v", err)
		}
	}
	if opt.appearance != "" {
		editor.ChooseAppearance(opt.appearance == "dark")
	}
	editor.UI.UseSkinMotion()
	editor.SetPath(opt.project)
	editor.SetImageResolver(viewdoc.NewAssetResolver(filepath.Dir(opt.project)))
	editor.LoadViewManifest(filepath.Dir(opt.project))
	editor.FollowFiles = true
	if opt.state != "" {
		if err := editor.SetRecentProjectsFile(filepath.Join(opt.state, "recent-projects.json")); err != nil {
			return err
		}
	}
	if start != nil {
		if err := start.attach(editor); err != nil {
			return err
		}
		if opt.examples {
			editor.ShowExamples()
		}
	}
	// Going to the Start screen from a project is a new Constructor, as wails3
	// constructor --start opens one, which needs a wails3 to ask.
	editor.OnStartScreen = h.startCommand() != ""
	editor.SetCode(goCode{})
	editor.OnFullScreen = func() { h.window.ToggleFullscreen() }
	editor.OnWindowControl = func(control constructor.WindowControl) {
		// Off the UI's thread: a window's operations wait for the main thread.
		go h.windowControl(control)
	}
	// Automation expects the default arrangement, whatever the user last chose.
	if opt.mcp == "" && start == nil {
		editor.KeepPanelLayout(constructor.DefaultPanelLayoutFile())
	}
	if _, statErr := os.Stat(opt.project); statErr == nil {
		if err := editor.RecordCurrentProject(); err != nil {
			editor.Status = "Project loaded · recent list not updated: " + err.Error()
		}
	}
	if opt.stage != "" {
		editor.ShowStageNamed(opt.stage)
	}
	if opt.targets != "" {
		editor.ShowTargets(opt.targets)
	}
	if opt.preview != "" {
		editor.ShowLibraryCard(opt.preview)
	}
	if opt.autoHide != "" {
		for _, panel := range strings.Split(opt.autoHide, ",") {
			if err := editor.Workspace.SetAutoHide(panel, true); err != nil {
				return err
			}
		}
	}
	if opt.reveal != "" {
		if err := editor.Workspace.Activate(opt.reveal); err != nil {
			return err
		}
	}
	h.runner = attachProjectRunner(editor, opt.wails3)
	h.tour = attachTour(h)
	if opt.problem != "" {
		editor.ConsoleProblem(opt.problem)
	}
	editor.OnProjectChange = func(path string) {
		h.runner.projectChanged(path)
		editor.SetImageResolver(viewdoc.NewAssetResolver(filepath.Dir(path)))
		editor.LoadViewManifest(filepath.Dir(path))
		if start != nil {
			start.projectChanged(path)
		}
		h.window.SetTitle(h.title())
	}
	if opt.analyse != "" {
		analysis, err := constructor.AnalyseProject(opt.analyse)
		if err != nil {
			return err
		}
		editor.SetProjectAnalysis(analysis)
		editor.OnAnalyze = func(directory string) {
			updated, err := constructor.AnalyseProject(directory)
			if err != nil {
				editor.Status = "Analysis failed: " + err.Error()
				return
			}
			opt.analyse = directory
			editor.SetProjectAnalysis(updated)
			editor.Status = fmt.Sprintf("Analysed %s · %d files", updated.Directory, updated.FilesScanned)
		}
	}
	interfaceFont, codeFont, codeBold := editor.FontData()
	h.view = &window.View{UI: editor.UI, Theme: editor.Theme, FontData: interfaceFont, MonoFontData: codeFont, MonoBoldFontData: codeBold, OnThemeFrame: func(theme fluidui.Theme) { editor.ShowTheme(theme); h.showTools(theme) }, Update: h.tick, NextUpdate: h.nextUpdate,
		Layout: func(width, height int) error {
			return editor.Layout(fluidui.Rect{W: float64(width), H: float64(height)})
		},
		OnSystemPreferences: func(p fluidui.SystemPreferences) {
			if p.Known&fluidui.PreferenceColorScheme != 0 {
				editor.SetSystemAppearance(p.Dark)
			}
		},
		Close: h.finish}
	editor.MorphTheme = func(theme fluidui.Theme) error {
		h.view.Theme = theme
		return nil
	}
	editor.ShowThemeNow = func(theme fluidui.Theme) { h.view.ShowTheme(theme); h.view.Invalidate() }
	editor.Wake = h.view.Invalidate
	if opt.output == "" {
		editor.OpenWindow = h.openToolWindow // a picture is of the one window
		editor.PlayLogo()
	}
	editor.OnChooseImage = h.chooseImage
	if opt.logoAt >= 0 {
		editor.HoldLogo(opt.logoAt)
	}
	link := &agentLink{h: h}
	editor.Agents = link
	session, stop, err := startAutomation(opt.mcp, opt.captureDir, editor, link)
	if err != nil {
		return err
	}
	h.session, h.stop = session, stop
	if link.serving != nil {
		h.view.Host(uihost.Key{}).Automation = link.serving
	}
	if opt.wizard != "" {
		if err := editor.ShowWizardStep(opt.wizard); err != nil {
			return err
		}
	}
	if opt.component != "" {
		if err := editor.ShowComponentNamed(opt.component); err != nil {
			return err
		}
	}
	if opt.remove != "" {
		editor.ShowDeleteComponent(opt.remove)
	}
	if opt.tour != "" {
		if err := editor.ShowTourStep(opt.tour); err != nil {
			return err
		}
	}
	return nil
}

func (h *host) title() string {
	title := "Constructor · " + windowName(h.editor)
	if h.opt.mcp != "" {
		title += " · MCP active"
	}
	return title
}

// open opens the window. It keeps to the screen it opens on, so it comes after the
// application has started.
func (h *host) open() {
	usable := h.usableScreen
	if ignoresScreen(h.opt) {
		usable = func() (int, int) { return 0, 0 }
	}
	limitWidth, limitHeight := fitScreen(&h.opt, usable)
	var capture []window.Option
	if h.opt.frames > 0 || h.opt.output != "" {
		capture = append(capture, window.Capture(uihost.Key{}, max(h.opt.frames, pictureFrames), h.opt.output))
	}
	h.editor.SetTopBar(topBar(false, h.opt.macTopBar))
	// Off macOS the navbar is the whole title bar: the window has no frame, and the menu
	// is behind the navbar's button, as a GNOME application's is. macOS keeps its menu
	// bar, and the traffic lights in the navbar.
	framed := runtime.GOOS == "darwin"
	h.window = h.app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Name: "constructor", Title: h.title(),
		Width: h.opt.width, Height: h.opt.height, MinWidth: limitWidth, MinHeight: limitHeight, UseApplicationMenu: framed, Frameless: !framed,
		Mac:     application.MacWindow{TitleBar: application.MacTitleBarHiddenInsetUnified},
		Content: window.Retained(func() (*window.View, error) { return h.view, nil }, capture...)})
	h.window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if h.askFirst() {
			event.Cancel()
			return
		}
		h.closeTools()
	})
	follow := func(full bool) func(*application.WindowEvent) {
		return func(*application.WindowEvent) {
			h.post(func() {
				h.editor.FullScreen = full
				h.editor.SetTopBar(topBar(full, h.opt.macTopBar))
			})
		}
	}
	h.window.OnWindowEvent(events.Common.WindowFullscreen, follow(true))
	h.window.OnWindowEvent(events.Common.WindowUnFullscreen, follow(false))
}

// topBar is how the window meets the navbar here. On macOS the navbar is the window's top
// bar, with the traffic lights in it, except in full screen, where macOS hides them.
// Elsewhere it is the title bar itself, with the menu behind a button at its start and
// the window's controls at its end. mac lays it out as on macOS anywhere, for pictures.
func topBar(full, mac bool) constructor.TopBar {
	if runtime.GOOS != "darwin" && !mac {
		return constructor.TopBar{Height: 48, Drag: !full, Menu: true, Controls: !full}
	}
	if full {
		return constructor.TopBar{Height: 52}
	}
	return constructor.TopBar{Lights: 80, Drag: true, Height: 52}
}

// pictureFrames is how many frames a picture waits for the window to settle.
const pictureFrames = 4

// usableScreen is the content a window can have on the main screen, inside what the
// desktop's bars take and the window's own frame.
func (h *host) usableScreen() (width, height int) {
	screen := h.app.Screen.GetPrimary()
	if screen == nil {
		return 0, 0
	}
	frame := 0 // the navbar is the title bar, everywhere
	return screen.WorkArea.Width, screen.WorkArea.Height - frame
}

// post runs fn on the UI goroutine, soon.
func (h *host) post(fn func()) {
	if h.editor != nil && h.editor.UI.Post(fn) {
		h.view.Invalidate()
	}
}

// askFirst reports whether closing has to stop and ask, and asks.
func (h *host) askFirst() bool {
	if h.closing.Load() || !h.holds.Load() {
		return false // and nothing can be held before the editor is there
	}
	h.post(h.editor.AskToClose)
	return true
}

func (h *host) shouldQuit() bool { return !h.askFirst() }

func (h *host) tick() bool {
	if h.session != nil && h.session.TakeCloseRequest() {
		h.editor.AskToClose()
	}
	h.syncMenu()
	changed := h.editor.Tick()
	if h.start != nil && h.start.tick() {
		changed = true
	}
	if h.tour.tick() {
		changed = true
	}
	// Unsaved work or a running command holds the window open, because closing has
	// something to ask.
	h.holds.Store(h.editor.HoldsClose())
	if h.editor.Closing() && !h.closing.Swap(true) {
		go h.window.Close()
	}
	return changed
}

// nextUpdate is how long the window may sleep once the picture has settled. Input ends
// the sleep, and the editor says the longest it can last.
func (h *host) nextUpdate() time.Duration {
	if h.start != nil && h.start.busy() || h.tour.busy() {
		return startPollInterval
	}
	return h.editor.NextTick()
}

// finish lets go of what is running, however the application ended.
func (h *host) finish() {
	h.closing.Store(true) // with no window there is nothing to ask, and a failure has to get out
	h.closeTools()
	h.once.Do(func() {
		if h.runner != nil {
			h.runner.close()
		}
		closeGopls()
		if h.stop != nil {
			h.stop()
		}
		if h.start != nil {
			h.start.finish()
		}
		h.tour.finish()
		if h.editor != nil {
			if start, examples := h.editor.StartAfterClose(); start {
				h.showStart(examples)
			}
		}
	})
}

// ignoresScreen is automation that named the size it wants, which needs no screen to
// point and take pictures, where a lab machine's display can be small and fixed. A
// default window stays on the screen, as an agent may be driving someone's real one.
func ignoresScreen(opt options) bool { return opt.mcp != "" && opt.sizeAsked }

// fitScreen keeps the window that is about to open on the screen, and its limits with
// it: a minimum wider than the screen is a window that cannot fit however it is
// dragged. It returns the smallest the window may be.
func fitScreen(opt *options, usable func() (int, int)) (limitWidth, limitHeight int) {
	limitWidth, limitHeight = minWidth, minHeight
	width, height := usable()
	if width > 0 && height > 0 {
		opt.width, opt.height = min(opt.width, width), min(opt.height, height)
		limitWidth, limitHeight = min(limitWidth, width), min(limitHeight, height)
	}
	// A picture is of the size asked for, which is how to see the smaller screens.
	if opt.output != "" {
		limitWidth, limitHeight = min(limitWidth, opt.width), min(limitHeight, opt.height)
	}
	// Open at the size it will have. Windows applies a minimum after the window exists,
	// so a smaller size shows for a moment and everything then moves.
	opt.width, opt.height = max(opt.width, limitWidth), max(opt.height, limitHeight)
	return limitWidth, limitHeight
}

func startAutomation(address, directory string, editor *constructor.Editor, link *agentLink) (*automation.Session, func(), error) {
	if address == "" {
		// What a person opened for an agent closes with the window.
		return nil, func() {
			if stop := link.stop; stop != nil {
				link.stop = nil
				stop()
			}
		}, nil
	}
	session, err := automation.NewSession(directory)
	if err != nil {
		return nil, nil, err
	}
	session.OwnPointer = true
	serving := newAgentAutomation(session, editor, false)
	url, stop, err := serve(serving, address, "")
	if err != nil {
		session.Close()
		return nil, nil, err
	}
	log.Printf("Constructor MCP: %s", url)
	link.serving, link.url = serving, url // link.stop stays nil: this one outlives any request
	return session, func() { stop(); session.Close() }, nil
}

func logMCP(err error) { log.Printf("MCP: %v", err) }

// windowControl carries out one of the navbar's window controls.
func (h *host) windowControl(control constructor.WindowControl) {
	switch control {
	case constructor.WindowMinimise:
		h.window.Minimise()
	case constructor.WindowMaximise:
		h.window.ToggleMaximise()
	case constructor.WindowClose:
		h.window.Close() // which asks first about anything unsaved
	}
}

// settingsFile is where the person's settings are kept: in the state folder given, or
// their own, which is where Constructor keeps everything else it remembers.
func settingsFile(state string) string {
	if state = cmp.Or(state, constructor.StateFolder()); state == "" {
		return ""
	}
	return filepath.Join(state, "settings.json")
}
