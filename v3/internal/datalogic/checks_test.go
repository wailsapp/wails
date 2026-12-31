package datalogic_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

const memberFile = `{
  "version": 1,
  "name": "Member",
  "table": "member",
  "fields": [
    {"id": "id", "name": "ID", "type": "string", "key": true},
    {"id": "name", "name": "Name", "type": "string", "required": true, "maxLength": 40},
    {"id": "email", "name": "Email", "type": "string", "unique": true},
    {"id": "level", "name": "Level", "type": "string", "choices": ["Junior", "Adult", "Senior"], "default": "Adult"},
    {"id": "visits", "name": "Visits", "type": "int", "default": "0", "min": 0},
    {"id": "joined", "name": "Joined", "type": "time", "default": "today"},
    {"id": "seen", "name": "Seen", "type": "time", "label": "Last seen", "onUpdate": "now"}
  ],
  "samples": [
    {"name": "Ada", "email": "ada@example.com", "visits": 12, "level": "Senior"},
    {"name": "Grace", "email": "grace@example.com"}
  ]
}
`

type Member struct {
	ID     string    `data:"id,key"`
	Name   string    `data:"name"`
	Email  string    `data:"email"`
	Level  string    `data:"level"`
	Visits int       `data:"visits"`
	Joined time.Time `data:"joined"`
	Seen   time.Time `data:"seen" ui:"Last seen"`
}

func members(t *testing.T) *datalogic.Logic {
	t.Helper()
	object, err := dataobject.Parse("member", []byte(memberFile))
	if err != nil {
		t.Fatal(err)
	}
	if err := object.Validate(); err != nil {
		t.Fatal(err)
	}
	logic, err := datalogic.Compile(object)
	if err != nil {
		t.Fatal(err)
	}
	return logic
}

// Check is the one judge of a record about to be written, whether it is the
// generated struct or a map by field ID, and names the field it refuses.
func TestCheckRefusesWhatTheFieldsDoNotAllow(t *testing.T) {
	logic := members(t)
	good := Member{ID: "1", Name: "Ada", Level: "Adult"}
	if refusal := logic.Check(good); refusal != nil {
		t.Fatalf("a good record is refused: %v", refusal)
	}
	for _, tc := range []struct {
		record any
		want   string
		rule   string
	}{
		{Member{ID: "1", Level: "Adult"}, "Name is required", dataobject.RuleRequired},
		{map[string]any{"id": "1", "name": "  "}, "Name is required", dataobject.RuleRequired},
		{Member{ID: "1", Name: "Ada", Level: "Gold"}, "Level must be one of Junior, Adult or Senior", dataobject.RuleChoices},
		{Member{ID: "1", Name: "Ada", Visits: -2}, "Visits must be 0 or more", dataobject.RuleMin},
		{map[string]any{"id": "1", "name": "Ada", "visits": -2}, "Visits must be 0 or more", dataobject.RuleMin},
	} {
		refusal := logic.Check(tc.record)
		if refusal == nil || refusal.Error() != tc.want || refusal.Rule != tc.rule {
			t.Errorf("%v: got %v, want %q (%s)", tc.record, refusal, tc.want, tc.rule)
		}
		var typed *datalogic.Refusal
		if refusal != nil && !errors.As(error(refusal), &typed) {
			t.Errorf("a refusal is not a *Refusal")
		}
	}
	if unique := logic.Unique(); len(unique) != 1 || unique[0].ID != "email" {
		t.Fatalf("unique fields: %v", unique)
	}
	if got := datalogic.UniqueRefusal(logic.Unique()[0]).Error(); got != "Email must be unique; that value is already in use" {
		t.Fatalf("a taken value reads %q", got)
	}
}

// A draft takes every default; a record being created takes those of the text and
// times it leaves empty, since a number left at 0 cannot be told from one chosen;
// an update takes the stamps.
func TestDefaultsFillAndStampsSet(t *testing.T) {
	logic := members(t)
	at := time.Date(2026, 12, 24, 9, 30, 0, 0, time.Local)
	today := time.Date(2026, 12, 24, 0, 0, 0, 0, time.Local)
	if got, want := logic.Defaults(at), map[string]any{"level": "Adult", "visits": 0., "joined": today}; !reflect.DeepEqual(got, want) {
		t.Fatalf("defaults %v, want %v", got, want)
	}
	filled := logic.Fill(Member{ID: "1", Name: "Ada", Level: "Senior"}, at)
	if want := map[string]any{"joined": today}; !reflect.DeepEqual(filled, want) {
		t.Fatalf("a new record is filled with %v, want %v", filled, want)
	}
	if got, want := logic.Stamps(at), map[string]any{"seen": at}; !reflect.DeepEqual(got, want) {
		t.Fatalf("an update stamps %v, want %v", got, want)
	}
	if got := logic.Choices(); !reflect.DeepEqual(got, map[string][]string{"level": {"Junior", "Adult", "Senior"}}) {
		t.Fatalf("choices %v", got)
	}
}

// A sample that leaves a field out shows its default, as the record seeded from it
// does.
func TestSamplesShowTheirDefaults(t *testing.T) {
	rows := members(t).Samples()
	if rows[0]["level"] != "Senior" || rows[1]["level"] != "Adult" || rows[1]["visits"] != "0" {
		t.Fatalf("samples %v", rows)
	}
	if today := time.Now().Format(time.DateOnly); rows[1]["joined"] != today {
		t.Fatalf("a sample joined %q, want today, %s", rows[1]["joined"], today)
	}
}
