package datasamples

import (
	"math"
	"time"
)

var

// sampleDayOffsets are how many days before today each generated row of a
// twelve-row cycle falls: today, yesterday, then spread over six weeks.
sampleDayOffsets = []int{0, 1, 3, 6, 8, 12, 15, 19, 23, 27, 33, 40}

// sampleDaysBack is how many days before today row index is dated. Rows past
// the first twelve continue six weeks further back each cycle.
func sampleDaysBack(index int) int {
	return sampleDayOffsets[index%len(sampleDayOffsets)] + 42*(index/len(sampleDayOffsets))
}

// sampleToday is the day generated dates count back from.
func sampleToday() time.Time {
	now := ruleNow()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
}

// sampleDateValue is row index's value for a date column: "2026-12-25".
// An invoice's or an order's dates spread over months (sampleDaysBackFor).
func sampleDateValue(row sampleRow, index int) string {
	return sampleToday().AddDate(0, 0, -sampleDaysBackFor(row.kind, index)).Format(time.DateOnly)
}

// sampleDateTimeValue is row index's value for a datetime column: on its
// day at a working-day time, today's no later than now (sampleTimeOn), stored as a saved row's datetime is (StoredDateTime).
func sampleDateTimeValue(row sampleRow, index int) string {
	day := sampleToday().AddDate(0, 0, -sampleDaysBackFor(row.kind, index))
	return StoredDateTime(sampleTimeOn(day, ruleNow(), index))
}

// sampleBooleanFor is row index's value for a boolean column. A column whose
// default is true is true in four rows of five; otherwise a third of the
// rows are true, as before (sampleBooleanValue), which leans towards false.
func sampleBooleanFor(column *DatabaseColumn, index int) bool {
	if column != nil && column.Default == "true" {
		return index%5 != 3
	}
	return sampleBooleanValue(column.Name, index)
}

var

// sampleRepeatCycle picks which of a few values each row of a ten-row cycle
// takes: the first value most often, then the second and third, so five rows
// of three values read 2, 2 and 1, and ten rows 5, 3 and 2.
sampleRepeatCycle = []int{0, 1, 0, 2, 1, 0, 0, 2, 1, 0}

// sampleRepeatIndex is which of n values row index takes, repeating a few of
// them (sampleRepeatCycle). Values past the third appear from the eleventh row
// on, so every declared choice is reached in a long table.
func sampleRepeatIndex(index, n int) int {
	if n <= 0 {
		return 0
	}
	pick := sampleRepeatCycle[index%len(sampleRepeatCycle)]
	if cycle := index / len(sampleRepeatCycle); cycle > 0 && n > 3 {
		pick += 3 * cycle
	}
	return pick % n
}

var

// sampleCategoryLists are the values a category-like text column repeats,
// by the words of its name. The first list whose words the name has wins.
sampleCategoryLists = []struct {
	words  []string
	values []string
}{
	{[]string{"stage", "phase", "pipeline", "funnel"}, []string{"Lead", "Proposal", "Won", "Lost"}},
	{[]string{"status", "state"}, []string{"Open", "In progress", "Done", "Blocked"}},
	{[]string{"priority", "urgency", "severity"}, []string{"Medium", "High", "Low"}},
	{[]string{"tier", "plan"}, []string{"Pro", "Free", "Team"}},
	{[]string{"segment", "source", "channel"}, []string{"Website", "Referral", "Email"}},
	{[]string{"region", "territory", "zone"}, []string{"North", "South", "East", "West"}},
	{[]string{"category", "tag", "type", "kind", "group", "department", "section"}, []string{"Work", "Home", "Errands", "Ideas", "Health"}},
}

var

// sampleLargeMoneyValues are a deal's, a budget's or a salary's size.
sampleLargeMoneyValues = []float64{1200, 4500, 850, 12000, 3200, 7800, 2400, 950, 15000, 5600, 680, 9300}

var

// sampleLargeMoneyNames read as a large amount of money.
sampleLargeMoneyNames = []string{"value", "revenue", "budget", "salary", "income", "deal", "contract", "mrr", "arr", "worth", "valuation", "balance"}

// sampleLargeMoney is row index's value for a column named like a large
// amount of money (sampleLargeMoneyNames); ok is false for any other column.
func sampleLargeMoney(name string, integer bool, index int) (float64, bool) {
	if !sampleNameHas(name, sampleLargeMoneyNames...) {
		return 0, false
	}
	value := sampleLargeMoneyValues[index%len(sampleLargeMoneyValues)]
	if index >= len(sampleLargeMoneyValues) {
		value += float64(index/len(sampleLargeMoneyValues)) * 50
	}
	if integer {
		return math.Round(value), true
	}
	return value, true
}
