package viewgen

import "github.com/wailsapp/wails/v3/internal/dataobject"

// NameIndex answers NameUses from one reading of a project's views and data files. A
// page that asks where each field and computed value it shows is used reads them once,
// not once a name. It is a snapshot: make another after the files change.
type NameIndex struct {
	dir string
	// written are the names the views write for an object's file, as inViews visits them.
	written map[string]writtenNames
	views   *readViewFiles
	objects *readData
}

type readViewFiles struct {
	files []viewFile
	err   error
}

type writtenNames struct {
	names []writtenName
	err   error
}

type writtenName struct {
	use     nameUse
	written string
}

type readData struct {
	objects []*dataobject.Object
	err     error
}

// NewNameIndex makes an index of the project whose data files are in dir. It reads
// nothing until it is asked.
func NewNameIndex(dir string) *NameIndex {
	return &NameIndex{dir: dir, written: map[string]writtenNames{}}
}

// Uses is NameUses(dir, object, name), from what the index has read.
func (x *NameIndex) Uses(object *dataobject.Object, name string) ([]Use, error) {
	if x == nil {
		return nil, nil
	}
	if found, ok := object.Field(name); ok {
		return x.uses(object, aName{found.Name, found.ID}, found)
	}
	if at := FindComputed(object, name); at >= 0 {
		return x.uses(object, aName{object.Computed[at].Name, object.Computed[at].ID}, nil)
	}
	return NameUses(x.dir, object, name) // which says what is wrong
}

// uses is nameUses from the index.
func (x *NameIndex) uses(object *dataobject.Object, named aName, field *dataobject.Field) ([]Use, error) {
	return namedIn(object, named, field, func() ([]writtenName, []viewFile, error) {
		found := x.viewNames(object)
		return found.names, x.views.files, found.err
	}, func() ([]*dataobject.Object, error) {
		if x.objects == nil {
			read, err := readObjects(x.dir)
			x.objects = &readData{read, err}
		}
		return x.objects.objects, x.objects.err
	})
}

// viewNames lists every name the views write that could be one of the object's, the
// first time it is asked for that object's file. The views are read once for all.
func (x *NameIndex) viewNames(object *dataobject.Object) writtenNames {
	if found, ok := x.written[object.File]; ok {
		return found
	}
	if x.views == nil {
		files, err := readViews(x.dir)
		x.views = &readViewFiles{files, err}
	}
	var read writtenNames
	if read.err = x.views.err; read.err == nil {
		read.names, read.err = writtenIn(x.views.files, object)
	}
	x.written[object.File] = read
	return read
}

// writtenInViews is every name the views write that could be one of the object's.
func writtenInViews(dir string, object *dataobject.Object) ([]writtenName, error) {
	files, err := readViews(dir)
	if err != nil {
		return nil, err
	}
	return writtenIn(files, object)
}

func writtenIn(files []viewFile, object *dataobject.Object) ([]writtenName, error) {
	var names []writtenName
	_, err := inViewFiles(files, object, false, func(use nameUse, written string) (string, bool) {
		names = append(names, writtenName{use, written})
		return "", false
	})
	return names, err
}
