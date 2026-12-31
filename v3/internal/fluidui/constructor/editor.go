package constructor

import (
	"fmt"
	"image/color"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/fluidui/workspaces"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

// Editor mounts a native, editable Constructor document. All methods run on the
// UI goroutine. Call Tick before input and Layout when the window changes size.
type Editor struct {
	// Host is what the program running the editor gives it. See Host.
	Host
	// SoftwareRendering asks the host to run the application on a software driver.
	SoftwareRendering bool
	console           console
	shownApp          chan error
	shownAppSaid      string // what Show app put in the status bar, until it has been there long enough
	shownAppAt        time.Time
	timeline          timeline
	state             appState
	// Code changes the project's Go. Set it with SetCode; nil hides New and Edit code.
	Code        GoCode
	code        codeState
	recovery    recoveryState // the copy of unsaved work kept in case Constructor stops
	panelsSized string        // the panels' sizes when their contents were last laid out
	// relaid says whether the last Tick laid the window out again, and not only
	// asked for a frame.
	relaid bool
	debug  debugState
	// settings are how the person likes Constructor; settingsFile keeps them.
	settings     Settings
	settingsFile string
	data         dataFiles
	// component is the component open in the Component Editor, or nil.
	component                                               *componentSession
	wizard                                                  componentWizard
	agents                                                  agentState
	files                                                   fileFollower
	canvasNodes                                             map[string]*fluidui.Widget
	designPanes                                             map[string]string // the child each tabs, carousel or pages node shows on the canvas
	UI                                                      *fluidui.UI
	Document                                                *Document
	ProjectAnalysis                                         *ProjectAnalysis
	AnalysisDirectory                                       string
	Workspace                                               *workspaces.Workspace
	Path                                                    string
	RecentProjectsFile                                      string
	RecentProjects                                          []string
	Theme                                                   fluidui.Theme
	themeTarget                                             fluidui.Theme
	canvasErr                                               error
	stage                                                   stage       // which of the four workspaces is showing
	resize, resized                                         *resizeDrag // the drag under way, and the one to check once laid out
	overlays                                                []string    // what sits over the hits on the canvas
	paletteBuilt                                            string      // the paletteKey the Library's components were built for
	deployDirty                                             bool
	targets                                                 targetsState
	dmg                                                     dmgState
	deployWidth                                             float64
	deployPictures                                          map[string]deployPicture
	packageProblem                                          string
	pipeline                                                pipeline
	saveResumes                                             bool // Save all stopped at a changed file, with another to ask about
	layers                                                  layersState
	canvas                                                  *fluidui.PanZoom
	canvasFitted, canvasFitting                             bool
	canvasFitFor                                            string // the project, page and size the fit was last made for
	canvasFitWiring                                         bool   // the page's wiring, once laid out, is part of its first fit
	canvasPreview, canvasDesignFitted                       bool
	canvasDesignView                                        flow.Viewport
	revealLaidOut                                           bool
	stageBase                                               workspaces.State                  // the workspace as first made, for what a stage does not say
	stageLayouts                                            map[stage]workspaces.State        // each stage's panels as they were left
	frames                                                  map[string]frameChoice            // how each project is shown on the canvas
	projectStages                                           map[string]stage                  // the stage each project was left in
	bar                                                     TopBar                            // how the window meets the navbar
	logoArt                                                 *logoArt                          // the logo, rasterised
	reorder                                                 *liveReorder                      // the drag moving a control's neighbours, if any
	clip                                                    componentClipboard                // what Copy or Cut took, kept from view to view
	progress                                                topProgress                       // the line along the foot of the top bar
	motionPlay                                              *motionPlaying                    // what Play is showing, if anything
	scenePreview                                            *scenePreview                     // a scene playing or held on the canvas
	lightPreview                                            *[fluidui.MaxLights]fluidui.Light // a light being dragged, shown on the canvas only
	lightPop                                                *lightPop                         // the panel changing a light, when it is open
	lightWindow                                             *lightWindow                      // the window lights are changed in, while it is open
	scenePicks                                              map[string][2]string              // the two pages each pages node's scene is edited between
	scenePairPick                                           [2]string                         // the two halves of a pair being added
	fillNode, fillChoice                                    string                            // the Fill tab chosen, and for which node
	logoClock                                               float64                           // how far in it is, in seconds
	logoLast                                                time.Time                         // when that was last moved on
	logoHeld                                                float64                           // the moment it is held at, for comparing; negative is not
	logoFinished                                            bool                              // it has played
	stagesFile                                              string                            // where those are kept between sessions
	restoring                                               bool                              // a change of layout that is not the person's
	stageTabs                                               fluidui.Rect                      // the group of tabs in the navbar
	pill                                                    stagePill                         // the highlight among them
	wordmark                                                *wordmarkArt
	navShown                                                string                  // what the navbar was laid out for
	filesShown                                              string                  // what the Files panel lists
	problemsShown                                           string                  // what the Problems panel lists
	designProblems                                          designProblemsState     // what the design checks found: editor_problems_design.go
	appMenuStates                                           map[string]CommandState // what the menu button last showed
	FullScreen                                              bool
	menuShown                                               map[string]CommandState // what that shows
	fileMode                                                string                  // the appearance the project file asks for: light, dark, or the editor's
	systemDark                                              bool                    // what the desktop is
	chosen                                                  bool                    // the toolbar's Dark or Light overrides the desktop
	Preview                                                 bool
	Issues                                                  []viewdoc.Issue
	LogicIssues                                             []viewdoc.Issue
	DatabaseIssues                                          []viewdoc.Issue
	Status                                                  string
	notices                                                 notices // what Status and the jobs say, as toasts
	widgets                                                 map[string]*fluidui.Widget
	hits                                                    []*fluidui.Widget
	bounds                                                  fluidui.Rect
	headerHeight                                            float64
	revision                                                uint64
	sceneDirty, inspectorDirty, libraryDirty, geometryDirty bool
	toolbarDirty                                            bool
	libraryTab, inspectorTab, filter                        string
	libraryFilters                                          map[string]string // the search each Library tab keeps while the other shows
	paletteFolded                                           map[string]bool
	libraryCard                                             libraryCard
	inspectorFocus                                          string
	numberFields                                            []fluidui.Element // for rows the panel being built adds
	numberLive                                              string            // the number field in the middle of a gesture
	motionRefresh                                           bool              // the panel owes the Motion section a rebuild
	inspectorWidth                                          float64
	inspectorMeasured                                       bool
	paletteShape                                            paletteShape
	dataObjects                                             dataObjectsState
	rulesTab                                                rulesTabState  // the Rules tab's open rules (editor_rules_data.go)
	inspectorHead                                           float64        // the height of what stays in view
	inspectorState                                          inspectorState // what the Inspector keeps between builds (editor_inspector_failure.go)
	tabSlide                                                tabSlide       // the highlight among the Inspector's tabs
	manifest                                                *ViewManifest
	manifestErr                                             error
	pointerSelectionTarget                                  string
	pointerSelectionPending                                 bool
	pointerSelectionPreserve                                bool
	pointerSelectionDragging                                bool
	logicDraft                                              map[string]string
	simulationEvent                                         string
	simulationPayload                                       string
	simulationPlatform                                      string
	simulationReport                                        *SimulationReport
	zoom                                                    float64
	canvasRoot                                              string
	canvasBuilt                                             *canvasBuild // what the last build put on the canvas (editor_canvas_in_place.go)
	revealed                                                string       // what the canvas last brought into view
	drop                                                    dropIntent
	inline                                                  *inlineEdit
	inlineDone                                              bool
	inlineArmed, inlineWanted, inlineRefocus                string // hits
	lastPress                                               canvasPress
	style                                                   Style // the project's look, for the canvas
	own                                                     Style // Constructor's own look
	look                                                    *lookSkin
	projectPathDraft                                        string
	pendingOpenPath                                         string
	toStart                                                 *bool // the close under way is for the Start screen, and whether at Examples
	pendingSaveAsPath                                       string
	pendingClose, closing                                   bool
	start                                                   *startState
	// pictureSkins paint the templates pictured on the Start screen, by their themes.
	pictureSkins map[fluidui.Theme]fluidui.Skin
	chrome       string // what Tick last saw of the header and status bar
	wiring       wiringState
	tour         tourGuide
	notes        releaseNotesState
	wiringOff    map[string]bool               // projects with the graph turned off, by folder
	frameFolder  struct{ path, folder string } // frameKey's last answer

	// rowLook is the property or style value of a node in a row template that the
	// Inspector is choosing a row's field for. See addRowLook.
	rowLook struct{ node, target string }

	// previewRun is the data of the Preview showing, and previewForms its forms: see
	// editor_preview_data.go.
	previewRun   *previewSession
	previewForms *fluidui.Forms
	// previewConditions keeps Preview's visibleWhen and enabledWhen in step with its
	// controls: see editor_conditions.go.
	previewConditions *viewdoc.ConditionRuntime
	// previewRemembered is what Preview's remembered components held, by view file
	// and node, for as long as the editor is open.
	previewRemembered map[string]map[string]any
	// previewBuiltFor is the view file the canvas was last built for in Preview.
	previewBuiltFor string
}

// Style is a look: the project's, for the canvas, or Constructor's, for all around it.
type Style struct {
	Skin        fluidui.Skin
	Light, Dark fluidui.Theme
}

// SetPath records where the project lives. It decides what the Library offers,
// because a view file can only hold components the application can show.
func (e *Editor) SetPath(path string) {
	e.toolbarDirty = e.toolbarDirty || viewdoc.IsViewFile(path) != viewdoc.IsViewFile(e.Path)
	e.inspectorDirty = e.inspectorDirty || viewdoc.IsViewFile(path) != viewdoc.IsViewFile(e.Path)
	e.Path = path
	e.syncConsolePanel()
	e.syncTimelinePanel()
	e.libraryDirty = true
	e.refreshPicker()
}

// NewEditor opens a project in the built-in look, starting from theme.
func NewEditor(doc *Document, theme fluidui.Theme) (*Editor, error) {
	style := Style{Light: fluidui.NeutralLight(), Dark: fluidui.NeutralDark()}
	if theme.Dark {
		style.Dark = theme
	} else {
		style.Light = theme
	}
	return newEditor(doc, style, style, theme)
}

// NewEditorWithStyle opens a project: the canvas shows what the view draws at run
// time, and everything around it stays Constructor's own. dark is what the desktop is,
// which the chrome follows until the toolbar says otherwise.
func NewEditorWithStyle(doc *Document, style Style, dark bool) (*Editor, error) {
	chrome := chromeStyle(DefaultSettings().Look)
	theme := chrome.Light
	if dark {
		theme = chrome.Dark
	}
	return newEditor(doc, style, chrome, theme)
}

// fixedMode is the appearance a project keeps whatever the desktop is, or "".
func fixedMode(mode string) string {
	if mode == "light" || mode == "dark" {
		return mode
	}
	return ""
}

func newEditor(doc *Document, style, chrome Style, theme fluidui.Theme) (*Editor, error) {
	if doc == nil {
		return nil, fmt.Errorf("editor requires a document")
	}
	e := &Editor{UI: fluidui.NewUI(), Document: doc, Theme: theme, themeTarget: theme, systemDark: theme.Dark, style: style, own: chrome, Path: "constructor.json", RecentProjectsFile: defaultRecentProjectsFile(), widgets: map[string]*fluidui.Widget{}, logicDraft: map[string]string{}, simulationPayload: "{}", simulationPlatform: defaultSimulationPlatform(), zoom: 1, Status: designHint, sceneDirty: true, inspectorDirty: true, libraryDirty: true}
	e.UI.ModalArea = e.previewModalArea // see editor_preview_overlays.go
	e.attachHeadings()                  // see editor_view_headings.go
	e.bind()
	e.settings = DefaultSettings()
	if settings, err := doc.Project.ThemeSettings(); err == nil {
		e.fileMode = fixedMode(settings.Mode)
	}
	e.RecentProjects, _ = ReadRecentProjects(e.RecentProjectsFile)
	// Docking reads the skin when it mounts.
	e.wearChrome()
	// What is behind everything goes in first, as what is added later paints over it.
	if err := e.add(&fluidui.Widget{ID: chromeSurface, Kind: fluidui.CustomKind, Paint: func(r *fluidui.Renderer, _ fluidui.Rect) { e.Paint(r) }}); err != nil {
		return nil, err
	}
	if err := e.add(&fluidui.Widget{ID: topBarStrip, Kind: fluidui.CustomKind, Paint: e.paintProgress}); err != nil {
		return nil, err
	}
	e.logoHeld, e.logoFinished = -1, true
	if err := e.add(&fluidui.Widget{ID: navLogo, Kind: fluidui.CustomKind, Paint: e.paintLogo}); err != nil {
		return nil, err
	}
	if err := e.add(&fluidui.Widget{ID: navWordmark, Kind: fluidui.CustomKind, Paint: e.paintWordmark}); err != nil {
		return nil, err
	}
	ws, err := workspaces.New(e.UI, "workspace", e.withPanelActions(workspacePanels()))
	if err != nil {
		return nil, err
	}
	e.Workspace = ws
	e.stage, e.stageBase, e.stageLayouts = stageDesign, ws.Snapshot(), map[stage]workspaces.State{}
	ws.DefaultLayout = func() workspaces.State { return e.stageDefault(e.stage) }
	if err = e.mountChrome(); err != nil {
		return nil, err
	}
	e.UI.OnEvent = e.event
	e.UI.OnKey = e.key
	e.UI.OnKeyUp = e.keyReleased
	ws.OnLayout = func() { e.geometryDirty = true }
	if err = e.Layout(fluidui.Rect{W: 1440, H: 900}); err != nil {
		return nil, err
	}
	e.applyStageLayout()
	if err = e.Layout(fluidui.Rect{W: 1440, H: 900}); err != nil {
		return nil, err
	}
	e.Tick()
	return e, nil
}

// firm stops a scroll area's elastic bounce, keeping whatever else it was given.
func firm(w *fluidui.Widget) {
	if w.ScrollArea == nil {
		w.ScrollArea = workspaces.Firm()
		return
	}
	options := *w.ScrollArea
	options.HorizontalElasticity, options.VerticalElasticity = fluidui.ScrollElasticNone, fluidui.ScrollElasticNone
	w.ScrollArea = &options
}

func (e *Editor) add(w *fluidui.Widget) error {
	// Constructor's own lists and panels scroll firmly, without elastic bounce.
	if w.Kind == fluidui.ScrollAreaKind && w.ScrollArea == nil {
		w.ScrollArea = workspaces.Firm()
	}
	if err := e.UI.Add(w); err != nil {
		return err
	}
	e.widgets[w.ID] = w
	return nil
}

// undo takes a step back, and has the status line say so: what it said was about the
// step that has gone. What the history moves in Go or on disk says more, a Tick later.
func (e *Editor) undo() bool {
	if e.Preview && e.previewRun.running() {
		return e.previewUndo() // while Preview runs a view's data, Undo is about that
	}
	label := e.Document.UndoLabel()
	if !e.Document.Undo() {
		return false
	}
	e.Status = strings.TrimSuffix("Undid "+label, " ")
	return true
}

// canUndo and canRedo say whether Undo and Redo have a step: Preview's, while it runs a
// view's data, or else the design's.
func (e *Editor) canUndo() bool {
	if e.Preview && e.previewRun.running() {
		return e.previewCanUndo()
	}
	return e.Document.CanUndo()
}

func (e *Editor) canRedo() bool {
	if e.Preview && e.previewRun.running() {
		return e.previewCanRedo()
	}
	return e.Document.CanRedo()
}

func (e *Editor) redo() bool {
	if e.Preview && e.previewRun.running() {
		return e.previewRedo()
	}
	label := e.Document.RedoLabel()
	if !e.Document.Redo() {
		return false
	}
	e.Status = strings.TrimSuffix("Redid "+label, " ")
	return true
}

func (e *Editor) mountChrome() error {
	buttons := []struct {
		id, text string
		action   func()
	}{
		{"undo", "Undo", func() {
			if e.undo() {
				e.refresh()
			}
		}},
		{"redo", "Redo", func() {
			if e.redo() {
				e.refresh()
			}
		}},
		{"reset", "Reset layout", e.resetStageLayout},
		{"preview", "Preview", func() { e.Preview = !e.Preview; e.sceneDirty = true; e.geometryDirty = true; e.inspectorDirty = true }},
		{"problems", "Problems", e.ToggleProblems},
		{"save", "Save all", e.saveAll},
		{"build-app", "Build app", func() { e.ShowTargets(""); e.console.stopFirst("build", e.OnBuild) }},
		{"run-app", "Run app", e.console.clickRun},
		{"debug-app", "Debug app", e.debug.click},
		{"stop-app", "Stop app", e.StopJob},
		{"restart-app", "Restart fresh", e.RestartFresh},
		{"show-app", "Show app", e.showApp},
	}
	for _, b := range buttons {
		action := b.action
		w := &fluidui.Widget{ID: "editor:" + b.id, Kind: fluidui.ButtonKind, Text: b.text, Variant: fluidui.Outline, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				action()
			}
		}}
		e.inCanvasHeader(w)
		if err := e.add(w); err != nil {
			return err
		}
	}
	if err := e.add(&fluidui.Widget{ID: "editor:theme", Kind: fluidui.DropdownKind, Text: "Appearance", Variant: fluidui.Outline, Options: e.appearanceOptions(), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Click && ev.Value != nil {
			e.chooseTheme(fmt.Sprint(ev.Value))
		}
	}}); err != nil {
		return err
	}
	if err := e.mountSelectors(); err != nil {
		return err
	}
	if err := e.mountProjectDialogs(); err != nil {
		return err
	}
	if err := e.mountNewFileDialog(); err != nil {
		return err
	}
	if err := e.mountSettingsDialog(); err != nil {
		return err
	}
	if err := e.mountReleaseNotes(); err != nil {
		return err
	}
	if err := e.wizard.mount(); err != nil {
		return err
	}
	if err := e.mountDeleteDialog(); err != nil {
		return err
	}
	if err := e.mountNavbar(); err != nil {
		return err
	}
	if err := e.mountStagePanels(); err != nil {
		return err
	}
	if err := e.mountConsole(); err != nil {
		return err
	}
	if err := e.debug.mountPanel(); err != nil {
		return err
	}
	if err := e.mountTimeline(); err != nil {
		return err
	}
	if err := e.mountState(); err != nil {
		return err
	}
	if err := e.mountComponentPanel(); err != nil {
		return err
	}
	host := e.Workspace.ContentID("canvas")
	if err := e.add(&fluidui.Widget{ID: canvasBackground, Parent: host, Kind: fluidui.CustomKind, Bounds: fluidui.Rect{W: 4, H: 4}, Paint: e.paintCanvasBackground}); err != nil {
		return err
	}
	if err := e.mountCanvas(host); err != nil {
		return err
	}
	if err := e.mountWiring(host); err != nil {
		return err
	}
	if err := e.mountCanvasMarks(host); err != nil {
		return err
	}
	// After the marks, or a component under them at high zoom would take their clicks.
	if err := e.mountFrameControls(host); err != nil {
		return err
	}
	if err := e.add(&fluidui.Widget{ID: "editor:library", Parent: e.Workspace.ContentID("library"), Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(230), Height: fluidui.Px(1500)}}); err != nil {
		return err
	}
	if err := e.mountLibraryCard(); err != nil {
		return err
	}
	if err := e.mountInspector(); err != nil {
		return err
	}
	if err := e.mountNotices(); err != nil {
		return err
	}
	return e.tour.mount()
}

