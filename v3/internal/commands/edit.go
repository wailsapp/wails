package commands

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/debug"
	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/hangguard"
	"github.com/wailsapp/wails/v3/internal/templates"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

const (
	viewsDirectory  = "views"
	defaultConfig   = "build/config.yml"
	constructorMain = "github.com/wailsapp/wails/v3/internal/fluidui/cmd/constructor"
	viewToolMain    = "github.com/wailsapp/wails/v3/internal/fluidui/cmd/viewtool"
)

// EditOptions selects the view that wails3 edit opens.
type EditOptions struct {
	View string `name:"view" description:"View file to open. Defaults to the first in the views directory"`
}

// EditCheckOptions selects how wails3 edit check reports.
type EditCheckOptions struct {
	JSON bool `name:"json" description:"Print problems as JSON"`
}

// EditListOptions exists so that wails3 edit list --json reads like its neighbours.
type EditListOptions struct {
	JSON bool `name:"json" description:"Print as JSON, which is the only format"`
}

// EditShotOptions selects what wails3 edit shot draws.
type EditShotOptions struct {
	View   string `name:"view" description:"View file to draw. Defaults to the first in the views directory"`
	Out    string `name:"out" description:"PNG file to write" default:"view.png"`
	Dark   bool   `name:"dark" description:"Draw in dark mode. Without it, a view that follows the system draws light"`
	Width  int    `name:"width" description:"Window width. Defaults to the view's"`
	Height int    `name:"height" description:"Window height. Raise it to see what is below the fold"`
}

// EditEjectOptions names the view to write as Go.
type EditEjectOptions struct {
	View string `name:"view" description:"View file to eject. Defaults to the first in the views directory"`
}

// EditSyncOptions has no settings: wails3 edit sync works from the project root.
type EditSyncOptions struct{}

// EditToolkitOptions has no settings: the toolkit is the one wails3 was built from.
type EditToolkitOptions struct{}

func requireFluidUI() error {
	if !features.FluidUIEnabled() {
		return fmt.Errorf("wails3 edit is part of FluidUI, an experiment that is off: set %s=1 to turn it on", features.FluidUIEnv)
	}
	return nil
}

// Edit opens a project's view in Constructor. The editor runs as its own process
// through the project's go.mod, so its replace lines select the toolkit checkout
// and the application never links the editor. Generated files are refreshed
// before opening, so the editor sees current names, and again after it closes.
// Go code that does not parse is no reason to keep a person out: the editor opens
// and names the problem. wails3 edit sync is the strict form, for scripts.
func Edit(options *EditOptions) error {
	if err := requireFluidUI(); err != nil {
		return err
	}
	return editView(options.View, nil)
}

// editView is Edit for the working directory, which wails3 constructor also uses.
// What follows the view reaches Constructor unchanged.
func editView(name string, forward []string) error {
	view, err := selectView(name)
	if err != nil {
		return err
	}
	if err := requireToolkit(); err != nil {
		return err
	}
	fmt.Println("Opening Constructor. The first time, it has to compile, which takes a minute.")
	problem := syncViews() // which can add a database to go.mod
	modules, err := toolModuleFlags(".")
	if err != nil {
		return err
	}
	arguments := slices.Concat(modules, constructorArguments(view, problem), forward)
	if err := runConstructor("", nil, arguments...); err != nil {
		return err
	}
	if err := syncViews(); err != nil {
		fmt.Fprintln(os.Stderr, "Views not synced:", err)
	}
	return nil
}

// constructorArguments passes on this wails3, so that what Constructor runs is
// what started it, and what is wrong with the project's Go code.
func constructorArguments(view string, problem error) []string {
	args := []string{constructorMain, "-project", view}
	if self, err := os.Executable(); err == nil {
		args = append(args, "-wails3", self)
	}
	if problem != nil {
		fmt.Fprintln(os.Stderr, problem)
		args = append(args, "-problem", problem.Error())
	}
	return args
}

// EditSync regenerates views_gen.go and the manifest without opening a window. A
// project written in Go has neither, and its Taskfile still runs this.
func EditSync(_ *EditSyncOptions) error {
	if err := requireFluidUI(); err != nil {
		return err
	}
	if writtenInGo() {
		return nil
	}
	return syncViews()
}

