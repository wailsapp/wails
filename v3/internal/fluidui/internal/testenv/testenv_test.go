package testenv

import (
	"bufio"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestMain(m *testing.M) { os.Exit(Main(m)) }

func within(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func TestPlanPointsUserDirectoriesAtTheTemporaryHome(t *testing.T) {
	root := filepath.Join(os.TempDir(), "plan-root")
	real := Dirs{Home: "/home/dev", Config: "/home/dev/.config", Cache: "/home/dev/.cache"}
	goEnv := map[string]string{"GOENV": "/home/dev/.config/go/env", "GOCACHE": "/home/dev/.cache/go-build", "GOMODCACHE": "/home/dev/go/pkg/mod", "GOPATH": "/home/dev/go"}
	set := Plan(root, real, func(string) string { return "" }, goEnv, func(string) bool { return false })
	home := filepath.Join(root, "home")
	for _, key := range []string{"HOME", "USERPROFILE", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME", "XDG_DATA_HOME", "APPDATA", "LOCALAPPDATA", HomeEnv} {
		if !within(set[key], home) {
			t.Errorf("%s = %q, want inside %q", key, set[key], home)
		}
	}
	for key, want := range goEnv {
		if set[key] != want {
			t.Errorf("%s = %q, want the real %q", key, set[key], want)
		}
	}
	if set[realConfigEnv] != real.Config || set[realHomeEnv] != real.Home || set[realCacheEnv] != real.Cache {
		t.Errorf("real directories are not passed on: %v", set)
	}
	if _, ok := set["XAUTHORITY"]; ok {
		t.Errorf("XAUTHORITY set without a real ~/.Xauthority: %q", set["XAUTHORITY"])
	}
	// Generated apps' single-instance sockets stay out of the real runtime
	// folder, on a path short enough for a socket address.
	if dir := set[AppInstanceDirEnv]; !within(dir, root) || len(dir) > len(root)+8 {
		t.Errorf("%s = %q, want a short folder inside %q", AppInstanceDirEnv, dir, root)
	}
}

func TestPlanKeepsTheRealXAuthority(t *testing.T) {
	real := Dirs{Home: "/home/dev"}
	exists := func(path string) bool { return path == filepath.Join("/home/dev", ".Xauthority") }
	set := Plan(t.TempDir(), real, func(string) string { return "" }, nil, exists)
	if set["XAUTHORITY"] != filepath.Join("/home/dev", ".Xauthority") {
		t.Fatalf("XAUTHORITY = %q", set["XAUTHORITY"])
	}
	set = Plan(t.TempDir(), real, func(key string) string {
		if key == "XAUTHORITY" {
			return "/run/user/1/xauth"
		}
		return ""
	}, nil, exists)
	if _, ok := set["XAUTHORITY"]; ok {
		t.Fatal("an XAUTHORITY already set must be left alone")
	}
}

func TestDefaultToolchainEnvFollowsTheGoCommandDefaults(t *testing.T) {
	real := Dirs{Home: "/home/dev", Config: "/home/dev/.config", Cache: "/home/dev/.cache"}
	got := DefaultToolchainEnv(real, func(string) string { return "" })
	want := map[string]string{
		"GOENV":      filepath.Join("/home/dev/.config", "go", "env"),
		"GOCACHE":    filepath.Join("/home/dev/.cache", "go-build"),
		"GOPATH":     filepath.Join("/home/dev", "go"),
		"GOMODCACHE": filepath.Join("/home/dev", "go", "pkg", "mod"),
	}
	for key, value := range want {
		if got[key] != value {
			t.Errorf("%s = %q, want %q", key, got[key], value)
		}
	}
	got = DefaultToolchainEnv(real, func(key string) string {
		if key == "GOPATH" {
			return "/opt/go" + string(filepath.ListSeparator) + "/opt/other"
		}
		return ""
	})
	if got["GOMODCACHE"] != filepath.Join("/opt/go", "pkg", "mod") {
		t.Errorf("GOMODCACHE = %q, want the first GOPATH entry's", got["GOMODCACHE"])
	}
}

func TestThisRunIsIsolated(t *testing.T) {
	home := os.Getenv(HomeEnv)
	if home == "" || !within(home, os.TempDir()) {
		t.Fatalf("%s = %q, want a temporary home", HomeEnv, home)
	}
	config, err := os.UserConfigDir()
	if err != nil || !within(config, home) {
		t.Fatalf("UserConfigDir = %q (%v), want inside %q", config, err, home)
	}
	cache, err := os.UserCacheDir()
	if err != nil || !within(cache, home) {
		t.Fatalf("UserCacheDir = %q (%v), want inside %q", cache, err, home)
	}
	if real := Real(); real.Config != "" && within(real.Config, home) {
		t.Fatalf("Real().Config = %q is the isolated directory", real.Config)
	}
}

// TestChildProcessesShareTheHomeAndTheRealToolchain runs the go command and
// this test binary as children: the go command must still see the real caches,
// and a child test binary must share the isolated home rather than make one.
func TestChildProcessesShareTheHomeAndTheRealToolchain(t *testing.T) {
	if os.Getenv("TESTENV_CHILD") == "1" {
		config, _ := os.UserConfigDir()
		os.Stdout.WriteString(os.Getenv(HomeEnv) + "\n" + config + "\n" + Real().Config + "\n")
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestChildProcessesShareTheHomeAndTheRealToolchain$")
	cmd.Env = append(os.Environ(), "TESTENV_CHILD=1")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("child: %v", err)
	}
	lines := bufio.NewScanner(bytes.NewReader(out))
	var got []string
	for lines.Scan() {
		got = append(got, lines.Text())
	}
	if len(got) < 3 || got[0] != os.Getenv(HomeEnv) || !within(got[1], os.Getenv(HomeEnv)) || got[2] != Real().Config {
		t.Fatalf("child saw home, config, real config = %q; want %q, inside it, %q", got, os.Getenv(HomeEnv), Real().Config)
	}

	goCmd, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go command")
	}
	out, err = exec.Command(goCmd, "env", "GOCACHE", "GOMODCACHE").Output()
	if err != nil {
		t.Fatalf("go env: %v", err)
	}
	// One value a line: a path can hold spaces.
	fields := strings.Split(strings.TrimRight(string(out), "\r\n"), "\n")
	if len(fields) != 2 {
		t.Fatalf("go env printed %q", out)
	}
	for _, path := range fields {
		if path = strings.TrimSpace(path); within(path, os.Getenv(HomeEnv)) {
			t.Errorf("the go command uses %q inside the temporary home; builds would start cold", path)
		}
	}
}

func TestPrivateDBusPointsTheBridgeAtIt(t *testing.T) {
	address := PrivateDBus(t, true)
	if !strings.HasPrefix(address, "unix:") || os.Getenv("AT_SPI_BUS_ADDRESS") != address {
		t.Fatalf("address %q, AT_SPI_BUS_ADDRESS %q", address, os.Getenv("AT_SPI_BUS_ADDRESS"))
	}
}

// A Constructor setting left in the caller's shell is cleared; the switches
// that choose gated tests, and other programs' variables, are kept.
func TestConstructorEnvToClearKeepsTestSwitches(t *testing.T) {
	environ := []string{
		"CONSTRUCTOR_NO_USER_STATE=1",
		"CONSTRUCTOR_WINDOW_MODE=os",
		"CONSTRUCTOR_GENERATED_BUILD=1",
		"CONSTRUCTOR_DARWIN_CROSSCHECK=1",
		"CONSTRUCTOR_KEEP_FRAMES=1",
		"CONSTRUCTOR_CLICK=button_1",
		"HOME=/home/someone",
		"NOT_CONSTRUCTOR_X=1",
	}
	got := ConstructorEnvToClear(environ)
	want := []string{"CONSTRUCTOR_CLICK", "CONSTRUCTOR_NO_USER_STATE", "CONSTRUCTOR_WINDOW_MODE"}
	if !slices.Equal(got, want) {
		t.Fatalf("cleared %v, want %v", got, want)
	}
}
