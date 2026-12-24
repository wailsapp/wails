//go:build (windows && !server) || darwin || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server) || (android && cgo)

package wailsui

import (
	"cmp"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// softwareChoice is what the dialog offers, in the words the Console's banner uses.
const softwareChoice = "Use software rendering"

// productName is the project's product name, set by wails3 when it builds a release.
var productName string

// devicePolicy decides what a window's device has to be. The environment is a
// choice for this launch and selects a software driver. One remembered from the
// dialog only accepts a software device if that is what the machine gives, and so
// does a picture for a developer, which works with no GPU: one wails3 shot asks for,
// or one a tool such as wails3 edit shot draws in its own window. Without one of
// these, hardware is required, so a machine with a GPU never gets here differently.
func devicePolicy(app *application.App) (*gpudevice.Policy, error) {
	_, shot := uihost.RequestedShot()
	switch {
	case gpudevice.SoftwareRequested():
		return gpudevice.Configure(true)
	case shot, uihost.SoftwareDeviceAccepted(), softwareRemembered(app):
		return gpudevice.ConfigureAccepting()
	}
	return gpudevice.Configure(false)
}

// offerSoftware is the way forward for someone with no terminal: the application
// starts again allowing a software device, and goes on doing so. It returns if the
// person says no, or if starting again fails.
func offerSoftware(app *application.App, refused *gpudevice.SoftwareRefused) {
	name := cmp.Or(productName, app.Config().Name)
	answer := make(chan bool, 2)
	// A question, as an error dialog on Linux paints its default button as dangerous.
	dialog := app.Dialog.Question().SetTitle(name + " could not start").SetMessage(softwareOffer(name, refused))
	use := dialog.AddButton(softwareChoice).OnClick(func() { answer <- true })
	quit := dialog.AddButton("Quit").OnClick(func() { answer <- false })
	dialog.SetDefaultButton(use).SetCancelButton(quit)
	heard, stop := untilSignal()
	defer stop()
	go dialog.Show() // on macOS it returns when it is answered
	select {
	case yes := <-answer:
		if !yes {
			return
		}
	case <-heard:
		return
	case <-time.After(failureReadTime):
		return
	}
	if err := rememberSoftware(app); err != nil {
		log.Printf("FluidUI: the choice of software rendering was not kept: %v", err)
	}
	if err := relaunch(append(os.Environ(), gpudevice.SoftwareEnv+"=1")); err != nil {
		log.Printf("FluidUI: could not start again: %v", err)
	}
}

func softwareOffer(name string, refused *gpudevice.SoftwareRefused) string {
	return fmt.Sprintf("%s needs a graphics card, and this computer offers only %q. Software rendering draws on the processor instead: it is slower, but it works.", name, refused.Device)
}

// softwareFile is where the choice is kept, per application in the user's config
// folder. Removing it asks the question again.
func softwareFile(app *application.App) (string, error) {
	folder, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	name := app.Config().Name
	if name == "" {
		executable, err := os.Executable()
		if err != nil {
			return "", err
		}
		name = filepath.Base(executable)
	}
	return filepath.Join(folder, "Wails", "software-rendering", safeFileName(name)), nil
}

// safeFileName keeps an application's name from going anywhere but into the folder.
func safeFileName(name string) string {
	safe := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`/\:*?"<>|`, r) || r < ' ' {
			return '-'
		}
		return r
	}, name)
	return cmp.Or(strings.Trim(safe, ". "), "application")
}

func softwareRemembered(app *application.App) bool {
	path, err := softwareFile(app)
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}

func rememberSoftware(app *application.App) error {
	path, err := softwareFile(app)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte("Chosen when this computer offered no GPU. It is used only when that is still so. Remove this file to be asked again.\n"), 0o644)
}
