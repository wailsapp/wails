package viewdoc

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/viewimport"
)

// The importer tells readers what to write, so everything it names must exist.
func TestImportMappingsNameRealComponents(t *testing.T) {
	for _, target := range viewimport.Targets() {
		if _, ok := Component(target); !ok {
			t.Errorf("mapping names unknown component %q", target)
		}
	}
	props := map[string]bool{}
	for _, spec := range Components() {
		for _, prop := range spec.Props {
			props[prop.Key] = true
		}
	}
	for _, prop := range viewimport.RuleProps() {
		if !props[prop] {
			t.Errorf("class rule names unknown prop %q", prop)
		}
	}
}
