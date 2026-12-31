package constructor

import (
	"encoding/json"
	"fmt"
	"image/color"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/fluidui/workspaces"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// stage is one of the four things a person comes to Constructor to do. Each has its own
// arrangement of panels, and the docking workspace shows one at a time. (Workspace is
// already the name of the docking type, so the code says stage.)
type stage string

const (
	stageDesign stage = "design"
	stageCode   stage = "code"
	stageTest   stage = "test"
	stageDeploy stage = "deploy"

	codePanelID   = "code"
	filesPanelID  = "files"
	problemsPanel = "problems"
	deployPanelID = "deploy"
)

// stageTab is one of the tabs in the navbar.
type stageTab struct {
	id    stage
	label string
	icon  string
	key   fluidui.Key
}

// stages is the navbar, in order. A shortcut is the primary modifier and the key.
var stages = []stageTab{
	{stageDesign, "Design", "pencil-ruler", fluidui.Key1},
	{stageCode, "Code", "code-xml", fluidui.Key2},
	{stageTest, "Test", "flask-conical", fluidui.Key3},
	{stageDeploy, "Deploy", "rocket", fluidui.Key4},
}

func stageID(s stage) string { return "editor:stage:" + string(s) }

// timelinePanel is named here because the stages list it, in a build that has it or not.
const timelinePanel = "timeline"

// statePanel likewise: the stages list it, in a build that has it or not.
const statePanel = "state"

// workspacePanels is every panel, in all the stages' arrangements.
func workspacePanels() []workspaces.Panel {
	panels := []workspaces.Panel{
		{ID: "library", Title: "Library", Side: workspaces.Left}, {ID: "canvas", Title: "Canvas", Side: workspaces.Center}, {ID: "inspector", Title: "Inspector", Side: workspaces.Right},
		{ID: filesPanelID, Title: "Files", Side: workspaces.Left}, {ID: codePanelID, Title: "Editor", Side: workspaces.Bottom}, {ID: problemsPanel, Title: "Problems", Side: workspaces.Bottom},
		{ID: debugPanelID, Title: "Threads & Variables", Side: workspaces.Bottom}, {ID: goroutinesPanelID, Title: "Goroutines", Side: workspaces.Bottom},
		{ID: breakpointsPanelID, Title: "Breakpoints", Side: workspaces.Bottom},
		{ID: deployPanelID, Title: "Deploy", Side: workspaces.Left}, {ID: pipelinePanel, Title: "Pipeline", Side: workspaces.Bottom}, {ID: consolePanel, Title: "Console", Side: workspaces.Bottom},
		{ID: componentPanelID, Title: "Component", Side: workspaces.Bottom}, {ID: targetsPanel, Title: "Targets", Side: workspaces.Bottom},
	}
	panels = append(panels, timelinePanels()...)
	panels = append(panels, statePanels()...)
	icons := map[string]string{"library": "blocks", "canvas": "frame", "inspector": "sliders-horizontal", filesPanelID: "folder-tree", codePanelID: "file-code",
		problemsPanel: "circle-alert", debugPanelID: "bug", goroutinesPanelID: "waypoints", breakpointsPanelID: "circle-dot", deployPanelID: "rocket",
		pipelinePanel: "workflow", consolePanel: "square-terminal", componentPanelID: "component", targetsPanel: "target", timelinePanel: "activity", statePanel: "database"}
	for i := range panels {
		panels[i].Icon, _ = lucide.Lookup(icons[panels[i].ID])
		// The editor's open files are its header: a tab each, in the strip.
		panels[i].Header = panels[i].ID == codePanelID || panels[i].ID == "library" || panels[i].ID == filesPanelID || panels[i].ID == "canvas"
	}
	return panels
}

func group(panels ...string) *workspaces.LayoutNode {
	return &workspaces.LayoutNode{ID: "group:" + panels[0], Tabs: panels, Active: panels[0]}
}

// stageTree is a stage's first arrangement. Every panel has a place in it, as the
// workspace requires, and those of other stages are withdrawn while it shows.
func stageTree(s stage, known []string) *workspaces.LayoutNode {
	root := &workspaces.LayoutNode{ID: "columns"}
	// The workspace keeps left-stack and right-stack at their widths in pixels as the
	// window changes, and gives center-stack what is left.
	column := func(id string, size float64, sizes []float64, nodes ...*workspaces.LayoutNode) {
		root.Children = append(root.Children, &workspaces.LayoutNode{ID: id, Vertical: true, Children: nodes, Sizes: sizes})
		root.Sizes = append(root.Sizes, size)
	}
	switch s {
	case stageDesign:
		column("left-stack", 248, []float64{1}, group("library"))
		// Problems sits under the canvas, as under the editor in Code: one list, of the
		// design's problems and the code's.
		column("center-stack", 656, []float64{4, 1}, group("canvas"), group(problemsPanel))
		column("right-stack", 296, []float64{1}, group("inspector"))
	case stageComponent:
		column("left-stack", 248, []float64{1}, group("library"))
		column("center-stack", 656, []float64{3, 2}, group("canvas"), group(componentPanelID))
		column("right-stack", 296, []float64{1}, group("inspector"))
	case stageCode:
		column("left-stack", 216, []float64{1}, group(filesPanelID))
		// The debugger is a tool window under the editor, beside Problems, as in GoLand.
		// Its tabs show while there is something to debug: see syncStagePanels.
		column("center-stack", 984, []float64{3, 2}, group(codePanelID), group(problemsPanel, debugPanelID, consolePanel, goroutinesPanelID, breakpointsPanelID))
	case stageTest:
		tabs := []string{consolePanel}
		if slices.Contains(known, timelinePanel) {
			tabs = append(tabs, timelinePanel)
		}
		if slices.Contains(known, statePanel) {
			tabs = append(tabs, statePanel)
		}
		column("center-stack", 1, []float64{1}, group(tabs...))
	case stageDeploy:
		// What the app is sits beside what is being done to it: read left to right,
		// with Build and Package at the top of the side that shows them working.
		column("left-stack", deployPanelWidth, []float64{1}, group(deployPanelID))
		// A target's settings stand in for both, in the room they leave.
		column("center-stack", 860, []float64{3, 2, 5}, group(pipelinePanel), group(consolePanel), group(targetsPanel))
	}
	placed := map[string]bool{}
	var walk func(*workspaces.LayoutNode)
	walk = func(n *workspaces.LayoutNode) {
		for _, id := range n.Tabs {
			placed[id] = true
		}
		for _, child := range n.Children {
			walk(child)
		}
	}
	walk(root)
	for _, id := range known {
		if !placed[id] {
			root.Children = append(root.Children, group(id))
			root.Sizes = append(root.Sizes, 1)
		}
	}
	return root
}

// stagePanels lists what a stage shows.
func stagePanels(s stage) []string {
	switch s {
	case stageCode:
		return []string{filesPanelID, codePanelID, problemsPanel, debugPanelID, consolePanel, goroutinesPanelID, breakpointsPanelID}
	case stageTest:
		return []string{consolePanel, timelinePanel, statePanel}
	case stageDeploy:
		return []string{deployPanelID, pipelinePanel, consolePanel}
	case stageComponent:
		return []string{"library", "canvas", "inspector", componentPanelID}
	}
	return []string{"library", "canvas", "inspector", problemsPanel}
}

func (e *Editor) panelIDs() []string {
	var ids []string
	for _, p := range e.Workspace.Snapshot().Panels {
		ids = append(ids, p.ID)
	}
	return ids
}

func (e *Editor) stageDefault(s stage) workspaces.State {
	state := e.stageBase
	state.Root = stageTree(s, e.panelIDs())
	state.Floating, state.ZoomPath = nil, nil
	state.Panels = slices.Clone(state.Panels)
	for i := range state.Panels {
		// Design's Problems waits under the canvas until asked for (ShowProblems).
		state.Panels[i].Visible = s != stageDesign || state.Panels[i].ID != problemsPanel
	}
	state.Widths = map[workspaces.Side]float64{workspaces.Left: 264, workspaces.Right: 296} // the Library: two cells, most labels whole
	switch s {
	case stageCode:
		state.Widths[workspaces.Left] = 216
	case stageDeploy:
		state.Widths[workspaces.Left] = deployPanelWidth
	}
	return state
}

// stagesAvailable reports whether this project has the stages after Design. A
// constructor.json has no Go to edit and nothing that can be followed.
func (e *Editor) stagesAvailable() bool { return viewdoc.IsViewFile(e.Path) }

// syncStagePanels withdraws what the stage does not show. Being withdrawn is not the
// person's choice, so it is not part of what is remembered.
func (e *Editor) syncStagePanels() {
	shown := stagePanels(e.stage)
	if e.stage == stageCode && !e.debug.wanted() {
		shown = slices.DeleteFunc(slices.Clone(shown), func(id string) bool { return slices.Contains(debugPanels, id) })
	}
	// The Console sits with the debugger while there is a run to follow, as in GoLand.
	if e.stage == stageCode && e.debug.session == nil {
		shown = slices.DeleteFunc(slices.Clone(shown), func(id string) bool { return id == consolePanel })
	}
	if e.stage == stageDeploy && e.targets.page != "" {
		shown = []string{deployPanelID, targetsPanel}
	}
	e.reportBuild(e.Workspace.SetAvailability(shown))
}

// ShowStage goes to a stage, with its panels as they were left. Nothing there is torn
// down or built: content stays mounted, so a run and unsaved text carry on regardless.
func (e *Editor) ShowStage(s stage) {
	if s != stageDesign && !e.stagesAvailable() || s == stageComponent && e.component == nil {
		return
	}
	if s == e.stage {
		e.enterStage()
		return
	}
	e.stageLayouts[e.stage] = e.Workspace.Snapshot()
	e.stage = s
	e.syncComponentDocument()
	e.applyStageLayout()
	e.toolbarDirty = true
	e.Status = stageHint(s)
	e.enterStage()
	e.keepStages()
}

// stageHint is what the status bar says on arriving, where it would otherwise go on
// talking about the stage just left.
func stageHint(s stage) string {
	switch s {
	case stageCode:
		return "Choose a file on the left · Save compiles it · Problems link to their line"
	case stageTest:
		return "Run starts the app and rebuilds it as you change things · Timeline records what it does"
	case stageDeploy:
		return "Build makes a binary · Package makes something to hand to someone"
	case stageComponent:
		return "One component on its own · Save puts it in the Library · Design takes you back"
	}
	return designHint
}

const designHint = "Drag components into your window · Double-click text to change it · Right-click for more"

// ShowStageNamed is ShowStage for a host, which does not know the type.
func (e *Editor) ShowStageNamed(name string) { e.ShowStage(stage(name)) }

func (e *Editor) applyStageLayout() {
	timing := e.Workspace.Transition
	e.Workspace.Transition = fluidui.Transition{}
	defer func() { e.Workspace.Transition = timing }()
	e.restoring = true
	defer func() { e.restoring = false }()
	state, saved := e.stageLayouts[e.stage]
	if !saved || e.Workspace.Restore(state) != nil {
		e.reportBuild(e.Workspace.Restore(e.stageDefault(e.stage)))
	}
	e.syncStagePanels()
	e.geometryDirty = true
}

// enterStage is what arriving asks of a stage. Code needs something to show, and it
// is the file behind the view the person was looking at.
func (e *Editor) enterStage() {
	if e.stage == stageCode && e.code.panel == nil && e.goCode() {
		e.openFile(e.modelName(), 0)
	}
	if e.stage == stageDeploy {
		e.deployDirty = true
	}
}

// resetStageLayout is Reset layout: this stage's panels go back, and the others stay.
func (e *Editor) resetStageLayout() {
	delete(e.stageLayouts, e.stage)
	e.applyStageLayout()
	e.keepStages()
}

// stageRecord is what is remembered of the stages between sessions.
type stageRecord struct {
	Stage     stage                      `json:"stage"`
	Layouts   map[stage]workspaces.State `json:"layouts"`
	Collapsed []string                   `json:"collapsed,omitempty"` // closed rows in Layers
	Frames    map[string]frameChoice     `json:"frames,omitempty"`    // by project
	// WiringOff is the projects with the canvas's graph turned off. It is on for the rest.
	WiringOff map[string]bool `json:"wiringOff,omitempty"`
	// Stages is the stage each project was left in. Stage is the last of them, which a
	// project not in Stages does not open in: a new project starts in Design.
	Stages map[string]stage `json:"stages,omitempty"`
}

// retiredDeployNode marks the Deploy arrangement with the form across the top. A file
// that remembers it would keep Deploy's panels where the form no longer suits them.
const retiredDeployNode = "deploy-output"

// layoutHolds reports a node of an arrangement.
func layoutHolds(n *workspaces.LayoutNode, id string) bool {
	if n == nil {
		return false
	}
	return n.ID == id || slices.ContainsFunc(n.Children, func(child *workspaces.LayoutNode) bool { return layoutHolds(child, id) })
}

func (e *Editor) keepStages() {
	if e.stagesFile == "" || e.restoring {
		return
	}
	collapsed := slices.Sorted(maps.Keys(e.layers.collapsed))
	shown := e.stage
	if shown == stageComponent {
		shown = stageDesign // what it was showing is not there next time
	}
	if e.start == nil && viewdoc.IsViewFile(e.Path) {
		if e.projectStages == nil {
			e.projectStages = map[string]stage{}
		}
		e.projectStages[e.frameKey()] = shown
	}
	data, err := json.Marshal(stageRecord{shown, e.stageLayouts, collapsed, e.frames, e.wiringOff, e.projectStages})
	if err == nil {
		err = writeFileAtomically(e.stagesFile, data)
	}
	if err != nil {
		e.Status = "Panel layout not saved: " + err.Error()
	}
}

// withTargetsPanel gives a layout saved before the panel existed a place for it, without
// which the workspace would refuse the layout and the person's arrangement would go.
// It is withdrawn until it is wanted, so that where it is changes nothing until then.
func withTargetsPanel(state workspaces.State) workspaces.State {
	if state.Root == nil || slices.ContainsFunc(state.Panels, func(p workspaces.PanelState) bool { return p.ID == targetsPanel }) {
		return state
	}
	state.Panels = append(slices.Clone(state.Panels), workspaces.PanelState{ID: targetsPanel, Side: workspaces.Bottom, Visible: true})
	state.Shares = maps.Clone(state.Shares)
	if state.Shares == nil {
		state.Shares = map[string]float64{}
	}
	state.Shares[targetsPanel] = 1
	root := state.Root
	if len(root.Tabs) > 0 {
		root = &workspaces.LayoutNode{ID: "adopted-root", Children: []*workspaces.LayoutNode{root}, Sizes: []float64{1}}
	}
	state.Root = &workspaces.LayoutNode{ID: root.ID, Children: append(slices.Clone(root.Children), group(targetsPanel)), Vertical: root.Vertical, Sizes: append(slices.Clone(root.Sizes), 1)}
	return state
}

func (e *Editor) restoreStages(path string) {
	e.stagesFile = path
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var record stageRecord
	if json.Unmarshal(data, &record) != nil || record.Layouts == nil {
		return // an older file, of one arrangement for everything
	}
	e.frames, e.wiringOff = record.Frames, record.WiringOff
	e.stageLayouts = record.Layouts
	for name, state := range e.stageLayouts {
		e.stageLayouts[name] = withTargetsPanel(state)
	}
	if layoutHolds(e.stageLayouts[stageDeploy].Root, retiredDeployNode) {
		delete(e.stageLayouts, stageDeploy)
	}
	e.layers.collapsed = map[string]bool{}
	for _, key := range record.Collapsed {
		e.layers.collapsed[key] = true
	}
	e.projectStages = record.Stages
	e.stage = stageDesign
	if left := e.projectStages[e.frameKey()]; e.stagesAvailable() && slices.ContainsFunc(stages, func(s stageTab) bool { return s.id == left }) {
		e.stage = left
	}
	e.applyStageLayout()
	e.toolbarDirty = true
	e.enterStage()
	e.leaveEmptyCode()
}

// stageForProject goes to the stage the project that has just opened was left in, and to
// Design for one that has not been open: the stage of the last project says nothing
// about a new one, and Deploy has nothing to show a project with nothing in it yet.
func (e *Editor) stageForProject() {
	if e.stagesFile == "" || e.start != nil || !viewdoc.IsViewFile(e.Path) {
		return
	}
	want := stageDesign
	if left, ok := e.projectStages[e.frameKey()]; ok && slices.ContainsFunc(stages, func(s stageTab) bool { return s.id == left }) {
		want = left
	}
	if want != e.stage && e.stage != stageComponent {
		e.ShowStage(want)
	}
}

// leaveEmptyCode goes to Design if Code has nothing of this project to show, which is
// where a project starts: an empty editor says nothing about what to do first.
func (e *Editor) leaveEmptyCode() {
	if e.stage == stageCode && (e.code.panel == nil || e.code.panel.view != e.Path) {
		if e.code.panel != nil {
			e.code.closeAll()
		}
		e.ShowStage(stageDesign)
	}
}

// navItem is one control at the right of the navbar.
type navItem struct {
	id    string // empty keeps the space for something that is not there now
	width float64
	space bool // a wider gap before it, between things that do different kinds of job
}

const (
	navHeight      = 52.
	navControl     = 34.
	navIcon        = 34.
	navInset       = 14.
	navGap         = 6.
	navGroupGap    = 14.
	navPicker      = 196.
	navPickerWide  = 260.
	navPickerLeast = 60.
	navPickerNamed = 120. // what a project's name needs to be read
	navTabHeight   = 34.
	navLogoHeight  = 26.
	navLogoGap     = 26.                        // between the logo and the project's name
	navLogoLift    = 2.4                        // its lettering sits low in its box: this centres it on the bar
	navLightsGap   = 12.                        // between the window's own controls and the logo
	navLogoWidth   = navLogoHeight * 1291 / 314 // the logo's own proportions
	navTabCompact  = 42.
)

// TopBar is how the window meets the navbar, which differs by platform. macOS has no
// title bar: the navbar is that bar, its traffic lights sit in it and its empty space
// moves the window. Elsewhere the window's title bar and menu bar are above it.
type TopBar struct {
	// Lights is what the window's own controls keep at the left of the bar.
	Lights float64
	// Drag makes the bar's empty space move the window.
	Drag bool
	// Height is the bar's height. Zero is the usual one.
	Height float64
	// Menu puts the application menu behind a button at the bar's start, for a window
	// with no menu bar of its own; Controls puts the window's controls at its end, for
	// one with no frame. See OnWindowControl.
	Menu, Controls bool
}

// SetTopBar says how the window meets the navbar, for instance when going full screen
// takes the traffic lights away.
func (e *Editor) SetTopBar(bar TopBar) {
	e.bar = bar
	e.widgets[topBarStrip].WindowDrag = bar.Drag
	e.toolbarDirty = true
}

func (e *Editor) barHeight() float64 {
	if e.bar.Height > 0 {
		return e.bar.Height
	}
	return navHeight
}

// navItems is what applies where the person is, and nothing else. What is out of the
// way is in the menu at the end and the application menu.
func (e *Editor) navItems() []navItem {
	var items []navItem
	item := func(id string, width float64) { items = append(items, navItem{id: id, width: width}) }
	spaced := func(id string, width float64) { items = append(items, navItem{id: id, width: width, space: true}) }
	running := e.console.job != nil
	run := func() {
		id, width := "run-app", e.buttonWidth("Run", "Stop", "Debug")+22
		if running {
			id = "stop-app"
		}
		spaced(id, width)
		if e.AppRunning() && !e.console.stopping && e.OnRun != nil {
			item("restart-app", e.buttonWidth("Restart fresh")+22)
		}
		if !running && e.OnDebug != nil {
			item("debug-app", e.buttonWidth("Run", "Stop", "Debug")+22) // a pair, the same size
		}
	}
	e.widgets["editor:build-app"].Text, e.widgets["editor:run-app"].Text, e.widgets["editor:stop-app"].Text = "Build", "Run", "Stop"
	e.widgets["editor:debug-app"].Text = "Debug"
	switch {
	case !e.stagesAvailable():
		spaced("build-app", e.buttonWidth("Build")+22)
		run()
	case e.onCanvas():
		// Undo, redo, zoom and preview are the canvas's, in its panel's header: the
		// navbar keeps to what every stage has, so it does not reflow between them.
		run()
	case e.stage == stageCode:
		run()
	case e.stage == stageTest:
		run()
		if e.AppRunning() && e.OnShowApp != nil {
			item("show-app", e.buttonWidth("Show app"))
		}
	case e.stage == stageDeploy:
		// Run or Stop: Run is on every stage, and the tabs stay put as a build starts
		// and ends.
		if running {
			spaced("stop-app", e.buttonWidth("Run", "Stop", "Debug")+22)
		} else {
			spaced("run-app", e.buttonWidth("Run", "Stop", "Debug")+22)
		}
		// Build and Package are the Deploy panel's, beside what they make.
	}
	spaced("save", navIcon) // always here, so that the bar does not shift when something changes
	spaced("theme", navIcon)
	item("more", navIcon)
	return items
}

var navControls = []string{"run-app", "debug-app", "stop-app", "restart-app", "show-app", "build-app", "save", "theme", "more"}

// layoutToolbar places the navbar and returns its height: the view on the left, where
// the person is in the middle, and what applies there on the right.
func (e *Editor) layoutToolbar(bounds fluidui.Rect) float64 {
	if e.start != nil {
		return e.startHeader(bounds)
	}
	height := e.barHeight()
	y := bounds.Y + (height-navControl)/2
	shown := map[string]bool{}
	x := bounds.X + bounds.W - navInset
	if _, controls := e.layoutTitleBar(bounds, height); controls > 0 {
		x = bounds.X + bounds.W - controls - 4 // the window's own controls are at the end
	}
	items := e.navItems()
	for i := len(items) - 1; i >= 0; i-- {
		it := items[i]
		x -= it.width
		if it.id != "" {
			shown[it.id] = true
			e.widgets["editor:"+it.id].Bounds = fluidui.Rect{X: x, Y: y, W: it.width, H: navControl}
		}
		if it.space {
			x -= navGroupGap
		} else {
			x -= navGap
		}
	}
	for _, id := range navControls {
		e.widgets["editor:"+id].Hidden = !shown[id]
	}

	// From the left: the window's own controls where it has them, or the menu, the logo,
	// the project.
	left := e.navLeft(bounds, height)
	e.widgets[topBarStrip].Bounds = fluidui.Rect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: height}
	available := e.stagesAvailable()
	least := navPickerLeast + navGroupGap
	tabs := e.navStages()
	if available {
		least += 8 + float64(len(tabs))*navTabCompact + navGroupGap
	}
	left = e.placeBrand(bounds, height, left, x-left-least)
	// With nothing else to go to, the picker has nothing to offer: the canvas names the window.
	picking := len(e.widgets["editor:window"].Options) > 1
	if e.start == nil {
		e.widgets["editor:window"].Hidden = !picking
	}

	full, widths := 8., map[stage]float64{}
	for _, s := range tabs {
		widths[s.id] = e.stageTabWidth(s.label)
		full += widths[s.id]
	}
	// The tabs keep their names while there is room for them and a project's name.
	named := navPickerNamed
	if e.stage == stageComponent || !picking {
		named = 0 // no project's name is shown, and the tabs can have the room
	}
	compact := available && x-left-full-2*navGroupGap < named
	width := full
	if compact {
		width = 8 + float64(len(tabs))*navTabCompact
	}
	if !available {
		width = 0
	}
	room := x - left - navGroupGap
	if available {
		room -= width + navGroupGap
	}
	picker := min(navPickerWide, max(navPickerLeast, room))
	if bounds.W < 1280 {
		picker = min(navPicker, picker)
	}
	e.widgets["editor:window"].Bounds = fluidui.Rect{X: left, Y: y, W: picker, H: navControl}
	// The tabs stay in the middle of the window for as long as there is room there.
	if picking {
		left += picker + navGroupGap
	}
	start := max(left, min(bounds.X+(bounds.W-width)/2, x-width))
	e.stageTabs = fluidui.Rect{X: start, Y: bounds.Y + (height-navTabHeight-6)/2, W: width, H: navTabHeight + 6}
	tab := start + 3
	e.widgets[stageID(stageComponent)].Hidden = true
	for _, s := range tabs {
		w := e.widgets[stageID(s.id)]
		w.Hidden = !available
		tabWidth := widths[s.id]
		if compact {
			tabWidth = navTabCompact
		}
		w.Bounds = fluidui.Rect{X: tab, Y: e.stageTabs.Y + 3, W: tabWidth, H: navTabHeight}
		tab += tabWidth + 0.5
	}
	e.widgets[stageGlass].Bounds = e.stageTabs.Inset(-12) // it swells past the bar as it moves
	e.widgets[stageGlass].Hidden = !available
	return height
}

