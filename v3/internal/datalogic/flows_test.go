package datalogic_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
)

const invoiceFile = `{
  "version": 1, "name": "Invoice", "table": "invoice",
  "fields": [
    {"id": "id", "name": "ID", "type": "int", "key": true},
    {"id": "customer", "name": "Customer", "type": "string"},
    {"id": "status", "name": "Status", "type": "string", "choices": ["Draft", "Sent", "Paid"]}
  ],
  "rules": [{"id": "noted", "on": ["update"], "actions": [{"type": "log", "params": {"message": "saved"}}]}]
}`

// TestAFlowOnlyMovesForward: with its forward-only rules, an invoice moves Draft to Sent
// to Paid, and skips ahead, but an update back to an earlier status is refused by the
// field, with why.
func TestAFlowOnlyMovesForward(t *testing.T) {
	invoices := object(t, "invoice", invoiceFile)
	if err := datalogic.SetForwardOnly(invoices, "status", true); err != nil {
		t.Fatal(err)
	}
	if !datalogic.IsForwardOnly(invoices, "status") || len(invoices.Rules) != 3 || invoices.Rules[0].ID != "noted" {
		t.Fatalf("rules after setting the flow: %+v", invoices.Rules)
	}
	memory, err := datalogic.NewMemory(invoices)
	if err != nil {
		t.Fatal(err)
	}
	stored, _, err := memory.Save("invoice", map[string]any{"customer": "Ada", "status": "Draft"})
	if err != nil {
		t.Fatal(err)
	}
	move := func(status string) error {
		stored["status"] = status
		saved, _, err := memory.Save("invoice", stored)
		if err == nil {
			stored = saved
		}
		return err
	}
	if err := move("Sent"); err != nil {
		t.Fatalf("Draft to Sent: %v", err)
	}
	err = move("Draft")
	var refusal *datalogic.RuleRefusal
	if !errors.As(err, &refusal) || refusal.Field != "status" || refusal.Message != "Status only moves forward: once Sent, it can only be Sent or Paid." {
		t.Fatalf("Sent back to Draft: %v", err)
	}
	if err := move("Paid"); err != nil {
		t.Fatalf("Sent to Paid: %v", err)
	}
	if err := move("Sent"); err == nil {
		t.Fatal("Paid went back to Sent")
	}
	if err := datalogic.SetForwardOnly(invoices, "status", false); err != nil {
		t.Fatal(err)
	}
	if datalogic.IsForwardOnly(invoices, "status") || len(invoices.Rules) != 1 {
		t.Fatalf("rules after removing the flow: %+v", invoices.Rules)
	}
}

func TestAFlowNeedsTwoChoices(t *testing.T) {
	invoices := object(t, "invoice", strings.Replace(invoiceFile, `"choices": ["Draft", "Sent", "Paid"]`, `"choices": ["Draft"]`, 1))
	if err := datalogic.SetForwardOnly(invoices, "status", true); err == nil || !strings.Contains(err.Error(), "two or more choices") {
		t.Fatalf("a one-choice flow: %v", err)
	}
}
