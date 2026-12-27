package main

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

// shotData connects a shot's data-sources to the views folder's data files, over a
// database of its own that the shot seeds and then removes, so a picture shows what
// a first run shows, and a table's where and highlight are worked out as an
// application works them out. A folder with no data files needs none.
func shotData(files fs.FS, bindings *view.Bindings) (done func(), err error) {
	objects, _ := fs.Glob(files, path.Join(dataobject.Folder, "*"+dataobject.Extension))
	if len(objects) == 0 {
		return func() {}, nil
	}
	folder, err := os.MkdirTemp("", "view-shot-")
	if err != nil {
		return nil, err
	}
	db, err := data.OpenFile(filepath.Join(folder, "shot.db"))
	if err != nil {
		os.RemoveAll(folder)
		return nil, err
	}
	datasource.Open(bindings, "shot", db)
	return func() {
		db.Close()
		os.RemoveAll(folder)
	}, nil
}