func (e *Editor) stageTabWidth(label string) float64 {
	width := float64(len(label)) * 7.6
	if e.UI.MeasureWidget != nil {
		width, _ = e.UI.MeasureWidget(&fluidui.Widget{Kind: fluidui.TextKind, Text: label, Size: 13, Weight: 600})
	}
	return width + 15 + 6 + 2*13
}

// mountNavbar adds what the navbar has beyond the toolbar's old buttons.
func (e *Editor) mountNavbar() error {
	for _, s := range append(slices.Clone(stages), componentTab) {
		id := s.id
		icon, _ := lucide.Lookup(s.icon)
		if err := e.add(&fluidui.Widget{ID: stageID(id), Kind: fluidui.ButtonKind, Text: s.label, Tooltip: fmt.Sprintf("%s (%s)", s.label, keyName(s.key)), Variant: fluidui.Ghost, Hidden: true, PaintControl: e.paintStageTab(id, icon), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.ShowStage(id)
			}
		}}); err != nil {
			return err
		}
	}
	if err := e.add(&fluidui.Widget{ID: stageGlass, Kind: fluidui.CustomKind, Inert: true, Hidden: true, Paint: e.paintStageGlass}); err != nil {
		return err
	}
	more, _ := lucide.Lookup("ellipsis")
	if err := e.add(&fluidui.Widget{ID: "editor:more", Kind: fluidui.DropdownKind, Text: "More", Tooltip: "Project and layout", Variant: fluidui.Ghost, PaintControl: paintIconButton(func() lucide.Icon { return more }), Options: []fluidui.SelectOption{
		{Value: "project", Label: "Project…", Shortcut: keyName(fluidui.KeyO)}, {Value: "settings", Label: "Settings…", Shortcut: keyName(fluidui.KeyComma)}, {Value: "start", Label: "Start screen…"}, {Value: "reset", Label: "Reset layout"}, {Value: "tour", Label: e.tour.entry()}, {Value: menuReleaseNotes, Label: "What's new"},
	}, OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Click && ev.Value != nil {
			e.RunMenuCommand(fmt.Sprint(ev.Value))
		}
	}}); err != nil {
		return err
	}
	undo, _ := lucide.Lookup("undo-2")
	redo, _ := lucide.Lookup("redo-2")
	sun, _ := lucide.Lookup("sun")
	moon, _ := lucide.Lookup("moon")
	e.widgets["editor:undo"].PaintControl = paintIconButton(func() lucide.Icon { return undo })
	e.widgets["editor:redo"].PaintControl = paintIconButton(func() lucide.Icon { return redo })
	monitor, _ := lucide.Lookup("monitor")
	e.widgets["editor:theme"].PaintControl = paintIconButton(func() lucide.Icon {
		switch e.appearanceChoice() {
		case "light":
			return sun
		case "dark":
			return moon
		}
		return monitor
	})
	eye, _ := lucide.Lookup("eye")
	pencil, _ := lucide.Lookup("pencil")
	save, _ := lucide.Lookup("save")
	e.widgets["editor:preview"].PaintControl = paintIconButton(func() lucide.Icon {
		if e.Preview {
			return pencil
		}
		return eye
	})
	e.widgets["editor:save"].PaintControl = paintSaveButton(save)
	e.widgets["editor:save"].Tooltip = "Save all (" + keyName(fluidui.KeyS) + ")"
	e.widgets["editor:preview"].Tooltip = "Try the interface, or go back to editing it"
	e.widgets["editor:run-app"].Variant = fluidui.Default
	e.widgets["editor:undo"].Tooltip, e.widgets["editor:redo"].Tooltip = "Undo ("+keyName(fluidui.KeyZ)+")", "Redo"
	e.widgets["editor:run-app"].Icon, e.widgets["editor:stop-app"].Icon = "play", "square"
	e.widgets["editor:debug-app"].Icon = "bug"
	e.widgets["editor:restart-app"].Icon = "rotate-ccw"
	e.widgets["editor:restart-app"].Tooltip = "Stop the app and start it again with its state cleared"
	e.widgets["editor:debug-app"].Tooltip = "Run the app with the debugger, which stops at breakpoints (F5)"
	e.widgets["editor:build-app"].Icon = "hammer"
	e.widgets["editor:save"].Variant = fluidui.Default
	e.widgets["editor:window"].Variant = fluidui.Ghost
	return nil
}

