package viewgen

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// A sample of money is read as a person writes money, and kept to its minor unit; a
// time of day as it is typed, and written HH:MM. What cannot be read says what to type.
func TestSamplesOfMoneyAndTimesOfDayAreReadAsTyped(t *testing.T) {
	price := dataobject.Field{ID: "price", Name: "Price", Type: dataobject.TypeMoney}
	yen := dataobject.Field{ID: "yen", Name: "Yen", Type: dataobject.TypeMoney, Currency: "JPY"}
	opens := dataobject.Field{ID: "opens", Name: "Opens", Type: dataobject.TypeTimeOfDay}
	for _, c := range []struct {
		field dataobject.Field
		given any
		want  any
	}{
		{price, "£1,234.567", 1234.57},
		{price, 4.505, 4.51},
		{price, 12, 12.0},
		{yen, "1234.5", 1235.0},
		{opens, "9.30pm", "21:30"},
		{opens, "0930", "09:30"},
	} {
		got, err := SampleValue(c.field, c.given)
		if err != nil || got != c.want {
			t.Errorf("%s %v is %v (%v), want %v", c.field.Name, c.given, got, err, c.want)
		}
	}
	for _, c := range []struct {
		field dataobject.Field
		text  string
	}{{price, "lots"}, {opens, "25:00"}} {
		if _, problem := ParseSample(c.field, c.text); problem == "" {
			t.Errorf("%s %q was read", c.field.Name, c.text)
		}
	}
}

// A field becomes money in the project's currency unless it says another, a currency
// is written as its code, and a field that stops being money loses its currency.
func TestAFieldBecomesMoneyInTheProjectsCurrency(t *testing.T) {
	object := settingsObject(t)
	elsewhere := dataobject.New("fee")
	if _, _, err := elsewhere.AddField("Amount", dataobject.TypeMoney); err != nil {
		t.Fatal(err)
	}
	elsewhere.Fields[len(elsewhere.Fields)-1].Currency = "EUR"
	money, number := dataobject.TypeMoney, "float64"
	qty, _ := object.Field("qty")
	settings := FieldSettings{Type: &money}.WithProjectCurrency([]*dataobject.Object{elsewhere, object}, *qty)
	if err := ApplyFieldSettings(object, "qty", settings); err != nil {
		t.Fatal(err)
	}
	if qty, _ = object.Field("qty"); qty.Type != money || qty.Currency != "EUR" {
		t.Fatalf("qty became %+v", qty)
	}
	if again := (FieldSettings{Type: &money}).WithProjectCurrency(nil, *qty); again.Currency != nil {
		t.Error("a field that is money already was given a currency")
	}
	dollars := " usd "
	if err := ApplyFieldSettings(object, "qty", FieldSettings{Currency: &dollars}); err != nil {
		t.Fatal(err)
	}
	if qty, _ = object.Field("qty"); qty.Currency != "USD" {
		t.Fatalf("the currency is written %q", qty.Currency)
	}
	if err := ApplyFieldSettings(object, "qty", FieldSettings{Type: &number}); err != nil {
		t.Fatal(err)
	}
	if qty, _ = object.Field("qty"); qty.Currency != "" {
		t.Fatalf("a number kept the currency %q", qty.Currency)
	}
	wrong := "GPB"
	if err := ApplyFieldSettings(object, "qty", FieldSettings{Type: &money, Currency: &wrong}); err != nil {
		t.Fatal(err)
	}
	if err := object.Validate(); err == nil || !strings.Contains(err.Error(), "did you mean GBP?") {
		t.Fatalf("GPB is refused with %v", err)
	}
}
