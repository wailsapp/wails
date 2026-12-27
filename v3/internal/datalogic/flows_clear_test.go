package datalogic_test

import (
	"errors"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
)

// An invoice that has been sent is never a draft again, not even by way of no status:
// clearing a forward-only status after its first choice is a step back, and refused
// by the field, so Sent, then nothing, then Draft cannot happen. A draft may still be
// cleared, which takes it back past nothing.
func TestAForwardOnlyStatusCannotBeClearedToGoBack(t *testing.T) {
	invoices := object(t, "invoice", invoiceFile)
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
	move := func(status string) error {
		stored["status"] = status
		saved, _, err := memory.Save("invoice", stored)
		if err == nil {
			stored = saved
		} else {
			stored = memory.Find("invoice", stored["id"])
		}
		return err
	}
	if err := move(""); err != nil {
		t.Fatalf("a draft could not be cleared: %v", err)
	}
	if err := move("Sent"); err != nil {
		t.Fatalf("no status to Sent: %v", err)
	}
	err = move("")
	var refusal *datalogic.RuleRefusal
	if !errors.As(err, &refusal) || refusal.Field != "status" {
		t.Fatalf("Sent cleared to no status: %v", err)
	}
	if err := move("Draft"); err == nil {
		t.Fatal("a sent invoice became a draft again")
	}
	if stored["status"] != "Sent" {
		t.Fatalf("the invoice is %v, want it still Sent", stored["status"])
	}
}
