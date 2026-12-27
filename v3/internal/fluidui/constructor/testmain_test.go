package constructor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// realConfigDir is the user's own folder, kept so a test can prove it is unused.
var realConfigDir string

// TestMain keeps every editor in this package away from the user's Start screen.
func TestMain(m *testing.M) {
	realConfigDir, _ = os.UserConfigDir()
	verifyDocumentEncoding = true // document_encoding.go; benchmarks turn it off
	base, err := os.MkdirTemp("", "constructor-config-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	userConfigDir = func() (string, error) { return base, nil }
	// And away from the defaults file, which the Deploy panel reads.
	os.Setenv("XDG_CONFIG_HOME", base)
	code := m.Run()
	os.RemoveAll(base)
	os.Exit(code)
}

func TestStateEnvTakesThePlaceOfTheUsersFolder(t *testing.T) {
	state := t.TempDir()
	t.Setenv(StateEnv, state)
	if got, want := defaultRecentProjectsFile(), filepath.Join(state, "recent-projects.json"); got != want {
		t.Fatalf("recent list = %q, want %q", got, want)
	}
	if got, want := DefaultPanelLayoutFile(), filepath.Join(state, "panels.json"); got != want {
		t.Fatalf("panels = %q, want %q", got, want)
	}
}

func TestTheUsersListTakesNothingFromTheTemporaryFolder(t *testing.T) {
	e := editorFixture(t)
	e.RecentProjectsFile = userRecentProjectsFile()
	e.RecentProjects = nil
	throwaway, err := os.MkdirTemp("", "notes")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(throwaway)
	if err := e.rememberProject(throwaway); err != nil || len(e.RecentProjects) != 0 {
		t.Fatalf("recents = %v, err = %v", e.RecentProjects, err)
	}
	// A list of its own is a test's, or an application's, and takes anything.
	e.RecentProjectsFile = filepath.Join(t.TempDir(), "recent.json")
	if err := e.rememberProject(throwaway); err != nil || len(e.RecentProjects) != 1 {
		t.Fatalf("recents = %v, err = %v", e.RecentProjects, err)
	}
}

func TestEditorsInTestsNeverUseTheUsersConfig(t *testing.T) {
	doc, err := NewDocument(viewdoc.NewProject())
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{e.RecentProjectsFile, DefaultPanelLayoutFile()} {
		if path == "" || realConfigDir != "" && strings.HasPrefix(path, realConfigDir+string(filepath.Separator)) {
			t.Fatalf("tests would write %q", path)
		}
	}
}

// skipSlow leaves out a test that takes a second or more, under go test -short. The
// full run, without -short, is still what a change must pass.
func skipSlow(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("slow: runs without -short")
	}
}
