package expr

import (
	"errors"
	"strings"
	"testing"
)

// rowsEnv is a person's row with deals related through owner and
// created_by, and an invoice's lines.
func rowsEnv() Env {
	row := func(cells map[string]any) Env {
		return func(path []string) (any, bool) {
			if len(path) != 1 {
				return nil, false
			}
			value, ok := cells[path[0]]
			return value, ok
		}
	}
	owned := Rows{
		row(map[string]any{"id": 1.0, "stage": "Won", "value": 1200.0}),
		row(map[string]any{"id": 2.0, "stage": "Lost", "value": 500.0}),
		row(map[string]any{"id": 3.0, "stage": "Lead", "value": nil}),
		row(map[string]any{"id": 4.0, "stage": "Won", "value": 300.0}),
	}
	created := Rows{row(map[string]any{"id": 5.0, "stage": "Won", "value": 99.0})}
	lines := Rows{
		row(map[string]any{"id": 1.0, "qty": 2.0, "unit_price": 10.0}),
		row(map[string]any{"id": 2.0, "qty": 3.0, "unit_price": 2.5}),
	}
	return func(path []string) (any, bool) {
		if path[0] == RowsRoot {
			switch path[1] + "/" + path[2] {
			case "deals/owner":
				return owned, true
			case "deals/created_by":
				return created, true
			case "lines/":
				return lines, true
			}
			return nil, false
		}
		switch strings.Join(path, ".") {
		case "name":
			return "Ada", true
		case "target":
			return 1000.0, true
		case "now.date":
			return "2026-12-25", true
		}
		return nil, false
	}
}

func TestFilteredAndComputedTotals(t *testing.T) {
	for _, test := range []struct {
		src  string
		want any
	}{
		{"count(deals via owner)", 4.0},
		{"count(deals via owner where stage = 'Won')", 2.0},
		{"count(deals where stage = 'Won' via owner)", 2.0},
		{"sum(deals.value via owner where stage != 'Lost')", 1500.0},
		{"sum(deals.value via owner where deals.stage = 'Won')", 1500.0},
		{"count(deals.value via owner)", 3.0}, // a null value is skipped
		{"avg(deals.value via owner where stage = 'Won')", 750.0},
		{"max(deals.value via owner where value < target)", 500.0}, // target is the outer row's
		{"min(deals.value via owner where stage = 'Nothing')", nil},
		{"sum(deals.value via owner where stage = 'Nothing')", 0.0},
		{"count(deals via created_by)", 1.0},
		{"sum(lines.qty * lines.unit_price)", 27.5},
		{"sum(lines.qty * unit_price where qty > 2)", 7.5},
		{"max(lines.qty * lines.unit_price)", 20.0},
		{"count(lines where id = 2)", 1.0},
		{"sum(lines.qty * lines.unit_price) + count(deals via owner)", 31.5},
		{"count(deals via owner where stage = 'Won') > 1", true},
	} {
		got, err := Eval(test.src, rowsEnv())
		if err != nil {
			t.Fatalf("%s: %v", test.src, err)
		}
		if got != test.want {
			t.Errorf("%s = %#v, want %#v", test.src, got, test.want)
		}
	}
}

func TestTotalClausesSyntax(t *testing.T) {
	for _, test := range []struct{ src, want string }{
		{"round(deals where stage = 'Won')", "where goes inside a total of one related table"},
		{"sum(1, 2 where x = 1)", "where goes inside a total of one related table"},
		{"count(deals via)", "via names the related table's reference column"},
		{"count(deals via 'owner')", "via names the related table's reference column"},
		{"count(deals via a via b)", "names one reference column"},
		{"count(deals where a = 1 where b = 2)", "has one where"},
		{"count(deals where)", "expected a value"},
	} {
		_, err := Parse(test.src)
		if err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: %v, want %q", test.src, err, test.want)
		}
	}
}

