package commands

import (
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/hangguard"
)

// importedApps are dogfood and walkthrough projects whose import is taken all the
// way: tables with money, choices, defaults and bounds, Tables bound to their rows,
// Database forms, rules on writes, and projects that seed their samples.
var importedApps = []string{"dogfood18-charity", "dogfood19-cafe", "dogfood9-stock", "dogfood10-gym", "walkthrough-cafe", "dogfood8-invoicing",
	"dogfood18-helpdesk", "dogfood20-hire", "dogfood10-meals"}

// Each imported app passes wails3 edit check, draws its main view with wails3 edit
// shot, and builds against this checkout. It compiles the toolkit for each and draws
// on a GPU, so it runs when FLUIDUI_BUILD_APPS=1: give it a headless display, such
// as a compositor's headless backend, to keep the window off any desktop.
func TestImportedAppsCheckDrawAndBuild(t *testing.T) {
	if os.Getenv("FLUIDUI_BUILD_APPS") != "1" {
		t.Skip("set FLUIDUI_BUILD_APPS=1 to import, check, draw and build the projects")
	}
	// A check or a shot that hangs fails in minutes, with the tool's goroutines.
	viewToolLimit = hangguard.ToolLimit
	t.Cleanup(func() { viewToolLimit = 0 })
	for _, name := range importedApps {
		t.Run(name, func(t *testing.T) {
			cleanGit(t)
			source, err := filepath.Abs(filepath.Join("..", "fluidui", "constructor", "importer", "testdata", "projects", name+".json"))
			if err != nil {
				t.Fatal(err)
			}
			initNative(t, t.TempDir(), func(options *flags.Init) {
				options.TemplateName, options.SkipGoModTidy, options.NoGit = "fluid-views", false, true
			})
			if err := EditImportConstructor(source, &EditImportConstructorOptions{}); err != nil {
				t.Fatal(err)
			}
			objects, _ := filepath.Glob(filepath.Join(viewsDirectory, "data", "*.data.json"))
			generated, _ := filepath.Glob(filepath.Join(viewsDirectory, "*_gen.go"))
			if len(objects) == 0 || len(generated) <= len(objects) {
				t.Fatalf("%d data files and %d generated files: sync did not write each object's struct and views_gen.go", len(objects), len(generated))
			}
			main, err := os.ReadFile(filepath.Join(viewsDirectory, "main.view.json"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(main), `"type": "data-source"`) || !strings.Contains(string(main), `.rows"`) {
				t.Fatal("the main view reads no data-source's rows")
			}
			if err := EditCheck(&EditCheckOptions{}); err != nil {
				t.Fatalf("wails3 edit check: %v", err)
			}
			shot := filepath.Join(t.TempDir(), name+".png")
			if err := EditShot(&EditShotOptions{View: "main.view.json", Out: shot}); err != nil {
				t.Fatalf("wails3 edit shot: %v", err)
			}
			file, err := os.Open(shot)
			if err != nil {
				t.Fatal(err)
			}
			picture, err := png.Decode(file)
			file.Close()
			if err != nil || picture.Bounds().Dx() == 0 {
				t.Fatalf("the shot: %v", err)
			}
			if keep := os.Getenv("FLUIDUI_KEEP_SHOTS"); keep != "" {
				if content, err := os.ReadFile(shot); err == nil {
					_ = os.WriteFile(filepath.Join(keep, name+".png"), content, 0o644)
				}
			}
			command := exec.Command("go", "build", "./...")
			command.Env = childBuildEnv()
			if output, err := command.CombinedOutput(); err != nil {
				t.Fatalf("go build: %v\n%s", err, output)
			}
		})
	}
}