// Layout lays out chrome and the retained docking workspace in logical pixels.
func (e *Editor) Layout(bounds fluidui.Rect) error {
	e.toolbarDirty = false
	e.bounds = bounds
	e.UI.Viewport = bounds
	e.widgets[chromeSurface].Bounds = bounds
	e.headerHeight = e.layoutToolbar(bounds)
	bar := e.tour.barHeight() // a tutorial's bar has the foot of the window to itself
	if err := e.Workspace.Layout(fluidui.Rect{X: bounds.X, Y: bounds.Y + e.headerHeight + 1, W: bounds.W, H: max(100, bounds.H-e.headerHeight-workspaceFoot-bar)}); err != nil {
		return err
	}
	e.tour.placeBar(bounds)
	if e.notices.toaster != nil {
		e.notices.toaster.KeepFootClear(bar)
	}
	e.layoutStart(bounds)
	// The workspace's own layouts spend the viewport change, so the canvas needs an
	// explicit snap: left to Tick, it would ease from its old size under skin motion.
	e.resizeContents()
	e.UI.SnapLayout()
	e.geometryDirty = true
	return e.UI.Layout(bounds)
}

// workspaceFoot is the margin under the panels, which have the window's foot to themselves.
const workspaceFoot = 6

// buttonWidth fits the widest label a toolbar button can show, so changing its
// text never needs another layout.
func (e *Editor) buttonWidth(labels ...string) float64 {
	width := 0.
	for _, label := range labels {
		width = max(width, e.naturalWidth(fluidui.ButtonKind, label))
	}
	return width
}

