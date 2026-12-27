package viewgen

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// NewLink makes a link object between two objects: a data file with a reference to
// each, through which a record of either picks many of the other, as an enrolment
// links students and courses. Its name is file, or the two objects' names joined.
// What the link says of itself, such as a grade, is a field added to it afterwards.
func NewLink(dir, file, from, to string) (Change, error) {
	existing, err := readObjects(dir)
	if err != nil {
		return Change{}, err
	}
	byFile := map[string]*dataobject.Object{}
	var files []string
	for _, object := range existing {
		byFile[object.File] = object
		files = append(files, object.File)
	}
	sides := make([]*dataobject.Object, 2)
	slices.Sort(files)
	for i, name := range []string{from, to} {
		if sides[i] = byFile[name]; sides[i] == nil {
			return Change{}, fmt.Errorf("there is no %s to link: the objects are %s", relativeObject(name), strings.Join(files, ", "))
		}
	}
	if from == to {
		return Change{}, fmt.Errorf("a link joins two objects, and %s is one: a record that picks others of its own object is not offered yet", from)
	}
	if file == "" {
		file = from + "-" + to
	}
	object := dataobject.New(file)
	for _, side := range sides {
		added, _, err := object.AddField(side.Name, side.Key().Type)
		if err != nil {
			return Change{}, err
		}
		field, _ := object.Field(added.Name)
		field.References, field.Required = side.File, true
	}
	if err := object.Validate(); err != nil {
		return Change{}, err
	}
	if _, err := os.Stat(objectPath(dir, file)); err == nil {
		return Change{}, fmt.Errorf("%s already exists", relativeObject(file))
	}
	if err := dataobject.Check(append(existing, object)); err != nil {
		return Change{}, err
	}
	if err := storeObject(dir, object); err != nil {
		return Change{}, err
	}
	return finish(dir, object, false, Change{Files: []string{relativeObject(file)}})
}
