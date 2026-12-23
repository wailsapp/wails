package constructor

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type fakeJob struct {
	lines   []string
	dropped int
	done    bool
	err     error
}

func (j *fakeJob) Drain() ([]string, int) {
	lines, dropped := j.lines, j.dropped
	j.lines, j.dropped = nil, 0
	return lines, dropped
}
func (j *fakeJob) Running() bool { return !j.done }
func (j *fakeJob) Err() error    { return j.err }

type recordingClipboard struct{ text string }

func (c *recordingClipboard) ReadText() (string, error) { return c.text, nil }
func (c *recordingClipboard) WriteText(text string) error {
	c.text = text
	return nil
}

// consoleEditor opens a view in a project folder, so paths resolve as they do in
// a real one.
func consoleEditor(t *testing.T) *Editor {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "views"), 0o700); err != nil {
		t.Fatal(err)
	}
	e := chromeEditor(t)
	e.SetPath(filepath.Join(root, "views", "main"+viewdoc.ViewFileSuffix))
	e.OnRun, e.OnBuild, e.OnPackage, e.OnStop = func() {}, func() {}, func() {}, func() {}
	e.Tick()
	e.ShowStage(stageTest)
	e.Tick()
	return e
}

func running(e *Editor, kind JobKind, lines ...string) *fakeJob {
	job := &fakeJob{lines: lines}
	e.StartJob(kind, job, "wails3 "+string(kind))
	e.Tick()
	return job
}

func (j *fakeJob) say(e *Editor, lines ...string) {
	j.lines = append(j.lines, lines...)
	e.Tick()
}

func (j *fakeJob) end(e *Editor, err error) {
	j.done, j.err = true, err
	e.Tick()
}

func consoleText(e *Editor) string { return strings.Join(e.console.lines, "\n") }

func TestConsoleBelongsToViewProjects(t *testing.T) {
	e := chromeEditor(t)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	if _, ok := e.UI.Bounds("editor:console-copy"); ok && !editorInfo(e, "editor:console-copy").Hidden {
		t.Fatal("a constructor.json project offers a Console")
	}
	full := editorBounds(t, e, e.Workspace.ContentID("canvas")).H
	e.SetPath("main" + viewdoc.ViewFileSuffix)
	e.Tick()
	e.ShowStage(stageTest)
	e.Tick()
	if editorInfo(e, consoleRun).Hidden {
		t.Fatal("a view file has no Console")
	}
	e.SetPath("constructor.json")
	e.Tick()
	if got := editorBounds(t, e, e.Workspace.ContentID("canvas")).H; got != full {
		t.Fatalf("canvas is %v tall, was %v", got, full)
	}
}

func TestToolbarFollowsTheJob(t *testing.T) {
	e := consoleEditor(t)
	hidden := func(id string) bool { return e.widgets["editor:"+id].Hidden }
	disabled := func(id string) bool { return e.widgets["editor:"+id].Disabled }
	if hidden("run-app") || !hidden("stop-app") {
		t.Fatal("an idle project shows Run")
	}
	if got := e.widgets["editor:run-app"].Text; got != "Run" {
		t.Fatalf("Run is labelled %q", got)
	}
	job := running(e, RunJob)
	if !hidden("run-app") || hidden("stop-app") || disabled("build-app") || e.widgets[deployPackage].Disabled {
		t.Fatal("a running app should offer Stop, and Build and Package by stopping it")
	}
	stop, _ := e.UI.Bounds("editor:stop-app")
	if stop.W == 0 {
		t.Fatal("Stop has no place in the toolbar")
	}
	job.end(e, nil)
	if hidden("run-app") || !hidden("stop-app") || disabled("run-app") || disabled("build-app") {
		t.Fatal("the toolbar did not return to Run")
	}
	if got := e.widgets["editor:console-state"].Text; got != "The app has exited" {
		t.Fatalf("headline %q", got)
	}
}

func TestStopAsksTheHostOnce(t *testing.T) {
	e := consoleEditor(t)
	stops := 0
	e.OnStop = func() { stops++ }
	job := running(e, RunJob)
	editorClick(t, e, "editor:stop-app")
	if stops != 1 || !e.widgets["editor:stop-app"].Disabled {
		t.Fatalf("%d stops, disabled %v", stops, e.widgets["editor:stop-app"].Disabled)
	}
	job.end(e, errors.New("exit status 1")) // Windows ends a tree by force.
	if got := e.widgets["editor:console-state"].Text; got != "Stopped" {
		t.Fatalf("headline %q", got)
	}
}

