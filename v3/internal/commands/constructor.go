package commands

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/debug"
	"github.com/wailsapp/wails/v3/internal/templates"
	"github.com/wailsapp/wails/v3/internal/term"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// constructorPackage is relative to the toolkit's v3 folder.
const constructorPackage = "./internal/fluidui/cmd/constructor"

// ConstructorOptions selects what wails3 constructor opens.
type ConstructorOptions struct {
	Start bool `name:"start" description:"Show the Start screen even inside a project. A path is where New Project begins"`
}

// Constructor is the one command that starts the journey: it opens the project
// here, or a Start screen that makes one. With --start, a path is where New
// Project begins. Checks happen in the terminal first, because a window cannot
// report what stops it opening. The path may come before the flag, which the flag
// parser leaves in arguments. What followed -- goes to Constructor itself.
func Constructor(options *ConstructorOptions, arguments, forward []string) error {
	if err := requireFluidUI(); err != nil {
		return err
	}
	start, path := options.Start, ""
	for _, argument := range arguments {
		switch {
		case argument == "--start" || argument == "-start":
			start = true
		case path == "":
			path = argument
		default:
			return errors.New("usage: wails3 constructor [path] [--start]")
		}
	}
	found, view, err := constructorTarget(path, start)
	if err != nil {
		return err
	}
	if found.Root == "" {
		folder, err := newProjectFolder(path)
		if err != nil {
			return err
		}
		return openStartScreen(found, folder, forward)
	}
	if err := checkGo(); err != nil {
		return err
	}
	if err := os.Chdir(found.Root); err != nil {
		return err
	}
	return editView(view, forward)
}

// constructorTarget resolves the behaviour table in the onboarding design. An
// empty Root means the Start screen, which says what the Location says.
func constructorTarget(path string, start bool) (found viewgen.Location, view string, err error) {
	if start {
		return found, "", nil
	}
	folder, err := os.Getwd()
	if err != nil {
		return found, "", err
	}
	if path != "" {
		absolute, err := filepath.Abs(path)
		if err != nil {
			return found, "", err
		}
		info, err := os.Stat(absolute)
		if err != nil {
			return found, "", fmt.Errorf("%s does not exist", path)
		}
		folder = absolute
		if !info.IsDir() {
			if !strings.HasSuffix(absolute, ".view.json") {
				return found, "", fmt.Errorf("%s is not a view file", path)
			}
			folder, view = filepath.Dir(absolute), absolute
		}
	}
	return viewgen.Locate(folder), view, nil
}

// newProjectFolder is where New Project begins on the Start screen: the path given,
// or else here. A module is a poor place for another, one that has moved away from its
// toolkit no less than one that works, so anywhere inside one begins beside it.
func newProjectFolder(path string) (string, error) {
	folder, err := filepath.Abs(cmp.Or(path, "."))
	if err != nil {
		return "", err
	}
	info, err := os.Stat(folder)
	if err != nil {
		return "", fmt.Errorf("%s does not exist", path)
	}
	if !info.IsDir() {
		folder = filepath.Dir(folder)
	}
	for current := folder; ; current = filepath.Dir(current) {
		if _, err := os.Stat(filepath.Join(current, "go.mod")); err == nil {
			return filepath.Dir(current), nil
		}
		if current == filepath.Dir(current) {
			return folder, nil
		}
	}
}

func openStartScreen(found viewgen.Location, folder string, forward []string) error {
	module, err := startToolkitModule()
	if err != nil {
		return err
	}
	wails3, err := os.Executable()
	if err != nil {
		return err
	}
	fmt.Println("Opening Constructor from " + module + ". The first time, it has to compile, which takes a minute.")
	return runConstructor(module, []string{"GOWORK=off"}, startArguments(wails3, folder, found, forward)...)
}

// startToolkitModule is the v3 module Constructor compiles from with no project to go by:
// the checkout this wails3 was built from, or else its release, fetched into Go's
// module cache.
func startToolkitModule() (string, error) {
	if debug.LocalModulePath != "" {
		checkout, err := checkToolkit(debug.LocalModulePath, templates.CheckNativeToolkit)
		if err != nil {
			return "", err
		}
		return filepath.Join(checkout, "v3"), nil
	}
	if err := checkGo(); err != nil {
		return "", err
	}
	fmt.Println("Fetching the FluidUI toolkit")
	return templates.ReleasedToolkit()
}

func startArguments(wails3, folder string, found viewgen.Location, forward []string) []string {
	arguments := []string{constructorPackage, "-start", "-wails3", wails3, "-folder", folder}
	if found.Note != "" {
		arguments = append(arguments, "-note", found.Note)
	}
	if found.Moved != "" {
		arguments = append(arguments, "-moved", found.Moved)
	}
	return append(arguments, forward...)
}

