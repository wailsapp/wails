package datalogic_test

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datacsv"
	"github.com/wailsapp/wails/v3/internal/datalogic"
)

// memberTakingEmailFile is the members' data file with rules before a create that
// give a member called Copy the email of the member seeded, and one called Fresh an
// email of its own.
var memberTakingEmailFile = strings.Replace(memberWithRulesFile, `"rules": [`, `"rules": [
	{"id": "copy", "on": ["create"], "conditions": [{"type": "equals", "left": "${event.name}", "right": "Copy"}],
	 "actions": [{"type": "record.set", "params": {"field": "email", "value": "ada@example.com"}}]},
	{"id": "fresh", "on": ["create"], "conditions": [{"type": "equals", "left": "${event.name}", "right": "Fresh"}],
	 "actions": [{"type": "record.set", "params": {"field": "email", "value": "fresh@example.com"}}]},`, 1)

// A unique value a row's rules give it is judged as one the row gives itself: a
// clash refuses the whole file, and memory is left as it was, the rows before it
// included, as the app's import rolls back. A rule that gives a row a value no one
// has lets it in.
func TestAnImportRefusesAUniqueValueARuleGives(t *testing.T) {
	memory, err := datalogic.NewMemory(object(t, "member", memberTakingEmailFile))
	if err != nil {
		t.Fatal(err)
	}
	file, err := datacsv.Parse([]byte("Name,Email\nLin,lin@example.com\nCopy,copy@example.com\n"))
	if err != nil {
		t.Fatal(err)
	}
	report, _, err := memory.ImportCSV("member", "Members", file)
	if err != nil {
		t.Fatal(err)
	}
	if report.Failed == "" || report.Imported != 0 || !strings.Contains(report.Failed, "row 3 Email must be unique") {
		t.Fatalf("the import reports %d imported, failed %q, problems:\n%s", report.Imported, report.Failed, report.Details())
	}
	if rows := memory.Rows("member"); len(rows) != 1 {
		t.Fatalf("a refused file left %d members: %v", len(rows), rows)
	}

	// A row the file gives the seeded email lands when its rule gives it another.
	file, err = datacsv.Parse([]byte("Name,Email\nFresh,ada@example.com\n"))
	if err != nil {
		t.Fatal(err)
	}
	if report, _, err = memory.ImportCSV("member", "Members", file); err != nil || report.Failed != "" || report.Imported != 1 {
		t.Fatalf("a row its rule moves off a taken email reports %+v, %v", report, err)
	}
	if rows := memory.Rows("member"); len(rows) != 2 || rows[1]["email"] != "fresh@example.com" {
		t.Fatalf("the members are %v", rows)
	}
}
