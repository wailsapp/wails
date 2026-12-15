package constructor

import (
	"fmt"
	"image/color"
	"io/fs"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

const (
	pipelinePanel = "pipeline"
	pipelineGraph = "editor:pipeline"
	pipelineEmpty = "editor:pipeline-empty"

	pipelineRefresh = 200 * time.Millisecond // how often a running step's clock moves
)

// stepState is how far a step of the pipeline has got.
type stepState int

const (
	stepWaiting stepState = iota
	stepRunning
	stepDone
	stepCurrent // nothing it depends on changed, so the build left it alone
	stepFailed
	stepStopped
	stepSkipped
)

// pipelineStep is a node of the picture of Build or Package. In a Wake project a step is
// a step of the plan, and Wake's events move it. In a project made before Wake, tasks are
// the Taskfile tasks that are this step, by the end of their names: their lines in the
// command's output are the only thing that moves it, so the picture cannot say more than
// the command did.
type pipelineStep struct {
	id, label, icon string
	what            string // what it does, until there is something better to say
	tasks           []string
	kind, output    string // Wake's kind of step, and where its plan says the result goes
	after           []string
	column          int    // how far along the command it comes, which its output only goes forward through
	makes           string // the end of the name of the file it leaves in bin

	state   stepState
	started time.Time
	took    time.Duration
	note    string
	made    string // the file it left, to reveal
}

// pipeline is what the panel shows: the plan, and how the last command went through it.
type pipeline struct {
	// e is the editor whose Pipeline panel this is, which its methods reach through it.
	e        *Editor
	graph    *fluidui.Flow
	steps    []pipelineStep
	planned  string // the formats the steps were planned from
	ink      color.NRGBA
	running  bool
	reached  int // the column the command has got to
	painted  time.Time
	bounds   fluidui.Rect
	arranged pipelineArrangement

	wake       bool              // the steps are a Wake plan's, moved by events
	owners     map[string]string // a hidden step's visible one
	published  []string          // what the last build left, from the project folder
	lastTag    string            // the step the Console last named
	plans      chan planResult
	planSerial int
}

func (s *pipelineStep) runs(task string) bool {
	return slices.ContainsFunc(s.tasks, func(name string) bool { return task == name || strings.HasSuffix(task, ":"+name) })
}

// packageSteps is what Package does on a system, for the formats a project chose.
func packageSteps(system string, formats []string) []pipelineStep {
	settings := pipelineStep{id: "settings", label: "Settings", icon: "settings", what: "From config.yml", tasks: []string{"update:build-assets", "generate:dotdesktop"}}
	code := pipelineStep{id: "code", label: "Code", icon: "code", what: "Modules and views", tasks: []string{"go:mod:tidy", "build:frontend", "sync"}}
	icons := pipelineStep{id: "icons", label: "Icons", icon: "image", what: "From appicon.png", tasks: []string{"generate:icons"}}
	compile := pipelineStep{id: "compile", label: "Compile", icon: "hammer", what: "go build", tasks: []string{"build:native", "build:binary"}, column: 1, after: []string{"settings", "code"}}
	want := func(format string) bool { return slices.Contains(formats, format) }
	switch system {
	case "darwin":
		icons.column = 1
		steps := []pipelineStep{settings, code, icons, compile,
			{id: "app", label: "App", icon: "app-window", what: ".app bundle", tasks: []string{"create:app:bundle"}, column: 2, after: []string{"compile", "icons"}, makes: ".app"},
			{id: "sign", label: "Sign", icon: "shield-check", what: "Ad hoc", tasks: []string{"codesign:adhoc"}, column: 3, after: []string{"app"}}}
		if want("dmg") {
			steps = append(steps, pipelineStep{id: "dmg", label: "Disk image", icon: "hard-drive", what: "Drag to Applications", tasks: []string{"create:dmg"}, column: 4, after: []string{"sign"}, makes: ".dmg"})
		}
		return steps
	case "windows":
		compile.column, compile.makes = 2, ".exe"
		compile.after = []string{"settings", "code", "resources"}
		steps := []pipelineStep{settings, code, icons,
			{id: "resources", label: "Resources", icon: "file-cog", what: "Icon and version", tasks: []string{"generate:syso"}, column: 1, after: []string{"icons"}}, compile}
		if want("nsis") {
			steps = append(steps, pipelineStep{id: "installer", label: "Installer", icon: "package", what: "NSIS", tasks: []string{"create:nsis:installer"}, column: 3, after: []string{"compile"}, makes: "-installer.exe"})
		}
		return steps
	}
	steps := []pipelineStep{settings, code, compile}
	for _, format := range []pipelineStep{
		{id: "deb", label: "Debian", icon: "package", what: ".deb", tasks: []string{"generate:deb"}, makes: ".deb"},
		{id: "rpm", label: "Fedora", icon: "package", what: ".rpm", tasks: []string{"generate:rpm"}, makes: ".rpm"},
		{id: "archlinux", label: "Arch", icon: "package", what: ".pkg.tar.zst", tasks: []string{"generate:aur"}, makes: ".pkg.tar.zst"},
		{id: "appimage", label: "AppImage", icon: "package", what: "Brings GTK with it", tasks: []string{"appimage:try", "create:appimage"}, makes: ".AppImage"},
	} {
		if want(format.id) {
			format.column, format.after = 2, []string{"compile"}
			steps = append(steps, format)
		}
	}
	return steps
}

// buildSteps is the part of Package that Build does.
func buildSteps(system string) []pipelineStep {
	var steps []pipelineStep
	for _, step := range packageSteps(system, nil) {
		if step.id == "settings" || step.id == "app" || step.id == "sign" {
			continue
		}
		if system != "windows" && step.id == "icons" {
			continue
		}
		step.after = slices.DeleteFunc(step.after, func(id string) bool { return id == "settings" })
		steps = append(steps, step)
	}
	return steps
}

// PackagePipelineTasks is every step's tasks by step, which lets a test hold the picture
// to what the template's Taskfile really runs.
func PackagePipelineTasks(system string, formats []string) map[string][]string {
	tasks := map[string][]string{}
	for _, step := range packageSteps(system, formats) {
		tasks[step.id] = step.tasks
	}
	return tasks
}

func (p *pipeline) mount(host string) error {
	e := p.e
	if err := e.add(&fluidui.Widget{ID: pipelineEmpty, Parent: host, Kind: fluidui.TextKind, Size: 12, Text: "Build and Package draw their steps here, in a project made with wails3 init.", Flex: absolute(12, 12, 4, 20)}); err != nil {
		return err
	}
	p.graph = fluidui.NewFlow(pipelineGraph, fluidui.FlowProps{
		Label: "The steps of Build and Package", FitView: true, FitPadding: pipelineFitPadding,
		FitMinZoom: pipelineReadableZoom, FitMaxZoom: pipelineLargestFit, MinZoom: .3, MaxZoom: 2,
		NodeWidth: pipelineNodeWidth, NodeHeight: pipelineNodeHeight,
		Interaction: &fluidui.FlowInteraction{PanOnDrag: true, ZoomOnScroll: true, ElementsSelectable: true},
		HideMiniMap: true, HideControls: true, HideHandles: true, Background: fluidui.FlowBackgroundNone,
		DefaultMarkerEnd: flow.MarkerArrowClosed, DefaultEdgeType: flow.EdgeSmoothStep,
		OnNodeClick: e.pipelineClick,
	})
	if err := e.UI.AddChildTree(host, p.graph.Element); err != nil {
		return err
	}
	root := p.graph.Root()
	root.Flex = absolute(0, 0, 4, 4)
	e.widgets[root.ID] = root
	return nil
}

func (p *pipeline) layout(b fluidui.Rect) {
	e := p.e
	place(e.widgets[pipelineGraph], 0, 0, b.W, b.H)
	place(e.widgets[pipelineEmpty], 12, 12, max(4, b.W-24), 20)
	if b.W != p.bounds.W || b.H != p.bounds.H {
		p.bounds = b
		p.draw(time.Now())
	}
}

// plan draws what a command would do. It starts again only when the formats
// change, so that the last run, Build's or Package's, stays to be read.
func (p *pipeline) plan(kind JobKind) {
	e := p.e
	configPath := buildConfigPath(e.Path)
	empty := configPath == ""
	e.widgets[pipelineEmpty].Hidden = !empty
	e.widgets[pipelineGraph].Hidden = empty
	if empty {
		p.steps, p.planned = nil, ""
		return
	}
	if wakeConfig(configPath) {
		p.planWake(configPath)
		return
	}
	p.wake = false
	formats, err := chosenFormats(configPath)
	if err != nil {
		formats = nil
	}
	key := fmt.Sprint(formats)
	if key == p.planned {
		return
	}
	p.planned = key
	if kind == BuildJob {
		p.steps = buildSteps(runtime.GOOS)
	} else {
		p.steps = packageSteps(runtime.GOOS, formats)
	}
	p.draw(time.Now())
}

func (p *pipeline) start(kind JobKind) {
	e := p.e
	if kind == RunJob {
		return
	}
	if configPath := buildConfigPath(e.Path); !wakeConfig(configPath) {
		p.planned = ""
		p.plan(kind)
	}
	if e.packageProblem != "" {
		e.packageProblem, e.deployDirty = "", true
	}
	for i := range p.steps {
		step := &p.steps[i]
		step.state, step.took, step.note, step.made = stepWaiting, 0, "", ""
	}
	p.running, p.reached = true, 0
	p.draw(time.Now())
}

// follow moves the picture on from a line of the command's output.
func (p *pipeline) follow(line string) {
	if !p.running || p.wake {
		return
	}
	now := time.Now()
	if match := upToDateTask.FindStringSubmatch(line); match != nil {
		if step := p.step(match[1]); step != nil && step.state == stepWaiting {
			step.state = stepCurrent
		}
	} else if match := startedTask.FindStringSubmatch(line); match != nil {
		// Only forward: AppImage's task builds the program again from the top, and that
		// is time spent on the AppImage rather than on steps that have finished.
		if step := p.step(match[1]); step != nil && step.column >= p.reached && (step.state == stepWaiting || step.state == stepCurrent) {
			p.finishRunning(now)
			step.state, step.started = stepRunning, now
			p.reached = step.column
		}
	} else if strings.Contains(line, "makensis not found") {
		if step := p.stepByID("installer"); step != nil {
			step.state, step.note = stepSkipped, "Needs NSIS"
		}
	} else if strings.HasPrefix(line, "No AppImage") {
		if step := p.stepByID("appimage"); step != nil {
			p.finishRunning(now)
			step.state, step.note = stepSkipped, "Could not be made"
		}
	}
	p.draw(now)
}

var (
	startedTask  = regexp.MustCompile(`^task: \[([^\]]+)\]`)
	upToDateTask = regexp.MustCompile(`^task: Task "([^"]+)" is up to date`)
)

func (p *pipeline) step(task string) *pipelineStep {
	for i := range p.steps {
		if p.steps[i].runs(task) {
			return &p.steps[i]
		}
	}
	return nil
}

func (p *pipeline) stepByID(id string) *pipelineStep {
	for i := range p.steps {
		if p.steps[i].id == id {
			return &p.steps[i]
		}
	}
	return nil
}

func (p *pipeline) finishRunning(now time.Time) {
	for i := range p.steps {
		if step := &p.steps[i]; step.state == stepRunning {
			step.state = stepDone
			step.took = now.Sub(step.started)
		}
	}
}

// end settles the picture. A step that was never reached by a command that
// worked had nothing to do; one that failed is the one that was running.
func (p *pipeline) end(kind JobKind, err error, stopping bool) {
	if kind == RunJob || !p.running {
		return
	}
	p.running = false
	now := time.Now()
	failed := false
	for i := range p.steps {
		step := &p.steps[i]
		switch {
		case step.state != stepRunning:
		case stopping:
			step.state, step.took = stepStopped, now.Sub(step.started)
		case err != nil:
			step.state, step.took, failed = stepFailed, now.Sub(step.started), true
		}
	}
	// Task's output says only that something failed. Wake names the step, so a guess
	// here could only mark a second one.
	if err != nil && !stopping && !failed && !p.wake {
		for i := range p.steps {
			if p.steps[i].state == stepWaiting {
				p.steps[i].state = stepFailed
				break
			}
		}
	}
	if err == nil && !stopping {
		p.finishRunning(now)
		for i := range p.steps {
			if p.steps[i].state == stepWaiting {
				p.steps[i].state = stepCurrent
			}
		}
	}
	p.draw(now)
}

// made puts what the command left in bin on the steps that made it.
func (p *pipeline) made(files []madeFile) {
	if p.wake {
		return // Wake said where each result went as it finished
	}
	for i := range p.steps {
		step := &p.steps[i]
		for _, file := range files {
			// A program has no ending to go by, and only Compile makes one.
			if step.makes == "" && step.id == "compile" && file.runnable && filepath.Ext(file.name) == "" ||
				step.makes != "" && strings.HasSuffix(file.name, step.makes) {
				step.made, step.note = file.path, sizeOf(file.path)
				break
			}
		}
	}
	p.draw(time.Now())
}

// sizeOf says how big a file or a bundle is.
func sizeOf(path string) string {
	var size int64
	err := filepath.WalkDir(path, func(_ string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if info, err := entry.Info(); err == nil && !entry.IsDir() {
			size += info.Size()
		}
		return nil
	})
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%.1f MB", float64(size)/(1<<20))
}

func (e *Editor) pipelineClick(node flow.Node) {
	step := e.pipeline.stepByID(node.ID)
	if step == nil {
		return
	}
	switch {
	case step.made != "" && e.OnReveal != nil:
		e.OnReveal(step.made)
	case step.state == stepFailed:
		e.surfaceConsole()
	}
}

// stepInk is the colour of a state. Green is not the theme's to give: success is the
// same on every look, like the terminal's.
func (e *Editor) stepInk(state stepState) color.NRGBA {
	switch state {
	case stepRunning:
		return e.Theme.Primary
	case stepDone:
		return color.NRGBA{R: 34, G: 197, B: 94, A: 255}
	case stepFailed:
		return e.Theme.Destructive
	}
	return e.Theme.MutedForeground
}

// stepNote is the line under a step's name.
func stepNote(step *pipelineStep, now time.Time) string {
	took := func(d time.Duration) string {
		if d < time.Minute {
			return fmt.Sprintf("%.1f s", d.Seconds())
		}
		return fmt.Sprintf("%d m %02d s", int(d.Minutes()), int(d.Seconds())%60)
	}
	switch step.state {
	case stepRunning:
		return took(now.Sub(step.started))
	case stepDone:
		if step.note != "" {
			return step.note + " · " + took(step.took)
		}
		return took(step.took)
	case stepCurrent:
		return "Up to date"
	case stepFailed:
		return "Failed"
	case stepStopped:
		return "Stopped"
	case stepSkipped:
		return step.note
	}
	return step.what
}

// draw hands the steps to the graph as they stand. Where they go is the
// arrangement's, which nothing here feeds.
func (p *pipeline) draw(now time.Time) {
	e := p.e
	p.painted, p.ink = now, e.Theme.Border
	movable := false
	var nodes []flow.Node
	var edges []flow.Edge
	for i := range p.steps {
		step := &p.steps[i]
		nodes = append(nodes, flow.Node{
			ID: step.id, Width: pipelineNodeWidth, Height: pipelineNodeHeight,
			Data:      flow.NodeData{Label: step.label, Description: stepNote(step, now), Icon: step.icon, Accent: e.stepInk(step.state)},
			Draggable: &movable, Connectable: &movable, Deletable: &movable,
		})
		for _, source := range step.after {
			if p.stepByID(source) == nil {
				continue
			}
			edges = append(edges, flow.Edge{
				ID: source + ">" + step.id, Source: source, Target: step.id,
				Animated: step.state == stepRunning && !e.UI.ReducedMotion,
				Style:    flow.EdgeStyle{Color: edgeInk(e, p.stepByID(source).state)},
			})
		}
	}
	moved := p.arranged.arrange(nodes, edges, p.bounds)
	p.arranged.apply(nodes, edges)
	e.reportBuild(p.graph.SetData(nodes, edges))
	if moved {
		p.graph.FitView()
	}
}

func edgeInk(e *Editor, state stepState) color.NRGBA {
	if state == stepDone || state == stepCurrent {
		return e.stepInk(stepDone)
	}
	return e.Theme.MutedForeground
}

// tick keeps the plan true to the project, and a running step's clock moving.
func (p *pipeline) tick(now time.Time) bool {
	e := p.e
	if e.stage != stageDeploy {
		return false
	}
	if p.plans != nil && p.takePlan() {
		return true
	}
	if !p.running {
		before := p.planned
		p.plan(PackageJob)
		if p.ink != e.Theme.Border { // the look changed, and edges keep the colour they got
			p.draw(now)
			return true
		}
		return before != p.planned && !p.wake
	}
	if now.Sub(p.painted) < pipelineRefresh {
		return false
	}
	p.draw(now)
	return true
}
