package datalogic_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// A class has places, and counts the bookings that reference it. A booking is refused
// when its class would be over its places, read through the booking's reference, and
// a group books two places at once, through its rule.
const (
	classFile = `{"version": 1, "name": "Class", "table": "class", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true},
	  {"id": "name", "name": "Name", "type": "string"},
	  {"id": "places", "name": "Places", "type": "int"}
	], "computed": [
	  {"id": "booked", "name": "Booked", "expr": "count(bookings)"},
	  {"id": "over", "name": "Over", "expr": "booked > places"}
	], "seed": true, "samples": [
	  {"id": "yoga", "name": "Yoga", "places": 1},
	  {"id": "pilates", "name": "Pilates", "places": 2}
	]}`
	bookingFile = `{"version": 1, "name": "Booking", "table": "booking", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true},
	  {"id": "class", "name": "Class", "type": "string", "references": "class", "display": "name"},
	  {"id": "who", "name": "Who", "type": "string"}
	], "rules": [{"id": "full", "name": "A full class takes no more", "on": ["create", "update"],
	  "conditions": [{"type": "truthy", "left": "${event.class.over}"}],
	  "actions": [{"type": "record.refuse", "params": {"field": "class", "message": "${event.class} is full: it has ${event.class.places} places"}}]}]}`
	groupFile = `{"version": 1, "name": "Group", "table": "group", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true},
	  {"id": "name", "name": "Name", "type": "string"},
	  {"id": "class", "name": "Class", "type": "string", "references": "class"}
	], "rules": [{"id": "book", "name": "A group books two places", "on": ["create"],
	  "actions": [
	    {"type": "record.create", "params": {"object": "booking", "values": {"class": "${event.class}", "who": "${event.name} 1"}}},
	    {"type": "record.create", "params": {"object": "booking", "values": {"class": "${event.class}", "who": "${event.name} 2"}}}
	  ]}]}`
)

func classes(t *testing.T) *datalogic.Memory {
	t.Helper()
	return newMemory(t, object(t, "class", classFile), object(t, "booking", bookingFile), object(t, "group", groupFile))
}

// booked is what the class with key shows as booked, as a view shows it.
func booked(t *testing.T, memory *datalogic.Memory, key string) string {
	t.Helper()
	logic, err := memory.Logic("class")
	if err != nil {
		t.Fatal(err)
	}
	return logic.RowWith(memory.Find("class", key), memory.Reading())["booked"]
}

// A rule reads the record a reference points at and its computed values, which total
// the records that refer to it, as the write leaves them: the booking being saved is
// one of its class's bookings, so the one that takes a class past its places is the
// one refused, and changing a booking that is already there is no second booking.
func TestARuleReadsTotalsThroughAReferenceAsTheWriteLeavesThem(t *testing.T) {
	memory := classes(t)
	first, _, err := memory.Save("booking", map[string]any{"class": "yoga", "who": "Ada"})
	if err != nil {
		t.Fatalf("the first booking of one place was refused: %v", err)
	}
	_, _, err = memory.Save("booking", map[string]any{"class": "yoga", "who": "Lin"})
	var refused *datalogic.RuleRefusal
	if !errors.As(err, &refused) || refused.Message != "Yoga is full: it has 1 places" || refused.Field != "class" {
		t.Fatalf("a second booking of one place says %v, want Yoga is full: it has 1 places, by the class", err)
	}
	if got := booked(t, memory, "yoga"); got != "1" {
		t.Fatalf("Yoga shows %s booked after a refused booking, want 1", got)
	}
	first["who"] = "Ada Lovelace"
	if _, _, err := memory.Save("booking", first); err != nil {
		t.Fatalf("changing the one booking of a full class was refused as a second: %v", err)
	}
}

// A check over a total sees the records the same save's rules created a moment
// before: a group of two in a class of one place has its second booking refused, and
// so the whole save, which counts nothing; a class of two takes both.
func TestACheckOverATotalSeesWhatTheSameSavesRulesCreated(t *testing.T) {
	memory := classes(t)
	_, _, err := memory.Save("group", map[string]any{"name": "Pair", "class": "yoga"})
	var unlanded *datalogic.Unlanded
	if !errors.As(err, &unlanded) {
		t.Fatalf("a group of two booked into one place says %v, want its save undone", err)
	}
	if got := len(memory.Rows("group")) + len(memory.Rows("booking")); got != 0 {
		t.Fatalf("a refused save left %d records", got)
	}
	if got := booked(t, memory, "yoga"); got != "0" {
		t.Fatalf("Yoga shows %s booked after a save that did not land, want 0", got)
	}
	if _, _, err := memory.Save("group", map[string]any{"name": "Pair", "class": "pilates"}); err != nil {
		t.Fatalf("a group of two booked into two places: %v", err)
	}
	if got := booked(t, memory, "pilates"); got != "2" {
		t.Fatalf("Pilates shows %s booked, want 2", got)
	}
}

