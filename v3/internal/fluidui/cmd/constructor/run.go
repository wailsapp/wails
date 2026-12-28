package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/internal/devrun"
	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/internal/fluidui/projecthost"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
)

// raiseWait bounds the question to a running application.
const raiseWait = 3 * time.Second

// closeWait bounds how long closing waits for a job, past projecthost's own grace.
const closeWait = 8 * time.Second

// planWait bounds asking wails3 for a plan, which reads the project but builds nothing.
const planWait = 30 * time.Second

// softwareRenderingEnv lets a development run use a software driver.
const softwareRenderingEnv = "WAILS_FLUIDUI_SOFTWARE"

// projectRunner runs the open project's wails3 commands for the editor's toolbar.
type projectRunner struct {
	editor  *constructor.Editor
	wails3  string
	job     *projecthost.Job
	project string // the folder job runs in
	address string // where the running application's automation listens
	traces  string // the folder of this run's recording, removed when it is replaced
}

func attachProjectRunner(editor *constructor.Editor, wails3 string) *projectRunner {
	r := &projectRunner{editor: editor, wails3: wails3}
	editor.OnOpenFile = r.show
	editor.OnReveal = r.reveal
	editor.OnOpenBuilt = r.openBuilt
	editor.OnShowApp = r.showApp
	editor.DescribeResult = describeResult
	editor.AppAddress = func() string { return r.address }
	editor.ConnectState = connectState
	editor.OnPlan = r.plan
	editor.OnPlanProfile = func(directory, profile string) ([]constructor.PlannedStep, error) {
		return r.planned(directory, profile)
	}
	r.offerCommands()
	return r
}

// offerCommands gives the toolbar's buttons something to do, for the projects
// that can be run. A constructor.json project has no application to start.
func (r *projectRunner) offerCommands() {
	e := r.editor
	if !viewdoc.IsViewFile(e.Path) {
		e.OnRun, e.OnBuild, e.OnPackage, e.OnStop, e.OnPackageTarget, e.OnDebug = nil, nil, nil, nil, nil, nil
		e.OnPackageProfile, e.OnBuildTarget, e.OnSignTarget = nil, nil, nil
		return
	}
	e.OnRun = r.run
	e.OnDebug = r.debug
	e.DebugConnect = connectDebugger
	e.InstallDebugger = installDelve
	e.OnBuild = func() { r.start(constructor.BuildJob, nil, "build") }
	e.OnPackage = func() { r.start(constructor.PackageJob, nil, "package") }
	e.OnPackageTarget = func(target string, formats []string) {
		r.start(constructor.PackageJob, nil, "package", "--targets", target, "--formats", strings.Join(formats, ","))
	}
	e.OnPackageProfile = func(profile string) { r.start(constructor.PackageJob, nil, "build", profile) }
	e.OnBuildTarget = func(target string) { r.start(constructor.BuildJob, nil, "build", "--targets", target) }
	e.OnSignTarget = func(target string, formats []string) {
		r.start(constructor.PackageJob, nil, "sign", "--targets", target, "--formats", strings.Join(formats, ","))
	}
	e.OnStop = r.stop
}

func (r *projectRunner) run() { r.runApp() }

// debug runs the app as run does, under Delve, and says where Delve waits for the
// editor's debugger. Delve missing is said in words the editor offers an install for.
func (r *projectRunner) debug() (string, error) {
	if _, err := findDelve(); err != nil {
		return "", err
	}
	address, err := freeLoopbackAddress()
	if err != nil {
		return "", fmt.Errorf("find a port for the debugger: %w", err)
	}
	if !r.runApp("--debug", address) {
		return "", nil
	}
	r.editor.ConsolePrint("Debugging: the app is built without optimisations and runs under Delve, which listens at " + address + " for Constructor only")
	return address, nil
}

