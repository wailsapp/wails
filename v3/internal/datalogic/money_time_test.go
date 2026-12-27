package datalogic_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// cartFile has money in two currencies, a time of day, and computed values that are
// money and ones that are not.
const cartFile = `{"version": 1, "name": "Order", "table": "order", "locale": "de-DE", "fields": [
	{"id": "id", "name": "ID", "type": "string", "key": true},
	{"id": "qty", "name": "Qty", "type": "int"},
	{"id": "price", "name": "Price", "type": "money"},
	{"id": "fee", "name": "Fee", "type": "money", "currency": "EUR"},
	{"id": "yen", "name": "Yen", "type": "money", "currency": "JPY"},
	{"id": "collect", "name": "Collect", "type": "timeOfDay"}
], "computed": [
	{"id": "total", "name": "Total", "expr": "qty * price"},
	{"id": "each", "name": "Each", "expr": "price / qty"},
	{"id": "mixed", "name": "Mixed", "expr": "price + fee"},
	{"id": "count", "name": "Count", "expr": "qty + 1"}
], "samples": [{"qty": 3, "price": 82.604, "fee": 1.005, "yen": 1234.5, "collect": "9.30pm"}]}`

// Money is written to its currency's minor unit, halves away from zero, and a time of
// day as HH:MM, by a data-source's Save, by Preview's sandbox and in the samples the
// canvas shows: 82.604 is 82.60, 1.005 € is 1.01 €, 1234.5 yen is 1235 and 9.30pm is
// 21:30. Before, a price was any float the form gave.
func TestMoneyAndATimeOfDayAreStoredOneWay(t *testing.T) {
	logic, err := datalogic.Compile(object(t, "order", cartFile))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"price": 82.6, "fee": 1.01, "yen": 1235.0, "collect": "21:30"}
	if got := logic.Normalised(map[string]any{"price": 82.604, "fee": 1.005, "yen": 1234.5, "collect": "9.30pm", "qty": 3}); !reflect.DeepEqual(got, want) {
		t.Errorf("normalised %v, want %v", got, want)
	}
	if got := logic.Normalised(map[string]any{"price": 82.6, "collect": "21:30"}); len(got) != 0 {
		t.Errorf("a stored record changed: %v", got)
	}
	if got := logic.Normalised(map[string]any{"collect": "teatime"}); len(got) != 0 {
		t.Errorf("unreadable text was changed, not left for the checks: %v", got)
	}
	sample := logic.Samples()[0]
	for name, text := range map[string]string{"price": "82.6", "fee": "1.01", "yen": "1235", "collect": "21:30"} {
		if sample[name] != text {
			t.Errorf("sample %s is %q, want %q", name, sample[name], text)
		}
	}

	memory, err := datalogic.NewMemory(object(t, "order", cartFile))
	if err != nil {
		t.Fatal(err)
	}
	stored, _, err := memory.Save("order", map[string]any{"price": 19.999, "collect": "0930"})
	if err != nil {
		t.Fatal(err)
	}
	if stored["price"] != 20.0 || stored["collect"] != "09:30" {
		t.Errorf("Preview stored %v and %v", stored["price"], stored["collect"])
	}
	if _, _, err := memory.Save("order", map[string]any{"collect": "teatime"}); err == nil || !strings.Contains(err.Error(), "time of day") {
		t.Errorf("Preview stored a time of day that is not one: %v", err)
	}
}

// A view knows what is money without being told: a money field, and a computed value
// that reads money in one currency and divides by nothing, as a total does. An average
// divides, and pounds and euros added together are not money in either; a count reads
// no money. Every number takes the data file's locale.
func TestWhatIsMoneyIsKnownToAView(t *testing.T) {
	logic, err := datalogic.Compile(object(t, "order", cartFile))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"price": "GBP", "fee": "EUR", "yen": "JPY", "total": "GBP"}
	if got := logic.Money(); !reflect.DeepEqual(got, want) {
		t.Errorf("money is %v, want %v", got, want)
	}
	formats := logic.Formats()
	if got := formats["price"].Show("82.6", now()); got != "82,60 £" {
		t.Errorf("price shows %q", got)
	}
	if got := formats["yen"].Show("1235", now()); got != "1.235 ¥" {
		t.Errorf("yen shows %q", got)
	}
	if got := formats["qty"]; got.Format != viewdoc.FormatNumber || got.Show("1234.5", now()) != "1.234,5" {
		t.Errorf("qty shows %q in %+v", got.Show("1234.5", now()), got)
	}
	if _, ok := formats["each"]; ok {
		t.Error("an average is given money's format")
	}

	english, err := datalogic.Compile(object(t, "order", strings.Replace(cartFile, `"locale": "de-DE", `, "", 1)))
	if err != nil {
		t.Fatal(err)
	}
	formats = english.Formats()
	if got := formats["total"].Show("247.8", now()); got != "£247.80" {
		t.Errorf("a total shows %q", got)
	}
	if _, ok := formats["qty"]; ok {
		t.Error("without a locale a number that is not money is given a format")
	}
}

func now() time.Time { return time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC) }

