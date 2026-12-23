package data

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
)

// fieldsTable records the schema that was applied. Its name and columns are stored
// in people's databases.
const fieldsTable = "_wails_fields"

const createFields = `CREATE TABLE IF NOT EXISTS ` + fieldsTable + ` (
	"object" TEXT NOT NULL,
	"id" TEXT NOT NULL,
	"name" TEXT NOT NULL,
	"column" TEXT NOT NULL,
	"kind" TEXT NOT NULL,
	"type" TEXT NOT NULL,
	"key" INTEGER NOT NULL,
	"retired" INTEGER NOT NULL,
	"former" TEXT NOT NULL,
	PRIMARY KEY ("object", "id")
)`

// SchemaError says why a struct cannot use the table it was opened on, or why a query
// names a field it does not have. Nothing was changed: a migration is one transaction.
type SchemaError struct {
	// Table is the table, and Field the Go field, or empty where it is the whole table.
	Table, Field string
	// Problem says what is wrong, and what to do about it.
	Problem string
}

func (e *SchemaError) Error() string {
	if e.Field == "" {
		return fmt.Sprintf("data: table %s: %s", e.Table, e.Problem)
	}
	return fmt.Sprintf("data: table %s, field %s: %s", e.Table, e.Field, e.Problem)
}

// record is a row of _wails_fields: one field as it was last applied. A record
// outlives its field: retired says that no Go field has this ID now, and its column
// stays in the table with its values, for the field to come back to.
type record struct {
	id, name, column string
	kind             kind
	goType           string
	key, retired     bool
	former           []string // the Go names it had before this one
	changed          bool
}

// migrate brings the table up to date with the struct, in the given transaction, and
// tells t which column holds each field.
//
// The column of a field is named when it is created, after the field's ID, and never
// changes, so a rename touches only the record. A column is never dropped.
func (t *table) migrate(tx *sql.Tx) error {
	if _, err := tx.Exec(createFields); err != nil {
		return err
	}
	records, err := t.loadRecords(tx)
	if err != nil {
		return err
	}
	columns, err := t.loadColumns(tx)
	if err != nil {
		return err
	}
	if columns == nil {
		records, err = t.create(tx)
	} else {
		records, err = t.reconcile(tx, records, columns)
	}
	if err != nil {
		return err
	}
	for _, r := range records {
		if f := t.fieldWithID(r.id); f != nil {
			f.column = r.column
			for _, old := range r.former {
				t.former[old] = r.name
			}
		}
		if err := t.storeRecord(tx, r); err != nil {
			return err
		}
	}
	t.prepare()
	return nil
}

func (t *table) storeRecord(tx *sql.Tx, r *record) error {
	if !r.changed {
		return nil
	}
	former, err := json.Marshal(r.former)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT OR REPLACE INTO `+fieldsTable+` VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.name, r.id, r.name, r.column, string(r.kind), r.goType, r.key, r.retired, string(former))
	return err
}

func newRecord(f *field, key bool) *record {
	return &record{id: f.id, name: f.name, column: f.id, kind: f.kind, goType: f.typ.String(), key: key, changed: true}
}

func (t *table) fieldWithID(id string) *field {
	for _, f := range t.fields {
		if f.id == id {
			return f
		}
	}
	return nil
}

func (t *table) loadRecords(tx *sql.Tx) ([]*record, error) {
	rows, err := tx.Query(`SELECT "id", "name", "column", "kind", "type", "key", "retired", "former" FROM `+fieldsTable+` WHERE "object" = ?`, t.name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var records []*record
	for rows.Next() {
		var r record
		var former string
		if err := rows.Scan(&r.id, &r.name, &r.column, &r.kind, &r.goType, &r.key, &r.retired, &former); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(former), &r.former); err != nil {
			return nil, fmt.Errorf("data: %s: %w", fieldsTable, err)
		}
		records = append(records, &r)
	}
	return records, rows.Err()
}

// column is what the database says of a column.
type column struct {
	name, declared string
	key            bool
}

