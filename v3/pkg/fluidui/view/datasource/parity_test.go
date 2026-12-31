package datasource_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/uitest"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource/internal/after"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource/internal/before"
)

// The parity suite: one object, written by hand as a struct, generated from a data
// file, and made from that file as the program runs. Whichever a person used, the
// database and what a window shows must be the same, or moving from one to the next
// would change what an application does. Every test runs all three.

// noteByHand is the note a person would write.
type noteByHand struct {
	ID    string    `data:"id,key"`
	Title string    `data:"title"`
	Body  string    `data:"body"`
	Done  bool      `data:"done"`
	Tags  []string  `data:"tags"`
	Made  time.Time `data:"made"`
}

// renamedByHand is that note after the changes afterObject makes.
type renamedByHand struct {
	ID      string    `data:"id,key"`
	Heading string    `data:"title"`
	Done    bool      `data:"done"`
	Tags    []string  `data:"tags"`
	Made    time.Time `data:"made"`
	Mood    string    `data:"mood"`
}

// access reaches a store through what every way has in common.
type access struct {
	put  func(values map[string]any) error
	get  func(id string) (map[string]any, error)
	list func(queries ...data.Query) ([]string, error)
}

func accessTo[T any](store *data.Store[T]) access {
	read := func(value T) reflect.Value {
		held := reflect.ValueOf(&value).Elem()
		if held.Kind() == reflect.Interface {
			held = held.Elem()
		}
		return held
	}
	return access{
		put: func(values map[string]any) error {
			row := reflect.New(store.RowType()).Elem()
			for name, value := range values {
				row.FieldByName(name).Set(reflect.ValueOf(value))
			}
			return store.Put(row.Interface().(T))
		},
		get: func(id string) (map[string]any, error) {
			value, err := store.Get(id)
			if err != nil {
				return nil, err
			}
			row := read(value)
			fields := map[string]any{}
			for i := range row.NumField() {
				fields[row.Type().Field(i).Name] = row.Field(i).Interface()
			}
			return fields, nil
		},
		list: func(queries ...data.Query) ([]string, error) {
			found, err := store.List(queries...)
			if err != nil {
				return nil, err
			}
			ids := make([]string, len(found))
			for i, value := range found {
				ids[i] = read(value).FieldByName("ID").String()
			}
			return ids, nil
		},
	}
}

func openAs[T any](t *testing.T, db *data.DB) access {
	t.Helper()
	store, err := data.OpenTable[T](db, "note")
	must(t, err)
	return accessTo(store)
}

func openMade(t *testing.T, db *data.DB, object *dataobject.Object) access {
	t.Helper()
	shape, err := object.StructType()
	must(t, err)
	store, err := data.OpenType(db, object.Table, shape)
	must(t, err)
	return accessTo(store)
}

type way struct {
	name          string
	before, after func(*testing.T, *data.DB) access
}

func ways() []way {
	return []way{
		{"hand-written", openAs[noteByHand], openAs[renamedByHand]},
		{"generated", openAs[before.Note], openAs[after.Note]},
		{"dev-time", func(t *testing.T, db *data.DB) access { return openMade(t, db, beforeObject(t)) },
			func(t *testing.T, db *data.DB) access { return openMade(t, db, afterObject(t)) }},
	}
}

func must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func database(t *testing.T, path string) *data.DB {
	t.Helper()
	db, err := data.OpenFile(path)
	must(t, err)
	t.Cleanup(func() { db.Close() })
	return db
}

// schema is what the database holds about an object, written out.
func schema(t *testing.T, path string) string {
	t.Helper()
	pool, err := sql.Open("sqlite", "file:"+path)
	must(t, err)
	defer pool.Close()
	var out strings.Builder
	dump := func(query string) {
		rows, err := pool.Query(query)
		must(t, err)
		defer rows.Close()
		columns, err := rows.Columns()
		must(t, err)
		held := make([]any, len(columns))
		targets := make([]any, len(columns))
		for i := range held {
			targets[i] = &held[i]
		}
		for rows.Next() {
			must(t, rows.Scan(targets...))
			fmt.Fprintln(&out, held...)
		}
		must(t, rows.Err())
	}
	dump(`SELECT "object", "id", "name", "column", "kind", "type", "key", "retired", "former" FROM _wails_fields ORDER BY "id"`)
	dump(`SELECT "name", "type", "notnull", "dflt_value", "pk" FROM pragma_table_info('note') ORDER BY "name"`)
	return out.String()
}

