package datasamples

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"
)

// two category-like columns of one table don't move in step. A
// deals table's stage and priority took the same rotation, so every Lead
// was Medium and every Proposal High.
func TestGeneratedCategoryColumnsDontMoveInStep(t *testing.T) {
	setRuleNow(t, time.Date(2026, time.March, 18, 9, 0, 0, 0, time.UTC))
	stages := []string{"Lead", "Proposal", "Won", "Lost"}
	priorities := []string{"Medium", "High", "Low"}
	rows := sampleRowsFor(crmDeals(), 10)
	var stagePicks, priorityPicks []int
	pairs := map[string]bool{}
	for _, row := range rows {
		stagePicks = append(stagePicks, slices.Index(stages, fmt.Sprint(row["stage"])))
		priorityPicks = append(priorityPicks, slices.Index(priorities, fmt.Sprint(row["priority"])))
		pairs[fmt.Sprint(row["stage"], "/", row["priority"])] = true
	}
	if reflect.DeepEqual(stagePicks, priorityPicks) {
		t.Fatalf("stage and priority move in step: %v", stagePicks)
	}
	// In step, ten rows give three stage/priority pairs; apart, more.
	if len(pairs) <= 3 {
		t.Fatalf("stage and priority give only the pairs %v", pairs)
	}
	// Same table, same rows.
	if again := sampleRowsFor(crmDeals(), 10); !reflect.DeepEqual(again, rows) {
		t.Fatal("the same table got different rows")
	}
	// Rows appended later continue each column's own rotation.
	more := sampleRowsFrom(crmDeals(), 4, 6)
	if !reflect.DeepEqual(more, rows[4:]) {
		t.Fatalf("rows 4 to 9 generated on their own differ:\n%v\n%v", more, rows[4:])
	}
}

// Every rotation a column can start at still shows three values in its
// first five rows, two, two and one.
func TestSampleRepeatRotationsKeepAFewBars(t *testing.T) {
	for _, offset := range sampleRepeatRotations {
		counts := map[int]int{}
		for i := range 5 {
			counts[sampleRepeatIndexAt(i, offset, 4)]++
		}
		got := slices.Sorted(func(yield func(int) bool) {
			for _, n := range counts {
				if !yield(n) {
					return
				}
			}
		})
		if !reflect.DeepEqual(got, []int{1, 2, 2}) {
			t.Fatalf("rotation %d gives %v in its first five rows", offset, counts)
		}
		seen := map[int]bool{}
		for i := range MaxGeneratedSampleRows {
			seen[sampleRepeatIndexAt(i, offset, 6)] = true
		}
		if len(seen) != 6 {
			t.Fatalf("rotation %d reaches only %v of six values", offset, seen)
		}
	}
}

// The seed comes from the table: tables with the same columns don't all
// start at the same rotation.
func TestSampleTableSeedFollowsTheTable(t *testing.T) {
	seeds := map[int]bool{}
	for _, name := range []string{"deals", "tasks", "leads", "tickets", "orders", "projects"} {
		seeds[sampleTableSeed(&DatabaseTable{ID: name})] = true
	}
	if len(seeds) < 2 {
		t.Fatalf("six tables share the seed %v", seeds)
	}
	if sampleTableSeed(&DatabaseTable{ID: "Deals"}) != sampleTableSeed(&DatabaseTable{ID: "deals"}) {
		t.Fatal("the seed depends on the key's case")
	}
}

// The first five products and books repeat categories and genres.
func TestFirstFiveProductsAndBooksRepeatCategories(t *testing.T) {
	for _, table := range []*DatabaseTable{
		{ID: "products", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}, {Name: "category", Type: "text"}}},
		{ID: "books", Columns: []*DatabaseColumn{{Name: "title", Type: "text"}, {Name: "genre", Type: "text"}}},
	} {
		column := table.Columns[1].Name
		counts := map[string]int{}
		for _, row := range sampleRowsFor(table, 5) {
			counts[fmt.Sprint(row[column])]++
		}
		if len(counts) != 3 {
			t.Fatalf("five %s give the %ss %v, want three, two, two and one", table.ID, column, counts)
		}
	}
}
