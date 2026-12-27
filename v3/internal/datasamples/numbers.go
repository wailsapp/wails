package datasamples

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

var

// categoryBudgets are sampleBudgetCats' monthly budgets, in order.
categoryBudgets = []float64{400, 1200, 150, 180, 120, 80, 50, 60, 40, 200, 300, 50}

var

// openingBalances are an account's opening balance, by
// sampleBudgetAccts' order.
openingBalances = []float64{1250, 4800, 350, 60, 2100, 75, 6200, 3400, 15800, 25, 140, 2500}

// moneyValue is row index's budget or opening balance; ok is false for
// any other column.
func (s sampleRow) moneyValue(name string, integer bool, index int) (float64, bool) {
	var value float64
	switch {
	case sampleNameHas(name, "budget", "budgeted", "limit") && (s.tableIs("category", "categories", "envelope", "budget") || s.domain == sampleDomainBudget):
		value = categoryBudgets[index%len(categoryBudgets)]
	case sampleNameHas(name, "opening", "starting", "initial") && (sampleNameHas(name, "balance") || s.tableIs("account", "wallet") || s.domain == sampleDomainBudget):
		value = openingBalances[index%len(openingBalances)]
	default:
		return 0, false
	}
	if integer {
		return math.Round(value), true
	}
	return value, true
}

var

// defaultSteps are how far each row of a twelve-row cycle is from a
// column's default, in steps of about an eighth of it.
defaultSteps = []float64{0, -1, 0, -2, 1, 0, -1, 2, 0, -1, 1, 0}

// defaultNumber is row index's value around column's default; ok is
// false when it has none, it isn't a number, or it is under 5.
func defaultNumber(column *DatabaseColumn, integer bool, index int) (float64, bool) {
	text := strings.TrimSpace(column.Default)
	if text == "" {
		return 0, false
	}
	value, err := strconv.ParseFloat(text, 64)
	if err != nil || math.Abs(value) < 5 || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, false // 0 or a small default (every = 1, shared_by = 1) is no guide to the rows
	}
	offset := defaultSteps[index%len(defaultSteps)]
	if integer {
		step := math.Max(1, math.Round(math.Abs(value)*0.12))
		return value + offset*step, true
	}
	return math.Round(value*(1+offset*0.1)*100) / 100, true
}

var

// homeIntervals are how often each of a home's tasks comes round: a
// number of months, or of days for Pump bike tyres.
homeIntervals = map[string]sampleInterval{
	"Service boiler": {12, false}, "Bleed radiators": {12, false},
	"Check tyre pressure": {1, false}, "Book car service": {12, false},
	"Clean gutters": {6, false}, "Check downpipes": {6, false},
	"Test smoke alarms": {1, false}, "Replace alarm batteries": {12, false},
	"Defrost freezer": {6, false}, "Clean fridge coils": {12, false},
	"Clean washer filter": {1, false}, "Run a hot wash": {1, false},
	"Sharpen mower blade": {12, false}, "Change mower oil": {12, false},
	"Clean dishwasher filter": {1, false}, "Descale dishwasher": {3, false},
	"Flush water heater": {12, false}, "Check heater valve": {12, false},
	"Inspect roof tiles": {12, false}, "Clear moss from roof": {12, false},
	"Oil bike chain": {1, false}, "Pump bike tyres": {14, true},
	"Sweep chimney": {12, false}, "Check chimney cowl": {12, false},
}

// settleSampleHomeIntervals gives a home's tasks the intervals they keep:
// the car is serviced every 12 months and the smoke alarms tested every
// month, not "every 5 days" (names kept the generic numbers). The
// interval is written in the unit column's choices (months, else weeks,
// else days, or a year for 12 months), or in the unit the every column's
// name says (every_days), else in days.
func settleSampleHomeIntervals(meaning sampleRow, table *DatabaseTable, rows []map[string]any) {
	if meaning.domain != sampleDomainHome || meaning.kind != sampleKindTask {
		return
	}
	settleSampleIntervals(table, rows, homeIntervals, func(name string) bool { return sampleIsTitle(name) || sampleNameHas(name, "task") })
}

