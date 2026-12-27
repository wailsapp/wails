package data_test

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/data"
)

type (
	invoice struct {
		ID     string `data:"id,key"`
		Number string `data:"number"`
	}
	invoiceLine struct {
		ID      string `data:"id,key"`
		Invoice string `data:"invoice"`
		Product string `data:"product"`
	}
	// invoiceLineRenamed is the line after its Invoice was renamed Bill: the same ID,
	// so the same column and values.
	invoiceLineRenamed struct {
		ID      string `data:"id,key"`
		Bill    string `data:"invoice"`
		Product string `data:"product"`
	}
	// invoiceLineRetired is the line after it stopped referring to an invoice.
	invoiceLineRetired struct {
		ID      string `data:"id,key"`
		Product string `data:"product"`
	}
)

func invoices(t *testing.T, path string) (*data.Store[invoice], *data.Store[invoiceLine]) {
	t.Helper()
	db := openAt(t, path)
	bills, err := data.OpenTable[invoice](db, "invoice")
	must(t, err)
	lines, err := data.OpenTable[invoiceLine](db, "line")
	must(t, err)
	must(t, bills.Put(invoice{ID: "i1", Number: "A-1"}))
	must(t, bills.Put(invoice{ID: "i2", Number: "A-2"}))
	for _, line := range []invoiceLine{{"l1", "i1", "Cable"}, {"l2", "i1", "Hub"}, {"l3", "i2", "Mouse"}, {"l4", "", "Loose"}} {
		must(t, lines.Put(line))
	}
	return bills, lines
}

func TestARecordFollowsAndIsReferredTo(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.db")
	bills, lines := invoices(t, path)
	line, err := lines.Get("l3")
	must(t, err)
	bill, err := data.Follow(lines, line, "Invoice", bills)
	must(t, err)
	if bill.Number != "A-2" {
		t.Fatalf("line l3 follows to %+v", bill)
	}
	loose, err := lines.Get("l4")
	must(t, err)
	if _, err := data.Follow(lines, loose, "Invoice", bills); !errors.Is(err, data.ErrNotFound) {
		t.Fatalf("a line with no invoice follows to %v", err)
	}
	must(t, bills.Delete(bill))
	if _, err := data.Follow(lines, line, "Invoice", bills); !errors.Is(err, data.ErrNotFound) {
		t.Fatalf("a line whose invoice has gone follows to %v", err)
	}

	mine, err := lines.Referring("Invoice", "i1", data.OrderBy("-Product"))
	must(t, err)
	if got := []string{mine[0].Product, mine[1].Product}; len(mine) != 2 || !slices.Equal(got, []string{"Hub", "Cable"}) {
		t.Fatalf("invoice i1's lines are %+v", mine)
	}
	if none, err := lines.Referring("Invoice", ""); err != nil || len(none) != 0 {
		t.Fatalf("a record with no key yet has lines %+v (%v)", none, err)
	}
	_, err = lines.Referring("Product ", "i1")
	schemaFailure(t, err, "no such field")
}

// A reference renamed keeps what it holds, and its old name says what it is now; one
// that has gone from the struct cannot be followed, though its values stay stored.
func TestAReferenceRenamedOrRetired(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.db")
	invoices(t, path)

	db := openAt(t, path)
	bills, err := data.OpenTable[invoice](db, "invoice")
	must(t, err)
	renamed, err := data.OpenTable[invoiceLineRenamed](db, "line")
	must(t, err)
	line, err := renamed.Get("l1")
	must(t, err)
	bill, err := data.Follow(renamed, line, "Bill", bills)
	must(t, err)
	if bill.ID != "i1" {
		t.Fatalf("a renamed reference follows to %+v", bill)
	}
	_, err = data.Follow(renamed, line, "Invoice", bills)
	schemaFailure(t, err, "old name: the field is called Bill now")
	_, err = renamed.Referring("Invoice", "i1")
	schemaFailure(t, err, "old name: the field is called Bill now")
	if mine, err := renamed.Referring("Bill", "i1"); err != nil || len(mine) != 2 {
		t.Fatalf("by its new name, invoice i1 has lines %+v (%v)", mine, err)
	}

	again := openAt(t, path)
	retired, err := data.OpenTable[invoiceLineRetired](again, "line")
	must(t, err)
	others, err := data.OpenTable[invoice](again, "invoice")
	must(t, err)
	kept, err := retired.Get("l1")
	must(t, err)
	_, err = data.Follow(retired, kept, "Invoice", others)
	schemaFailure(t, err, "no such field")
	_, err = retired.Referring("Invoice", "i1")
	schemaFailure(t, err, "no such field")

	back := openAt(t, path)
	restored, err := data.OpenTable[invoiceLine](back, "line")
	must(t, err)
	if mine, err := restored.Referring("Invoice", "i1"); err != nil || len(mine) != 2 {
		t.Fatalf("brought back, the reference holds %+v (%v)", mine, err)
	}
}

// A field that is not there is said, though the key is empty and no record could
// refer to it.
func TestReferringByAFieldThatIsNotThereIsSaidWithNoKey(t *testing.T) {
	db := openAt(t, filepath.Join(t.TempDir(), "app.db"))
	lines, err := data.OpenTable[invoiceLine](db, "line")
	must(t, err)
	_, err = lines.Referring("Bill", "")
	schemaFailure(t, err, "the struct has no such field")
}