// naturalWidth measures a control as the renderer draws it. The renderer attaches
// after the editor is built, so layouts before that use an estimate.
func (e *Editor) naturalWidth(kind fluidui.Kind, text string) float64 {
	if e.UI.MeasureWidget == nil {
		return float64(utf8.RuneCountInString(text))*7.5 + 24
	}
	width, _ := e.UI.MeasureWidget(&fluidui.Widget{Kind: kind, Text: text})
	return width
}

func (e *Editor) refresh() {
	e.sceneDirty = true
	e.libraryDirty = true
	e.inspectorDirty = true
	e.geometryDirty = true
}
func (e *Editor) report(err error) {
	if err != nil {
		e.Status = err.Error()
	} else {
		e.Status = "Updated"
	}
}

// SetProjectAnalysis displays a read-only scan in the Inspector. Importing
// discovered references is a separate, undoable editor action.
func (e *Editor) SetProjectAnalysis(analysis *ProjectAnalysis) {
	e.ProjectAnalysis = analysis
	if analysis != nil {
		e.AnalysisDirectory = analysis.Directory
		e.inspectorTab = "Analysis"
	}
	e.inspectorDirty = true
}

// Tick applies queued tree changes outside input callbacks so focus and active
// pointer dispatch never observe a half-replaced component tree.
func (e *Editor) Tick() bool {
	// The logo and the progress line paint from the clock: they want frames, not a new
	// layout, which done every frame makes the whole window late for the display.
	repaint := e.logoPlaying()
	repaint = e.followProgress(time.Now()) || repaint
	changed := e.tickStart()
	changed = e.tickReleaseNotes() || changed
	changed = e.advanceMotionPlay(time.Now()) || changed
	changed = e.tickPreviewSchedules(time.Now()) || changed
	changed = e.tickScene() || changed
	changed = e.console.poll() || changed
	changed = e.pollTimeline() || changed
	changed = e.pollState() || changed
	changed = e.debug.tick() || changed
	changed = e.tickRecovery(time.Now()) || changed
	changed = e.tickPreviewConditions() || changed
	e.syncAppMenu() // what its commands can do now, as a native menu is kept
	if e.FollowFiles {
		e.followFiles(time.Now())
	}
	if e.toolbarDirty {
		e.reportBuild(e.Layout(e.bounds))
		changed = true
	}
	if e.Document.Revision != e.revision {
		e.revision = e.Document.Revision
		delete(e.designPanes, e.Document.Selected) // Its active property may have changed.
		e.invalidateSimulation("")
		e.sceneDirty = true
		// Layers shows the document; the components on offer change with it only when
		// it makes or takes away a component of the project (editor_library_key.go).
		e.libraryDirty = e.libraryDirty || e.libraryTab == "Layers" || e.paletteKey() != e.paletteBuilt
	}
	repaint = e.tickStagePill(time.Now()) || repaint // painted where it is: frames, not layout
	changed = e.tabSlide.moving(time.Now(), e.UI.ReducedMotion) || changed
	changed = e.tickWiring(time.Now()) || changed
	e.showSelectedPane()
	// A panel resized by a divider being dragged gets its contents laid out to it as
	// it goes, not when the drag ends.
	if key := e.panelSizes(); key != e.panelsSized {
		e.panelsSized, e.geometryDirty = key, true
	}
	if e.geometryDirty {
		e.geometryDirty = false
		e.resizeContents()
		changed = true
	}
	if e.libraryDirty {
		e.libraryDirty = false
		e.reportBuild(e.buildLibrary())
		changed = true
	}
	if e.motionRefresh && !strings.HasPrefix(e.UI.Focused(), "inspector:motion:") {
		e.motionRefresh, e.inspectorDirty = false, true
	}
	// A rebuild would take away the field being dragged, unless it has gone already.
	if e.numberLive != "" && !e.UI.Enabled(e.numberLive) {
		e.numberLive = ""
	}
	if e.inspectorDirty && e.numberLive == "" {
		e.inspectorDirty = false
		e.reportBuild(e.buildInspector())
		changed = true
	}
	if e.sceneDirty {
		e.sceneDirty = false
		e.canvasErr = e.buildCanvas()
		changed = true
	}
	changed = e.tickInline() || changed
	changed = e.tickLibraryCard() || changed
	if e.libraryTab == "Layers" {
		e.syncLayerSelection()
	}
	changed = e.code.tick() || changed
	changed = e.tickDeploy() || changed
	changed = e.tickTargets() || changed
	changed = e.pipeline.tick(time.Now()) || changed
	e.tickShownApp()
	changed = e.tickFiles() || changed
	changed = e.tickComponent() || changed
	if changed {
		e.reportBuild(e.UI.Layout(e.bounds))
	}
	// Preview's dialogs and sheets lay out over its window, which is only where it
	// is once everything else is.
	if e.tickPreviewOverlays() {
		changed = true
		e.reportBuild(e.UI.Layout(e.bounds))
	}
	// Last, for where everything it points at has ended up.
	if e.tour.tick(time.Now()) {
		changed = true
		e.reportBuild(e.UI.Layout(e.bounds))
	}
	if e.revealLaidOut {
		e.revealLaidOut = false
		e.revealNode(e.Document.Selected)
	}
	e.noteResizeResult()
	e.console.followTail()
	if e.files.reloaded != "" {
		e.Status, e.files.reloaded = e.files.reloaded, ""
	}
	e.syncHits()
	e.widgets["editor:window"].Choice = e.Document.WindowID
	e.widgets["editor:undo"].Disabled = !e.canUndo()
	e.widgets["editor:save"].Disabled = !e.Unsaved()
	e.widgets["editor:redo"].Disabled = !e.canRedo()
	e.widgets["editor:undo"].Tooltip, e.widgets["editor:redo"].Tooltip = e.undoTooltips()
	e.syncJobButtons()
	if e.Preview {
		e.widgets["editor:preview"].Text = "Edit design"
	} else {
		e.widgets["editor:preview"].Text = "Preview"
	}
	e.widgets["editor:theme"].Options = e.appearanceOptions()
	e.widgets["editor:theme"].Tooltip = "Appearance: " + e.appearanceName()
	// The frame is kept until something changes, and these change here or in Paint.
	job, _ := e.jobLine()
	nav := fmt.Sprint(e.stage, e.console.job != nil, e.AppRunning(), e.stagesAvailable(), e.component != nil)
	if nav != e.navShown {
		e.navShown = nav
		e.toolbarDirty = true
	}
	chrome := fmt.Sprint(e.statusLine(), e.Document.Project.Name, e.Unsaved(), e.Document.WindowID, e.canUndo(), e.canRedo(), e.Preview, e.themeTarget.Dark, e.console.headline, job, e.stageBadge(stageCode), e.stageBadge(stageTest), e.stageBadge(stageDeploy), e.stageBadge(stageComponent))
	if chrome != e.chrome {
		e.chrome = chrome
		changed = true
	}
	changed = e.syncNotices() || changed
	e.relaid = changed
	return changed || repaint
}

