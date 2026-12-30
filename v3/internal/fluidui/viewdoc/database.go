package viewdoc

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// DatabaseSchema is the editable database design stored under the project's
// "database" key. Every level preserves unknown JSON fields so a project
// written by a newer Constructor can be edited and saved without data loss.
type DatabaseSchema struct {
	Tables []*DatabaseTable           `json:"tables"`
	Extra  map[string]json.RawMessage `json:"-"`
}

type DatabaseTable struct {
	ID      string                     `json:"id,omitempty"`
	Name    string                     `json:"name,omitempty"`
	Columns []*DatabaseColumn          `json:"columns"`
	Extra   map[string]json.RawMessage `json:"-"`
}

type DatabaseColumn struct {
	Name     string                     `json:"name"`
	Type     string                     `json:"type"`
	Required bool                       `json:"required,omitempty"`
	Unique   bool                       `json:"unique,omitempty"`
	Extra    map[string]json.RawMessage `json:"-"`
}

// DatabaseRows is the current read-only snapshot used by Table and List
// components. Columns use the declared column names.
type DatabaseRows struct {
	Columns []string `json:"columns"`
	// IDs contains the primary key for each row, in the same order as Rows.
	IDs  []int64    `json:"ids,omitempty"`
	Rows [][]string `json:"rows"`
}

var databaseSchemaKeys = []string{"tables"}
var databaseTableKeys = []string{"id", "name", "columns"}
var databaseColumnKeys = []string{"name", "type", "required", "unique"}

var databaseIdentifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// databaseColumnTypes maps the supported design types to SQLite declarations.
var databaseColumnTypes = map[string]string{
	"text":     "TEXT",
	"integer":  "INTEGER",
	"real":     "REAL",
	"boolean":  "INTEGER",
	"blob":     "BLOB",
	"date":     "TEXT",
	"datetime": "TEXT",
	"json":     "TEXT",
}

// DatabaseTypes lists the column types offered by the Database view.
func DatabaseTypes() []string {
	return []string{"text", "integer", "real", "boolean", "blob", "date", "datetime", "json"}
}

