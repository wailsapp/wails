package expr

import "testing"

// TestSoftUnits: a soft unit is plain everywhere but in a product the
// caller names; Unit, without soft units, answers as before.
func TestSoftUnits(t *testing.T) {
	units := map[string]string{"price": "money", "rate": "~rate", "hours": "~qty", "days": "~qty"}
	of := func(path []string) string { return units[path[len(path)-1]] }
	product := func(a, b string) (string, bool, bool) {
		if (a == "~rate" && b == "~qty") || (a == "~qty" && b == "~rate") {
			return "money", true, true
		}
		return "", false, false
	}
	for text, want := range map[string]string{
		"rate * hours": "money", "hours * rate * 1.1": "money", "sum(hours) * rate": "money",
		"rate": "", "hours": "", "hours * days": "", "price + hours": "money", "price / hours": "money",
		"price * hours": "money", "rate * rate": "", "-rate * hours": "money",
	} {
		e, err := Parse(text)
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := e.UnitWith(of, product); !ok || got != want {
			t.Errorf("%s: unit %q ok %v, want %q", text, got, ok, want)
		}
	}
	e, _ := Parse("price * price")
	if _, ok := e.UnitWith(of, product); ok {
		t.Error("price * price combines")
	}
	plain := func(path []string) string {
		if path[len(path)-1] == "price" {
			return "currency:$"
		}
		return ""
	}
	for text, want := range map[string]string{"price * 2": "currency:$", "price / price": "", "price + 1": "currency:$", "sum(price)": "currency:$"} {
		e, _ := Parse(text)
		if got, ok := e.Unit(plain); !ok || got != want {
			t.Errorf("Unit(%s) = %q %v, want %q", text, got, ok, want)
		}
	}
}
