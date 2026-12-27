package datasamples

import (
	"encoding/json"
	"strings"
	"time"
)

type

// DatabaseSchema is the editable database design stored under the project's
// "database" key. Every level preserves unknown JSON fields so a project
// written by a newer Constructor can be edited and saved without data loss.
DatabaseSchema struct {
	Tables []*DatabaseTable `json:"tables"`
	// SeedSampleRows makes a generated app insert each table's sample rows
	// when it first creates that table (a demo database). Off by default:
	// sample rows are otherwise design-time only. See generator.go.
	SeedSampleRows bool `json:"seedSampleRows,omitempty"`
	// Renames is the log of the tables' and columns' renames, in order, so a
	// generated app follows them, an undone one too (schema_renames.go).
	Renames []SchemaRename `json:"renames,omitempty"`
	// RenameQuestions are the tables a replace of the project's JSON may
	// have renamed, which Constructor couldn't tell (one gone, another of
	// its shape new), until they are answered (database_rename_detect.go).
	RenameQuestions []SchemaRename             `json:"renameQuestions,omitempty"`
	Extra           map[string]json.RawMessage `json:"-"`
	// weekStart is the project's weekStart setting, which Project.Database
	// gives it, so what reads through the schema reads the project's weeks
	// (week_start.go).
	weekStart string
	// currency is the project's config.currency, which Project.Database
	// gives it, so money reads in the project's currency (currency.go).
	currency string
	// domain is words saying what the app is about (its name), which
	// samples read with the tables' own words.
	domain string
	// compute works out a table's computed columns for its sample rows,
	// as the app shows them; nil leaves them out.
	compute func(table *DatabaseTable, rows []map[string]any) []map[string]any
	// values are, by table key and column, values some columns' samples
	// are picked from (a view's Select options).
	values map[string]map[string][]string
	// locale is the project's config.locale, canonical, so numbers show in
	// its separators (currency_locales.go).
	locale string
	// membership is set when the project's name or config says membership
	// (Membership club), so plans asked for first get a tier's columns
	// (suggested_columns.go).
	membership bool
}

type DatabaseTable struct {
	ID      string            `json:"id,omitempty"`
	Name    string            `json:"name,omitempty"`
	Columns []*DatabaseColumn `json:"columns"`
	// SampleRows are design-time rows keyed by column name. The canvas,
	// Preview and render show them for bound tables and lists; generated
	// apps never read them unless the schema seeds them.
	SampleRows []map[string]any `json:"sampleRows,omitempty"`
	// RenamedFrom are the table's former names, oldest first, so a
	// generated app renames the table its database still has by one
	// (database_rename_history.go).
	RenamedFrom []string `json:"renamedFrom,omitempty"`
	// Computed are the table's computed columns: values worked out from
	// each row by an expression, read like a stored column everywhere and
	// never written (computed_columns.go).
	Computed []*DatabaseColumn          `json:"computedColumns,omitempty"`
	Extra    map[string]json.RawMessage `json:"-"`
	// tickedLater are the table's done flags something in the project
	// ticks later, a row button or a rule, which Project.Database fills, so
	// a form for new rows leaves them out (done_flags_form.go).
	tickedLater []string
	// setLater are the table's dates something in the project sets on a
	// row later and its numbers it bumps, which Project.Database fills, so
	// a form for new rows leaves them out (later_fields_form.go).
	setLater []string
}

