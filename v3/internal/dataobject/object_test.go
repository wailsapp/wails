package dataobject

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func sample() *Object {
	object := New("note")
	for _, field := range []struct{ name, kind string }{{"Title", "string"}, {"Body", "text"}, {"Done", "bool"}, {"Made", "time"}, {"Tags", "[]string"}} {
		if _, _, err := object.AddField(field.name, field.kind); err != nil {
			panic(err)
		}
	}
	return object
}

func TestAFileReadsBackExactlyAndKeepsItsOrder(t *testing.T) {
	object := sample()
	object.Fields[1].Label = "Heading"
	if err := object.RenameField("Body", "Content"); err != nil {
		t.Fatal(err)
	}
	if _, err := object.RetireField("Done"); err != nil {
		t.Fatal(err)
	}
	first, err := Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	read, err := Parse("note", first)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Marshal(read)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatalf("not stable:\n%s\n%s", first, second)
	}
	text := string(first)
	for _, want := range []string{`"id": "body"`, `"name": "Content"`, `"was": [`, `"retired": [`, `"label": "Heading"`} {
		if !strings.Contains(text, want) {
			t.Fatalf("%s not in\n%s", want, text)
		}
	}
	if strings.Index(text, `"version"`) > strings.Index(text, `"name"`) || strings.Index(text, `"name"`) > strings.Index(text, `"table"`) || strings.Index(text, `"table"`) > strings.Index(text, `"fields"`) {
		t.Fatalf("keys out of order:\n%s", text)
	}
}

func TestParseRefusesWhatItWouldLose(t *testing.T) {
	if _, err := Parse("note", []byte(`{"version":1,"nmae":"Note"}`)); err == nil || !strings.Contains(err.Error(), "nmae") {
		t.Fatal(err)
	}
	if _, err := Parse("note", []byte(`{"version":1} {"version":1}`)); err == nil || !strings.Contains(err.Error(), "one object") {
		t.Fatal(err)
	}
}