// A customer has a tier, and an order reads it through its reference: in a
// condition, in what a set works out, and in what the rule says.
func TestARulesConditionReadsThroughAReference(t *testing.T) {
	customer := object(t, "customer", `{"version": 1, "name": "Customer", "table": "customer", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true},
	  {"id": "name", "name": "Name", "type": "string"},
	  {"id": "tier", "name": "Tier", "type": "string"},
	  {"id": "rate", "name": "Rate", "type": "float64"}
	], "seed": true, "samples": [
	  {"id": "c1", "name": "Ada", "tier": "Gold", "rate": 0.1},
	  {"id": "c2", "name": "Lin", "tier": "Silver", "rate": 0.05}
	]}`)
	order := object(t, "order", `{"version": 1, "name": "Order", "table": "order", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true},
	  {"id": "customer", "name": "Customer", "type": "string", "references": "customer"},
	  {"id": "amount", "name": "Amount", "type": "float64"},
	  {"id": "discount", "name": "Discount", "type": "float64"}
	], "rules": [{"id": "gold", "name": "Gold customers get their rate off", "on": ["create"],
	  "conditions": [{"type": "equals", "left": "${event.customer.tier}", "right": "Gold"}],
	  "actions": [
	    {"type": "record.set", "params": {"field": "discount", "expr": "round(amount * customer.rate, 2)"}},
	    {"type": "notification.send", "params": {"title": "${event.customer.name} is Gold"}}
	  ]}]}`)
	memory := newMemory(t, customer, order)
	stored, effects, err := memory.Save("order", map[string]any{"customer": "c1", "amount": 80.0})
	if err != nil {
		t.Fatal(err)
	}
	if stored["discount"] != 8.0 {
		t.Errorf("a Gold customer's order has a discount of %v, want 8", stored["discount"])
	}
	if len(effects.Notices) != 1 || effects.Notices[0].Title != "Ada is Gold" {
		t.Errorf("the rule said %+v, want Ada is Gold", effects.Notices)
	}
	stored, _, err = memory.Save("order", map[string]any{"customer": "c2", "amount": 80.0})
	if err != nil {
		t.Fatal(err)
	}
	if stored["discount"] != nil {
		t.Errorf("a Silver customer's order has a discount of %v, want none", stored["discount"])
	}
}

// What a rule reads through a reference is checked when its file is read, against the
// object the reference points at, with what was most likely meant; what it can read
// compiles.
func TestARuleReadsOnlyWhatTheReferencedObjectHas(t *testing.T) {
	read := func(text string) error {
		booking := object(t, "booking", `{"version": 1, "name": "Booking", "table": "booking", "fields": [
		  {"id": "id", "name": "ID", "type": "string", "key": true},
		  {"id": "class", "name": "Class", "type": "string", "references": "class"}
		], "rules": [{"id": "r", "on": ["create"], "actions": [{"type": "log", "params": {"message": "`+text+`"}}]}]}`)
		_, err := datalogic.CompileSet([]*dataobject.Object{object(t, "class", classFile), booking})
		return err
	}
	for _, text := range []string{"${event.class.name}", "${event.class.over}", "${event.class.booked} of ${event.class.places}"} {
		if err := read(text); err != nil {
			t.Errorf("%s: %v", text, err)
		}
	}
	for text, want := range map[string]string{
		"${event.class.plaecs}": "${event.class.plaecs} reads nothing: did you mean ${event.class.places}?",
		"${event.class.Places}": "${event.class.Places} reads nothing, because a rule reads a field by its ID: ${event.class.places}",
		"${event.class.colour}": "${event.class.colour} reads nothing: Class has no field colour. It has id, name, places, booked, over",
	} {
		if err := read(text); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: compile says %v, want %q", text, err, want)
		}
	}
}

// A line keeps the price its item had when the line was added, through a rule on
// create that sets it from the item, so past takings do not change when the menu does.
func TestALineKeepsTheItemsPriceItWasAddedAt(t *testing.T) {
	item := object(t, "item", `{"version": 1, "name": "Item", "table": "item", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true},
	  {"id": "name", "name": "Name", "type": "string"},
	  {"id": "price", "name": "Price", "type": "money", "currency": "GBP"}
	], "seed": true, "samples": [{"id": "tea", "name": "Tea", "price": 2.5}]}`)
	line := object(t, "line", `{"version": 1, "name": "Line", "table": "line", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true},
	  {"id": "item", "name": "Item", "type": "string", "references": "item"},
	  {"id": "price", "name": "Price", "type": "money", "currency": "GBP"}
	], "rules": [{"id": "keep", "name": "A line keeps its item's price", "on": ["create"],
	  "actions": [{"type": "record.set", "params": {"field": "price", "expr": "item.price"}}]}]}`)
	memory := newMemory(t, item, line)
	first, _, err := memory.Save("line", map[string]any{"item": "tea"})
	if err != nil {
		t.Fatal(err)
	}
	tea := memory.Find("item", "tea")
	tea["price"] = 3.0
	if _, _, err := memory.Save("item", tea); err != nil {
		t.Fatal(err)
	}
	second, _, err := memory.Save("line", map[string]any{"item": "tea"})
	if err != nil {
		t.Fatal(err)
	}
	if got := memory.Find("line", first["id"])["price"]; got != 2.5 {
		t.Errorf("the first line's price is %v after the menu changed, want the 2.5 it was added at", got)
	}
	if second["price"] != 3.0 {
		t.Errorf("a line added after the menu changed has %v, want 3", second["price"])
	}
}