func TestRunSavesFirst(t *testing.T) {
	e := consoleEditor(t)
	if err := e.Document.Save(e.Path); err != nil {
		t.Fatal(err)
	}
	if err := e.Document.Update(e.Document.CurrentWindow().Root.ID, "Edit", func(n *viewdoc.Node) { n.Props["padding"] = "1px" }); err != nil {
		t.Fatal(err)
	}
	if !e.Document.Dirty() {
		t.Fatal("fixture must have unsaved work")
	}
	ran := false
	e.OnRun = func() { ran = true }
	e.startJob(e.OnRun)
	if !ran || e.Document.Dirty() {
		t.Fatalf("ran %v, dirty %v", ran, e.Document.Dirty())
	}
}

func TestConsoleLeavesOutNoise(t *testing.T) {
	e := consoleEditor(t)
	job := running(e, BuildJob,
		"task: [build] go build -o bin/x .",
		"# changeme",
		"ld: warning: object file (/tmp/go-link/000029.o) was built for newer 'macOS' version (27.0) than being linked (11.0)",
		"\x1b[2m9:56PM\x1b[0m \x1b[91mERR\x1b[0m reload failed",
		"Need docs? \x1b]8;;https://v3.wails.io\x1b\\wails3 docs\x1b]8;;\x1b\\ now",
	)
	text := consoleText(e)
	for _, noise := range []string{"ld: warning", "# changeme", "\x1b", "https://"} {
		if strings.Contains(text, noise) {
			t.Fatalf("%q reached the Console:\n%s", noise, text)
		}
	}
	for _, kept := range []string{"9:56PM ERR reload failed", "Need docs? wails3 docs now"} {
		if !strings.Contains(text, kept) {
			t.Fatalf("%q is missing:\n%s", kept, text)
		}
	}
	job.end(e, nil)
}

func TestConsoleShowsTheEndOfAProgressLine(t *testing.T) {
	e := consoleEditor(t)
	running(e, BuildJob, "Downloading 10%\rDownloading 50%\rAppImage created\r")
	if text := consoleText(e); strings.Contains(text, "Downloading") || !strings.HasSuffix(text, "AppImage created") {
		t.Fatalf("console shows:\n%q", text)
	}
}

func TestCompileErrorIsABannerThatOpensTheFile(t *testing.T) {
	e := consoleEditor(t)
	var opened string
	e.OnOpenFile = func(path string) { opened = path }
	job := running(e, RunJob, "task: [prepare] go build -o bin/x-dev .", "task: [run] ./bin/x-dev")
	if e.console.headline != "Running" {
		t.Fatalf("headline %q", e.console.headline)
	}
	job.say(e, "task: [sync] wails3 edit sync", "task: [prepare] go build -o bin/x-dev .", "# changeme/views",
		"views/notes.go:41:2: undefined: title", "views/notes.go:42:2: undefined: body")
	if !strings.HasPrefix(e.console.banner.text, "views/notes.go:41:2: undefined: title") || !strings.HasSuffix(e.console.banner.text, "(and 1 more)") {
		t.Fatalf("banner %q", e.console.banner.text)
	}
	if !strings.Contains(consoleText(e), "# changeme/views\nviews/notes.go:41:2") {
		t.Fatalf("the error lost its package:\n%s", consoleText(e))
	}
	if e.console.headline != "Running the last build that compiled" {
		t.Fatalf("headline %q", e.console.headline)
	}
	if !e.JobRunning() || e.widgets["editor:console-banner"].Hidden && !e.geometryDirty {
		t.Fatal("the app is still up and the banner must show")
	}
	e.Tick()
	if editorInfo(e, "editor:console-banner").Hidden {
		t.Fatal("no banner")
	}
	editorClick(t, e, "editor:console-banner")
	directory, _ := ProjectDirectory(e.Path)
	if opened != filepath.Join(directory, "views", "notes.go") {
		t.Fatalf("opened %q", opened)
	}
	if !strings.Contains(e.Status, "line 41") {
		t.Fatalf("status %q", e.Status)
	}
	job.say(e, "task: [sync] wails3 edit sync", "task: [prepare] go build -o bin/x-dev .", "task: [run] ./bin/x-dev")
	e.Tick()
	if !editorInfo(e, "editor:console-banner").Hidden || e.console.headline != "Running" {
		t.Fatalf("the fix left %q, %q", e.console.banner.text, e.console.headline)
	}
}

func TestSyntaxErrorFromSyncIsRecognised(t *testing.T) {
	e := consoleEditor(t)
	running(e, RunJob, "task: [sync] wails3 edit sync", "  ERROR   views/preferences.go:86:14: expected ')', found '{'")
	if e.console.banner.file != "views/preferences.go" || e.console.banner.line != 86 {
		t.Fatalf("banner %+v", e.console.banner)
	}
}

