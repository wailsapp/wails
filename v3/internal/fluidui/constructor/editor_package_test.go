package constructor

import (
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

func writePicture(t *testing.T, name string, width, height int) string {
	t.Helper()
	picture := image.NewRGBA(image.Rect(0, 0, width, height))
	for i := range picture.Pix {
		picture.Pix[i] = 0xff
	}
	path := filepath.Join(t.TempDir(), name)
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if strings.HasSuffix(name, ".jpg") {
		err = jpeg.Encode(file, picture, nil)
	} else {
		err = png.Encode(file, picture)
	}
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func packageProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"build/darwin", "build/appicon.icon/Assets"} {
		if err := os.MkdirAll(filepath.Join(dir, filepath.FromSlash(name)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for name, text := range map[string]string{
		"build/config.yml":                                "version: '3'\n\ninfo:\n  version: \"1\" # the version\n\ndev_mode:\n  debounce: 1000\n",
		"build/darwin/Assets.car":                         "logo",
		"build/appicon.icon/Assets/wails_icon_vector.svg": "<svg/>",
		"Taskfile.yml":                                    "sh: wails3 tool package-formats\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestAnIconReplacesTheStockMacIcon(t *testing.T) {
	dir := packageProject(t)
	if _, err := setProjectIcon(dir, writePicture(t, "mine.png", 1024, 1024)); err != nil {
		t.Fatal(err)
	}
	picture, err := os.Open(filepath.Join(dir, "build", "appicon.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer picture.Close()
	config, err := png.DecodeConfig(picture)
	if err != nil || config.Width != 1024 {
		t.Fatalf("appicon.png: %+v, %v", config, err)
	}
	for _, name := range []string{"appicon.icon", "darwin/Assets.car"} {
		if _, err := os.Stat(filepath.Join(dir, "build", filepath.FromSlash(name))); !os.IsNotExist(err) {
			t.Errorf("%s stayed: %v", name, err)
		}
	}
}

func TestAnIconLeavesSomeonesOwnIconComposerFile(t *testing.T) {
	dir := packageProject(t)
	assets := filepath.Join(dir, "build", "appicon.icon", "Assets")
	if err := os.Rename(filepath.Join(assets, "wails_icon_vector.svg"), filepath.Join(assets, "mine.svg")); err != nil {
		t.Fatal(err)
	}
	if !ownMacIcon(dir) {
		t.Fatal("their icon reads as the Wails logo")
	}
	if _, err := setProjectIcon(dir, writePicture(t, "mine.png", 1024, 1024)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(assets, "mine.svg")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "build", "darwin", "Assets.car")); err != nil {
		t.Fatal(err)
	}
}

func TestAnIconHasToBeSquareAndAnythingElseStaysPut(t *testing.T) {
	dir := packageProject(t)
	_, err := setProjectIcon(dir, writePicture(t, "wide.png", 400, 200))
	if err == nil || !strings.Contains(err.Error(), "400 × 200") {
		t.Fatalf("got %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "build", "appicon.icon")); err != nil {
		t.Fatal("a refused picture changed the project")
	}
}

func TestSmallIconsAndJPEGsAreTakenWithAWord(t *testing.T) {
	dir := packageProject(t)
	note, err := setProjectIcon(dir, writePicture(t, "small.jpg", 128, 128))
	if err != nil || !strings.Contains(note, "soft") {
		t.Fatalf("%q, %v", note, err)
	}
	picture, err := os.Open(filepath.Join(dir, "build", "appicon.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer picture.Close()
	if _, err := png.Decode(picture); err != nil {
		t.Fatalf("a JPEG was stored as it came: %v", err)
	}
}

func TestChoosingFormatsKeepsTheRestOfTheFile(t *testing.T) {
	dir := packageProject(t)
	path := filepath.Join(dir, "build", "config.yml")
	if got, err := chosenFormats(path); err != nil || !slices.Equal(got, allPackageFormats) {
		t.Fatalf("a project without a section: %v, %v", got, err)
	}
	if err := setFormat(path, "dmg", false); err != nil {
		t.Fatal(err)
	}
	if err := setFormat(path, "rpm", false); err != nil {
		t.Fatal(err)
	}
	if err := setFormat(path, "dmg", true); err != nil {
		t.Fatal(err)
	}
	got, err := chosenFormats(path)
	if err != nil || !slices.Equal(got, []string{"dmg", "nsis", "deb", "archlinux", "appimage"}) {
		t.Fatalf("%v, %v", got, err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, "  version: \"1\" # the version\n") || !strings.Contains(text, "dev_mode:\n  debounce: 1000\n") || strings.Count(text, "package:") != 1 {
		t.Fatalf("the file became:\n%s", text)
	}
}

func TestAnOldTaskfileCannotChoose(t *testing.T) {
	dir := packageProject(t)
	if !taskfileChoosesFormats(dir) {
		t.Fatal("the current Taskfile cannot choose")
	}
	if err := os.WriteFile(filepath.Join(dir, "Taskfile.yml"), []byte("tasks:\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if taskfileChoosesFormats(dir) {
		t.Fatal("an old Taskfile can choose")
	}
}

func TestDeployFormShowsWhatPackageMakes(t *testing.T) {
	dir := packageProject(t)
	if err := os.WriteFile(filepath.Join(dir, "build", "appicon.png"), mustRead(t, writePicture(t, "icon.png", 256, 256)), 0o644); err != nil {
		t.Fatal(err)
	}
	e := (&Editor{Host: Host{OnChooseImage: func(func(string)) {}}}).bind()
	seen := map[string]*fluidui.Widget{}
	for _, def := range append(e.iconWidgets("form", dir), e.packageWidgets("form", dir, filepath.Join(dir, "build", "config.yml"), "darwin")...) {
		seen[def.ID] = def
	}
	if seen["settings:icon:preview"] == nil || seen["settings:icon:preview"].Image == nil || seen["settings:icon"] == nil {
		t.Fatalf("no icon in %d widgets", len(seen))
	}
	flag := seen["settings:format:dmg"]
	if flag == nil || flag.Kind != fluidui.SwitchKind || !flag.Checked || flag.Disabled {
		t.Fatalf("the disk image: %+v", flag)
	}
	if seen["settings:format:app:row"] == nil || seen["settings:always"] == nil {
		t.Fatal("what is always made is not shown")
	}
	if again := e.preview(filepath.Join(dir, "build", "appicon.png"), iconPreview, iconPreview); again != seen["settings:icon:preview"].Image {
		t.Fatal("the preview was decoded again")
	}
}

func TestAProjectWithoutAPictureStillShowsWhereItGoes(t *testing.T) {
	dir := packageProject(t)
	e := (&Editor{Host: Host{OnChooseImage: func(func(string)) {}}}).bind()
	seen := map[string]*fluidui.Widget{}
	for _, def := range e.iconWidgets("form", dir) {
		seen[def.ID] = def
	}
	if seen["settings:icon:empty"] == nil || seen["settings:icon:preview"] != nil || seen["settings:icon"].Text != "Choose…" {
		t.Fatalf("%v", seen["settings:icon"])
	}
}

func TestEachPlatformListsWhatItMakes(t *testing.T) {
	for system, want := range map[string][]string{"darwin": {"dmg"}, "windows": {"nsis"}, "linux": {"deb", "rpm", "archlinux", "appimage"}} {
		dir := packageProject(t)
		e := (&Editor{}).bind()
		seen := map[string]*fluidui.Widget{}
		for _, def := range e.packageWidgets("form", dir, filepath.Join(dir, "build", "config.yml"), system) {
			seen[def.ID] = def
		}
		for _, format := range want {
			if seen["settings:format:"+format] == nil {
				t.Fatalf("%s has no %s", system, format)
			}
		}
	}
}

func TestAnOldTaskfileShowsEverythingAsMade(t *testing.T) {
	dir := packageProject(t)
	if err := os.WriteFile(filepath.Join(dir, "Taskfile.yml"), []byte("tasks:\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(dir, "build", "config.yml")
	if err := os.WriteFile(config, []byte("package:\n  formats: \"deb\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e := (&Editor{}).bind()
	seen := map[string]*fluidui.Widget{}
	for _, def := range e.packageWidgets("form", dir, config, "darwin") {
		seen[def.ID] = def
	}
	flag := seen["settings:format:dmg"]
	if flag == nil || !flag.Checked || !flag.Disabled {
		t.Fatalf("%+v", flag)
	}
	if note := seen["settings:format-note"]; note == nil || !strings.Contains(note.Text, "Taskfile") {
		t.Fatalf("note %+v", note)
	}
}

func TestSharingSaysWhatToDoInTheProjectsOwnTerms(t *testing.T) {
	if short, full := sharingNote("darwin", false, false, false); short == "" || !strings.Contains(full, "wails3 task darwin:sign:notarize") {
		t.Fatalf("%q, %q", short, full)
	}
	if _, full := sharingNote("darwin", true, false, false); strings.Contains(full, "wails3 task") || !strings.Contains(full, "turn on Sign") {
		t.Fatalf("a Wake project has no tasks: %q", full)
	}
	if short, _ := sharingNote("linux", false, false, false); short != "" {
		t.Fatalf("linux says %q", short)
	}
}

func TestAPictureThatCannotBeUsedSaysSoInTheForm(t *testing.T) {
	dir := packageProject(t)
	e := (&Editor{Host: Host{OnChooseImage: func(done func(string)) { done(writePicture(t, "wide.png", 300, 100)) }}}).bind()
	e.choosePicture(dir, setProjectIcon)
	if !strings.Contains(e.packageProblem, "square") || !e.deployDirty {
		t.Fatalf("problem %q", e.packageProblem)
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func pipelineProject(t *testing.T, e *Editor, formats string) {
	t.Helper()
	dir := packageProject(t)
	if err := os.WriteFile(filepath.Join(dir, "build", "config.yml"), []byte("info:\n  version: \"1\"\npackage:\n  formats: \""+formats+"\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "views"), 0o755); err != nil {
		t.Fatal(err)
	}
	e.Path = filepath.Join(dir, "views", "main.view.json")
}

func stepStates(e *Editor) map[string]stepState {
	states := map[string]stepState{}
	for _, step := range e.pipeline.steps {
		states[step.id] = step.state
	}
	return states
}

func TestThePipelinePlansTheChosenFormats(t *testing.T) {
	has := func(steps []pipelineStep, id string) bool {
		return slices.ContainsFunc(steps, func(s pipelineStep) bool { return s.id == id })
	}
	if steps := packageSteps("darwin", []string{"dmg"}); !has(steps, "dmg") || !has(steps, "sign") {
		t.Fatalf("macOS: %+v", steps)
	}
	if steps := packageSteps("darwin", nil); has(steps, "dmg") || !has(steps, "app") {
		t.Fatalf("macOS without a disk image: %+v", steps)
	}
	if steps := packageSteps("windows", []string{"dmg"}); has(steps, "installer") || !has(steps, "compile") {
		t.Fatalf("Windows without an installer: %+v", steps)
	}
	if steps := packageSteps("linux", []string{"rpm", "appimage"}); !has(steps, "rpm") || !has(steps, "appimage") || has(steps, "deb") {
		t.Fatalf("Linux: %+v", steps)
	}
	if steps := buildSteps("darwin"); has(steps, "app") || !has(steps, "compile") || !has(steps, "code") {
		t.Fatalf("Build: %+v", steps)
	}
}

func TestThePipelineFollowsACommand(t *testing.T) {
	e := consoleEditor(t)
	pipelineProject(t, e, "dmg deb rpm archlinux appimage nsis")
	job := running(e, PackageJob, "task: [darwin:common:go:mod:tidy] go mod tidy")
	if got := stepStates(e)["code"]; got != stepRunning {
		t.Fatalf("code is %v", got)
	}
	e.console.receive("task: [darwin:build:native] go build -o bin/x")
	e.console.receive("task: [windows:build:native] go build -o bin/x.exe")
	e.console.receive("task: [linux:build:native] go build -o bin/x")
	states := stepStates(e)
	if states["code"] != stepDone || states["compile"] != stepRunning || states["settings"] != stepWaiting {
		t.Fatalf("after compile began: %v", states)
	}
	job.end(e, nil)
	states = stepStates(e)
	if states["compile"] != stepDone || states["settings"] != stepCurrent {
		t.Fatalf("after it ended: %v", states)
	}
}

func TestThePipelineShowsWhatFailed(t *testing.T) {
	e := consoleEditor(t)
	pipelineProject(t, e, "dmg deb nsis")
	job := running(e, PackageJob, "task: [linux:build:native] go build", "task: [darwin:build:native] go build", "task: [windows:build:native] go build")
	job.end(e, errors.New("exit status 1"))
	states := stepStates(e)
	if states["compile"] != stepFailed || states["code"] != stepWaiting {
		t.Fatalf("%v", states)
	}
	if got := stepNote(e.pipeline.stepByID("compile"), time.Now()); got != "Failed" {
		t.Fatalf("note %q", got)
	}
}

func TestThePipelineFollowsTheFormatsUntilACommandRuns(t *testing.T) {
	e := consoleEditor(t)
	pipelineProject(t, e, "dmg deb nsis")
	e.stage = stageDeploy
	e.pipeline.tick(time.Now())
	before := len(e.pipeline.steps)
	if before == 0 {
		t.Fatal("no plan")
	}
	if err := setFormat(filepath.Join(filepath.Dir(filepath.Dir(e.Path)), "build", "config.yml"), "dmg", false); err != nil {
		t.Fatal(err)
	}
	if err := setFormat(filepath.Join(filepath.Dir(filepath.Dir(e.Path)), "build", "config.yml"), "deb", false); err != nil {
		t.Fatal(err)
	}
	if err := setFormat(filepath.Join(filepath.Dir(filepath.Dir(e.Path)), "build", "config.yml"), "nsis", false); err != nil {
		t.Fatal(err)
	}
	if !e.pipeline.tick(time.Now()) || len(e.pipeline.steps) >= before {
		t.Fatalf("still %d steps", len(e.pipeline.steps))
	}
}

func TestAMadeFileIsRevealedFromItsStep(t *testing.T) {
	e := consoleEditor(t)
	pipelineProject(t, e, "dmg deb nsis")
	running(e, PackageJob).end(e, nil)
	file := filepath.Join(t.TempDir(), "x.dmg")
	if err := os.WriteFile(file, make([]byte, 3<<20), 0o644); err != nil {
		t.Fatal(err)
	}
	e.pipeline.steps = []pipelineStep{{id: "dmg", label: "Disk image", makes: ".dmg", state: stepDone}}
	e.pipeline.made([]madeFile{{name: "x.dmg", path: file}})
	revealed := ""
	e.OnReveal = func(path string) { revealed = path }
	e.pipelineClick(flow.Node{ID: "dmg"})
	if revealed != file || !strings.Contains(stepNote(&e.pipeline.steps[0], time.Now()), "3.0 MB") {
		t.Fatalf("revealed %q, note %q", revealed, stepNote(&e.pipeline.steps[0], time.Now()))
	}
}

func TestAFinishedBuildStaysToBeRead(t *testing.T) {
	e := consoleEditor(t)
	pipelineProject(t, e, "dmg deb nsis")
	e.stage = stageDeploy
	e.pipeline.tick(time.Now())
	job := running(e, BuildJob, "task: [linux:build:native] go build", "task: [darwin:build:native] go build", "task: [windows:build:native] go build", "task: [build:binary] go build")
	job.end(e, errors.New("exit status 1"))
	e.pipeline.tick(time.Now())
	if e.pipeline.stepByID("app") != nil || stepStates(e)["compile"] != stepFailed {
		t.Fatalf("after a failed Build: %v", stepStates(e))
	}
	if err := setFormat(filepath.Join(filepath.Dir(filepath.Dir(e.Path)), "build", "config.yml"), "dmg", false); err != nil {
		t.Fatal(err)
	}
	e.pipeline.tick(time.Now())
	if stepStates(e)["compile"] != stepWaiting || (runtime.GOOS == "darwin" && e.pipeline.stepByID("app") == nil) {
		t.Fatalf("a changed format kept the old run: %v", stepStates(e))
	}
}

func TestStepsOnlyMoveForward(t *testing.T) {
	e := consoleEditor(t)
	pipelineProject(t, e, "deb appimage")
	e.pipeline.steps = packageSteps("linux", []string{"deb", "appimage"})
	e.pipeline.running = true
	// Settings: up to date, then the .desktop file that is also part of it, the way a
	// package with an unchanged config.yml goes.
	e.pipeline.follow(`task: Task "common:update:build-assets" is up to date`)
	e.pipeline.follow("task: [linux:generate:dotdesktop] wails3 generate .desktop")
	settings := e.pipeline.stepByID("settings")
	if settings.state != stepRunning || settings.started.IsZero() {
		t.Fatalf("settings: %+v", settings)
	}
	e.pipeline.follow("task: [linux:build:native] go build")
	e.pipeline.follow("task: [package:linux:appimage:try] wails3 task linux:create:appimage")
	e.pipeline.follow("task: [linux:common:go:mod:tidy] go mod tidy")
	e.pipeline.follow("task: [linux:build:native] go build")
	if got := stepStates(e); got["compile"] != stepDone || got["code"] != stepWaiting || got["appimage"] != stepRunning {
		t.Fatalf("after the AppImage built again: %v", got)
	}
}

func TestStartingACommandClearsARefusedPicture(t *testing.T) {
	e := consoleEditor(t)
	pipelineProject(t, e, "dmg")
	e.packageProblem = "An app icon has to be square"
	running(e, PackageJob).end(e, nil)
	if e.packageProblem != "" {
		t.Fatalf("still says %q", e.packageProblem)
	}
}
