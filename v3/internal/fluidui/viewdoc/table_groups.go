package viewdoc

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A table or a list bound to rows can show them in groups, under a heading for each,
// with how many rows it holds and, if the view names a field to total, their total:
//
//	{"groupBy": "due", "groupByPeriod": "week", "groupTotal": "amount"}
//
// A field of dates groups its rows by the day, week (from Monday), month or quarter
// they fall in: Today, This week, January 2027 or Q1 2027. Any other field groups
// them by its value: Open, Done. The groups follow the view's order: each sits where
// its first row does, its rows keep their order within it, and the rows with nothing
// in the field come last, under No date or None. So a view sorted by the field it
// groups by lists its groups in that order. A search, a filter or a where leaves a
// group only the rows it keeps, and a group with none is not shown; rowLimit keeps the
// first rows once they are grouped.
//
// The canvas, Preview, a development run and a shipped application all go through
// Groups and RowGroup.Summary, so they group alike and their headings read alike.

// The periods groupByPeriod names, day when it is empty.
const (
	GroupByDay     = "day"
	GroupByWeek    = "week"
	GroupByMonth   = "month"
	GroupByQuarter = "quarter"
)

// GroupByPeriods lists the periods in the order the Inspector offers them.
var GroupByPeriods = []string{GroupByDay, GroupByWeek, GroupByMonth, GroupByQuarter}

// RowGroup is a run of a grouped view's rows, under one heading.
type RowGroup struct {
	// Label is the heading: Today, Week of 5 Jan, January 2027, Q1 2027, or a value.
	Label string
	// First is the place of the group's first row among the rows shown, from 0, and
	// Count how many rows it holds.
	First, Count int
	// Total is the sum of the view's GroupTotal field over the group's rows, in that
	// field's format, or "" when the view totals nothing.
	Total string
}

// Summary is what follows a group's heading: "· 2 tasks", with the total after it,
// "· 2 tasks · £13.50". one and many are what a row is called, from GroupNouns.
func (g RowGroup) Summary(one, many string) string {
	noun := many
	if g.Count == 1 {
		noun = one
	}
	said := "· " + strconv.Itoa(g.Count)
	if noun != "" {
		said += " " + noun
	}
	if g.Total != "" {
		said += " · " + g.Total
	}
	return said
}

// GroupNouns are what a grouped view's rows are called, from the data-source whose
// rows it binds: tasks.rows counts a task and tasks, and stock.rows a stock and
// stocks. A view bound to no data-source counts rows.
func GroupNouns(rows string) (one, many string) {
	name := strings.TrimSpace(strings.TrimSuffix(rows, ".rows"))
	if name == "" || strings.Contains(name, ".") {
		return "row", "rows"
	}
	name = strings.ToLower(strings.Join(strings.FieldsFunc(spacedName(name), func(r rune) bool { return r == ' ' || r == '_' || r == '-' }), " "))
	if one := singularWord(name); one != name {
		return one, name
	}
	return name, pluralWord(name)
}

// spacedName puts a space before each capital of a name: purchaseOrders is purchase
// Orders.
func spacedName(name string) string {
	var out strings.Builder
	for i, r := range name {
		if i > 0 && r >= 'A' && r <= 'Z' {
			out.WriteByte(' ')
		}
		out.WriteRune(r)
	}
	return out.String()
}

// singularWord is a plural's singular: tasks is task, entries entry and classes
// class. A word that is not a plural is itself.
func singularWord(word string) string {
	switch {
	case strings.HasSuffix(word, "ies") && len(word) > 3:
		return word[:len(word)-3] + "y"
	case strings.HasSuffix(word, "sses"), strings.HasSuffix(word, "xes"), strings.HasSuffix(word, "ches"), strings.HasSuffix(word, "shes"):
		return word[:len(word)-2]
	case strings.HasSuffix(word, "ss"), strings.HasSuffix(word, "us"):
		return word
	case strings.HasSuffix(word, "s") && len(word) > 1:
		return word[:len(word)-1]
	}
	return word
}

// pluralWord is a singular's plural: plan is plans, entry entries and class classes.
func pluralWord(word string) string {
	switch {
	case strings.HasSuffix(word, "y") && len(word) > 1 && !strings.ContainsAny(word[len(word)-2:len(word)-1], "aeiou"):
		return word[:len(word)-1] + "ies"
	case strings.HasSuffix(word, "s"), strings.HasSuffix(word, "x"), strings.HasSuffix(word, "ch"), strings.HasSuffix(word, "sh"):
		return word + "es"
	}
	return word + "s"
}