// NextTick is how long Tick can wait when nothing else asks for a frame, or a
// negative duration when only input can change anything.
func (e *Editor) NextTick() time.Duration {
	if e.logoPlaying() || e.progress.moving(time.Now(), e.UI.ReducedMotion) || e.tabSlide.moving(time.Now(), e.UI.ReducedMotion) {
		return time.Millisecond // it draws, so the frames have to come
	}
	wait := time.Duration(-1)
	if e.FollowFiles {
		wait = max(time.Until(e.files.next), time.Millisecond)
	}
	if (e.console.job != nil || e.timelineBusy() || e.stateBusy() || e.completionBusy() || e.debug.busy()) && (wait < 0 || wait > consolePoll) {
		wait = consolePoll
	}
	if next := e.noticeWait(); next >= 0 && (wait < 0 || wait > next) {
		wait = next // a toast's time runs out
	}
	if e.motionPlay != nil {
		if next := max(time.Until(e.motionPlay.next), time.Millisecond); wait < 0 || wait > next {
			wait = next
		}
	}
	if next, resting := e.wiringWait(time.Now()); resting && (wait < 0 || wait > next) {
		wait = next
	}
	if next := e.tour.wait(time.Now()); next >= 0 && (wait < 0 || wait > next) {
		wait = next
	}
	if next := e.code.diagnosticsWait(time.Now()); next >= 0 && (wait < 0 || wait > next) {
		wait = next // typing has paused, or gopls is still checking
	}
	if next := e.recoveryWait(time.Now()); next >= 0 && (wait < 0 || wait > next) {
		wait = next // unsaved work is due its copy
	}
	if next := e.problemsWait(problemsClock()); next >= 0 && (wait < 0 || wait > next) {
		wait = next // the Problems count put off while edits came
	}
	if next := e.previewScheduleWait(time.Now()); next >= 0 && (wait < 0 || wait > next) {
		wait = next // Preview's schedules are checked each second
	}
	return wait
}
func (e *Editor) reportBuild(err error) {
	if err != nil {
		e.Status = err.Error()
	}
}

