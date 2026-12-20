package commands

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/internal/wake/events"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
)

const eventsCompile = "target:" + runtime.GOOS + "/" + runtime.GOARCH + ":compile"

// eventsProject is the smallest real project: a command, so that it needs no toolkit.
func eventsProject(t *testing.T, extra string) string {
	t.Helper()
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/events\n\ngo 1.26\n"), 0o644))
	writeEventsMain(t, root, "package main\n\nfunc main() {}\n")
	require.NoError(t, os.WriteFile(filepath.Join(root, manifest.Filename), []byte(`version: 3
project:
  name: events
  product_name: Events
  identifier: com.example.events
  version: 1.0.0
  kind: cli
`+extra+`frontend:
  disabled: true
`), 0o644))
	return root
}

func writeEventsMain(t *testing.T, root, source string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(root, "main.go"), []byte(source), 0o644))
}

type heardEvents struct {
	mu   sync.Mutex
	list []events.Event
}

func (h *heardEvents) hook(event events.Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.list = append(h.list, event)
}

func (h *heardEvents) of(step string) []events.Kind {
	h.mu.Lock()
	defer h.mu.Unlock()
	var kinds []events.Kind
	for _, event := range h.list {
		if event.Step == step {
			kinds = append(kinds, event.Kind)
		}
	}
	return kinds
}

func (h *heardEvents) first(kind events.Kind, step string) events.Event {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, event := range h.list {
		if event.Kind == kind && event.Step == step {
			return event
		}
	}
	return events.Event{}
}

func (h *heardEvents) overall() []events.Kind {
	h.mu.Lock()
	defer h.mu.Unlock()
	var kinds []events.Kind
	for _, event := range h.list {
		if event.Step == "" {
			kinds = append(kinds, event.Kind)
		}
	}
	return kinds
}

func buildWithHook(t *testing.T, root string, heard *heardEvents, verb string, targets ...pipeline.Target) error {
	t.Helper()
	t.Chdir(root)
	_, err := runManifestPipelineResult(manifestRunOptions{Context: t.Context(), Verb: verb, Targets: targets, Hook: heard.hook})
	return err
}

func TestARealBuildReportsItsStepsInOrder(t *testing.T) {
	root := eventsProject(t, "")
	var heard heardEvents
	require.NoError(t, buildWithHook(t, root, &heard, "build"))

	assert.Equal(t, []events.Kind{events.PlanReady, events.BuildFinished}, heard.overall())
	assert.Equal(t, events.PlanReady, heard.list[0].Kind, "the plan comes first")
	assert.Equal(t, events.BuildFinished, heard.list[len(heard.list)-1].Kind, "and the end last")
	assert.Equal(t, []events.Kind{events.StepStarted, events.StepFinished}, heard.of(eventsCompile))
	assert.Equal(t, []events.Kind{events.StepStarted, events.StepProgress, events.StepFinished}, heard.of("collect:artifacts"), "it says what it collected, and printed nothing")

	var ids []string
	for _, step := range heard.list[0].Steps {
		ids = append(ids, step.ID)
	}
	assert.Contains(t, ids, eventsCompile)
	finished := heard.first(events.StepFinished, eventsCompile)
	assert.Greater(t, finished.Duration, time.Duration(0))
	assert.FileExists(t, filepath.Join(root, filepath.FromSlash(finished.Output)))
}

func TestARealRebuildSaysItWasUpToDate(t *testing.T) {
	root := eventsProject(t, "")
	require.NoError(t, buildWithHook(t, root, &heardEvents{}, "build"))
	var heard heardEvents
	require.NoError(t, buildWithHook(t, root, &heard, "build"))
	assert.Equal(t, []events.Kind{events.StepStarted, events.StepCached}, heard.of(eventsCompile))
}

// The compiler's own words reach the hook, on the step that printed them, before the
// step is said to have failed. What depended on it is skipped, and says why.
func TestARealFailureLandsOnTheStepThatFailed(t *testing.T) {
	root := eventsProject(t, "")
	writeEventsMain(t, root, "package main\n\nfunc main() { undefinedThing() }\n")
	var heard heardEvents
	require.Error(t, buildWithHook(t, root, &heard, "build"))

	kinds := heard.of(eventsCompile)
	require.NotEmpty(t, kinds)
	assert.Equal(t, events.StepStarted, kinds[0])
	assert.Equal(t, events.StepFailed, kinds[len(kinds)-1])
	assert.Contains(t, kinds, events.StepOutput)
	var printed []string
	for _, event := range heard.list {
		if event.Kind == events.StepOutput {
			assert.Equal(t, eventsCompile, event.Step)
			printed = append(printed, event.Message)
		}
	}
	assert.Contains(t, strings.Join(printed, "\n"), "main.go:3:15: undefined: undefinedThing", "and in a form the Console can link")

	failure := heard.first(events.StepFailed, eventsCompile)
	assert.NotEmpty(t, failure.Error)
	assert.Equal(t, 1, failure.ExitCode)
	assert.Empty(t, failure.Output, "the Console has already had this")

	assert.Equal(t, []events.Kind{events.StepSkipped}, heard.of("collect:artifacts"))
	last := heard.list[len(heard.list)-1]
	assert.Equal(t, events.BuildFinished, last.Kind)
	assert.NotEmpty(t, last.Error)
}