// readGroups reads a view's groupBy, groupByPeriod and groupTotal, and what is wrong
// with them.
func (t *TableView) readGroups(n *Node, p Props) []Issue {
	t.GroupBy = fieldOf(p.str("groupBy"))
	t.GroupTotal = fieldOf(p.str("groupTotal"))
	period := strings.ToLower(strings.TrimSpace(p.str("groupByPeriod")))
	switch {
	case period == "":
	case slices.Contains(GroupByPeriods, period):
		t.GroupPeriod = period
	default:
		return []Issue{{NodeID: n.ID, Property: "groupByPeriod", Message: fmt.Sprintf("groupByPeriod is day, week, month or quarter, not %q: the rows are grouped by day until it is", period)}}
	}
	if t.GroupBy == "" && (t.GroupPeriod != "" || t.GroupTotal != "") {
		property := "groupByPeriod"
		if t.GroupPeriod == "" {
			property = "groupTotal"
		}
		return []Issue{{NodeID: n.ID, Property: property, Note: true, Message: property + " does nothing until groupBy names the field the rows are grouped by"}}
	}
	return nil
}

// groupKeys is the group each of rows falls in, as text two rows of one group share,
// and whether the groups are periods of dates. A row with nothing in the field is in
// the group "", which comes last.
func (t TableView) groupKeys(rows []int, field func(row int, name string) (string, bool)) (keys []string, dates bool) {
	values := make([]string, len(rows))
	dates = true
	filled := false
	for i, row := range rows {
		value, _ := field(row, t.GroupBy)
		values[i] = strings.TrimSpace(value)
		if values[i] == "" {
			continue
		}
		filled = true
		if _, _, ok := storedTime(values[i]); !ok {
			dates = false
		}
	}
	dates = dates && filled
	keys = make([]string, len(rows))
	for i, value := range values {
		switch {
		case value == "":
		case dates:
			when, _, _ := storedTime(value)
			keys[i] = "d:" + bucketStart(when, t.period()).Format("2006-01-02")
		default:
			keys[i] = "v:" + strings.ToLower(value)
		}
	}
	return keys, dates
}

// period is the period a view groups dates into: day unless it says otherwise.
func (t TableView) period() string {
	if t.GroupPeriod == "" {
		return GroupByDay
	}
	return t.GroupPeriod
}

// regroup moves rows so that each group's sit together: the groups in the order their
// first row comes, each group's rows in their order, and the rows with nothing in the
// field last.
func (t TableView) regroup(rows []int, field func(row int, name string) (string, bool)) []int {
	if t.GroupBy == "" || len(rows) < 2 {
		return rows
	}
	keys, _ := t.groupKeys(rows, field)
	rank := map[string]int{}
	for _, key := range keys {
		if _, seen := rank[key]; !seen && key != "" {
			rank[key] = len(rank)
		}
	}
	rank[""] = len(rank)
	order := make([]int, len(rows))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return rank[keys[a]] - rank[keys[b]] })
	out := make([]int, len(rows))
	for i, from := range order {
		out[i] = rows[from]
	}
	return out
}

// Groups are the groups of the rows a view shows, as Rows gave them, with each one's
// heading, count and total: none when the view does not group. now is when Today
// and This week count from.
func (t TableView) Groups(rows []int, field func(row int, name string) (string, bool), now time.Time) []RowGroup {
	if t.GroupBy == "" {
		return nil
	}
	keys, dates := t.groupKeys(rows, field)
	var groups []RowGroup
	var totals []float64
	for i, row := range rows {
		if n := len(groups); n == 0 || keys[i] != keys[i-1] {
			label := "None"
			value, _ := field(row, t.GroupBy)
			value = strings.TrimSpace(value)
			switch {
			case dates && value != "":
				when, _, _ := storedTime(value)
				label = GroupLabel(bucketStart(when, t.period()), t.period(), now)
			case dates:
				label = "No date"
			case value != "":
				label = value
			}
			groups = append(groups, RowGroup{Label: label, First: i})
			totals = append(totals, 0)
		}
		groups[len(groups)-1].Count++
		if t.GroupTotal != "" {
			value, _ := field(row, t.GroupTotal)
			if number, ok := groupNumber(value); ok {
				totals[len(totals)-1] += number
			}
		}
	}
	if t.GroupTotal != "" {
		for i := range groups {
			groups[i].Total = t.Cell(t.GroupTotal, strconv.FormatFloat(totals[i], 'f', -1, 64), now)
		}
	}
	return groups
}

// groupNumber reads a field's value as a number to total, ignoring a currency sign
// and the commas that group its thousands.
func groupNumber(value string) (float64, bool) {
	value = strings.TrimSpace(strings.NewReplacer(",", "", "£", "", "$", "", "€", "").Replace(value))
	if value == "" {
		return 0, false
	}
	number, err := strconv.ParseFloat(value, 64)
	return number, err == nil
}