// loadColumns reads the table's columns by lower-case name, or nil if there is no
// table.
func (t *table) loadColumns(tx *sql.Tx) (map[string]column, error) {
	rows, err := tx.Query(`SELECT "name", "type", "pk" FROM pragma_table_info(?)`, t.name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var columns map[string]column
	for rows.Next() {
		var c column
		var position int
		if err := rows.Scan(&c.name, &c.declared, &position); err != nil {
			return nil, err
		}
		c.key = position > 0
		if columns == nil {
			columns = map[string]column{}
		}
		columns[strings.ToLower(c.name)] = c
	}
	return columns, rows.Err()
}

// create makes the table. Records with no table are left from one removed by hand.
func (t *table) create(tx *sql.Tx) ([]*record, error) {
	if _, err := tx.Exec("DELETE FROM "+fieldsTable+` WHERE "object" = ?`, t.name); err != nil {
		return nil, err
	}
	definitions := make([]string, len(t.fields))
	records := make([]*record, len(t.fields))
	for i, f := range t.fields {
		definitions[i] = columnDefinition(f, f == t.key)
		records[i] = newRecord(f, f == t.key)
	}
	_, err := tx.Exec(fmt.Sprintf("CREATE TABLE %s (%s)", quote(t.name), strings.Join(definitions, ", ")))
	return records, err
}

// columnDefinition is the SQL for a field's new column. A key is never reused: a
// draft may still hold the ID of a record that was deleted. Every other column has a
// value on every row, which is what lets a filter find rows from before it was added.
func columnDefinition(f *field, key bool) string {
	declared, zero := f.kind.declared()
	switch {
	case key && f.kind == kindInt:
		return quote(f.id) + " INTEGER PRIMARY KEY AUTOINCREMENT"
	case key:
		return quote(f.id) + " " + declared + " PRIMARY KEY NOT NULL"
	}
	return fmt.Sprintf("%s %s NOT NULL DEFAULT %s", quote(f.id), declared, zero)
}

// reconcile compares the struct with what was applied, and changes the table and
// records to match. Failing partway is fine: the caller rolls back.
func (t *table) reconcile(tx *sql.Tx, records []*record, columns map[string]column) ([]*record, error) {
	byID := map[string]*record{}
	for _, r := range records {
		byID[r.id] = r
	}
	matched := map[*record]bool{}
	var added []*field
	for _, f := range t.fields {
		r := byID[f.id]
		if r == nil {
			r = t.formerID(f, records)
		}
		if r == nil {
			if err := t.checkNotOldName(f, records); err != nil {
				return nil, err
			}
			added = append(added, f)
			continue
		}
		matched[r] = true
		if err := t.updateRecord(tx, r, f, columns); err != nil {
			return nil, err
		}
	}
	for _, r := range records {
		switch {
		case matched[r]:
		case r.key:
			return nil, &SchemaError{Table: t.name, Field: r.name, Problem: fmt.Sprintf("this field was the key, and has gone. Changing a table's key is not supported: keep the field, or tag the one that replaces it `data:\"%s,key\"`", r.id)}
		case !r.retired:
			r.retired, r.changed = true, true
		}
	}
	for _, f := range added {
		r, err := t.addField(tx, f, columns, records)
		if err != nil {
			return nil, err
		}
		records = append(records, r)
	}
	return records, nil
}

// formerID finds the record of a field whose ID has changed: one with the same Go
// name, whose own ID no field has now. It is what lets a field gain a tag.
func (t *table) formerID(f *field, records []*record) *record {
	for _, r := range records {
		if r.name == f.name && t.fieldWithID(r.id) == nil {
			return r
		}
	}
	return nil
}

// checkNotOldName stops a new field with a name another field used to have, which is
// Go that has not caught up with a rename. Taken as new, it would start empty beside
// the real values. A field with an ID of its own is deliberate.
func (t *table) checkNotOldName(f *field, records []*record) error {
	if f.tagged {
		return nil
	}
	for _, r := range records {
		if slices.Contains(r.former, f.name) {
			return &SchemaError{Table: t.name, Field: f.name, Problem: fmt.Sprintf("this is an old name: field %s is called %s now. Use that name, or tag this field `data:\"%s\"` to rename it back. If it is a new field, give it an ID of its own with a data tag", r.id, r.name, r.id)}
		}
	}
	return nil
}

// updateRecord brings one record up to date with its field.
func (t *table) updateRecord(tx *sql.Tx, r *record, f *field, columns map[string]column) error {
	key := f == t.key
	if r.key != key {
		return &SchemaError{Table: t.name, Field: f.name, Problem: fmt.Sprintf("the struct's key is %s, and the table's is not. Changing a table's key is not supported", t.key.name)}
	}
	if _, ok := columns[strings.ToLower(r.column)]; !ok {
		return &SchemaError{Table: t.name, Field: f.name, Problem: fmt.Sprintf("the column %s has gone from the table, though %s says it is there", r.column, fieldsTable)}
	}
	if err := t.checkChange(tx, r, f); err != nil {
		return err
	}
	if r.id != f.id {
		if _, err := tx.Exec(`DELETE FROM `+fieldsTable+` WHERE "object" = ? AND "id" = ?`, t.name, r.id); err != nil {
			return err
		}
		r.id, r.changed = f.id, true
	}
	if r.name != f.name {
		r.former = append(slices.DeleteFunc(r.former, func(old string) bool { return old == f.name }), r.name)
		r.name, r.changed = f.name, true
	}
	if r.kind != f.kind || r.goType != f.typ.String() {
		r.kind, r.goType, r.changed = f.kind, f.typ.String(), true
	}
	if r.retired {
		r.retired, r.changed = false, true
	}
	return nil
}

// checkChange stops a change of type that the stored values cannot take. Nothing is
// rewritten: what is stored reads back as the new type, or the migration fails.
func (t *table) checkChange(tx *sql.Tx, r *record, f *field) error {
	if r.kind == f.kind && r.goType == f.typ.String() {
		return nil
	}
	unsafe := func(why string) error {
		return &SchemaError{Table: t.name, Field: f.name, Problem: fmt.Sprintf("it was %s and is now %s, and %s. Nothing was changed. Keep the old type, or add a field with an ID of its own and copy the values across in code", r.goType, f.typ, why)}
	}
	held := quote(r.column)
	outside := func(low, high int64) (int, error) {
		return t.countWhere(tx, fmt.Sprintf("%s < %d OR %s > %d", held, low, held, high))
	}
	switch {
	case r.kind == kindInt && f.kind == kindInt:
		low, high := integerRange(f.typ)
		count, err := outside(low, high)
		if err != nil {
			return err
		}
		if count > 0 {
			return unsafe(fmt.Sprintf("%d stored values do not fit", count))
		}
	case r.kind == kindInt && f.kind == kindFloat && f != t.key:
		const exact = 1 << 53
		count, err := outside(-exact, exact)
		if err != nil {
			return err
		}
		if count > 0 {
			return unsafe(fmt.Sprintf("%d stored values are too large to stay exact", count))
		}
	case r.kind == kindBool && f.kind == kindInt && f != t.key:
	case r.kind == kindJSON && f.kind == kindJSON:
		if err := t.checkJSON(tx, held, f); err != nil {
			return unsafe(err.Error())
		}
	case r.kind == f.kind:
	default:
		return unsafe(fmt.Sprintf("%s values cannot be read as %s", r.kind, f.kind))
	}
	return nil
}

// integerRange is what an integer type can hold of what a column can.
func integerRange(t reflect.Type) (low, high int64) {
	bits := t.Bits()
	unsigned := t.Kind() >= reflect.Uint
	switch {
	case unsigned && bits >= 64:
		return 0, math.MaxInt64
	case unsigned:
		return 0, 1<<bits - 1
	case bits >= 64:
		return math.MinInt64, math.MaxInt64
	}
	return -1 << (bits - 1), 1<<(bits-1) - 1
}

func (t *table) countWhere(tx *sql.Tx, condition string) (count int, err error) {
	err = tx.QueryRow(fmt.Sprintf("SELECT count(*) FROM %s WHERE %s", quote(t.name), condition)).Scan(&count)
	return count, err
}

// checkJSON reads every stored value as the new type.
func (t *table) checkJSON(tx *sql.Tx, held string, f *field) error {
	rows, err := tx.Query(fmt.Sprintf("SELECT DISTINCT %s FROM %s", held, quote(t.name)))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var stored string
		if err := rows.Scan(&stored); err != nil {
			return err
		}
		if err := json.Unmarshal([]byte(stored), reflect.New(f.typ).Interface()); err != nil {
			return fmt.Errorf("a stored value cannot be read that way (%v)", err)
		}
	}
	return rows.Err()
}