func TestTheSchemaIsTheSameEveryWay(t *testing.T) {
	var first string
	for _, w := range ways() {
		path := filepath.Join(t.TempDir(), "test.db")
		db := database(t, path)
		w.before(t, db)
		must(t, db.Close())
		got := schema(t, path)
		if !strings.Contains(got, "note title Title title text string") {
			t.Fatalf("%s:\n%s", w.name, got)
		}
		if first == "" {
			first = got
		} else if got != first {
			t.Fatalf("%s differs:\n%s\nfrom:\n%s", w.name, got, first)
		}
	}
}

func fullNote() map[string]any {
	return map[string]any{"ID": "a", "Title": "Hello", "Body": "World", "Done": true, "Tags": []string{"x", "y"},
		"Made": time.Date(2026, 11, 5, 9, 30, 0, 0, time.UTC)}
}

// Any way can read what any way wrote, field for field, because they are one table.
func TestReadAndWriteAreTheSameEveryWay(t *testing.T) {
	for _, writer := range ways() {
		for _, reader := range ways() {
			t.Run(writer.name+" to "+reader.name, func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "test.db")
				db := database(t, path)
				must(t, writer.before(t, db).put(fullNote()))
				must(t, db.Close())
				db = database(t, path)
				got, err := reader.before(t, db).get("a")
				must(t, err)
				for name, want := range fullNote() {
					if name == "Made" {
						if !got[name].(time.Time).Equal(want.(time.Time)) {
							t.Fatal(got[name])
						}
						continue
					}
					if !reflect.DeepEqual(got[name], want) {
						t.Fatalf("%s: %#v", name, got[name])
					}
				}
			})
		}
	}
}

func TestQueriesAreTheSameEveryWay(t *testing.T) {
	var first []string
	for _, w := range ways() {
		db := database(t, filepath.Join(t.TempDir(), "test.db"))
		store := w.before(t, db)
		for _, note := range []map[string]any{{"ID": "a", "Title": "Beta", "Done": true}, {"ID": "b", "Title": "alpha"}, {"ID": "c", "Title": "Gamma", "Done": true}} {
			must(t, store.put(note))
		}
		found, err := store.list(data.Where("Done", "=", true), data.OrderBy("-Title"), data.Limit(1))
		must(t, err)
		all, err := store.list(data.OrderBy("Title"))
		must(t, err)
		got := append(found, all...)
		if first == nil {
			first = got
		} else if !slices.Equal(got, first) {
			t.Fatalf("%s: %v, and %v before it", w.name, got, first)
		}
	}
	if !slices.Equal(first, []string{"c", "b", "a", "c"}) {
		t.Fatal(first)
	}
}

// A rename keeps the values, the old name fails with the new one, and a field that
// goes leaves its column. A file ahead of the build gets there the same way, and the
// generated struct finds the table as a dev-time type left it.
func TestARenameIsTheSameEveryWay(t *testing.T) {
	var first string
	for _, w := range ways() {
		path := filepath.Join(t.TempDir(), "test.db")
		db := database(t, path)
		must(t, w.before(t, db).put(fullNote()))
		must(t, db.Close())
		db = database(t, path)
		renamed := w.after(t, db)
		got, err := renamed.get("a")
		must(t, err)
		if got["Heading"] != "Hello" || got["Mood"] != "" || !got["Done"].(bool) {
			t.Fatalf("%s: %#v", w.name, got)
		}
		if _, present := got["Title"]; present {
			t.Fatal(w.name, got)
		}
		_, err = renamed.list(data.OrderBy("Title"))
		var failure *data.SchemaError
		if !errors.As(err, &failure) || !strings.Contains(failure.Problem, "called Heading now") {
			t.Fatalf("%s: %v", w.name, err)
		}
		must(t, db.Close())
		dump := schema(t, path)
		if !strings.Contains(dump, `note title Heading title text string 1 0`) && !strings.Contains(dump, `Heading`) {
			t.Fatal(dump)
		}
		for _, want := range []string{`["Title"]`, "note body Body body text string 0 1"} {
			if !strings.Contains(dump, want) {
				t.Fatalf("%s: no %s in\n%s", w.name, want, dump)
			}
		}
		if first == "" {
			first = dump
		} else if dump != first {
			t.Fatalf("%s differs:\n%s\nfrom:\n%s", w.name, dump, first)
		}
	}
}

