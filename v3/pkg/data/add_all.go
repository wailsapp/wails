package data

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// AddAll is Add for many new records, in one transaction: all land or none do, and the
// lists from Rows change once. Each record without an ID gets one, as Add gives it,
// and each is checked against the unique fields, the records before it in values
// included, from one reading of what the records hold rather than one a record. It
// returns the records as stored, and still does beside an error that says they landed
// but a list could not be read. It is what an import writes with.
func (s *Store[T]) AddAll(values []T) ([]T, error) {
	values = slices.Clone(values)
	type added struct {
		row      reflect.Value
		values   []any
		numbered bool
	}
	rows := make([]added, len(values))
	for i := range values {
		row, err := s.row(&values[i])
		if err != nil {
			return nil, err
		}
		key := row.Field(s.table.key.index)
		if key.IsZero() && s.table.key.kind == kindText {
			key.SetString(NewID())
		}
		if err := beforeSave(row); err != nil {
			return nil, err
		}
		written, err := s.table.values(row)
		if err != nil {
			return nil, err
		}
		rows[i] = added{row: row, values: written, numbered: key.IsZero() && s.table.key.kind == kindInt}
	}
	if len(rows) == 0 {
		return values, nil
	}
	unique := s.uniqueFields()
	keyAt := slices.Index(s.table.fields, s.table.key)
	numbers := make([]int64, len(rows))
	err := s.write(func(tx *sql.Tx) error {
		held, err := s.heldUnique(tx, unique)
		if err != nil {
			return err
		}
		for i, r := range rows {
			holder := fmt.Sprintf("new %d", i) // a numbered record is no record yet
			if !r.numbered {
				holder = sameKey(r.values[keyAt])
			}
			for _, at := range unique {
				value := r.values[at]
				if value == nil || value == "" {
					continue
				}
				if other, found := held[at][sameKey(value)]; found && other != holder {
					return &TakenError{Field: s.table.fields[at].name}
				}
			}
			for _, at := range unique {
				if value := r.values[at]; value != nil && value != "" {
					held[at][sameKey(value)] = holder
				}
			}
			statement, inserted := s.table.insert, r.values
			if r.numbered {
				statement, inserted = s.table.insertWithoutKey(r.values)
			}
			result, err := tx.Exec(statement, inserted...)
			if err != nil {
				return err
			}
			if r.numbered {
				if numbers[i], err = result.LastInsertId(); err != nil {
					return err
				}
			}
		}
		return nil
	})
	// Records that landed come back with their IDs, even when a list could not be read
	// after: they are stored, and adding them again would add them twice.
	var landed *landedError
	if err != nil && !errors.As(err, &landed) {
		return nil, err
	}
	stored := make([]T, len(rows))
	for i, r := range rows {
		if r.numbered {
			key := r.row.Field(s.table.key.index)
			if key.CanInt() {
				key.SetInt(numbers[i])
			} else {
				key.SetUint(uint64(numbers[i]))
			}
		}
		stored[i] = s.value(r.row)
	}
	return stored, err
}

// heldUnique reads what the records hold in the unique fields, in one query: for each
// field, by position in table.fields, the values it holds, each with the key of the
// record holding it, both as sameKey gives them.
func (s *Store[T]) heldUnique(tx *sql.Tx, unique []int) (map[int]map[string]string, error) {
	held := make(map[int]map[string]string, len(unique))
	if len(unique) == 0 {
		return held, nil
	}
	columns := []string{quote(s.table.key.column)}
	for _, at := range unique {
		held[at] = map[string]string{}
		columns = append(columns, quote(s.table.fields[at].column))
	}
	rows, err := tx.Query(fmt.Sprintf("SELECT %s FROM %s", strings.Join(columns, ", "), quote(s.table.name)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values := make([]any, len(columns))
	pointers := make([]any, len(columns))
	for i := range values {
		pointers[i] = &values[i]
	}
	for rows.Next() {
		if err := rows.Scan(pointers...); err != nil {
			return nil, err
		}
		holder := sameKey(values[0])
		for i, at := range unique {
			if value := values[i+1]; value != nil && value != "" {
				held[at][sameKey(value)] = holder
			}
		}
	}
	return held, rows.Err()
}

// sameKey is a value as SQLite's = compares it with another of a column: text by its
// bytes, and a whole number the same whether it is held as an integer or a real.
func sameKey(value any) string {
	switch v := value.(type) {
	case string:
		return "t" + v
	case []byte:
		return "b" + string(v)
	case int64:
		return "n" + strconv.FormatInt(v, 10)
	case float64:
		// A whole float an int64 can hold is that integer: an integer column stores it
		// as one, as it may hold one from before the field was a float, and SQLite
		// compares the two exactly, so integers a float cannot tell apart stay apart.
		if v == math.Trunc(v) && v >= -(1<<63) && v < 1<<63 {
			return "n" + strconv.FormatInt(int64(v), 10)
		}
		return "n" + strconv.FormatFloat(v, 'g', -1, 64)
	}
	return fmt.Sprintf("%T%v", value, value)
}
