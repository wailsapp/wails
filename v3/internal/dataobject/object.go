// Package dataobject reads and writes data files: views/data/note.data.json is the
// truth about a no-code object, as a Go struct is about a hand-written one. A file is
// plain JSON with one object in it, and its keys are always written in the same order,
// so that a change to it is a change of a line or two.
//
// From a file come the plain Go struct that ships, which internal/viewgen writes, and
// the reflect.Type that stands in for it in a development run while the file is ahead
// of the build. Both carry the same tags, so pkg/data cannot tell them apart.
//
// A field's ID is what pkg/data knows it by, and the column it lives in. It is set when
// the field is made and never again, so a rename is a change of Name alone. Was lists
// the names it has had, which is how a build can tell an old name from a mistake. A
// field that is removed moves to Retired, because its column and values stay in the
// database, so its ID is never given to another field.
//
// This package imports neither the toolkit nor pkg/data: the wails3 CLI links it.
package dataobject

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/token"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
)

const (
	// Version is the format of a data file.
	Version = 1
	// Folder holds the data files, inside a project's views folder.
	Folder = "data"
	// Extension ends a data file's name.
	Extension = ".data.json"
)

// Field is one field of an object.
type Field struct {
	// ID is the stable name: the data tag, and the column.
	ID string `json:"id"`
	// Name is the Go field.
	Name string `json:"name"`
	// Type is one of Types.
	Type string `json:"type"`
	// Key marks the field that identifies a record.
	Key bool `json:"key,omitempty"`
	// Label is the heading it has in a table, if not its name.
	Label string `json:"label,omitempty"`
	// Required means a form cannot be submitted without it.
	Required bool `json:"required,omitempty"`
	// Was lists the names it had before this one, oldest first.
	Was []string `json:"was,omitempty"`
}

// Object is one data file.
type Object struct {
	// File is the file's name without its extension. It is not in the file.
	File string `json:"-"`

	Version int `json:"version"`
	// Name is the Go struct.
	Name string `json:"name"`
	// Table is set when the object is made, and stays when Name changes.
	Table  string  `json:"table"`
	Fields []Field `json:"fields"`
	// Retired holds the fields that were removed, whose values are kept.
	Retired []Field `json:"retired,omitempty"`
}

// Type is what a data file calls a field's type.
type Type struct {
	Name string
	// Go is how generated code spells it, and Import what that needs.
	Go, Import string
	reflected  reflect.Type
}

// Types lists what a field can be. Text is a string that a form gives a text area.
var Types = []Type{
	{Name: "string", Go: "string", reflected: reflect.TypeFor[string]()},
	{Name: "text", Go: "string", reflected: reflect.TypeFor[string]()},
	{Name: "bool", Go: "bool", reflected: reflect.TypeFor[bool]()},
	{Name: "int", Go: "int", reflected: reflect.TypeFor[int]()},
	{Name: "float64", Go: "float64", reflected: reflect.TypeFor[float64]()},
	{Name: "time", Go: "time.Time", Import: "time", reflected: reflect.TypeFor[time.Time]()},
	{Name: "[]string", Go: "[]string", reflected: reflect.TypeFor[[]string]()},
}

// TypeNamed finds a type by the name a data file gives it.
func TypeNamed(name string) (Type, bool) {
	at := slices.IndexFunc(Types, func(t Type) bool { return t.Name == name })
	if at < 0 {
		return Type{}, false
	}
	return Types[at], true
}

// TypeNames lists the names of Types.
func TypeNames() []string {
	names := make([]string, len(Types))
	for i, t := range Types {
		names[i] = t.Name
	}
	return names
}

// reserved are the names views_gen.go declares, which a struct beside it cannot have.
var reserved = []string{"Files", "Register"}

var (
	fileName = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	// validID is what pkg/data accepts, because a column is named after the ID.
	validID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
)