// runApp runs wails3 dev with extra arguments, and reports whether it started.
func (r *projectRunner) runApp(extra ...string) bool {
	if directory, err := constructor.ProjectDirectory(r.editor.Path); err == nil {
		if other, ok := devrun.Find(directory); ok {
			r.editor.ConsoleOffer(fmt.Sprintf("wails3 dev is already running this project (process %d)", other.PID), "Stop it and run", func() { r.replace(other) })
			return false
		}
	}
	address, err := freeLoopbackAddress()
	if err != nil {
		r.report(fmt.Errorf("find a port for the app: %w", err))
		return false
	}
	r.address = address
	environment := []string{"WAILS_FLUIDUI_MCP=" + address, devrun.StayBehindEnv + "=1"}
	if r.editor.SoftwareRendering {
		environment = append(environment, softwareRenderingEnv+"=1")
	}
	trace, traceErr := r.newTrace()
	if traceErr == nil {
		environment = append(environment, viewtrace.FileEnv+"="+trace)
	}
	r.start(constructor.RunJob, environment, append([]string{"dev"}, extra...)...)
	if !r.editor.JobRunning() {
		return false
	}
	r.editor.ConsolePrint(automationNote(address))
	if traceErr != nil {
		r.editor.ConsolePrint(fmt.Sprintf("The Timeline has nothing to show for this run: %v", traceErr))
		return true
	}
	r.editor.ConsolePrint(traceNote)
	r.editor.FollowTrace(trace)
	return true
}

// traceNote says what running from here turns on. Automation alone would record to
// memory, and this also writes it to a file for the panel.
const traceNote = "Recording is on for this run, for the Timeline panel. It stays on this computer, and production builds cannot record"

// newTrace chooses a file for a run to record to, replacing the last run's. The folder
// keeps it from anyone else on the machine, as the values may be private.
func (r *projectRunner) newTrace() (string, error) {
	r.dropTrace()
	directory, err := os.MkdirTemp("", "constructor-trace-")
	if err != nil {
		return "", err
	}
	r.traces = directory
	return filepath.Join(directory, "trace.jsonl"), nil
}

func (r *projectRunner) dropTrace() {
	if r.traces != "" {
		_ = os.RemoveAll(r.traces)
		r.traces = ""
	}
}

// showApp brings the running application forward, through the automation it serves.
func (r *projectRunner) showApp() error {
	allowForeground()
	if err := raiseApplication(r.address); err != nil {
		return err
	}
	return foregroundGiven()
}

// raiseApplication asks the application at address to bring its window forward.
func raiseApplication(address string) error {
	ctx, cancel := context.WithTimeout(context.Background(), raiseWait)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "constructor", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: "http://" + address + "/mcp"}, nil)
	if err != nil {
		return err
	}
	defer session.Close()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "raise_window", Arguments: map[string]any{}})
	if err == nil && result.IsError {
		err = errors.New("the application refused")
	}
	return err
}

// replace stops the wails3 dev that a terminal started, then runs as usual.
func (r *projectRunner) replace(other devrun.Run) {
	stopping := &stoppingRun{done: make(chan struct{})}
	go func() {
		stopping.err = other.Stop()
		close(stopping.done)
	}()
	r.editor.RunAfter(stopping, fmt.Sprintf("stop wails3 dev (process %d)", other.PID))
}

// stoppingRun is another process's run ending, as the Console follows a command.
type stoppingRun struct {
	done chan struct{}
	err  error
}

func (s *stoppingRun) Drain() ([]string, int) { return nil, 0 }

func (s *stoppingRun) Running() bool {
	select {
	case <-s.done:
		return false
	default:
		return true
	}
}

func (s *stoppingRun) Err() error {
	select {
	case <-s.done:
		return s.err
	default:
		return nil
	}
}

// automationNote says what running from here turns on, which a terminal's wails3
// dev leaves off.
func automationNote(address string) string {
	return "Automation is on for this run, for Constructor's Preview and inspection: http://" + address + "/mcp, reachable from this computer only"
}

