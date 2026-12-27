package constructor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

func editorCommand(t *testing.T, e *Editor, id string) EditorCommand {
	t.Helper()
	for _, c := range e.Commands() {
		if c.ID == id {
			return c
		}
	}
	t.Fatalf("there is no %s command", id)
	return EditorCommand{}
}

// TestForgettingRememberedValuesStartsThemFromTheDesign: Forget remembered values
// starts a remembered field in Preview from what the design says, and takes away what
// the project's application keeps on this computer, so its next run does as well.
func TestForgettingRememberedValuesStartsThemFromTheDesign(t *testing.T) {
	kept := filepath.Join(t.TempDir(), viewdoc.RememberedFile)
	was := rememberedAppFile
	rememberedAppFile = func(string) string { return kept }
	t.Cleanup(func() { rememberedAppFile = was })

	e := conditionsEditor(t)
	if c := editorCommand(t, e, forgetRememberedCommand); !c.Disabled || !strings.Contains(c.DisabledReason, "Nothing is remembered") {
		t.Fatalf("with nothing remembered the command is %+v", c)
	}
	e.Document.Node("name").Props[viewdoc.PropRemember] = true
	e.Preview = true
	if err := e.buildCanvas(); err != nil {
		t.Fatal(err)
	}
	field, ok := e.UI.Lookup(viewdoc.WidgetID("name") + "::control")
	if !ok {
		t.Fatal("Preview has no name field")
	}
	field.Text = "Plug"
	e.Tick()
	if err := os.WriteFile(kept, []byte(`{"stock.view.json": {"name": "Plug"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	c := editorCommand(t, e, forgetRememberedCommand)
	if c.Disabled || c.Title != "Forget remembered values" {
		t.Fatalf("with values remembered the command is %+v", c)
	}
	c.Run()
	e.Tick()
	if !strings.Contains(e.Status, "Preview and the application on this computer") {
		t.Errorf("the status says %q", e.Status)
	}
	if _, err := os.Stat(kept); !os.IsNotExist(err) {
		t.Errorf("the application's %s is still there: %v", viewdoc.RememberedFile, err)
	}
	if field, _ = e.UI.Lookup(viewdoc.WidgetID("name") + "::control"); field == nil || field.Text != "" {
		t.Errorf("Preview's name starts at %v after forgetting, want the design's empty field", field)
	}
	// Leaving Preview and coming back starts it from the design too.
	e.Preview = false
	if err := e.buildCanvas(); err != nil {
		t.Fatal(err)
	}
	e.Preview = true
	if err := e.buildCanvas(); err != nil {
		t.Fatal(err)
	}
	if field, _ = e.UI.Lookup(viewdoc.WidgetID("name") + "::control"); field == nil || field.Text != "" {
		t.Errorf("the next Preview starts the name at %v", field)
	}
	if c := editorCommand(t, e, forgetRememberedCommand); !c.Disabled {
		t.Errorf("with everything forgotten the command can still run")
	}
}

// TestTheApplicationsRememberedFileIsFoundByItsModule: the file the command takes away
// is the one a running application of the project writes, named by its module's last
// part, as data.OpenApp names its folder.
func TestTheApplicationsRememberedFileIsFoundByItsModule(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/shop/stockroom\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	config, err := os.UserConfigDir()
	if err != nil {
		t.Skip(err)
	}
	if got, want := rememberedAppFile(dir), filepath.Join(config, "stockroom", viewdoc.RememberedFile); got != want {
		t.Errorf("the application's remembered values are looked for at %s, want %s", got, want)
	}
	if got := rememberedAppFile(t.TempDir()); got != "" {
		t.Errorf("a folder with no module gives %q", got)
	}
}
