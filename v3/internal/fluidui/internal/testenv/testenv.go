// Package testenv keeps a test binary away from the developer's real user
// directories. Constructor remembers recent projects, saves its workspace
// layout and writes recovery snapshots under os.UserConfigDir, and the toolkit caches
// appearance answers under os.UserCacheDir. A test that opens or saves a
// project would otherwise add temporary paths to the developer's own editor.
//
// Call Main from the package's TestMain:
//
//	func TestMain(m *testing.M) { os.Exit(testenv.Main(m)) }
//
// Main points HOME, the XDG base directories, the Windows profile
// directories and generated apps' single-instance folder at a fresh temporary
// home for the whole run, and removes it
// afterwards. Child processes started by tests inherit the same home. The Go
// toolchain keeps its real build cache, module cache, GOPATH and go env file,
// so builds inside tests stay fast and work offline.
package testenv

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

// HomeEnv names the variable holding the isolated home. A test binary started
// by an isolated test finds it set and shares that home instead of making its
// own.
const HomeEnv = "FLUIDUI_TEST_HOME"

// The real directories are passed to child processes so Real works there too.
const (
	realHomeEnv   = "FLUIDUI_TEST_REAL_HOME"
	realConfigEnv = "FLUIDUI_TEST_REAL_CONFIG_DIR"
	realCacheEnv  = "FLUIDUI_TEST_REAL_CACHE_DIR"
)

// AppInstanceDirEnv is apphost.InstanceDirEnv: generated Constructor apps put
// their single-instance socket and lock under it instead of the real
// $XDG_RUNTIME_DIR, which stays real because display connections need it.
// (testenv cannot import apphost; apphost's tests check the names match.)
const AppInstanceDirEnv = "CONSTRUCTOR_APP_INSTANCE_DIR"

// goVars are the toolchain settings Go would otherwise derive from HOME or the
// XDG directories. They keep their real values.
var goVars = []string{"GOENV", "GOCACHE", "GOMODCACHE", "GOPATH"}

// Dirs are a user's home, configuration and cache directories.
type Dirs struct {
	Home   string
	Config string
	Cache  string
}

var realDirs Dirs

// Real returns the developer's real directories as they were before Isolate
// changed them. Fields are empty when the platform has no such directory or
// the package was not isolated.
func Real() Dirs { return realDirs }

// Main isolates the test binary, runs the tests and removes the temporary
// home. It also clears the caller's Constructor settings (ClearConstructorEnv),
// so a CONSTRUCTOR_* variable left in the developer's shell can't change a
// result. A test of the screen-reader bridge gets a bus of its own from
// PrivateDBus. The process
// collects garbage less often than Go's default (tuneGC). It returns
// the exit code for os.Exit.
func Main(m *testing.M) int {
	tuneGC()
	cleanup, err := Isolate()
	if err != nil {
		fmt.Fprintf(os.Stderr, "testenv: %v\n", err)
		return 2
	}
	code := m.Run()
	cleanup()
	return code
}

// Isolate points the process at a new temporary home and returns a function
// that removes it. When HomeEnv is already set, the process was started by an
// isolated test: it keeps that home and the cleanup does nothing, unless it
// is one of a sharded run's processes (MainSharded), which gets a home of its
// own and keeps the real directories it was given.
func Isolate() (func(), error) {
	nested := os.Getenv(HomeEnv) != ""
	if nested {
		realDirs = Dirs{Home: os.Getenv(realHomeEnv), Config: os.Getenv(realConfigEnv), Cache: os.Getenv(realCacheEnv)}
		if !ownHome {
			return func() {}, nil
		}
	}
	if err := ClearConstructorEnv(); err != nil {
		return nil, err
	}
	if !nested {
		realDirs = currentDirs()
	}
	goEnv := toolchainEnv(realDirs)
	root, err := os.MkdirTemp("", "fluidui-test-home-")
	if err != nil {
		return nil, err
	}
	set := Plan(root, realDirs, os.Getenv, goEnv, fileExists)
	for _, dir := range isolatedDirs(root) {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			os.RemoveAll(root)
			return nil, err
		}
	}
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if err := os.Setenv(key, set[key]); err != nil {
			os.RemoveAll(root)
			return nil, err
		}
	}
	return func() { os.RemoveAll(root) }, nil
}

// TestSwitches are the CONSTRUCTOR_* variables that choose which tests run,
// such as the gated generated-app builds. ClearConstructorEnv keeps them.
var TestSwitches = []string{"CONSTRUCTOR_GENERATED_BUILD", "CONSTRUCTOR_DARWIN_CROSSCHECK", "CONSTRUCTOR_KEEP_FRAMES"}