func TestCompileErrorPaths(t *testing.T) {
	for line, want := range map[string]string{
		`views/notes.go:41:2: undefined: title`:                    "views/notes.go",
		`  ERROR   views/notes.go:41:2: expected ')', found '{'`:   "views/notes.go",
		`views\\notes.go:41:2: undefined: title`:                   `views\\notes.go`,
		`C:\\Users\\me\\x\\views\\notes.go:41:2: undefined: title`: `C:\\Users\\me\\x\\views\\notes.go`,
		`.\\main.go:9:1: syntax error: unexpected }`:               `.\\main.go`,
		`main.go:9: missing return`:                                "main.go",
	} {
		match := compileProblem.FindStringSubmatch(line)
		if match == nil || match[1] != want {
			t.Fatalf("%q: got %q", line, match)
		}
	}
	for _, line := range []string{"go: downloading example.com/x v1.0.0", "exit status 1", "task: [build] go build -o bin/x ."} {
		if compileProblem.MatchString(line) {
			t.Fatalf("%q is no compile error", line)
		}
	}
}

func TestApplicationLogIsNotACompileError(t *testing.T) {
	e := consoleEditor(t)
	running(e, RunJob, "task: [run] ./bin/x-dev", "main.go:12: 3 notes loaded")
	if e.console.banner.kind != noBanner {
		t.Fatalf("banner %+v", e.console.banner)
	}
}

func TestFailedRunEndsOnTheCompileError(t *testing.T) {
	e := consoleEditor(t)
	job := running(e, RunJob, "task: [prepare] go build -o bin/x-dev .", "views/a.go:1:1: bad")
	job.end(e, errors.New("exit status 1"))
	if e.console.headline != "Could not compile" || e.console.banner.kind != compileBanner {
		t.Fatalf("headline %q, banner %+v", e.console.headline, e.console.banner)
	}
}

func TestSoftwareRenderingRestarts(t *testing.T) {
	e := consoleEditor(t)
	runs := 0
	e.OnRun = func() { runs++ }
	stops := 0
	e.OnStop = func() { stops++ }
	job := running(e, RunJob, "task: [run] ./bin/x-dev",
		`hardware GPU required, but OpenGL initialized software device "llvmpipe"; automatic software fallback is refused, so set WAILS_FLUIDUI_SOFTWARE=1 to allow it`)
	e.Tick()
	if e.console.banner.action != softwareAction {
		t.Fatalf("banner %+v", e.console.banner)
	}
	editorClick(t, e, "editor:console-action")
	if !e.SoftwareRendering || stops != 1 || runs != 0 {
		t.Fatalf("software %v, %d stops, %d runs", e.SoftwareRendering, stops, runs)
	}
	job.end(e, nil)
	if runs != 1 {
		t.Fatalf("%d runs after stopping", runs)
	}
}

func TestSoftwareRenderingAfterTheAppHasGone(t *testing.T) {
	e := consoleEditor(t)
	runs := 0
	e.OnRun = func() { runs++ }
	job := running(e, RunJob, "task: [run] ./bin/x-dev", "software fallback is refused, so set WAILS_FLUIDUI_SOFTWARE=1 to allow it")
	job.end(e, errors.New("exit status 1"))
	e.Tick()
	if e.console.banner.kind != softwareBanner {
		t.Fatalf("the offer went with the app: %+v", e.console.banner)
	}
	editorClick(t, e, "editor:console-action")
	if runs != 1 {
		t.Fatalf("%d runs", runs)
	}
}

func TestBuildAndPackageShowTheirResult(t *testing.T) {
	e := consoleEditor(t)
	directory, _ := ProjectDirectory(e.Path)
	if err := os.MkdirAll(filepath.Join(directory, "bin", "x.app"), 0o700); err != nil {
		t.Fatal(err)
	}
	var revealed string
	e.OnReveal = func(path string) { revealed = path }

	job := running(e, BuildJob, "task: [build] go build -tags production -o bin/x .")
	job.end(e, nil)
	e.Tick()
	if e.console.banner.text != "Built bin/x" {
		t.Fatalf("banner %q", e.console.banner.text)
	}
	editorClick(t, e, "editor:console-action")
	if revealed != filepath.Join(directory, "bin", "x") {
		t.Fatalf("revealed %q, not the file", revealed)
	}

	e.DescribeResult = func(path string) string {
		if filepath.Base(path) != "x.app" {
			t.Fatalf("described %q", path)
		}
		return "Ad-hoc signed"
	}
	revealed = ""
	job = running(e, PackageJob, `task: [darwin:build:native] go build -tags production -o "bin/x"`, "Packaged bin/x.app")
	job.end(e, nil)
	e.Tick()
	if e.console.banner.text != "Packaged bin/x.app · Ad-hoc signed" {
		t.Fatalf("banner %q", e.console.banner.text)
	}
	if !strings.Contains(consoleText(e), "Ad-hoc signed") {
		t.Fatalf("the note is not in the output:\n%s", consoleText(e))
	}
	editorClick(t, e, "editor:console-banner")
	if revealed != filepath.Join(directory, "bin", "x.app") {
		t.Fatalf("revealed %q, not the bundle", revealed)
	}
	e.DescribeResult = nil

	// With nothing new in the folder, the command's own words stand. The steps after
	// that line are not what was packaged.
	long := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(directory, "bin", "x.app"), long, long); err != nil {
		t.Fatal(err)
	}
	job = running(e, PackageJob, "Packaged .deb, .rpm and Arch packages in bin", `task: [linux:build] go build -o "bin/x"`)
	job.end(e, nil)
	if e.console.banner.path != filepath.Join(directory, "bin") || e.console.banner.text != "Packaged .deb, .rpm and Arch packages in bin" {
		t.Fatalf("banner %+v", e.console.banner)
	}
	if e.console.headline != "Packaged" {
		t.Fatalf("headline %q repeats the banner", e.console.headline)
	}
}