type DatabaseColumn struct {
	Name string `json:"name"`
	// Label is the column's display name in forms and table headings. Empty
	// means a readable form of Name (see DisplayLabel).
	Label    string `json:"label,omitempty"`
	Type     string `json:"type"`
	Required bool   `json:"required,omitempty"`
	Unique   bool   `json:"unique,omitempty"`
	// Min, Max and Step constrain an integer or real column's values: no
	// value below Min or above Max, and values on Step's multiples counted
	// from Min (or 0). A Database form's slider takes its range from them.
	// See constraints.go.
	Min  *float64 `json:"min,omitempty"`
	Max  *float64 `json:"max,omitempty"`
	Step *float64 `json:"step,omitempty"`
	// ExclusiveMin and ExclusiveMax are bounds a value must be beyond:
	// "exclusiveMin": 0 is more than 0, as a quantity or a price must be
	// (exclusive_bounds.go).
	ExclusiveMin *float64 `json:"exclusiveMin,omitempty"`
	ExclusiveMax *float64 `json:"exclusiveMax,omitempty"`
	// MaxLength is a text column's longest value, in characters.
	MaxLength *int `json:"maxLength,omitempty"`
	// Choices are a text column's allowed values, in order: a status's "To
	// do", "Doing" and "Done" (choices.go).
	Choices []string `json:"choices,omitempty"`
	// ChoiceRenames are the renames of its choices, in the order they were
	// made, so a generated app renames the values its rows hold
	// (choice_renames.go).
	ChoiceRenames []ChoiceRename `json:"choiceRenames,omitempty"`
	// RenamedFrom are the column's former names, oldest first, so a
	// generated app renames the column its table still has by one
	// (database_rename_history.go).
	RenamedFrom []string `json:"renamedFrom,omitempty"`
	// Default fills the column when a new row leaves it empty: "now" for
	// the moment of creation in a date, datetime, time or text column, or a
	// constant (default_now.go).
	Default string `json:"default,omitempty"`
	// OnUpdate "now" sets the column to now on every update of a row, for an
	// updated time (column_on_update.go).
	OnUpdate string `json:"onUpdate,omitempty"`
	// References, Display and OnDelete belong to a "reference" column: the
	// table it points at, the column of that table it shows, and what a
	// delete of the referenced row does (reference_columns.go).
	References string `json:"references,omitempty"`
	Display    string `json:"display,omitempty"`
	OnDelete   string `json:"onDelete,omitempty"`
	// Computed is a computed column's expression over its table's row
	// (computed_columns.go); empty for a stored column.
	Computed string `json:"computed,omitempty"`
	// Format "money" shows a real or integer column as money wherever
	// nothing gives it a format of its own: the column was declared money
	// (money_declared.go).
	Format string `json:"format,omitempty"`
	// Decimals fixes a computed column's decimals in its number or percent
	// format (computed_formats.go).
	Decimals *int `json:"decimals,omitempty"`
	// FillFrom fills a new reference column, on the rows a generated app's
	// database already has, from the row of its table each matches
	// (reference_fill.go).
	FillFrom []ReferenceFill            `json:"fillFrom,omitempty"`
	Extra    map[string]json.RawMessage `json:"-"`
}

type

// DatabaseRows is the current read-only snapshot used by Table and List
// components. Columns use the declared column names.
DatabaseRows struct {
	Columns []string `json:"columns"`
	// IDs contains the primary key for each row, in the same order as Rows.
	IDs  []int64    `json:"ids,omitempty"`
	Rows [][]string `json:"rows"`
	// Types optionally holds each column's declared type, in Columns order.
	// The renderer fills it from the schema, so filters compare booleans and
	// numbers by value.
	Types []string `json:"types,omitempty"`
	// names holds, for reference columns, each id's shown text, from the
	// rows of the table it refers to (reference_names.go).
	names referenceNames
	// labels tells apart, for reference columns, rows that share a name,
	// and reads a name back to its id (reference_name_match.go).
	labels map[int]*referenceNameIndex
	// referenced reads a referenced row's cell for a create's checks, so
	// they see a terms default's due date (check_references.go).
	referenced *checkReferences
	// aliases maps a computed column's label, lower case, to its index
	// (computed_columns.go).
	aliases map[string]int
	// now is the clock these rows' expressions read as now; zero is the
	// rule clock (database_rows_clock.go).
	now time.Time
	// weekStart is the weekStart setting of the project these rows belong
	// to, which week groups, weekly bars and now.weekStart read
	// (week_start.go); "" is locale.
	weekStart string
	// choices holds, by lower-case column name, the declared choices of
	// the source table's columns that have them, in order: a view sorted
	// by one follows its order (view_sort_choices.go).
	choices map[string][]string
}

// NormalizeDatabaseType returns the canonical lower-case type name.
func NormalizeDatabaseType(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

// Key is the stable identifier used by bindings and generated services. Older
// projects use "id"; "name" is accepted as a fallback for hand-written data.
func (t *DatabaseTable) Key() string {
	if t == nil {
		return ""
	}
	return firstNonEmpty(t.ID, t.Name)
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
