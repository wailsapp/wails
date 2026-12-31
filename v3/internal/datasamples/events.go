package datasamples

import (
	"slices"
	"strings"
	"time"
)

var

// sampleEventTableWords name a table of things that happen at a time,
// beyond sampleKindEvent's own.
sampleEventTableWords = []string{"class", "classes", "lesson", "shift", "workshop", "webinar", "seminar", "rehearsal", "screening", "tour"}

var

// sampleEventStartWords name the column an event starts at, best first.
sampleEventStartWords = []string{"start", "starts", "begin", "begins", "date", "when", "on", "at", "time", "scheduled", "held", "day"}

var

// sampleEventDayOffsets are how many days after today each row of a
// twelve-row cycle starts: the third row two days ago, the rest ahead.
// Later cycles move five weeks further ahead.
sampleEventDayOffsets = []int{1, 3, -2, 6, 8, 10, 13, 15, 20, 22, 27, 29}

// sampleEventTable reports whether table holds things that happen at a time.
func sampleEventTable(table *DatabaseTable) bool {
	if sampleTableKind(table) == sampleKindEvent {
		return true
	}
	return slices.ContainsFunc(sampleWords(table.Key()+" "+table.Name), func(word string) bool {
		return slices.Contains(sampleEventTableWords, word) || slices.Contains(sampleEventTableWords, sampleSingular(word))
	})
}

// sampleEventStart is the column table's events start at, or nil when table
// isn't a table of events or has no such column.
func sampleEventStart(table *DatabaseTable, options map[string][]string) *DatabaseColumn {
	if table == nil || !sampleEventTable(table) {
		return nil
	}
	byName := map[string]*DatabaseColumn{}
	for _, c := range table.Columns {
		if c != nil && strings.TrimSpace(c.Name) != "" {
			byName[sampleSnake(c.Name)] = c
		}
	}
	var candidates []*DatabaseColumn
	for _, c := range table.Columns {
		if c == nil || strings.TrimSpace(c.Name) == "" {
			continue
		}
		kind := NormalizeDatabaseType(c.Type)
		if kind != "date" && kind != "datetime" || len(c.ChoiceList()) > 0 || len(options[c.Name]) > 0 {
			continue
		}
		name := sampleSnake(c.Name)
		if sampleStampColumn(c) || sampleNameHas(name, sampleDueWords...) || sampleNameHas(name, sampleImpliedDateWords...) || sampleRangeStart(name, byName) != nil {
			continue
		}
		candidates = append(candidates, c)
	}
	for _, word := range sampleEventStartWords {
		for _, c := range candidates {
			if sampleNameHas(sampleSnake(c.Name), word) {
				return c
			}
		}
	}
	if len(candidates) > 0 {
		return candidates[0]
	}
	return nil
}

// settleSampleEventStart dates row index's start ahead of today, when start
// is an event table's start column.
func settleSampleEventStart(start *DatabaseColumn, row map[string]any, index int) {
	if start == nil {
		return
	}
	offset := sampleEventDayOffsets[index%len(sampleEventDayOffsets)] + 35*(index/len(sampleEventDayOffsets))
	day := sampleToday().AddDate(0, 0, offset)
	if NormalizeDatabaseType(start.Type) == "date" {
		row[start.Name] = day.Format(time.DateOnly)
		return
	}
	minutes := sampleTimesOfDay[index%len(sampleTimesOfDay)]
	at := time.Date(day.Year(), day.Month(), day.Day(), minutes/60, minutes%60, 0, 0, day.Location())
	row[start.Name] = StoredDateTime(at)
}
