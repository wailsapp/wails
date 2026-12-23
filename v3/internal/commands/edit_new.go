package commands

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/wailsapp/wails/v3/internal/viewgen"
)

var viewFileName = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// newViewFile refuses to replace work that already exists.
func newViewFile(file, content string) error {
	if _, err := os.Stat(viewsDirectory); err != nil {
		return fmt.Errorf("no ./%s directory; run this from the project directory", viewsDirectory)
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	handle, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("%s already exists", file)
	}
	if err != nil {
		return err
	}
	defer handle.Close()
	if _, err := handle.WriteString(content); err != nil {
		return err
	}
	fmt.Printf("Created %s\n", file)
	return nil
}

func checkNewName(name string) error {
	if !viewFileName.MatchString(name) {
		return fmt.Errorf("%q must be lowercase words joined by hyphens, such as stat-tile", name)
	}
	return nil
}

// goTypeName turns stat-tile into StatTile.
func goTypeName(name string) string {
	var b strings.Builder
	for _, word := range strings.Split(name, "-") {
		b.WriteString(strings.ToUpper(word[:1]) + word[1:])
	}
	return b.String()
}

// EditNewView adds a view and the Go type behind it.
func EditNewView(name string) error {
	if err := requireFluidUI(); err != nil {
		return err
	}
	if err := checkNewName(name); err != nil {
		return err
	}
	if strings.Contains(name, "-") {
		return fmt.Errorf("view names pair with a Go type, so use one word, not %q", name)
	}
	if writtenInGo() {
		if err := viewgen.EnsureFolders(viewsDirectory); err != nil {
			return err
		}
	}
	title := goTypeName(name)
	page := fmt.Sprintf(newViewTemplate, title, name)
	if err := newViewFile(filepath.Join(viewsDirectory, name+".view.json"), page); err != nil {
		return err
	}
	source := fmt.Sprintf(newViewGoTemplate, title, name, title, title)
	if err := newViewFile(filepath.Join(viewsDirectory, name+".go"), source); err != nil {
		return err
	}
	if err := syncViews(); err != nil {
		return err
	}
	fmt.Printf(newViewShown, name)
	return nil
}

const newViewShown = `To show it, connect a button to it in another view:

	"events": { "click": "open:%[1]s" }

That opens it in its own window, and main.go needs no change. The new type is registered
with the rest; to set it up at launch, create it in main.go and pass it to views.Register.
`

// EditNewComponent adds a component file to the project.
func EditNewComponent(name string) error {
	if err := requireFluidUI(); err != nil {
		return err
	}
	if err := checkNewName(name); err != nil {
		return err
	}
	file := filepath.Join(viewsDirectory, "components", name+".component.json")
	if err := newViewFile(file, newComponentTemplate); err != nil {
		return err
	}
	return syncViews()
}

// EditNewTheme adds a theme file to the project.
func EditNewTheme(name string) error {
	if err := requireFluidUI(); err != nil {
		return err
	}
	if err := checkNewName(name); err != nil {
		return err
	}
	file := filepath.Join(viewsDirectory, "themes", name+".theme.json")
	if err := newViewFile(file, newThemeTemplate); err != nil {
		return err
	}
	if err := syncViews(); err != nil {
		return err
	}
	fmt.Printf("Set \"theme\": {\"family\": %q} in a view to use it.\n", name)
	return nil
}

const newViewTemplate = `{
  "version": 1,
  "requires": ["wails.native-views/1"],
  "name": %[1]q,
  "theme": { "family": "borealis", "mode": "system" },
  "windows": [
    {
      "id": "main",
      "name": %[1]q,
      "title": %[1]q,
      "width": 560,
      "height": 420,
      "root": {
        "id": "content",
        "type": "page",
        "props": { "padding": "32px", "gap": "16px", "scroll": true },
        "children": [
          { "id": "title", "type": "heading", "props": { "text": %[1]q, "level": 2 } },
          {
            "id": "message",
            "type": "text",
            "props": { "text": "" },
            "bindings": { "text": { "source": "%[2]s.message", "mode": "oneWay" } }
          }
        ]
      }
    }
  ]
}
`

const newViewGoTemplate = `package views

import "github.com/wailsapp/wails/v3/pkg/fluidui"

// %[1]s is the state behind %[2]s.view.json. Exported fluidui.Property fields can be
// bound in the view, and exported func() error methods can be used as actions.
type %[3]s struct {
	Message fluidui.Property[string]
}

// Refresh is an action a view can call.
func (m *%[4]s) Refresh() error {
	m.Message.Set("Hello from Go")
	return nil
}
`

const newComponentTemplate = `{
  "version": 1,
  "description": "Describe what this component is for",
  "props": [
    { "name": "title", "default": "Title" },
    { "name": "detail", "default": "" }
  ],
  "root": {
    "id": "card",
    "type": "card",
    "children": [
      { "id": "title", "type": "heading", "props": { "text": "{title}", "level": 4 } },
      { "id": "detail", "type": "text", "props": { "text": "{detail}", "muted": true } },
      { "type": "slot" }
    ]
  }
}
`

const newThemeTemplate = `{
  "extends": "australis",
  "tokens": {
    "primary": "#2563eb",
    "ring": "{primary}"
  },
  "light": {},
  "dark": {
    "primary": "#60a5fa"
  },
  "metrics": {},
  "motion": {}
}
`