// With no NSIS, a native project's stock installer is made in Go. One only NSIS makes,
// in Welsh here, costs the project its installer, which is skipped with a reason, and
// nothing else: the .exe is made, and the build succeeds.
func TestAMissingInstallerCompilerIsASkipAndNotAFailure(t *testing.T) {
	_, source, _, _ := runtime.Caller(0)
	previous := setupToolkit
	setupToolkit = filepath.Join(filepath.Dir(source), "..", "..")
	t.Cleanup(func() { setupToolkit = previous })
	root := eventsProject(t, "  native: true\n")
	manifestPath := filepath.Join(root, manifest.Filename)
	data, err := os.ReadFile(manifestPath)
	require.NoError(t, err)
	stock := strings.Replace(string(data), "  kind: cli\n", "", 1)
	require.NoError(t, os.WriteFile(manifestPath, []byte(stock), 0o644))

	goTool, err := exec.LookPath("go")
	require.NoError(t, err)
	t.Setenv("PATH", filepath.Dir(goTool))
	hideInstalledNSIS(t)
	t.Setenv("CGO_ENABLED", "0")
	t.Chdir(root)
	var made heardEvents
	_, err = runManifestPipelineResult(manifestRunOptions{Context: t.Context(), Verb: "package", Formats: []string{"nsis"}, Targets: []pipeline.Target{{OS: "windows", Arch: "amd64"}}, Hook: made.hook})
	require.NoError(t, err)
	const installer = "package:windows/amd64:nsis"
	assert.Contains(t, made.of(installer), events.StepFinished)
	assert.NotContains(t, made.of(installer), events.StepSkipped)
	assert.FileExists(t, filepath.Join(root, "bin", "events-installer.exe"), "made in Go, with no NSIS here")
	require.NoError(t, os.RemoveAll(filepath.Join(root, "bin")))

	require.NoError(t, os.WriteFile(manifestPath, []byte(stock+"packages:\n  nsis:\n    language: Welsh\n"), 0o644))
	var heard heardEvents
	_, err = runManifestPipelineResult(manifestRunOptions{Context: t.Context(), Verb: "package", Formats: []string{"nsis"}, Targets: []pipeline.Target{{OS: "windows", Arch: "amd64"}}, Hook: heard.hook})
	require.NoError(t, err, "the build as a whole succeeds")

	assert.Equal(t, []events.Kind{events.StepStarted, events.StepSkipped}, heard.of(installer))
	assert.True(t, strings.HasPrefix(heard.first(events.StepSkipped, installer).Message, "Needs NSIS."), "a Pipeline shows the first sentence")
	assert.Equal(t, []events.Kind{events.StepSkipped}, heard.of("publish:windows/amd64:nsis"))
	assert.FileExists(t, filepath.Join(root, "bin", "events.exe"), "the program is what the installer would have held")
	assert.NoFileExists(t, filepath.Join(root, "bin", "events-installer.exe"))
	assert.Contains(t, heard.of("collect:artifacts"), events.StepFinished)
}

// A plan says so before anyone presses Package.
func TestAPlanShowsTheStepThatWillStandDown(t *testing.T) {
	root := eventsProject(t, "  native: true\n")
	manifestPath := filepath.Join(root, manifest.Filename)
	data, err := os.ReadFile(manifestPath)
	require.NoError(t, err)
	goTool, err := exec.LookPath("go")
	require.NoError(t, err)
	t.Setenv("PATH", filepath.Dir(goTool))
	hideInstalledNSIS(t)
	t.Setenv("CGO_ENABLED", "0")
	t.Chdir(root)
	inspect := func(packages string) pipeline.OperationInspection {
		t.Helper()
		require.NoError(t, os.WriteFile(manifestPath, []byte(strings.Replace(string(data), "  kind: cli\n", "", 1)+packages), 0o644))
		options := manifestRunOptions{Context: t.Context(), Verb: "package", Formats: []string{"nsis"}, Targets: []pipeline.Target{{OS: "windows", Arch: "amd64"}}}
		workspace, loaded, plan, err := resolveManifestPlan(options)
		require.NoError(t, err)
		inspection, err := (pipeline.Executor{Handler: &manifestHandler{root: workspace, config: loaded.Config}}).Inspect(t.Context(), plan, workspace)
		require.NoError(t, err)
		return inspection.Operations["package:windows/amd64:nsis"]
	}
	// The stock installer is made in Go, with no NSIS here.
	assert.Equal(t, "run", inspect("").Decision)
	// An installer in Welsh is NSIS's, and without it the step stands down, saying why.
	operation := inspect("packages:\n  nsis:\n    language: Welsh\n")
	assert.Equal(t, "skip", operation.Decision)
	assert.True(t, strings.HasPrefix(operation.Reason, "Needs NSIS."))
	assert.Contains(t, operation.Reason, "in Welsh")
}

