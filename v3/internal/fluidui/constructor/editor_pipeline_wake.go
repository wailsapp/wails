package constructor

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/wake/events"
)

// PlannedStep is a step of Wake's plan, and what the plan expects of it.
type PlannedStep struct {
	events.Step
	Decision string `json:"decision,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

// ParsePlan reads what wails3 build --plan --json prints.
func ParsePlan(output []byte) ([]PlannedStep, error) {
	start := strings.IndexByte(string(output), '{')
	if start < 0 {
		return nil, errors.New("wails3 printed no plan")
	}
	var document struct {
		Operations []PlannedStep `json:"operations"`
	}
	decoder := json.NewDecoder(strings.NewReader(string(output[start:])))
	if err := decoder.Decode(&document); err != nil {
		return nil, fmt.Errorf("read the plan: %w", err)
	}
	return document.Operations, nil
}

// EventJob is a Job that says what happens in typed events, which is a Wake project's.
type EventJob interface {
	Job
	DrainEvents() []events.Event
}

// Wake's kinds of step, as its plan names them.
const (
	wakeViews    = "GenerateViews"
	wakeAssets   = "GeneratePlatformAssets"
	wakeCompile  = "CompileApplication"
	wakeAssemble = "AssembleApplication"
	wakeSign     = "SignArtifact"
	wakePackage  = "PackageArtifact"
	wakePublish  = "PublishArtifact"
	wakeCollect  = "CollectArtifacts"
)

// wakeFormats is how a package step is shown.
var wakeFormats = map[string]pipelineStep{
	"dmg":       {label: "Disk image", icon: "hard-drive", what: "Drag to Applications"},
	"nsis":      {label: "Installer", icon: "package", what: "NSIS"},
	"msix":      {label: "Installer", icon: "package", what: "MSIX"},
	"deb":       {label: "Debian", icon: "package", what: ".deb"},
	"rpm":       {label: "Fedora", icon: "package", what: ".rpm"},
	"archlinux": {label: "Arch", icon: "package", what: ".pkg.tar.zst"},
	"appimage":  {label: "AppImage", icon: "package", what: "Brings GTK with it"},
	"ipa":       {label: "iOS package", icon: "package", what: ".ipa"},
	"aab":       {label: "Android bundle", icon: "package", what: ".aab"},
}

// wakeLook is how a step is shown. Anything Wake adds, such as a project's hooks,
// appears under its own label rather than not at all.
func wakeLook(step events.Step) pipelineStep {
	switch step.Kind {
	case wakeViews:
		return pipelineStep{label: "Views", icon: "code", what: "From your views"}
	case wakeAssets:
		if strings.HasPrefix(step.Target, "windows/") {
			return pipelineStep{label: "Resources", icon: "file-cog", what: "Icon and version"}
		}
		return pipelineStep{label: "Icons", icon: "image", what: "From appicon.png"}
	case wakeCompile:
		return pipelineStep{label: "Compile", icon: "hammer", what: "go build"}
	case wakeAssemble:
		return pipelineStep{label: "App", icon: "app-window", what: ".app bundle"}
	case wakeSign:
		if strings.HasPrefix(step.Target, "android/") {
			return pipelineStep{label: "Sign", icon: "shield-check", what: "Your upload key"}
		}
		// Sealing is what an unsigned build does to an app, so that this Mac runs it.
		if !strings.HasSuffix(step.ID, ":seal") {
			if what, signs := signedWith[strings.Split(step.Target, "/")[0]]; signs {
				return pipelineStep{label: "Sign", icon: "shield-check", what: what}
			}
		}
		return pipelineStep{label: "Sign", icon: "shield-check", what: "Ad hoc"}
	case wakePackage:
		if look, known := wakeFormats[step.Format]; known {
			return look
		}
		return pipelineStep{label: step.Format, icon: "package", what: "." + step.Format}
	}
	return pipelineStep{label: step.Label, icon: "settings", what: ""}
}

// signedWith is what a signed build signs with, where Sign turns signing on.
var signedWith = map[string]string{"darwin": "Your identity", "windows": "Your certificate", "linux": "Your PGP key"}

const signedAndNotarized = "Your identity, notarised"

// wakeHidden is what happens to a result rather than what makes it. Publishing and
// collecting are not steps a person thinks of, so they show on the step they follow.
func wakeHidden(kind string) bool { return kind == wakePublish || kind == wakeCollect }

// firstSentence is what fits on a step.
func firstSentence(text string) string {
	if head, _, found := strings.Cut(text, ". "); found {
		return head
	}
	return strings.TrimSuffix(text, ".")
}

// wakeSteps is the steps of a plan, with hidden steps taken out of the graph and their
// edges joined up.
func wakeSteps(planned []PlannedStep) (steps []pipelineStep, owners map[string]string) {
	byID := make(map[string]PlannedStep, len(planned))
	for _, step := range planned {
		byID[step.ID] = step
	}
	var nearest func(id string, seen map[string]bool) []string
	nearest = func(id string, seen map[string]bool) []string {
		var found []string
		for _, dependency := range byID[id].DependsOn {
			step, known := byID[dependency]
			if !known || seen[dependency] {
				continue
			}
			seen[dependency] = true
			if wakeHidden(step.Kind) {
				found = append(found, nearest(dependency, seen)...)
			} else {
				found = append(found, dependency)
			}
		}
		return found
	}
	owners = map[string]string{}
	ordered := slices.Clone(planned)
	// The order the plan's keys sort in is stable from run to run, and so is everything
	// made from it.
	slices.SortStableFunc(ordered, func(left, right PlannedStep) int {
		return strings.Compare(left.ID, right.ID)
	})
	for _, step := range ordered {
		if wakeHidden(step.Kind) {
			if dependencies := nearest(step.ID, map[string]bool{}); len(dependencies) > 0 {
				owners[step.ID] = dependencies[len(dependencies)-1]
			}
			continue
		}
		look := wakeLook(step.Step)
		look.id, look.kind, look.output = step.ID, step.Kind, step.Output
		look.after = nearest(step.ID, map[string]bool{})
		if step.Decision == "skip" {
			look.what = firstSentence(step.Reason)
		}
		steps = append(steps, look)
	}
	dropImpliedEdges(steps)
	return steps, owners
}

// dropImpliedEdges takes out an edge that a longer path already makes. A package step
// waits for Compile and for Icons, but Icons waits for Compile, so Compile's own edge to
// the package is what Icons' says again: drawn, it runs under Icons and crosses the others,
// and what feeds what cannot be read. What a step waits for is the same without it.
func dropImpliedEdges(steps []pipelineStep) {
	after := make(map[string][]string, len(steps))
	for _, step := range steps {
		after[step.id] = step.after
	}
	var reaches func(from, target string, seen map[string]bool) bool
	reaches = func(from, target string, seen map[string]bool) bool {
		for _, next := range after[from] {
			if next == target {
				return true
			}
			if !seen[next] {
				seen[next] = true
				if reaches(next, target, seen) {
					return true
				}
			}
		}
		return false
	}
	for i := range steps {
		steps[i].after = slices.DeleteFunc(slices.Clone(steps[i].after), func(source string) bool {
			return slices.ContainsFunc(steps[i].after, func(other string) bool {
				return other != source && reaches(other, source, map[string]bool{})
			})
		})
	}
}

// wakeFormatsFor is what this computer would package, from what the project chose.
func wakeFormatsFor(system string, chosen []string) []string {
	var here []string
	for _, format := range packageFormatsFor(system) {
		if slices.Contains(chosen, format.key) {
			here = append(here, format.key)
		}
	}
	return here
}

// configStamp changes when a configuration does.
func configStamp(path string) string {
	info, err := os.Stat(path)
	if err != nil {
		return ""
	}
	return fmt.Sprint(info.ModTime().UnixNano(), info.Size())
}

// planResult is a plan coming back from the goroutine that asked for it.
type planResult struct {
	serial int
	steps  []PlannedStep
	err    error
}

// planWake asks for the plan of a Wake project, when it may have changed. wails3 is
// asked rather than the planner linked in, because the application's go.mod builds
// Constructor and should not gain a build system's dependencies.
func (p *pipeline) planWake(configPath string) {
	e := p.e
	p.wake = true
	if e.OnPlan == nil || p.running || e.console.job != nil {
		return
	}
	chosen, err := chosenFormats(configPath)
	if err != nil {
		chosen = nil
	}
	formats := wakeFormatsFor(runtime.GOOS, chosen)
	key := configStamp(configPath) + fmt.Sprint(formats)
	if key == p.planned {
		return
	}
	p.planned = key
	p.planSerial++
	if p.plans == nil {
		p.plans = make(chan planResult, 4)
	}
	serial, plans, plan, directory := p.planSerial, p.plans, e.OnPlan, configDirectory(configPath)
	if profile := e.OnPlanProfile; profile != nil && signingOn(configPath) {
		// What Package would do, which is the signed profile.
		plan = func(directory string, _ []string) ([]PlannedStep, error) { return profile(directory, signedProfile) }
	}
	go func() {
		steps, err := plan(directory, formats)
		plans <- planResult{serial, steps, err}
	}()
}

// takePlan puts a plan that has come back on the panel. A build reports its own, which
// is better, so a late answer does not replace it.
func (p *pipeline) takePlan() bool {
	e := p.e
	select {
	case result := <-p.plans:
		if result.serial != p.planSerial || p.running || e.console.job != nil {
			return false
		}
		if result.err != nil {
			e.widgets[pipelineEmpty].Text = "Could not plan this project: " + firstLine(result.err.Error())
			e.widgets[pipelineEmpty].Hidden = false
			e.widgets[pipelineGraph].Hidden = true
			p.steps = nil
			return true
		}
		p.showWakePlan(result.steps)
		return true
	default:
		return false
	}
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	return line
}

func (p *pipeline) showWakePlan(planned []PlannedStep) {
	e := p.e
	p.steps, p.owners = wakeSteps(planned)
	if notarizes("darwin", e.readTargetFacts()) {
		for i := range p.steps {
			if step := &p.steps[i]; step.kind == wakeSign && step.what == signedWith["darwin"] {
				step.what = signedAndNotarized
			}
		}
	}
	p.wake = true
	e.widgets[pipelineEmpty].Hidden = true
	e.widgets[pipelineGraph].Hidden = false
	p.draw(time.Now())
}

// followEvent moves the picture and the Console on from one thing Wake reports.
func (p *pipeline) followEvent(event events.Event) {
	e := p.e
	c := &e.console
	now := time.Now()
	switch event.Kind {
	case events.PlanReady:
		planned := make([]PlannedStep, len(event.Steps))
		for i, step := range event.Steps {
			planned[i] = PlannedStep{Step: step}
		}
		p.running, p.lastTag, p.published = true, "", nil
		if c.kind == RunJob {
			// Each save builds again: this is that build, and its errors are new.
			c.compiling, c.failures, c.issues = true, 0, nil
		}
		p.showWakePlan(planned)
		return
	case events.BuildFinished:
		if c.kind == RunJob {
			p.running = false
			if event.Error == "" {
				c.compiling = false
				if c.banner.kind == compileBanner {
					c.banner, c.issues = consoleBanner{}, nil
					e.geometryDirty = true
				}
				c.headline = "Running"
			}
		}
		p.draw(now)
		return
	case events.OutputDropped:
		e.console.appendLine(fmt.Sprintf("… %d lines lost", event.Dropped))
		return
	}
	id, hidden := event.Step, false
	if owner, owned := p.owners[event.Step]; owned {
		id, hidden = owner, true
	}
	step := p.stepByID(id)
	if step == nil {
		return
	}
	switch event.Kind {
	case events.StepStarted:
		if !hidden {
			step.state, step.started = stepRunning, now
			step.took, step.note, step.made = 0, "", ""
		}
	case events.StepOutput:
		p.wakeConsole(step, event.Message)
	case events.StepProgress:
		if !hidden {
			p.wakeConsole(step, event.Message)
		}
	case events.StepFinished, events.StepCached:
		if hidden {
			e.published(step, event)
			break
		}
		if event.Kind == events.StepCached {
			step.state = stepCurrent
		} else {
			step.state, step.took = stepDone, event.Duration
		}
		e.stepMade(step, event.Output)
	case events.StepSkipped:
		if hidden {
			break
		}
		step.state, step.note = stepSkipped, firstSentence(event.Message)
		if event.Message == events.Blocked {
			step.note = "Blocked" // the step that failed is on the panel too
		} else {
			p.wakeConsole(step, event.Message)
		}
	case events.StepFailed:
		step.state, step.took = stepFailed, event.Duration
		for _, line := range strings.Split(event.Output, "\n") {
			if line != "" {
				p.wakeConsole(step, line)
			}
		}
		// A failed compile has said what is wrong, and the exit status adds nothing.
		if c.kind != RunJob && c.failures == 0 {
			p.wakeConsole(step, event.Error)
		}
	case events.StepCanceled:
		step.state, step.took = stepStopped, event.Duration
	}
	p.draw(now)
}

// wakeConsole prints a step's line under its name. A run's are already there: wails3
// dev reports its builds to the Console itself.
func (p *pipeline) wakeConsole(step *pipelineStep, line string) {
	e := p.e
	c := &e.console
	if c.kind == RunJob {
		return
	}
	if p.lastTag != step.id {
		p.lastTag = step.id
		e.console.appendLine("[" + step.label + "]")
	}
	e.console.receive(line)
}

// stepMade notes where a step's result is, for a click to reveal. What is in .wails is
// the build's own, and only worth showing until something is published.
func (e *Editor) stepMade(step *pipelineStep, output string) {
	if output == "" || step.kind == wakeViews {
		return
	}
	directory, err := ProjectDirectory(e.Path)
	if err != nil {
		return
	}
	path := filepath.Join(directory, filepath.FromSlash(output))
	step.made, step.note = path, sizeOf(path)
}

// published moves a step on to what the build left for people to use. The steps that
// made the same file before it, as App did before Sign, reveal that one too.
func (e *Editor) published(step *pipelineStep, event events.Event) {
	// What is under .wails is Wake's own, such as the receipt of the whole build.
	if event.Output == "" || step.kind == wakeCollect || strings.HasPrefix(event.Output, ".wails/") {
		return
	}
	p := &e.pipeline
	name := filepath.Base(event.Output)
	for step != nil && filepath.Base(step.output) == name {
		e.stepMade(step, event.Output)
		var earlier *pipelineStep
		if len(step.after) > 0 {
			earlier = p.stepByID(step.after[len(step.after)-1])
		}
		step = earlier
	}
	p.published = append(p.published, event.Output)
}

// PipelineLabels is the nodes a plan gives the panel, which lets a test hold the
// picture to the plans Wake really makes.
func PipelineLabels(planned []PlannedStep) []string {
	steps, _ := wakeSteps(planned)
	labels := make([]string, 0, len(steps))
	for _, step := range steps {
		labels = append(labels, step.label)
	}
	slices.Sort(labels)
	return labels
}