// GroupLabel names the period that starts on day, a calendar date, as a group's
// heading does, near now in words: Today, Yesterday, Tomorrow or Mon 5 Jan for a day,
// This week, Last week, Next week or Week of 5 Jan for a week from Monday, January 2027
// for a month and Q1 2027 for a quarter. A day or week of another year names it.
func GroupLabel(day time.Time, period string, now time.Time) string {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	withYear := func(layout string) string {
		if day.Year() != today.Year() {
			layout += " 2006"
		}
		return day.Format(layout)
	}
	switch period {
	case GroupByMonth:
		return day.Format("January 2006")
	case GroupByQuarter:
		return bucketLabel(day, BucketQuarter)
	case GroupByWeek:
		this := bucketStart(today, BucketWeek)
		switch {
		case day.Equal(this):
			return "This week"
		case day.Equal(this.AddDate(0, 0, -7)):
			return "Last week"
		case day.Equal(this.AddDate(0, 0, 7)):
			return "Next week"
		}
		return "Week of " + withYear("2 Jan")
	}
	switch {
	case day.Equal(today):
		return "Today"
	case day.Equal(today.AddDate(0, 0, -1)):
		return "Yesterday"
	case day.Equal(today.AddDate(0, 0, 1)):
		return "Tomorrow"
	}
	return withYear("Mon 2 Jan")
}

// groupStarts indexes groups by the place of their first row.
func groupStarts(groups []RowGroup) map[int]RowGroup {
	starts := make(map[int]RowGroup, len(groups))
	for _, group := range groups {
		starts[group.First] = group
	}
	return starts
}

// TableGroupHeading is the heading of a group of a table's or a list's rows in a
// running view, as the canvas draws it: the group's label, then its count and total.
// rows names the rows the view binds, which say what a row is called. It is a line
// of the table as a TableRow is, under the divider the canvas draws above it, so a
// heading sits where the canvas has it and is as far from the rows as they are apart.
func TableGroupHeading(group RowGroup, rows string) fluidui.Element {
	heading := &fluidui.Widget{ID: "row", Kind: fluidui.FlexKind}
	groupHeadingStyle(heading)
	label, summary := groupHeadingParts("", group, rows)
	return tableLine(fluidui.Element{Widget: heading, Children: []fluidui.Element{{Widget: label}, {Widget: summary}}})
}

// groupHeadingParts are a group heading's label and summary, with IDs under parent.
func groupHeadingParts(parent string, group RowGroup, rows string) (label, summary *fluidui.Widget) {
	prefix := ""
	if parent != "" {
		prefix = parent + "::"
	}
	label = &fluidui.Widget{ID: prefix + "group", Parent: parent, Kind: fluidui.TextKind, Text: group.Label, Weight: 600,
		Flex: &fluidui.FlexStyle{NoShrink: true}}
	one, many := GroupNouns(rows)
	summary = &fluidui.Widget{ID: prefix + "count", Parent: parent, Kind: fluidui.TextKind, Text: group.Summary(one, many), Tone: fluidui.ToneMuted,
		Flex: &fluidui.FlexStyle{Grow: 1}}
	return label, summary
}

// groupHeadingStyle lays a group heading out as a row of the table, so the rows
// around it keep their height, on a muted band.
func groupHeadingStyle(heading *fluidui.Widget) {
	tableRowStyle(heading, false)
	heading.Flex.Gap = 6
	heading.Surface = &fluidui.SurfaceStyle{Fill: fluidui.Paint{Theme: fluidui.ColorMuted}}
	heading.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityHeading}
}

// groupViewProperties are what a table or a list bound to rows takes to group them.
func groupViewProperties(spec *ComponentSpec) {
	spec.Props = append(spec.Props,
		PropertySpec{Key: "groupBy", Label: "Group by", Type: "string", Group: "Content", Default: "",
			Help: "Show the rows under a heading for each value of this field, with how many each holds: a field of dates groups them by day, week, month or quarter (Today, This week, January 2027, Q1 2027). Sort by the same field to list the groups in its order."},
		PropertySpec{Key: "groupByPeriod", Label: "Group into", Type: "select", Group: "Content", Default: "", Options: GroupByPeriods,
			Help: "For a field of dates: day (the default), week from Monday, month or quarter."},
		PropertySpec{Key: "groupTotal", Label: "Group total", Type: "string", Group: "Content", Default: "",
			Help: "A number field to total for each group, shown after its count in the field's format: · 3 invoices · £1,240.00."},
	)
}

// GroupViewProps are the properties that group a view's rows, which an importer
// carries across as it does the rest of a table's or a list's view.
var GroupViewProps = []string{"groupBy", "groupByPeriod", "groupTotal"}

// GroupsOf are the groups of count rows that Rows has already chosen, ordered and
// grouped, as a running view has them, counting Today from now.
func (t TableView) GroupsOf(count int, field func(row int, name string) (string, bool)) []RowGroup {
	rows := make([]int, count)
	for i := range rows {
		rows[i] = i
	}
	return t.Groups(rows, field, time.Now())
}