type

// sampleInterval is how often a named row comes round: every months, or
// every days when days is set.
sampleInterval struct {
	every int
	days  bool
}

// settleSampleIntervals gives each row whose title (a column title says is
// one) intervals names the interval it keeps, in the unit column's words,
// and a last-done date so a few are overdue and a few due this week:
// a home's tasks and a budget's bills.
func settleSampleIntervals(table *DatabaseTable, rows []map[string]any, intervals map[string]sampleInterval, isTitle func(name string) bool) {
	var every, unit, title, last *DatabaseColumn
	for _, c := range table.Columns {
		if c == nil {
			continue
		}
		name := sampleSnake(c.Name)
		switch kind := NormalizeDatabaseType(c.Type); {
		case last == nil && kind == "date" && sampleNameHas(name, "last"):
			last = c
		case every == nil && (kind == "integer" || kind == "real") && sampleNameHas(name, "every", "interval", "frequency"):
			every = c
		case unit == nil && kind == "text" && len(c.ChoiceList()) > 0 && slices.ContainsFunc(c.ChoiceList(), func(choice string) bool { return unitOf(choice) != "" }):
			unit = c
		case title == nil && kind == "text" && len(c.ChoiceList()) == 0 && isTitle(name):
			title = c
		}
	}
	if every == nil || title == nil {
		return
	}
	for position, row := range rows {
		text, _ := row[title.Name].(string)
		interval, ok := intervals[strings.TrimRight(text, " 0123456789")]
		if !ok {
			continue
		}
		days, weeks, months := interval.every, max(1, (interval.every+3)/7), max(1, (interval.every+15)/30)
		if !interval.days {
			days = int(math.Round(float64(interval.every) * 365 / 12))
			weeks = int(math.Round(float64(interval.every) * 52 / 12))
			months = interval.every
		}
		n, word := days, "day"
		if unit != nil {
			choices := map[string]string{}
			for _, choice := range unit.ChoiceList() {
				if u := unitOf(choice); u != "" && choices[u] == "" {
					choices[u] = choice
				}
			}
			switch {
			case !interval.days && choices["month"] != "":
				n, word = interval.every, "month"
			case !interval.days && interval.every == 12 && choices["year"] != "":
				n, word = 1, "year"
			case choices["week"] != "":
				n, word = weeks, "week"
			case choices["day"] != "":
				n, word = days, "day"
			case choices["month"] != "":
				n, word = months, "month"
			default:
				continue
			}
			row[unit.Name] = choices[word]
		} else {
			switch name := sampleSnake(every.Name); {
			case sampleNameHas(name, "months", "month"):
				n = months
			case sampleNameHas(name, "weeks", "week"):
				n = weeks
			}
		}
		written := fitSampleValue(every, float64(n))
		row[every.Name] = written
		if f, ok := written.(float64); ok && last != nil {
			row[last.Name] = lastDone(position, int(f), word).Format(time.DateOnly)
		}
	}
}

var

// nextDueIn are how many days from today each task of a twelve-row
// cycle is next due: a few overdue, a few this week, the rest later, as a
// home's list is on any day.
nextDueIn = []int{-3, 1, 0, 12, -10, 5, 40, 3, 90, -1, 20, 150}

// lastDone is when task position was last done, so that every n words
// after it falls nextDueIn days from today, never after today.
func lastDone(position, n int, word string) time.Time {
	today := sampleToday()
	back := func(from time.Time) time.Time {
		switch word {
		case "week":
			return from.AddDate(0, 0, -7*n)
		case "month", "year":
			months := n
			if word == "year" {
				months = 12 * n
			}
			first := time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, from.Location()).AddDate(0, -months, 0)
			last := first.AddDate(0, 1, -1).Day()
			return first.AddDate(0, 0, min(from.Day(), last)-1)
		}
		return from.AddDate(0, 0, -n)
	}
	done := back(today.AddDate(0, 0, nextDueIn[position%len(nextDueIn)]))
	if done.After(today) {
		return today
	}
	return done
}

