package datasource

import "testing"

// deskFiles are a restaurant's customers, numbered from 1 as a database numbers them,
// and its bookings, each of which must be for a customer.
var deskFiles = map[string]string{
	"customer": `{"version": 1, "name": "Customer", "table": "customer", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "name", "name": "Name", "type": "string"}
	], "seed": true, "samples": [{"id": 1, "name": "Ada"}, {"id": 2, "name": "Grace"}]}`,
	"booking": `{"version": 1, "name": "Booking", "table": "booking", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "customer", "name": "Customer", "type": "int", "references": "customer", "display": "name", "required": true},
	  {"id": "party", "name": "Party", "type": "int"}
	]}`,
}

// In a built app, a booking saved with no customer chosen holds the key 0, which no
// customer has, and is refused by its customer field, as a form shows it, inside the
// save's transaction: nothing is written. Chosen, it is saved.
func TestAnAppRefusesABookingWithNoCustomer(t *testing.T) {
	project := projectOf(t, deskFiles)
	bookings := sourceOf(t, project, "booking")
	for _, values := range []map[string]any{{"party": 2}, {"customer": 0, "party": 2}} {
		if got := saved(t, bookings, values); got != "customer: Customer is required" {
			t.Fatalf("a booking of %v says %q, want customer: Customer is required", values, got)
		}
	}
	held, err := (&records{p: project}).All("booking")
	if err != nil {
		t.Fatal(err)
	}
	if len(held) != 0 {
		t.Fatalf("a refused booking was written: %v", held)
	}
	if got := saved(t, bookings, map[string]any{"customer": 2, "party": 2}); got != "" {
		t.Fatalf("a booking for Grace: %s", got)
	}
	if held, err = (&records{p: project}).All("booking"); err != nil || len(held) != 1 {
		t.Fatalf("the bookings are %v (%v), want Grace's", held, err)
	}
}
