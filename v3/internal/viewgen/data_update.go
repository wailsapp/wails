package viewgen

import (
	"slices"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// UpdateObject makes a change to an object that has no command of its own, such as a
// field's label or type, or the object's computed values and samples, and writes the
// object as the commands write theirs: checked, in the file's own key order, and
// synced, so that the generated struct, views_gen.go and the manifest follow it.
// Constructor's Database tab makes these changes. Nothing is written when change
// fails or leaves the object invalid.
//
// A change that renames a field or a computed value is followed everywhere, as
// RenameField and RenameComputed follow theirs, and one that removes one that anything
// names is refused, as RemoveField and RemoveComputed refuse it, as is one that takes
// away a reference a rule reads through.
func UpdateObject(dir, file string, change func(*dataobject.Object) error) (Change, error) {
	object, err := LoadObject(dir, file)
	if err != nil {
		return Change{}, err
	}
	before := namesOf(object)
	beforeObject := cloneNames(object)
	if err := change(object); err != nil {
		return Change{}, err
	}
	renamed, removed := before.changes(namesOf(object))
	for _, gone := range removed {
		uses, err := nameUses(dir, beforeObject, gone.name, gone.field)
		if err != nil {
			return Change{}, err
		}
		if len(uses) > 0 {
			return Change{}, &NameInUse{object.Name, gone.name.goName, uses}
		}
	}
	if err := object.Validate(); err != nil {
		return Change{}, err
	}
	others, err := readObjects(dir)
	if err != nil {
		return Change{}, err
	}
	for i, other := range others {
		if other.File == object.File {
			others[i] = object
		}
	}
	if err := dataobject.Check(others); err != nil {
		return Change{}, err
	}
	if err := referencesInUse(withObject(others, beforeObject), others, beforeObject, object); err != nil {
		return Change{}, err
	}
	if err := storeObject(dir, object); err != nil {
		return Change{}, err
	}
	files := []string{relativeObject(file)}
	var problems []string
	if len(renamed) > 0 {
		written, left, err := renameNames(dir, object, renamed)
		if err != nil {
			return Change{}, err
		}
		files, problems = append(files, written...), left
	}
	done, err := finish(dir, object, false, Change{Files: files})
	done.Problems = append(problems, done.Problems...)
	return done, err
}

// withObject is objects with object in place of the one of its file.
func withObject(objects []*dataobject.Object, object *dataobject.Object) []*dataobject.Object {
	objects = slices.Clone(objects)
	for i, other := range objects {
		if other.File == object.File {
			objects[i] = object
		}
	}
	return objects
}

// objectNames are an object's fields and computed values, by ID.
type objectNames map[string]namedThing

type namedThing struct {
	name  aName
	field *dataobject.Field // nil for a computed value
}

func namesOf(object *dataobject.Object) objectNames {
	names := objectNames{}
	for i := range object.Fields {
		field := object.Fields[i]
		names["field "+field.ID] = namedThing{aName{field.Name, field.ID}, &field}
	}
	for _, value := range object.Computed {
		names["computed "+value.ID] = namedThing{aName{value.Name, value.ID}, nil}
	}
	return names
}

type objectRename struct {
	change nameChange
	field  bool
}

// changes are what a change renamed and what it removed, by ID.
func (n objectNames) changes(after objectNames) (renamed []objectRename, removed []namedThing) {
	for _, key := range sortedKeys(n) {
		was := n[key]
		now, kept := after[key]
		switch {
		case !kept:
			removed = append(removed, was)
		case now.name.goName != was.name.goName:
			renamed = append(renamed, objectRename{nameChange{was.name, now.name.goName}, was.field != nil})
		}
	}
	return renamed, removed
}

// cloneNames copies what the use checks read of an object before a change: its
// fields, computed values and rules.
func cloneNames(object *dataobject.Object) *dataobject.Object {
	copied := *object
	copied.Fields = slices.Clone(object.Fields)
	copied.Computed = slices.Clone(object.Computed)
	copied.Rules = slices.Clone(object.Rules)
	return &copied
}
