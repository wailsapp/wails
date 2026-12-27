package expr

import (
	"errors"
	"strings"
	"testing"
)

// relatedEnv is a contact's row: its own columns, and its deals' values as
// Lists.
func relatedEnv() Env {
	return func(path []string) (any, bool) {
		switch strings.Join(path, ".") {
		case "name":
			return "Ada", true
		case "deals":
			return List{1.0, 2.0, 3.0}, true
		case "deals.value":
			return List{1200.0, "", "3500"}, true
		case "deals.stage":
			return List{"Lead", "Won", nil}, true
		case "none.value":
			return List{}, true
		}
		return nil, false
	}
}

func TestAggregatesTotalRelatedRows(t *testing.T) {
	for _, test := range []struct {
		src  string
		want any
	}{
		{"count(deals)", 3.0},
		{"count(deals.value)", 2.0}, // the empty one is null
		{"sum(deals.value)", 4700.0},
		{"avg(deals.value)", 2350.0},
		{"min(deals.value)", 1200.0},
		{"max(deals.value)", 3500.0},
		{"sum(deals.value) / count(deals)", 4700.0 / 3},
		{"sum(none.value)", 0.0},
		{"count(none.value)", 0.0},
		{"avg(none.value)", nil},
		{"max(none.value)", nil},
		{"count(deals.stage)", 2.0},
		{"sum(1, 2, null)", 3.0},
		{"min(3, 1, 2)", 1.0},
		{"max(3, null)", 3.0},
	} {
		got, err := Eval(test.src, relatedEnv())
		if err != nil {
			t.Fatalf("%s: %v", test.src, err)
		}
		if got != test.want {
			t.Errorf("%s = %#v, want %#v", test.src, got, test.want)
		}
	}
}

func TestAListIsOnlyReadByATotal(t *testing.T) {
	for _, src := range []string{"deals.value * 2", "deals.value", "deals = 3", "not deals"} {
		_, err := Eval(src, relatedEnv())
		if err == nil || !strings.Contains(err.Error(), "total them with sum(") {
			t.Errorf("%s: want the total-them error, got %v", src, err)
		}
	}
	if _, err := Eval("sum(deals.stage)", relatedEnv()); err == nil || !strings.Contains(err.Error(), "sum needs numbers") {
		t.Errorf("sum of text: %v", err)
	}
}

func TestCheckKnowsLists(t *testing.T) {
	types := func(path []string) (Type, bool) {
		switch strings.Join(path, ".") {
		case "deals", "deals.value", "deals.stage":
			return ListType, true
		case "name":
			return TextType, true
		}
		return Any, false
	}
	for _, src := range []string{"count(deals)", "sum(deals.value) * 2", "count(deals.stage)"} {
		e, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		if typ, err := e.Check(types); err != nil || typ != NumberType {
			t.Errorf("%s: %v %v", src, typ, err)
		}
	}
	e, _ := Parse("deals.value + 1")
	if _, err := e.Check(types); err == nil || !strings.Contains(err.Error(), "total them") {
		t.Errorf("a List in arithmetic: %v", err)
	}
	e, _ = Parse("sum(name)")
	if _, err := e.Check(types); err == nil || !strings.Contains(err.Error(), "sum needs numbers") {
		t.Errorf("sum of text: %v", err)
	}
	e, _ = Parse("count(dealz)")
	var nameErr *NameError
	if _, err := e.Check(types); !errors.As(err, &nameErr) || nameErr.Name != "dealz" {
		t.Errorf("an unknown related table: %v", err)
	}
}