// A hop between the ways is what development is: the file moves ahead on a dev-time
// type, and the rebuild lands on the same table.
func TestADevTimeTypeLeavesATableTheNextBuildCanUse(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	db := database(t, path)
	must(t, openAs[before.Note](t, db).put(fullNote()))
	must(t, db.Close())
	db = database(t, path)
	made := openMade(t, db, afterObject(t))
	must(t, made.put(map[string]any{"ID": "b", "Heading": "New", "Mood": "fine"}))
	must(t, db.Close())
	db = database(t, path)
	built := openAs[after.Note](t, db)
	if got, err := built.get("a"); err != nil || got["Heading"] != "Hello" {
		t.Fatal(got, err)
	}
	if got, err := built.get("b"); err != nil || got["Mood"] != "fine" {
		t.Fatal(got, err)
	}
}

const parityView = `{"version": 1, "requires": ["wails.native-views/1"], "windows": [{"id": "main", "width": 600, "height": 560, "root": {"id": "root", "type": "page", "children": [
	{"id": "data", "type": "data-source", "props": {"object": "note", "name": "notes", "order": "title"}},
	{"id": "list", "type": "list", "props": {"rowKey": "id"}, "style": {"height": "180px"},
	 "bindings": {"rows": {"source": "notes.rows", "mode": "oneWay"}, "selected": {"source": "notes.current", "mode": "twoWay"}},
	 "children": [{"id": "row-box", "type": "row", "children": [
		{"id": "row", "type": "text", "props": {"text": "{row.title}"}},
		{"id": "row-remove", "type": "button", "props": {"label": "Remove"}, "events": {"click": "notes.remove"}}
	 ]}]},
	{"id": "form", "type": "form", "events": {"submit": "notes.save"}, "children": [
		{"id": "title", "type": "input", "props": {"label": "Title"}, "bindings": {"value": {"source": "notes.current.title", "mode": "twoWay"}}},
		{"id": "done", "type": "checkbox", "props": {"label": "Done"}, "bindings": {"checked": {"source": "notes.current.done", "mode": "twoWay"}}},
		{"id": "save", "type": "button", "props": {"label": "Save", "buttonType": "submit"}}
	]},
	{"id": "new", "type": "button", "props": {"label": "New"}, "events": {"click": "notes.new"}},
	{"id": "delete", "type": "button", "props": {"label": "Delete"}, "events": {"click": "notes.delete"}}
]}}]}`

// window is a view in a real UI, driven by real input.
type window struct {
	t    *testing.T
	host *fluidui.UI
	app  uitest.App
}

func show(t *testing.T, v *view.View) *window {
	t.Helper()
	host := fluidui.NewUI()
	renderer, err := testrender.New(600, 560, 1, fluidui.NeutralLight())
	must(t, err)
	t.Cleanup(func() { renderer.Close() })
	t.Cleanup(host.Close)
	host.MeasureWidget = renderer.MeasureWidget
	host.Viewport = fluidui.Rect{W: 600, H: 560}
	must(t, host.AddTree(fluidui.FlexColumn(v.Element("shown")).ID("page").Size(600, 560)))
	settle := func() error {
		for range 3 {
			host.Flush()
			if err := host.Layout(host.Viewport); err != nil {
				return err
			}
			host.Update(0)
		}
		return nil
	}
	must(t, settle())
	return &window{t, host, uitest.App{Driver: uitest.Headless{UI: host, Settle: settle}}}
}

func (w *window) settle() {
	w.t.Helper()
	must(w.t, w.step())
}

func (w *window) step() error {
	_, err := w.app.Driver.Snapshot(context.Background())
	return err
}

// until waits for a change that an action makes off the UI thread.
func (w *window) until(what string, done func() bool) {
	w.t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !done() {
		if time.Now().After(deadline) {
			w.t.Fatalf("timed out waiting for %s: rows %v, title %q", what, w.rows(), w.value("title"))
		}
		w.settle()
		time.Sleep(time.Millisecond)
	}
}

func control(id string) string { return viewdoc.WidgetID(id) + "::control" }