// An invoice falls due after its client's payment terms, read through its reference,
// or thirty days when the client has none.
func TestADueDateFollowsTheClientsTerms(t *testing.T) {
	client := object(t, "client", `{"version": 1, "name": "Client", "table": "client", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true},
	  {"id": "name", "name": "Name", "type": "string"},
	  {"id": "terms", "name": "Terms", "label": "Payment terms (days)", "type": "int"}
	], "seed": true, "samples": [{"id": "acme", "name": "Acme", "terms": 14}, {"id": "zen", "name": "Zen"}]}`)
	invoice := object(t, "invoice", `{"version": 1, "name": "Invoice", "table": "invoice", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true},
	  {"id": "client", "name": "Client", "type": "string", "references": "client"},
	  {"id": "issued", "name": "Issued", "type": "time"},
	  {"id": "due", "name": "Due", "type": "time"}
	], "rules": [{"id": "terms", "name": "Due after the client's terms", "on": ["create"],
	  "actions": [{"type": "record.set", "params": {"field": "due", "expr": "add_days(issued, if(client.terms > 0, client.terms, 30))"}}]}]}`)
	memory := newMemory(t, client, invoice)
	for key, want := range map[string]string{"acme": "2027-03-15", "zen": "2027-03-31"} {
		stored, _, err := memory.Save("invoice", map[string]any{"client": key, "issued": "2027-03-01"})
		if err != nil {
			t.Fatal(err)
		}
		if got := datalogic.Text(stored["due"]); got != want {
			t.Errorf("an invoice to %s issued on 1 March falls due %s, want %s", key, got, want)
		}
	}
}

// wails3 edit data simulate writes a project whose objects reference each other, as
// Preview does, and shows the record as a view would: a reference as the record it
// points at, and what its rule refused in the class's name.
func TestSimulateWritesAndShowsReferences(t *testing.T) {
	objects := []*dataobject.Object{object(t, "class", classFile), object(t, "booking", bookingFile), object(t, "group", groupFile)}
	sim, err := datalogic.Simulate(objects, "booking", "create", map[string]any{"class": "pilates", "who": "Ada"})
	if err != nil {
		t.Fatal(err)
	}
	if sim.Refused != nil || sim.Record["class"] != "Pilates" {
		t.Fatalf("simulating a booking of Pilates refused %+v and shows %v, want the class by its name", sim.Refused, sim.Record)
	}
	full, err := datalogic.Simulate(objects, "group", "create", map[string]any{"name": "Pair", "class": "yoga"})
	if err != nil {
		t.Fatal(err)
	}
	if full.Refused == nil || !strings.Contains(full.Refused.Message, "Yoga is full: it has 1 places") {
		t.Fatalf("simulating a group of two in one place refused %+v, want Yoga full", full.Refused)
	}
}

// A write's rules read the records with the one being written in them once, before it
// is stored and after: a customer's first order counts one order, in the value its rule
// sets and in what it says once stored, the second two, and saving the first again
// still two.
func TestAWritesRulesCountTheRecordBeingWrittenOnce(t *testing.T) {
	customer := parse(t, "customer", `{"version": 1, "name": "Customer", "table": "customer", "fields": [
	    {"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "name", "name": "Name", "type": "string"}],
	  "computed": [{"id": "placed", "name": "Placed", "expr": "count(orders)"}]}`)
	order := parse(t, "order", `{"version": 1, "name": "Order", "table": "orders", "fields": [
	    {"id": "id", "name": "ID", "type": "int", "key": true},
	    {"id": "customer", "name": "Customer", "type": "string", "references": "customer"},
	    {"id": "nth", "name": "Nth", "type": "float64"}],
	  "rules": [{"id": "count", "on": ["create", "update"], "actions": [
	    {"type": "record.set", "params": {"field": "nth", "value": "${event.customer.placed}"}},
	    {"type": "notification.send", "params": {"title": "Placed", "body": "${event.customer.placed}"}}]}]}`)
	memory, err := datalogic.NewMemory(customer, order)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := memory.Save("customer", map[string]any{"id": "c1", "name": "Acme"}); err != nil {
		t.Fatal(err)
	}
	var first map[string]any
	for i, want := range []string{"1", "2", "2"} {
		record := map[string]any{"customer": "c1"}
		if i == 2 {
			record = first // the first again
		}
		stored, effects, err := memory.Save("order", record)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = stored
		}
		if got := datalogic.Text(stored["nth"]); got != want || len(effects.Notices) != 1 || effects.Notices[0].Body != want {
			t.Errorf("save %d sets nth %s and says %+v, want %s", i+1, got, effects.Notices, want)
		}
	}
	if rows := memory.Rows("order"); len(rows) != 2 {
		t.Errorf("the orders are %v", rows)
	}
}
