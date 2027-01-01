package commands

import (
	"os/exec"
	"testing"

	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/templates"
)

// What a person gets from Examples has to work as they get it: made by wails3 init,
// with views that validate, Go that compiles and tests that pass.
func TestEveryExampleBuildsAndItsViewsValidate(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles the toolkit for each example")
	}
	cleanGit(t)
	t.Setenv(features.FluidUIEnv, "1")
	found := 0
	for _, template := range templates.GetDefaultTemplates() {
		if !template.Example {
			continue
		}
		found++
		t.Run(template.Name, func(t *testing.T) {
			directory := t.TempDir()
			initNative(t, directory, func(options *flags.Init) {
				options.TemplateName, options.SkipGoModTidy, options.NoGit = template.Name, false, true
			})
			if err := EditCheck(&EditCheckOptions{}); err != nil {
				t.Fatalf("views do not validate: %v", err)
			}
			for _, step := range [][]string{{"build", "./..."}, {"test", "./..."}} {
				command := exec.Command("go", step...)
				command.Env = childBuildEnv()
				if output, err := command.CombinedOutput(); err != nil {
					t.Fatalf("go %v: %v\n%s", step, err, output)
				}
			}
		})
	}
	if found < 6 {
		t.Fatalf("%d examples", found)
	}
}
