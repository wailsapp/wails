package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const gpuUIMain = `package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/ui"
	"github.com/wailsapp/wails/v3/pkg/ui/window"
)

// layout keeps a parameter called ui, which is not the package.
func layout(ui *ui.UI) error { return ui.Layout(ui.Viewport) }

func main() {
	name := ui.NewProperty("")
	app := application.New(application.Options{Name: "x"})
	app.Window.NewGPUWindow(application.GPUWindowOptions{
		Content: window.Content(func() ui.Element { return ui.Text("t", "").BindText(name) }),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
`

func TestMigrateFluidUIRewritesAProject(t *testing.T) {
	root := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("main.go", gpuUIMain)
	write("aliased.go", "package main\n\nimport gui \"github.com/wailsapp/wails/v3/pkg/ui\"\n\nvar _ = gui.Text\n")
	write("named.go", "package main\n\nimport ui \"github.com/wailsapp/wails/v3/pkg/ui\"\n\nvar _ = ui.Text\n")
	write("views/views_gen.go", "package views\n\nimport \"github.com/wailsapp/wails/v3/pkg/ui/view\"\n\nvar _ = view.NewBindings\n")
	write("go.mod", "module x\n\nreplace github.com/wailsapp/wails/v3 => ../wails/v3\nreplace github.com/hajimehoshi/ebiten/v2 => ../wails/v3/internal/gpu-ui/native/ebiten\n\nreplace (\n\tgithub.com/go-text/typesetting => ../wails/v3/internal/gpu-ui/native/typesetting\n\tgithub.com/hajimehoshi/ebiten/v2 => \"../wails/v3/internal/fluidui/native/ebiten\"\n)\n")
	write("AGENTS.md", "Use `ui.Text` and `...ui.Element` from `pkg/ui`. Run WAILS_AURORA_MCP=127.0.0.1:8765 wails3 dev, as GPU UI does; see /experimental/gpu-ui/agents/ and gpu-starter.\n")
	write("assets/logo.png", "\x89PNG\x00ui.Text")
	write("Taskfile.yml", "env:\n  GPU_UI_NATIVE_TESTS: 1\n  GPUUI_VERIFY_PARTIAL: 1\n")

	changed, err := migrateFluidUITree(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 7 {
		t.Fatalf("a dry run lists what would change: %v", changed)
	}
	if data, _ := os.ReadFile(filepath.Join(root, "main.go")); string(data) != gpuUIMain {
		t.Fatal("a dry run changed a file")
	}
	if _, err := migrateFluidUITree(root, true); err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	main := read("main.go")
	for _, want := range []string{
		`"github.com/wailsapp/wails/v3/pkg/fluidui"`,
		`"github.com/wailsapp/wails/v3/pkg/fluidui/window"`,
		`func layout(ui *fluidui.UI) error { return ui.Layout(ui.Viewport) }`,
		`name := fluidui.NewProperty("")`,
		`app.Window.NewFluidWindow(application.FluidWindowOptions{`,
		`func() fluidui.Element { return fluidui.Text("t", "").BindText(name) }`,
	} {
		if !strings.Contains(main, want) {
			t.Errorf("missing %s in\n%s", want, main)
		}
	}
	if strings.Contains(main, "ui.") && strings.Contains(main, " ui.Text") {
		t.Errorf("an old qualifier is left:\n%s", main)
	}
	if got := read("aliased.go"); !strings.Contains(got, `gui "github.com/wailsapp/wails/v3/pkg/fluidui"`) || !strings.Contains(got, "gui.Text") {
		t.Errorf("an alias of the writer's own stays:\n%s", got)
	}
	if got := read("named.go"); !strings.Contains(got, "\"github.com/wailsapp/wails/v3/pkg/fluidui\"") || !strings.Contains(got, "fluidui.Text") {
		t.Errorf("an alias that only said ui goes, with the package:\n%s", got)
	}
	if got := read("views/views_gen.go"); !strings.Contains(got, `"github.com/wailsapp/wails/v3/pkg/fluidui/view"`) {
		t.Errorf("%s", got)
	}
	if got := read("go.mod"); got != "module x\n\nreplace github.com/wailsapp/wails/v3 => ../wails/v3\n\n" {
		t.Errorf("go.mod keeps the toolkit, and drops the renderer and text shaper the v3 module now holds:\n%s", got)
	}
	if got := read("AGENTS.md"); got != "Use `fluidui.Text` and `...fluidui.Element` from `pkg/fluidui`. Run WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev, as FluidUI does; see /experimental/fluidui/agents/ and fluid-starter.\n" {
		t.Errorf("notes: %q", got)
	}
	if got := read("Taskfile.yml"); got != "env:\n  FLUIDUI_NATIVE_TESTS: 1\n  FLUIDUI_VERIFY_PARTIAL: 1\n" {
		t.Errorf("%s", got)
	}
	if got := read("assets/logo.png"); !strings.Contains(got, "ui.Text") {
		t.Error("a binary file is left alone")
	}
	if again, _ := migrateFluidUITree(root, false); len(again) != 0 {
		t.Errorf("running it twice changes nothing more: %v", again)
	}
}

func TestTheAgentPromptUsesTheCommand(t *testing.T) {
	for _, want := range []string{"wails3 migrate fluidui --dry-run", "wails3 migrate fluidui`", "go build ./...", "wails3 edit sync", "before.png", "pkg/fluidui", "NewFluidWindow"} {
		if !strings.Contains(migrateFluidUIPrompt, want) {
			t.Errorf("the prompt does not say %q", want)
		}
	}
}
