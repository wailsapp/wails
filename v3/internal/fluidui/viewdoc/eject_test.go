package viewdoc

import (
	"encoding/json"
	"go/format"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

const ejectView = `{"id": "root", "type": "page", "props": {"padding": "16px"}, "children": [
  {"id": "title", "type": "input", "props": {"label": "Title", "placeholder": "Untitled"}, "bindings": {"value": {"source": "notes.current.title", "mode": "twoWay"}}},
  {"id": "save", "type": "button", "props": {"label": "Save"}, "events": {"click": "notes.save"}},
  {"id": "store", "type": "button", "props": {"label": "Store", "variant": "outline"}, "events": {"click": "notes.store"}, "with": {"click": "notes.current"}},
  {"id": "chart", "type": "go-element", "props": {"slot": "notes.chart"}},
  {"id": "list", "type": "list", "props": {"rowKey": "id"},
   "bindings": {"rows": {"source": "notes.items", "mode": "oneWay"}, "selected": {"source": "notes.current", "mode": "twoWay"}},
   "events": {"click": "notes.open"},
   "children": [{"id": "row", "type": "row", "children": [
     {"id": "t", "type": "text", "props": {"text": "{row.title} ({row.words})"}},
     {"id": "del", "type": "button", "props": {"label": "Delete"}, "events": {"click": "notes.remove"}}
   ]}]},
  {"id": "note", "type": "text", "props": {"text": "Centred and quiet", "align": "center", "muted": true}},
  {"id": "end", "type": "text", "props": {"text": "At the end", "align": "right"}},
  {"id": "weird", "type": "chart"}
]}`

func ejectFixture() EjectTypes {
	return EjectTypes{
		Properties: map[string]string{"notes.current": "Note", "notes.items": "[]Note", "notes.current.title": "string"},
		Fields:     map[string]map[string]string{"Note": {"id": "ID", "title": "Title", "words": "Words"}},
		ActionArgs: map[string]string{"notes.remove": "Note", "notes.store": "Note", "notes.open": "Note"},
		Snapshots:  map[string]bool{"notes.save": true},
	}
}

// A row action that takes nothing is called without the row, as the view calls it.
func TestEjectCallsARowActionThatTakesNothing(t *testing.T) {
	var root Node
	if err := json.Unmarshal([]byte(ejectView), &root); err != nil {
		t.Fatal(err)
	}
	types := ejectFixture()
	delete(types.ActionArgs, "notes.open")
	code, _, err := Eject(&Window{Root: &root}, "notes.view.json", "views", "Notes", types)
	if err != nil {
		t.Fatal(err)
	}
	if code, err = format.Source(code); err != nil {
		t.Fatal(err)
	}
	if want := `OnRow(func(Note) error { return notes.Open() })`; !strings.Contains(string(code), want) {
		t.Fatalf("no %s in:\n%s", want, code)
	}
}

func TestEjectWritesTheGoAPerson(t *testing.T) {
	var root Node
	if err := json.Unmarshal([]byte(ejectView), &root); err != nil {
		t.Fatal(err)
	}
	code, notes, err := Eject(&Window{Root: &root}, "notes.view.json", "views", "Notes", ejectFixture())
	if err != nil {
		t.Fatal(err)
	}
	if code, err = format.Source(code); err != nil {
		t.Fatal(err)
	}
	text := string(code)
	if _, err := parser.ParseFile(token.NewFileSet(), "notes_view.go", code, 0); err != nil {
		t.Fatalf("%v\n%s", err, text)
	}
	for _, want := range []string{
		`func NotesView(notes *Notes) fluidui.Element {`,
		`fluidui.Field(fluidui.Input().ID("title").Placeholder("Untitled").BindValue(fluidui.FieldOf[Note, string](&notes.Current, func(value *Note) *string { return &value.Title }))).ID("title-field").Label("Title")`,
		`fluidui.Button("Save").ID("save").DoWith(notes.Save())`,
		`fluidui.Button("Store").ID("store").Variant(fluidui.Outline).DoWith(fluidui.With[Note](&notes.Current, notes.Store))`,
		`notes.Chart()`,
		`fluidui.List(&notes.Items, func(row Note) fluidui.Element {`,
		`}).ID("list")`,
		`fluidui.Text(fmt.Sprintf("%v (%v)", row.Title, row.Words)).ID("t")`,
		`fluidui.Button("Delete").ID("del").Do(func() error { return notes.Remove(row) })`,
		`Key(func(row Note) string { return row.ID })`,
		`Select(&notes.Current)`,
		`OnRow(notes.Open)`,
		`/* TODO: weird has no one Go form`,
		`fluidui.Text("Centred and quiet").ID("note").TextAlign(fluidui.TextAlignCenter).Tone(fluidui.ToneMuted)`,
		`fluidui.Text("At the end").ID("end").TextAlign(fluidui.TextAlignEnd)`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %s in\n%s", want, text)
		}
	}
	// A person owns this file now, so nothing may call it generated.
	if strings.Contains(text, "Code generated") || strings.Contains(text, "PEIDIWCH") {
		t.Errorf("ejected code says it is generated:\n%s", text)
	}
	if len(notes) != 1 || notes[0].NodeID != "weird" {
		t.Errorf("notes %+v", notes)
	}
}

