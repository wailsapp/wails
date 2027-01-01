package templates

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/wailsapp/wails/v3/internal/debug"
	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/version"
)

// nativeToolkitDir is the toolkit's engine, relative to the checkout root. It is part
// of the v3 module, so a native project needs no replace for it, and nothing has to be
// prepared before one builds.
const nativeToolkitDir = "v3/internal/fluidui/gpu"

// NativeAvailable reports whether this wails3 can make a FluidUI project: FluidUI is
// on, and the toolkit is there. A wails3 installed from a release builds its projects
// against that release, which go fetches; one built from a checkout uses the checkout.
func NativeAvailable() bool {
	if !features.FluidUIEnabled() {
		return false
	}
	if debug.LocalModulePath == "" {
		return true
	}
	return CheckNativeToolkit(debug.LocalModulePath) == nil
}

// wailsModule is the module a FluidUI project builds against.
const wailsModule = "github.com/wailsapp/wails/v3"

// ReleasedToolkit is the v3 module of this wails3's release in Go's module cache,
// fetched if need be: what Constructor compiles from when there is no checkout.
func ReleasedToolkit() (string, error) {
	cmd := exec.Command("go", "mod", "download", "-json", wailsModule+"@"+version.String())
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	var module struct{ Dir, Error string }
	if jsonErr := json.Unmarshal(output, &module); jsonErr == nil && module.Error != "" {
		return "", fmt.Errorf("fetch the FluidUI toolkit %s: %s", version.String(), module.Error)
	}
	if err != nil {
		return "", fmt.Errorf("fetch the FluidUI toolkit %s: %w\n%s", version.String(), err, stderr.String())
	}
	if module.Dir == "" {
		return "", fmt.Errorf("fetch the FluidUI toolkit %s: go did not say where it is", version.String())
	}
	return module.Dir, nil
}

// CheckToolkit says what keeps this wails3 from the checkout it was built from, which
// a project pointed at that checkout needs. The failure names one fix.
func CheckToolkit(checkout string) error {
	if checkout == "" {
		return errors.New("this wails3 was installed from a release, so there is no checkout to point at: the project builds against the release in its go.mod")
	}
	if _, err := os.Stat(filepath.Join(checkout, "v3", "go.mod")); err != nil {
		return fmt.Errorf("this wails3 was built from %s, which is not there. Restore that folder, or run go install ./cmd/wails3 from a new checkout's v3 folder", checkout)
	}
	return nil
}

// CheckNativeToolkit says whether the checkout has the toolkit's engine. It is part of
// the repository, so a copy that lacks it is incomplete.
func CheckNativeToolkit(checkout string) error {
	if _, err := os.Stat(filepath.Join(checkout, filepath.FromSlash(nativeToolkitDir), "doc.go")); err != nil {
		return fmt.Errorf("%s has no %s, which is part of the repository, so this copy is incomplete. Run git pull there, or clone Wails again and run go install ./cmd/wails3 in its v3 folder", checkout, nativeToolkitDir)
	}
	return nil
}