func (e *Editor) resizeContents() {
	if b, ok := e.Workspace.ContentBounds("library"); ok {
		e.layoutLayers(b.W, b.H)
	}
	if b, ok := e.Workspace.ContentBounds("canvas"); ok {
		canvas := e.widgets["editor:canvas-scroll"]
		canvas.Bounds = fluidui.Rect{W: b.W, H: max(4, b.H-e.layoutFile(b))}
		e.widgets[canvasBackground].Bounds = fluidui.Rect{W: b.W, H: b.H}
		e.wiring.size = canvas.Bounds
		e.layoutFrameControls(b.W, b.H)
		if e.canvasFitted {
			e.fitCanvas()
		}
	}
	if b, ok := e.Workspace.ContentBounds(codePanelID); ok {
		e.layoutCode(b)
	}
	e.layoutStagePanels()
	e.layoutLibraryHead(e.panelWidth("library"))
	if e.libraryTab != "Layers" && e.paletteReshaped() {
		e.libraryDirty = true
	}
	e.layoutConsole()
	e.layoutComponentPanel()
	e.layoutInspector()
	e.layoutTimeline()
	e.layoutState()
	e.debug.layoutPanel()
	// The tab strip is packed for one width with one measurer.
	width, measured := e.panelWidth("inspector"), e.UI.MeasureWidget != nil
	if width != e.inspectorWidth || measured != e.inspectorMeasured {
		e.inspectorWidth, e.inspectorMeasured = width, measured
		e.inspectorDirty = true
	}
}

