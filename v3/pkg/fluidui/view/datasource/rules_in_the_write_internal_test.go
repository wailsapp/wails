package datasource

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/datacsv"
	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

// fullClassFiles are the class files with a class full at its places, and a group
// refused by a full class before it is written, by its own rule, before its rule
// books its two places.
var fullClassFiles = func() map[string]string {
	files := maps.Clone(classFiles)
	files["class"] = strings.Replace(files["class"], `{"id": "over", "name": "Over", "expr": "booked > places"}`,
		`{"id": "over", "name": "Over", "expr": "booked > places"},
	  {"id": "full", "name": "Full", "expr": "booked >= places"}`, 1)
	files["group"] = strings.Replace(files["group"], `"rules": [`,
		`"rules": [{"id": "room", "name": "A full class takes no group", "on": ["create"],
	  "conditions": [{"type": "truthy", "left": "${event.class.full}"}],
	  "actions": [{"type": "record.refuse", "params": {"field": "class", "message": "${event.class} has no places left"}}]},`, 1)
	return files
}()

// projectOf is classProject on files of the test's.
func projectOf(t *testing.T, files map[string]string) *Project {
	t.Helper()
	project := Open(view.NewBindings(), "test", scheduleDatabase(t))
	folder := fstest.MapFS{}
	var sources []view.DataSource
	for file, content := range files {
		folder["data/"+file+dataobject.Extension] = &fstest.MapFile{Data: []byte(content)}
		sources = append(sources, view.DataSource{Node: file, Name: file + "s", Object: file})
	}
	if problems := project.Prepare(folder, ".", sources, false); len(problems) > 0 {
		t.Fatal(problems)
	}
	return project
}

// atOnce saves each record through its source on a goroutine of its own, all at one
// moment, and returns what each save returned. Another write holds the database while
// they start, as a busy app's would, so that every save is under way before any can
// land.
func atOnce(t *testing.T, project *Project, sources []*Source[any], records []any) []error {
	t.Helper()
	holding, release := make(chan struct{}), make(chan struct{})
	held := make(chan error, 1)
	go func() {
		held <- project.db.Transaction(func(*data.Tx) error {
			close(holding)
			<-release
			return nil
		})
	}()
	<-holding
	start := make(chan struct{})
	errs := make([]error, len(sources))
	var saving sync.WaitGroup
	for i := range sources {
		saving.Add(1)
		go func() {
			defer saving.Done()
			<-start
			errs[i] = sources[i].Save(records[i])
		}()
	}
	close(start)
	// Long enough for each save to reach the database's writer and wait there.
	time.Sleep(50 * time.Millisecond)
	close(release)
	saving.Wait()
	if err := <-held; err != nil {
		t.Fatal(err)
	}
	return errs
}

// drafts are new records of source, as its form starts them, with values set.
func drafts(t *testing.T, source *Source[any], values ...map[string]any) []any {
	t.Helper()
	var records []any
	for _, set := range values {
		record, err := setValues(source.draft(), set)
		if err != nil {
			t.Fatal(err)
		}
		records = append(records, record)
	}
	return records
}

// oneRefused says which of errs is the one refusal, in its field's words, and fails
// unless every other save landed.
func oneRefused(t *testing.T, errs []error) (int, *fluidui.FieldError) {
	t.Helper()
	refused := -1
	var refusal *fluidui.FieldError
	for i, err := range errs {
		switch {
		case err == nil:
		case errors.As(err, &refusal) && refused < 0:
			refused = i
		default:
			t.Fatalf("save %d of %d at one moment returned %v, want the rule's refusal", i+1, len(errs), err)
		}
	}
	if refused < 0 {
		t.Fatalf("all %d saves at one moment landed, so the rule read none of the others", len(errs))
	}
	return refused, refusal
}

// Two bookings saved at one moment into a class of one place, from two forms of a
// real database file: the rule before the write reads the class's bookings inside the
// write's transaction, so the saves take turns, and the second reads the first. One
// lands, and the other is refused by the rule, in its words, and not with the
// database locked; the class is not over its places.
func TestTwoSavesAtOneMomentTakeTurnsThroughTheirRules(t *testing.T) {
	project := classProject(t)
	forms := []*Source[any]{sourceOf(t, project, "booking"), sourceOf(t, project, "booking")}
	records := slices.Concat(drafts(t, forms[0], map[string]any{"class": "yoga", "who": "Ada"}),
		drafts(t, forms[1], map[string]any{"class": "yoga", "who": "Lin"}))
	refused, refusal := oneRefused(t, atOnce(t, project, forms, records))
	if refusal.Field != "bookings.current.class" || refusal.Message != "Yoga is full: it has 1 places" {
		t.Fatalf("the second booking was refused on %s with %q", refusal.Field, refusal.Message)
	}
	want := []string{"class=yoga who=" + map[int]string{0: "Lin", 1: "Ada"}[refused]}
	if got := stored(t, project, "booking"); !slices.Equal(got, want) {
		t.Fatalf("after two bookings of one place at once the bookings are %v, want %v", got, want)
	}
}

