package fluidui

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

type tableOrder struct {
	ID        string `ui:"-"`
	Name      string
	Total     float64 `ui:"Total (GBP)"`
	Paid      bool
	CreatedAt time.Time
	Items     []string
	Note      []string `ui:"Note"`
	hidden    string
}

func orderKey(o tableOrder) string { return o.ID }

func someOrders(count int) []tableOrder {
	orders := make([]tableOrder, count)
	for i := range orders {
		orders[i] = tableOrder{ID: fmt.Sprint(i), Name: fmt.Sprintf("Order %04d", count-i), Total: float64(i) * 1.5,
			CreatedAt: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC).Add(time.Duration(i) * time.Hour)}
	}
	return orders
}

// bodyRow reads the cells of row i of a table.
func bodyRow(t *testing.T, view *UI, table string, i int) []string {
	t.Helper()
	slot := view.mustPool(table + "::body").slotAt(i)
	if slot == nil {
		t.Fatalf("row %d is not in a slot", i)
	}
	var cells []string
	for _, w := range slot.live {
		if w.Kind == TextKind {
			cells = append(cells, w.Text)
		}
	}
	return cells
}

func TestTableColumnsComeFromTheStruct(t *testing.T) {
	columns, err := tableColumns[tableOrder](nil)
	if err != nil {
		t.Fatal(err)
	}
	var labels []string
	for _, column := range columns {
		labels = append(labels, column.label)
	}
	if got := strings.Join(labels, "|"); got != "Name|Total (GBP)|Paid|Created At|Note" {
		t.Fatal(got)
	}
	if !columns[1].right || columns[0].right {
		t.Fatal("numbers go on the right")
	}
	if _, err := tableColumns[*tableOrder](nil); err != nil {
		t.Fatal(err)
	}
	if _, err := tableColumns[string](nil); err == nil {
		t.Fatal("a table of strings has no columns")
	}
	if _, err := tableColumns[struct{ hidden int }](nil); err == nil {
		t.Fatal("a struct with nothing to show")
	}
}

func TestATableShowsAndFormatsItsRows(t *testing.T) {
	orders := NewProperty(someOrders(100))
	view := listView(t, idTableOf("orders", orders).Key(orderKey).Element)
	got := bodyRow(t, view, "orders", 2)
	if got[0] != "Order 0098" || got[1] != "3" || got[2] != "No" || got[3] != "2026-01-01 14:00" {
		t.Fatalf("%q", got)
	}
	if len(view.widgets) > 500 {
		t.Fatalf("%d widgets", len(view.widgets))
	}
	heading, ok := view.Lookup("orders::heading-1")
	if !ok || heading.Text != "Total (GBP)" {
		t.Fatal("no heading")
	}
}

func TestATableSorts(t *testing.T) {
	orders := NewProperty(someOrders(1000))
	chosen := NewProperty(tableOrder{})
	view := listView(t, idTableOf("orders", orders).Key(orderKey).Select(chosen).Element)
	clickWidget(t, view, "orders::heading-0")
	layoutTwice(t, view)
	if got := bodyRow(t, view, "orders", 0)[0]; got != "Order 0001" {
		t.Fatal(got)
	}
	if orders.Get()[0].Name != "Order 1000" {
		t.Fatal("sorting changed the slice")
	}
	clickWidget(t, view, "orders::heading-1")
	layoutTwice(t, view)
	if got := bodyRow(t, view, "orders", 0)[1]; got != "0" {
		t.Fatal(got)
	}
	clickWidget(t, view, "orders::heading-1")
	layoutTwice(t, view)
	if got := bodyRow(t, view, "orders", 0)[1]; got != "1498.5" {
		t.Fatal(got)
	}
	if heading, _ := view.Lookup("orders::heading-1"); heading.Icons.Trailing == 0 {
		t.Fatal("no sign of the order")
	}

	// A sort survives an update, and a choice follows its row.
	clickWidget(t, view, view.mustPool("orders::body").slotAt(1).root.ID)
	if chosen.Get().ID != "998" {
		t.Fatalf("%+v", chosen.Get())
	}
	view.Flush()
	changed := orders.Get()
	changed[999].Total = 5000
	orders.Set(changed)
	layoutTwice(t, view)
	if got := bodyRow(t, view, "orders", 0)[1]; got != "5000" {
		t.Fatal(got)
	}
	if slot := view.mustPool("orders::body").slotAt(1); slot.key != "998" || !slot.selected {
		t.Fatalf("%q %v", slot.key, slot.selected)
	}
}

func TestATableIsATable(t *testing.T) {
	orders := NewProperty(someOrders(50))
	view := listView(t, idTableOf("orders", orders).Key(orderKey).Element)
	roles := map[AccessibilityRole]int{}
	for _, node := range view.AccessibilityTree() {
		roles[node.Role]++
	}
	if roles[AccessibilityTable] != 1 || roles[AccessibilityColumnHeader] != 5 || roles[AccessibilityRow] == 0 || roles[AccessibilityCell] != 5*roles[AccessibilityRow] {
		t.Fatalf("%v", roles)
	}
}

func TestATableOfPointers(t *testing.T) {
	first := tableOrder{ID: "a", Name: "First"}
	orders := NewProperty([]*tableOrder{&first, nil})
	view := listView(t, idTableOf("orders", orders).Element)
	clickWidget(t, view, "orders::heading-0")
	layoutTwice(t, view)
	if got := bodyRow(t, view, "orders", 1)[0]; got != "First" {
		t.Fatal(got)
	}
}

func BenchmarkSortATableOfTenThousand(b *testing.B) {
	orders := NewProperty(someOrders(10000))
	view := listView(b, idTableOf("orders", orders).Key(orderKey).Element)
	b.ResetTimer()
	for i := 0; b.Loop(); i++ {
		view.Dispatch(Event{Type: Click, ID: "orders::heading-0"})
		if err := view.Layout(view.Viewport); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSetATableOfTenThousand(b *testing.B) {
	orders := NewProperty(someOrders(10000))
	view := listView(b, idTableOf("orders", orders).Key(orderKey).Element)
	view.Dispatch(Event{Type: Click, ID: "orders::heading-0"})
	first, next := orders.Get(), someOrders(10000)
	for i := range next {
		next[i].Total++
	}
	b.ResetTimer()
	for i := 0; b.Loop(); i++ {
		if i%2 == 0 {
			orders.Set(next)
		} else {
			orders.Set(first)
		}
		view.Flush()
		if err := view.Layout(view.Viewport); err != nil {
			b.Fatal(err)
		}
	}
}
