package datalogic_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datacsv"
	"github.com/wailsapp/wails/v3/internal/datalogic"
)

// invoiceNotedFile is the invoices' data file with a note, which a rule sets on every
// update before the status's forward-only rules run.
var invoiceNotedFile = strings.NewReplacer(
	`{"id": "customer", "name": "Customer", "type": "string"},`,
	`{"id": "customer", "name": "Customer", "type": "string"}, {"id": "note", "name": "Note", "type": "string"},`,
	`"rules": [`,
	`"rules": [{"id": "touched", "on": ["update"], "actions": [{"type": "record.set", "params": {"field": "note", "value": "changed"}}]},`,
).Replace(invoiceFile)

// sentInvoice is memory holding one invoice, moved forward to Sent, and its key.
func sentInvoice(t *testing.T, file string) (*datalogic.Memory, any) {
	t.Helper()
	invoices := object(t, "invoice", file)
	if err := datalogic.SetForwardOnly(invoices, "status", true); err != nil {
		t.Fatal(err)
	}
	memory, err := datalogic.NewMemory(invoices)
	if err != nil {
		t.Fatal(err)
	}
	stored, _, err := memory.Save("invoice", map[string]any{"customer": "Ada", "status": "Draft"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := memory.Write("invoice", "update", map[string]any{"id": stored["id"], "status": "Sent"}); err != nil {
		t.Fatal(err)
	}
	return memory, stored["id"]
}

// An update that changes only the customer of a sent invoice is no step back, by
// whichever way it reaches memory: each gives the rules the whole record, its status
// with it, so the forward-only rules let it through and the invoice stays Sent.
func TestChangingOnlyTheCustomerKeepsAForwardOnlyStatus(t *testing.T) {
	for _, c := range []struct {
		name, file string
		update     func(memory *datalogic.Memory, key any) (map[string]any, error)
	}{
		{"a save of the record as stored, as Preview's form gives it", invoiceFile, func(memory *datalogic.Memory, key any) (map[string]any, error) {
			record := memory.Find("invoice", key)
			record["customer"] = "Bea"
			stored, _, err := memory.Save("invoice", record)
			return stored, err
		}},
		{"a save with the links a form picks", invoiceFile, func(memory *datalogic.Memory, key any) (map[string]any, error) {
			record := memory.Find("invoice", key)
			record["customer"] = "Bea"
			outcome, err := memory.SaveLinked("invoice", record, nil)
			return outcome.Stored, err
		}},
		{"a write naming only the customer, as Preview's row buttons and simulate write", invoiceFile, func(memory *datalogic.Memory, key any) (map[string]any, error) {
			outcome, err := memory.Write("invoice", "update", map[string]any{"id": key, "customer": "Bea"})
			return outcome.Stored, err
		}},
		{"a write whose own rule sets another field", invoiceNotedFile, func(memory *datalogic.Memory, key any) (map[string]any, error) {
			outcome, err := memory.Write("invoice", "update", map[string]any{"id": key, "customer": "Bea"})
			if err == nil && outcome.Stored["note"] != "changed" {
				return nil, errors.New("the rule before the write did not set the note")
			}
			return outcome.Stored, err
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			memory, key := sentInvoice(t, c.file)
			stored, err := c.update(memory, key)
			if err != nil {
				t.Fatalf("changing only the customer was refused: %v", err)
			}
			if stored["customer"] != "Bea" || stored["status"] != "Sent" {
				t.Fatalf("stored %v, want Bea's invoice still Sent", stored)
			}
			if held := memory.Find("invoice", key); held["customer"] != "Bea" || held["status"] != "Sent" {
				t.Fatalf("memory holds %v, want Bea's invoice still Sent", held)
			}
		})
	}
}

// Save is given the whole record, and stores it as given: a record without its status
// would store the invoice with none, so it is a clear, and refused, as one of Sent to
// nothing is.
func TestASaveWithoutTheStatusIsAClear(t *testing.T) {
	memory, key := sentInvoice(t, invoiceFile)
	_, _, err := memory.Save("invoice", map[string]any{"id": key, "customer": "Bea"})
	var refusal *datalogic.RuleRefusal
	if !errors.As(err, &refusal) || refusal.Field != "status" {
		t.Fatalf("a save that would store no status = %v, want it refused by the status", err)
	}
	if held := memory.Find("invoice", key); held["customer"] != "Ada" || held["status"] != "Sent" {
		t.Fatalf("memory holds %v, want Ada's invoice still Sent", held)
	}
}

// An import adds records and never updates one, so a file that gives only customers
// is no update of the sent invoice for the forward-only rules to refuse: its rows are
// new invoices, and the sent one is kept as it was.
func TestAnImportOfCustomersLeavesAForwardOnlyStatusAlone(t *testing.T) {
	memory, key := sentInvoice(t, invoiceFile)
	file, err := datacsv.Parse([]byte("Customer\nBea\n"))
	if err != nil {
		t.Fatal(err)
	}
	report, _, err := memory.ImportCSV("invoice", "Invoices", file)
	if err != nil || report.Imported != 1 || len(report.Problems) > 0 || report.Failed != "" {
		t.Fatalf("report = %+v, %v", report, err)
	}
	if held := memory.Find("invoice", key); held["customer"] != "Ada" || held["status"] != "Sent" {
		t.Fatalf("memory holds %v, want Ada's invoice still Sent", held)
	}
	if rows := memory.Rows("invoice"); len(rows) != 2 || rows[1]["customer"] != "Bea" {
		t.Fatalf("the invoices are %v", rows)
	}
}