func (e *Editor) event(ev fluidui.Event) {
	e.Workspace.HandleEvent(ev)
	if ev.Type == fluidui.Scroll {
		e.syncHits()
	}
	if err, failed := ev.Value.(error); failed {
		switch ev.Type {
		case fluidui.DockError:
			e.Status = "Panel not moved: " + err.Error()
		case fluidui.ClipboardError:
			e.Status = "Clipboard: " + err.Error()
		}
	}
	if strings.HasPrefix(ev.ID, "design-hit:") {
		e.nodeEvent(strings.TrimSuffix(strings.SplitN(ev.ID, ":", 2)[1], tabHeaderSuffix), ev)
	}
	if ev.ID == layersTree {
		e.layerEvent(ev)
	}
	if ev.ID == layersMenu {
		if action, ok := ev.Value.(string); ok && ev.Type == fluidui.Click && action != "" {
			e.contextAction(e.layers.menu, action)
		}
	}
	if name, ok := strings.CutPrefix(ev.ID, paletteCell); ok {
		if action, ok := ev.Value.(string); ok && ev.Type == fluidui.Click {
			e.componentMenuAction(name, action)
		}
	}
	e.canvasDragEvent(ev)
	e.previewEvent(ev)
}

// Paint draws editor chrome. The application then draws UI using the same GPU
// renderer; the canvas is composed of actual native controls.
func (e *Editor) Paint(r *fluidui.Renderer) {
	r.Theme = e.Theme
	r.Fill(e.bounds, 0, e.Theme.Background)
	e.paintBrandWash(r)
	e.sheen(r, fluidui.Rect{X: e.bounds.X, Y: e.bounds.Y, W: e.bounds.W, H: e.headerHeight}, 0, e.Theme.Card, .05)
	e.paintNavbar(r)
}

