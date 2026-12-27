package datasource

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/datacsv"
	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/data"
)

// forwardOnlyInvoices is an app's invoices, whose status only moves forward, holding
// one invoice of Ada's at Draft, and how to save it with some of its fields changed,
// as a form or a row button saves the record it holds: what is refused, or "".
func forwardOnlyInvoices(t *testing.T) (*Source[any], func(values map[string]any) string) {
	t.Helper()
	invoice, err := dataobject.Parse("invoice", []byte(`{"version": 1, "name": "Invoice", "table": "invoice", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "customer", "name": "Customer", "type": "string"},
	  {"id": "status", "name": "Status", "type": "string", "choices": ["Draft", "Sent", "Paid"]}
	]}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := datalogic.SetForwardOnly(invoice, "status", true); err != nil {
		t.Fatal(err)
	}
	content, err := dataobject.Marshal(invoice)
	if err != nil {
		t.Fatal(err)
	}
	project := projectOf(t, map[string]string{"invoice": string(content)})
	invoices := sourceOf(t, project, "invoice")
	if said := saved(t, invoices, map[string]any{"customer": "Ada", "status": "Draft"}); said != "" {
		t.Fatal(said)
	}
	change := func(values map[string]any) string {
		t.Helper()
		found, err := invoices.Store.List()
		if err != nil || len(found) != 1 {
			t.Fatalf("the invoices are %v, %v", found, err)
		}
		record, err := setValues(found[0], values)
		if err != nil {
			t.Fatal(err)
		}
		if err := invoices.Save(record); err != nil {
			return err.Error()
		}
		return ""
	}
	return invoices, change
}

// An invoice in the app moves forward through its status as in Preview: Sent cannot go
// back to Draft, nor be cleared on the way there.
func TestTheAppKeepsAForwardOnlyStatusMovingForward(t *testing.T) {
	invoices, change := forwardOnlyInvoices(t)
	move := func(status string) string { t.Helper(); return change(map[string]any{"status": status}) }
	if said := move("Sent"); said != "" {
		t.Fatalf("Draft to Sent: %s", said)
	}
	for _, back := range []string{"Draft", ""} {
		if said := move(back); said == "" {
			t.Fatalf("a sent invoice moved back to %q", back)
		}
	}
	if found, _ := invoices.Store.List(); len(found) != 1 || datalogic.Values(found[0])["status"] != "Sent" {
		t.Fatalf("the invoices are %v", found)
	}
}

// A sent invoice whose customer alone changes is saved, and stays Sent: the app gives
// its rules the whole record, as its struct holds it, so the status the save leaves
// alone is no step back.
func TestTheAppSavesASentInvoiceWhoseCustomerAloneChanges(t *testing.T) {
	invoices, change := forwardOnlyInvoices(t)
	if said := change(map[string]any{"status": "Sent"}); said != "" {
		t.Fatalf("Draft to Sent: %s", said)
	}
	if said := change(map[string]any{"customer": "Bea"}); said != "" {
		t.Fatalf("changing only the customer of a sent invoice was refused: %s", said)
	}
	found, _ := invoices.Store.List()
	if len(found) != 1 {
		t.Fatalf("the invoices are %v", found)
	}
	if values := datalogic.Values(found[0]); values["customer"] != "Bea" || values["status"] != "Sent" {
		t.Fatalf("the invoice is %v, want Bea's, still Sent", values)
	}
}

// An import only adds records, so a file of customers is no update of a sent invoice:
// its rows are new invoices, and the sent one is kept as it was.
func TestTheAppImportsCustomersBesideASentInvoice(t *testing.T) {
	invoices, change := forwardOnlyInvoices(t)
	if said := change(map[string]any{"status": "Sent"}); said != "" {
		t.Fatalf("Draft to Sent: %s", said)
	}
	file, err := datacsv.Parse([]byte("Customer\nBea\n"))
	if err != nil {
		t.Fatal(err)
	}
	if report := invoices.importRows(file); report.Failed != "" || report.Imported != 1 || len(report.Problems) > 0 {
		t.Fatalf("the import reports %d imported, %q failed, problems:\n%s", report.Imported, report.Failed, report.Details())
	}
	found, _ := invoices.Store.List()
	var sent, imported int
	for _, record := range found {
		switch values := datalogic.Values(record); {
		case values["customer"] == "Ada" && values["status"] == "Sent":
			sent++
		case values["customer"] == "Bea":
			imported++
		}
	}
	if len(found) != 2 || sent != 1 || imported != 1 {
		t.Fatalf("the invoices are %v, want Ada's still Sent and Bea's new", found)
	}
}

// A save of a record the table holds is an update whichever way its struct names its
// integer key: tagged key, or a field called ID, as the store takes either.
func TestASaveOfAHeldRecordIsAnUpdateByEitherKey(t *testing.T) {
	type tagged struct {
		Number int    `data:"number,key"`
		Status string `data:"status"`
	}
	type named struct {
		ID     int64
		Status string `data:"status"`
	}
	db := scheduleDatabase(t)
	first, err := data.OpenTable[tagged](db, "tagged")
	if err != nil {
		t.Fatal(err)
	}
	held, err := first.Add(tagged{Status: "Draft"})
	if err != nil {
		t.Fatal(err)
	}
	if write, before := (&Source[tagged]{}).prior(first, held); write != "update" || before == nil {
		t.Fatalf("a held record tagged key is a %s", write)
	}
	second, err := data.OpenTable[named](db, "named")
	if err != nil {
		t.Fatal(err)
	}
	other, err := second.Add(named{Status: "Draft"})
	if err != nil {
		t.Fatal(err)
	}
	if write, before := (&Source[named]{}).prior(second, other); write != "update" || before == nil {
		t.Fatalf("a held record keyed by ID is a %s", write)
	}
	if write, _ := (&Source[named]{}).prior(second, named{Status: "New"}); write != "create" {
		t.Fatalf("a new record is a %s", write)
	}
}