func (w *window) press(id string) {
	w.t.Helper()
	for _, candidate := range []string{control(id), viewdoc.WidgetID(id)} {
		if _, found := w.host.Lookup(candidate); found {
			w.reveal(candidate)
			must(w.t, w.app.Press(context.Background(), candidate))
			// What the button queued lands before the next step, as it does between
			// a person's clicks. Typing straight after New would otherwise race it.
			if !fluidui.SettleKeeps(uihost.Key{}, 10*time.Second) {
				w.t.Fatalf("%s's action did not finish", id)
			}
			w.settle()
			return
		}
	}
	w.t.Fatalf("no widget %s", id)
}

func (w *window) typeInto(id, text string) {
	w.t.Helper()
	w.reveal(control(id))
	must(w.t, w.app.Type(context.Background(), control(id), text))
}

// reveal scrolls the window, as a person would, until a widget is in it. A click
// below the window's edge reaches nothing, which would pass for a button that does
// nothing: the stock view is taller than the window it is tested in.
func (w *window) reveal(id string) {
	w.t.Helper()
	var bounds fluidui.Rect
	for range 40 {
		found, err := w.app.Find(context.Background(), id)
		must(w.t, err)
		bounds = found.Bounds
		shown := w.host.Viewport
		delta := 0.
		switch {
		case bounds.Y < shown.Y:
			delta = -72
		case bounds.Y+bounds.H > shown.Y+shown.H:
			delta = 72
		default:
			return
		}
		must(w.t, w.app.Driver.Input(context.Background(), automation.InputEvent{Type: "scroll", X: shown.X + shown.W/2, Y: shown.Y + shown.H/2, DeltaY: delta}))
		w.settle()
	}
	w.t.Fatalf("%s stays out of the window, at %+v", id, bounds)
}

func (w *window) value(id string) string {
	if control, found := w.host.Lookup(control(id)); found {
		return control.Text
	}
	return ""
}

func (w *window) rowWidget(slot int) *fluidui.Widget {
	found, _ := w.host.Lookup(fmt.Sprintf("%s::rows:row:%d:%s", viewdoc.WidgetID("list"), slot, viewdoc.WidgetID("row")))
	return found
}

func (w *window) rows() []string {
	shown := []string{}
	for slot := 0; ; slot++ {
		row := w.rowWidget(slot)
		if row == nil {
			break
		}
		if w.host.Visible(row.ID) {
			shown = append(shown, row.Text)
		}
	}
	slices.Sort(shown)
	return shown
}

func (w *window) showing(rows ...string) func() bool {
	return func() bool { return slices.Equal(w.rows(), rows) }
}

// session uses a window as a person would, and writes down what it saw.
func session(t *testing.T, v *view.View, stored func() []string) string {
	t.Helper()
	w := show(t, v)
	var seen strings.Builder
	note := func(step string) {
		fmt.Fprintf(&seen, "%s: rows %v, title %q, stored %v\n", step, w.rows(), w.value("title"), stored())
	}
	note("open")

	w.typeInto("title", "Beta")
	w.press("save")
	w.until("the first save", w.showing("Beta"))
	note("saved")

	w.press("new")
	w.until("a new record", func() bool { return w.value("title") == "" })
	w.typeInto("title", "Alpha")
	w.press("save")
	w.until("the second save", w.showing("Alpha", "Beta"))
	note("saved another")

	row := -1
	for slot := range 8 {
		if found := w.rowWidget(slot); found != nil && found.Text == "Beta" {
			row = slot
		}
	}
	if row < 0 {
		t.Fatal("no row shows Beta")
	}
	must(t, w.app.Press(context.Background(), w.rowWidget(row).ID))
	w.until("the row to reach the form", func() bool { return w.value("title") == "Beta" })
	note("chose a row")

	w.typeInto("title", "Gamma") // focus selects what is there
	w.press("save")
	w.until("the edit", w.showing("Alpha", "Gamma"))
	note("edited")

	w.press("delete")
	w.until("the delete", w.showing("Alpha"))
	w.until("the form to empty", func() bool { return w.value("title") == "" })
	note("deleted")

	w.press("new")
	w.typeInto("title", "Gone")
	w.press("save")
	w.until("the save before removing", w.showing("Alpha", "Gone"))
	row = -1
	for slot := range 8 {
		if found := w.rowWidget(slot); found != nil && found.Text == "Gone" {
			row = slot
		}
	}
	if row < 0 {
		t.Fatal("no row shows Gone")
	}
	remove := fmt.Sprintf("%s::rows:row:%d:%s", viewdoc.WidgetID("list"), row, viewdoc.WidgetID("row-remove"))
	must(t, w.app.Press(context.Background(), remove))
	w.until("the row's own button", w.showing("Alpha"))
	w.until("the form to empty", func() bool { return w.value("title") == "" })
	note("removed from its row")
	return seen.String()
}

