package importer_test

import (
	"io/fs"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

// checkData reads a views folder's data files as wails3 edit check does.
func checkData(files fs.FS) []string {
	paths, _ := fs.Glob(files, path.Join(dataobject.Folder, "*"+dataobject.Extension))
	var problems []string
	var objects []*dataobject.Object
	for _, file := range paths {
		content, err := fs.ReadFile(files, file)
		var object *dataobject.Object
		if err == nil {
			object, err = dataobject.Parse(strings.TrimSuffix(path.Base(file), dataobject.Extension), content)
		}
		if err == nil {
			err = object.Validate()
		}
		if err != nil {
			problems = append(problems, err.Error())
			continue
		}
		objects = append(objects, object)
	}
	if err := dataobject.Check(objects); err != nil {
		problems = append(problems, err.Error())
	}
	// The objects compile together, so that a value can read the others' records.
	if _, err := datalogic.CompileSet(objects); err != nil {
		problems = append(problems, err.Error())
	}
	return problems
}

// openData gives b a project on a database of its own, as a development run has, so
// that a view's data-sources connect to its data files.
func openData(t *testing.T, b *view.Bindings) *data.DB {
	t.Helper()
	db, err := data.OpenFile(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	datasource.Open(b, "imported", db)
	return db
}