// Parse reads a data file. An unknown key is an error rather than something to lose
// the next time the file is written.
func Parse(file string, data []byte) (*Object, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	object := &Object{File: file}
	if err := decoder.Decode(object); err != nil {
		return nil, fmt.Errorf("%s%s: %w", file, Extension, err)
	}
	if decoder.More() {
		return nil, fmt.Errorf("%s%s holds more than one object; a data file holds one", file, Extension)
	}
	return object, nil
}

// Marshal writes a data file: stable key order, two spaces, and a final newline.
func Marshal(object *Object) ([]byte, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(object); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// Validate reports the first thing wrong with an object.
func (o *Object) Validate() error {
	fail := func(format string, args ...any) error {
		return fmt.Errorf("%s%s: %s", o.File, Extension, fmt.Sprintf(format, args...))
	}
	if o.Version != Version {
		return fail("this is version %d of the format, and this wails3 reads version %d", o.Version, Version)
	}
	if !fileName.MatchString(o.File) {
		return fail("a data file's name must be lowercase words joined by hyphens")
	}
	if !IsGoName(o.Name) {
		return fail("%q cannot name a Go struct: it must be one word starting with a capital", o.Name)
	}
	if slices.Contains(reserved, o.Name) {
		return fail("%q is a name views_gen.go uses", o.Name)
	}
	lower := strings.ToLower(o.Table)
	if !validID.MatchString(o.Table) || strings.HasPrefix(lower, "sqlite_") || strings.HasPrefix(lower, "_wails") {
		return fail("%q cannot name a table", o.Table)
	}
	if len(o.Fields) == 0 {
		return fail("an object needs at least a key field")
	}
	ids, names, spelled := map[string]string{}, map[string]bool{}, map[string]string{}
	keys := 0
	for _, field := range append(slices.Clone(o.Fields), o.Retired...) {
		id := strings.ToLower(field.ID) // SQLite ignores case in a column's name
		if other, taken := ids[id]; taken {
			return fail("fields %s and %s have the same ID, %q. Each field needs its own, and a retired field keeps its ID because its values are still in the column", other, field.Name, field.ID)
		}
		ids[id] = field.Name
		if !validID.MatchString(field.ID) || id == "_rowid_" {
			return fail("%q is not a usable field ID", field.ID)
		}
	}
	for _, field := range o.Fields {
		if !IsGoName(field.Name) {
			return fail("%q cannot name a Go field: it must be one word starting with a capital", field.Name)
		}
		if names[field.Name] {
			return fail("two fields are called %s", field.Name)
		}
		names[field.Name] = true
		view := ViewName(field.Name)
		if other, taken := spelled[view]; taken {
			return fail("fields %s and %s would both be %q in a view", other, field.Name, view)
		}
		spelled[view] = field.Name
		kind, known := TypeNamed(field.Type)
		if !known {
			return fail("field %s: %q is not a type. Use %s", field.Name, field.Type, strings.Join(TypeNames(), ", "))
		}
		if field.Key {
			keys++
			if kind.Go != "string" && kind.Go != "int" {
				return fail("field %s cannot be the key: a key is a string or an int", field.Name)
			}
		}
	}
	if keys != 1 {
		return fail("an object has one key field, and this has %d", keys)
	}
	return nil
}

// Check reports what is wrong with a set of objects taken together.
func Check(objects []*Object) error {
	names, tables := map[string]string{}, map[string]string{}
	for _, object := range objects {
		if err := object.Validate(); err != nil {
			return err
		}
		if other, taken := names[object.Name]; taken {
			return fmt.Errorf("%s%s and %s%s both define %s. Two objects cannot have one name: rename one", other, Extension, object.File, Extension, object.Name)
		}
		names[object.Name] = object.File
		table := strings.ToLower(object.Table)
		if other, taken := tables[table]; taken {
			return fmt.Errorf("%s%s and %s%s both use table %s. Each object has a table of its own", other, Extension, object.File, Extension, object.Table)
		}
		tables[table] = object.File
	}
	return nil
}

// IsGoName reports a name a struct or field can have.
func IsGoName(name string) bool {
	return token.IsIdentifier(name) && token.IsExported(name)
}

// ViewName is how a view spells a field: Title is title, and ID is id, as URLPath is
// urlPath. pkg/fluidui/view and internal/viewgen spell them the same way.
func ViewName(name string) string {
	runes := []rune(name)
	for i, r := range runes {
		if !unicode.IsUpper(r) {
			break
		}
		if i > 0 && i+1 < len(runes) && unicode.IsLower(runes[i+1]) {
			break
		}
		runes[i] = unicode.ToLower(r)
	}
	return string(runes)
}

// GoName turns what a person types into a Go name: title is Title, created-at is
// CreatedAt, and id is ID.
func GoName(text string) string {
	var name strings.Builder
	for _, word := range strings.FieldsFunc(text, func(r rune) bool { return r == '-' || r == '_' || r == ' ' }) {
		if strings.EqualFold(word, "id") {
			name.WriteString("ID")
			continue
		}
		runes := []rune(word)
		runes[0] = unicode.ToUpper(runes[0])
		name.WriteString(string(runes))
	}
	return name.String()
}

// Key returns the key field.
func (o *Object) Key() Field {
	for _, field := range o.Fields {
		if field.Key {
			return field
		}
	}
	return Field{}
}

// Field finds a field by its name in Go or in a view, or by its ID.
func (o *Object) Field(name string) (*Field, bool) {
	for i := range o.Fields {
		field := &o.Fields[i]
		if field.Name == name || field.ID == name || ViewName(field.Name) == name {
			return field, true
		}
	}
	return nil, false
}

// tagOf is a field's struct tag, in the words generated code uses.
func tagOf(field Field) string {
	tag := fmt.Sprintf(`data:%q`, field.ID+map[bool]string{true: ",key"}[field.Key])
	if field.Label != "" {
		tag += fmt.Sprintf(` ui:%q`, field.Label)
	}
	return tag
}

// Tag is a field's struct tag.
func (f Field) Tag() string { return tagOf(f) }

// StructType is the type that stands in for the generated struct while a file is ahead
// of the build: the same fields, in the same order, with the same tags.
func (o *Object) StructType() (shape reflect.Type, err error) {
	if err := o.Validate(); err != nil {
		return nil, err
	}
	defer func() {
		if failure := recover(); failure != nil {
			err = fmt.Errorf("%s%s: %v", o.File, Extension, failure)
		}
	}()
	fields := make([]reflect.StructField, len(o.Fields))
	for i, field := range o.Fields {
		kind, _ := TypeNamed(field.Type)
		fields[i] = reflect.StructField{Name: field.Name, Type: kind.reflected, Tag: reflect.StructTag(tagOf(field))}
	}
	return reflect.StructOf(fields), nil
}

// Diff says how a compiled struct differs from the file, field by field, and is empty
// when it is what the file generates. It is how a generated file is found to be stale.
func (o *Object) Diff(compiled reflect.Type) []string {
	shape, err := o.StructType()
	if err != nil {
		return []string{err.Error()}
	}
	var differences []string
	built := map[string]reflect.StructField{}
	for i := range compiled.NumField() {
		field := compiled.Field(i)
		built[field.Name] = field
	}
	for i := range shape.NumField() {
		want := shape.Field(i)
		have, ok := built[want.Name]
		switch {
		case !ok:
			differences = append(differences, fmt.Sprintf("the build has no field %s", want.Name))
		case have.Type != want.Type:
			differences = append(differences, fmt.Sprintf("field %s is %s in the build and %s in the file", want.Name, have.Type, want.Type))
		case have.Tag != want.Tag:
			differences = append(differences, fmt.Sprintf("field %s is tagged %s in the build and %s in the file", want.Name, have.Tag, want.Tag))
		}
		delete(built, want.Name)
	}
	for i := range compiled.NumField() {
		if field := compiled.Field(i); built[field.Name].Name != "" {
			differences = append(differences, fmt.Sprintf("the build has a field %s that the file does not", field.Name))
		}
	}
	if len(differences) == 0 && compiled.NumField() == shape.NumField() {
		for i := range shape.NumField() {
			if compiled.Field(i).Name != shape.Field(i).Name {
				return []string{"the fields are in another order"}
			}
		}
	}
	return differences
}

// New makes an object from a file's name, with a string key.
func New(file string) *Object {
	object := &Object{File: file, Version: Version, Name: GoName(file), Table: strings.ReplaceAll(file, "-", "_")}
	object.Fields = []Field{{ID: "id", Name: "ID", Type: "string", Key: true}}
	return object
}

// newID makes an ID from a name, unlike any the object has or has had. It is the name
// when the field is made, so that a column reads as a person would write it, and it
// stays that when the name changes.
func (o *Object) newID(name string) string {
	var id strings.Builder
	runes := []rune(name)
	for i, r := range runes {
		if unicode.IsUpper(r) && i > 0 && (!unicode.IsUpper(runes[i-1]) || i+1 < len(runes) && unicode.IsLower(runes[i+1])) {
			id.WriteByte('_')
		}
		id.WriteRune(unicode.ToLower(r))
	}
	taken := func(candidate string) bool {
		same := func(field Field) bool { return strings.EqualFold(field.ID, candidate) }
		return slices.ContainsFunc(o.Fields, same) || slices.ContainsFunc(o.Retired, same)
	}
	candidate := id.String()
	for number := 2; taken(candidate); number++ {
		candidate = fmt.Sprintf("%s_%d", id.String(), number)
	}
	return candidate
}

// AddField adds a field, and returns it. A name that was retired with the same type
// brings that field back, with its ID and so its values, and restored says so.
func (o *Object) AddField(name, kind string) (added Field, restored bool, err error) {
	if !IsGoName(name) {
		return Field{}, false, fmt.Errorf("%q cannot name a Go field: it must be one word starting with a capital", name)
	}
	if _, known := TypeNamed(kind); !known {
		return Field{}, false, fmt.Errorf("%q is not a type. Use %s", kind, strings.Join(TypeNames(), ", "))
	}
	if _, taken := o.Field(name); taken {
		return Field{}, false, fmt.Errorf("%s already has a field %s", o.Name, name)
	}
	at := slices.IndexFunc(o.Retired, func(field Field) bool { return field.Name == name && field.Type == kind })
	if at >= 0 {
		added = o.Retired[at]
		o.Retired = slices.Delete(o.Retired, at, at+1)
		o.Fields = append(o.Fields, added)
		return added, true, nil
	}
	added = Field{ID: o.newID(name), Name: name, Type: kind}
	o.Fields = append(o.Fields, added)
	return added, false, nil
}

// RenameField changes a field's name and nothing else.
func (o *Object) RenameField(old, name string) error {
	field, found := o.Field(old)
	if !found {
		return fmt.Errorf("%s has no field %s", o.Name, old)
	}
	if !IsGoName(name) {
		return fmt.Errorf("%q cannot name a Go field: it must be one word starting with a capital", name)
	}
	if field.Name == name {
		return nil
	}
	if _, taken := o.Field(name); taken {
		return fmt.Errorf("%s already has a field %s", o.Name, name)
	}
	field.Was = append(slices.DeleteFunc(field.Was, func(was string) bool { return was == name }), field.Name)
	field.Name = name
	return nil
}

// RetireField takes a field off the object, keeping its ID for good. The key cannot
// be retired.
func (o *Object) RetireField(name string) (Field, error) {
	field, found := o.Field(name)
	if !found {
		return Field{}, fmt.Errorf("%s has no field %s", o.Name, name)
	}
	if field.Key {
		return Field{}, errors.New("that field is the key, and a table's key cannot change")
	}
	retired := *field
	o.Fields = slices.DeleteFunc(o.Fields, func(other Field) bool { return other.ID == retired.ID })
	o.Retired = append(o.Retired, retired)
	return retired, nil
}
