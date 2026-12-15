package commands

import (
	"errors"
	"os"
	"slices"
)

const defaultProjectConfig = "./build/config.yml"

// errGPUNeedsGTK4 is what a native project hears for the gtk3 tag. Left alone, the Go
// toolchain answers with pkg-config's own output when GTK 3 is missing, before any code
// of ours can run, and a project's Taskfile may drop the tag without a word.
var errGPUNeedsGTK4 = errors.New("FluidUI windows need GTK 4, so this project cannot use the gtk3 build tag. Remove it from -tags and from EXTRA_TAGS; wails3 doctor lists the GTK 4 packages for your distribution")

// refuseGTK3 stops a native project that asks for the gtk3 tag. tags is what the command
// was given, config is the project's build/config.yml.
func refuseGTK3(tags, config string) error {
	asked := slices.Contains(splitComma(mergeTags(tags, splitComma(os.Getenv("EXTRA_TAGS"))...)), "gtk3")
	if !asked || !nativeProject(config) {
		return nil
	}
	return errGPUNeedsGTK4
}
