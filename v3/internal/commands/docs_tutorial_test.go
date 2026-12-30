package commands

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/debug"
	"github.com/wailsapp/wails/v3/internal/flags"
)

// The notes tutorial on the docs site is followed one listing at a time, so each one
// has to build, in order, in the project wails3 init makes.
func TestNotesTutorialBuildsAtEveryStep(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles the toolkit")
	}
	if _, err := os.Stat(filepath.Join("..", "fluidui", "gpu")); err != nil {
		t.Skip("the renderer is not prepared in this checkout: " + err.Error())
	}
	page, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "mpress", "content", "tutorials", "05-notes-fluidui.md"))
	if err != nil {
		t.Fatal(err)
	}
	blocks := map[string]string{}
	for _, match := range readmeBlock.FindAllStringSubmatch(docText(page), -1) {
		blocks[match[1]] = match[2]
	}
	cleanGit(t)
	sum, err := os.ReadFile(filepath.Join(debug.LocalModulePath, "v3", "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	project := initNative(t, t.TempDir(), func(options *flags.Init) {
		options.TemplateName, options.NoGit = "fluid-starter", true
	})
	if err := os.WriteFile(filepath.Join(project, "go.sum"), sum, 0o644); err != nil {
		t.Fatal(err)
	}
	build := func(name, source string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(project, "main.go"), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("go", "build", "-o", filepath.Join(t.TempDir(), "notes"), ".")
		cmd.Dir = project
		cmd.Env = childGoEnv()
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", name, err, visibleBuildOutput(string(output)))
		}
	}
	for _, name := range []string{"list", "form", "actions", "data"} {
		if blocks[name] == "" {
			t.Fatalf("the tutorial has no block tagged %q", name)
		}
		build(name, blocks[name])
	}
	before, _, found := strings.Cut(blocks["data"], "func main() {")
	if !found || blocks["theme"] == "" {
		t.Fatal("the last step replaces main, so the listing before it needs one")
	}
	build("theme", strings.Replace(before, "pkg/fluidui\"\n", "pkg/fluidui\"\n\t\"github.com/wailsapp/wails/v3/pkg/fluidui/skins\"\n", 1)+blocks["theme"])
	if blocks["windows"] == "" {
		t.Fatal("the tutorial has no block tagged \"windows\"")
	}
	build("windows", blocks["windows"])
	// The phone step replaces the notes function of the last listing.
	start, end := strings.Index(blocks["windows"], "func notes("), strings.Index(blocks["windows"], "func stats(")
	if blocks["phone"] == "" || start < 0 || end < start {
		t.Fatal("the phone step replaces notes, which the listing before it needs, before stats")
	}
	build("phone", blocks["windows"][:start]+blocks["phone"]+"\n\n"+blocks["windows"][end:])
}
