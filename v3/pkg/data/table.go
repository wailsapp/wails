package data

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
)

// kind is how a field is held. It is what _wails_fields records, so these names are
// stored in people's databases and must not change.
type kind string

const (
	kindText  kind = "text"
	kindBool  kind = "bool"
	kindInt   kind = "int"
	kindFloat kind = "float"
	kindTime  kind = "time"
	kindBlob  kind = "blob"
	kindJSON  kind = "json"
)

// declared is the column type, and the value a new column gives rows that already
// exist, which is the Go zero value of that kind.
func (k kind) declared() (column, zero string) {
	switch k {
	case kindText:
		return "TEXT", "''"
	case kindBool, kindInt:
		return "INTEGER", "0"
	case kindFloat:
		return "REAL", "0"
	case kindTime:
		return "TEXT", "'" + time.Time{}.Format(timeLayout) + "'"
	case kindBlob:
		return "BLOB", "x''"
	}
	return "TEXT", "'null'"
}

// timeLayout is UTC to the nanosecond at a fixed width, so that sorting the text
// sorts the times.
const timeLayout = "2006-01-02T15:04:05.000000000Z"

var (
	timeType = reflect.TypeFor[time.Time]()
	validID  = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
)

func kindOf(t reflect.Type) (kind, error) {
	if t == timeType {
		return kindTime, nil
	}
	switch t.Kind() {
	case reflect.String:
		return kindText, nil
	case reflect.Bool:
		return kindBool, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return kindInt, nil
	case reflect.Float32, reflect.Float64:
		return kindFloat, nil
	case reflect.Slice:
		if t.Elem().Kind() == reflect.Uint8 {
			return kindBlob, nil
		}
		return kindJSON, nil
	case reflect.Array, reflect.Map, reflect.Struct, reflect.Pointer, reflect.Interface:
		return kindJSON, nil
	}
	return "", fmt.Errorf("a %s cannot be stored", t)
}

// field is one field of a struct, and the column that holds it.
type field struct {
	name   string // the Go name
	id     string // the stable ID: the tag's, or else the Go name
	tagged bool   // the ID came from a tag
	column string // set by migrate
	index  int
	typ    reflect.Type
	kind   kind
}

func (f *field) encode(v reflect.Value) (any, error) {
	switch f.kind {
	case kindText:
		return v.String(), nil
	case kindBool:
		if v.Bool() {
			return int64(1), nil
		}
		return int64(0), nil
	case kindInt:
		if v.CanInt() {
			return v.Int(), nil
		}
		if v.Uint() > math.MaxInt64 {
			return nil, fmt.Errorf("data: %s: %d is too large to store", f.name, v.Uint())
		}
		return int64(v.Uint()), nil
	case kindFloat:
		if math.IsNaN(v.Float()) {
			return nil, fmt.Errorf("data: %s: NaN cannot be stored", f.name)
		}
		return v.Float(), nil
	case kindTime:
		value := v.Interface().(time.Time).UTC()
		if year := value.Year(); year < 0 || year > 9999 {
			return nil, fmt.Errorf("data: %s: the year %d cannot be stored", f.name, year)
		}
		return value.Format(timeLayout), nil
	case kindBlob:
		if v.IsNil() {
			return []byte{}, nil // the column holds no NULLs
		}
		return v.Bytes(), nil
	}
	encoded, err := json.Marshal(v.Interface())
	if err != nil {
		return nil, fmt.Errorf("data: %s: %w", f.name, err)
	}
	return string(encoded), nil
}

