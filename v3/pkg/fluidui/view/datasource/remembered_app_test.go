package datasource_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/hangguard"
)

// remembering is an application whose slider remembers its value between launches.
const remembering = "testdata/remember"

func TestTheRememberingAppIsWhatSyncWrites(t *testing.T) {
	isWhatSyncWrites(t, remembering)
}

func TestTheRememberingAppUsesOnlyPublicPackages(t *testing.T) {
	usesOnlyPublicPackages(t, remembering)
}

// TestARememberedValueOutlastsTheBuiltApp builds the remembering slice as its own
// module and runs it twice as wails3 shot does, over one configuration folder: the
// first launch turns the volume up, and the second starts where the first left it.
// It runs when FLUIDUI_BUILD_APPS=1, as TestTheStockAppBuildsAndRuns does; give it a
// headless display.
func TestARememberedValueOutlastsTheBuiltApp(t *testing.T) {
	program, project := buildSlice(t, remembering)
	home := filepath.Join(project, "home")
	if got := runSlice(t, program, home, "REMEMBER_TURN_TO=80"); got != "volume 80" {
		t.Fatalf("the first launch says %q last, want volume 80", got)
	}
	config := map[string]string{"darwin": filepath.Join(home, "Library", "Application Support"), "windows": filepath.Join(home, "AppData")}[runtime.GOOS]
	if config == "" {
		config = filepath.Join(home, ".config")
	}
	raw, err := os.ReadFile(filepath.Join(config, "remember", "remembered.json"))
	if err != nil {
		t.Fatalf("the first launch kept nothing beside its data: %v", err)
	}
	var kept map[string]map[string]any
	if err := json.Unmarshal(raw, &kept); err != nil || kept["remember.view.json"]["volume"] != 80. {
		t.Fatalf("remembered.json holds %s (%v)", raw, err)
	}
	if got := runSlice(t, program, home); got != "volume 80" {
		t.Fatalf("the next launch says %q last, want volume 80, where the first left it", got)
	}
}

// runSlice runs a built slice as wails3 shot does, with its configuration folder in
// home on every platform, and gives the last line it printed.
func runSlice(t *testing.T, program, home string, env ...string) string {
	t.Helper()
	run := exec.Command(program)
	run.Dir = filepath.Dir(program)
	run.Env = append(os.Environ(), "XDG_CONFIG_HOME="+filepath.Join(home, ".config"), "HOME="+home, "AppData="+filepath.Join(home, "AppData"))
	run.Env = append(run.Env, uihost.Shot{Path: filepath.Join(t.TempDir(), "shot.png")}.Environment()...)
	run.Env = append(run.Env, env...)
	output, err := hangguard.Output(run, hangguard.Limit)
	if err != nil {
		t.Fatalf("%s did not run: %v\n%s", filepath.Base(program), err, output)
	}
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	return lines[len(lines)-1]
}
