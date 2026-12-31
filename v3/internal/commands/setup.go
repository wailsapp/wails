package commands

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"

	"github.com/wailsapp/wails/v3/internal/debug"
	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/setupwizard"
	"github.com/wailsapp/wails/v3/internal/templates"
	"github.com/wailsapp/wails/v3/internal/term"
)

type SetupOptions struct {
	Browser bool `name:"browser" description:"Open the setup wizard in a web browser instead of its own window"`
}

// setupPackage is the native setup wizard, relative to the toolkit's v3 folder.
const setupPackage = "./internal/fluidui/cmd/setup"

// Setup opens the setup wizard: in a window of its own drawn by the FluidUI
// toolkit, or with --browser in a web browser. The window is compiled from the
// toolkit, as Constructor is: the checkout wails3 was built from, or its release. When it cannot be, the browser wizard
// opens instead, so that setup works on a machine that lacks what the window
// needs: that is what setup is for.
func Setup(options *SetupOptions) error {
	DisableFooter = true

	term.Println("")
	term.Warning("The setup wizard is experimental and not fully tested on all platforms.")
	term.Println("If you encounter issues, please report them at:")
	term.Println("  " + term.Hyperlink("https://github.com/wailsapp/wails/issues/4904", "GitHub Issue #4904"))
	term.Println("")

	if !options.Browser {
		err := runNativeSetup(nativeSetupEnvironment{
			checkout: debug.LocalModulePath,
			released: templates.ReleasedToolkit,
			goos:     runtime.GOOS,
			enabled:  features.FluidUIEnabled(),
			look:     exec.LookPath,
			tools:    xcodeTools,
			run:      runSetupProgram,
		})
		if err == nil {
			return nil
		}
		var failed errWindowFailed
		var noToolkit errNoToolkit
		switch {
		case errors.As(err, &failed):
			return failed.error
		case errors.As(err, &noToolkit):
			// Expected for a wails3 installed from a release: say so once, plainly.
			fmt.Println("The setup wizard opens in your browser: " + noToolkit.Error())
		default:
			term.Warningf("The setup wizard could not open its own window, so it opens in your browser instead: %v", err)
			term.Println("")
		}
	}
	return setupwizard.New().Run()
}

// nativeSetupEnvironment is what runNativeSetup depends on, so tests can supply it.
type nativeSetupEnvironment struct {
	checkout string
	released func() (string, error) // the release's module, for a wails3 with no checkout
	goos     string
	enabled  bool
	look     func(string) (string, error)
	tools    func() bool
	run      func(directory string, environment []string, arguments ...string) error
}

// runNativeSetup compiles and runs the native wizard from the toolkit's checkout.
// An error means the window could not be shown, and the browser wizard should be.
func runNativeSetup(env nativeSetupEnvironment) error {
	if !env.enabled {
		return errNoToolkit{fmt.Errorf("its own window needs the FluidUI toolkit, which %s switches off", features.FluidUIEnv)}
	}
	if _, err := env.look("go"); err != nil {
		return errors.New("the window compiles with Go, which is not on your PATH")
	}
	var module string
	if env.checkout != "" {
		if err := templates.CheckToolkit(env.checkout); err != nil {
			return err
		}
		if err := templates.CheckNativeToolkit(env.checkout); err != nil {
			return err
		}
		module = filepath.Join(env.checkout, "v3")
	} else {
		if env.released == nil {
			return errNoToolkit{errors.New("its own window needs the FluidUI toolkit, and there is none to build it from")}
		}
		released, err := env.released()
		if err != nil {
			return errNoToolkit{err}
		}
		module = released
	}
	if err := checkConstructorCompiler(env.goos, env.look, env.tools); err != nil {
		return errors.New("the window needs Apple's Command Line Tools to compile")
	}
	fmt.Println("Opening the setup wizard. The first time, it has to compile, which takes a minute.")
	folder, err := os.MkdirTemp("", "wails-setup-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(folder)
	shown := filepath.Join(folder, "shown")
	err = env.run(module, []string{"GOWORK=off", setupwizard.NativeShownEnv + "=" + shown}, setupPackage)
	if err != nil {
		if _, statErr := os.Stat(shown); statErr == nil {
			return errWindowFailed{err}
		}
	}
	return err
}

// errNoToolkit is a wails3 that has no toolkit to build the window with, such as
// one installed from a release. The browser wizard is the expected one there.
type errNoToolkit struct{ error }

func (e errNoToolkit) Unwrap() error { return e.error }

// errWindowFailed is a native wizard that failed after its window had shown: the
// person has seen the wizard, so it is reported, and the browser does not open.
type errWindowFailed struct{ error }

func (e errWindowFailed) Unwrap() error { return e.error }

// runSetupProgram runs the native wizard as Constructor runs: go run, with the
// toolkit's build settings for this system.
func runSetupProgram(directory string, environment []string, arguments ...string) error {
	if err := compileWithProgress(directory, environment, arguments); err != nil {
		return fmt.Errorf("the native setup wizard: %w", err)
	}
	cmd := exec.Command("go", slices.Concat([]string{"run"}, constructorTags(runtime.GOOS), arguments)...)
	cmd.Dir = directory
	cmd.Env = slices.Concat(os.Environ(), environment, constructorBuild(runtime.GOOS))
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("the native setup wizard: %w", err)
	}
	return nil
}