// decode sets v from what a column held. NULL is the zero value: only a table made
// by something else can hold one.
func (f *field) decode(v reflect.Value, held any) error {
	if held == nil {
		return nil
	}
	mismatch := func() error { return fmt.Errorf("data: %s: a %T cannot be read as %s", f.name, held, f.typ) }
	text, isText := held.(string)
	if raw, ok := held.([]byte); ok && f.kind != kindBlob {
		text, isText = string(raw), true
	}
	switch f.kind {
	case kindText:
		if !isText {
			return mismatch()
		}
		v.SetString(text)
	case kindBool, kindInt:
		number, ok := held.(int64)
		if !ok {
			return mismatch()
		}
		switch {
		case f.kind == kindBool:
			v.SetBool(number != 0)
		case v.CanInt() && !v.OverflowInt(number):
			v.SetInt(number)
		case v.CanUint() && number >= 0 && !v.OverflowUint(uint64(number)):
			v.SetUint(uint64(number))
		default:
			return fmt.Errorf("data: %s: %d does not fit in %s", f.name, number, f.typ)
		}
	case kindFloat:
		switch number := held.(type) {
		case float64:
			v.SetFloat(number)
		case int64: // a column that was an int
			v.SetFloat(float64(number))
		default:
			return mismatch()
		}
	case kindTime:
		if !isText {
			return mismatch()
		}
		value, err := time.Parse(timeLayout, text)
		if err != nil {
			return fmt.Errorf("data: %s: %w", f.name, err)
		}
		v.Set(reflect.ValueOf(value.Local()))
	case kindBlob:
		raw, ok := held.([]byte)
		if !ok {
			return mismatch()
		}
		if len(raw) > 0 {
			v.SetBytes(raw)
		}
	default:
		if !isText {
			return mismatch()
		}
		if err := json.Unmarshal([]byte(text), v.Addr().Interface()); err != nil {
			return fmt.Errorf("data: %s: %w", f.name, err)
		}
	}
	return nil
}

// comparable returns value as this field stores it, for a condition or a Get. An
// integer of any size compares with an integer field: narrowing it would change it.
func (f *field) comparable(value any) (any, error) {
	if value == nil {
		return nil, fmt.Errorf("data: %s cannot be compared with nil", f.name)
	}
	v := reflect.ValueOf(value)
	given, err := kindOf(v.Type())
	if err == nil && given == kindInt && f.kind == kindFloat {
		given, v = kindFloat, v.Convert(f.typ)
	}
	if err != nil || given != f.kind {
		return nil, fmt.Errorf("data: %s is %s, and cannot be compared with a %T", f.name, f.typ, value)
	}
	return f.encode(v)
}

// table is what a struct becomes: the fields, and the statements they need. It holds
// a reflect.Type and nothing generic, so a struct made at run time can use it too.
type table struct {
	name   string
	row    reflect.Type
	fields []*field
	key    *field
	byName map[string]*field
	// former finds a field's name now from a name it used to have.
	former map[string]string

	columns string // every field's column, for SELECT
	insert  string // adds a row
	upsert  string // adds a row, or updates the one with its key
}

// typeName names a struct in a message. One made at run time has no name, and what
// reflect prints for it is every field and tag.
func typeName(row reflect.Type) string {
	if row.Kind() == reflect.Struct && row.Name() == "" {
		return "a struct made at run time"
	}
	return row.String()
}

// describe reads a struct. Nothing here touches a database.
func describe(name string, row reflect.Type) (*table, error) {
	if row.Kind() == reflect.Interface {
		return nil, fmt.Errorf("data: %s is not a struct: a struct known only as the program runs needs OpenType", row)
	}
	if row.Kind() != reflect.Struct {
		return nil, fmt.Errorf("data: %s is not a struct", row)
	}
	if name == "" {
		if name = snake(row.Name()); !validID.MatchString(name) {
			return nil, fmt.Errorf("data: %s has no usable name, so use OpenTable", typeName(row))
		}
	}
	lower := strings.ToLower(name)
	if strings.HasPrefix(lower, "sqlite_") || strings.HasPrefix(lower, "_wails") || !validID.MatchString(name) {
		return nil, fmt.Errorf("data: %q cannot name a table", name)
	}
	t := &table{name: name, row: row, byName: map[string]*field{}, former: map[string]string{}}
	var named *field
	seen := map[string]string{}
	for i := range row.NumField() {
		source := row.Field(i)
		if !source.IsExported() {
			continue
		}
		f, marked, err := parseField(source, i)
		if err != nil {
			return nil, fmt.Errorf("data: %s.%s: %w", typeName(row), source.Name, err)
		}
		if f == nil {
			continue
		}
		// SQLite ignores case in a column's name.
		if other, taken := seen[strings.ToLower(f.id)]; taken {
			return nil, fmt.Errorf("data: %s.%s and %s have the same ID, %q", typeName(row), other, f.name, f.id)
		}
		seen[strings.ToLower(f.id)] = f.name
		t.fields = append(t.fields, f)
		t.byName[f.name] = f
		switch {
		case marked && t.key != nil:
			return nil, fmt.Errorf("data: %s has two key fields, %s and %s", typeName(row), t.key.name, f.name)
		case marked:
			t.key = f
		case f.name == "ID":
			named = f
		}
	}
	if t.key == nil {
		t.key = named
	}
	if t.key == nil {
		return nil, fmt.Errorf("data: %s needs an ID field, or a field tagged `data:\",key\"`", typeName(row))
	}
	if t.key.kind != kindText && t.key.kind != kindInt {
		return nil, fmt.Errorf("data: %s.%s cannot be a key: a key is a string or an integer", typeName(row), t.key.name)
	}
	return t, nil
}

