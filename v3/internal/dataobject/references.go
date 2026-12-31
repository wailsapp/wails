package dataobject

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// A field that references another object holds the key of one of its records, as a
// line holds its order's. The reference is all a data file says: what a record reads
// through it (order.number) and the records that refer to it (sum(lines.amount)) are
// worked out by internal/datalogic, and a form offers the referenced records to choose
// from by the field Shown gives.

// checkReferences reports every reference among objects that has nothing to point at:
// an object that is not there, a key of another type, or a display that is not one of
// the referenced object's fields.
func checkReferences(objects []*Object) error {
	byFile := map[string]*Object{}
	for _, object := range objects {
		byFile[object.File] = object
	}
	var problems []error
	for _, object := range objects {
		for _, field := range object.Fields {
			if field.References == "" {
				continue
			}
			fail := func(format string, args ...any) {
				problems = append(problems, fmt.Errorf("%s%s: field %s %s", object.File, Extension, field.Name, fmt.Sprintf(format, args...)))
			}
			target, found := byFile[field.References]
			if !found {
				fail("references %s, and there is no %s%s. The objects are %s", field.References, field.References, Extension, strings.Join(fileNames(objects), ", "))
				continue
			}
			key := target.Key()
			want, _ := TypeNamed(key.Type)
			have, _ := TypeNamed(field.Type)
			if want.Go != have.Go {
				fail("references %s, whose key %s is %s, so it must be %s too, not %s", target.File, key.Name, key.Type, key.Type, field.Type)
			}
			if field.Display == "" {
				continue
			}
			if shown, known := target.Field(field.Display); known {
				if shown.References != "" {
					fail("shows %s's %s, which references %s: show a field that holds a value of its own", target.File, shown.Name, shown.References)
				}
				continue
			}
			if slices.ContainsFunc(target.Retired, func(retired Field) bool { return retired.ID == field.Display || retired.Name == field.Display }) {
				fail("shows %s's %s, which was retired: show another of its fields, %s", target.File, field.Display, strings.Join(fieldNames(target), ", "))
				continue
			}
			fail("shows %q, which is not a field of %s: its fields are %s", field.Display, target.File, strings.Join(fieldNames(target), ", "))
		}
	}
	return errors.Join(problems...)
}

// Shown is the field of o that shows for one of its records where another object
// references it: display, a field's ID or name, if o has it, and otherwise o's first
// string field after its key, and otherwise its key.
func (o *Object) Shown(display string) Field {
	if display != "" {
		if field, known := o.Field(display); known {
			return *field
		}
	}
	for _, field := range o.Fields {
		if !field.Key && field.References == "" && (field.Type == "string" || field.Type == "text") {
			return field
		}
	}
	return o.Key()
}

// ReferenceFields lists o's fields that reference another object.
func (o *Object) ReferenceFields() []Field {
	var fields []Field
	for _, field := range o.Fields {
		if field.References != "" {
			fields = append(fields, field)
		}
	}
	return fields
}

func fileNames(objects []*Object) []string {
	names := make([]string, 0, len(objects))
	for _, object := range objects {
		names = append(names, object.File)
	}
	slices.Sort(names)
	return names
}

func fieldNames(object *Object) []string {
	names := make([]string, 0, len(object.Fields))
	for _, field := range object.Fields {
		if !field.Key {
			names = append(names, field.ID)
		}
	}
	return names
}
