//go:build (windows && !server) || (darwin && !ios) || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server && !gpuview)

package wailsui

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
)

func TestARefusalCanBeToldFromOtherFailures(t *testing.T) {
	refused := &gpudevice.SoftwareRefused{API: "OpenGL", Device: "llvmpipe (LLVM 20.1.2, 256 bits)"}
	var found *gpudevice.SoftwareRefused
	if !errors.As(fmt.Errorf("start: %w", refused), &found) || found.Device != refused.Device {
		t.Fatalf("found %+v", found)
	}
	if errors.As(errors.New("the window could not open"), &found) {
		t.Fatal("another failure offered software rendering")
	}
	// Constructor's Console and scripts read this, whoever else offers the choice.
	if !strings.Contains(refused.Error(), gpudevice.SoftwareEnv+"=1") {
		t.Fatalf("the refusal no longer says how: %s", refused)
	}
}

func TestTheOfferSpeaksToAPerson(t *testing.T) {
	offer := softwareOffer("Notes", &gpudevice.SoftwareRefused{API: "OpenGL", Device: "llvmpipe"})
	for _, want := range []string{"Notes", "llvmpipe", "slower"} {
		if !strings.Contains(offer, want) {
			t.Errorf("no %q in %q", want, offer)
		}
	}
	if strings.Contains(offer, gpudevice.SoftwareEnv) {
		t.Fatalf("a dialog is no place for a variable: %s", offer)
	}
}

func TestAnApplicationsNameStaysInTheFolder(t *testing.T) {
	for name, want := range map[string]string{
		"Notes":     "Notes",
		"My Notes":  "My Notes",
		"../../etc": "-..-etc",
		`a\b:c`:     "a-b-c",
		"..":        "application",
		"":          "application",
	} {
		if got := safeFileName(name); got != want {
			t.Errorf("%q gave %q, want %q", name, got, want)
		}
	}
}
