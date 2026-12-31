package importer_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/importer"
)

// withData converts a project as wails3 edit import does, its tables and rules
// included.
func withData(t *testing.T, data []byte) *importer.Result {
	t.Helper()
	result, err := importer.Convert(data, nil, importer.Options{Data: importer.NewObjects()})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

// object reads a converted data file.
func object(t *testing.T, result *importer.Result, file string) *dataobject.Object {
	t.Helper()
	content, ok := result.Files["data/"+file+".data.json"]
	if !ok {
		t.Fatalf("no data/%s.data.json among %v", file, slices.Sorted(func(yield func(string) bool) {
			for name := range result.Files {
				if !yield(name) {
					return
				}
			}
		}))
	}
	parsed, err := dataobject.Parse(file, content)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

// notesAbout are the notes on a project key, such as "rules Confirm".
func notesAbout(result *importer.Result, property string) []importer.Note {
	var found []importer.Note
	for _, note := range result.Notes {
		if note.Property == property {
			found = append(found, note)
		}
	}
	return found
}

const notesTable = `"database": {"tables": [{"id": "notes", "columns": [{"name": "title", "type": "text", "required": true},
	{"name": "status", "type": "text", "choices": ["Open", "Done"], "default": "Open"}, {"name": "finished", "type": "datetime"}]}]}`

// A rule on a table's writes becomes a rule of its data object, following the writes
// its conditions on ${event.action} name, and keeping its other conditions.
func TestARuleOnATablesWritesBecomesARuleOfItsObject(t *testing.T) {
	rule := func(id, conditions, actions string) string {
		return `{"id": "` + id + `", "name": "` + id + `", "enabled": true, "trigger": {"type": "event", "params": {"name": "db:notes:changed"}},
			"conditions": [` + conditions + `], "actions": [` + actions + `]}`
	}
	notify := `{"type": "notification.send", "params": {"title": "Saved", "body": "Saved ${event.title}."}}`
	result := withData(t, project(``, notesTable, `"rules": [`+strings.Join([]string{
		rule("saved", `{"type": "notEquals", "left": "${event.action}", "right": "delete"}`, notify),
		rule("added", `{"type": "equals", "left": "${event.action}", "right": "create"}`, notify),
		rule("any", `{"type": "equals", "left": "${event.status}", "right": "Done"}`, `{"type": "log", "params": {"message": "done: ${event.title}"}}`),
		rule("finish", `{"type": "equals", "left": "${event.status}", "right": "Done"}, {"type": "notEquals", "left": "${event.action}", "right": "delete"}`,
			`{"type": "record.set", "params": {"field": "finished", "value": "${now}"}}`),
		rule("shown", ``, `{"type": "element.show", "params": {"node": "banner"}}`),
		`{"id": "off", "name": "off", "enabled": false, "trigger": {"type": "event", "params": {"name": "db:notes:changed"}}, "actions": [` + notify + `]}`,
		`{"id": "clicked", "name": "clicked", "enabled": true, "trigger": {"type": "element", "params": {"node": "button_1", "dom": "click"}}, "actions": [` + notify + `]}`,
		`{"id": "daily", "name": "daily", "enabled": true, "trigger": {"type": "schedule", "params": {"every": "day", "at": "08:00"}}, "actions": [` + notify + `]}`,
	}, ", ")+`]`))
	notes := object(t, result, "note")
	want := map[string][]string{"saved": {"create", "update"}, "added": {"create"}, "any": {"create", "update", "delete"}, "finish": {"create", "update"}}
	var got []string
	for _, rule := range notes.Rules {
		got = append(got, rule.ID)
		if !slices.Equal(rule.On, want[rule.ID]) {
			t.Errorf("rule %s follows %v, want %v", rule.ID, rule.On, want[rule.ID])
		}
		for _, raw := range rule.Conditions {
			if strings.Contains(string(raw), "event.action") {
				t.Errorf("rule %s keeps the condition on the write: %s", rule.ID, raw)
			}
		}
	}
	if !slices.Equal(got, []string{"saved", "added", "any", "finish"}) {
		t.Fatalf("rules %v", got)
	}
	if conditions := notes.Rules[2].Conditions; len(conditions) != 1 || !strings.Contains(string(conditions[0]), "event.status") {
		t.Errorf("the rule on status lost its condition: %s", conditions)
	}
	for id, kind := range map[string]importer.Kind{"saved": importer.Converted, "shown": importer.InGo, "off": importer.NeedsData,
		"clicked": importer.InGo, "daily": importer.NeedsData} {
		found := notesAbout(result, "rules "+id)
		if len(found) != 1 || found[0].Kind != kind {
			t.Errorf("rule %s: notes %v, want one %s", id, found, kind)
		}
	}
	if !strings.Contains(notesAbout(result, "rules shown")[0].Reason, "element.show") {
		t.Errorf("the note does not say what stays in the view: %s", notesAbout(result, "rules shown")[0].Reason)
	}
}

// A rule that creates a record of an object the project does not have stays behind
// with what is wrong, and the rest of its object comes across.
func TestARuleCreatingWhatThereIsNotStaysBehind(t *testing.T) {
	result := withData(t, project(``, notesTable, `"rules": [{"id": "copy", "name": "copy", "enabled": true,
		"trigger": {"type": "event", "params": {"name": "db:notes:changed"}},
		"actions": [{"type": "record.create", "params": {"object": "history", "values": {"note": "${event.title}"}}}]}]`))
	if rules := object(t, result, "note").Rules; len(rules) != 0 {
		t.Errorf("rules %v", rules)
	}
	found := notesAbout(result, "rules copy")
	if len(found) == 0 || !strings.Contains(found[len(found)-1].Reason, "history") {
		t.Errorf("notes %v", found)
	}
}

// A column's settings come across to its field, and a date's now is the day.
func TestAColumnsSettingsComeAcross(t *testing.T) {
	result := withData(t, project(``, `"database": {"tables": [{"id": "loans", "columns": [
		{"name": "title", "type": "text", "required": true, "unique": true, "maxLength": 40, "label": "Book"},
		{"name": "status", "type": "text", "choices": ["Out", "Back"], "default": "Out"},
		{"name": "out_on", "type": "date", "default": "now"},
		{"name": "due_on", "type": "date", "default": "out_on + 14d"},
		{"name": "touched", "type": "datetime", "onUpdate": "now"},
		{"name": "copies", "type": "integer", "min": 1, "max": 9, "default": "1"},
		{"name": "fee", "type": "real", "exclusiveMin": 0, "format": "money"},
		{"name": "member", "type": "reference", "references": "members"}],
		"sampleRows": [{"title": "Dune", "member": 2}, {"title": "Emma", "fee": "2.5"}]}]}`))
	loan := object(t, result, "loan")
	field := func(id string) dataobject.Field {
		f, ok := loan.Field(id)
		if !ok {
			t.Fatalf("no field %s", id)
		}
		return *f
	}
	if key := loan.Key(); key.ID != "id" || key.Type != "int" {
		t.Errorf("key %+v", key)
	}
	if f := field("title"); !f.Required || !f.Unique || f.MaxLength == nil || *f.MaxLength != 40 || f.Label != "Book" {
		t.Errorf("title %+v", f)
	}
	if f := field("status"); !slices.Equal(f.Choices, []string{"Out", "Back"}) || f.Default != "Out" {
		t.Errorf("status %+v", f)
	}
	if f := field("out_on"); f.Default != dataobject.DefaultToday || f.Type != "time" {
		t.Errorf("out_on %+v", f)
	}
	// A date that follows another comes across as one: due 14 days after it went out.
	if f := field("due_on"); f.Default != "out_on + 14d" {
		t.Errorf("due_on %+v", f)
	}
	if f := field("touched"); f.OnUpdate != dataobject.OnUpdateNow {
		t.Errorf("touched %+v", f)
	}
	if f := field("copies"); f.Type != "int" || *f.Min != 1 || *f.Max != 9 || f.Default != "1" {
		t.Errorf("copies %+v", f)
	}
	if f := field("fee"); f.Type != dataobject.TypeMoney || f.ExclusiveMin == nil || *f.ExclusiveMin != 0 {
		t.Errorf("fee %+v", f)
	}
	if f := field("member"); f.Type != "int" {
		t.Errorf("member %+v", f)
	}
	encoded, _ := json.Marshal(loan.Samples)
	if string(encoded) != `[{"id":1,"member":2,"title":"Dune"},{"fee":2.5,"id":2,"title":"Emma"}]` {
		t.Errorf("samples %s", encoded)
	}
	if loan.Seed {
		t.Error("the project does not seed its samples, and the object does")
	}
	if found := notesAbout(result, "table loans column member references"); len(found) != 1 || found[0].Kind != importer.NeedsData {
		t.Errorf("references: %v", found)
	}
	if found := notesAbout(result, "table loans column due_on default"); len(found) != 0 {
		t.Errorf("a following default is noted as left behind: %v", found)
	}
}
