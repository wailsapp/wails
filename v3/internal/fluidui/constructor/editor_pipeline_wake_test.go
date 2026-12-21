package constructor

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/wake/events"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

// A Wake package of a macOS app, as the plan describes it.
var macPlan = []events.Step{
	{ID: "project:views", Kind: wakeViews, Label: "Generate views"},
	{ID: "target:darwin/arm64:assets", Kind: wakeAssets, Target: "darwin/arm64", DependsOn: []string{"project:views"}, Output: ".wails/assets"},
	{ID: "target:darwin/arm64:compile", Kind: wakeCompile, Target: "darwin/arm64", DependsOn: []string{"project:views"}, Output: ".wails/artifacts/hello"},
	{ID: "assemble:darwin/arm64", Kind: wakeAssemble, Target: "darwin/arm64", DependsOn: []string{"target:darwin/arm64:compile", "target:darwin/arm64:assets"}, Output: ".wails/artifacts/hello.app"},
	{ID: "assemble:darwin/arm64:seal", Kind: wakeSign, Target: "darwin/arm64", DependsOn: []string{"assemble:darwin/arm64"}, Output: ".wails/signed/hello.app"},
	{ID: "publish:assemble:darwin/arm64:seal", Kind: wakePublish, DependsOn: []string{"assemble:darwin/arm64:seal"}, Output: "bin/hello.app"},
	{ID: "package:darwin/arm64:dmg", Kind: wakePackage, Target: "darwin/arm64", Format: "dmg", DependsOn: []string{"assemble:darwin/arm64:seal"}, Output: ".wails/artifacts/hello.dmg"},
	{ID: "publish:darwin/arm64:dmg", Kind: wakePublish, DependsOn: []string{"package:darwin/arm64:dmg"}, Output: "bin/hello.dmg"},
	{ID: "collect:artifacts", Kind: wakeCollect, DependsOn: []string{"publish:darwin/arm64:dmg", "publish:assemble:darwin/arm64:seal"}},
}

// typedJob is a job reporting events.
type typedJob struct {
	fakeJob
	events []events.Event
}

func (j *typedJob) DrainEvents() []events.Event {
	list := j.events
	j.events = nil
	return list
}

