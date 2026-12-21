package commands

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
)

// shotRunTime is how long a built application gets to open its first window.
const shotRunTime = time.Minute

// ShotOptions selects what wails3 shot draws. Without View it runs the project.
type ShotOptions struct {
	View   string `name:"view" description:"View file to draw without running the project. Bound values show their names"`
	Out    string `name:"out" description:"PNG file to write" default:"shot.png"`
	Dark   bool   `name:"dark" description:"Draw in dark mode. Without it, a view that follows the system draws light"`
	Width  int    `name:"width" description:"Window width. Defaults to the window's"`
	Height int    `name:"height" description:"Window height. Raise it to see what is below the fold"`
}

// Shot draws an application's first window to a PNG file with no window on
// screen. The project is built and run with a request in its environment; the
// window host draws it in a window off the screen and ends the process, so what is
// drawn is what the project's Go code builds. Services the application has not
// started yet are not in the picture.
func Shot(options *ShotOptions) error {
	DisableFooter = true
	if err := requireFluidUI(); err != nil {
		return err
	}
	out, err := filepath.Abs(cmp.Or(options.Out, "shot.png"))
	if err != nil {
		return err
	}
	request := uihost.Shot{Path: out, Dark: options.Dark, Width: options.Width, Height: options.Height}
	if options.View != "" {
		for _, entry := range request.Environment() {
			name, value, _ := strings.Cut(entry, "=")
			if err := os.Setenv(name, value); err != nil {
				return err
			}
		}
		return EditShot(&EditShotOptions{View: options.View, Out: out, Dark: options.Dark, Width: options.Width, Height: options.Height})
	}
	if _, err := os.Stat("go.mod"); err != nil {
		return errors.New("no go.mod here; run wails3 shot from the project directory")
	}
	if _, err := os.Stat(viewsDirectory); err == nil {
		if err := syncViewsQuietly(); err != nil {
			return err
		}
	}
	if err := requireToolkit(); err != nil {
		return err
	}
	folder, err := os.MkdirTemp("", "wails-shot-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(folder)
	program := filepath.Join(folder, "app")
	if runtime.GOOS == "windows" {
		program += ".exe"
	}
	backend, environment := toolBackend(".")
	build := exec.Command("go", slices.Concat([]string{"build", "-mod=mod"}, backend, []string{"-o", program, "."})...)
	build.Env = append(os.Environ(), environment...)
	var built bytes.Buffer
	build.Stdout, build.Stderr = &built, &built
	if err := build.Run(); err != nil {
		return fmt.Errorf("the project does not build:\n%s", visibleBuildOutput(built.String()))
	}
	if err := runForShot(program, request, shotRunTime); err != nil {
		return err
	}
	fmt.Println(out)
	return nil
}

// goOnlyBackend is what a go command needs to take the window host that needs no C
// where wails3 build takes it: for a native project on Linux when nobody set
// CGO_ENABLED, and for any Linux or macOS build with cgo turned off.
func goOnlyBackend(goos, cgo string, native bool) (flags, environment []string) {
	if goos == "linux" && native && cgo == "" {
		return []string{"-tags", "purego"}, []string{"CGO_ENABLED=0"}
	}
	if cgo == "0" && (goos == "linux" || goos == "darwin") {
		return []string{"-tags", "purego"}, nil
	}
	return nil, nil
}

// toolBackend is how a toolkit command builds the project in root on this computer:
// as wails3 dev would, with the CGo mode and purego tag Wake's plan resolves, which
// takes in a CGO_ENABLED set in wails.yaml. A project Wake cannot plan, such as one
// with a Taskfile, falls back to goOnlyBackend.
func toolBackend(root string) (flags, environment []string) {
	if mode, pureGo, ok := plannedBackend(root); ok {
		return backendFlags(mode, pureGo)
	}
	return goOnlyBackend(runtime.GOOS, os.Getenv("CGO_ENABLED"), manifest.NativeProject(root))
}

// plannedBackend asks Wake how it would compile the project's main program here.
func plannedBackend(root string) (mode string, pureGo, ok bool) {
	if _, _, err := manifest.Discover(root); err != nil {
		return "", false, false
	}
	_, _, plan, err := resolveManifestPlanWithOperations(manifestRunOptions{Verb: "build", Development: true, TargetOS: runtime.GOOS, TargetArch: runtime.GOARCH}, manifestPlanOperations{
		getwd: func() (string, error) { return filepath.Abs(root) },
		load:  manifest.Load,
		plan: func(config manifest.Config, request pipeline.Request) (pipeline.Plan, error) {
			return pipeline.PlanBuildForCurrentHost(config, request, manifestCredentialNames(config)...)
		},
	})
	if err != nil {
		return "", false, false
	}
	return mainCompile(plan)
}

// mainCompile is the CGo mode and purego tag of a plan's main program: the one built
// from the project's own package, or the only one there is.
func mainCompile(plan pipeline.Plan) (mode string, pureGo, ok bool) {
	var found []pipeline.CompileSpec
	for _, node := range plan.Nodes {
		if spec, isCompile := node.Spec.(pipeline.CompileSpec); isCompile && node.Kind == pipeline.CompileApplication {
			if executablePackage(spec.Package) == "." {
				return spec.CGOEnabled, slices.Contains(spec.Tags, "purego"), true
			}
			found = append(found, spec)
		}
	}
	if len(found) != 1 {
		return "", false, false
	}
	return found[0].CGOEnabled, slices.Contains(found[0].Tags, "purego"), true
}

// backendFlags is what a go command needs for a CGo mode and backend.
func backendFlags(mode string, pureGo bool) (flags, environment []string) {
	if pureGo {
		flags = []string{"-tags", "purego"}
	}
	if mode != "" {
		environment = []string{"CGO_ENABLED=" + mode}
	}
	return flags, environment
}

// runForShot runs a built application until it has drawn its picture.
func runForShot(program string, request uihost.Shot, limit time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, program)
	cmd.Env = append(os.Environ(), request.Environment()...)
	var output bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &output
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("the application opened no window in %s; wails3 shot needs a window from app.Window.NewFluidUIWindow", limit)
		}
		return viewShotFailure(output.String(), err)
	}
	if _, err := os.Stat(request.Path); err != nil {
		return errors.New("the application ended without opening a window; wails3 shot needs a window from app.Window.NewFluidUIWindow")
	}
	return nil
}

// visibleBuildOutput leaves out the linker's deployment-target warnings.
func visibleBuildOutput(output string) string {
	var lines []string
	for _, line := range strings.Split(output, "\n") {
		if line != "" && !strings.HasPrefix(line, "# ") && !strings.Contains(line, "ld: warning") {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}
