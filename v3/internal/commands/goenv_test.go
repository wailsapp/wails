package commands

import (
	"go/build"
	"os"
	"strings"
)

// childGoEnv is the environment for a go command a test starts in a project of its own:
// out of the workspace, resolving modules as it goes, and, when cgo is off, with the
// purego backend that a build without cgo needs. A GOFLAGS of the test's own would
// otherwise lose a -tags=purego given to the test run.
func childGoEnv() []string {
	flags := []string{"-mod=mod"}
	if !build.Default.CgoEnabled && !strings.Contains(os.Getenv("GOFLAGS"), "purego") {
		flags = append(flags, "-tags=purego")
	}
	return append(os.Environ(), "GOWORK=off", "GOFLAGS="+strings.Join(flags, " "))
}

// childBuildEnv is childGoEnv for a project inside this module's workspace, which keeps
// GOWORK and GOFLAGS as the test run has them.
func childBuildEnv() []string {
	if build.Default.CgoEnabled || strings.Contains(os.Getenv("GOFLAGS"), "purego") {
		return os.Environ()
	}
	return append(os.Environ(), "GOFLAGS="+strings.TrimSpace(os.Getenv("GOFLAGS")+" -tags=purego"))
}