func TestEjectCoversEveryComponent(t *testing.T) {
	for _, spec := range Components() {
		if !spec.Runtime || spec.Type == "page" {
			continue
		}
		node, err := NewNode(spec.Type, "n")
		if err != nil {
			t.Fatal(err)
		}
		code, _, err := Eject(&Window{Root: &Node{ID: "root", Type: "page", Children: []*Node{node}}}, "a.view.json", "views", "A", EjectTypes{})
		if err != nil {
			t.Fatalf("%s: %v", spec.Type, err)
		}
		if _, err := parser.ParseFile(token.NewFileSet(), "a.go", code, 0); err != nil {
			t.Fatalf("%s: %v\n%s", spec.Type, err, code)
		}
	}
}

func TestEjectSaysATextWillStartEmpty(t *testing.T) {
	var root Node
	if err := json.Unmarshal([]byte(`{"id": "root", "type": "page", "children": [
	  {"id": "t", "type": "text", "props": {"text": "Waiting"}, "bindings": {"text": {"source": "notes.status", "mode": "oneWay"}}}
	]}`), &root); err != nil {
		t.Fatal(err)
	}
	_, notes, err := Eject(&Window{Root: &root}, "notes.view.json", "views", "Notes", ejectFixture())
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || !strings.Contains(notes[0].Message, `showed "Waiting"`) {
		t.Fatalf("notes = %+v", notes)
	}
}

func TestEjectBindsPicturesAndStats(t *testing.T) {
	var root Node
	if err := json.Unmarshal([]byte(`{"id": "root", "type": "page", "children": [
	  {"id": "photo", "type": "image", "props": {"src": "pics/first.jpg", "fit": "contain", "rounded": true},
	   "style": {"width": "320px"}, "bindings": {"src": {"source": "notes.current.picture", "mode": "oneWay"}}},
	  {"id": "sales", "type": "stat", "props": {"label": "Sales", "value": "0"},
	   "bindings": {"value": {"source": "notes.total", "mode": "oneWay"}, "delta": {"source": "notes.change", "mode": "oneWay"}}},
	  {"id": "list", "type": "list", "props": {"rowKey": "id"}, "bindings": {"rows": {"source": "notes.items", "mode": "oneWay"}},
	   "children": [{"id": "row", "type": "row", "children": [
	     {"id": "thumb", "type": "image", "props": {"src": "{row.picture}"}, "style": {"width": "48px", "height": "48px"}},
	     {"id": "face", "type": "avatar", "props": {"src": "{row.picture}", "name": "Ada Lovelace"}}]}]}
	]}`), &root); err != nil {
		t.Fatal(err)
	}
	types := ejectFixture()
	types.Properties["notes.current.picture"] = "string"
	types.Properties["notes.total"] = "string"
	types.Properties["notes.change"] = "string"
	types.Fields["Note"]["picture"] = "Picture"
	code, notes, err := Eject(&Window{Root: &root}, "notes.view.json", "views", "Notes", types)
	if err != nil {
		t.Fatal(err)
	}
	if code, err = format.Source(code); err != nil {
		t.Fatal(err)
	}
	text := string(code)
	for _, want := range []string{
		`fluidui.NewImage(fluidui.ImageProps{Source: "pics/first.jpg", Fit: fluidui.ImageContain, Radius: 8}).ID("photo").Width(fluidui.Px(320)).Height(fluidui.Px(160)).BindImage(fluidui.FieldOf[Note, string](&notes.Current, func(value *Note) *string { return &value.Picture }))`,
		`fluidui.Card(`,
		`).ID("sales")`,
		`fluidui.Text("0").ID("sales-value").FontSize(32).Weight(600).BindText(&notes.Total)`,
		`fluidui.Text("").ID("sales-delta").BindText(&notes.Change)`,
		`fluidui.NewImage(fluidui.ImageProps{Source: fmt.Sprint(row.Picture), Fit: fluidui.ImageCover}).ID("thumb").Width(fluidui.Px(48)).Height(fluidui.Px(48))`,
		`fluidui.NewAvatar(fluidui.AvatarProps{Fallback: "AL", Source: fmt.Sprint(row.Picture), Fit: fluidui.ImageCover}).ID("face")`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %s in\n%s", want, text)
		}
	}
	said := 0
	for _, note := range notes {
		if strings.Contains(note.Message, "SetImageLoader") {
			said++
		}
	}
	if said != 1 {
		t.Errorf("where pictures load from was said %d times: %+v", said, notes)
	}
}

