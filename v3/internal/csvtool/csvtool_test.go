package csvtool

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

const order = `{
  "version": 1,
  "name": "Order",
  "table": "order",
  "locale": "de-DE",
  "fields": [
    {"id": "id", "name": "ID", "type": "string", "key": true},
    {"id": "customer", "name": "Customer", "type": "string", "required": true},
    {"id": "total", "name": "Total", "type": "money", "currency": "EUR"},
    {"id": "due", "name": "Due", "type": "time"},
    {"id": "paid", "name": "Paid", "type": "bool"}
  ],
  "samples": [{"customer": "Ada", "total": 1234.5, "due": "2026-03-01", "paid": true}],
  "seed": true
}`

func orderViews(t *testing.T) string {
	t.Helper()
	views := filepath.Join(t.TempDir(), "views")
	if err := os.MkdirAll(filepath.Join(views, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(views, "data", "order.data.json"), []byte(order), 0o644); err != nil {
		t.Fatal(err)
	}
	return views
}

// The samples export as the database does once they are its records: the same cells
// for money in a locale, dates and yes or no. What is exported imports back as it was,
// into the samples or the database.
func TestAnExportOfTheSamplesIsTheDatabasesAndImportsBack(t *testing.T) {
	views := orderViews(t)
	samples, err := ExportCSV(views, "order", "")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "data.db")
	if none, err := ExportCSV(views, "order", path); err != nil || none.From != Samples {
		t.Fatalf("with no database the export is from %q: %v", none.From, err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("an export made a database")
	}
	db, err := data.OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := datasource.ExportCSV(db, os.DirFS(views), ".", "order"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	stored, err := ExportCSV(views, "order", path)
	if err != nil {
		t.Fatal(err)
	}
	if stored.From != Database || stored.CSV != samples.CSV || samples.Rows != 1 {
		t.Fatalf("the database exports\n%s(from %s), the samples\n%s", stored.CSV, stored.From, samples.CSV)
	}

	back, err := ImportCSV(views, "order", []byte(samples.CSV), "")
	if err != nil || back.Imported != 1 || back.Into != Samples {
		t.Fatalf("the export imported back as %+v: %v", back, err)
	}
	want := map[string]any{"customer": "Ada", "total": 1234.5, "due": "2026-03-01", "paid": true}
	if got := back.Samples[0]; len(got) != len(want) || got["customer"] != "Ada" || got["total"] != 1234.5 || got["paid"] != true || got["due"] == nil {
		t.Fatalf("the export imported back as %v, want %v", got, want)
	}
	into, err := ImportCSV(views, "order", []byte(samples.CSV), path)
	if err != nil || into.Imported != 1 || into.Into != Database {
		t.Fatalf("the export imported into the database as %+v: %v", into, err)
	}
	again, err := ExportCSV(views, "order", path)
	if err != nil || again.Rows != 2 {
		t.Fatalf("after the import the database exports %+v: %v", again, err)
	}

	// A person's spreadsheet writes money in the object's locale, as its forms read it.
	for _, into := range []string{"", path} {
		german, err := ImportCSV(views, "order", []byte("Customer;Total\nBo;1.234,50 €\nCy;4,50\nDi;viel\n"), into)
		if err != nil || german.Imported != 2 || len(german.Skipped) != 1 || german.Skipped[0].Problem != "Total: viel is not an amount of money" {
			t.Fatalf("German money into %q imported as %+v: %v", into, german, err)
		}
		if into == "" && (german.Samples[0]["total"] != 1234.5 || german.Samples[1]["total"] != 4.5) {
			t.Fatalf("German money was read as %v", german.Samples)
		}
	}
	last, err := ExportCSV(views, "order", path)
	if err != nil || last.Rows != 4 || !strings.Contains(last.CSV, "Bo,1234.5,") {
		t.Fatalf("after German money the database exports %+v: %v", last, err)
	}
}
