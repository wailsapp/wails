package datalogic_test

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// bounded is Related that stops a value reading totals without end: past limit reads
// it panics, which the test reports, rather than the stack running out.
type bounded struct {
	datalogic.Related
	reads, limit int
}

func (b *bounded) Referring(object, field, key string) []map[string]any {
	if b.reads++; b.reads > b.limit {
		panic("a value read totals without end")
	}
	return b.Related.Referring(object, field, key)
}

// A computed value that reads itself from inside one of its totals, by this. or by a
// name the related records do not have, reads itself in a circle as surely as one that
// names itself outright, and is refused when it compiles: worked out, or its currency
// found, it would read itself until the stack ran out.
func TestATotalThatReadsItsOwnValueIsACircle(t *testing.T) {
	for _, c := range []struct{ name, expr string }{
		{"this. in a where", "sum(lines.amount where this.loop > 0)"},
		{"a name of its own in a where", "sum(lines.amount where loop > 0)"},
		{"this. in what it adds up", "sum(lines.amount * this.loop)"},
		{"through another of its own", "sum(lines.amount where this.other > 0)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			objects := shop(t)
			objects[1].Computed = append(objects[1].Computed,
				dataobject.Computed{ID: "loop", Name: "Loop", Expr: c.expr},
				dataobject.Computed{ID: "other", Name: "Other", Expr: "loop + 1"})
			set, err := datalogic.CompileSet(objects)
			if err == nil || !strings.Contains(err.Error(), "read each other in a circle") {
				t.Errorf("%s compiles with %v, want a circle refused", c.expr, err)
			}
			logic := set.Logic("order")
			if logic == nil {
				return
			}
			byFile := map[string]*dataobject.Object{}
			for _, object := range objects {
				byFile[object.File] = object
			}
			lines := []map[string]any{{"id": "l1", "order": "o1", "qty": 1.0, "price": 5.0}}
			records := &bounded{limit: 1000, Related: datalogic.Indexes(func(file string) *datalogic.Index {
				if file == "line" {
					return datalogic.NewIndex(byFile[file], lines)
				}
				return nil
			})}
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("%s: %v", c.expr, r)
				}
			}()
			logic.ValueWith(map[string]any{"id": "o1", "number": "A-1"}, "loop", records)
		})
	}
}

// A computed value may still read, inside a total, a field of the related records that
// shares a name with one of its record's values, and its record's own fields by this.
func TestATotalReadsItsRecordsFieldsWithoutACircle(t *testing.T) {
	objects := shop(t)
	objects[1].Computed = append(objects[1].Computed,
		dataobject.Computed{ID: "qty", Name: "Qty", Expr: "sum(lines.amount where qty > 1)"},
		dataobject.Computed{ID: "mine", Name: "Mine", Expr: "count(lines where order = this.id and this.items > 0)"})
	set, err := datalogic.CompileSet(objects)
	if err != nil {
		t.Fatal(err)
	}
	samples := set.Logic("order").Samples()
	if got := []string{samples[0]["qty"], samples[0]["mine"]}; got[0] != "9" || got[1] != "2" {
		t.Fatalf("the first order's totals are %v, want [9 2]", got)
	}
}