func (e *Editor) paintCanvasBackground(r *fluidui.Renderer, b fluidui.Rect) {
	e.sheen(r, b, 0, e.Theme.Muted, .025)
}

func editorAccent() color.NRGBA { return color.NRGBA{R: 71, G: 105, B: 231, A: 255} }
func absolute(x, y, w, h float64) *fluidui.FlexStyle {
	return &fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(x), Top: fluidui.Px(y), Width: fluidui.Px(w), Height: fluidui.Px(h)}
}
func (e *Editor) panelWidth(panel string) float64 {
	b, _ := e.Workspace.ContentBounds(panel)
	return max(100, b.W-24)
}

// appearanceChoice is what the person chose: "system" until they choose light or dark.
func (e *Editor) appearanceChoice() string {
	if c := e.ChosenAppearance(); c != "" {
		return c
	}
	return "system"
}

// appearanceName says the choice, and what the desktop is while it follows it.
func (e *Editor) appearanceName() string {
	switch e.appearanceChoice() {
	case "light":
		return "Light"
	case "dark":
		return "Dark"
	}
	if e.systemDark {
		return "System (dark)"
	}
	return "System (light)"
}

// appearanceOptions is the menu of the toolbar's Appearance button.
func (e *Editor) appearanceOptions() []fluidui.SelectOption {
	chosen := e.appearanceChoice()
	options := []fluidui.SelectOption{{Value: "system", Label: "System"}, {Value: "light", Label: "Light"}, {Value: "dark", Label: "Dark"}}
	for i := range options {
		options[i].Kind, options[i].Group, options[i].Checked = fluidui.MenuRadio, "appearance", options[i].Value == chosen
	}
	return options
}

// chooseTheme is the Appearance menu: system, light or dark.
func (e *Editor) chooseTheme(choice string) {
	switch choice {
	case "light", "dark":
		e.ChooseAppearance(choice == "dark")
	case "system":
		e.FollowSystemAppearance()
	default:
		return
	}
	// The toolbar's choice is a setting too, kept for next time.
	e.settings.Appearance = choice
	e.saveSettings()
}

func (e *Editor) showAppearance(dark bool) {
	if dark == e.themeTarget.Dark {
		return
	}
	if dark {
		e.setTheme(e.own.Dark)
	} else {
		e.setTheme(e.own.Light)
	}
}

