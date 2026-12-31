package datalogic_test

import (
	"errors"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// patronFile and tableBookingFile are a restaurant's customers and their bookings: a
// booking must be for a customer, and may name the customer who referred it.
const patronFile = `{"version": 1, "name": "Customer", "table": "customers", "fields": [
	{"id": "id", "name": "ID", "type": "int", "key": true},
	{"id": "name", "name": "Name", "type": "string", "required": true}],
	"samples": [{"id": 1, "name": "Ada"}, {"id": 2, "name": "Grace"}], "seed": true}`

const tableBookingFile = `{"version": 1, "name": "Booking", "table": "bookings", "fields": [
	{"id": "id", "name": "ID", "type": "int", "key": true},
	{"id": "customer", "name": "Customer", "type": "int", "references": "customer", "required": true},
	{"id": "referrer", "name": "Referrer", "type": "int", "references": "customer"}],
	"computed": [{"id": "referred_by", "name": "ReferredBy", "expr": "referrer.name"}]}`

// A required reference must name a record: left empty, or at the key 0 that a form
// on a new record holds, as a number or as the text a tool may give, it is refused as
// a required text is, by its field. One that is not required may be left empty.
func TestARequiredReferenceMustBeChosen(t *testing.T) {
	set, err := datalogic.CompileSet([]*dataobject.Object{object(t, "customer", patronFile), object(t, "booking", tableBookingFile)})
	if err != nil {
		t.Fatal(err)
	}
	logic := set.Logic("booking")
	for _, record := range []map[string]any{{"customer": nil}, {}, {"customer": 0.0}, {"customer": 0}, {"customer": ""}, {"customer": "0"}, {"customer": " 0 "}} {
		refusal := logic.Check(record)
		if refusal == nil || refusal.Error() != "Customer is required" || refusal.Rule != dataobject.RuleRequired || refusal.Field.ID != "customer" {
			t.Errorf("%v: got %v, want Customer is required", record, refusal)
		}
	}
	for _, record := range []map[string]any{{"customer": 2.0}, {"customer": 2.0, "referrer": 0.0}, {"customer": 1}} {
		if refusal := logic.Check(record); refusal != nil {
			t.Errorf("%v is refused: %v", record, refusal)
		}
	}
}

// Preview saves as the application does: a booking saved with no customer chosen is
// refused, and nothing is stored. A booking whose referrer is left at 0 is stored, and
// the referrer reads as no record, in what it shows and in what reads through it.
func TestPreviewRefusesABookingWithNoCustomer(t *testing.T) {
	memory, err := datalogic.NewMemory(object(t, "customer", patronFile), object(t, "booking", tableBookingFile))
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = memory.Save("booking", map[string]any{"customer": 0.0})
	var refusal *datalogic.Refusal
	if !errors.As(err, &refusal) || refusal.Field.ID != "customer" || refusal.Error() != "Customer is required" {
		t.Fatalf("saving a booking with no customer gave %v, want Customer is required", err)
	}
	if rows := memory.Rows("booking"); len(rows) != 0 {
		t.Fatalf("a refused booking was stored: %v", rows)
	}
	stored, _, err := memory.Save("booking", map[string]any{"customer": 2.0, "referrer": 0.0})
	if err != nil {
		t.Fatal(err)
	}
	set, err := datalogic.CompileSet([]*dataobject.Object{object(t, "customer", patronFile), object(t, "booking", tableBookingFile)})
	if err != nil {
		t.Fatal(err)
	}
	row := set.Logic("booking").RowWith(stored, memory.Reading())
	if row["customer"] != "Grace" || row["referrer"] != "" || row["referredBy"] != "" {
		t.Fatalf("a booking for Grace with no referrer shows %v; want Customer Grace, and an empty referrer and referred by", row)
	}
}

// A reference to a record with a key of text keeps the key as it is written: "0" is a
// desk's key like any other, and so is " C1 ", which reads as that desk, not as C1.
func TestAReferenceByAKeyOfTextKeepsItsKey(t *testing.T) {
	desk := object(t, "desk", `{"version": 1, "name": "Desk", "table": "desks", "fields": [
		{"id": "id", "name": "ID", "type": "string", "key": true},
		{"id": "name", "name": "Name", "type": "string"}]}`)
	visit := object(t, "visit", `{"version": 1, "name": "Visit", "table": "visits", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true},
		{"id": "desk", "name": "Desk", "type": "string", "references": "desk", "required": true}],
		"computed": [{"id": "at", "name": "At", "expr": "desk.name"}]}`)
	memory, err := datalogic.NewMemory(desk, visit)
	if err != nil {
		t.Fatal(err)
	}
	for _, record := range []map[string]any{{"id": "0", "name": "Front"}, {"id": " C1 ", "name": "Corner"}, {"id": "C1", "name": "Window"}} {
		if _, _, err := memory.Save("desk", record); err != nil {
			t.Fatal(err)
		}
	}
	set, err := datalogic.CompileSet([]*dataobject.Object{desk, visit})
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"0": "Front", " C1 ": "Corner"} {
		stored, _, err := memory.Save("visit", map[string]any{"desk": key})
		if err != nil {
			t.Fatalf("a visit to desk %q: %v", key, err)
		}
		if row := set.Logic("visit").RowWith(stored, memory.Reading()); row["desk"] != want || row["at"] != want {
			t.Errorf("a visit to desk %q shows %v, want %s", key, row, want)
		}
	}
}