// keyName is how a shortcut reads in a tooltip here.
func keyName(key fluidui.Key) string {
	return AppCommand{Key: key}.shortcutText()
}

// paintSaveButton is the icon, with a dot when there is something to save. It is off and
// quiet when there is nothing.
func paintSaveButton(icon lucide.Icon) func(*fluidui.Renderer, *fluidui.Widget, fluidui.ControlState) bool {
	plain := paintIconButton(func() lucide.Icon { return icon })
	return func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
		plain(r, w, state)
		if !state.Disabled {
			r.Fill(fluidui.Rect{X: w.Bounds.X + w.Bounds.W - 11, Y: w.Bounds.Y + 5, W: 7, H: 7}, 3.5, r.Theme.Primary)
		}
		return true
	}
}

// paintIconButton draws a toolbar control that is its icon alone. Its text stays on the
// widget, for automation and for screen readers.
func paintIconButton(icon func() lucide.Icon) func(*fluidui.Renderer, *fluidui.Widget, fluidui.ControlState) bool {
	return func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
		b := w.Bounds
		ink := color.Color(r.Theme.Foreground)
		if state.Disabled {
			ink = withAlpha(r.Theme.MutedForeground, 110)
		} else if state.Hovered || state.Pressed {
			r.Fill(b, r.Theme.Corner(fluidui.RadiusMD), r.Theme.Muted)
		}
		if state.Focused {
			r.Border(b, r.Theme.Corner(fluidui.RadiusMD), 1, r.Theme.Ring)
		}
		_ = r.DrawIcon(fluidui.Rect{X: b.X + (b.W-17)/2, Y: b.Y + (b.H-17)/2, W: 17, H: 17}, icon(), fluidui.IconOptions{Color: ink, StrokeWidth: 1.75, AbsoluteStrokeWidth: true})
		return true
	}
}