func wakeEditor(t *testing.T) (*Editor, string) {
	t.Helper()
	e := consoleEditor(t)
	dir, _ := wakeProject(t, wakeManifest)
	if err := os.MkdirAll(filepath.Join(dir, "views"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.Path = filepath.Join(dir, "views", "main.view.json")
	return e, dir
}

func startWake(t *testing.T, e *Editor, kind JobKind) *typedJob {
	t.Helper()
	job := &typedJob{}
	e.StartJob(kind, job, "wails3 "+string(kind))
	return job
}

func hear(e *Editor, job *typedJob, list ...events.Event) {
	job.events = append(job.events, list...)
	e.console.poll()
}

func planned() events.Event { return events.Event{Kind: events.PlanReady, Steps: macPlan} }

func stepLabels(steps []pipelineStep) []string {
	var labels []string
	for _, step := range steps {
		labels = append(labels, step.label)
	}
	return labels
}

func TestThePlansStepsAreTheNodes(t *testing.T) {
	planned := make([]PlannedStep, len(macPlan))
	for i, step := range macPlan {
		planned[i] = PlannedStep{Step: step}
	}
	steps, owners := wakeSteps(planned)
	labels := stepLabels(steps)
	slices.Sort(labels)
	if want := []string{"App", "Compile", "Disk image", "Icons", "Sign", "Views"}; !slices.Equal(labels, want) {
		t.Fatalf("nodes: %v", labels)
	}
	if owners["publish:darwin/arm64:dmg"] != "package:darwin/arm64:dmg" {
		t.Fatalf("what is published shows on what made it: %v", owners)
	}
	after := map[string][]string{}
	for _, step := range steps {
		after[step.label] = step.after
	}
	if !slices.Equal(after["Disk image"], []string{"assemble:darwin/arm64:seal"}) {
		t.Fatalf("edges come from the plan: %v", after)
	}
}

func TestAnEdgeIsJoinedUpAcrossAHiddenStep(t *testing.T) {
	steps, _ := wakeSteps([]PlannedStep{
		{Step: events.Step{ID: "a", Kind: wakeCompile}},
		{Step: events.Step{ID: "hidden", Kind: wakePublish, DependsOn: []string{"a"}}},
		{Step: events.Step{ID: "hook", Kind: "RunHook", Label: "Run after package hook", DependsOn: []string{"hidden"}}},
	})
	if len(steps) != 2 || steps[1].label != "Run after package hook" || !slices.Equal(steps[1].after, []string{"a"}) {
		t.Fatalf("steps: %+v", steps)
	}
}

func TestAStepThatWouldBeSkippedSaysSoBeforeTheBuild(t *testing.T) {
	steps, _ := wakeSteps([]PlannedStep{{Step: events.Step{ID: "nsis", Kind: wakePackage, Format: "nsis"}, Decision: "skip", Reason: "Needs NSIS. There is no installer."}})
	if steps[0].what != "Needs NSIS" {
		t.Fatalf("what: %q", steps[0].what)
	}
}

func TestEventsMoveTheNodes(t *testing.T) {
	e, _ := wakeEditor(t)
	job := startWake(t, e, PackageJob)
	hear(e, job, planned())
	if e.pipeline.stepByID("target:darwin/arm64:compile") == nil || !e.pipeline.wake {
		t.Fatalf("the plan did not reach the panel: %+v", e.pipeline.steps)
	}
	const compile = "target:darwin/arm64:compile"
	hear(e, job, events.Event{Kind: events.StepStarted, Step: compile})
	if got := stepStates(e)[compile]; got != stepRunning {
		t.Fatalf("started: %v", got)
	}
	hear(e, job, events.Event{Kind: events.StepFinished, Step: compile, Duration: 2 * time.Second})
	step := e.pipeline.stepByID(compile)
	if step.state != stepDone || step.took != 2*time.Second {
		t.Fatalf("finished: %+v", step)
	}
	hear(e, job, events.Event{Kind: events.StepCached, Step: "project:views"})
	if got := stepStates(e)["project:views"]; got != stepCurrent {
		t.Fatalf("cached: %v", got)
	}
}

func TestOutputReachesTheConsoleUnderItsStep(t *testing.T) {
	e, _ := wakeEditor(t)
	job := startWake(t, e, BuildJob)
	const compile = "target:darwin/arm64:compile"
	hear(e, job, planned(),
		events.Event{Kind: events.StepStarted, Step: compile},
		events.Event{Kind: events.StepOutput, Step: compile, Message: "first"},
		events.Event{Kind: events.StepOutput, Step: compile, Message: "second"})
	text := strings.Join(e.console.lines, "\n")
	if !strings.Contains(text, "[Compile]\nfirst\nsecond") {
		t.Fatalf("console:\n%s", text)
	}
}

func TestAFailureShowsOnTheStepThatFailed(t *testing.T) {
	e, _ := wakeEditor(t)
	job := startWake(t, e, PackageJob)
	const compile = "target:darwin/arm64:compile"
	hear(e, job, planned(),
		events.Event{Kind: events.StepStarted, Step: compile},
		events.Event{Kind: events.StepOutput, Step: compile, Message: "./main.go:3:15: undefined: x"},
		events.Event{Kind: events.StepFailed, Step: compile, Error: "exit status 1", ExitCode: 1},
		events.Event{Kind: events.StepSkipped, Step: "package:darwin/arm64:dmg", Message: events.Blocked})
	states := stepStates(e)
	if states[compile] != stepFailed || states["package:darwin/arm64:dmg"] != stepSkipped {
		t.Fatalf("states: %v", states)
	}
	if e.console.banner.kind != compileBanner || e.console.banner.file != "./main.go" || e.console.banner.line != 3 {
		t.Fatalf("the compile error should offer its file: %+v", e.console.banner)
	}
	job.done, job.err = true, errors.New("exit status 1")
	e.console.poll()
	for id, state := range stepStates(e) {
		if (id == compile) != (state == stepFailed) {
			t.Fatalf("after the end, %s is %v: only the step that failed is red", id, state)
		}
	}
	if e.console.headline != "Package failed" {
		t.Fatalf("headline %q", e.console.headline)
	}
	e.pipelineClick(flowNode(compile))
	if !e.Workspace.Showing(consolePanel) {
		t.Fatal("clicking the failed step shows why")
	}
}

func TestASkippedStepSaysWhy(t *testing.T) {
	e, _ := wakeEditor(t)
	job := startWake(t, e, PackageJob)
	const dmg = "package:darwin/arm64:dmg"
	hear(e, job, planned(), events.Event{Kind: events.StepSkipped, Step: dmg, Message: "Needs NSIS. Install it and package again."})
	step := e.pipeline.stepByID(dmg)
	if step.state != stepSkipped || stepNote(step, time.Now()) != "Needs NSIS" {
		t.Fatalf("step: %+v", step)
	}
	if !strings.Contains(strings.Join(e.console.lines, "\n"), "Install it and package again.") {
		t.Fatal("the Console has the rest of it")
	}
}

func TestStoppingIsWhatTheNodeSays(t *testing.T) {
	e, _ := wakeEditor(t)
	job := startWake(t, e, BuildJob)
	const compile = "target:darwin/arm64:compile"
	hear(e, job, planned(), events.Event{Kind: events.StepStarted, Step: compile}, events.Event{Kind: events.StepCanceled, Step: compile})
	if got := stepStates(e)[compile]; got != stepStopped {
		t.Fatalf("canceled: %v", got)
	}
}

// What a person wants from a finished step is the file in bin, not the build's copy.
func TestClickingAFinishedStepRevealsWhatItLeft(t *testing.T) {
	e, dir := wakeEditor(t)
	for _, name := range []string{"bin/hello.app/Contents", "bin"} {
		if err := os.MkdirAll(filepath.Join(dir, filepath.FromSlash(name)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "bin", "hello.dmg"), []byte("image"), 0o644); err != nil {
		t.Fatal(err)
	}
	var revealed []string
	e.OnReveal = func(path string) { revealed = append(revealed, path) }
	job := startWake(t, e, PackageJob)
	hear(e, job, planned(),
		events.Event{Kind: events.StepFinished, Step: "assemble:darwin/arm64", Output: ".wails/artifacts/hello.app"},
		events.Event{Kind: events.StepFinished, Step: "assemble:darwin/arm64:seal", Output: ".wails/signed/hello.app"},
		events.Event{Kind: events.StepFinished, Step: "publish:assemble:darwin/arm64:seal", Output: "bin/hello.app"},
		events.Event{Kind: events.StepFinished, Step: "package:darwin/arm64:dmg", Output: ".wails/artifacts/hello.dmg"},
		events.Event{Kind: events.StepCached, Step: "publish:darwin/arm64:dmg", Output: "bin/hello.dmg"})
	job.done = true
	e.console.poll()
	for _, id := range []string{"assemble:darwin/arm64", "assemble:darwin/arm64:seal", "package:darwin/arm64:dmg"} {
		e.pipelineClick(flowNode(id))
	}
	want := []string{filepath.Join(dir, "bin", "hello.app"), filepath.Join(dir, "bin", "hello.app"), filepath.Join(dir, "bin", "hello.dmg")}
	if !slices.Equal(revealed, want) {
		t.Fatalf("revealed %v", revealed)
	}
	var names []string
	for _, file := range e.console.made {
		names = append(names, file.name)
	}
	if !slices.Equal(names, []string{"hello.app", "hello.dmg"}) {
		t.Fatalf("made %v: what was up to date is made too", names)
	}
}

func TestAProjectOnTaskStaysOnTask(t *testing.T) {
	e := consoleEditor(t)
	pipelineProject(t, e, "dmg deb nsis")
	e.pipeline.start(PackageJob)
	if e.pipeline.wake || e.pipeline.stepByID("compile") == nil {
		t.Fatalf("steps: %+v", e.pipeline.steps)
	}
	e.pipeline.follow("task: [darwin:build:native] go build")
	e.pipeline.follow("task: [linux:build:native] go build")
	e.pipeline.follow("task: [windows:build:native] go build")
	if got := stepStates(e)["compile"]; got != stepRunning {
		t.Fatalf("Task's lines still move it: %v", got)
	}
}

func TestAPlanIsAskedForOnceAndShownWhenItComes(t *testing.T) {
	e, _ := wakeEditor(t)
	e.stage = stageDeploy
	asked := make(chan []string, 4)
	e.OnPlan = func(_ string, formats []string) ([]PlannedStep, error) {
		asked <- formats
		return []PlannedStep{{Step: events.Step{ID: "c", Kind: wakeCompile}}}, nil
	}
	e.pipeline.tick(time.Now())
	select {
	case <-asked:
	case <-time.After(5 * time.Second):
		t.Fatal("nothing asked for the plan")
	}
	deadline := time.Now().Add(5 * time.Second)
	for e.pipeline.stepByID("c") == nil && time.Now().Before(deadline) {
		e.pipeline.tick(time.Now())
	}
	if e.pipeline.stepByID("c") == nil {
		t.Fatal("the plan did not reach the panel")
	}
	e.pipeline.tick(time.Now())
	select {
	case again := <-asked:
		t.Fatalf("asked again with nothing changed: %v", again)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestABuildsOwnPlanIsNotReplacedByALateOne(t *testing.T) {
	e, _ := wakeEditor(t)
	job := startWake(t, e, BuildJob)
	hear(e, job, planned())
	e.pipeline.plans = make(chan planResult, 1)
	e.pipeline.plans <- planResult{serial: e.pipeline.planSerial, steps: []PlannedStep{{Step: events.Step{ID: "stale", Kind: wakeCompile}}}}
	e.pipeline.takePlan()
	if e.pipeline.stepByID("stale") != nil {
		t.Fatal("a late answer replaced what is really happening")
	}
}

func TestAPlanThatFailsSaysWhyOnThePanel(t *testing.T) {
	e, _ := wakeEditor(t)
	e.pipeline.plans = make(chan planResult, 1)
	e.pipeline.plans <- planResult{err: errors.New("Invalid wails.yaml\nline 3")}
	e.pipeline.takePlan()
	if empty := e.widgets[pipelineEmpty]; empty.Hidden || !strings.Contains(empty.Text, "Invalid wails.yaml") {
		t.Fatalf("panel: %+v", empty)
	}
}

func TestParsePlanReadsWhatWails3Prints(t *testing.T) {
	steps, err := ParsePlan([]byte(`{"schema_version":1,"operations":[{"id":"package:windows/amd64:nsis","kind":"PackageArtifact","label":"Package nsis","target":"windows/amd64","format":"nsis","decision":"skip","reason":"Needs NSIS.","depends_on":["a"],"output":"x"}]}` + "\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) != 1 || steps[0].Format != "nsis" || steps[0].Decision != "skip" || steps[0].Reason != "Needs NSIS." || steps[0].DependsOn[0] != "a" {
		t.Fatalf("steps: %+v", steps)
	}
	if _, err := ParsePlan([]byte("nothing")); err == nil {
		t.Fatal("that is no plan")
	}
}

func flowNode(id string) flow.Node { return flow.Node{ID: id} }

func TestAReloadsErrorSurvivesArrivingWithItsPlan(t *testing.T) {
	e, _ := wakeEditor(t)
	job := startWake(t, e, RunJob)
	job.events = []events.Event{{Kind: events.PlanReady, Verb: "dev"}}
	job.lines = []string{"# changeme/views", "views/notes.go:41:2: undefined: title"}
	e.Tick()
	if len(e.console.issues) != 1 {
		t.Fatalf("%d issues", len(e.console.issues))
	}
	if !strings.Contains(e.console.banner.text, "undefined: title") {
		t.Fatalf("the banner says %q", e.console.banner.text)
	}
}

// A package waits for Compile and for Icons, and Icons waits for Compile, so only Icons is
// drawn feeding the package: Compile's edge would run under Icons and cross the others.
func TestWakeStepsDropEdgesAnotherPathImplies(t *testing.T) {
	steps, _ := wakeSteps([]PlannedStep{
		{Step: events.Step{ID: "compile", Kind: wakeCompile}},
		{Step: events.Step{ID: "assets", Kind: wakeAssets, DependsOn: []string{"compile"}}},
		{Step: events.Step{ID: "deb", Kind: wakePackage, Format: "deb", DependsOn: []string{"compile", "assets"}}},
		{Step: events.Step{ID: "rpm", Kind: wakePackage, Format: "rpm", DependsOn: []string{"assets", "compile"}}},
	})
	for _, step := range steps {
		if (step.id == "deb" || step.id == "rpm") && !slices.Equal(step.after, []string{"assets"}) {
			t.Errorf("%s waits for %v, want only assets", step.id, step.after)
		}
	}
}
