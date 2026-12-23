package viewdoc

import "testing"

// A component the table does not know compiles to a warning label, so nothing can
// join the catalogue without saying what builds it.
func TestEveryComponentHasACompiler(t *testing.T) {
	for _, spec := range Components() {
		if compilers[spec.Type] == nil {
			t.Errorf("%s has no compiler", spec.Type)
		}
	}
}