const ejectLooks = `{"id": "root", "type": "page", "children": [
  {"id": "done", "type": "badge", "props": {"text": "Done", "variant": "success"}},
  {"id": "plain", "type": "badge", "props": {"text": "Plain"}},
  {"id": "tone", "type": "badge", "props": {"text": "Bound", "variant": "outline"}, "bindings": {"variant": {"source": "notes.tone", "mode": "oneWay"}}},
  {"id": "list", "type": "list", "props": {"rowKey": "id"}, "bindings": {"rows": {"source": "notes.items", "mode": "oneWay"}},
   "children": [{"id": "row", "type": "row", "children": [
     {"id": "state", "type": "badge", "props": {"text": "{row.title}", "variant": "{row.tone}"}, "style": {"background": "{row.ink}"}},
     {"id": "act", "type": "button", "props": {"label": "Go", "variant": "{row.tone}"}}]}]}
]}`

// A badge keeps its variant, and a row's variant becomes what turns the row's word into
// one, as the view does. A row's style is said, as Go has no reader of its text.
func TestEjectWritesARowsLook(t *testing.T) {
	var root Node
	if err := json.Unmarshal([]byte(ejectLooks), &root); err != nil {
		t.Fatal(err)
	}
	types := ejectFixture()
	types.Fields["Note"]["tone"] = "Tone"
	types.Fields["Note"]["ink"] = "Ink"
	code, notes, err := Eject(&Window{Root: &root}, "notes.view.json", "views", "Notes", types)
	if err != nil {
		t.Fatal(err)
	}
	if code, err = format.Source(code); err != nil {
		t.Fatalf("%v\n%s", err, code)
	}
	text := string(code)
	for _, want := range []string{
		`fluidui.NewBadge("Done", fluidui.Default).ID("done").Tone(fluidui.ToneSuccess)`,
		`fluidui.NewBadge("Plain", fluidui.Secondary).ID("plain")`,
		`viewBadge("state", fmt.Sprint(row.Title), fmt.Sprint(row.Tone))`,
		`fluidui.Button("Go").ID("act").Variant(viewVariant(fmt.Sprint(row.Tone)))`,
		"func viewBadge(id, text, look string) fluidui.Element {",
		"func viewVariant(name string) fluidui.Variant {",
		"/* TODO: state took its background from the row, fmt.Sprint(row.Ink)",
		"/* TODO: tone binds variant to notes.tone",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %s in\n%s", want, text)
		}
	}
	if strings.Count(text, "func viewVariant(") != 1 {
		t.Errorf("viewVariant is written %d times", strings.Count(text, "func viewVariant("))
	}
	if len(notes) != 2 {
		t.Errorf("notes: %+v", notes)
	}
}
