package datasource_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

// The app's import judges a unique value after a row's rules, as Preview's does: a
// rule that gives a row an email a member has refuses the whole file, the rows before
// it included, and one that moves a row off a taken email lets it in.
func TestAnImportJudgesTheUniqueValueARuleGives(t *testing.T) {
	dir := csvViews(t, members, "members.view.json", "members", nil, func(definition map[string]any) {
		definition["rules"] = []any{
			map[string]any{"id": "copy", "on": []any{"create"},
				"conditions": []any{map[string]any{"type": "equals", "left": "${event.name}", "right": "Copy"}},
				"actions":    []any{map[string]any{"type": "record.set", "params": map[string]any{"field": "email", "value": "ada@example.com"}}}},
			map[string]any{"id": "fresh", "on": []any{"create"},
				"conditions": []any{map[string]any{"type": "equals", "left": "${event.name}", "right": "Fresh"}},
				"actions":    []any{map[string]any{"type": "record.set", "params": map[string]any{"field": "email", "value": "fresh@example.com"}}}},
		}
	})
	db := database(t, filepath.Join(t.TempDir(), "members.db"))
	count := func() int {
		t.Helper()
		_, rows, err := datasource.ExportCSV(db, os.DirFS(dir), ".", "member")
		must(t, err)
		return rows
	}
	seeded := count()
	done, err := datasource.ImportCSV(db, os.DirFS(dir), ".", "member", []byte("Name,Email\nLin,lin@example.com\nCopy,copy@example.com\n"))
	must(t, err)
	if done.Imported != 0 || !strings.Contains(done.Refused, "row 3 Email must be unique") {
		t.Fatalf("the import did %+v", done)
	}
	if rows := count(); rows != seeded {
		t.Fatalf("a refused file left %d members, not %d", rows, seeded)
	}
	done, err = datasource.ImportCSV(db, os.DirFS(dir), ".", "member", []byte("Name,Email\nFresh,ada@example.com\n"))
	must(t, err)
	if done.Imported != 1 || done.Refused != "" {
		t.Fatalf("a row its rule moves off a taken email did %+v", done)
	}
}
