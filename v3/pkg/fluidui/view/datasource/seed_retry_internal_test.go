package datasource

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

// seededProduct is a product file that seeds two samples, the second with a quantity
// given as qty, which "lots" is not.
func seededProduct(qty string) string {
	return `{"version": 1, "name": "Product", "table": "product", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true},
	  {"id": "name", "name": "Name", "type": "string"},
	  {"id": "qty", "name": "Qty", "type": "int"}
	], "seed": true, "samples": [{"id": "p1", "name": "Mouse", "qty": 3}, {"id": "p2", "name": "Cable", "qty": ` + qty + `}]}`
}

// A stock line references a product, so a data-source of lines holds the products to
// show its select, seeding them as it opens their table.
const stockLine = `{"version": 1, "name": "Line", "table": "line", "fields": [
  {"id": "id", "name": "ID", "type": "string", "key": true},
  {"id": "product", "name": "Product", "type": "string", "references": "product", "display": "name"}
]}`

// A table whose samples could not be seeded is seeded once they can be. The table is
// made before its samples are put in it, so a sample its field cannot hold leaves it
// there, empty: the next load of the files, with the sample put right, seeds it
// rather than taking an empty table for one that has had its samples. Until then each
// load says why. It is so whether a data-source of the object seeds it or a value of
// another object that reads it.
func TestASeedThatFailedIsSeededWhenTheFileIsPutRight(t *testing.T) {
	for name, sources := range map[string][]view.DataSource{
		"a data-source of it":       {{Node: "products", Name: "products", Object: "product"}},
		"another object reading it": {{Node: "lines", Name: "lines", Object: "line"}},
	} {
		t.Run(name, func(t *testing.T) {
			project := Open(view.NewBindings(), "test", scheduleDatabase(t))
			load := func(qty string) []view.Diagnostic {
				files := fstest.MapFS{
					"data/product" + dataobject.Extension: {Data: []byte(seededProduct(qty))},
					"data/line" + dataobject.Extension:    {Data: []byte(stockLine)},
				}
				return project.Prepare(files, ".", sources, false)
			}
			for attempt := range 2 {
				problems := load(`"lots"`)
				if len(problems) == 0 || !strings.Contains(problems[0].Message, "sample 2") {
					t.Fatalf("load %d of a sample the table cannot hold says %v", attempt+1, problems)
				}
			}
			if problems := load("12"); len(problems) > 0 {
				t.Fatal(problems)
			}
			found, err := (&records{p: project}).All("product")
			if err != nil {
				t.Fatal(err)
			}
			var products []string
			for _, record := range found {
				products = append(products, datalogic.Text(record["name"])+" "+datalogic.Text(record["qty"]))
			}
			slices.Sort(products)
			if !slices.Equal(products, []string{"Cable 12", "Mouse 3"}) {
				t.Fatalf("once the sample was put right the products are %v", products)
			}
		})
	}
}
