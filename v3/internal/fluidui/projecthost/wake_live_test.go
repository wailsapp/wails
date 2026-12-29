package projecthost

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/devrun"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/internal/wake/events"
)

// wakeLiveEnv names a built wails3, for the tests that drive a real one as Constructor
// does. They start no application and open no window.
const wakeLiveEnv = "WAILS_WAKE_LIVE_WAILS3"

func liveProject(t *testing.T) (Command, string) {
	t.Helper()
	wails3 := os.Getenv(wakeLiveEnv)
	if wails3 == "" {
		t.Skip("set " + wakeLiveEnv + " to an absolute wails3 binary path")
	}
	folder := t.TempDir()
	init := exec.Command(wails3, "init", "-n", "hello", "-t", "fluid-views", "-q", "-no-git")
	init.Dir = folder
	init.Env = slices.DeleteFunc(os.Environ(), func(entry string) bool { return strings.HasPrefix(entry, "WAILS_EXP_USE_WAKE=") })
	if output, err := init.CombinedOutput(); err != nil {
		t.Fatalf("init: %v\n%s", err, output)
	}
	return Command{Path: wails3, Env: []string{"CGO_ENABLED="}, Events: true}, filepath.Join(folder, "hello")
}

func wait(t *testing.T, job *Job, limit time.Duration) ([]string, []events.Event) {
	t.Helper()
	var heard []events.Event
	deadline := time.After(limit)
	for {
		select {
		case <-job.Done():
			lines, _ := job.Drain()
			return lines, append(heard, job.DrainEvents()...)
		case <-deadline:
			t.Fatal("the job did not finish")
		case <-time.After(20 * time.Millisecond):
			heard = append(heard, job.DrainEvents()...)
		}
	}
}

func kindsOf(heard []events.Event, step string) []events.Kind {
	var kinds []events.Kind
	for _, event := range heard {
		if event.Step == step && event.Kind != events.StepOutput && event.Kind != events.StepProgress {
			kinds = append(kinds, event.Kind)
		}
	}
	return kinds
}

func TestLiveWakePackageReportsEveryStep(t *testing.T) {
	command, project := liveProject(t)
	job, err := command.Start(project, "package")
	if err != nil {
		t.Fatal(err)
	}
	lines, heard := wait(t, job, 5*time.Minute)
	if job.Err() != nil {
		t.Fatalf("%v\n%s", job.Err(), strings.Join(lines, "\n"))
	}
	if len(heard) == 0 || heard[0].Kind != events.PlanReady || heard[len(heard)-1].Kind != events.BuildFinished {
		t.Fatalf("heard %+v", heard)
	}
	compile := "target:" + runtime.GOOS + "/" + runtime.GOARCH + ":compile"
	if got := kindsOf(heard, compile); !slices.Equal(got, []events.Kind{events.StepStarted, events.StepFinished}) {
		t.Fatalf("compile: %v", got)
	}
	if got := kindsOf(heard, "project:views"); !slices.Equal(got, []events.Kind{events.StepStarted, events.StepFinished}) {
		t.Fatalf("views: %v", got)
	}
	for _, line := range lines {
		if strings.Contains(line, "deprecated") {
			t.Fatalf("a native project is told off for packaging: %q", line)
		}
	}
	if _, err := os.Stat(filepath.Join(project, "views", "views_gen.go")); err != nil {
		t.Fatal(err)
	}
}

