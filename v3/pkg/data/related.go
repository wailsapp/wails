package data

import (
	"fmt"
	"reflect"
)

// A record refers to another by holding its key in a field: a line's Order holds the
// ID of an order. Follow reads the record a field refers to, and Referring the records
// whose field refers to one:
//
//	order, err := data.Follow(lines, line, "Order", orders)
//	...
//	mine, err := lines.Referring("Order", order.ID, data.OrderBy("Product"))
//
// Fields are Go names, as a Query's are, so a field that has been renamed is an error
// that gives its name now, and one that has gone is an error too. Both read the
// database where they are called, as Get and List do. A list on a window that shows
// what a record refers to holds the other store's Rows, and reads it from memory.

// Follow returns the record of to whose key record's field holds, from a store of
// record's type: a line's order. A field holding nothing, or a key with no record, is
// ErrNotFound.
func Follow[T, R any](from *Store[T], record T, field string, to *Store[R]) (R, error) {
	var found R
	f, err := from.table.named(field)
	if err != nil {
		return found, err
	}
	row, err := from.row(&record)
	if err != nil {
		return found, err
	}
	key := row.Field(f.index)
	if key.IsZero() {
		return found, fmt.Errorf("%w: %s refers to no %s, as its %s is empty", ErrNotFound, from.table.name, to.table.name, field)
	}
	return to.Get(key.Interface())
}

// Referring returns the records whose field holds key, the key of a record of another
// store: the lines of an order. More queries narrow or order them, as List's do.
func (s *Store[T]) Referring(field string, key any, queries ...Query) ([]T, error) {
	if _, err := s.table.named(field); err != nil {
		return nil, err
	}
	if key == nil || reflect.ValueOf(key).IsZero() {
		return nil, nil // nothing refers to a record that has no key yet
	}
	return s.List(append([]Query{Where(field, "=", key)}, queries...)...)
}