func mixInk(from, to color.NRGBA, t float64) color.NRGBA {
	t = max(0, min(1, t))
	part := func(a, b uint8) uint8 { return uint8(float64(a) + (float64(b)-float64(a))*t + .5) }
	return color.NRGBA{R: part(from.R, to.R), G: part(from.G, to.G), B: part(from.B, to.B), A: part(from.A, to.A)}
}

func withAlpha(c color.Color, alpha uint8) color.NRGBA {
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	n.A = alpha
	return n
}

// stageBadge is the one thing a tab says about what is going on there, from anywhere:
// a problem in the code, the app running, a build under way.
func (e *Editor) stageBadge(s stage) color.NRGBA {
	c := &e.console
	switch s {
	case stageDesign:
		if e.design().Dirty() {
			return color.NRGBA{R: 225, G: 165, B: 40, A: 255}
		}
	case stageComponent:
		if e.component != nil && e.component.doc.Dirty() {
			return color.NRGBA{R: 225, G: 165, B: 40, A: 255}
		}
	case stageCode:
		if e.compileProblemShown() {
			return color.NRGBA{R: 225, G: 60, B: 60, A: 255}
		}
		if e.code.panel != nil && e.code.dirty() {
			return color.NRGBA{R: 225, G: 165, B: 40, A: 255}
		}
	case stageTest:
		if c.job != nil && c.kind == RunJob {
			return color.NRGBA{R: 40, G: 180, B: 100, A: 255}
		}
	case stageDeploy:
		if c.job != nil && c.kind != RunJob {
			return color.NRGBA{R: 225, G: 165, B: 40, A: 255}
		}
	}
	return color.NRGBA{}
}