// writtenInGo reports a native project with no views folder.
func writtenInGo() bool {
	_, err := os.Stat(viewsDirectory)
	return err != nil && nativeProject(defaultConfig)
}

// EditToolkit points a moved project at the toolkit this wails3 was built from.
func EditToolkit(_ *EditToolkitOptions) error {
	if err := requireFluidUI(); err != nil {
		return err
	}
	if !writtenInGo() {
		if err := requireProject(); err != nil {
			return err
		}
	}
	return pointAtToolkit(templates.CheckNativeToolkit)
}

func pointAtToolkit(prepare func(string) error) error {
	checkout, err := checkToolkit(debug.LocalModulePath, prepare)
	if err != nil {
		return err
	}
	added, err := viewgen.PointAtToolkit(".", checkout)
	if err != nil {
		return err
	}
	if added {
		tidy := exec.Command("go", "mod", "tidy")
		if output, err := tidy.CombinedOutput(); err != nil {
			return fmt.Errorf("go.mod now requires the toolkit, but go mod tidy failed: %w\n%s", err, output)
		}
	}
	fmt.Println("go.mod now builds against " + checkout)
	return nil
}

// requireToolkit explains what go would otherwise report about one replace line.
func requireToolkit() error {
	folder, err := os.Getwd()
	if err != nil {
		return err
	}
	if found := viewgen.Locate(folder); found.Moved != "" {
		return errors.New(found.Note)
	}
	return nil
}

// requireProject explains the mistake of running a command from the wrong folder.
func requireProject() error {
	if writtenInGo() {
		return errors.New("this project is written in Go and has no views. To add one, run wails3 edit new view home")
	}
	if _, err := os.Stat(viewsDirectory); err != nil {
		return fmt.Errorf("no ./%s folder; run this from the project directory, or run wails3 constructor to create a project", viewsDirectory)
	}
	return nil
}

func syncViews() error {
	if err := requireProject(); err != nil {
		return err
	}
	written, err := viewgen.Sync(viewsDirectory)
	if err != nil {
		return err
	}
	for _, name := range written {
		fmt.Printf("Updated %s\n", filepath.Join(viewsDirectory, name))
	}
	return bringInDatabase(".")
}

func selectView(name string) (string, error) {
	if name != "" {
		if filepath.Dir(name) == "." {
			name = filepath.Join(viewsDirectory, name)
		}
		if _, err := os.Stat(name); err != nil {
			return "", err
		}
		return filepath.Abs(name)
	}
	view, err := viewgen.FirstView(".")
	if err != nil {
		if problem := requireProject(); problem != nil {
			return "", problem
		}
		return "", fmt.Errorf("no view files in ./%s; run wails3 edit from the project directory, or run wails3 constructor to create a project", viewsDirectory)
	}
	return filepath.Abs(view)
}

// viewToolLimit, when set, is how long a toolkit command may run before it is asked
// for its goroutines and stopped. Tests set it, so a hung shot fails in minutes.
var viewToolLimit time.Duration

// viewTool runs a toolkit command in the project, so that its replace lines
// choose the toolkit. Generated files are refreshed first, so it sees current names.
func viewTool(args ...string) error {
	// What these print is read by tools, so nothing may follow it.
	DisableFooter = true
	if err := requireFluidUI(); err != nil {
		return err
	}
	if err := syncViewsQuietly(); err != nil {
		return err
	}
	if err := requireToolkit(); err != nil {
		return err
	}
	modules, err := toolModuleFlags(".")
	if err != nil {
		return err
	}
	backend, environment := toolBackend(".")
	cmd := exec.Command("go", slices.Concat([]string{"run"}, modules, backend, []string{viewToolMain}, args)...)
	cmd.Env = slices.Concat(os.Environ(), toolTarget(runtime.GOOS), environment)
	cmd.Stdin, cmd.Stdout = os.Stdin, os.Stdout
	var output bytes.Buffer
	cmd.Stderr = &output
	if viewToolLimit > 0 {
		err = hangguard.Run(cmd, viewToolLimit)
	} else {
		err = cmd.Run()
	}
	for _, line := range strings.Split(output.String(), "\n") {
		if !toolNoise(line) {
			fmt.Fprintln(os.Stderr, line)
		}
	}
	if errors.Is(err, hangguard.ErrDeadline) {
		return err
	}
	if err != nil {
		// The tool has already said what is wrong, so only the status remains.
		return &applicationExitError{err: errors.New("wails3 edit found problems"), code: 1}
	}
	return nil
}