// ChooseAppearance is what the toolbar's button does, for a host that already knows.
func (e *Editor) ChooseAppearance(dark bool) {
	e.chosen = true // light or dark stays chosen, even when the desktop is the same
	e.showAppearance(dark)
}

// FollowSystemAppearance takes the choice off, so that the window follows the desktop.
func (e *Editor) FollowSystemAppearance() {
	e.chosen = false
	e.showAppearance(e.systemDark)
}

// ChosenAppearance is what ChooseAppearance would need to be told to carry on from
// here, or "" while the desktop decides.
func (e *Editor) ChosenAppearance() string {
	switch {
	case !e.chosen:
		return ""
	case e.themeTarget.Dark:
		return "dark"
	}
	return "light"
}

// SetSystemAppearance is the desktop changing, or being read for the first time.
func (e *Editor) SetSystemAppearance(dark bool) {
	e.systemDark = dark
	if !e.chosen {
		e.showAppearance(dark)
	}
}

// Dark reports the appearance the chrome is in or on its way to, which the window's
// own frame has to match.
func (e *Editor) Dark() bool { return e.themeTarget.Dark }

func (e *Editor) setTheme(theme fluidui.Theme) {
	e.themeTarget = theme
	if e.MorphTheme == nil {
		e.ShowTheme(theme)
		return
	}
	if err := e.MorphTheme(theme); err != nil {
		e.themeTarget = e.Theme
		e.report(err)
		return
	}
	e.sceneDirty = true // the canvas goes straight to where the chrome is heading
}

// ShowTheme displays theme, a step of a morph or its end. The panels paint from it,
// so a step rebuilds nothing. The canvas has the project's theme, not this one.
func (e *Editor) ShowTheme(theme fluidui.Theme) {
	e.Theme = theme
	if theme == e.themeTarget {
		e.refresh()
	}
}

// SetImageResolver supplies project assets and refreshes existing image nodes.
func (e *Editor) SetImageResolver(resolve func(string) (*fluidui.Bitmap, error)) {
	e.ResolveImage = resolve
	e.sceneDirty = true
}

func (e *Editor) mountSelectors() error {
	opts := []fluidui.SelectOption{}
	for _, w := range e.Document.Project.Windows {
		opts = append(opts, fluidui.SelectOption{Value: w.ID, Label: w.Title})
	}
	if err := e.add(&fluidui.Widget{ID: "editor:window", Kind: fluidui.SelectKind, Choice: e.Document.WindowID, Options: opts, OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Change {
			e.pick(fmt.Sprint(ev.Value))
		}
	}}); err != nil {
		return err
	}
	zoomName := "Zoom"
	zoom := &fluidui.Widget{ID: "editor:zoom", Kind: fluidui.SelectKind, Choice: "100%", Options: zoomOptions("100%"), Tooltip: "Zoom · Primary+0 fits the page", Accessibility: &fluidui.AccessibilityOptions{Label: &zoomName}, OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Change {
			e.chooseZoom(fmt.Sprint(ev.Value))
		}
	}}
	e.inCanvasHeader(zoom)
	if err := e.add(zoom); err != nil {
		return err
	}
	e.syncZoomChoice()

	return nil
}

// mountPanelSizer lays every panel's contents out to the panel in the layout pass that
// sizes it. Dragging a divider, contents keep to their panel's edges each frame, rather
// than following a frame behind on the next tick.
func (e *Editor) mountPanelSizer() error {
	sizer := &fluidui.Widget{ID: "editor:panel-sizer", Kind: fluidui.CustomKind, Accessibility: &fluidui.AccessibilityOptions{Hidden: true}}
	return e.add(fluidui.Element{Widget: sizer}.WithBeforeLayout(func(*fluidui.UI, *fluidui.Widget) {
		if key := e.panelSizes(); key != e.panelsSized {
			e.panelsSized = key
			e.resizeContents()
		}
	}).Widget)
}

// panelSizes is every panel's content size, to see one change.
func (e *Editor) panelSizes() string {
	if e.Workspace == nil {
		return ""
	}
	var b strings.Builder
	// text measured for the first time lays contents out again, as a size would
	fmt.Fprintf(&b, "measured:%t;", e.UI.MeasureWidget != nil)
	for _, id := range allPanelIDs {
		if bounds, ok := e.Workspace.ContentBounds(id); ok {
			fmt.Fprintf(&b, "%s:%.0f,%.0f;", id, bounds.W, bounds.H)
		}
	}
	return b.String()
}

// allPanelIDs are the workspace's panels, which do not change.
var allPanelIDs = func() []string {
	var ids []string
	for _, panel := range workspacePanels() {
		ids = append(ids, panel.ID)
	}
	return ids
}()

// bind points each of the editor's parts back at it, which their methods reach it by.
// newEditor calls it, and so must anything that makes an Editor another way.
func (e *Editor) bind() *Editor {
	e.tour.e = e
	e.debug.e = e
	e.console.e = e
	e.code.e = e
	e.timeline.e = e
	e.targets.e = e
	e.dmg.e = e
	e.pipeline.e = e
	e.wizard.e = e
	return e
}
