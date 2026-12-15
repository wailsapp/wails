package debug

import (
	"os"
	"path/filepath"
	"runtime"
)

var LocalModulePath = ""

// ModuleDir is the v3 module this program was compiled from: a checkout's v3 folder,
// or the released module in Go's module cache, which has no checkout around it. It is
// "" when the source is not there, for example in a binary built with -trimpath.
var ModuleDir = ""

func init() {
	if module := RelativePath("..", ".."); fileExists(filepath.Join(module, "go.mod")) {
		ModuleDir = module
	}
	// A local build still has its source tree at the path it was compiled from.
	// A checkout has .git, and a downloaded archive has only v3/go.mod. The module
	// cache has neither, because there this file sits under v3@version.
	for _, marker := range [][]string{{"..", "..", "..", ".git"}, {"..", "..", "..", "v3", "go.mod"}} {
		if _, err := os.Stat(RelativePath(marker[0], marker[1:]...)); err == nil {
			modulePath := RelativePath("..", "..", "..")
			LocalModulePath, _ = filepath.Abs(modulePath)
			return
		}
	}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// RelativePath returns a qualified path created by joining the
// directory of the calling file and the given relative path.
func RelativePath(relativepath string, optionalpaths ...string) string {
	_, thisFile, _, _ := runtime.Caller(1)
	localDir := filepath.Dir(thisFile)

	// If we have optional paths, join them to the relativepath
	if len(optionalpaths) > 0 {
		paths := []string{relativepath}
		paths = append(paths, optionalpaths...)
		relativepath = filepath.Join(paths...)
	}
	result, err := filepath.Abs(filepath.Join(localDir, relativepath))
	if err != nil {
		// I'm allowing this for 1 reason only: It's fatal if the path
		// supplied is wrong as it's only used internally in Wails. If we get
		// that path wrong, we should know about it immediately. The other reason is
		// that it cuts down a ton of unnecassary error handling.
		panic(err)
	}
	return result
}