// parseField reads one exported field, and says whether it is marked as the key. A
// field left out by its tag comes back nil.
func parseField(source reflect.StructField, index int) (f *field, marked bool, err error) {
	tag := source.Tag.Get("data")
	if tag == "-" {
		return nil, false, nil
	}
	id, options, _ := strings.Cut(tag, ",")
	f = &field{name: source.Name, id: id, tagged: id != "", index: index, typ: source.Type}
	if id == "" {
		f.id = source.Name
	}
	if !validID.MatchString(f.id) || strings.EqualFold(f.id, "_rowid_") {
		return nil, false, fmt.Errorf("%q is not a usable field ID", f.id)
	}
	switch options {
	case "":
	case "key":
		marked = true
	default:
		return nil, false, fmt.Errorf("the data tag has no option %q", options)
	}
	if f.kind, err = kindOf(source.Type); err != nil {
		return nil, false, err
	}
	return f, marked, nil
}

// snake turns a Go name into a table's: OrderLine is order_line and URLList is
// url_list.
func snake(name string) string {
	var out strings.Builder
	letters := []rune(name)
	for i, letter := range letters {
		if unicode.IsUpper(letter) && i > 0 && (!unicode.IsUpper(letters[i-1]) || i+1 < len(letters) && unicode.IsLower(letters[i+1])) {
			out.WriteByte('_')
		}
		out.WriteRune(unicode.ToLower(letter))
	}
	return out.String()
}

// quote makes an identifier safe in SQL. Field IDs are checked, so this only stops a
// word such as Order being taken for SQL.
func quote(identifier string) string { return `"` + identifier + `"` }

// prepare writes the statements, now that each field has its column.
func (t *table) prepare() {
	all := make([]string, len(t.fields))
	marks := make([]string, len(t.fields))
	var updates []string
	for i, f := range t.fields {
		all[i], marks[i] = quote(f.column), "?"
		if f != t.key {
			updates = append(updates, quote(f.column)+"=excluded."+quote(f.column))
		}
	}
	t.columns = strings.Join(all, ",")
	t.insert = fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", quote(t.name), t.columns, strings.Join(marks, ","))
	conflict := "DO NOTHING"
	if len(updates) > 0 {
		conflict = "DO UPDATE SET " + strings.Join(updates, ",")
	}
	t.upsert = fmt.Sprintf("%s ON CONFLICT(%s) %s", t.insert, quote(t.key.column), conflict)
}

// insertWithoutKey is the statement and values that leave SQLite to number a row.
func (t *table) insertWithoutKey(values []any) (string, []any) {
	at := slices.Index(t.fields, t.key)
	columns := slices.DeleteFunc(strings.Split(t.columns, ","), func(column string) bool { return column == quote(t.key.column) })
	if len(columns) == 0 {
		return "INSERT INTO " + quote(t.name) + " DEFAULT VALUES", nil
	}
	marks := strings.TrimSuffix(strings.Repeat("?,", len(columns)), ",")
	statement := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", quote(t.name), strings.Join(columns, ","), marks)
	return statement, slices.Delete(slices.Clone(values), at, at+1)
}

// values returns what a row writes, in the order of t.fields.
func (t *table) values(row reflect.Value) ([]any, error) {
	values := make([]any, len(t.fields))
	for i, f := range t.fields {
		value, err := f.encode(row.Field(f.index))
		if err != nil {
			return nil, err
		}
		values[i] = value
	}
	return values, nil
}

// checkKey reports a value that has no ID.
func (t *table) checkKey(row reflect.Value) error {
	if row.Field(t.key.index).IsZero() {
		return fmt.Errorf("%w: %s.%s", ErrNoID, typeName(t.row), t.key.name)
	}
	return nil
}
