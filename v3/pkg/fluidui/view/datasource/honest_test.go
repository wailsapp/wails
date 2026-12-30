package datasource_test

import (
	"bytes"
	"errors"
	"go/build"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource/internal/before"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource/internal/hooked"
)

func generatedProject(t *testing.T) (*view.Bindings, *datasource.Project, *data.DB) {
	t.Helper()
	db := database(t, filepath.Join(t.TempDir(), "test.db"))
	b := view.NewBindings()
	project := datasource.Open(b, "honest", db)
	datasource.Define[before.Note](project, "note", "note")
	project.Connect("notes", "note", datasource.Options{Order: []string{"title"}})
	return b, project, db
}

func messages(found []view.Diagnostic) string {
	var all []string
	for _, diagnostic := range found {
		all = append(all, diagnostic.String())
	}
	return strings.Join(all, "; ")
}

// logged collects what a test logs.
func logged(t *testing.T) *bytes.Buffer {
	t.Helper()
	var out bytes.Buffer
	log.SetOutput(&out)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	return &out
}

func TestAProductionBuildRefusesToGuess(t *testing.T) {
	for name, test := range map[string]struct {
		files   fstest.MapFS
		sources []view.DataSource
		want    string
	}{
		"no generated file": {filesWith(parityView, beforeObject(t), namedObject("memo")), nil,
			"no struct for memo.data.json, because memo_gen.go was not there"},
		"stale generated file": {filesWith(parityView, afterObject(t)), nil,
			"note_gen.go is stale"},
		"a data file that has gone": {filesWith(parityView), nil,
			"has no such file: run wails3 edit sync"},
		"a node the build has not seen": {filesWith(parityView, beforeObject(t)), []view.DataSource{{Node: "other", Name: "others", Object: "note"}},
			"does not have data-source others"},
		"a node changed since the build": {filesWith(parityView, beforeObject(t)), []view.DataSource{{Node: "data", Name: "notes", Object: "note", Order: []string{"-title"}}},
			"does not have data-source notes"},
		"a file that cannot be read": {fstest.MapFS{"data/note.data.json": {Data: []byte(`{"version": 1, "nmae": "x"}`)}}, nil,
			"nmae"},
	} {
		t.Run(name, func(t *testing.T) {
			_, project, _ := generatedProject(t)
			found := messages(project.Prepare(test.files, ".", test.sources, true))
			if !strings.Contains(found, test.want) {
				t.Fatalf("want %q, got %q", test.want, found)
			}
		})
	}
}

func namedObject(file string) *dataobject.Object { return dataobject.New(file) }

func TestAProductionBuildOfTheRightFilesStarts(t *testing.T) {
	_, project, _ := generatedProject(t)
	files := filesWith(parityView, beforeObject(t))
	sources := []view.DataSource{{Node: "data", Name: "notes", Object: "note", Order: []string{"title"}}}
	if found := project.Prepare(files, ".", sources, true); len(found) != 0 {
		t.Fatal(messages(found))
	}
}

func TestADataFileThatIsWrongIsReported(t *testing.T) {
	t.Run("two objects with one name", func(t *testing.T) {
		_, project, _ := generatedProject(t)
		other := beforeObject(t)
		other.File, other.Table = "memo", "memo"
		found := messages(project.Prepare(filesWith(parityView, beforeObject(t), other), ".", nil, false))
		if !strings.Contains(found, "both define Note") {
			t.Fatal(found)
		}
	})
	t.Run("a field ID collision", func(t *testing.T) {
		_, project, _ := generatedProject(t)
		broken := beforeObject(t)
		broken.Fields[2].ID = "TITLE"
		found := messages(project.Prepare(filesWith(parityView, broken), ".", nil, false))
		if !strings.Contains(found, "the same ID") {
			t.Fatal(found)
		}
	})
	t.Run("an object nobody defined", func(t *testing.T) {
		b := view.NewBindings()
		datasource.Open(b, "honest", database(t, filepath.Join(t.TempDir(), "test.db")))
		_, err := view.LoadView(filesWith(parityView), "notes.view.json", b)
		if err == nil || !strings.Contains(err.Error(), `no object "note"`) {
			t.Fatal(err)
		}
	})
	t.Run("an order that is no field", func(t *testing.T) {
		b, _, _ := generatedProject(t)
		_, err := view.LoadView(filesWith(strings.Replace(parityView, `"order": "title"`, `"order": "nope"`, 1), beforeObject(t)), "notes.view.json", b)
		if err == nil || !strings.Contains(err.Error(), "order names nope") {
			t.Fatal(err)
		}
	})
}

