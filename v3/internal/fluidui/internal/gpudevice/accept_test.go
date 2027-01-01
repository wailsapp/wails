package gpudevice

import (
	"errors"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
)

func TestAcceptingSoftwareChangesOnlyTheVerdictOnASoftwareDevice(t *testing.T) {
	software := Info{GraphicsLibrary: "OpenGL", API: "OpenGL", Device: "llvmpipe", Software: true}
	hardware := Info{GraphicsLibrary: "OpenGL", API: "OpenGL", Device: "NVIDIA RTX"}

	strict := &Policy{library: gpu.GraphicsLibraryOpenGL}
	var refused *SoftwareRefused
	if err := strict.validate(software, true); !errors.As(err, &refused) {
		t.Fatalf("the default is to refuse, with a refusal that can be recognised: %v", err)
	}
	if err := strict.validate(hardware, true); err != nil {
		t.Fatal(err)
	}

	accepting := &Policy{library: gpu.GraphicsLibraryOpenGL, acceptSoftware: true}
	if err := accepting.validate(software, true); err != nil {
		t.Fatalf("the person chose this: %v", err)
	}
	if err := accepting.validate(hardware, true); err != nil {
		t.Fatalf("a machine that gained a GPU must use it: %v", err)
	}
	if err := accepting.validate(Info{GraphicsLibrary: "OpenGL", API: "OpenGL"}, false); err == nil {
		t.Fatal("accepting software is no reason to accept an unknown device")
	}
}

func TestAcceptingSoftwareSelectsNoSoftwareDriver(t *testing.T) {
	_, environment, err := configuration("linux", false, func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"LIBGL_ALWAYS_SOFTWARE", "GALLIUM_DRIVER", "__GLX_VENDOR_LIBRARY_NAME"} {
		if value, set := environment[key]; set {
			t.Errorf("the choice forced %s=%s, which would pass over a GPU", key, value)
		}
	}
}
