package templates

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/internal/debug"
	"github.com/wailsapp/wails/v3/internal/features"
)

// nativeToolkitDir is the toolkit's engine, relative to the checkout root. It is part
// of the v3 module, so a native project needs no replace for it, and nothing has to be
// prepared before one builds.
const nativeToolkitDir = "v3/internal/fluidui/gpu"

// NativeAvailable reports whether this wails3 can make a native project: the
// toolkit is on, and the checkout it was built from is still there.
func NativeAvailable() bool {
	if !features.FluidUIEnabled() || debug.LocalModulePath == "" {
		return false
	}
	return CheckNativeToolkit(debug.LocalModulePath) == nil
}

// CheckToolkit says what keeps this wails3 from the checkout it was built from, which
// every native project and Constructor need. The failure names one fix.
func CheckToolkit(checkout string) error {
	if checkout == "" {
		return errors.New("this wails3 was not built from a wails-gpu checkout. In your checkout, run: cd v3 && go install ./cmd/wails3")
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
		return fmt.Errorf("%s has no %s, which is part of the repository, so this copy is incomplete. Run git pull there, or clone wails-gpu again and run go install ./cmd/wails3 in its v3 folder", checkout, nativeToolkitDir)
	}
	return nil
}