// A view with data, in a build with no Go for it, says what to do.
func TestDataWithNoGeneratedCodeIsReported(t *testing.T) {
	_, err := view.LoadView(filesWith(parityView, beforeObject(t)), "notes.view.json", view.NewBindings())
	if err == nil || !strings.Contains(err.Error(), "wails3 edit sync") {
		t.Fatal(err)
	}
}

// Real production build: the tag decides, not an argument.
func TestTheProductionTagRefusesAStaleStruct(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the go tool")
	}
	tags := "production"
	if !build.Default.CgoEnabled {
		tags += ",purego" // a build without cgo needs the purego backend
	}
	output, err := exec.Command("go", "test", "-tags", tags, "-run", "TestProductionTag", ".").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
}

// A file ahead of the build runs on a type made from it, the new field and all, and
// the row that was there is there.
func TestAFileAheadOfTheBuildShowsItsFieldsWithNoRebuild(t *testing.T) {
	out := logged(t)
	b, _, db := generatedProject(t)
	notes, err := data.OpenTable[before.Note](db, "note")
	must(t, err)
	must(t, notes.Put(before.Note{ID: "a", Title: "Written by the build"}))

	changed := strings.NewReplacer(`{row.title}`, `{row.heading} ({row.mood})`, `notes.current.title`, `notes.current.heading`,
		`"order": "title"`, `"order": "heading"`).Replace(parityView)
	changed = strings.Replace(changed, `{"id": "save",`, `{"id": "mood", "type": "input", "props": {"label": "Mood"}, "bindings": {"value": {"source": "notes.current.mood", "mode": "twoWay"}}},
		{"id": "save",`, 1)
	files := filesWith(changed, afterObject(t))
	v, err := view.LoadView(files, "notes.view.json", b)
	must(t, err)
	if !strings.Contains(out.String(), "ahead of this build") {
		t.Fatalf("nothing said so: %q", out.String())
	}
	w := show(t, v)
	w.until("the row", w.showing("Written by the build ()"))
	w.typeInto("title", "New")
	w.typeInto("mood", "fine")
	w.press("save")
	w.until("the new row", w.showing("New (fine)", "Written by the build ()"))

	// The column is real, and the build's own struct would find it.
	shape, err := afterObject(t).StructType()
	must(t, err)
	store, err := data.OpenType(db, "note", shape)
	must(t, err)
	found, err := store.List(data.Where("Mood", "=", "fine"))
	must(t, err)
	if len(found) != 1 {
		t.Fatal(found)
	}
}

// The same Bindings loading again after the file changes is a reload.
func TestAReloadMovesToTheNewShapeAndKeepsTheRecord(t *testing.T) {
	logged(t)
	b, _, _ := generatedProject(t)
	files := filesWith(parityView, beforeObject(t))
	first, err := view.LoadView(files, "notes.view.json", b)
	must(t, err)
	w := show(t, first)
	w.typeInto("title", "Typed, not saved")
	w.settle()

	changed := strings.ReplaceAll(strings.ReplaceAll(parityView, "notes.current.title", "notes.current.heading"), "{row.title}", "{row.heading}")
	changed = strings.Replace(changed, `"order": "title"`, `"order": "heading"`, 1)
	second, err := view.LoadView(filesWith(changed, afterObject(t)), "notes.view.json", b)
	must(t, err)
	next := show(t, second)
	next.until("the typed text", func() bool { return next.value("title") == "Typed, not saved" })

	back, err := view.LoadView(filesWith(parityView, beforeObject(t)), "notes.view.json", b)
	must(t, err)
	again := show(t, back)
	again.until("the typed text after coming back", func() bool { return again.value("title") == "Typed, not saved" })
	again.press("save")
	again.until("the row", again.showing("Typed, not saved"))
}

func TestABuildCaughtUpWithTheFileRunsOnItsOwnStruct(t *testing.T) {
	out := logged(t)
	b, project, _ := generatedProject(t)
	must(t, firstError(project.Prepare(filesWith(parityView, beforeObject(t)), ".", nil, false)))
	if strings.Contains(out.String(), "ahead") {
		t.Fatal(out.String())
	}
	_, err := view.LoadView(filesWith(parityView, beforeObject(t)), "notes.view.json", b)
	must(t, err)
}