func filesWith(view string, objects ...*dataobject.Object) fstest.MapFS {
	files := fstest.MapFS{"notes.view.json": {Data: []byte(view)}}
	for _, object := range objects {
		content, err := dataobject.Marshal(object)
		if err != nil {
			panic(err)
		}
		files["data/"+object.File+dataobject.Extension] = &fstest.MapFile{Data: content}
	}
	return files
}

func titlesOf[T any](t *testing.T, store *data.Store[T]) func() []string {
	return func() []string {
		found, err := store.List(data.OrderBy("Title"))
		must(t, err)
		titles := make([]string, len(found))
		for i, value := range found {
			held := reflect.ValueOf(&value).Elem()
			if held.Kind() == reflect.Interface {
				held = held.Elem()
			}
			titles[i] = held.FieldByName("Title").String()
		}
		return titles
	}
}

// The same view, with the same data-source node in it, on a model written in Go, a
// generated struct and a type made from the file. Nothing in the view changes.
func TestAWindowIsTheSameEveryWay(t *testing.T) {
	sessions := map[string]func(*testing.T, *data.DB) string{
		"hand-written model": func(t *testing.T, db *data.DB) string {
			notes, err := data.OpenTable[noteByHand](db, "note")
			must(t, err)
			all, err := notes.Rows(data.OrderBy("Title"))
			must(t, err)
			current := fluidui.NewProperty(notes.Draft())
			b := view.NewBindings()
			view.BindRows(b, "notes.rows", all)
			view.BindStruct(b, "notes.current", current)
			b.Action("notes.new", func() error {
				current.Set(notes.Draft())
				return nil
			})
			b.ActionWith("notes.save", fluidui.With[noteByHand](current, notes.Put))
			b.ActionWith("notes.delete", fluidui.With[noteByHand](current, notes.Delete))
			view.ActionOf(b, "notes.remove", notes.Delete)
			v, err := view.LoadView(filesWith(parityView), "notes.view.json", b)
			must(t, err)
			return session(t, v, titlesOf(t, notes))
		},
		"datasource in Go": func(t *testing.T, db *data.DB) string {
			notes, err := data.OpenTable[noteByHand](db, "note")
			must(t, err)
			source, err := datasource.New(notes, data.OrderBy("Title"))
			must(t, err)
			b := view.NewBindings()
			datasource.Bind(b, "notes", source)
			v, err := view.LoadView(filesWith(parityView), "notes.view.json", b)
			must(t, err)
			return session(t, v, titlesOf(t, notes))
		},
		"generated struct": func(t *testing.T, db *data.DB) string {
			b := view.NewBindings()
			project := datasource.Open(b, "parity", db)
			datasource.Define[before.Note](project, "note", "note")
			project.Connect("notes", "note", datasource.Options{Order: []string{"title"}})
			v, err := view.LoadView(filesWith(parityView, beforeObject(t)), "notes.view.json", b)
			must(t, err)
			notes, err := data.OpenTable[before.Note](db, "note")
			must(t, err)
			return session(t, v, titlesOf(t, notes))
		},
		"dev-time type": func(t *testing.T, db *data.DB) string {
			b := view.NewBindings()
			datasource.Open(b, "parity", db)
			v, err := view.LoadView(filesWith(parityView, beforeObject(t)), "notes.view.json", b)
			must(t, err)
			shape, err := beforeObject(t).StructType()
			must(t, err)
			notes, err := data.OpenType(db, "note", shape)
			must(t, err)
			return session(t, v, titlesOf(t, notes))
		},
	}
	var first, firstName string
	for _, name := range []string{"generated struct", "hand-written model", "datasource in Go", "dev-time type"} {
		t.Run(name, func(t *testing.T) {
			got := sessions[name](t, database(t, filepath.Join(t.TempDir(), "test.db")))
			if !strings.Contains(got, `deleted: rows [Alpha], title "", stored [Alpha]`) || !strings.Contains(got, "removed from its row: rows [Alpha]") {
				t.Fatalf("the session went wrong:\n%s", got)
			}
			if first == "" {
				first, firstName = got, name
			} else if got != first {
				t.Fatalf("differs from %s:\n%s\nfrom:\n%s", firstName, got, first)
			}
		})
	}
}