// addField makes a column for a field with no record, or takes up a column that is
// there with none, as in a table made by something else.
func (t *table) addField(tx *sql.Tx, f *field, columns map[string]column, records []*record) (*record, error) {
	key := f == t.key
	r := newRecord(f, key)
	found, exists := columns[strings.ToLower(f.id)]
	if !exists {
		if key {
			return nil, &SchemaError{Table: t.name, Field: f.name, Problem: "the table has no such key. Changing a table's key is not supported"}
		}
		_, err := tx.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s", quote(t.name), columnDefinition(f, false)))
		return r, err
	}
	for _, other := range records {
		if strings.EqualFold(other.column, f.id) {
			return nil, &SchemaError{Table: t.name, Field: f.name, Problem: fmt.Sprintf("the column %s holds field %s, whose values are kept. Give this field an ID of its own with a data tag", other.column, other.name)}
		}
	}
	declared, _ := f.kind.declared()
	if affinity(found.declared) != affinity(declared) {
		return nil, &SchemaError{Table: t.name, Field: f.name, Problem: fmt.Sprintf("the table has a column %s of type %s, which cannot hold %s", found.name, found.declared, f.typ)}
	}
	if key != found.key {
		return nil, &SchemaError{Table: t.name, Field: f.name, Problem: fmt.Sprintf("the column %s and this field do not agree on being the table's key", found.name)}
	}
	r.column = found.name
	return r, nil
}

// affinity is how SQLite treats a declared column type, by its rules.
func affinity(declared string) string {
	upper := strings.ToUpper(declared)
	has := func(words ...string) bool {
		return slices.ContainsFunc(words, func(word string) bool { return strings.Contains(upper, word) })
	}
	switch {
	case has("INT"):
		return "INTEGER"
	case has("CHAR", "CLOB", "TEXT"):
		return "TEXT"
	case has("BLOB") || upper == "":
		return "BLOB"
	case has("REAL", "FLOA", "DOUB"):
		return "REAL"
	}
	return "NUMERIC"
}
