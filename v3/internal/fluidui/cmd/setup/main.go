// Command setup is the native window of wails3 setup: the setup wizard drawn with
// the FluidUI toolkit, with the web wizard's backend running in this process.
// wails3 setup compiles and runs it from the toolkit's checkout, and falls back to
// the browser wizard when it cannot.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/internal/fluidui/setupui"
	"github.com/wailsapp/wails/v3/internal/setupwizard"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	step := flag.String("step", "", "open on this step, as if the steps before it were done; for pictures and tests")
	fixture := flag.Bool("fixture", false, "use made-up answers instead of this machine's, and change nothing; for pictures and tests")
	scenario := flag.String("scenario", "", "with -fixture, what the made-up machine has: missing, docker, pulling, built, nodocker, stopped, failed or keys")
	signing := flag.String("signing", "", "with -step signing, open this platform's signing, and optionally its form: linux, windows:identity or darwin:notarize; for pictures")
	flag.Parse()

	var backend setupui.Backend
	var wizard *setupwizard.Wizard
	if *fixture {
		backend = setupui.NewFixture(*scenario)
	} else {
		wizard = setupwizard.NewNative()
		backend = wizard
	}
	family, err := setupui.Theme()
	if err != nil {
		return err
	}

	app := application.New(application.Options{
		Name: "Wails Setup",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	var view *window.View
	wiz, err := setupui.New(backend, setupui.Platform{
		OpenURL: app.Browser.OpenURL,
		CopyText: func(text string) error {
			if !app.Clipboard.SetText(text) {
				return errors.New("the clipboard is not available")
			}
			return nil
		},
		Shown: func() {
			if path := os.Getenv(setupwizard.NativeShownEnv); path != "" {
				_ = os.WriteFile(path, nil, 0o600)
			}
		},
		// The sidebar's button runs on the UI thread, where the view's theme is set.
		SetDark: func(dark bool) {
			if view == nil {
				return
			}
			if dark {
				view.Theme = family.Dark
			} else {
				view.Theme = family.Light
			}
		},
	})
	if err != nil {
		return err
	}
	if *step != "" {
		if err := wiz.Open(*step); err != nil {
			return err
		}
	}
	if *signing != "" {
		platform, view, _ := strings.Cut(*signing, ":")
		if err := wiz.OpenSigning(platform, view); err != nil {
			return err
		}
	}

	// Closing the window ends the wizard as closing the web wizard's tab does:
	// setup that was not finished is closed, and a Docker download still running
	// is waited for. On macOS app.Run does not return, so this is a shutdown hook.
	var once sync.Once
	app.OnShutdown(func() {
		once.Do(func() {
			if wizard == nil {
				return
			}
			if !wiz.Leave() && wizard.Close() {
				fmt.Println("Docker image build will continue in the background")
			}
			if err := wizard.Wait(); errors.Is(err, setupwizard.ErrClosed) {
				fmt.Println("\nSetup wizard closed.")
			} else {
				fmt.Println("\nSetup completed successfully!")
			}
		})
	})

	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Wails Setup Wizard", Width: 1080, Height: 720, MinWidth: 864, MinHeight: 576,
		Content: window.Content(wiz.Content, window.Theme(family), window.WithView(func(v *window.View) { view = v })),
	})
	return app.Run()
}