func TestLiveWakeCompileFailureLandsOnCompile(t *testing.T) {
	command, project := liveProject(t)
	main := filepath.Join(project, "main.go")
	source, err := os.ReadFile(main)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(main, append(source, []byte("\nfunc broken() { undefinedThing() }\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	job, err := command.Start(project, "build")
	if err != nil {
		t.Fatal(err)
	}
	lines, heard := wait(t, job, 5*time.Minute)
	if job.Err() == nil {
		t.Fatal("that should not have built")
	}
	compile := "target:" + runtime.GOOS + "/" + runtime.GOARCH + ":compile"
	got := kindsOf(heard, compile)
	if len(got) != 2 || got[1] != events.StepFailed {
		t.Fatalf("compile: %v", got)
	}
	var said []string
	for _, event := range heard {
		if event.Kind == events.StepOutput && event.Step == compile {
			said = append(said, event.Message)
		}
	}
	if text := strings.Join(said, "\n"); !strings.Contains(text, "undefined: undefinedThing") {
		t.Fatalf("output: %q", text)
	}
	if text := strings.Join(lines, "\n"); strings.Contains(text, "undefinedThing") {
		t.Fatalf("the failure was printed as well as reported:\n%s", text)
	}
}

// Stop in the middle of a compile: no signal is sent here, and the build ends itself.
func TestLiveWakeStopCancelsARunningBuild(t *testing.T) {
	command, project := liveProject(t)
	// A build with nothing cached takes long enough to catch in the act.
	command.Env = append(command.Env, "GOCACHE="+t.TempDir())
	job, err := command.Start(project, "build")
	if err != nil {
		t.Fatal(err)
	}
	compile := "target:" + runtime.GOOS + "/" + runtime.GOARCH + ":compile"
	var heard []events.Event
	deadline := time.Now().Add(2 * time.Minute)
	for !slices.ContainsFunc(heard, func(event events.Event) bool { return event.Kind == events.StepStarted && event.Step == compile }) {
		if time.Now().After(deadline) {
			t.Fatal("the compile never started")
		}
		heard = append(heard, job.DrainEvents()...)
		time.Sleep(10 * time.Millisecond)
	}
	started := time.Now()
	job.Stop()
	_, rest := wait(t, job, stopGrace-time.Second)
	heard = append(heard, rest...)
	if elapsed := time.Since(started); elapsed >= stopGrace {
		t.Fatalf("took %v, so the interrupt did it", elapsed)
	}
	if got := kindsOf(heard, compile); !slices.Equal(got, []events.Kind{events.StepStarted, events.StepCanceled}) {
		t.Fatalf("compile: %v", got)
	}
	last := heard[len(heard)-1]
	if last.Kind != events.BuildFinished || !last.Canceled {
		t.Fatalf("last: %+v", last)
	}
}

func TestLiveWakePlanReadsAsThePipelineWantsIt(t *testing.T) {
	command, project := liveProject(t)
	plan := exec.Command(command.Path, "build", "--plan", "--json", "--formats", "dmg")
	plan.Dir = project
	plan.Env = append(os.Environ(), "CGO_ENABLED=")
	output, err := plan.Output()
	if runtime.GOOS != "darwin" {
		t.Skip("the disk image is this test's format")
	}
	if err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
	steps, err := constructor.ParsePlan(output)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(steps, func(step constructor.PlannedStep) bool { return step.Format == "dmg" }) {
		t.Fatalf("steps: %+v", steps)
	}
}

// devApp stands in for an application: it says it is ready as the runtime does, prints
// what it was built as and what it was told, and waits. It opens no window.
const devApp = `package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

const version = "%s"

func main() {
	request, err := http.NewRequest(http.MethodPost, os.Getenv("WAILS_INTERNAL_DEV_READY_URL"), nil)
	if err == nil {
		request.Header.Set("Authorization", "Bearer "+os.Getenv("WAILS_INTERNAL_DEV_READY_TOKEN"))
		if response, err := http.DefaultClient.Do(request); err == nil {
			response.Body.Close()
		}
	}
	fmt.Println("app", version, "views in", os.Getenv("WAILS_FLUIDUI_DIR"))
	time.Sleep(time.Hour)
}
`

func TestLiveWakeDevReloadsAndStops(t *testing.T) {
	wails3 := os.Getenv(wakeLiveEnv)
	if wails3 == "" {
		t.Skip("set " + wakeLiveEnv + " to an absolute wails3 binary path")
	}
	project, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(project, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/hello\n\ngo 1.26\n")
	write("main.go", strings.Replace(devApp, "%s", "one", 1))
	write("wails.yaml", "version: 3\nproject:\n  name: hello\n  product_name: Hello\n  identifier: com.example.hello\n  version: 1.0.0\n  native: true\nfrontend:\n  disabled: true\ndev:\n  debounce_ms: 50\n")
	if err := os.Mkdir(filepath.Join(project, "views"), 0o755); err != nil {
		t.Fatal(err)
	}
	write("views/home.view.json", `{"version":1,"root":{"id":"root","type":"column"}}`)
	command := Command{Path: wails3, Env: []string{"CGO_ENABLED=0"}, Events: true}
	job, err := command.Start(project, "dev")
	if err != nil {
		t.Fatal(err)
	}
	stopped := false
	t.Cleanup(func() {
		if !stopped {
			job.Stop()
			<-job.Done()
		}
	})
	var lines []string
	var heard []events.Event
	until := func(what string, done func() bool) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Minute)
		for !done() {
			running := job.Running()
			more, _ := job.Drain()
			lines = append(lines, more...)
			heard = append(heard, job.DrainEvents()...)
			if done() {
				return
			}
			if time.Now().After(deadline) || !running {
				t.Fatalf("no sign of %s: %v\nlines:\n%s", what, job.Err(), strings.Join(lines, "\n"))
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	printed := func(text string) func() bool {
		return func() bool {
			return slices.ContainsFunc(lines, func(line string) bool { return strings.Contains(line, text) })
		}
	}
	builds := func() int {
		count := 0
		for _, event := range heard {
			if event.Kind == events.PlanReady {
				count++
			}
		}
		return count
	}
	until("the first run", printed("app one views in views"))
	if builds() != 1 {
		t.Fatalf("%d builds", builds())
	}
	if run, found := devrun.Find(project); !found || run.PID == 0 {
		t.Fatal("a Wake run is not registered, so a second would stack on it")
	}
	if !slices.ContainsFunc(heard, func(event events.Event) bool {
		return event.Kind == events.StepStarted && event.Step == "project:views"
	}) {
		t.Fatal("a dev build does not generate views")
	}

	write("main.go", strings.Replace(devApp, "%s", "two", 1))
	until("the reload", printed("app two views in views"))
	if builds() < 2 {
		t.Fatalf("the reload was not reported: %d builds", builds())
	}

	started := time.Now()
	job.Stop()
	stopped = true
	select {
	case <-job.Done():
	case <-time.After(stopGrace - time.Second):
		t.Fatal("the end of stdin did not stop the session")
	}
	if elapsed := time.Since(started); elapsed >= stopGrace {
		t.Fatalf("took %v", elapsed)
	}
	if _, found := devrun.Find(project); found {
		t.Fatal("the run is still registered")
	}
}