// unitOf is the unit a choice names (day, week, month, year), or "".
func unitOf(choice string) string {
	word := strings.ToLower(strings.TrimSpace(choice))
	for _, unit := range []string{"day", "week", "month", "year"} {
		if word == unit || word == unit+"s" || word == unit+"ly" || (unit == "day" && word == "daily") {
			return unit
		}
	}
	return ""
}

var

// workWords, in a project's, a table's or a column's name, say its
// assets are a workplace's, not a home's.
workWords = []string{"factory", "plant", "machine", "machinery", "equipment", "fleet", "workshop", "warehouse", "production", "facility", "facilities", "manufacturing", "mill", "depot", "lab", "laboratory", "site", "serial", "line", "station", "office", "school", "hospital", "clinic"}

var

// householdWords are words of a home's things.
householdWords = []string{"boiler", "car", "gutter", "gutters", "smoke", "alarm", "fridge", "freezer", "washing", "washer", "dryer", "dishwasher", "oven", "hob", "cooker", "mower", "lawn", "bike", "bicycle", "roof", "chimney", "heater", "radiator", "furnace", "aircon", "shed", "fence", "garage", "pool", "kettle", "tv", "sofa", "carpet", "window", "bath", "shower", "toilet", "sink", "tap", "drain", "hedge", "tree", "garden", "deck", "patio", "driveway", "vacuum", "hoover", "microwave", "extractor", "thermostat", "loft", "attic", "cellar", "basement", "door", "kitchen", "bathroom", "bedroom", "hot", "tub"}

// householdAssets reports whether a project with assets and recurring
// tasks reads as a home's: not when the project's or a table's
// name says workplace (a factory, a fleet), nor when its assets are named
// and none is a home's thing (Lathe, Conveyor); yes when one is (Boiler).
// A column's words (serial_number, line, station) decide only when the
// assets' names say nothing: a home with a charging_station column
// and a Boiler is a home. Yes when nothing says either.
func householdAssets(words []string, tables []*DatabaseTable) bool {
	work := func(word string) bool {
		return slices.Contains(workWords, sampleSingular(word)) || slices.Contains(workWords, word)
	}
	if slices.ContainsFunc(words, work) {
		return false
	}
	household := func(name string) bool {
		return slices.ContainsFunc(sampleWords(name), func(word string) bool {
			return slices.Contains(householdWords, word) || slices.Contains(householdWords, sampleSingular(word))
		})
	}
	named, columnWork := false, false
	for _, table := range tables {
		if table == nil {
			continue
		}
		for _, column := range table.Columns {
			if column != nil && slices.ContainsFunc(sampleWords(column.Name), work) {
				columnWork = true // weighed after the assets' names: a home's charging_station
			}
		}
		isAssets := slices.ContainsFunc(sampleWords(firstNonEmpty(table.Key(), table.Name)), func(word string) bool {
			return slices.Contains([]string{"asset", "appliance"}, sampleSingular(word))
		})
		if !isAssets {
			continue
		}
		var title *DatabaseColumn
		for _, c := range table.Columns {
			if c != nil && NormalizeDatabaseType(c.Type) == "text" && len(c.ChoiceList()) == 0 && sampleIsTitle(sampleSnake(c.Name)) {
				title = c
				break
			}
		}
		if title == nil {
			continue
		}
		for _, row := range table.SampleRows {
			text, _ := sampleRowValue(row, title.Name).(string)
			text = strings.TrimSpace(text)
			if text == "" || generatedName(text) {
				continue // the generator's names say nothing about the project
			}
			if household(text) {
				return true
			}
			named = true
		}
	}
	return !named && !columnWork
}

// generatedName reports whether text is a name the generator gives a
// table it knows nothing of: a product's or a generic one.
func generatedName(text string) bool {
	base := strings.TrimRight(text, " 0123456789")
	return slices.Contains(sampleProductNames, base) || slices.Contains(sampleGenericNames, base)
}
