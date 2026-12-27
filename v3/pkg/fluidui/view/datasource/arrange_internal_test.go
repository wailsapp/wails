package datasource

import (
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

const arrangedProduct = `{"version": 1, "name": "Product", "table": "product", "fields": [
	{"id": "id", "name": "ID", "type": "string", "key": true},
	{"id": "name", "name": "Name", "type": "string"},
	{"id": "qty", "name": "Qty", "type": "float64"},
	{"id": "price", "name": "Price", "type": "float64"}
], "computed": [{"id": "value", "name": "Value", "expr": "EXPR"}]}`

// A data-source ordered by a computed value follows its records through a watcher.
// Each time its file changes it reconnects, and the watcher it had must go with the
// rows it watched, or every change of the file leaves one behind that arranges every
// record on every write.
func TestAReconnectedSourceLetsGoOfItsArrangement(t *testing.T) {
	db, err := data.OpenFile(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	before := arranging.Load()
	project := Open(view.NewBindings(), "test", db)
	sources := []view.DataSource{{Node: "data", Name: "products", Object: "product", Order: []string{"-value"}}}
	for i, expr := range []string{"qty * price", "round(qty * price, 2)", "qty * price + 1"} {
		files := fstest.MapFS{"data/product.data.json": {Data: []byte(strings.Replace(arrangedProduct, "EXPR", expr, 1))}}
		if problems := project.Prepare(files, ".", sources, false); len(problems) > 0 {
			t.Fatal(problems)
		}
		if got := arranging.Load() - before; got != 1 {
			t.Fatalf("after %d connections, %d arrangements follow their records", i+1, got)
		}
	}
}