// NormalizeDatabaseType returns the canonical lower-case type name.
func NormalizeDatabaseType(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

// SQLType returns the SQLite declaration for a design type.
func (c DatabaseColumn) SQLType() string {
	if sqlType, ok := databaseColumnTypes[NormalizeDatabaseType(c.Type)]; ok {
		return sqlType
	}
	return ""
}

func (s DatabaseSchema) MarshalJSON() ([]byte, error) {
	type plain DatabaseSchema
	if s.Tables == nil {
		s.Tables = []*DatabaseTable{}
	}
	return encodePreserved(plain(s), s.Extra, databaseSchemaKeys)
}

func (s *DatabaseSchema) UnmarshalJSON(data []byte) error {
	type plain DatabaseSchema
	var value plain
	extra, err := decodePreserved(data, &value, databaseSchemaKeys)
	if err == nil {
		*s = DatabaseSchema(value)
		s.Extra = extra
	}
	return err
}

func (t DatabaseTable) MarshalJSON() ([]byte, error) {
	type plain DatabaseTable
	if t.Columns == nil {
		t.Columns = []*DatabaseColumn{}
	}
	return encodePreserved(plain(t), t.Extra, databaseTableKeys)
}

func (t *DatabaseTable) UnmarshalJSON(data []byte) error {
	type plain DatabaseTable
	var value plain
	extra, err := decodePreserved(data, &value, databaseTableKeys)
	if err == nil {
		*t = DatabaseTable(value)
		t.Extra = extra
	}
	return err
}

func (c DatabaseColumn) MarshalJSON() ([]byte, error) {
	type plain DatabaseColumn
	return encodePreserved(plain(c), c.Extra, databaseColumnKeys)
}

func (c *DatabaseColumn) UnmarshalJSON(data []byte) error {
	type plain DatabaseColumn
	var value plain
	extra, err := decodePreserved(data, &value, databaseColumnKeys)
	if err == nil {
		*c = DatabaseColumn(value)
		c.Extra = extra
	}
	return err
}

// Key is the stable identifier used by bindings. Older
// projects use "id"; "name" is accepted as a fallback for hand-written data.
func (t *DatabaseTable) Key() string {
	if t == nil {
		return ""
	}
	return FirstNonEmpty(t.ID, t.Name)
}

// Rename changes the table identity while retaining any label that existing
// tools may have written, so a rename is visible everywhere.
func (t *DatabaseTable) Rename(name string) {
	name = strings.TrimSpace(name)
	if t.ID != "" {
		t.ID = name
	}
	if t.Name != "" {
		t.Name = name
	}
	if t.ID == "" && t.Name == "" {
		t.ID = name
	}
}

// Column returns the declared column matching name case-insensitively.
func (t *DatabaseTable) Column(name string) *DatabaseColumn {
	name = strings.TrimSpace(name)
	for _, column := range t.Columns {
		if strings.EqualFold(column.Name, name) {
			return column
		}
	}
	return nil
}

// Database decodes the editable schema. A project without a database key
// yields an empty schema.
func (p *Project) Database() (DatabaseSchema, error) {
	var schema DatabaseSchema
	raw := p.Extra["database"]
	if len(raw) == 0 || string(raw) == "null" {
		return schema, nil
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		return DatabaseSchema{}, fmt.Errorf("read database schema: %w", err)
	}
	return schema, nil
}

// SetDatabase stores the schema as opaque project metadata. Unknown schema,
// table, and column fields already carried by the value are retained.
func (p *Project) SetDatabase(schema DatabaseSchema) error {
	data, err := json.Marshal(schema)
	if err != nil {
		return err
	}
	if p.Extra == nil {
		p.Extra = map[string]json.RawMessage{}
	}
	p.Extra["database"] = data
	return nil
}

// ValidateDatabase reports schema problems. It never modifies the project.
func (p *Project) ValidateDatabase() []Issue {
	schema, err := p.Database()
	if err != nil {
		return []Issue{{Message: err.Error()}}
	}
	return schema.Validate()
}

// Validate checks table identities, column names, and supported types.
func (s DatabaseSchema) Validate() []Issue {
	var issues []Issue
	keys := map[string]bool{}
	for index, table := range s.Tables {
		if table == nil {
			issues = append(issues, Issue{Message: fmt.Sprintf("Database table %d is empty", index+1)})
			continue
		}
		key := table.Key()
		if key == "" {
			issues = append(issues, Issue{Message: fmt.Sprintf("Database table %d needs a name", index+1)})
		} else if !databaseIdentifier.MatchString(key) {
			issues = append(issues, Issue{Message: fmt.Sprintf("Database table %q needs a name with letters, digits, or underscores", key)})
		}
		if key != "" && keys[key] {
			issues = append(issues, Issue{Message: fmt.Sprintf("Database table %q is declared more than once", key)})
		}
		keys[key] = true
		if len(table.Columns) == 0 {
			issues = append(issues, Issue{Message: fmt.Sprintf("Database table %q needs at least one column", key)})
		}
		columns := map[string]bool{}
		for columnIndex, column := range table.Columns {
			if column == nil || strings.TrimSpace(column.Name) == "" {
				issues = append(issues, Issue{Message: fmt.Sprintf("Database table %q column %d needs a name", key, columnIndex+1)})
				continue
			}
			name := strings.TrimSpace(column.Name)
			if !databaseIdentifier.MatchString(name) {
				issues = append(issues, Issue{Message: fmt.Sprintf("Database column %q in table %q needs a name with letters, digits, or underscores", name, key)})
			}
			if strings.EqualFold(name, "id") {
				issues = append(issues, Issue{Message: fmt.Sprintf("Database column %q in table %q is reserved for the integer primary key", name, key)})
			}
			if columns[strings.ToLower(name)] {
				issues = append(issues, Issue{Message: fmt.Sprintf("Database column %q in table %q is declared more than once", name, key)})
			}
			columns[strings.ToLower(name)] = true
			if column.SQLType() == "" {
				issues = append(issues, Issue{Message: fmt.Sprintf("Database column %q in table %q uses unsupported type %q", name, key, column.Type)})
			}
		}
	}
	return issues
}

// Table resolves a binding by table id or name.
func (s DatabaseSchema) Table(key string) (*DatabaseTable, bool) {
	key = strings.TrimSpace(key)
	for _, table := range s.Tables {
		if table == nil {
			continue
		}
		if table.Key() == key || strings.EqualFold(table.Key(), key) || (table.ID != "" && strings.EqualFold(table.ID, key)) || (table.Name != "" && strings.EqualFold(table.Name, key)) {
			return table, true
		}
	}
	return nil, false
}

// DatabaseHeading splits an optional heading alias ("Due = due_date") and
// resolves it to a column index. It returns -1 when the column is absent.
func (r DatabaseRows) ColumnIndex(heading string) (label string, index int) {
	label = strings.TrimSpace(heading)
	name := label
	if before, after, found := strings.Cut(heading, "="); found {
		label = strings.TrimSpace(before)
		name = strings.TrimSpace(after)
	}
	for i, column := range r.Columns {
		if strings.EqualFold(column, name) {
			return label, i
		}
	}
	normalized := strings.ReplaceAll(strings.ToLower(name), " ", "_")
	for i, column := range r.Columns {
		if strings.ReplaceAll(strings.ToLower(column), " ", "_") == normalized {
			return label, i
		}
	}
	return label, -1
}

// Cell returns a row cell by column index, or an empty string.
func (r DatabaseRows) Cell(row []string, index int) string {
	if index < 0 || index >= len(row) {
		return ""
	}
	return row[index]
}