// toolNoise is what go and the platform print around a toolkit command, which says
// nothing about the project: harmless deployment-target warnings on macOS, and the
// modules a first run fetches.
func toolNoise(line string) bool {
	return line == "" || strings.HasPrefix(line, "# ") || strings.HasPrefix(line, "go: downloading ") || strings.HasPrefix(line, "exit status") ||
		strings.Contains(line, "ld: warning") || strings.Contains(line, "Gtk-WARNING")
}

func syncViewsQuietly() error {
	if err := requireProject(); err != nil {
		return err
	}
	if _, err := viewgen.Sync(viewsDirectory); err != nil {
		return err
	}
	return bringInDatabase(".")
}

// EditCheck validates the views, components and themes.
func EditCheck(options *EditCheckOptions) error {
	args := []string{"-check", "-dir", viewsDirectory}
	if options.JSON {
		args = append(args, "-json")
	}
	return viewTool(args...)
}

// EditList prints what views can use.
func EditList(_ *EditListOptions) error {
	return viewTool("-list", "-dir", viewsDirectory)
}

// EditShot draws a view to a PNG file.
// EditEject writes a view as Go Element code in views/<name>_view.go, for a person
// who wants to leave JSON. It goes one way: nothing reads the Go back, so it refuses
// to write over a file that is already there. The view file stays until its owner
// deletes it, because it may be the only copy of what did not carry over.
func EditEject(options *EditEjectOptions) error {
	view, err := selectView(options.View)
	if err != nil {
		return err
	}
	base := strings.TrimSuffix(filepath.Base(view), ".view.json")
	target := filepath.Join(viewsDirectory, base+"_view.go")
	if _, err := os.Stat(target); err == nil {
		return fmt.Errorf("%s already exists, and ejected code is yours: move it first", target)
	}
	if err := syncViewsQuietly(); err != nil {
		return err
	}
	if err := requireToolkit(); err != nil {
		return err
	}
	modules, err := toolModuleFlags(".")
	if err != nil {
		return err
	}
	backend, environment := toolBackend(".")
	cmd := exec.Command("go", slices.Concat([]string{"run"}, modules, backend, []string{viewToolMain, "-eject", filepath.Base(view), "-dir", viewsDirectory})...)
	cmd.Env = slices.Concat(os.Environ(), toolTarget(runtime.GOOS), environment)
	var code, notes bytes.Buffer
	cmd.Stdout, cmd.Stderr = &code, &notes
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%w: %s", err, notes.String())
	}
	for _, line := range strings.Split(notes.String(), "\n") {
		if line != "" && !strings.HasPrefix(line, "# ") && !strings.Contains(line, "ld: warning") {
			fmt.Fprintln(os.Stderr, line)
		}
	}
	if err := os.WriteFile(target, code.Bytes(), 0o644); err != nil {
		return err
	}
	fmt.Printf("wrote %s\nIt is yours now. Show it with window.Content in app.Window.NewFluidUIWindow, and delete %s when you have.\n", target, view)
	return nil
}

func EditShot(options *EditShotOptions) error {
	view, err := selectView(options.View)
	if err != nil {
		return err
	}
	out, err := filepath.Abs(cmp.Or(options.Out, "view.png"))
	if err != nil {
		return err
	}
	args := []string{"-shot", filepath.Base(view), "-out", out, "-dir", viewsDirectory}
	if options.Dark {
		args = append(args, "-dark")
	}
	if options.Width > 0 {
		args = append(args, "-width", strconv.Itoa(options.Width))
	}
	if options.Height > 0 {
		args = append(args, "-height", strconv.Itoa(options.Height))
	}
	if err := viewTool(args...); err != nil {
		return err
	}
	fmt.Println(out)
	return nil
}