// start runs one wails3 command. CGO_ENABLED clears what the CLI set to compile
// Constructor: the application's build needs its own default.
func (r *projectRunner) start(kind constructor.JobKind, environment []string, args ...string) {
	path, err := r.executable()
	if err != nil {
		r.report(err)
		return
	}
	directory, err := constructor.ProjectDirectory(r.editor.Path)
	if err != nil {
		r.report(err)
		return
	}
	command := projecthost.Command{Path: path, Env: append(environment, "CGO_ENABLED="), Events: constructor.WakeProject(directory)}
	job, err := command.Start(directory, args...)
	if err != nil {
		r.report(fmt.Errorf("start %s: %w", path, err))
		return
	}
	r.job, r.project = job, directory
	r.editor.StartJob(kind, job, path+" "+strings.Join(args, " "))
}

// plan asks wails3 what a build of a Wake project would do. Nothing is built, so it
// runs beside whatever else is happening, and is given as long as a plan takes.
func (r *projectRunner) plan(directory string, formats []string) ([]constructor.PlannedStep, error) {
	if len(formats) == 0 {
		return r.planned(directory)
	}
	return r.planned(directory, "--formats", strings.Join(formats, ","))
}

// planned is the plan of wails3 build with what says which build: formats, or a profile.
func (r *projectRunner) planned(directory string, which ...string) ([]constructor.PlannedStep, error) {
	path, err := r.executable()
	if err != nil {
		return nil, err
	}
	output, err := planOutput(path, directory, which)
	if err != nil {
		return nil, err
	}
	return constructor.ParsePlan(output)
}

func planOutput(wails3, directory string, which []string) ([]byte, error) {
	arguments := append([]string{"build", "--plan", "--json"}, which...)
	ctx, cancel := context.WithTimeout(context.Background(), planWait)
	defer cancel()
	cmd := exec.CommandContext(ctx, wails3, arguments...)
	cmd.Dir = directory
	cmd.Env = append(os.Environ(), "NO_COLOR=1", "WAILS_MCP_CHILD=1", "CGO_ENABLED=", features.WakeEnv+"=1")
	var failure strings.Builder
	cmd.Stderr = &failure
	output, err := cmd.Output()
	if err != nil {
		if message := strings.TrimSpace(failure.String() + string(output)); message != "" {
			return nil, errors.New(message)
		}
		return nil, err
	}
	return output, nil
}

// executable is the wails3 the CLI named, or failing that the one on PATH.
func (r *projectRunner) executable() (string, error) {
	if r.wails3 != "" {
		return r.wails3, nil
	}
	path, err := exec.LookPath("wails3")
	if err != nil {
		return "", fmt.Errorf("wails3 was not found: start Constructor with wails3 edit, or add wails3 to PATH")
	}
	return filepath.Abs(path)
}

func (r *projectRunner) report(err error) {
	r.editor.ConsolePrint(err.Error())
	r.editor.Status = err.Error()
}

func (r *projectRunner) stop() {
	if r.job != nil {
		r.job.Stop()
	}
}

// projectChanged stops a command that belongs to the project being left. Another
// view of the same project keeps it, as the application shows them all.
func (r *projectRunner) projectChanged(path string) {
	if r.job != nil && r.job.Running() {
		if directory, err := constructor.ProjectDirectory(path); err != nil || directory != r.project {
			r.editor.StopJob()
		}
	}
	r.editor.ConsoleOffer("", "", nil)
	r.offerCommands()
}

// close ends a running command, so that the application does not outlive the
// editor. The unsaved-work prompt has already been answered.
func (r *projectRunner) close() {
	defer r.dropTrace()
	if r.job == nil || !r.job.Running() {
		return
	}
	r.job.Stop()
	select {
	case <-r.job.Done():
	case <-time.After(closeWait):
	}
}

func (r *projectRunner) show(path string) {
	if err := openWithSystem(path); err != nil {
		r.report(fmt.Errorf("open %s: %w", path, err))
	}
}

