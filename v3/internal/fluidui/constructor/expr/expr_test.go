package expr

import (
	"errors"
	"strings"
	"testing"
)

func env(values map[string]any) Env {
	return func(path []string) (any, bool) {
		v, ok := values[strings.Join(path, ".")]
		return v, ok
	}
}

func TestEvalComputesValues(t *testing.T) {
	names := env(map[string]any{
		"quantity": 4.0, "unit_cost": "2.5", "reorder_level": int64(5), "name": "Mouse",
		"event.value": "42", "node.qty.value": "", "now.date": "2026-12-24", "due": "2026-12-27 09:30:00",
		"node.done.checked": true, "node-id": nil, "node.my-list.selected": 3.0,
	})
	for _, test := range []struct {
		src  string
		want any
	}{
		{"1 + 2 * 3", 7.0},
		{"(1 + 2) * 3", 9.0},
		{"quantity * unit_cost", 10.0},
		{"${quantity} * 2", 8.0},
		{"quantity < reorder_level", true},
		{"quantity >= reorder_level", false},
		{"event.value / 2", 21.0},
		{"node.qty.value * 3", nil}, // empty is null, as in SQL
		{"node.qty.value * 3 = null", true},
		{"node.qty.value < 3", false},
		{"'Item: ' + name", "Item: Mouse"},
		{"name + 1", "Mouse1"},
		{"round(10 / 3, 2)", 3.33},
		{"round(2.5)", 3.0},
		{"floor(-1.5) + ceil(1.2) + abs(-3)", 3.0},
		{"min(3, quantity, 9)", 3.0},
		{"max(unit_cost, 1)", 2.5},
		{"days(now.date, due)", 3.0},
		{"days(now.date, due) < 7 and not node.done.checked", false},
		{"if(quantity < reorder_level, 'Low', 'OK')", "Low"},
		{"now.date < due", true},
		{"'2026-12-24' = now.date", true},
		{"name == 'Mouse' && quantity != 3", true},
		{"!(quantity > 3) || false", false},
		{"-quantity + +2", -2.0},
		{"7 % 4", 3.0},
		{"${node.my-list.selected} + 1", 4.0},
		{"\"say \\\"hi\\\"\"", `say "hi"`},
		{"1.5e2", 150.0},
	} {
		got, err := Eval(test.src, names)
		if err != nil {
			t.Errorf("%s: %v", test.src, err)
			continue
		}
		if got != test.want {
			t.Errorf("%s = %#v, want %#v", test.src, got, test.want)
		}
	}
}

func TestEvalErrorsSayWhatIsWrong(t *testing.T) {
	names := env(map[string]any{"name": "Mouse", "quantity": 4.0})
	for _, test := range []struct{ src, want string }{
		{"", "empty"},
		{"quantity *", "ends where a value was expected"},
		{"(quantity", "expected ) to close"},
		{"quantity 2", "unexpected \"2\""},
		{"name * 2", `can't multiply "Mouse": it is not a number`},
		{strings.Repeat("(", 5000) + "1" + strings.Repeat(")", 5000), "nests more than 100 deep"},
		{strings.Repeat("-", 5000) + "1", "nests more than 100 deep"},
		{strings.Repeat("not ", 5000) + "1", "nests more than 100 deep"},
		{"sqrt(4)", `there is no function "sqrt"`},
		{"round()", "round takes"},
		{"days('soon', '2026-01-01')", `"soon" is not one`},
		{"1 < 2 < 3", "can't be chained"},
		{"'open", "no closing quote"},
		{"quantity ; 2", `";" can't be used`},
		{"${event.}", "is not a name"},
	} {
		_, err := Eval(test.src, names)
		if err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: error %v, want it to say %q", test.src, err, test.want)
		}
	}
	_, err := Eval("quanity * 2", names)
	var nameErr *NameError
	if !errors.As(err, &nameErr) || nameErr.Name != "quanity" {
		t.Fatalf("unknown name gave %v, want a NameError for quanity", err)
	}
}

func TestCheckFindsTypeMistakesBeforeRunning(t *testing.T) {
	types := func(path []string) (Type, bool) {
		switch strings.Join(path, ".") {
		case "quantity", "unit_cost":
			return NumberType, true
		case "name":
			return TextType, true
		case "due":
			return DateType, true
		case "event.value", "node.qty.value":
			return Any, true
		}
		return Any, false
	}
	for _, src := range []string{"quantity * unit_cost", "event.value * 2", "node.qty.value + quantity", "name + ' (' + quantity + ')'", "days(due, '2026-12-31') > 2", "quantity < 5 and name = 'x'", "if(quantity < 5, 1, 0) * 2"} {
		e, err := Parse(src)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if _, err := e.Check(types); err != nil {
			t.Errorf("%s: %v", src, err)
		}
	}
	for _, test := range []struct{ src, want string }{
		{"name * 2", "can't multiply name: it is text, not a number"},
		{"due - quantity", "days(from, to) counts the days"},
		{"quantity < name", "quantity is a number and name is text"},
		{"round(name)", "round needs numbers, and name is text"},
		{"days(quantity, due)", "days needs dates, and quantity is a number"},
		{"quantiy * 2", `unknown name "quantiy"`},
	} {
		e, err := Parse(test.src)
		if err != nil {
			t.Fatalf("%s: %v", test.src, err)
		}
		if _, err := e.Check(types); err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: %v, want %q", test.src, err, test.want)
		}
	}
}

func TestNamesListsWhatAnExpressionReads(t *testing.T) {
	e, err := Parse("node.qty.value * ${node.price.value} + node.qty.value + round(event.x)")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, name := range e.Names() {
		got = append(got, strings.Join(name, "."))
	}
	if strings.Join(got, ",") != "node.qty.value,node.price.value,event.x" {
		t.Fatalf("names = %v", got)
	}
}

func TestSubstituteFillsInKnownNames(t *testing.T) {
	got, err := Substitute("node.qty.value * event.price + ${node.name.value}", func(path []string) (any, bool) {
		switch strings.Join(path, ".") {
		case "node.qty.value":
			return -3.0, true
		case "node.name.value":
			return "it's", true
		}
		return nil, false
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != `(-3) * event.price + 'it\'s'` {
		t.Fatalf("got %s", got)
	}
	value, err := Eval(got, env(map[string]any{"event.price": 2.0}))
	if err != nil || value != "-6it's" {
		t.Fatalf("%s = %v, %v", got, value, err)
	}
}

// TestDivisionByZeroIsNull: as in SQL, so one row's zero doesn't stop a
// total or a rule.
func TestDivisionByZeroIsNull(t *testing.T) {
	for _, src := range []string{"1 / 0", "1 % 0", "quantity / (quantity - 4)"} {
		v, err := Eval(src, env(map[string]any{"quantity": 4.0}))
		if err != nil || v != nil {
			t.Errorf("%s = %v, %v; want null", src, v, err)
		}
	}
}