// ClearConstructorEnv unsets every CONSTRUCTOR_* variable but the
// TestSwitches. The editor and generated apps read their runtime settings
// from such variables (CONSTRUCTOR_NO_USER_STATE, CONSTRUCTOR_PROJECT_FILE,
// CONSTRUCTOR_WINDOW_MODE, CONSTRUCTOR_CLICK and the rest), so one set in the
// shell that runs go test would otherwise change what tests see. A test that
// needs one sets it with t.Setenv. Child processes a test starts are left
// alone: Isolate calls this only in the outermost test binary.
func ClearConstructorEnv() error {
	for _, key := range ConstructorEnvToClear(os.Environ()) {
		if err := os.Unsetenv(key); err != nil {
			return err
		}
	}
	return nil
}

// ConstructorEnvToClear returns the names in environ (KEY=value entries) that
// ClearConstructorEnv unsets.
func ConstructorEnvToClear(environ []string) []string {
	var keys []string
	for _, entry := range environ {
		key, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(key, "CONSTRUCTOR_") && !slices.Contains(TestSwitches, key) {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	return keys
}

// Plan returns the environment for an isolated run with its temporary files
// under root. real holds the directories before isolation, getenv reads the
// current environment, goEnv holds the toolchain's real settings, and exists
// reports whether a file exists.
func Plan(root string, real Dirs, getenv func(string) string, goEnv map[string]string, exists func(string) bool) map[string]string {
	home := filepath.Join(root, "home")
	set := map[string]string{
		HomeEnv:           home,
		realHomeEnv:       real.Home,
		realConfigEnv:     real.Config,
		realCacheEnv:      real.Cache,
		"HOME":            home,
		"USERPROFILE":     home,
		"XDG_CONFIG_HOME": filepath.Join(home, ".config"),
		"XDG_CACHE_HOME":  filepath.Join(home, ".cache"),
		"XDG_STATE_HOME":  filepath.Join(home, ".local", "state"),
		"XDG_DATA_HOME":   filepath.Join(home, ".local", "share"),
		"APPDATA":         filepath.Join(home, "AppData", "Roaming"),
		"LOCALAPPDATA":    filepath.Join(home, "AppData", "Local"),
		// Short, so single-instance socket paths stay under ~100 bytes.
		AppInstanceDirEnv: filepath.Join(root, "run"),
	}
	for _, key := range goVars {
		if value := goEnv[key]; value != "" {
			set[key] = value
		}
	}
	// X11 looks for ~/.Xauthority when XAUTHORITY is unset. Keep the real one
	// so tests that need a display can still reach it.
	if getenv("XAUTHORITY") == "" && real.Home != "" {
		if file := filepath.Join(real.Home, ".Xauthority"); exists(file) {
			set["XAUTHORITY"] = file
		}
	}
	return set
}

func isolatedDirs(root string) []string {
	home := filepath.Join(root, "home")
	return []string{
		filepath.Join(home, ".config"),
		filepath.Join(home, ".cache"),
		filepath.Join(home, ".local", "state"),
		filepath.Join(home, ".local", "share"),
		filepath.Join(home, "AppData", "Roaming"),
		filepath.Join(home, "AppData", "Local"),
		filepath.Join(root, "run"),
	}
}

func currentDirs() Dirs {
	var dirs Dirs
	dirs.Home, _ = os.UserHomeDir()
	dirs.Config, _ = os.UserConfigDir()
	dirs.Cache, _ = os.UserCacheDir()
	return dirs
}

// toolchainEnv asks the go command for its real settings, which include any
// `go env -w` overrides. Without a go command it falls back to Go's documented
// defaults.
func toolchainEnv(real Dirs) map[string]string {
	if goCmd, err := exec.LookPath("go"); err == nil {
		args := append([]string{"env", "-json"}, goVars...)
		if out, err := exec.Command(goCmd, args...).Output(); err == nil {
			var values map[string]string
			if json.Unmarshal(out, &values) == nil {
				return values
			}
		}
	}
	return DefaultToolchainEnv(real, os.Getenv)
}

// DefaultToolchainEnv returns the go command's settings derived from real and
// the environment the way the go command derives them, for when there is no
// go command to ask.
func DefaultToolchainEnv(real Dirs, getenv func(string) string) map[string]string {
	values := map[string]string{}
	for _, key := range goVars {
		values[key] = getenv(key)
	}
	if values["GOENV"] == "" && real.Config != "" {
		values["GOENV"] = filepath.Join(real.Config, "go", "env")
	}
	if values["GOCACHE"] == "" && real.Cache != "" {
		values["GOCACHE"] = filepath.Join(real.Cache, "go-build")
	}
	if values["GOPATH"] == "" && real.Home != "" {
		values["GOPATH"] = filepath.Join(real.Home, "go")
	}
	if values["GOMODCACHE"] == "" && values["GOPATH"] != "" {
		first := filepath.SplitList(values["GOPATH"])[0]
		values["GOMODCACHE"] = filepath.Join(first, "pkg", "mod")
	}
	return values
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