// openBuilt runs what Build or Package made. Software rendering goes with it if this
// session uses it: someone who has already said this computer has no GPU has no need to
// be asked again. It comes to the front where the platform lets it.
func (r *projectRunner) openBuilt(path string) {
	app, err := builtApplication(path)
	if err != nil {
		r.report(err)
		return
	}
	environment := builtEnvironment(os.Environ(), r.editor.SoftwareRendering)
	command := builtCommand(runtime.GOOS, app, environment)
	cmd := exec.Command(command[0], command[1:]...)
	cmd.Dir = filepath.Dir(app)
	cmd.Env = environment
	allowForeground()
	if err := cmd.Start(); err != nil {
		r.report(fmt.Errorf("open %s: %w", app, err))
		return
	}
	go cmd.Wait()
	r.editor.Status = "Opened " + filepath.Base(app)
}

// builtCommand starts what was built. open starts a bundle, and hands it nothing of its
// own environment unless told.
func builtCommand(goos, app string, environment []string) []string {
	if goos != "darwin" || !strings.HasSuffix(app, ".app") {
		return []string{app}
	}
	command := []string{"open"}
	if switched := softwareEntry(environment); switched != "" {
		command = append(command, "--env", switched)
	}
	return append(command, app)
}

func softwareEntry(environment []string) string {
	for _, entry := range environment {
		if name, _, _ := strings.Cut(entry, "="); name == softwareRenderingEnv {
			return entry
		}
	}
	return ""
}

// builtEnvironment leaves out what this process set in choosing a driver, which refuses
// an application with a reason that has no dialog, and keeps the choice of software
// rendering, whether it was made here or before Constructor started.
func builtEnvironment(environment []string, software bool) []string {
	kept := slices.DeleteFunc(slices.Clone(environment), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		return slices.Contains(gpudevice.DriverVariables, name)
	})
	if software && softwareEntry(kept) == "" {
		kept = append(kept, softwareRenderingEnv+"=1")
	}
	return kept
}

// builtApplication finds what can be run in what a command made: the thing itself,
// or the likeliest thing in the folder it left its packages in. An AppImage carries
// what it needs, so it comes before the plain binary; the -dev binary is Run's.
func builtApplication(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.IsDir() || strings.HasSuffix(path, ".app") {
		return path, nil
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return "", err
	}
	rank := func(name string, mode os.FileMode) int {
		switch {
		case strings.HasSuffix(name, "-dev"), strings.HasSuffix(name, "-dev.exe"), strings.Contains(name, "installer"):
			return 0
		case strings.HasSuffix(name, ".AppImage"):
			return 4
		case strings.HasSuffix(name, ".app"):
			return 3
		case strings.HasSuffix(name, ".exe"):
			return 2
		case filepath.Ext(name) == "" && mode.IsRegular() && mode&0o111 != 0:
			return 1
		}
		return 0
	}
	best, bestRank := "", 0
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if rank := rank(entry.Name(), info.Mode()); rank > bestRank {
			best, bestRank = filepath.Join(path, entry.Name()), rank
		}
	}
	if best == "" {
		return "", fmt.Errorf("nothing in %s can be run from here: Reveal shows what was made", path)
	}
	return best, nil
}

// openWithSystem hands a file or folder to the system's default app. None of the
// three can be told a line number, so the Console keeps showing it.
func openWithSystem(path string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", path)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

// freeLoopbackAddress picks a port for the application's automation server.
func freeLoopbackAddress() (string, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	defer listener.Close()
	return listener.Addr().String(), nil
}

const adHocNote = "Ad-hoc signed: other Macs will refuse it without a Developer ID signature"

// describeResult says when a macOS application can only run where it was built.
func describeResult(path string) string {
	if !strings.HasSuffix(path, ".app") {
		return ""
	}
	output, err := exec.Command("codesign", "-dv", path).CombinedOutput()
	if err != nil || adHocSigned(string(output)) {
		return adHocNote
	}
	return ""
}

func adHocSigned(codesign string) bool { return strings.Contains(codesign, "Signature=adhoc") }
