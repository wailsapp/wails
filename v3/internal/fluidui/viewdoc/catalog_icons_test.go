package viewdoc

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// TestEveryComponentHasAnIconOfItsOwn: the Library draws a component's icon from
// Lucide by name, and a name Lucide does not have falls back to a plain box. No two
// components share one, so the icon tells them apart.
func TestEveryComponentHasAnIconOfItsOwn(t *testing.T) {
	used := map[string]string{}
	for _, spec := range Components() {
		if _, ok := lucide.Lookup(spec.Icon); !ok {
			t.Errorf("%s: Lucide has no icon %q, so the Library shows a box", spec.Type, spec.Icon)
		}
		if other, ok := used[spec.Icon]; ok {
			t.Errorf("%s and %s both show %q", other, spec.Type, spec.Icon)
		}
		used[spec.Icon] = spec.Type
	}
}