func (e *Editor) compileProblemShown() bool { return e.console.banner.kind == compileBanner }

func (e *Editor) paintStageTab(s stage, icon lucide.Icon) func(*fluidui.Renderer, *fluidui.Widget, fluidui.ControlState) bool {
	return func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
		b := w.Bounds
		corner := r.Theme.Corner(fluidui.RadiusMD)
		ink, weight := r.Theme.MutedForeground, 500
		// The highlight is painted over the tabs: see paintStageGlass.
		covered := e.stageCovered(b)
		if covered > .5 {
			weight = 600
		}
		if state.Hovered || state.Pressed {
			covered = 1
		}
		ink = mixInk(ink, r.Theme.Foreground, covered)
		if state.Focused {
			r.Border(b, corner, 1, r.Theme.Ring)
		}
		mark := fluidui.Rect{X: b.X + 13, Y: b.Y + (b.H-15)/2, W: 15, H: 15}
		named := b.W > navTabCompact // with no room for it, the name is in the tooltip
		if !named {
			mark.X = b.X + (b.W-mark.W)/2
		}
		_ = r.DrawIcon(mark, icon, fluidui.IconOptions{Color: ink, StrokeWidth: 1.75, AbsoluteStrokeWidth: true})
		if named {
			r.Text(fluidui.Rect{X: mark.X + mark.W + 6, Y: b.Y + (b.H-18)/2, W: b.W - 34, H: 18}, w.Text, 13, weight, ink, false)
		}
		if badge := e.stageBadge(s); badge.A != 0 {
			r.Fill(fluidui.Rect{X: mark.X + mark.W - 3, Y: mark.Y - 3, W: 7, H: 7}, 3.5, badge)
		}
		return true
	}
}

