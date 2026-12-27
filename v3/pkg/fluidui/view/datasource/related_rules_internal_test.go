package datasource

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

// A class has places, and counts the bookings that reference it. A booking is refused
// when its class would be over its places, read through the booking's reference, and
// a group books two places at once, through its rule.
var classFiles = map[string]string{
	"class": `{"version": 1, "name": "Class", "table": "class", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true},
	  {"id": "name", "name": "Name", "type": "string"},
	  {"id": "places", "name": "Places", "type": "int"}
	], "computed": [
	  {"id": "booked", "name": "Booked", "expr": "count(bookings)"},
	  {"id": "over", "name": "Over", "expr": "booked > places"}
	], "seed": true, "samples": [
	  {"id": "yoga", "name": "Yoga", "places": 1},
	  {"id": "pilates", "name": "Pilates", "places": 2}
	]}`,
	"booking": `{"version": 1, "name": "Booking", "table": "booking", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true},
	  {"id": "class", "name": "Class", "type": "string", "references": "class", "display": "name"},
	  {"id": "who", "name": "Who", "type": "string"}
	], "rules": [{"id": "full", "name": "A full class takes no more", "on": ["create", "update"],
	  "conditions": [{"type": "truthy", "left": "${event.class.over}"}],
	  "actions": [{"type": "record.refuse", "params": {"field": "class", "message": "${event.class} is full: it has ${event.class.places} places"}}]}]}`,
	"group": `{"version": 1, "name": "Group", "table": "group", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true},
	  {"id": "name", "name": "Name", "type": "string"},
	  {"id": "class", "name": "Class", "type": "string", "references": "class"}
	], "rules": [{"id": "book", "name": "A group books two places", "on": ["create"],
	  "actions": [
	    {"type": "record.create", "params": {"object": "booking", "values": {"class": "${event.class}", "who": "${event.name} 1"}}},
	    {"type": "record.create", "params": {"object": "booking", "values": {"class": "${event.class}", "who": "${event.name} 2"}}}
	  ]}]}`,
}

// classProject is a project on a database of its own with a data-source of each of
// the class files, the classes seeded.
func classProject(t *testing.T) *Project {
	t.Helper()
	project := Open(view.NewBindings(), "test", scheduleDatabase(t))
	files := fstest.MapFS{}
	var sources []view.DataSource
	for file, content := range classFiles {
		files["data/"+file+dataobject.Extension] = &fstest.MapFile{Data: []byte(content)}
		sources = append(sources, view.DataSource{Node: file, Name: file + "s", Object: file})
	}
	if problems := project.Prepare(files, ".", sources, false); len(problems) > 0 {
		t.Fatal(problems)
	}
	return project
}

// sourceOf is a data-source of an object of project, as connecting one makes it: on
// the object's store, with its logic, where its rules create records, and the lists
// it reads of the others.
func sourceOf(t *testing.T, project *Project, file string) *Source[any] {
	t.Helper()
	project.mu.Lock()
	known := project.objects[file]
	project.mu.Unlock()
	store, err := data.OpenType(project.db, known.table, known.shape)
	if err != nil {
		t.Fatal(err)
	}
	source, err := New(store)
	if err != nil {
		t.Fatal(err)
	}
	related, _, _, stop, err := project.reading(known.logic, known.definition)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	source.logic, source.records, source.definition, source.related, source.name = known.logic, &records{p: project}, known.definition, related, file+"s"
	return source
}

// saved saves a new record of source, as its form does, and says a refusal as its
// field and message, or the error.
func saved(t *testing.T, source *Source[any], values map[string]any) string {
	t.Helper()
	record, err := setValues(source.draft(), values)
	if err != nil {
		t.Fatal(err)
	}
	err = source.Save(record)
	var refusal *fluidui.FieldError
	var unlanded *datalogic.Unlanded
	switch {
	case err == nil:
		return ""
	case errors.As(err, &refusal):
		return strings.TrimPrefix(refusal.Field, source.name+".current.") + ": " + refusal.Message
	case errors.As(err, &unlanded):
		return "unlanded: " + unlanded.Error()
	}
	return err.Error()
}

// stored are an object's records in project's database, each its fields but its key,
// sorted.
func stored(t *testing.T, project *Project, file string) []string {
	t.Helper()
	found, err := (&records{p: project}).All(file)
	if err != nil {
		t.Fatal(err)
	}
	object, err := dataobject.Parse(file, []byte(classFiles[file]))
	if err != nil {
		t.Fatal(err)
	}
	var rows []string
	for _, record := range found {
		rows = append(rows, rowText(object, record))
	}
	slices.Sort(rows)
	return rows
}

// In a built app, a save's rule that creates records reads, in the rules of what it
// creates, the records the same save created a moment before, inside its transaction:
// a group of two in a class of one place has its second booking refused, and so the
// whole save, which leaves nothing; a class of two takes both. A booking saved by
// itself reads its class's bookings as the write leaves them, so the second of one
// place is refused by its class, in the class's name.
func TestAnAppsRulesReadTheRecordsInsideTheSave(t *testing.T) {
	project := classProject(t)
	groups, bookings := sourceOf(t, project, "group"), sourceOf(t, project, "booking")
	if got := saved(t, groups, map[string]any{"name": "Pair", "class": "yoga"}); !strings.Contains(got, "Yoga is full: it has 1 places") {
		t.Fatalf("a group of two booked into one place says %q, want it undone, Yoga being full", got)
	}
	if got := len(stored(t, project, "group")) + len(stored(t, project, "booking")); got != 0 {
		t.Fatalf("a save that did not land left %d records", got)
	}
	if got := saved(t, groups, map[string]any{"name": "Pair", "class": "pilates"}); got != "" {
		t.Fatalf("a group of two booked into two places: %s", got)
	}
	if got := saved(t, bookings, map[string]any{"class": "yoga", "who": "Ada"}); got != "" {
		t.Fatalf("the first booking of one place: %s", got)
	}
	if got := saved(t, bookings, map[string]any{"class": "yoga", "who": "Lin"}); got != "class: Yoga is full: it has 1 places" {
		t.Fatalf("a second booking of one place says %q", got)
	}
	want := []string{"class=pilates who=Pair 1", "class=pilates who=Pair 2", "class=yoga who=Ada"}
	if got := stored(t, project, "booking"); !slices.Equal(got, want) {
		t.Fatalf("the bookings are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
