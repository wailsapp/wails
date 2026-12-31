package datalogic

import (
	"io/fs"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A where that keeps the rows of a period, the 55 characters of
// days(now.weekStart, due) >= 0 and days(now.weekStart, due) < 7, is typed again for
// every table and list that wants it. DatePresets are those wheres for one date
// field, to choose by name: Today, This week, This month, This quarter, Last 30 days,
// and Overdue, which leaves out the rows that are finished (OpenRows). Expressions read
// now.weekStart, now.monthStart, now.monthEnd, now.quarterStart and now.quarterEnd for
// them; a week starts on a Monday, and a quarter in January, April, July or October.

// DatePreset is a where by its name.
type DatePreset struct{ Label, Where string }

// DatePresets are the wheres that keep a time field's rows by period, by the name a
// view spells the field by. A field that is not a time has none.
func DatePresets(object *dataobject.Object, fieldID string) []DatePreset {
	field, found := object.Field(fieldID)
	if !found || field.Type != "time" {
		return nil
	}
	c := dataobject.ViewName(field.Name)
	presets := []DatePreset{
		{"Today", "days(" + c + ", now.date) = 0"},
		{"This week", "days(now.weekStart, " + c + ") >= 0 and days(now.weekStart, " + c + ") < 7"},
		{"This month", "days(now.monthStart, " + c + ") >= 0 and days(" + c + ", now.monthEnd) >= 0"},
		{"This quarter", "days(now.quarterStart, " + c + ") >= 0 and days(" + c + ", now.quarterEnd) >= 0"},
		{"Last 30 days", "days(" + c + ", now.date) >= 0 and days(" + c + ", now.date) < 30"},
	}
	overdue := "days(" + c + ", now.date) > 0"
	if open := OpenRows(object); open != "" {
		overdue += " and " + open
	}
	return append(presets, DatePreset{"Overdue", overdue})
}

// finishedMarkers are the names of a yes or no field that marks a row finished.
var finishedMarkers = []string{"done", "paid", "returned", "completed", "complete", "closed", "finished", "resolved", "delivered", "cancelled", "canceled", "archived"}

// OpenRows is a where that keeps the rows not yet finished: those whose yes or no
// marker, Done, Paid or Returned, is no, or whose status is not one of its final
// choices, the ones after its stages (viewdoc.Stages), Paid or Won and Lost. It is
// empty for an object with neither.
func OpenRows(object *dataobject.Object) string {
	for _, field := range object.Fields {
		if field.Type == "bool" && slices.Contains(finishedMarkers, strings.ToLower(field.ID)) {
			return "not " + dataobject.ViewName(field.Name)
		}
	}
	for _, field := range object.Fields {
		if len(field.Choices) < 2 {
			continue
		}
		stages := viewdoc.Stages(field.Choices)
		final := field.Choices[len(stages):]
		if len(stages) == len(field.Choices) {
			final = field.Choices[len(field.Choices)-1:] // To do, Doing, Done ends at Done
		}
		if len(stages) == 0 {
			continue
		}
		var clauses []string
		for _, choice := range final {
			clauses = append(clauses, dataobject.ViewName(field.Name)+" != '"+strings.ReplaceAll(choice, "'", "''")+"'")
		}
		return strings.Join(clauses, " and ")
	}
	return ""
}

// AndWhere joins a where to the one a table or list has, so a preset narrows it.
func AndWhere(where, more string) string {
	where = strings.TrimSpace(where)
	if where == "" || where == more {
		return more
	}
	return "(" + where + ") and (" + more + ")"
}

// nowPeriod is what a view's expression reads as now.weekStart and now.weekEnd,
// now.monthStart and now.monthEnd, now.quarterStart and now.quarterEnd, and
// now.yearStart and now.yearEnd: the Monday and Sunday of the week now falls in, and
// the first and last days of its month, its quarter, which starts where a grouped
// table's and a chart's quarters do (viewdoc.PeriodStart), and its year.
func nowPeriod(name string, now time.Time) (string, bool) {
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	switch name {
	case "quarterStart":
		return viewdoc.PeriodStart(day, viewdoc.BucketQuarter).Format(time.DateOnly), true
	case "quarterEnd":
		return viewdoc.PeriodStart(day, viewdoc.BucketQuarter).AddDate(0, 3, -1).Format(time.DateOnly), true
	case "weekStart":
		return day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7)).Format(time.DateOnly), true
	case "weekEnd":
		return day.AddDate(0, 0, 6-((int(day.Weekday())+6)%7)).Format(time.DateOnly), true
	case "yearStart":
		return time.Date(day.Year(), time.January, 1, 0, 0, 0, 0, day.Location()).Format(time.DateOnly), true
	case "yearEnd":
		return time.Date(day.Year(), time.December, 31, 0, 0, 0, 0, day.Location()).Format(time.DateOnly), true
	case "monthStart":
		return day.AddDate(0, 0, 1-day.Day()).Format(time.DateOnly), true
	case "monthEnd":
		return day.AddDate(0, 1, -day.Day()).Format(time.DateOnly), true
	}
	return "", false
}

// PreviewObjects are the objects of a view's data-sources, by the data-source's name,
// for the editor to offer presets of.
func PreviewObjects(files fs.FS, folder string, root *viewdoc.Node) map[string]*dataobject.Object {
	objects := map[string]*dataobject.Object{}
	previewSources(files, folder, root, func(name string, logic *Logic, _ viewdoc.Props) {
		objects[name] = logic.object
	})
	return objects
}

// OverdueHighlight is the highlight rule that marks a table's overdue rows in a date
// field: past and not finished, as the Overdue preset keeps them, in the danger tone
// and named Overdue for a screen reader. It is false for a field that is not a time.
func OverdueHighlight(object *dataobject.Object, fieldID string) (map[string]any, bool) {
	for _, preset := range DatePresets(object, fieldID) {
		if preset.Label == "Overdue" {
			return map[string]any{"where": preset.Where, "tone": viewdoc.ToneDanger, "label": "Overdue"}, true
		}
	}
	return nil, false
}
