package datalogic_test

import (
	"errors"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// Preview and wails3 edit data simulate write through Memory.Write, which writes as
// Save does and as the app's data-source does: a value another record holds of a
// unique field is refused, a create takes the defaults a form's draft has, and an
// update is stamped after its rules, as the app stamps it.
func TestAWriteIsJudgedAsASaveIs(t *testing.T) {
	memory, err := datalogic.NewSampleMemory(object(t, "member", memberWithRulesFile))
	if err != nil {
		t.Fatal(err)
	}
	_, err = memory.Write("member", "create", map[string]any{"name": "Grace", "email": "ada@example.com"})
	var refusal *datalogic.Refusal
	if !errors.As(err, &refusal) || refusal.Field.ID != "email" || refusal.Error() != "Email must be unique; that value is already in use" {
		t.Fatalf("a create with Ada's email gave %v", err)
	}
	made, err := memory.Write("member", "create", map[string]any{"name": "Grace", "email": "grace@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if made.Stored["visits"] != 0.0 || made.Stored["level"] != "Adult" {
		t.Fatalf("a create took %v of its defaults, not visits 0 and level Adult as a draft has", made.Stored)
	}
	key := made.Stored["id"]
	if _, err := memory.Write("member", "update", map[string]any{"id": key, "email": "ada@example.com"}); !errors.As(err, &refusal) || refusal.Field.ID != "email" {
		t.Fatalf("an update to Ada's email gave %v", err)
	}
	if got := memory.Find("member", key)["email"]; got != "grace@example.com" {
		t.Fatalf("the refused update was stored: email %v", got)
	}
	updated, err := memory.Write("member", "update", map[string]any{"id": key, "email": "grace@example.com", "visits": 3})
	if err != nil {
		t.Fatalf("an update that keeps its own email: %v", err)
	}
	if seen := updated.Stored["seen"]; seen == nil || seen == "" {
		t.Fatalf("the update was not stamped: %v", updated.Stored)
	}

	simulated, err := datalogic.Simulate([]*dataobject.Object{object(t, "member", memberWithRulesFile)}, "member", "create", map[string]any{"name": "Grace", "email": "ada@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if simulated.Refused == nil || simulated.Refused.Field != "email" {
		t.Fatalf("simulate let a taken email through: %+v", simulated)
	}
}
