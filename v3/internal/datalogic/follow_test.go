package datalogic_test

import (
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// loanFile lends books: a loan goes out today unless it says otherwise, and is due
// back 14 days after it went out. Due is required, so a check that ran before the
// date was filled would refuse every loan that left it empty.
const loanFile = `{"version": 1, "name": "Loan", "table": "loan", "fields": [
  {"id": "id", "name": "ID", "type": "string", "key": true},
  {"id": "title", "name": "Title", "type": "string"},
  {"id": "out_on", "name": "OutOn", "type": "time", "label": "Out on", "default": "today"},
  {"id": "due", "name": "Due", "type": "time", "required": true, "default": "out_on + 14d"},
  {"id": "renew_by", "name": "RenewBy", "type": "time", "default": "out_on + 1 month"}],
  "samples": [{"title": "Dune", "out_on": "2026-12-03"}, {"title": "Emma", "out_on": "2026-12-01", "due": "2026-12-05"}]}`

// A date that follows another is filled from it on create: 14 days, or a month, after
// the date the record went out with, or after today when it took its default. One
// the record gives is kept, and a draft leaves it for Save to fill.
func TestAFollowingDateIsFilledFromTheDateItFollows(t *testing.T) {
	logic, err := datalogic.Compile(object(t, "loan", loanFile))
	if err != nil {
		t.Fatal(err)
	}
	day := func(text string) time.Time { moment, _ := dataobject.ParseTime(text); return moment }
	at := time.Date(2026, 12, 24, 9, 30, 0, 0, time.Local)
	filled := logic.Fill(map[string]any{"title": "Dune", "out_on": day("2026-12-03")}, at)
	if !filled["due"].(time.Time).Equal(day("2026-12-17")) || !filled["renew_by"].(time.Time).Equal(day("2027-01-03")) {
		t.Fatalf("a loan out on the 3rd is filled with %v", filled)
	}
	filled = logic.Fill(map[string]any{"title": "Emma"}, at)
	if want := time.Date(2027, 1, 7, 0, 0, 0, 0, time.Local); !filled["due"].(time.Time).Equal(want) {
		t.Fatalf("a loan out today is due %v, want %v", filled["due"], want)
	}
	if filled := logic.Fill(map[string]any{"out_on": day("2026-12-03"), "due": day("2026-12-05")}, at); filled["due"] != nil {
		t.Fatalf("a given due date was replaced by %v", filled["due"])
	}
	if defaults := logic.Defaults(at); defaults["due"] != nil {
		t.Fatalf("a draft is due %v before it has gone out", defaults["due"])
	}
	// The checks see the date Save filled, as the app's do: Due is required.
	record := map[string]any{"title": "Dune", "out_on": day("2026-12-03")}
	for id, value := range logic.Fill(record, at) {
		record[id] = value
	}
	if refusal := logic.Check(record); refusal != nil {
		t.Fatalf("a loan whose due date was filled is refused: %v", refusal)
	}
	// Samples show the date they would be seeded with.
	rows := logic.Samples()
	if rows[0]["due"] != "2026-12-17" || rows[1]["due"] != "2026-12-05" {
		t.Fatalf("the samples are due %q and %q", rows[0]["due"], rows[1]["due"])
	}
	if problems := logic.SampleProblems(); len(problems) != 0 {
		t.Fatalf("samples whose due date follows are refused: %v", problems)
	}
}

// Preview saves a new loan as the app does: Due follows Out on, and Save's checks
// see it, so the required Due does not refuse a loan that left it empty.
func TestPreviewFillsAFollowingDateBeforeItChecks(t *testing.T) {
	memory, err := datalogic.NewMemory(object(t, "loan", loanFile))
	if err != nil {
		t.Fatal(err)
	}
	stored, _, err := memory.Save("loan", map[string]any{"title": "Dune", "out_on": "2026-12-03"})
	if err != nil {
		t.Fatalf("Preview refused a loan whose due date follows: %v", err)
	}
	if stored["due"] != "2026-12-17" {
		t.Fatalf("Preview stored a loan out on the 3rd as due %v", stored["due"])
	}
}

// A following default names a date of the same object, and belongs to a date.
func TestAFollowingDefaultMustFollowADate(t *testing.T) {
	for change, want := range map[string]string{
		`"out_on + 14d"`:      "",
		`"OUT_ON + 2 weeks"`:  "",
		`"out_on + 3 months"`: "",
		`"lent_on + 14d"`:     "follows lent_on, and there is no field with that ID",
		`"due + 14d"`:         "follows itself",
		`"title + 14d"`:       "follows Title, which is string and not a date",
	} {
		err := validate(t, strings.Replace(loanFile, `"out_on + 14d"`, change, 1))
		switch {
		case want == "" && err != nil:
			t.Errorf("%s is refused: %v", change, err)
		case want != "" && (err == nil || !strings.Contains(err.Error(), want)):
			t.Errorf("%s gave %v, want %q", change, err, want)
		}
	}
	file := strings.Replace(loanFile, `{"id": "title", "name": "Title", "type": "string"}`, `{"id": "title", "name": "Title", "type": "string", "default": "out_on + 1d"}`, 1)
	if err := validate(t, file); err == nil || !strings.Contains(err.Error(), "a time field can follow one") {
		t.Errorf("a text field following a date gave %v", err)
	}
}

func validate(t *testing.T, content string) error {
	t.Helper()
	parsed, err := dataobject.Parse("loan", []byte(content))
	if err != nil {
		t.Fatal(err)
	}
	return parsed.Validate()
}