// checkToolkit runs the checks that decide whether a window can open, printing as
// it goes because a first run takes a while: that this wails3's checkout is there,
// that Go is on PATH, and then prepare, which wails3 constructor and wails3 edit
// both give as: the checkout has the toolkit's engine. Each failure names one fix.
func checkToolkit(checkout string, prepare func(string) error) (string, error) {
	fmt.Println("Checking the toolkit")
	if err := templates.CheckToolkit(checkout); err != nil {
		return "", err
	}
	if err := checkGo(); err != nil {
		return "", err
	}
	fmt.Println("Checking the toolkit's engine")
	if err := prepare(checkout); err != nil {
		return "", err
	}
	return checkout, nil
}

func checkGo() error {
	if _, err := exec.LookPath("go"); err != nil {
		return errors.New("Constructor compiles with Go, which is not on your PATH. Install it from https://go.dev/dl and open a new terminal")
	}
	return nil
}

// runConstructor runs the editor as its own process, so the application never
// links it. Its arguments follow go run.
// constructorCgo is how Constructor compiles. It is a Wails application, which needs a C
// compiler on macOS only. On Linux it is built with purego, which opens GTK at run time,
// so it needs no compiler and no development packages, and no WebKitGTK, since it shows
// no webview.
func constructorCgo(goos string) string {
	if goos == "darwin" {
		return "CGO_ENABLED=1"
	}
	return "CGO_ENABLED=0"
}

// constructorTags are the build tags go run is given for Constructor.
func constructorTags(goos string) []string {
	if goos == "linux" {
		return []string{"-tags", "purego"}
	}
	return nil
}

// constructorBuild is how Constructor compiles.
func constructorBuild(goos string) []string {
	return append([]string{constructorCgo(goos)}, toolTarget(goos)...)
}

// toolTarget is the macOS every toolkit command is built for. The C has to target the
// macOS the link does, or the linker warns about every object file, and the first thing
// a person sees is a screen of those. It is also what a new project builds for, and any
// difference here compiles the toolkit's C all over again for each command.
func toolTarget(goos string) []string {
	if goos != "darwin" {
		return nil
	}
	const target = "-mmacosx-version-min=13.0"
	return []string{"CGO_CFLAGS=" + target, "CGO_LDFLAGS=" + target, "MACOSX_DEPLOYMENT_TARGET=13.0"}
}

// xcodeTools reports whether Apple's Command Line Tools are installed. /usr/bin/cc is
// there either way, and only offers to install them.
func xcodeTools() bool { return exec.Command("xcode-select", "-p").Run() == nil }

// checkConstructorCompiler says, in a sentence rather than a compiler's error, what is
// missing for Constructor to compile.
func checkConstructorCompiler(goos string, look func(string) (string, error), tools func() bool) error {
	if goos != "darwin" {
		return nil
	}
	found := false
	for _, compiler := range []string{"cc", "clang", "gcc"} {
		if _, err := look(compiler); err == nil {
			found = true
		}
	}
	if !found || !tools() {
		return errors.New("Constructor needs Apple's Command Line Tools to compile: run xcode-select --install, then try again")
	}
	return nil
}

func runConstructor(directory string, environment []string, arguments ...string) error {
	if err := checkConstructorCompiler(runtime.GOOS, exec.LookPath, xcodeTools); err != nil {
		return err
	}
	if err := compileWithProgress(directory, environment, arguments); err != nil {
		return fmt.Errorf("run Constructor: %w", err)
	}
	cmd := exec.Command("go", slices.Concat([]string{"run"}, constructorTags(runtime.GOOS), arguments)...)
	cmd.Dir = directory
	cmd.Env = slices.Concat(os.Environ(), environment, constructorBuild(runtime.GOOS))
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("run Constructor: %w", err)
	}
	return nil
}

// compileWithProgress compiles what go run is about to run, under a spinner, so that
// the minute a first run takes shows that something is happening. go run then finds
// everything in the build cache. arguments are go run's: build flags, the package,
// then the program's own. Nothing is drawn unless stdout is a terminal.
func compileWithProgress(directory string, environment []string, arguments []string) error {
	end := 0
	for end < len(arguments) && strings.HasPrefix(arguments[end], "-") {
		end++
	}
	if end >= len(arguments) {
		return nil
	}
	build := slices.Concat([]string{"build", "-o", os.DevNull}, constructorTags(runtime.GOOS), arguments[:end+1])
	cmd := exec.Command("go", build...)
	cmd.Dir = directory
	cmd.Env = slices.Concat(os.Environ(), environment, constructorBuild(runtime.GOOS))
	spinner := term.StartSpinner("Compiling, which takes a minute the first time")
	output, err := cmd.CombinedOutput()
	term.StopSpinner(spinner)
	if err != nil {
		os.Stderr.Write(output)
		return err
	}
	return nil
}