func TestTotalsReadingNoRelatedTable(t *testing.T) {
	// Without a where or via, an expression over plain values is a plain
	// total.
	if got, err := Eval("sum(target * 2)", rowsEnv()); err != nil || got != 2000.0 {
		t.Errorf("sum(target * 2) = %v %v", got, err)
	}
	// With one, the table must be related: a NameError on it, with the
	// table and via, so the caller can explain.
	for _, src := range []string{"count(deals where stage = 'Won')", "count(tasks via owner)"} {
		_, err := Eval(src, rowsEnv())
		var nameErr *NameError
		if !errors.As(err, &nameErr) || nameErr.Table == "" || nameErr.Name != nameErr.Table {
			t.Errorf("%s: %#v, want a NameError on the table", src, err)
		}
	}
	// A column the related row doesn't have, nor the outer row.
	_, err := Eval("count(deals via owner where stagee = 'Won')", rowsEnv())
	var nameErr *NameError
	if !errors.As(err, &nameErr) || nameErr.Name != "stagee" || nameErr.Table != "deals" || nameErr.Via != "owner" {
		t.Errorf("a misspelt column: %#v", err)
	}
}

// rowsTypes types the same names as rowsEnv.
func rowsTypes(path []string) (Type, bool) {
	if path[0] == RowRoot {
		table := path[1] + "/" + path[2]
		if table != "deals/owner" && table != "deals/created_by" && table != "lines/" {
			return Any, false
		}
		if len(path) == 3 {
			return Any, true
		}
		switch strings.Join(path[3:], ".") {
		case "id", "value", "qty", "unit_price":
			return NumberType, true
		case "stage":
			return TextType, true
		}
		return Any, false
	}
	switch strings.Join(path, ".") {
	case "name":
		return TextType, true
	case "target":
		return NumberType, true
	}
	return Any, false
}

func TestCheckFilteredAndComputedTotals(t *testing.T) {
	for _, src := range []string{
		"count(deals via owner where stage = 'Won')",
		"sum(lines.qty * lines.unit_price)",
		"sum(deals.value via owner where value < target) / 2",
	} {
		parsed, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := parsed.Check(rowsTypes); err != nil || got != NumberType {
			t.Errorf("%s: %v %v", src, got, err)
		}
	}
	for _, test := range []struct{ src, name, table string }{
		{"count(deals via owner where stagee = 'Won')", "stagee", "deals"},
		{"sum(lines.qty * lines.price)", "lines.price", "lines"},
		{"count(deals where stage = 'Won')", "deals", "deals"}, // two references: which one?
	} {
		parsed, _ := Parse(test.src)
		_, err := parsed.Check(rowsTypes)
		var nameErr *NameError
		if !errors.As(err, &nameErr) || nameErr.Name != test.name || nameErr.Table != test.table {
			t.Errorf("%s: %#v, want a NameError on %s in %s", test.src, err, test.name, test.table)
		}
	}
	parsed, _ := Parse("sum(deals.stage via owner)")
	if _, err := parsed.Check(rowsTypes); err == nil || !strings.Contains(err.Error(), "sum needs numbers") {
		t.Errorf("a sum of text: %v", err)
	}
}

func TestTotalsListTheirNames(t *testing.T) {
	parsed, err := Parse("count(deals via owner where stage = node.pick.value) + sum(lines.qty * lines.unit_price) + target")
	if err != nil {
		t.Fatal(err)
	}
	totals, outside := parsed.Totals()
	if len(totals) != 2 || totals[0].Via != "owner" || totals[0].Candidates[0] != "deals" || totals[1].Candidates[0] != "lines" {
		t.Fatalf("totals %#v", totals)
	}
	if got := len(totals[0].Names); got != 3 { // deals, stage, node.pick.value
		t.Errorf("the first total reads %v", totals[0].Names)
	}
	if len(outside) != 1 || outside[0][0] != "target" {
		t.Errorf("outside %v", outside)
	}
	// Names lists those inside a where too, so a where's component values
	// are found and written in.
	var found bool
	for _, name := range parsed.Names() {
		found = found || strings.Join(name, ".") == "node.pick.value"
	}
	if !found {
		t.Errorf("Names misses a name inside a total's where: %v", parsed.Names())
	}
}
