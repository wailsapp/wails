package viewgen

import (
	"fmt"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// RenameComputed changes a computed value's name and keeps its ID, as a field's rename
// does, and the views that name it follow: their columns, sorting, filters, formats,
// stats, charts and expressions. Expressions in the data file read a field by its ID,
// and no computed value reads another, so nothing there changes.
func RenameComputed(dir, file, old, name string) (Change, error) {
	object, err := LoadObject(dir, file)
	if err != nil {
		return Change{}, err
	}
	at := FindComputed(object, old)
	if at < 0 {
		return Change{}, fmt.Errorf("%s has no computed value %s", object.Name, old)
	}
	goName := dataobject.GoName(name)
	if !dataobject.IsGoName(goName) {
		return Change{}, fmt.Errorf("%q cannot name a computed value: it must be one word starting with a capital", name)
	}
	from := aName{object.Computed[at].Name, object.Computed[at].ID}
	if goName == from.goName {
		return Change{Object: object.File}, nil
	}
	if _, clash := object.Field(goName); clash {
		return Change{}, fmt.Errorf("%s already has a field %s", object.Name, goName)
	}
	if other := FindComputed(object, goName); other >= 0 && other != at {
		return Change{}, fmt.Errorf("%s already has a computed value %s", object.Name, object.Computed[other].Name)
	}
	object.Computed[at].Name = goName
	if err := storeObject(dir, object); err != nil {
		return Change{}, err
	}
	files, problems, err := renameNames(dir, object, []objectRename{{nameChange{from, goName}, false}})
	if err != nil {
		return Change{}, err
	}
	change, err := finish(dir, object, false, Change{Files: append(files, relativeObject(file))})
	change.Problems = append(problems, change.Problems...)
	return change, err
}

// RemoveComputed takes a computed value out of an object, refusing while a view names
// it, unless force says to: the view then shows nothing in its place. A rule that
// reads it, the object's own by ID or another's through a reference, refuses it with
// force or without.
func RemoveComputed(dir, file, name string, force bool) (Change, error) {
	object, err := LoadObject(dir, file)
	if err != nil {
		return Change{}, err
	}
	at := FindComputed(object, name)
	if at < 0 {
		return Change{}, fmt.Errorf("%s has no computed value %s", object.Name, name)
	}
	value := object.Computed[at]
	uses, err := nameUses(dir, object, aName{value.Name, value.ID}, nil)
	if err != nil {
		return Change{}, err
	}
	refused, left := forcedUses(uses, force)
	if len(refused) > 0 {
		return Change{}, &NameInUse{object.Name, value.Name, refused}
	}
	object.Computed = slices.Delete(object.Computed, at, at+1)
	if err := storeObject(dir, object); err != nil {
		return Change{}, err
	}
	change, err := finish(dir, object, false, Change{Files: []string{relativeObject(file)}})
	change.Problems = append(leftUses(value.Name, left), change.Problems...)
	return change, err
}

// forcedUses splits the uses of something being removed into those that refuse it and
// those force leaves for a person, which show nothing once it has gone. Force does not
// pass a data-source's order, or the field it follows another by, which wails3 edit
// sync cannot make it without, or a computed value or a rule, which stops the
// application running.
func forcedUses(uses []Use, force bool) (refused, left []Use) {
	if !force {
		return uses, nil
	}
	for _, use := range uses {
		if strings.HasPrefix(use.File, dataobject.Folder+"/") || slices.Contains([]string{"order", "follows", "followsBy"}, use.Property) {
			refused = append(refused, use)
		} else {
			left = append(left, use)
		}
	}
	return refused, left
}

// leftUses are the Problems a forced removal leaves.
func leftUses(name string, uses []Use) []string {
	var problems []string
	for _, use := range uses {
		problems = append(problems, fmt.Sprintf("%s still names %s, which has gone, so it shows nothing there", use, name))
	}
	return problems
}
