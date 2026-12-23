package animations

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// The package is renderer-neutral: tests, hosts and other renderers use it
// without FluidUI, so it must never import the root package.
func TestDoesNotImportFluidUI(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	for _, name := range files {
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			// The text shaper is go-text, kept in the toolkit's tree but not part of it.
			if strings.HasPrefix(p, "github.com/wailsapp/wails/v3/internal/fluidui/typesetting/") {
				continue
			}
			if p == "github.com/wailsapp/wails/v3/pkg/fluidui" || strings.HasPrefix(p, "github.com/wailsapp/wails/v3/internal/fluidui/") {
				t.Errorf("%s imports %s", name, p)
			}
		}
	}
}
