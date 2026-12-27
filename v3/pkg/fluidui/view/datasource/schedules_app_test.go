package datasource_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/data"
)

// restock is the stock app with a schedule that reorders what has run out, on a
// clock fixed at 09:00 on Monday 16 March 2026.
const restock = "testdata/restock"

// TestTheRestockAppRunsItsSchedule builds the restock app as its own module and runs
// it as wails3 shot does, as TestTheStockAppBuildsAndRuns does the stock app: as its
// view loads, its schedule's first check, on the app's own clock, reorders the hub,
// which has run out, by adding a product to the table the app made, and keeps that it
// ran for the day beside the database. It takes a minute and a display, so it runs
// when FLUIDUI_BUILD_APPS=1.
func TestTheRestockAppRunsItsSchedule(t *testing.T) {
	db, folder := buildAndRunIn(t, restock)
	products, err := data.OpenTable[stockProduct](db, "product")
	must(t, err)
	all, err := products.List()
	must(t, err)
	var names []string
	for _, product := range all {
		names = append(names, product.Name)
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{"Cable", "Hub", "Mouse", "Reorder Hub on 2026-03-16"}) {
		t.Fatalf("the restock app's table holds %q", names)
	}
	ran, err := os.ReadFile(filepath.Join(folder, "schedules.json"))
	if err != nil || string(ran) != "{\n  \"product/reorder/08:00\": \"2026-03-16\"\n}\n" {
		t.Errorf("the app kept what ran as %q (%v)", ran, err)
	}
}
