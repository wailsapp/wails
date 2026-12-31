package commands

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/flags"
)

// A Constructor project with tables and Database forms imports into data files and
// forms on their data-sources, which wails3 edit sync gives Go: the views pass wails3
// edit check and the application builds.
func TestAnImportedProjectWithFormsChecksAndBuilds(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles the toolkit")
	}
	cleanGit(t)
	source, err := filepath.Abs(filepath.Join("..", "fluidui", "constructor", "importer", "testdata", "projects", "dogfood19-cafe.json"))
	if err != nil {
		t.Fatal(err)
	}
	initNative(t, t.TempDir(), func(options *flags.Init) {
		options.TemplateName, options.SkipGoModTidy, options.NoGit = "fluid-views", false, true
	})
	if err := EditImportConstructor(source, &EditImportConstructorOptions{}); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"data/menu-item.data.json", "data/booking.data.json", "views_gen.go"} {
		if _, err := os.Stat(filepath.Join(viewsDirectory, file)); err != nil {
			t.Fatal(err)
		}
	}
	main, err := os.ReadFile(filepath.Join(viewsDirectory, "main.view.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(main), `"submit": "menuItems.save"`) {
		t.Fatal("the menu form does not save to its data-source")
	}
	if err := EditCheck(&EditCheckOptions{}); err != nil {
		t.Fatalf("imported views do not validate: %v", err)
	}
	command := exec.Command("go", "build", "./...")
	command.Env = childBuildEnv()
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, output)
	}
}
