package datasamples

import (
	"math"
	"slices"
	"strings"
	"time"
)

const

// overdueDays is how many days past due the oldest sample loan is
// when it is moved back to be overdue (settleSampleEndDates).
overdueDays = 3

var

// backDays is how many days after it went out each sample loan came
// back, by row, before today and its due date cap it.
backDays = []int{1, 2, 1, 3, 2}

// settleSampleEndDates gives a table's end dates the story above: loans
// out two weeks and mostly back, a done row's completion just before its due
// date.
func settleSampleEndDates(sense *sampleSense, table *DatabaseTable, rows []map[string]any, start int, options map[string][]string) {
	end := endColumn(table)
	if end == nil || sense == nil {
		return
	}
	from := sense.issued
	if from == nil {
		for _, c := range table.Columns {
			if c == nil || c == end || completionDateName(c.Name) || slices.Contains(sense.due, c) {
				continue
			}
			if kind := NormalizeDatabaseType(c.Type); kind != "date" && kind != "datetime" {
				continue
			}
			if strings.EqualFold(strings.TrimSpace(c.Default), ColumnDefaultNow) || strings.TrimSpace(c.OnUpdate) != "" {
				continue
			}
			from = c
			break
		}
	}
	if from == nil {
		return
	}
	today := sampleToday()
	write := func(row map[string]any, column *DatabaseColumn, day time.Time, index int) {
		if NormalizeDatabaseType(column.Type) == "datetime" {
			row[column.Name] = StoredDateTime(sampleTimeOn(day, ruleNow(), index))
		} else {
			row[column.Name] = day.Format(time.DateOnly)
		}
	}
	clamp := func(day, begin time.Time) time.Time {
		if day.After(today) {
			day = today
		}
		if day.Before(begin) {
			day = begin
		}
		return day
	}
	if sense.status != nil {
		if !slices.Contains(sense.implied, end) {
			return
		}
		for position, row := range rows {
			if _, done := row[end.Name]; !done {
				continue // an open row's completion stays empty (sampleSense.settle)
			}
			text, _ := row[from.Name].(string)
			begin, ok := sampleParseDate(text)
			if !ok {
				continue
			}
			begin = linkedDay(begin)
			day := begin.AddDate(0, 0, 3)
			if len(sense.due) > 0 {
				text, _ := row[sense.due[0].Name].(string)
				if due, ok := sampleParseDate(text); ok && linkedDay(due).After(begin) {
					day = linkedDay(due).AddDate(0, 0, -2)
				}
			}
			write(row, end, clamp(day, begin), start+position)
		}
		return
	}
	noDue := len(sense.due) == 0
	if noDue && !returnEnd(end) {
		return // a plan's done_on isn't a loan's return
	}
	overdue := false
	for position, row := range rows {
		index := start + position
		text, _ := row[from.Name].(string)
		begin, ok := sampleParseDate(text)
		if !ok {
			continue
		}
		begin = linkedDay(begin)
		if begin.After(today) {
			continue // planned ahead: not out yet
		}
		dueFrom := func(c *DatabaseColumn, begin time.Time) time.Time {
			if f, ok := parseFollowDefault(c.Default); ok && strings.EqualFold(f.Source, from.Name) {
				return begin.AddDate(0, f.Months, f.Days) // its own default's gap
			}
			return begin.AddDate(0, 0, loanGapDays) // the gap Due after starts with (a week before)
		}
		if start == 0 && !noDue && !overdue && position == len(rows)-1 && len(rows) > 2 {
			// The oldest loan, when none before it is past due, went out
			// long enough ago to be overdue: with two weeks to bring a
			// thing back, five rows over the last week would have none
			//.
			if gap := dueFrom(sense.due[0], begin).Sub(begin); !begin.Add(gap).Before(today) {
				begin = linkedDay(today.Add(-gap)).AddDate(0, 0, -overdueDays)
				write(row, from, begin, index)
			}
		}
		var due time.Time
		for _, c := range sense.due {
			due = dueFrom(c, begin)
			if NormalizeDatabaseType(c.Type) == "datetime" {
				row[c.Name] = sampleStoredDateTime(due.Add(17 * time.Hour))
			} else {
				row[c.Name] = due.Format(time.DateOnly)
			}
		}
		if noDue {
			due = virtualDue(begin) // no due column: the following default's gap, as if it had one
		}
		open := false
		if start == 0 {
			switch {
			case index == 0:
				open = true // the newest is still out
			case noDue:
				open = openWithoutDue(index, begin, due, today) // and the next, if recent
			case !overdue && !due.IsZero() && due.Before(today):
				open, overdue = true, true // the oldest still out is overdue
			}
		}
		if open {
			delete(row, end.Name)
			continue
		}
		day := begin.AddDate(0, 0, backDays[index%len(backDays)])
		if !due.IsZero() && day.After(due) {
			day = due
		}
		write(row, end, clamp(day, begin), index)
	}
	distinctOpen(table, end, rows, options)
}

