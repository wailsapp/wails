package syntax_test

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
)

func TestForFilename(t *testing.T) {
	for name, want := range map[string]syntax.Language{
		"main.go": syntax.Go, "query.SQL": syntax.SQL, "app.tsx": syntax.TypeScript, ".zshrc": syntax.Shell, "notes.txt": syntax.Plain,
		"fix.patch": syntax.Diff, "changes.DIFF": syntax.Diff,
	} {
		if got := syntax.ForFilename(name); got != want || !got.Valid() {
			t.Errorf("%s: %q", name, got)
		}
	}
	if syntax.Language("cobol").Valid() {
		t.Error("an unknown language is not valid")
	}
}
