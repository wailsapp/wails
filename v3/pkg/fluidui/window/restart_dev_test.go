//go:build !production

package window

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/devrun"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestAFirstRunOpensAsAnyApplicationDoes(t *testing.T) {
	t.Setenv(devrun.StayBehindEnv, "")
	t.Setenv(devrun.WindowStateEnv, filepath.Join(t.TempDir(), "places.json"))
	options := application.WebviewWindowOptions{Title: "Home", Width: 700, Height: 500}
	keepsPlace(&options)
	if options.ShowInactive || options.InitialPosition != application.WindowCentered || options.Width != 700 {
		t.Fatalf("options %+v", options)
	}
}

func TestAFirstRunFromConstructorStaysBehindIt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "places.json")
	t.Setenv(devrun.WindowStateEnv, path)
	t.Setenv(devrun.StayBehindEnv, "1")
	options := application.WebviewWindowOptions{Title: "Home", Width: 700, Height: 500}
	keepsPlace(&options)
	if !options.ShowInactive {
		t.Fatal("the first run took the focus from Constructor")
	}
	if readPlaces(path)["Home"].Focused {
		t.Fatal("a rebuild would take the focus the first run left alone")
	}
}

func TestARestartGoesBackWhereItWas(t *testing.T) {
	path := filepath.Join(t.TempDir(), "places.json")
	t.Setenv(devrun.WindowStateEnv, path)
	writePlace(path, "Home", place{X: 40, Y: 60, Width: 720, Height: 520, AskedWidth: 700, AskedHeight: 500})
	options := application.WebviewWindowOptions{Title: "Home", Width: 700, Height: 500}
	keepsPlace(&options)
	if options.X != 40 || options.Y != 60 || options.Width != 720 || options.Height != 520 || options.InitialPosition != application.WindowXY {
		t.Fatalf("options %+v", options)
	}
	if !options.ShowInactive {
		t.Fatal("a window that did not have focus took it")
	}
	writePlace(path, "Home", place{X: 40, Y: 60, Width: 720, Height: 520, Focused: true})
	options = application.WebviewWindowOptions{Title: "Home"}
	keepsPlace(&options)
	if options.ShowInactive {
		t.Fatal("a window that had focus gave it up")
	}
}

func TestAResizedWindowKeepsThePersonsSize(t *testing.T) {
	path := filepath.Join(t.TempDir(), "places.json")
	t.Setenv(devrun.WindowStateEnv, path)
	writePlace(path, "Home", place{X: 40, Y: 60, Width: 900, Height: 800, AskedWidth: 700, AskedHeight: 500})
	options := application.WebviewWindowOptions{Title: "Home", Width: 700, Height: 500}
	keepsPlace(&options)
	if options.Width != 900 || options.Height != 800 {
		t.Fatalf("options %+v", options)
	}
}

func TestASizeTheApplicationChangedReachesTheWindow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "places.json")
	t.Setenv(devrun.WindowStateEnv, path)
	writePlace(path, "Home", place{X: 40, Y: 60, Width: 560, Height: 360, AskedWidth: 560, AskedHeight: 360})
	options := application.WebviewWindowOptions{Title: "Home", Width: 560, Height: 440}
	keepsPlace(&options)
	if options.Width != 560 || options.Height != 440 {
		t.Fatalf("the saved size won: %+v", options)
	}
	if options.X != 40 || options.Y != 60 {
		t.Fatalf("the window lost its place: %+v", options)
	}
}

func TestEachWindowKeepsItsOwnPlace(t *testing.T) {
	path := filepath.Join(t.TempDir(), "places.json")
	t.Setenv(devrun.WindowStateEnv, path)
	writePlace(path, "Home", place{X: 1, Width: 10, Height: 10})
	writePlace(path, "Settings", place{X: 2, Width: 10, Height: 10})
	other := application.WebviewWindowOptions{Title: "About", Width: 300}
	keepsPlace(&other)
	settings := application.WebviewWindowOptions{Title: "Settings"}
	keepsPlace(&settings)
	if other.X != 0 || other.Width != 300 || settings.X != 2 {
		t.Fatalf("about %+v, settings %+v", other, settings)
	}
}

func TestAnythingElseLeavesTheWindowAlone(t *testing.T) {
	t.Setenv(devrun.WindowStateEnv, "")
	options := application.WebviewWindowOptions{Title: "Home", Width: 700}
	keepsPlace(&options)(nil)
	if options.Width != 700 || options.ShowInactive {
		t.Fatalf("options %+v", options)
	}
	path := filepath.Join(t.TempDir(), "places.json")
	if err := os.WriteFile(path, []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(devrun.WindowStateEnv, path)
	keepsPlace(&options)
	if options.ShowInactive {
		t.Fatalf("a damaged file changed the window: %+v", options)
	}
}

func TestARememberedSizeOutranksTheContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "places.json")
	t.Setenv(devrun.WindowStateEnv, path)
	options := application.WebviewWindowOptions{Title: "Home"}
	if remembersSize(&options) {
		t.Fatal("a first run has nothing to remember")
	}
	writePlace(path, "Home", place{X: 40, Y: 60, Width: 720, Height: 520})
	if !remembersSize(&options) {
		t.Fatal("the size the person gave it should stand")
	}
	options.Width = 300
	if remembersSize(&options) {
		t.Fatal("a size the application changed is meant to be seen")
	}
}

// A window can close before its place is read. What follows is still a later run: it
// stays behind if it was told to, and does not move to a place nobody noted.
func TestARunTooShortToNoteItsPlaceStillCounts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "windows.json")
	t.Setenv(devrun.WindowStateEnv, path)
	first := application.WebviewWindowOptions{Title: "Notes", Width: 400, Height: 300}
	keepsPlace(&first)
	if first.ShowInactive {
		t.Fatal("a first run opened behind")
	}

	// What wails3 dev does before the next run, for a run started from Constructor.
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the first run left no record: %v", err)
	}
	var places map[string]map[string]any
	if err := json.Unmarshal(data, &places); err != nil {
		t.Fatal(err)
	}
	places["Notes"]["focused"] = false
	if data, err = json.Marshal(places); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	later := application.WebviewWindowOptions{Title: "Notes", Width: 400, Height: 300}
	keepsPlace(&later)
	if !later.ShowInactive {
		t.Fatal("a later run took focus")
	}
	if later.InitialPosition == application.WindowXY {
		t.Fatal("a later run moved to a place that was never noted")
	}
}