// A value given as text, as a CSV file or a rule gives it, becomes money in its
// currency's smallest unit and a time of day written HH:MM, as a save stores them.
func TestTextBecomesMoneyAndATimeOfDayAsASaveStoresThem(t *testing.T) {
	price := dataobject.Field{ID: "price", Type: dataobject.TypeMoney}
	for text, want := range map[string]float64{"2": 2, "£4.50": 4.5, "1,234.567": 1234.57, "3.005": 3.01} {
		got, err := datalogic.Convert(price, text)
		if err != nil || got != want {
			t.Errorf("datalogic.Convert(money, %q) = %v, %v; want %v", text, got, err, want)
		}
	}
	if got, err := datalogic.Convert(price, 2.499); err != nil || got != 2.5 {
		t.Errorf("datalogic.Convert(money, 2.499) = %v, %v; want 2.5", got, err)
	}
	if got, err := datalogic.Convert(price, ""); err != nil || got != nil {
		t.Errorf("datalogic.Convert(money, \"\") = %v, %v; want nothing", got, err)
	}
	if _, err := datalogic.Convert(price, "a lot"); err == nil {
		t.Error("datalogic.Convert(money, \"a lot\") was read as money")
	}
	opens := dataobject.Field{ID: "opens", Type: dataobject.TypeTimeOfDay}
	for text, want := range map[string]string{"9:30": "09:30", "9.30 PM": "21:30", "0930": "09:30"} {
		got, err := datalogic.Convert(opens, text)
		if err != nil || got != want {
			t.Errorf("datalogic.Convert(timeOfDay, %q) = %v, %v; want %v", text, got, err, want)
		}
	}
	if _, err := datalogic.Convert(opens, "teatime"); err == nil {
		t.Error("datalogic.Convert(timeOfDay, \"teatime\") was read as a time")
	}
}

// Money a value reads through a reference, or adds up from the records that refer to
// it, is money in their currency, as a field of its own is: an invoice's total of its
// lines is in pounds, and so is its balance and its customer's credit limit. A count
// of the lines, an average and pounds with euros are numbers.
func TestMoneyFollowsReferencesAndTotals(t *testing.T) {
	customer := parse(t, "customer", `{"version": 1, "name": "Customer", "table": "customer", "fields": [
		{"id": "id", "name": "ID", "type": "string", "key": true},
		{"id": "limit", "name": "Limit", "type": "money", "currency": "GBP"}]}`)
	invoice := parse(t, "invoice", `{"version": 1, "name": "Invoice", "table": "invoice", "fields": [
		{"id": "id", "name": "ID", "type": "string", "key": true},
		{"id": "customer", "name": "Customer", "type": "string", "references": "customer"},
		{"id": "paid", "name": "Paid", "type": "money", "currency": "GBP"},
		{"id": "fee", "name": "Fee", "type": "money", "currency": "EUR"}],
	"computed": [
		{"id": "total", "name": "Total", "expr": "sum(lines.amount)"},
		{"id": "balance", "name": "Balance", "expr": "total - paid"},
		{"id": "credit", "name": "Credit", "expr": "customer.limit"},
		{"id": "biggest", "name": "Biggest", "expr": "max(lines.amount where amount > 0)"},
		{"id": "items", "name": "Items", "expr": "count(lines)"},
		{"id": "average", "name": "Average", "expr": "avg(lines.amount)"},
		{"id": "mixed", "name": "Mixed", "expr": "total + fee"},
		{"id": "over", "name": "Over", "expr": "if(balance > credit, 'Yes', 'No')"}]}`)
	line := parse(t, "line", `{"version": 1, "name": "Line", "table": "line", "fields": [
		{"id": "id", "name": "ID", "type": "string", "key": true},
		{"id": "invoice", "name": "Invoice", "type": "string", "references": "invoice"},
		{"id": "amount", "name": "Amount", "type": "money", "currency": "GBP"}]}`)
	objects := []*dataobject.Object{customer, invoice, line}
	if err := dataobject.Check(objects); err != nil {
		t.Fatal(err)
	}
	set, err := datalogic.CompileSet(objects)
	if err != nil {
		t.Fatal(err)
	}
	got := set.Logic("invoice").Money()
	want := map[string]string{"paid": "GBP", "fee": "EUR", "total": "GBP", "balance": "GBP", "credit": "GBP", "biggest": "GBP"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("the invoice's money is %v, want %v", got, want)
	}
}

// Finding a computed value's currency ends, whatever names it reads. Inside a total a
// bare name is the totalled record's, so an order's amount may total its lines'
// amounts by the same name, which is no circle and compiles; the currency finder,
// which reads the name as the order's, must not read it again and again.
func TestACurrencyIsFoundOfAValueThatSharesANameWithWhatItTotals(t *testing.T) {
	objects := shop(t)
	objects[2].Fields[4].Type, objects[2].Fields[4].Currency = dataobject.TypeMoney, "EUR"
	objects[1].Computed = append(objects[1].Computed,
		dataobject.Computed{ID: "amount", Name: "Amount", Expr: "sum(lines.qty * amount)"},
		dataobject.Computed{ID: "twice", Name: "Twice", Expr: "amount * 2"})
	set, err := datalogic.CompileSet(objects)
	if err != nil {
		t.Fatal(err)
	}
	money := set.Logic("order").Money()
	if money["total"] != "EUR" {
		t.Errorf("the orders' money is %v, want total in EUR", money)
	}
	if got, _ := set.Logic("order").ValueWith(map[string]any{"id": "o1"}, "amount", nil); got != "0" {
		t.Errorf("an order with no lines has amount %q", got)
	}
}
