package commands

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/flags"
)

// A Constructor project imported into a new views project gives views that wails3
// edit check passes and Go that builds, as the project's own views do.
func TestAnImportedConstructorProjectChecksAndBuilds(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles the toolkit")
	}
	cleanGit(t)
	source, err := filepath.Abs(filepath.Join("..", "fluidui", "constructor", "importer", "testdata", "projects", "settings-hub.json"))
	if err != nil {
		t.Fatal(err)
	}
	initNative(t, t.TempDir(), func(options *flags.Init) {
		options.TemplateName, options.SkipGoModTidy, options.NoGit = "fluid-views", false, true
	})
	if err := EditImportConstructor(source, &EditImportConstructorOptions{}); err != nil {
		t.Fatal(err)
	}
	for _, view := range []string{"main", "settings", "about"} {
		if _, err := os.Stat(filepath.Join(viewsDirectory, view+".view.json")); err != nil {
			t.Fatal(err)
		}
	}
	if err := EditCheck(&EditCheckOptions{}); err != nil {
		t.Fatalf("imported views do not validate: %v", err)
	}
	if err := EditImportConstructor(source, &EditImportConstructorOptions{}); err == nil {
		t.Fatal("a second import wrote over the first")
	}
	command := exec.Command("go", "build", "./...")
	command.Env = childBuildEnv()
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, output)
	}
}

func TestImportingAConstructorProjectNeedsAViewsProject(t *testing.T) {
	t.Setenv(features.FluidUIEnv, "1")
	// Chdir after TempDir, so the folder is left before it is removed: Windows will not
	// remove a process's working folder.
	t.Chdir(t.TempDir())
	err := EditImportConstructor("anywhere", &EditImportConstructorOptions{})
	if err == nil || !strings.Contains(err.Error(), "no ./views folder") {
		t.Fatalf("err = %v", err)
	}
}
