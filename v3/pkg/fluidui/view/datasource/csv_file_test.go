package datasource_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

// ImportCSV is a data-source's importCSV with no window, for a tool: the same file
// gives the same report as the button does, a refused row skipped with its row number
// and why, and the rows that pass land in the database, where the view then shows
// them. ExportCSV writes them back out.
func TestImportCSVImportsAsTheButtonDoes(t *testing.T) {
	file := strings.Join([]string{
		"Name;E-mail;Level;Visits;Joined",
		"Lin;lin@example.com;;3;2026-01-05",
		";nobody@example.com;Adult;1;",
		"Pat;pat@example.com;Adult;-2;",
		"Sam;sam@example.com;Adult;lots;",
		strings.Repeat("n", 41) + ";;Adult;;",
		"Pat;pat@example.com;Adult;2;",
		"Jo;;Junior;;",
		"Al;;Senior;;",
	}, "\r\n") + "\r\n"
	dir := csvViews(t, members, "members.view.json", "members", nil, nil)
	path := filepath.Join(t.TempDir(), "members.db")
	db := database(t, path)
	done, err := datasource.ImportCSV(db, os.DirFS(dir), ".", "member", []byte(file))
	must(t, err)
	if want := "4 imported, 4 skipped: row 3 Name is required; row 4 Visits must be 0 or more; row 5 Visits: lots is not a number; and 1 more"; done.Summary() != want {
		t.Fatalf("the import says %q, want %q", done.Summary(), want)
	}
	if done.Imported != 4 || len(done.Skipped) != 4 || done.Skipped[3] != (datasource.CSVSkip{Row: 6, Problem: "Name must be at most 40 characters"}) {
		t.Fatalf("the import did %+v", done)
	}
	w := csvWindow(t, dir, "members.view.json", db, membersSource(false))
	w.until("the imported rows", func() bool { return len(w.memberRows()) == 6 })
	if names := w.memberRows(); !slices.ContainsFunc(names, func(row []string) bool { return row[0] == "Lin" && row[4] == "2026-01-05" }) {
		t.Fatalf("the view shows %v", names)
	}

	content, rows, err := datasource.ExportCSV(db, os.DirFS(dir), ".", "member")
	must(t, err)
	if rows != 6 || !strings.HasPrefix(string(content), "Name,") || !strings.Contains(string(content), "Lin,lin@example.com,Adult,3,2026-01-05") {
		t.Fatalf("exported %d rows:\n%s", rows, content)
	}
	clash, err := datasource.ImportCSV(db, os.DirFS(dir), ".", "member", []byte("Name,Email\nMo,lin@example.com\n"))
	must(t, err)
	if clash.Imported != 0 || clash.Summary() != "Nothing imported: row 2 Email must be unique; that value is already in use" {
		t.Fatalf("a clash did %+v: %s", clash, clash.Summary())
	}
	if _, err := datasource.ImportCSV(db, os.DirFS(dir), ".", "nothing", []byte("Name\nMo\n")); err == nil {
		t.Fatal("an import into no object worked")
	}
}