// A total read past how far a value reads reads no records. Its rows could read none
// of their own names there, and a name they did not answer would be read of the
// record: an order's amount, sum(amount * lines.qty), which reads its lines' amounts,
// read four references away, would read itself until the stack ran out.
func TestATotalPastHowFarAValueReadsReadsNoRecords(t *testing.T) {
	objects := shop(t)
	objects[1].Computed = append(objects[1].Computed, dataobject.Computed{ID: "amount", Name: "Amount", Expr: "sum(amount * lines.qty)"})
	objects[0].Computed = []dataobject.Computed{{ID: "spent", Name: "Spent", Expr: "sum(orders.amount)"}}
	hop := func(file, to string) *dataobject.Object {
		return parse(t, file, `{"version": 1, "name": "`+file+`", "table": "`+file+`", "fields": [
		{"id": "id", "name": "ID", "type": "string", "key": true},
		{"id": "to", "name": "To", "type": "string", "references": "`+to+`"}]}`)
	}
	far := hop("far", "middle")
	far.Computed = []dataobject.Computed{{ID: "spent", Name: "Spent", Expr: "to.to.to.spent"}}
	objects = append(objects, far, hop("middle", "near"), hop("near", "customer"))
	set, err := datalogic.CompileSet(objects)
	if err != nil {
		t.Fatal(err)
	}
	byFile := map[string]*dataobject.Object{}
	for _, object := range objects {
		byFile[object.File] = object
	}
	tables := map[string][]map[string]any{
		"middle":   {{"id": "m1", "to": "n1"}},
		"near":     {{"id": "n1", "to": "c1"}},
		"customer": {{"id": "c1", "name": "Acme"}},
		"order":    {{"id": "o1", "customer": "c1"}},
		"line":     {{"id": "l1", "order": "o1", "qty": 2.0, "price": 3.0}},
	}
	records := &bounded{limit: 1000, Related: datalogic.Indexes(func(file string) *datalogic.Index {
		return datalogic.NewIndex(byFile[file], tables[file])
	})}
	defer func() {
		if r := recover(); r != nil {
			t.Fatal(r)
		}
	}()
	logic := set.Logic("far")
	if got, _ := logic.ValueWith(map[string]any{"id": "f1", "to": "m1"}, "spent", records); got != "0" {
		t.Errorf("a total four references away reads %q, want 0", got)
	}
	if got, _ := set.Logic("customer").ValueWith(map[string]any{"id": "c1"}, "spent", records); got != "12" {
		t.Errorf("the customer spent %q, want 12", got)
	}
}

// An object whose computed values read each other in a circle is refused, and keeps
// none of them, so another object that compiles and reads them, through a reference or
// in a total, reads nothing of them rather than going round the circle: on the canvas,
// whose preview compiles every data file and leaves the refused ones' records to read.
func TestAValueReadingARefusedCircleReadsNothing(t *testing.T) {
	objects := shop(t)
	customer, order, line := objects[0], objects[1], objects[2]
	// A circle through a total of the customer's orders, and one of a line's own values.
	customer.Computed = []dataobject.Computed{{ID: "loop", Name: "Loop", Expr: "sum(orders.items where this.loop > 0)"}}
	line.Computed = append(line.Computed, dataobject.Computed{ID: "p", Name: "P", Expr: "q + 1"}, dataobject.Computed{ID: "q", Name: "Q", Expr: "p + 1"})
	order.Computed = append(order.Computed,
		dataobject.Computed{ID: "looped", Name: "Looped", Expr: "customer.loop"},
		dataobject.Computed{ID: "ps", Name: "Ps", Expr: "sum(lines.p)"})
	set, err := datalogic.CompileSet(objects)
	if set.Problem("customer") == nil || set.Problem("line") == nil || set.Problem("order") != nil {
		t.Fatalf("the circles compile with %v", err)
	}
	byFile := map[string]*dataobject.Object{}
	for _, object := range objects {
		byFile[object.File] = object
	}
	tables := map[string][]map[string]any{
		"customer": {{"id": "c1", "name": "Acme"}},
		"order":    {{"id": "o1", "customer": "c1"}},
		"line":     {{"id": "l1", "order": "o1", "qty": 2.0, "price": 3.0}},
	}
	records := &bounded{limit: 1000, Related: datalogic.Indexes(func(file string) *datalogic.Index {
		return datalogic.NewIndex(byFile[file], tables[file])
	})}
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatal(r)
			}
		}()
		for _, name := range []string{"looped", "ps"} {
			if got, known := set.Logic("order").ValueWith(map[string]any{"id": "o1", "customer": "c1"}, name, records); !known || got != map[string]string{"looped": "", "ps": "0"}[name] {
				t.Errorf("an order's %s reads %q (known %v)", name, got, known)
			}
		}
	}()
	files := fstest.MapFS{}
	for _, object := range objects {
		content, err := json.Marshal(object)
		if err != nil {
			t.Fatal(err)
		}
		files["data/"+object.File+dataobject.Extension] = &fstest.MapFile{Data: content}
	}
	root := &viewdoc.Node{ID: "root", Type: "page", Children: []*viewdoc.Node{
		{ID: "orders", Type: viewdoc.DataSourceType, Props: map[string]any{"object": "order", "name": "orders"}},
	}}
	rows := datalogic.PreviewRows(files, ".", root)["orders.rows"]
	if len(rows) != 3 || rows[0]["looped"] != "" || rows[0]["ps"] != "0" || rows[0]["items"] != "2" {
		t.Errorf("the canvas shows the orders as %v", rows)
	}
}
