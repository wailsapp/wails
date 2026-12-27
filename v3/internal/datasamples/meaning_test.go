package datasamples

import (
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestSampleRowsFollowWhatTheTableHolds: generated sample rows read their
// table as well as their column names, so a products table gets
// products, a books table books, and only tables about people get people's
// names.
func TestSampleRowsFollowWhatTheTableHolds(t *testing.T) {
	min, max := 0.0, 50.0
	products := &DatabaseTable{ID: "products", Columns: []*DatabaseColumn{
		{Name: "name", Type: "text"}, {Name: "sku", Type: "text", Unique: true}, {Name: "quantity", Type: "integer", Min: &min, Max: &max},
		{Name: "category", Type: "text"}, {Name: "reorder_level", Type: "integer"}, {Name: "unitCost", Type: "real"}, {Name: "status", Type: "text"},
	}}
	rows := sampleRowsFor(products, 12)
	if again := sampleRowsFor(products, 12); !reflect.DeepEqual(rows, again) {
		t.Fatal("generated rows differ between calls")
	}
	sku := regexp.MustCompile(`^[A-Z]{1,3}-\d{4}$`)
	skus := map[any]bool{}
	for i, row := range rows {
		name, _ := row["name"].(string)
		if !slices.Contains(sampleProductNames, name) {
			t.Errorf("row %d name %q is not a product", i, name)
		}
		if code, _ := row["sku"].(string); !sku.MatchString(code) || skus[code] {
			t.Errorf("row %d sku %q (repeated %v)", i, code, skus[code])
		}
		skus[row["sku"]] = true
		if q, _ := row["quantity"].(float64); q < 0 || q > 50 || q != float64(int(q)) {
			t.Errorf("row %d quantity %v", i, row["quantity"])
		}
		if c, _ := row["category"].(string); !slices.Contains(sampleProductKinds, c) {
			t.Errorf("row %d category %q is not a product category", i, c)
		}
		if level, _ := row["reorder_level"].(float64); level < 3 || level > 8 {
			t.Errorf("row %d reorder level %v", i, row["reorder_level"])
		}
		if cost, _ := row["unitCost"].(float64); cost <= 1 || cost >= 500 {
			t.Errorf("row %d unit cost %v", i, row["unitCost"])
		}
		if s, _ := row["status"].(string); !slices.Contains(sampleStockStatuses, s) {
			t.Errorf("row %d status %q", i, s)
		}
	}
	// The first product's SKU is made from its name.
	if rows[0]["name"] != "Wireless mouse" || rows[0]["sku"] != "WM-1001" {
		t.Errorf("first product %v %v", rows[0]["name"], rows[0]["sku"])
	}

	for _, tc := range []struct {
		table  *DatabaseTable
		column string
		want   []string
	}{
		{&DatabaseTable{ID: "books", Columns: []*DatabaseColumn{{Name: "title", Type: "text"}, {Name: "author", Type: "text"}}}, "title", sampleBookTitles},
		{&DatabaseTable{ID: "books", Columns: []*DatabaseColumn{{Name: "title", Type: "text"}, {Name: "author", Type: "text"}}}, "author", sampleBookAuthors},
		{&DatabaseTable{ID: "reading_list", Columns: []*DatabaseColumn{{Name: "status", Type: "text"}}}, "status", sampleBookStatuses},
		{&DatabaseTable{ID: "habits", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}}}, "name", sampleHabitNames},
		{&DatabaseTable{ID: "expenses", Columns: []*DatabaseColumn{{Name: "description", Type: "text"}, {Name: "category", Type: "text"}}}, "description", sampleExpenseNames},
		{&DatabaseTable{ID: "expenses", Columns: []*DatabaseColumn{{Name: "description", Type: "text"}, {Name: "category", Type: "text"}}}, "category", sampleExpenseKinds},
		{&DatabaseTable{ID: "tasks", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}}}, "name", sampleTitles},
		{&DatabaseTable{ID: "orders", Columns: []*DatabaseColumn{{Name: "status", Type: "text"}}}, "status", sampleOrderStatuses},
		{&DatabaseTable{ID: "recipes", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}}}, "name", sampleRecipeNames},
	} {
		for i, row := range sampleRowsFor(tc.table, 6) {
			if got, _ := row[tc.column].(string); !slices.Contains(tc.want, got) {
				t.Errorf("%s.%s row %d = %q, want one of %v", tc.table.Key(), tc.column, i, got, tc.want)
			}
		}
	}

	// People's names only where the table or column is about people.
	contacts := sampleRowsFor(&DatabaseTable{ID: "contacts", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}, {Name: "email", Type: "text"}}}, 3)
	if contacts[0]["name"] != "Ada Lovelace" || contacts[0]["email"] != "ada.lovelace@example.com" {
		t.Errorf("contacts row %v", contacts[0])
	}
	orders := sampleRowsFor(&DatabaseTable{ID: "orders", Columns: []*DatabaseColumn{{Name: "customer", Type: "text"}}}, 1)
	if orders[0]["customer"] != "Ada Lovelace" {
		t.Errorf("an order's customer is a person, got %v", orders[0]["customer"])
	}
	assets := sampleRowsFor(&DatabaseTable{ID: "gadgets", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}}}, 2)
	if assets[0]["name"] != "Atlas" || assets[1]["name"] != "Beacon" {
		t.Errorf("a table that isn't about people names its rows with names of their own: %v", assets)
	}
	for _, row := range sampleRowsFor(products, 12) {
		for column, value := range row {
			if text, ok := value.(string); ok && slices.ContainsFunc(sampleLastNames, func(last string) bool { return strings.Contains(text, last) }) {
				t.Errorf("products.%s = %q is a person", column, text)
			}
		}
	}
}

func TestSampleTableKindReadsTheTableName(t *testing.T) {
	for name, want := range map[string]sampleKind{
		"products": sampleKindProduct, "inventory_items": sampleKindProduct, "Product": sampleKindProduct,
		"people": sampleKindPerson, "customers": sampleKindPerson, "teamMembers": sampleKindPerson,
		"books": sampleKindBook, "reading_list": sampleKindBook,
		"todo_items": sampleKindProduct, "todos": sampleKindTask, "expenses": sampleKindExpense,
		"categories": sampleKindGeneric, "widgets": sampleKindGeneric,
	} {
		if got := sampleTableKind(&DatabaseTable{ID: name}); got != want {
			t.Errorf("%s reads as %q, want %q", name, got, want)
		}
	}
	if got := sampleSingular("categories"); got != "category" {
		t.Errorf("singular of categories = %q", got)
	}
}