// navLeft is where the navbar's own content starts: after the window's controls where it
// has them, or after the menu.
func (e *Editor) navLeft(bounds fluidui.Rect, height float64) float64 {
	left := bounds.X + navInset
	if e.bar.Lights > 0 {
		left = bounds.X + e.bar.Lights + navLightsGap
	}
	if menuRoom, _ := e.layoutTitleBar(bounds, height); menuRoom > 0 {
		left = bounds.X + menuRoom + 4
	}
	return left
}

// placeBrand puts the Wails logo and the Constructor wordmark at left, in the room
// there is, and returns where what follows them starts. The logo is the first thing to
// go when there is no room: it does no work here.
func (e *Editor) placeBrand(bounds fluidui.Rect, height, left, room float64) float64 {
	logo, mark := e.widgets[navLogo], e.widgets[navWordmark]
	logo.Hidden = room < navLogoWidth+navLogoGap
	mark.Hidden = room < navLogoWidth+wordmarkGap+wordmarkWidth+navLogoGap
	if logo.Hidden {
		return left
	}
	logo.Bounds = fluidui.Rect{X: left, Y: bounds.Y + (height-navLogoHeight)/2 - navLogoLift, W: navLogoWidth, H: navLogoHeight}
	left += navLogoWidth
	if !mark.Hidden {
		mark.Bounds = fluidui.Rect{X: left + wordmarkGap, Y: bounds.Y + (height-wordmarkHeight)/2 - wordmarkLift, W: wordmarkWidth, H: wordmarkHeight}
		left += wordmarkGap + wordmarkWidth
	}
	return left + navLogoGap
}