func TestValidateIsHonestAboutEachMistake(t *testing.T) {
	for name, test := range map[string]struct {
		change func(*Object)
		want   string
	}{
		"version":     {func(o *Object) { o.Version = 2 }, "version 2"},
		"file":        {func(o *Object) { o.File = "Note" }, "lowercase"},
		"struct":      {func(o *Object) { o.Name = "note" }, "cannot name a Go struct"},
		"keyword":     {func(o *Object) { o.Name = "func" }, "cannot name a Go struct"},
		"reserved":    {func(o *Object) { o.Name = "Register" }, "views_gen.go"},
		"table":       {func(o *Object) { o.Table = "_wails_fields" }, "cannot name a table"},
		"no fields":   {func(o *Object) { o.Fields = nil }, "at least a key"},
		"id":          {func(o *Object) { o.Fields[1].ID = "ti tle" }, "not a usable field ID"},
		"rowid":       {func(o *Object) { o.Fields[1].ID = "_ROWID_" }, "not a usable field ID"},
		"two ids":     {func(o *Object) { o.Fields[2].ID = "Title" }, "the same ID"},
		"retired id":  {func(o *Object) { o.Retired = []Field{{ID: "TITLE", Name: "Gone", Type: "string"}} }, "the same ID"},
		"field name":  {func(o *Object) { o.Fields[1].Name = "title" }, "cannot name a Go field"},
		"two names":   {func(o *Object) { o.Fields[2].Name = "Title" }, "two fields"},
		"two in view": {func(o *Object) { o.Fields[2].Name = "Id" }, "both be"},
		"type":        {func(o *Object) { o.Fields[1].Type = "uuid" }, "not a type"},
		"no key":      {func(o *Object) { o.Fields[0].Key = false }, "one key"},
		"two keys":    {func(o *Object) { o.Fields[1].Key = true }, "one key"},
		"bad key":     {func(o *Object) { o.Fields[3].Key, o.Fields[0].Key = true, false }, "cannot be the key"},
	} {
		object := sample()
		test.change(object)
		if err := object.Validate(); err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := sample().Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestTwoObjectsCannotShareANameOrATable(t *testing.T) {
	other := sample()
	other.File = "memo"
	other.Table = "memo"
	if err := Check([]*Object{sample(), other}); err == nil || !strings.Contains(err.Error(), "both define Note") {
		t.Fatal(err)
	}
	other = sample()
	other.File, other.Name = "memo", "Memo"
	if err := Check([]*Object{sample(), other}); err == nil || !strings.Contains(err.Error(), "both use table note") {
		t.Fatal(err)
	}
}

func TestARenameKeepsTheIDAndRemembersTheName(t *testing.T) {
	object := sample()
	if err := object.RenameField("Title", "Heading"); err != nil {
		t.Fatal(err)
	}
	field, _ := object.Field("Heading")
	if field.ID != "title" || len(field.Was) != 1 || field.Was[0] != "Title" {
		t.Fatal(*field)
	}
	// A rename back does not leave the name in its own history.
	if err := object.RenameField("Heading", "Title"); err != nil {
		t.Fatal(err)
	}
	field, _ = object.Field("Title")
	if field.ID != "title" || strings.Join(field.Was, ",") != "Heading" {
		t.Fatal(*field)
	}
	if err := object.RenameField("Title", "Body"); err == nil {
		t.Fatal("renamed onto another field")
	}
	if err := object.RenameField("Nope", "Other"); err == nil {
		t.Fatal("renamed nothing")
	}
}

// An ID is never used twice, or a new field would take over old values.
func TestANewFieldNeverReusesAnID(t *testing.T) {
	object := sample()
	if err := object.RenameField("Title", "Heading"); err != nil {
		t.Fatal(err)
	}
	added, _, err := object.AddField("Title", "string")
	if err != nil {
		t.Fatal(err)
	}
	if added.ID != "title_2" {
		t.Fatal(added.ID)
	}
	if _, err := object.RetireField("Body"); err != nil {
		t.Fatal(err)
	}
	added, restored, err := object.AddField("Body", "string")
	if err != nil {
		t.Fatal(err)
	}
	if restored || added.ID != "body_2" {
		t.Fatal(added, restored)
	}
	if err := object.Validate(); err != nil {
		t.Fatal(err)
	}
	if added, _, _ := object.AddField("CreatedAt", "time"); added.ID != "created_at" {
		t.Fatal(added.ID)
	}
}

func TestARetiredFieldComesBackWithItsID(t *testing.T) {
	object := sample()
	if _, err := object.RetireField("Done"); err != nil {
		t.Fatal(err)
	}
	if _, found := object.Field("Done"); found {
		t.Fatal("still there")
	}
	added, restored, err := object.AddField("Done", "bool")
	if err != nil || !restored || added.ID != "done" || len(object.Retired) != 0 {
		t.Fatal(added, restored, err)
	}
	if _, err := object.RetireField("ID"); err == nil {
		t.Fatal("retired the key")
	}
}

func TestStructTypeIsWhatGoWouldSay(t *testing.T) {
	type Note struct {
		ID    string    `data:"id,key"`
		Title string    `data:"title"`
		Body  string    `data:"body"`
		Done  bool      `data:"done"`
		Made  time.Time `data:"made"`
		Tags  []string  `data:"tags"`
	}
	shape, err := sample().StructType()
	if err != nil {
		t.Fatal(err)
	}
	if !shape.ConvertibleTo(reflect.TypeFor[Note]()) {
		t.Fatal(shape)
	}
	if differences := sample().Diff(reflect.TypeFor[Note]()); len(differences) != 0 {
		t.Fatal(differences)
	}
	ahead := sample()
	if _, _, err := ahead.AddField("Mood", "string"); err != nil {
		t.Fatal(err)
	}
	if err := ahead.RenameField("Title", "Heading"); err != nil {
		t.Fatal(err)
	}
	found := strings.Join(ahead.Diff(reflect.TypeFor[Note]()), "; ")
	for _, want := range []string{"the build has no field Mood", "the build has no field Heading", "a field Title that the file does not"} {
		if !strings.Contains(found, want) {
			t.Fatalf("%s not in %s", want, found)
		}
	}
	retagged := sample()
	retagged.Fields[1].ID = "heading"
	if found := strings.Join(retagged.Diff(reflect.TypeFor[Note]()), "; "); !strings.Contains(found, "tagged") {
		t.Fatal(found)
	}
	retyped := sample()
	retyped.Fields[3].Type = "string"
	if found := strings.Join(retyped.Diff(reflect.TypeFor[Note]()), "; "); !strings.Contains(found, "is bool in the build") {
		t.Fatal(found)
	}
	reordered := sample()
	reordered.Fields[1], reordered.Fields[2] = reordered.Fields[2], reordered.Fields[1]
	if found := strings.Join(reordered.Diff(reflect.TypeFor[Note]()), "; "); !strings.Contains(found, "order") {
		t.Fatal(found)
	}
}

func TestNames(t *testing.T) {
	for text, want := range map[string]string{"title": "Title", "created-at": "CreatedAt", "id": "ID", "order_id": "OrderID", "first name": "FirstName"} {
		if got := GoName(text); got != want {
			t.Errorf("%s: %s", text, got)
		}
	}
	for name, want := range map[string]string{"Title": "title", "ID": "id", "URLPath": "urlPath", "CreatedAt": "createdAt"} {
		if got := ViewName(name); got != want {
			t.Errorf("%s: %s", name, got)
		}
	}
	if New("order-line").Name != "OrderLine" || New("order-line").Table != "order_line" {
		t.Fatal(New("order-line"))
	}
}

// The keys beyond the fields are optional: a file without them is what it was, and one
// with them says what is wrong with them.
func TestComputedRulesAndSamplesAreOptionalAndChecked(t *testing.T) {
	plain := New("note")
	written, err := Marshal(plain)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"computed", "rules", "samples", "seed"} {
		if strings.Contains(string(written), `"`+key+`"`) {
			t.Fatalf("a file with no %s writes the key:\n%s", key, written)
		}
	}
	good := func() *Object {
		object := New("product")
		if _, _, err := object.AddField("Qty", "float64"); err != nil {
			t.Fatal(err)
		}
		object.Computed = []Computed{{ID: "double", Name: "Double", Expr: "qty * 2"}}
		object.Rules = []Rule{{ID: "added", On: []string{"create"}, Actions: []json.RawMessage{json.RawMessage(`{"type":"notification.send"}`)}}}
		object.Samples = []map[string]any{{"qty": 2.0}}
		object.Seed = true
		return object
	}
	if err := good().Validate(); err != nil {
		t.Fatal(err)
	}
	round, err := Marshal(good())
	if err != nil {
		t.Fatal(err)
	}
	if parsed, err := Parse("product", round); err != nil || !reflect.DeepEqual(parsed.Computed, good().Computed) || len(parsed.Rules) != 1 || !parsed.Seed {
		t.Fatalf("the keys do not survive a round trip: %v\n%s", err, round)
	}
	for said, change := range map[string]func(*Object){
		"has the ID of Qty":         func(o *Object) { o.Computed[0].ID = "qty" },
		"both be \"qty\" in a view": func(o *Object) { o.Computed[0].Name = "Qty" },
		"has no expression":         func(o *Object) { o.Computed[0].Expr = " " },
		"cannot name a computed":    func(o *Object) { o.Computed[0].Name = "double" },
		"says no write to follow":   func(o *Object) { o.Rules[0].On = nil },
		`"save" is not a write`:     func(o *Object) { o.Rules[0].On = []string{"save"} },
		"does nothing":              func(o *Object) { o.Rules[0].Actions = nil },
		"an ID of its own":          func(o *Object) { o.Rules = append(o.Rules, o.Rules[0]) },
		`names "weight"`:            func(o *Object) { o.Samples[0]["weight"] = 1 },
		"seed puts the samples":     func(o *Object) { o.Samples = nil },
	} {
		object := good()
		change(object)
		if err := object.Validate(); err == nil || !strings.Contains(err.Error(), said) {
			t.Errorf("want an error saying %q, got %v", said, err)
		}
	}
}
