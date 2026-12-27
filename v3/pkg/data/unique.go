package data

import (
	"database/sql"
	"fmt"
	"reflect"
)

// TakenError is a write refused because another record already has the value it
// gives a field the store keeps unique. Nothing of the write was stored.
type TakenError struct {
	// Field is the field's name in Go.
	Field string
}

func (e *TakenError) Error() string {
	return fmt.Sprintf("data: another record already has this %s", e.Field)
}

// Unique keeps the values of fields, named as in Go, unique among the store's
// records: a write that gives a record the value another has is refused with a
// *TakenError, and stores nothing. Empty text is no one's. The check is made inside
// the write, under the database's write lock, so two writes at one moment cannot both
// get through. Calling it again replaces the fields.
func (s *Store[T]) Unique(fields ...string) error {
	unique := make([]int, 0, len(fields))
	for _, name := range fields {
		f := s.table.byName[name]
		if f == nil {
			return fmt.Errorf("data: %s has no field %s", typeName(s.table.row), name)
		}
		if f == s.table.key {
			continue // the key is unique already
		}
		for i, candidate := range s.table.fields {
			if candidate == f {
				unique = append(unique, i)
			}
		}
	}
	root := s.shared()
	root.mu.Lock()
	root.unique = unique
	root.mu.Unlock()
	return nil
}

// uniqueFields are the positions in table.fields of the fields Unique keeps unique.
func (s *Store[T]) uniqueFields() []int {
	root := s.shared()
	root.mu.Lock()
	defer root.mu.Unlock()
	return root.unique
}

// taken refuses a row, given as the values table.values writes, whose value of a
// unique field another record has. key is the row's key as written, or nil for a row
// the database is about to number, which no record is yet.
func (s *Store[T]) taken(tx *sql.Tx, unique []int, values []any, key any) error {
	for _, at := range unique {
		f := s.table.fields[at]
		value := values[at]
		if value == nil || reflect.ValueOf(value).Kind() == reflect.String && value == "" {
			continue
		}
		query := fmt.Sprintf("SELECT 1 FROM %s WHERE %s = ?", quote(s.table.name), quote(f.column))
		args := []any{value}
		if key != nil {
			query += fmt.Sprintf(" AND %s <> ?", quote(s.table.key.column))
			args = append(args, key)
		}
		var found int
		switch err := tx.QueryRow(query+" LIMIT 1", args...).Scan(&found); err {
		case nil:
			return &TakenError{Field: f.name}
		case sql.ErrNoRows:
		default:
			return err
		}
	}
	return nil
}