// paintNavbar is what the navbar has behind its controls.
func (e *Editor) paintNavbar(r *fluidui.Renderer) {
	line := fluidui.Rect{X: e.bounds.X, Y: e.bounds.Y + e.barHeight() - 1, W: e.bounds.W, H: 1}
	r.Fill(line, 0, e.Theme.Border)
	e.paintBrandLine(r, line)
	if e.start == nil && e.stagesAvailable() {
		r.Fill(e.stageTabs, e.Theme.Corner(fluidui.RadiusLG), e.Theme.Muted)
		e.paintStagePill(r)
	}
}

// jobLine says at the foot of every stage what is running, wherever that was started.
func (e *Editor) jobLine() (string, color.NRGBA) {
	c := &e.console
	switch {
	case e.compileProblemShown():
		return "Does not compile", e.stageBadge(stageCode)
	case c.job != nil && c.kind == RunJob:
		return c.headline, e.stageBadge(stageTest)
	case c.job != nil:
		return c.headline, e.stageBadge(stageDeploy)
	}
	return "", color.NRGBA{}
}

// mountStagePanels adds what is new in Code and Deploy.
func (e *Editor) mountStagePanels() error {
	host := e.Workspace.ContentID(deployPanelID)
	if err := e.mountDeploy(host); err != nil {
		return err
	}
	if err := e.pipeline.mount(e.Workspace.ContentID(pipelinePanel)); err != nil {
		return err
	}
	if err := e.mountTargets(e.Workspace.ContentID(targetsPanel)); err != nil {
		return err
	}
	if err := e.mountCodeSplash(); err != nil {
		return err
	}
	if err := e.mountPanelSizer(); err != nil {
		return err
	}
	if err := e.mountTitleBar(); err != nil {
		return err
	}
	if err := e.mountFilesTree(e.Workspace.ContentID(filesPanelID)); err != nil {
		return err
	}
	// The project's folders, or what it is made of.
	if err := e.mountPanelViews(filesPanelID, []panelView{{filesViewFiles, "Files", "folder-tree"}, {filesViewProject, "Project", "package"}}, filesViewFiles, func(view string) {
		t := &e.code.tree
		t.project, t.shown = view == filesViewProject, ""
		t.listed = t.listed.AddDate(-1, 0, 0) // look now
		e.syncFilesTree()
	}); err != nil {
		return err
	}
	return e.add(&fluidui.Widget{ID: "problems:rows", Parent: e.Workspace.ContentID(problemsPanel), Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(400), Padding: fluidui.AllEdges(6), Gap: 2}})
}

// layoutStagePanels sizes what lays itself out by the panel it is in.
func (e *Editor) layoutStagePanels() {
	if b, ok := e.Workspace.ContentBounds(deployPanelID); ok {
		e.layoutDeploy(b)
	}
	if b, ok := e.Workspace.ContentBounds(pipelinePanel); ok {
		e.pipeline.layout(b)
	}
	if b, ok := e.Workspace.ContentBounds(targetsPanel); ok {
		e.targets.layout(b)
	}
	if b, ok := e.Workspace.ContentBounds(filesPanelID); ok {
		e.widgets[filesTree].Bounds = fluidui.Rect{X: 4, Y: 6, W: max(4, b.W-8), H: max(4, b.H-10)}
	}
	if b, ok := e.Workspace.ContentBounds(problemsPanel); ok {
		e.widgets["problems:rows"].Flex.Width = fluidui.Px(b.W)
	}
}