// linkedDay is at's day, at midnight.
func linkedDay(at time.Time) time.Time {
	return time.Date(at.Year(), at.Month(), at.Day(), 0, 0, 0, 0, at.Location())
}

// distinctOpen moves an open row (end empty) off a thing another open
// row already names, so no item is out twice: a reference to a person (a
// borrower) may be.
func distinctOpen(table *DatabaseTable, end *DatabaseColumn, rows []map[string]any, options map[string][]string) {
	for _, column := range table.Columns {
		if column == nil || !column.IsReference() || len(options[column.Name]) == 0 {
			continue
		}
		if sampleTableKind(&DatabaseTable{ID: column.References}) == sampleKindPerson || samplePersonColumn(sampleSnake(column.Name)) {
			continue
		}
		taken := map[float64]bool{}
		for _, row := range rows {
			if _, back := row[end.Name]; back {
				continue
			}
			value, ok := sampleNumber(row[column.Name])
			if !ok {
				continue
			}
			if taken[value] {
				for _, id := range options[column.Name] {
					if other, ok := sampleNumber(ParseSampleInput(column, id)); ok && !taken[other] {
						value = other
						row[column.Name] = other
						break
					}
				}
			}
			taken[value] = true
		}
	}
}

// rateValue is row index's value for a rate: money for an hourly, a
// day's or a night's rate, a percentage for a tax, interest or discount
// rate; ok is false for another column, or a rate this doesn't know.
func rateValue(name string, integer bool, index int) (float64, bool) {
	if !sampleNameHas(name, "rate", "rates") || sampleNameHas(name, "rating", "ratings") {
		return 0, false
	}
	pick := func(values []float64) (float64, bool) {
		value := values[index%len(values)]
		if integer {
			value = math.Round(value)
		}
		return value, true
	}
	switch {
	case sampleNameHas(name, "tax", "vat", "gst", "interest", "discount", "commission", "growth", "conversion", "churn", "tip", "markup", "margin"):
		return pick([]float64{20, 5, 12.5, 8, 15})
	case sampleNameHas(name, "heart", "pulse"):
		return pick([]float64{72, 64, 88, 76, 69})
	case sampleNameHas(name, "exchange", "fx"):
		return pick([]float64{1.08, 0.86, 1.27, 0.92, 1.12})
	case sampleNameHas(name, "day", "daily"):
		return pick([]float64{450, 600, 350, 750, 500})
	case sampleNameHas(name, "night", "nightly", "room"):
		return pick([]float64{120, 95, 180, 140, 210})
	case name == "rate" || name == "rates" || sampleNameHas(name, "hourly", "hour", "billing", "bill", "charge"):
		// The rates walkthrough 12 typed over the 1.5 to 7.5 it was given.
		return pick([]float64{90, 120, 75, 60, 110, 95, 85, 100, 65, 80})
	}
	return 0, false
}

// termsValue is row index's value for a column of payment terms in
// days: mostly its default (net 30 without one), then 14 and 60; ok is
// false for another column.
func termsValue(column *DatabaseColumn, name string, index int) (float64, bool) {
	if !sampleNameHas(name, "terms", "net_days", "terms_days") && !(sampleNameHas(name, "payment") && sampleNameHas(name, "days")) {
		return 0, false
	}
	usual := 30.0
	if n, ok := sampleNumber(ParseSampleInput(column, column.Default)); ok && n > 0 {
		usual = n
	}
	return []float64{usual, 14, usual, 60, usual}[index%5], true
}

var