func TestPackageListsEverythingItMade(t *testing.T) {
	e := consoleEditor(t)
	directory, _ := ProjectDirectory(e.Path)
	bin := filepath.Join(directory, "bin")
	write := func(name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(bin, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	write("yesterday.AppImage")
	long := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(bin, "yesterday.AppImage"), long, long); err != nil {
		t.Fatal(err)
	}
	job := running(e, PackageJob, "Packaged .deb and Arch packages in bin")
	for _, name := range []string{"x_1.0_amd64.deb", "x-1.0-x86_64.pkg.tar.zst", "x-x86_64.AppImage"} {
		write(name)
	}
	job.end(e, nil)
	if e.console.banner.text != "Packaged 3 files in bin" || e.console.banner.path != filepath.Join(bin, "x-x86_64.AppImage") {
		t.Fatalf("banner %+v", e.console.banner)
	}
	if want := "Packaged x-x86_64.AppImage, x-1.0-x86_64.pkg.tar.zst, x_1.0_amd64.deb"; !strings.Contains(consoleText(e), want) {
		t.Fatalf("the list is not in the output:\n%s", consoleText(e))
	}
}

// What wails3 package printed on Linux: the AppImage step's progress bar left no end
// of line, so the Taskfile's own word on what it made landed on the end of the bar.
func TestAPackageBehindAProgressBarIsStillThePackage(t *testing.T) {
	e := consoleEditor(t)
	directory, _ := ProjectDirectory(e.Path)
	bin := filepath.Join(directory, "bin")
	if err := os.Mkdir(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	job := running(e, PackageJob, `task: [linux:build] go build -tags production -o "bin/notes"`,
		"AppImage created: /home/cua/notes/bin/notes-x86_64.AppImage [4/5] ███ 80% | 29sPackaged .deb, .rpm, Arch and AppImage packages in bin")
	for name, mode := range map[string]os.FileMode{"notes": 0o700, "notes-dev": 0o700, "notes-x86_64.AppImage": 0o700, "notes_0.1.0_amd64.deb": 0o600} {
		if err := os.WriteFile(filepath.Join(bin, name), nil, mode); err != nil {
			t.Fatal(err)
		}
	}
	job.end(e, nil)
	e.Tick()
	if want := filepath.Join(bin, "notes-x86_64.AppImage"); e.console.banner.path != want {
		t.Fatalf("Open built app would run %q", e.console.banner.path)
	}
	if got := strings.Join(madeNames(e.console.made), " "); got != "notes-x86_64.AppImage notes notes_0.1.0_amd64.deb" {
		t.Fatalf("listed %q", got)
	}
	if e.console.banner.text != "Packaged 3 files in bin" {
		t.Fatalf("banner %q", e.console.banner.text)
	}
}

func TestEachThingPackagedCanBeOpenedAndRevealed(t *testing.T) {
	e := consoleEditor(t)
	directory, _ := ProjectDirectory(e.Path)
	bin := filepath.Join(directory, "bin")
	if err := os.Mkdir(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	var ran, opened, revealed []string
	e.OnOpenBuilt = func(path string) { ran = append(ran, filepath.Base(path)) }
	e.OnOpenFile = func(path string) { opened = append(opened, filepath.Base(path)) }
	e.OnReveal = func(path string) { revealed = append(revealed, filepath.Base(path)) }
	job := running(e, PackageJob, "Packaged .deb and AppImage packages in bin")
	for name, mode := range map[string]os.FileMode{"x.AppImage": 0o700, "x.deb": 0o600} {
		if err := os.WriteFile(filepath.Join(bin, name), nil, mode); err != nil {
			t.Fatal(err)
		}
	}
	job.end(e, nil)
	e.Tick()
	if list := e.widgets[consoleMadeList]; list.Hidden || list.Bounds.H < madeRowHeight {
		t.Fatalf("list %+v", list.Bounds)
	}
	row := func(i int, part string) string { return fmt.Sprintf("%s:%d:%s", consoleMadeRows, i, part) }
	if name, ok := e.UI.Lookup(row(1, "name")); !ok || name.Text != "x.deb" {
		t.Fatalf("second row %+v", name)
	}
	editorClick(t, e, row(0, "open"))
	editorClick(t, e, row(1, "open"))
	editorClick(t, e, row(1, "reveal"))
	if !slices.Equal(ran, []string{"x.AppImage"}) || !slices.Equal(opened, []string{"x.deb"}) || !slices.Equal(revealed, []string{"x.deb"}) {
		t.Fatalf("ran %v, opened %v, revealed %v", ran, opened, revealed)
	}
	running(e, RunJob)
	e.Tick()
	if !e.widgets[consoleMadeList].Hidden {
		t.Fatal("the list outlived its result")
	}
}

func TestDevelopmentBinariesAreNotWhatWasMade(t *testing.T) {
	folder := t.TempDir()
	for _, name := range []string{"notes-dev", "notes-dev.exe", ".DS_Store", "notes.exe", "notes-amd64-installer.exe"} {
		if err := os.WriteFile(filepath.Join(folder, name), nil, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if got := strings.Join(madeNames(madeSince(folder, time.Now().Add(-time.Minute))), " "); got != "notes.exe notes-amd64-installer.exe" {
		t.Fatalf("listed %q", got)
	}
}

func TestFailedPackageSaysSo(t *testing.T) {
	e := consoleEditor(t)
	job := running(e, PackageJob, "makensis not found")
	job.end(e, errors.New("exit status 1"))
	if e.console.headline != "Package failed: exit status 1" || e.console.banner.kind != noBanner {
		t.Fatalf("headline %q, banner %+v", e.console.headline, e.console.banner)
	}
}

func TestAnOfferRunsOnceAndCanBeWithdrawn(t *testing.T) {
	e := consoleEditor(t)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	pressed := 0
	offer := func() { pressed++ }
	e.ConsoleOffer("wails3 dev is already running", "Stop it and run", offer)
	e.Tick()
	if editorInfo(e, "editor:console-banner").Hidden || e.widgets["editor:console-action"].Text != "Stop it and run" {
		t.Fatalf("banner %+v", e.console.banner)
	}
	if !strings.Contains(consoleText(e), "wails3 dev is already running") || e.Status != "wails3 dev is already running" {
		t.Fatalf("status %q, console %q", e.Status, consoleText(e))
	}
	editorClick(t, e, "editor:console-action")
	if pressed != 1 || e.console.banner.kind != noBanner {
		t.Fatalf("pressed %d, banner %+v", pressed, e.console.banner)
	}
	e.ConsoleOffer("again", "Stop it and run", offer)
	e.ConsoleOffer("", "", nil)
	if e.console.banner.kind != noBanner {
		t.Fatalf("banner %+v", e.console.banner)
	}
	e.console.banner = consoleBanner{kind: resultBanner, text: "Built"}
	e.ConsoleOffer("", "", nil)
	if e.console.banner.kind != resultBanner {
		t.Fatal("withdrawing an offer cleared something else")
	}
}

func TestRunAfterRunsWhenTheWayIsClear(t *testing.T) {
	e := consoleEditor(t)
	ran := 0
	e.OnRun = func() { ran++ }
	job := &fakeJob{}
	e.RunAfter(job, "stop wails3 dev")
	e.Tick()
	if ran != 0 || e.console.headline != "Stopping…" {
		t.Fatalf("ran %d, headline %q", ran, e.console.headline)
	}
	job.end(e, nil)
	if ran != 1 {
		t.Fatalf("ran %d", ran)
	}
}

func TestClosingSaysWhatItStops(t *testing.T) {
	e := consoleEditor(t)
	if e.HoldsClose() {
		t.Fatal("nothing is running or unsaved")
	}
	e.AskToClose()
	if !e.Closing() {
		t.Fatal("with nothing to ask, closing should just close")
	}

	for _, tt := range []struct {
		kind JobKind
		says string
	}{
		{RunJob, "stops the running app"},
		{BuildJob, "stops the build"},
		{PackageJob, "stops packaging"},
	} {
		e := consoleEditor(t)
		job := running(e, tt.kind)
		if !e.HoldsClose() {
			t.Fatal("the window would close by itself")
		}
		e.AskToClose()
		e.Tick()
		dialog := editorInfo(e, closeDialog)
		if e.Closing() || !dialog.Open || !strings.Contains(e.widgets[closeDialog].Content, tt.says) {
			t.Fatalf("closing %v, open %v, says %q", e.Closing(), dialog.Open, e.widgets[closeDialog].Content)
		}
		editorClick(t, e, "editor:close-cancel")
		if e.Closing() || editorInfo(e, closeDialog).Open {
			t.Fatal("Cancel did not keep the window")
		}
		e.AskToClose()
		e.Tick()
		editorClick(t, e, "editor:close-stop")
		if !e.Closing() {
			t.Fatal("Stop and close did not close")
		}
		job.end(e, nil)
	}
}

func TestUnsavedWorkDialogSaysWhatClosingStops(t *testing.T) {
	f := followProject(t)
	e := f.e
	f.edit()
	e.AskToClose()
	if got := e.widgets["editor:dirty-dialog"].Content; got != "Save your changes before closing?" {
		t.Fatalf("with nothing running it says %q", got)
	}
	_ = e.UI.CloseOverlay("editor:dirty-dialog")
	e.pendingClose = false
	running(e, RunJob)
	e.AskToClose()
	if got := e.widgets["editor:dirty-dialog"].Content; !strings.Contains(got, "closing?") || !strings.Contains(got, "stops the running app") {
		t.Fatalf("it says %q", got)
	}
	if editorInfo(e, closeDialog).Open {
		t.Fatal("two dialogs asked the same thing")
	}
}

func TestConsoleHistoryIsBounded(t *testing.T) {
	e := consoleEditor(t)
	job := running(e, RunJob, "task: [run] ./bin/x-dev")
	for i := range consoleHistory + 100 {
		job.lines = append(job.lines, fmt.Sprint("line ", i))
	}
	job.dropped = 7
	job.say(e, strings.Repeat("x", consoleMaxLine+50))
	if len(e.console.lines) != consoleHistory {
		t.Fatalf("%d lines", len(e.console.lines))
	}
	if last := e.console.lines[len(e.console.lines)-1]; len([]rune(last)) != consoleMaxLine+1 {
		t.Fatalf("a long line kept %d characters", len([]rune(last)))
	}
	if e.console.view.Text() == "" {
		t.Fatal("the view was not updated")
	}
}

func TestConsoleFollowsTheTailUnlessScrolledAway(t *testing.T) {
	e := consoleEditor(t)
	job := running(e, RunJob, "task: [run] ./bin/x-dev")
	for i := range 100 {
		job.lines = append(job.lines, fmt.Sprint("line ", i))
	}
	e.Tick()
	root := e.console.view.Root()
	bottom := root.ScrollY
	if bottom == 0 {
		t.Fatal("the view stayed at the top")
	}
	if err := e.UI.ScrollTo(root.ID, 0, 40); err != nil {
		t.Fatal(err)
	}
	job.say(e, "another")
	if root.ScrollY != 40 {
		t.Fatalf("reading was interrupted: at %v", root.ScrollY)
	}
	if err := e.UI.ScrollTo(root.ID, 0, root.ContentHeight); err != nil {
		t.Fatal(err)
	}
	job.say(e, "and another")
	if root.ScrollY <= bottom {
		t.Fatalf("stopped following at %v", root.ScrollY)
	}
}

func TestConsoleScrollsOneAxisAtATime(t *testing.T) {
	e := consoleEditor(t)
	job := running(e, RunJob, "task: [run] ./bin/x-dev")
	for i := range 100 {
		job.lines = append(job.lines, fmt.Sprint(i, " ", strings.Repeat("a long line ", 40)))
	}
	e.Tick()
	root := e.console.view.Root()
	limits := func() (float64, float64) {
		return root.ContentWidth - root.Bounds.W, root.ContentHeight - root.Bounds.H
	}
	if x, y := limits(); x <= 0 || y <= 0 {
		t.Fatalf("the output should overflow both ways: %v, %v", x, y)
	}
	if err := e.UI.ScrollTo(root.ID, 50, 200); err != nil {
		t.Fatal(err)
	}
	b := editorBounds(t, e, root.ID)
	x, y := b.X+40, b.Y+40
	send := func(phase fluidui.ScrollPhase, dx, dy float64) {
		e.UI.HandleScroll(fluidui.ScrollInput{X: x, Y: y, DeltaX: dx, DeltaY: dy, Phase: phase, Precise: true})
	}
	send(fluidui.ScrollBegin, 0, 0)
	send(fluidui.ScrollUpdate, 12, -40)
	send(fluidui.ScrollUpdate, 30, -20)
	if root.ScrollX != 50 || root.ScrollY != 140 {
		t.Fatalf("a mostly upward gesture went to (%v, %v) from (50, 200)", root.ScrollX, root.ScrollY)
	}
	send(fluidui.ScrollEnd, 0, 0)
	send(fluidui.ScrollBegin, 0, 0)
	send(fluidui.ScrollUpdate, 40, 12)
	if root.ScrollX != 90 || root.ScrollY != 140 {
		t.Fatalf("a mostly sideways gesture went to (%v, %v) from (50, 140)", root.ScrollX, root.ScrollY)
	}
}

func TestClearAndCopy(t *testing.T) {
	e := consoleEditor(t)
	if !e.widgets["editor:console-copy"].Disabled {
		t.Fatal("nothing to copy yet")
	}
	clipboard := &recordingClipboard{}
	e.UI.Clipboard = clipboard
	job := running(e, RunJob, "task: [run] ./bin/x-dev", "hello")
	editorClick(t, e, "editor:console-copy")
	if !strings.HasSuffix(clipboard.text, "hello") {
		t.Fatalf("copied %q", clipboard.text)
	}
	e.UI.Clipboard = nil
	editorClick(t, e, "editor:console-copy")
	if !strings.Contains(e.Status, fluidui.ErrClipboardUnavailable.Error()) {
		t.Fatalf("status %q", e.Status)
	}
	editorClick(t, e, "editor:console-clear")
	if len(e.console.lines) != 0 || strings.TrimSpace(e.console.view.Text()) != "" {
		t.Fatalf("%d lines left", len(e.console.lines))
	}
	if !e.JobRunning() {
		t.Fatal("Clear stopped the job")
	}
	job.say(e, "after")
	if strings.TrimSpace(e.console.view.Text()) != "after" {
		t.Fatalf("view %q", e.console.view.Text())
	}
}

func TestHiddenConsoleComesBackForAJob(t *testing.T) {
	e := consoleEditor(t)
	if err := e.Workspace.SetVisible(consolePanel, false); err != nil {
		t.Fatal(err)
	}
	running(e, BuildJob)
	if !panelVisible(e, consolePanel) {
		t.Fatal("a job started with the Console closed")
	}
}

func TestNextTickStaysFrequentWhileAJobRuns(t *testing.T) {
	e := consoleEditor(t)
	if e.NextTick() >= 0 {
		t.Fatal("an idle editor must wait for input")
	}
	e.FollowFiles = true
	e.Tick()
	job := running(e, RunJob)
	e.console.headline = "Running"
	e.Tick()
	e.progress = topProgress{} // past the line's moment for the application starting
	if wait := e.NextTick(); wait <= 0 || wait > consolePoll {
		t.Fatalf("waits %v", wait)
	}
	e.FollowFiles = false
	if wait := e.NextTick(); wait != consolePoll {
		t.Fatalf("waits %v", wait)
	}
	job.end(e, nil)
	// What is left is at most the wait for a toast's time to run out, once.
	if wait := e.NextTick(); wait >= 0 && wait != e.noticeWait() {
		t.Fatalf("still polling after the job ended: %v", wait)
	}
}

func TestConsoleProblemNamesTheFile(t *testing.T) {
	e := consoleEditor(t)
	e.ConsoleProblem("views/notes.go:7:3: expected ')', found '{'")
	e.Tick()
	if e.console.banner.kind != compileBanner || editorInfo(e, "editor:console-banner").Hidden {
		t.Fatalf("banner %+v", e.console.banner)
	}
	if !strings.Contains(e.Status, "problem") {
		t.Fatalf("status %q", e.Status)
	}
}

func TestProjectDirectoryWalksUp(t *testing.T) {
	e := consoleEditor(t)
	directory, err := ProjectDirectory(e.Path)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Dir(filepath.Dir(e.Path)); directory != want {
		t.Fatalf("got %q, want %q", directory, want)
	}
}

func TestJobOutputWakesTheFrame(t *testing.T) {
	e := consoleEditor(t)
	job := running(e, RunJob)
	e.console.headline = "Running"
	e.Tick()
	e.progress = topProgress{} // past the line's moment for the application starting
	e.pill = stagePill{}       // and the highlight's journey to its stage
	if e.Tick() {
		t.Fatal("an idle tick asked for a frame")
	}
	job.lines = []string{"hello"}
	if !e.Tick() {
		t.Fatal("new output did not ask for a frame")
	}
}

// A build also publishes its own receipt, in .wails, and that is not something made.
func TestPackagedCountsOnlyWhatIsInTheFolderItNames(t *testing.T) {
	directory := t.TempDir()
	for _, name := range []string{"bin/x.dmg", ".wails/artifacts/receipt.json", ".wails/artifacts/x"} {
		path := filepath.Join(directory, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(directory, "bin", "x.app"), 0o755); err != nil {
		t.Fatal(err)
	}
	made := madeFiles(directory, []string{"bin/x.app", "bin/x.dmg", ".wails/artifacts/receipt.json", ".wails/artifacts/x"})
	if got := strings.Join(madeNames(made), " "); got != "x.app x.dmg" {
		t.Fatalf("made %s", got)
	}
}

// Run is on every stage, and Design and Code have no Console for its question to be in.
func TestAnOfferIsShownWhereItCanBeAnswered(t *testing.T) {
	for _, from := range []stage{stageDesign, stageCode, stageDeploy} {
		e := consoleEditor(t)
		e.ShowStage(from)
		e.Tick()
		e.ConsoleOffer("wails3 dev is already running this project (process 7)", "Stop it and run", func() {})
		e.Tick()
		if !slices.Contains(stagePanels(e.stage), consolePanel) || !e.Workspace.Showing(consolePanel) {
			t.Fatalf("from %s: in %s, with the Console not showing", from, e.stage)
		}
		action, ok := e.UI.Lookup("editor:console-action")
		if !ok || action.Hidden || action.Text != "Stop it and run" {
			t.Fatalf("from %s: the button is %+v", from, action)
		}
		if !strings.Contains(e.Status, "already running") {
			t.Fatalf("from %s: the status says %q", from, e.Status)
		}
	}
}

func TestPackagingOneFileNamesIt(t *testing.T) {
	e := consoleEditor(t)
	directory, _ := ProjectDirectory(e.Path)
	bin := filepath.Join(directory, "bin")
	if err := os.Mkdir(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	job := running(e, PackageJob, "Packaged in bin")
	if err := os.WriteFile(filepath.Join(bin, "x.exe"), []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	job.end(e, nil)
	if e.console.banner.text != "Packaged x.exe" {
		t.Fatalf("banner %q", e.console.banner.text)
	}
}

func TestConsoleFollowsTheTailAfterBeingHidden(t *testing.T) {
	e := consoleEditor(t)
	job := running(e, RunJob, "task: [run] ./bin/x-dev")
	for i := range 100 {
		job.lines = append(job.lines, fmt.Sprint("line ", i))
	}
	e.Tick()
	root := e.console.view.Root()
	if root.ScrollY == 0 {
		t.Fatal("the view stayed at the top")
	}
	if err := e.Workspace.Activate(timelinePanel); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	for i := range 50 {
		job.lines = append(job.lines, fmt.Sprint("more ", i))
	}
	e.Tick()
	if err := e.Workspace.Activate(consolePanel); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	e.Tick()
	if end := root.ContentHeight - root.Bounds.H; root.ScrollY < end-1 {
		t.Fatalf("the Console is at %v of %v after lines came in while it was away", root.ScrollY, end)
	}
}

func TestConsoleFollowsAPackageToItsEnd(t *testing.T) {
	e := consoleEditor(t)
	e.ShowStage(stageDeploy)
	e.Tick()
	job := running(e, PackageJob, "task: package")
	for round := range 5 {
		for i := range 30 {
			job.lines = append(job.lines, fmt.Sprint("round ", round, " line ", i))
		}
		job.say(e)
	}
	job.end(e, nil)
	e.Tick()
	root := e.console.view.Root()
	if end := root.ContentHeight - root.Bounds.H; root.ScrollY < end-1 {
		t.Fatalf("the Console is at %v of %v when the package ended", root.ScrollY, end)
	}
}

func TestConsoleStaysAtTheEndWhenItsPanelResizes(t *testing.T) {
	e := consoleEditor(t)
	job := running(e, RunJob, "task: [run] ./bin/x-dev")
	for i := range 100 {
		job.lines = append(job.lines, fmt.Sprint("line ", i))
	}
	e.Tick()
	root := e.console.view.Root()
	for _, size := range []fluidui.Rect{{W: 1440, H: 500}, {W: 1440, H: 900}} {
		layoutEditor(t, e, size)
		e.geometryDirty = true
		e.Tick()
		e.Tick()
		if end := root.ContentHeight - root.Bounds.H; root.ScrollY < end-1 {
			t.Fatalf("at %v the Console is at %v of %v", size, root.ScrollY, end)
		}
	}
}

func TestRunIgnoresAClickAimedAtStop(t *testing.T) {
	e := consoleEditor(t)
	started := 0
	e.OnRun = func() { started++ }
	running(e, RunJob).end(e, nil)
	editorClick(t, e, "editor:run-app")
	if started != 0 {
		t.Fatal("a click just after the app exited started it again")
	}
	e.console.ended = time.Now().Add(-2 * runGuard)
	editorClick(t, e, "editor:run-app")
	if started != 1 {
		t.Fatalf("a later click started it %d times", started)
	}
}
