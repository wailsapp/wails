package constructor

import (
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

func paletteTypes(e *Editor) []string {
	var offered []string
	for _, info := range e.UI.Inspect() {
		if name, ok := strings.CutPrefix(info.ID, "palette:"); ok && !strings.ContainsRune(name, ':') {
			offered = append(offered, name)
		}
	}
	return offered
}

func TestLibraryHidesWhatViewsCannotRun(t *testing.T) {
	e := editorFixture(t)
	if offered := paletteTypes(e); !slices.Contains(offered, "dropzone") || !slices.Contains(offered, "database-form") {
		t.Fatalf("a Constructor project lost components: %v", offered)
	}
	e.SetPath("views/preferences.view.json")
	e.Tick()
	offered := paletteTypes(e)
	for _, spec := range viewdoc.Components() {
		if spec.RootOnly {
			continue
		}
		if slices.Contains(offered, spec.Type) != spec.Runtime {
			t.Errorf("%s: offered %v, runtime %v", spec.Type, slices.Contains(offered, spec.Type), spec.Runtime)
		}
	}
	e.SetPath("constructor.json")
	e.Tick()
	if !slices.Contains(paletteTypes(e), "dropzone") {
		t.Fatal("the Library did not return after leaving the view")
	}
}
