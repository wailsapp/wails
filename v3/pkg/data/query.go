package data

import (
	"fmt"
	"strings"
)

// Query says which records to read. It is plain data, and the zero value is every
// record, in the order they were added. Build one with Where, OrderBy and Limit, or
// as a struct. Where a method takes several, each adds to the last: conditions
// gather, and a later Order or Limit replaces an earlier one.
//
// Field names are Go names, checked against the struct however the Query was made.
// One that does not exist is an error, and one that a field used to have is an error
// that gives its name now.
type Query struct {
	// Where holds what a record must satisfy, all of it.
	Where []Condition
	// Order is field names, most significant first, each with a leading - to reverse
	// it. Text sorts ignoring ASCII case. Records that tie stay in the order they
	// were added.
	Order []string
	// Limit is the most records to read. Zero is no limit.
	Limit int
}

// Condition compares a field with a value. Op is one of = != < <= > >= or contains,
// which finds text anywhere in a text field, ignoring ASCII case. Value is of the
// field's type, or a number where the field is one. Fields held as JSON or bytes
// cannot be compared.
type Condition struct {
	Field, Op string
	Value     any
}

// Where is a Query for records whose field compares with value:
//
//	notes.List(data.Where("Done", "=", false), data.OrderBy("-Made"), data.Limit(50))
func Where(field, op string, value any) Query {
	return Query{Where: []Condition{{Field: field, Op: op, Value: value}}}
}

// OrderBy is a Query that sorts by the given fields. A leading - reverses one.
func OrderBy(fields ...string) Query { return Query{Order: fields} }

// Limit is a Query for at most n records.
func Limit(n int) Query { return Query{Limit: n} }

// plan is a Query checked against a table, as SQL.
type plan struct {
	where, order string
	args         []any
}

// named finds a field by its Go name.
func (t *table) named(name string) (*field, error) {
	if f := t.byName[name]; f != nil {
		return f, nil
	}
	if now, renamed := t.former[name]; renamed {
		return nil, &SchemaError{Table: t.name, Field: name, Problem: fmt.Sprintf("this is an old name: the field is called %s now", now)}
	}
	return nil, &SchemaError{Table: t.name, Field: name, Problem: "the struct has no such field"}
}

func (t *table) plan(queries []Query) (plan, error) {
	var (
		result     plan
		conditions []string
		order      []string
		limit      int
	)
	for _, q := range queries {
		for _, c := range q.Where {
			f, err := t.named(c.Field)
			if err != nil {
				return plan{}, err
			}
			condition, arg, err := f.condition(c)
			if err != nil {
				return plan{}, err
			}
			conditions = append(conditions, condition)
			result.args = append(result.args, arg)
		}
		if q.Order != nil {
			order = q.Order
		}
		if q.Limit != 0 {
			limit = q.Limit
		}
	}
	if limit < 0 {
		return plan{}, fmt.Errorf("data: %d is not a limit", limit)
	}
	if len(conditions) > 0 {
		result.where = " WHERE " + strings.Join(conditions, " AND ")
	}
	sorts := make([]string, 0, len(order)+1)
	for _, name := range order {
		direction := ""
		if rest, reversed := strings.CutPrefix(name, "-"); reversed {
			name, direction = rest, " DESC"
		}
		f, err := t.named(name)
		if err != nil {
			return plan{}, err
		}
		switch f.kind {
		case kindJSON, kindBlob:
			return plan{}, fmt.Errorf("data: %s is held as %s, and cannot be sorted", name, f.kind)
		case kindText:
			direction = " COLLATE NOCASE" + direction
		}
		sorts = append(sorts, quote(f.column)+direction)
	}
	result.order = " ORDER BY " + strings.Join(append(sorts, "_rowid_"), ", ")
	if limit > 0 {
		result.order += fmt.Sprintf(" LIMIT %d", limit)
	}
	return result, nil
}

// condition writes one Condition as SQL.
func (f *field) condition(c Condition) (string, any, error) {
	if f.kind == kindJSON || f.kind == kindBlob {
		return "", nil, fmt.Errorf("data: %s is held as %s, and cannot be compared", f.name, f.kind)
	}
	switch c.Op {
	case "=", "!=", "<", "<=", ">", ">=":
		value, err := f.comparable(c.Value)
		return quote(f.column) + " " + c.Op + " ?", value, err
	case "contains":
		text, ok := c.Value.(string)
		if f.kind != kindText || !ok {
			return "", nil, fmt.Errorf("data: contains compares text, not %s with a %T", f.name, c.Value)
		}
		return quote(f.column) + ` LIKE ? ESCAPE '\'`, "%" + likeEscaper.Replace(text) + "%", nil
	}
	return "", nil, fmt.Errorf("data: %q is not a comparison", c.Op)
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
