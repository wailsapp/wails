package datalogic_test

import (
	"errors"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
)

// A pledge whose rules tell the person what was given, in the numbers' own forms.
const pledgeFile = `{
  "version": 1, "name": "Pledge", "table": "pledges",
  "fields": [
    {"id": "id", "name": "ID", "type": "int", "key": true},
    {"id": "donor", "name": "Donor", "type": "string"},
    {"id": "amount", "name": "Amount", "type": "money", "currency": "EUR"},
    {"id": "units", "name": "Units", "type": "int"},
    {"id": "share", "name": "Share", "type": "float64"},
    {"id": "member_id", "name": "MemberID", "type": "int"},
    {"id": "year", "name": "Year", "type": "int"},
    {"id": "invoice_number", "name": "InvoiceNumber", "type": "int"},
    {"id": "gift_aid", "name": "GiftAid", "type": "bool"}
  ],
  "rules": [
    {"id": "thanks", "on": ["create", "update"],
     "actions": [
       {"type": "notification.send", "params": {
         "title": "${event.amount} from ${event.donor}",
         "body": "${event.units} units, ${event.share} each, member ${event.member_id}, ${event.year}, invoice ${event.invoice_number}, gift aid ${event.gift_aid}"}},
       {"type": "log", "params": {"message": "${event.amount} ${event.units} ${event.share}"}}
     ]},
    {"id": "cap", "on": ["update"], "conditions": [{"type": "equals", "left": "${event.donor}", "right": "Capped"}],
     "actions": [{"type": "record.refuse", "params": {"message": "Over ${event.before.units} units is too many", "field": "units"}}]}
  ]
}`

// What a rule says to the person shows its numbers as views show them, money in its
// currency, counts grouped and fractions to two decimals, while what it logs keeps the
// values as they are.
func TestRuleTextShowsNumbersAsViewsShowThem(t *testing.T) {
	memory := newMemory(t, object(t, "pledge", pledgeFile))
	stored, effects, err := memory.Save("pledge", map[string]any{
		"donor": "Ada", "amount": 1234.5, "units": 1000000.0, "share": 2.0 / 3.0,
		"member_id": 12345.0, "year": 2027.0, "invoice_number": 100245.0, "gift_aid": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(effects.Notices) != 1 {
		t.Fatalf("the notices are %v", effects.Notices)
	}
	if got, want := effects.Notices[0].Title, "€1,234.50 from Ada"; got != want {
		t.Errorf("the title reads %q, want %q", got, want)
	}
	if got, want := effects.Notices[0].Body, "1,000,000 units, 0.67 each, member 12345, 2027, invoice 100245, gift aid Yes"; got != want {
		t.Errorf("the body reads %q, want %q", got, want)
	}
	if got, want := effects.Logs[0].Message, "1234.5 1e+06 0.6666666666666666"; got != want {
		t.Errorf("the log reads %q, want the values as they are, %q", got, want)
	}

	stored["donor"] = "Capped"
	_, _, err = memory.Save("pledge", stored)
	var refusal *datalogic.RuleRefusal
	if !errors.As(err, &refusal) || refusal.Message != "Over 1,000,000 units is too many" {
		t.Fatalf("the refusal is %v, want its number grouped", err)
	}
}

// An object's locale writes rule text's numbers as its views write them.
func TestRuleTextShowsNumbersInTheObjectsLocale(t *testing.T) {
	memory := newMemory(t, object(t, "pledge", `{
	  "version": 1, "name": "Pledge", "table": "pledges", "locale": "de-DE",
	  "fields": [
	    {"id": "id", "name": "ID", "type": "int", "key": true},
	    {"id": "amount", "name": "Amount", "type": "money", "currency": "EUR"},
	    {"id": "units", "name": "Units", "type": "int"}
	  ],
	  "rules": [{"id": "thanks", "on": ["create"], "actions": [
	    {"type": "notification.send", "params": {"title": "${event.amount}, ${event.units} units"}}]}]
	}`))
	_, effects, err := memory.Save("pledge", map[string]any{"amount": 1234.5, "units": 2500.0})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := effects.Notices[0].Title, "1.234,50 €, 2.500 units"; got != want {
		t.Errorf("the title reads %q, want %q", got, want)
	}
}