func TestWebProjectsAreToldAboutNSISAsTheyWere(t *testing.T) {
	root := eventsProject(t, "")
	manifestPath := filepath.Join(root, manifest.Filename)
	data, err := os.ReadFile(manifestPath)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(manifestPath, []byte(strings.Replace(string(data), "  kind: cli\n", "", 1)), 0o644))
	goTool, err := exec.LookPath("go")
	require.NoError(t, err)
	t.Setenv("PATH", filepath.Dir(goTool))
	t.Setenv("CGO_ENABLED", "0")
	var heard heardEvents
	t.Chdir(root)
	// A web project whose installer only NSIS can make is told at once that it needs
	// it, as it always was; its stock installer is made in Go.
	require.NoError(t, os.WriteFile(manifestPath, []byte(strings.Replace(string(data), "  kind: cli\n", "", 1)+"packages:\n  nsis:\n    defines:\n      EXTRA: \"1\"\n"), 0o644))
	_, err = runManifestPipelineResult(manifestRunOptions{Context: t.Context(), Verb: "package", Formats: []string{"nsis"}, Targets: []pipeline.Target{{OS: "windows", Arch: "amd64"}}, Hook: heard.hook})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "makensis")
}

func TestViewsAreRegeneratedByTheBuild(t *testing.T) {
	root := t.TempDir()
	handler := &manifestHandler{root: root}
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/views\n\ngo 1.26\n"), 0o644))
	views := filepath.Join(root, "views")
	require.NoError(t, os.Mkdir(views, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(views, "home.view.json"), []byte(`{"version":1,"root":{"id":"root","type":"column"}}`), 0o644))
	result, err := handler.views(pipeline.ViewsSpec{Directory: "views"})
	require.NoError(t, err)
	assert.FileExists(t, filepath.Join(views, "views_gen.go"))
	assert.Contains(t, result.Detail, "views_gen.go")

	again, err := handler.views(pipeline.ViewsSpec{Directory: "views"})
	require.NoError(t, err)
	assert.Empty(t, again.Detail, "nothing changed, so nothing is rewritten, or wails3 dev would rebuild for ever")
}

// Stop is the end of stdin, and goes through the context like anything else.
func TestTheEndOfStdinCancelsTheBuild(t *testing.T) {
	read, write, err := os.Pipe()
	require.NoError(t, err)
	previous := os.Stdin
	os.Stdin = read
	t.Cleanup(func() { os.Stdin = previous; read.Close() })
	t.Setenv(events.WireEnv, "1")

	ctx, cancel := cancelOnStdinEnd(t.Context())
	defer cancel()
	select {
	case <-ctx.Done():
		t.Fatal("cancelled with stdin open")
	case <-time.After(20 * time.Millisecond):
	}
	require.NoError(t, write.Close())
	select {
	case <-ctx.Done():
		assert.ErrorIs(t, ctx.Err(), context.Canceled)
	case <-time.After(5 * time.Second):
		t.Fatal("the end of stdin did not cancel the build")
	}
}

func TestStdinMeansNothingToAPerson(t *testing.T) {
	t.Setenv(events.WireEnv, "")
	require.NoError(t, os.Unsetenv(events.WireEnv))
	ctx, cancel := cancelOnStdinEnd(context.Background())
	defer cancel()
	select {
	case <-ctx.Done():
		t.Fatal("a build at a terminal must not depend on stdin")
	case <-time.After(20 * time.Millisecond):
	}
}

// The wire is the same events, and a tool reads them with the same package.
func TestTheWireCarriesARealBuild(t *testing.T) {
	root := eventsProject(t, "")
	t.Setenv(events.WireEnv, "1")
	read, write, err := os.Pipe()
	require.NoError(t, err)
	previous := os.Stdout
	os.Stdout = write
	t.Chdir(root)
	_, buildErr := runManifestPipelineResult(manifestRunOptions{Context: t.Context(), Verb: "build"})
	os.Stdout = previous
	require.NoError(t, write.Close())
	require.NoError(t, buildErr)
	data := make([]byte, 1<<20)
	count, _ := read.Read(data)
	var kinds []events.Kind
	for _, line := range strings.Split(strings.TrimSpace(string(data[:count])), "\n") {
		event, _, ok := events.Decode(line)
		require.True(t, ok, "only events reach stdout: %q", line)
		kinds = append(kinds, event.Kind)
	}
	require.NotEmpty(t, kinds)
	assert.Equal(t, events.PlanReady, kinds[0])
	assert.Equal(t, events.BuildFinished, kinds[len(kinds)-1])
}