func firstError(found []view.Diagnostic) error {
	for _, diagnostic := range found {
		if !diagnostic.Warning {
			return errors.New(diagnostic.String())
		}
	}
	return nil
}

func TestHooksRunOnTheGeneratedStructAndTheLossIsSaid(t *testing.T) {
	db := database(t, filepath.Join(t.TempDir(), "test.db"))
	notes, err := data.OpenTable[hooked.Note](db, "note")
	must(t, err)
	source, err := datasource.New(notes)
	must(t, err)
	if err := source.Save(hooked.Note{}); err == nil || !strings.Contains(err.Error(), "needs a title") {
		t.Fatal(err)
	}
	source.Current.Set(hooked.Note{Title: "One"})
	must(t, source.Save(source.Current.Get()))
	if saved := source.Current.Get(); saved.Stamp != "stamped" || saved.ID == "" {
		t.Fatal("the form did not get what was stored:", saved)
	}

	out := logged(t)
	b := view.NewBindings()
	project := datasource.Open(b, "honest", database(t, filepath.Join(t.TempDir(), "other.db")))
	datasource.Define[hooked.Note](project, "note", "note")
	ahead := hookedObject(t)
	if _, _, err := ahead.AddField("Mood", "string"); err != nil {
		t.Fatal(err)
	}
	must(t, firstError(project.Prepare(filesWith(parityView, ahead), ".", nil, false)))
	if !strings.Contains(out.String(), "BeforeSave will not run until then") {
		t.Fatal(out.String())
	}
}

// Go first: a Source does what a data-source does, in a tree built by hand.
func TestASourceWorksInPlainGo(t *testing.T) {
	db := database(t, filepath.Join(t.TempDir(), "test.db"))
	notes, err := data.OpenTable[noteByHand](db, "note")
	must(t, err)
	source, err := datasource.New(notes, data.OrderBy("Title"))
	must(t, err)
	title := fluidui.FieldOf[noteByHand, string](source.Current, func(n *noteByHand) *string { return &n.Title })
	host := fluidui.NewUI()
	renderer, err := testrender.New(400, 300, 1, fluidui.NeutralLight())
	must(t, err)
	defer renderer.Close()
	defer host.Close()
	host.MeasureWidget = renderer.MeasureWidget
	host.Viewport = fluidui.Rect{W: 400, H: 300}
	must(t, host.AddTree(fluidui.FlexColumn(
		fluidui.List[noteByHand](source.Rows, func(n noteByHand) fluidui.Element { return fluidui.Text(n.Title).ID("title") }).ID("notes").Key(notes.Key).Select(source.Current).Element,
		fluidui.FormOf[noteByHand](source.Current, source.Save, fluidui.Input().ID("title").BindValue(title), fluidui.Button("Save").ID("save")).ID("note"),
		fluidui.Button("Delete").ID("delete").DoWith(fluidui.With[noteByHand](source.Current, source.Delete)),
	).ID("page")))
	title.Set("By hand")
	must(t, source.Save(source.Current.Get()))
	if rows := source.Rows.Get(); len(rows) != 1 || rows[0].Title != "By hand" {
		t.Fatal(rows)
	}
	must(t, source.Delete(source.Current.Get()))
	if rows := source.Rows.Get(); len(rows) != 0 {
		t.Fatal(rows)
	}
	must(t, source.NewRecord())
	if source.Current.Get().ID == "" {
		t.Fatal("no new record")
	}
}

// Two views can share a source, and share the rows.
func TestTwoViewsShareASource(t *testing.T) {
	b, _, _ := generatedProject(t)
	files := filesWith(parityView, beforeObject(t))
	files["other.view.json"] = &fstest.MapFile{Data: []byte(parityView)}
	one, err := view.LoadView(files, "notes.view.json", b)
	must(t, err)
	two, err := view.LoadView(files, "other.view.json", b)
	must(t, err)
	w := show(t, one)
	w.typeInto("title", "Shared")
	w.press("save")
	w.until("the row", w.showing("Shared"))
	other := show(t, two)
	other.until("the row in the other view", other.showing("Shared"))
}