// paintFileRow draws a row of the file list as a list does: from the left, the name
// standing out from the folder it is in.
func paintFileRow(current bool) func(*fluidui.Renderer, *fluidui.Widget, fluidui.ControlState) bool {
	return func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
		b := w.Bounds
		corner := r.Theme.Corner(fluidui.RadiusSM)
		if current || state.Hovered || state.Pressed {
			r.Fill(b, corner, r.Theme.Muted)
		}
		if state.Focused {
			r.Border(b, corner, 1, r.Theme.Ring)
		}
		folder, name := path.Split(w.Text)
		x, y := b.X+10, b.Y+(b.H-18)/2
		if folder != "" {
			width, _ := r.Measure(folder, 13, 400)
			r.Text(fluidui.Rect{X: x, Y: y, W: min(width, b.W-20), H: 18}, folder, 13, 400, r.Theme.MutedForeground, false)
			x += width
		}
		weight := 400
		if current {
			weight = 600
		}
		r.Text(fluidui.Rect{X: x, Y: y, W: max(0, b.X+b.W-10-x), H: 18}, name, 13, weight, r.Theme.Foreground, false)
		return true
	}
}

// problemColumns are where the Problems table's columns begin, from a row's left edge:
// what kind of problem, the file, the line, and what is wrong, which takes the rest.
var problemColumns = [4]float64{10, 82, 262, 314}

// paintProblemHead names the Problems table's columns.
func paintProblemHead(r *fluidui.Renderer, b fluidui.Rect) {
	for i, name := range []string{"Kind", "File", "Line", "Problem"} {
		x := b.X + problemColumns[i]
		width := b.X + b.W - 10 - x
		if i+1 < len(problemColumns) {
			width = problemColumns[i+1] - problemColumns[i] - 8
		}
		r.Text(fluidui.Rect{X: x, Y: b.Y + (b.H-16)/2, W: max(0, width), H: 16}, name, 11, 600, r.Theme.MutedForeground, false)
	}
	r.Fill(fluidui.Rect{X: b.X, Y: b.Y + b.H - 1, W: b.W, H: 1}, 0, r.Theme.Border)
}

// paintProblemRow draws one problem as a row of the table, each part in its column
// and from the left, so that files, lines and messages line up down the list.
func paintProblemRow(issue compileIssue) func(*fluidui.Renderer, *fluidui.Widget, fluidui.ControlState) bool {
	kind, message := "Error", issue.message
	if rest, ok := strings.CutPrefix(message, "warning: "); ok {
		kind, message = "Warning", rest
	}
	file := filepath.ToSlash(issue.file)
	return func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
		b := w.Bounds
		corner := r.Theme.Corner(fluidui.RadiusSM)
		if state.Hovered || state.Pressed {
			r.Fill(b, corner, r.Theme.Muted)
		}
		if state.Focused {
			r.Border(b, corner, 1, r.Theme.Ring)
		}
		y := b.Y + (b.H-18)/2
		cell := func(i int, text string, weight int, ink color.Color) {
			x := b.X + problemColumns[i]
			width := b.X + b.W - 10 - x
			if i+1 < len(problemColumns) {
				width = problemColumns[i+1] - problemColumns[i] - 8
			}
			r.Text(fluidui.Rect{X: x, Y: y, W: max(0, width), H: 18}, text, 12, weight, ink, false)
		}
		kindInk := color.Color(r.Theme.Destructive)
		if kind == "Warning" {
			kindInk = r.Theme.MutedForeground
		}
		cell(0, kind, 600, kindInk)
		cell(1, file, 400, r.Theme.MutedForeground)
		cell(2, strconv.Itoa(issue.line), 400, r.Theme.MutedForeground)
		cell(3, message, 400, r.Theme.Foreground)
		return true
	}
}

// compileIssue is one line of the compiler's, for the Problems panel.
type compileIssue struct {
	file    string
	line    int
	message string
}

// syncProblems keeps the Problems panel true to the compile and to what gopls finds.
func (e *Editor) syncProblems() bool {
	key := fmt.Sprint(e.console.issues, e.code.diagnostics.stamp, e.designProblemsKey())
	if key == e.problemsShown {
		return false
	}
	e.problemsShown = key
	issues := e.problems()
	rows := []*fluidui.Widget{{ID: "problems:rows", Parent: e.Workspace.ContentID(problemsPanel), Kind: fluidui.FlexKind, Flex: e.widgets["problems:rows"].Flex}}
	if len(issues) > 0 {
		rows = append(rows, &fluidui.Widget{ID: "problems:head", Parent: "problems:rows", Kind: fluidui.CustomKind, Inert: true, Flex: &fluidui.FlexStyle{Height: fluidui.Px(24), AlignSelf: fluidui.AlignStretch, NoShrink: true}, Paint: paintProblemHead})
	}
	for i, issue := range issues {
		text := fmt.Sprintf("%s:%d  %s", filepath.Base(issue.file), issue.line, issue.message)
		rows = append(rows, &fluidui.Widget{ID: fmt.Sprintf("problems:row:%d", i), Parent: "problems:rows", Kind: fluidui.ButtonKind, Text: text, Tooltip: text, Size: 12, Variant: fluidui.Ghost, Flex: &fluidui.FlexStyle{Height: fluidui.Px(26), AlignSelf: fluidui.AlignStretch, NoShrink: true}, PaintControl: paintProblemRow(issue), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.openProblem(issue.file, issue.line, "this problem")
			}
		}})
	}
	design := e.designProblemRows() // editor_problems_design.go
	rows = append(rows, design...)
	if len(issues) == 0 && len(design) == 0 {
		rows = append(rows, &fluidui.Widget{ID: "problems:none", Parent: "problems:rows", Kind: fluidui.TextKind, Text: "Nothing to fix. Problems in the code appear here as you type, and compile errors from a run or a save.", Size: 12, Flex: &fluidui.FlexStyle{Height: fluidui.Px(26)}})
	}
	e.reportBuild(e.UI.Replace("problems:rows", rows...))
	e.widgets["problems:rows"] = rows[0]
	return true
}