func TestThePlanDescribesEachStepForATool(t *testing.T) {
	root := eventsProject(t, "  native: true\n")
	t.Chdir(root)
	_, _, plan, err := resolveManifestPlan(manifestRunOptions{Context: t.Context(), Verb: "build"})
	require.NoError(t, err)
	encoded, err := json.Marshal(planOutput(plan))
	require.NoError(t, err)
	var document struct {
		Operations []struct{ ID, Kind, Label, Target string } `json:"operations"`
	}
	require.NoError(t, json.Unmarshal(encoded, &document))
	index := slices.IndexFunc(document.Operations, func(operation struct{ ID, Kind, Label, Target string }) bool {
		return operation.ID == eventsCompile
	})
	require.GreaterOrEqual(t, index, 0)
	assert.Equal(t, string(pipeline.CompileApplication), document.Operations[index].Kind)
	assert.Equal(t, runtime.GOOS+"/"+runtime.GOARCH, document.Operations[index].Target)
	assert.NotEmpty(t, document.Operations[index].Label)
}

// The Pipeline's nodes are the plan's, for every system a person builds on, and these
// are the plans Wake really makes for a project init really wrote.
func TestThePipelineFollowsRealPlans(t *testing.T) {
	dir := t.TempDir()
	options := &flags.Init{ProjectName: "hello", ProjectDir: dir, ProductName: defaultProductName}
	require.NoError(t, initialiseTemplateBuildManifest(options, true))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/hello\n\ngo 1.26\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644))
	require.NoError(t, os.Mkdir(filepath.Join(dir, "views"), 0o755))
	loaded, err := manifest.Load(dir, "")
	require.NoError(t, err)
	for _, tt := range []struct {
		goos, goarch string
		want         []string
	}{
		{"darwin", "arm64", []string{"App", "Compile", "Disk image", "Icons", "Sign", "Views"}},
		{"windows", "amd64", []string{"Compile", "Installer", "Resources", "Views"}},
		{"linux", "amd64", []string{"AppImage", "Arch", "Compile", "Debian", "Fedora", "Icons", "Views"}},
	} {
		t.Run(tt.goos, func(t *testing.T) {
			plan, err := pipeline.PlanBuild(loaded.Config, pipeline.Request{Verb: "package", TargetOS: tt.goos, TargetArch: tt.goarch})
			require.NoError(t, err)
			var steps []constructor.PlannedStep
			for _, node := range plan.Nodes {
				steps = append(steps, constructor.PlannedStep{Step: pipeline.StepOf(node)})
			}
			assert.Equal(t, tt.want, constructor.PipelineLabels(steps))
		})
	}
}

func TestAnAppImageStandsDownAwayFromLinux(t *testing.T) {
	previous := manifestHostOS
	manifestHostOS = "darwin"
	t.Cleanup(func() { manifestHostOS = previous })
	spec := pipeline.PackageSpec{Format: "appimage", GTKVersion: 4, TargetOS: "linux", TargetArch: runtime.GOARCH, Project: manifest.Project{Native: true}}
	var stoodDown *pipeline.SkipError
	require.ErrorAs(t, nativePackageSkip(spec), &stoodDown)
	assert.True(t, strings.HasPrefix(stoodDown.Reason, "Needs Linux."))

	spec.Config.RuntimeRoot = "runtime"
	assert.NoError(t, nativePackageSkip(spec), "a Linux root was supplied")

	spec.Config.RuntimeRoot, spec.Project.Native = "", false
	assert.NoError(t, nativePackageSkip(spec), "a web project is told at planning, as it always was")
}

func TestAWakeProjectIsAProjectToTheMCPServer(t *testing.T) {
	root := eventsProject(t, "  native: true\n")
	_, out, err := (&mcpServer{root: root}).inspect(t.Context(), nil, mcpReadPathInput{})
	require.NoError(t, err)
	assert.True(t, out.IsProject, "it has a manifest instead of a Taskfile")
}

// hideInstalledNSIS keeps an NSIS installed where Windows puts it out of a test that
// is about a computer without it.
func hideInstalledNSIS(t *testing.T) {
	t.Helper()
	empty := t.TempDir()
	t.Setenv("ProgramFiles", empty)
	t.Setenv("ProgramFiles(x86)", empty)
}