// kindNames are names for an item of each kind, by the kind's word.
kindNames = map[string][]string{
	"camera":     {"Canon EOS R50", "Sony A7 IV", "GoPro Hero 12"},
	"laptop":     {"MacBook Air", "ThinkPad X1", "Dell XPS 13"},
	"projector":  {"Epson EF-12", "BenQ TH575", "Optoma HD146X"},
	"tripod":     {"Manfrotto tripod", "Joby GorillaPod", "Peak Design tripod"},
	"tool":       {"Cordless drill", "Circular saw", "Socket set"},
	"tools":      {"Cordless drill", "Circular saw", "Socket set"},
	"microphone": {"Rode NT-USB", "Shure SM58", "Blue Yeti"},
	"audio":      {"Bluetooth speaker", "Shure SM58", "Audio mixer"},
	"speaker":    {"Bluetooth speaker", "PA speaker", "Bookshelf speakers"},
	"lighting":   {"LED panel", "Ring light", "Softbox kit"},
	"light":      {"LED panel", "Ring light", "Softbox kit"},
	"tablet":     {"iPad Air", "Galaxy Tab S9", "Fire HD 10"},
	"phone":      {"iPhone 15", "Pixel 8", "Galaxy S24"},
	"monitor":    {"27-inch monitor", "Portable monitor", "4K monitor"},
	"cable":      {"HDMI cable", "USB-C cable", "Extension lead"},
	"cables":     {"HDMI cable", "USB-C cable", "Extension lead"},
	"accessory":  {"Wireless mouse", "USB-C hub", "Laptop stand"},
	"book":       {"The Pragmatic Programmer", "Clean Code", "Design Patterns"},
	"game":       {"Catan", "Ticket to Ride", "Carcassonne"},
	"camping":    {"Two-person tent", "Sleeping bag", "Camping stove"},
	"outdoor":    {"Two-person tent", "Sleeping bag", "Camping stove"},
	"sports":     {"Tennis racket", "Football", "Yoga mat"},
	"garden":     {"Lawn mower", "Hedge trimmer", "Leaf blower"},
	"kitchen":    {"Stand mixer", "Slow cooker", "Food processor"},
	"furniture":  {"Folding table", "Stacking chairs", "Gazebo"},
	"vehicle":    {"Cargo bike", "Van", "Trailer"},
	"drone":      {"DJI Mini 4", "DJI Air 3", "DJI Avata"},
	"ladder":     {"Step ladder", "Extension ladder", "Platform ladder"},
}

// settleSampleKindNames names each row of a table of things for its kind:
// a table with a name column and a kind, type or category column whose
// choices this knows. A kind it doesn't know keeps the name it had.
func settleSampleKindNames(table *DatabaseTable, rows []map[string]any) {
	var name, kind *DatabaseColumn
	for _, c := range table.Columns {
		if c == nil || NormalizeDatabaseType(c.Type) != "text" {
			continue
		}
		snake := sampleSnake(c.Name)
		switch {
		case kind == nil && len(c.ChoiceList()) > 0 && sampleNameHas(snake, "kind", "type", "category", "group"):
			kind = c
		case name == nil && len(c.ChoiceList()) == 0 && sampleNameHas(snake, "name", "title", "item", "model"):
			name = c
		}
	}
	if name == nil || kind == nil || name.Unique && name.MaxLength != nil {
		return
	}
	if k := sampleTableKind(table); k == sampleKindPerson {
		return
	}
	seen := map[string]int{}
	for _, row := range rows {
		value, _ := row[kind.Name].(string)
		word := strings.ToLower(strings.TrimSpace(value))
		names, ok := kindNames[word]
		if !ok {
			names, ok = kindNames[sampleSingular(word)]
		}
		if !ok {
			continue
		}
		text := names[seen[word]%len(names)]
		if n := seen[word] / len(names); n > 0 {
			text += " " + string(rune('1'+n))
		}
		seen[word]++
		row[name.Name] = fitSampleValue(name, text)
	}
}

var

// unknownBillAmounts are what a bill the generator has no amount for
// costs each time, by row: a monthly bill's.
unknownBillAmounts = []float64{45, 60, 29.99, 75, 50}

// unknownBills gives a budget's bills whose names billIntervals
// doesn't know a monthly interval and a monthly bill's amount: they kept
// the generic every of 1 to 5 days, weeks or months, and 9.50 to 199.
func unknownBills(table *DatabaseTable, rows []map[string]any, isTitle func(string) bool) map[string]sampleInterval {
	var title, amount *DatabaseColumn
	for _, c := range table.Columns {
		if c == nil {
			continue
		}
		name := sampleSnake(c.Name)
		switch kind := NormalizeDatabaseType(c.Type); {
		case title == nil && kind == "text" && len(c.ChoiceList()) == 0 && isTitle(name):
			title = c
		case amount == nil && (kind == "integer" || kind == "real") && readsAsMoney(c.Name, true):
			amount = c
		}
	}
	intervals := map[string]sampleInterval{}
	for name, interval := range billIntervals {
		intervals[name] = interval
	}
	if title == nil {
		return intervals
	}
	for position, row := range rows {
		text, _ := row[title.Name].(string)
		name := strings.TrimRight(text, " 0123456789")
		if name == "" {
			continue
		}
		if _, known := billIntervals[name]; known {
			continue
		}
		intervals[name] = sampleInterval{every: 1}
		if amount != nil {
			cost := unknownBillAmounts[position%len(unknownBillAmounts)]
			if NormalizeDatabaseType(amount.Type) == "integer" {
				cost = math.Round(cost)
			}
			row[amount.Name] = fitSampleValue(amount, cost)
		}
	}
	return intervals
}
