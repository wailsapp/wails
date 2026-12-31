package datasource_test

import (
	"path/filepath"
	"testing"
)

// After an Add, New product starts a new record: the form empties, and what is typed
// next is a second product, not an edit of the first.
func TestNewProductClearsTheFormAfterAnAdd(t *testing.T) {
	for _, generated := range []bool{true, false} {
		t.Run(map[bool]string{true: "generated struct", false: "type made from the file"}[generated], func(t *testing.T) {
			db := database(t, filepath.Join(t.TempDir(), "stock.db"))
			w := stockWindow(t, db, generated)
			w.until("the seeded rows", func() bool { return len(w.tableRows()) == 3 })
			w.typeInto("name", "Stand")
			w.typeInto("qty", "2")
			w.typeInto("price", "15.25")
			w.press("add")
			w.until("the added row", func() bool { return len(w.tableRows()) == 4 })
			w.press("new")
			w.until("an empty form", func() bool { return w.value("name") == "" })
			if got := w.value("qty"); got != "0" && got != "" {
				t.Fatalf("New left qty as %q", got)
			}
			w.typeInto("name", "Lamp")
			w.typeInto("price", "9")
			w.press("add")
			w.until("a fifth row", func() bool { return len(w.tableRows()) == 5 })
		})
	}
}