// A save its rule refuses inside the transaction leaves nothing: two groups saved at
// one moment into a class of two places each book both, through their rules, and the
// one that comes second is refused by its own rule before it is written, in that
// rule's words, so neither the group nor a booking of it is stored. The class keeps
// the first group's two bookings.
func TestASaveRefusedInsideItsTransactionLeavesNothing(t *testing.T) {
	project := projectOf(t, fullClassFiles)
	forms := []*Source[any]{sourceOf(t, project, "group"), sourceOf(t, project, "group")}
	records := slices.Concat(drafts(t, forms[0], map[string]any{"name": "Pair", "class": "pilates"}),
		drafts(t, forms[1], map[string]any{"name": "Duo", "class": "pilates"}))
	refused, refusal := oneRefused(t, atOnce(t, project, forms, records))
	if refusal.Message != "Pilates has no places left" {
		t.Fatalf("the second group was refused with %q, want its own rule's refusal", refusal.Message)
	}
	landed := map[int]string{0: "Duo", 1: "Pair"}[refused]
	if got, want := stored(t, project, "group"), []string{"name=" + landed + " class=pilates"}; !slices.Equal(got, want) {
		t.Fatalf("the groups are %v, want %v", got, want)
	}
	if got, want := stored(t, project, "booking"), []string{"class=pilates who=" + landed + " 1", "class=pilates who=" + landed + " 2"}; !slices.Equal(got, want) {
		t.Fatalf("the bookings are %v, want %v", got, want)
	}
}

// An import saves its rows in one transaction, each as a form saves a record, so a
// rule before a row's write reads the rows before it and what their rules created:
// the first group books both places of a class through its rule, and the second
// group's own rule, reading the class's bookings, refuses it. Preview's import, in
// memory, skips the same row in the same words and keeps the same records.
func TestAnImportsRulesReadWhatTheRowsBeforeCreated(t *testing.T) {
	file, err := datacsv.Parse([]byte("Name,Class\nPair,pilates\nTrio,pilates\n"))
	if err != nil {
		t.Fatal(err)
	}
	project := projectOf(t, fullClassFiles)
	report := sourceOf(t, project, "group").importRows(file)
	if report.Failed != "" || report.Imported != 1 || report.Details() != "row 3 Pilates has no places left" {
		t.Fatalf("the import reports %d imported, %q failed, problems:\n%s", report.Imported, report.Failed, report.Details())
	}
	want := map[string][]string{
		"group":   {"name=Pair class=pilates"},
		"booking": {"class=pilates who=Pair 1", "class=pilates who=Pair 2"},
	}
	for file, rows := range want {
		if got := stored(t, project, file); !slices.Equal(got, rows) {
			t.Fatalf("after the import the %ss are %v, want %v", file, got, rows)
		}
	}

	var objects []*dataobject.Object
	for _, name := range slices.Sorted(maps.Keys(fullClassFiles)) {
		object, err := dataobject.Parse(name, []byte(fullClassFiles[name]))
		if err != nil {
			t.Fatal(err)
		}
		objects = append(objects, object)
	}
	memory, err := datalogic.NewMemory(objects...)
	if err != nil {
		t.Fatal(err)
	}
	inMemory, _, err := memory.ImportCSV("group", "groups", file)
	if err != nil {
		t.Fatal(err)
	}
	if inMemory.Imported != report.Imported || inMemory.Details() != report.Details() {
		t.Fatalf("Preview's import reports %d imported, problems:\n%s", inMemory.Imported, inMemory.Details())
	}
	for _, object := range objects {
		if got := memoryRows(memory, object); object.File != "class" && !slices.Equal(got, want[object.File]) {
			t.Fatalf("after Preview's import the %ss are %v, want %v", object.File, got, want[object.File])
		}
	}
}

// Two bookings moved at one moment into a class of one place take turns as two new
// ones do: an update's rule reads the class's bookings inside its transaction, so one
// moves and the other is refused, and the class is not over its places.
func TestTwoUpdatesAtOneMomentTakeTurnsThroughTheirRules(t *testing.T) {
	project := classProject(t)
	forms := []*Source[any]{sourceOf(t, project, "booking"), sourceOf(t, project, "booking")}
	for _, who := range []string{"Ada", "Lin"} {
		if got := saved(t, forms[0], map[string]any{"class": "pilates", "who": who}); got != "" {
			t.Fatalf("booking %s into pilates: %s", who, got)
		}
	}
	held, err := forms[0].Store.List()
	if err != nil {
		t.Fatal(err)
	}
	var moved []any
	for _, record := range held {
		record, err := setValues(record, map[string]any{"class": "yoga"})
		if err != nil {
			t.Fatal(err)
		}
		moved = append(moved, record)
	}
	_, refusal := oneRefused(t, atOnce(t, project, forms, moved))
	if refusal.Message != "Yoga is full: it has 1 places" {
		t.Fatalf("the second move was refused with %q", refusal.Message)
	}
	var yoga int
	for _, row := range stored(t, project, "booking") {
		if strings.HasPrefix(row, "class=yoga ") {
			yoga++
		}
	}
	if yoga != 1 {
		t.Fatalf("after two moves into one place the bookings are %v", stored(t, project, "booking"))
	}
}
