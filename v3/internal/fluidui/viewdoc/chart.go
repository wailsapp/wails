package viewdoc

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A chart bound to rows draws what they add up to, in place of its items:
//
//	{"type": "chart", "props": {"x": "status", "series": [{"label": "Value", "aggregate": "sum", "column": "value"}], "format": "currency"},
//	 "bindings": {"rows": {"source": "jobs.rows", "mode": "oneWay"}}}
//
// x is the field that names each bar, point or slice, and the rows with the same x
// are added up into it; a field of dates can be put into buckets by day, week (from
// Monday), month or quarter, with the buckets between them that have no rows drawn
// as nothing. Without x the chart has one bar of every row. Each series is an
// aggregate of a field or of an expression over a bar's rows, as a stat's is, with
// a where of its own; a series written as a name sums that field, and a chart with
// none counts the rows. where keeps the rows the whole chart reads. format shows the
// values on its axis and in its tooltips, and showTable lists them in a table below
// the chart, which is what a screen reader reads of it.

// Chart buckets, which group a field of dates.
const (
	BucketNone    = "none"
	BucketDay     = "day"
	BucketWeek    = "week"
	BucketMonth   = "month"
	BucketQuarter = "quarter"
)

// ChartBuckets lists the buckets in the order the Inspector offers them.
var ChartBuckets = []string{BucketNone, BucketDay, BucketWeek, BucketMonth, BucketQuarter}

// Chart orders, for bars that are not buckets of dates.
const (
	// ChartSortLabel orders the bars by their labels, A to Z, numbers by size.
	ChartSortLabel = "label"
	// ChartSortValue puts the bar with the largest first value first.
	ChartSortValue = "value"
	// ChartSortNone keeps the order in which the rows first name each bar.
	ChartSortNone = "none"
)

// ChartSorts lists the orders.
var ChartSorts = []string{ChartSortLabel, ChartSortValue, ChartSortNone}

const (
	// chartNoneLabel names the rows whose x is empty or, in buckets, not a date.
	chartNoneLabel = "None"
	// chartMaxFilledBuckets is how many buckets the gaps between the first and the
	// last are filled to; a longer span shows only the buckets with rows.
	chartMaxFilledBuckets = 400
	chartMaxSeries        = 16
)

// ChartSeries is one series of a chart bound to rows: Aggregate of Column, or of
// Expression, over each bar's rows that Where holds for.
type ChartSeries struct {
	Label, Aggregate, Column, Expression, Where string
}

// ChartView is what a chart bound to rows draws of them.
type ChartView struct {
	X, Bucket, Where, Sort string
	Limit                  int
	Series                 []ChartSeries
	// Format shows the values, and ShowTable lists them below the chart.
	Format    CellFormat
	ShowTable bool
	// Choices are X's choices when it is a field of choices: bars ordered by label
	// then go in the choices' order, Urgent, High, Normal, Low, and not by letters.
	Choices []string
	// formatGiven is set when the node gives a format, which a data file's money
	// default does not replace.
	formatGiven bool
}

// ChartData is what a chart bound to rows draws: a label for each bar, point or
// slice, and a value for each label in each series.
type ChartData struct {
	Labels []string
	Series []ChartDataSeries
}

// ChartDataSeries is one series' label and its values.
type ChartDataSeries struct {
	Label  string
	Values []float64
}

// ReadChartView reads a chart node's view of its rows, and what is wrong with it.
func ReadChartView(n *Node) (ChartView, []Issue) {
	p := Props(NodeProps(n))
	view := ChartView{X: fieldOf(p.str("x")), Bucket: strings.ToLower(strings.TrimSpace(p.str("bucket"))),
		Where: strings.TrimSpace(p.str("where")), Sort: strings.ToLower(strings.TrimSpace(p.str("sort"))),
		Limit: int(p.num("limit", 0)), ShowTable: p.flag("showTable")}
	var issues []Issue
	report := func(property, format string, args ...any) {
		issues = append(issues, Issue{NodeID: n.ID, Property: property, Message: fmt.Sprintf(format, args...)})
	}
	if view.Bucket == "" {
		view.Bucket = BucketNone
	}
	if !slices.Contains(ChartBuckets, view.Bucket) {
		report("bucket", "bucket is one of %s, not %q", strings.Join(ChartBuckets, ", "), view.Bucket)
		view.Bucket = BucketNone
	}
	if view.Bucket != BucketNone && view.X == "" {
		report("bucket", "bucket groups the dates of x: name the field in x")
	}
	if view.Sort == "" {
		view.Sort = ChartSortLabel
	}
	if !slices.Contains(ChartSorts, view.Sort) {
		report("sort", "sort is one of %s, not %q", strings.Join(ChartSorts, ", "), view.Sort)
		view.Sort = ChartSortLabel
	}
	var err error
	if view.Series, err = ParseChartSeries(p["series"]); err != nil {
		report("series", "%s", err)
	}
	if len(view.Series) == 0 {
		view.Series = []ChartSeries{{Label: "Count", Aggregate: AggregateCount}}
	}
	if len(view.Series) > chartMaxSeries {
		report("series", "a chart draws at most %d series", chartMaxSeries)
		view.Series = view.Series[:chartMaxSeries]
	}
	for _, series := range view.Series {
		if series.Aggregate != AggregateCount && series.Column == "" && series.Expression == "" {
			report("series", "the series %s adds up a column or an expression: name one", series.Label)
		}
	}
	if view.Format, err = ParseValueFormat(p, "format"); err != nil {
		report("format", "%s", err)
	}
	view.formatGiven = valueFormatGiven(p)
	return view, issues
}

// ParseChartSeries reads a bound chart's series: a list of objects with label,
// aggregate, column, expression and where, or of field names, each summed, or that
// list as JSON text. An object's aggregate is a count unless it says.
func ParseChartSeries(value any) ([]ChartSeries, error) {
	const example = `[{"label": "Value", "aggregate": "sum", "column": "value"}]`
	var list []any
	switch typed := value.(type) {
	case nil:
		return nil, nil
	case []any:
		list = typed
	case string:
		if strings.TrimSpace(typed) == "" {
			return nil, nil
		}
		if err := json.Unmarshal([]byte(typed), &list); err != nil {
			return nil, fmt.Errorf("series is a list such as %s", example)
		}
	default:
		return nil, fmt.Errorf("series is a list such as %s", example)
	}
	var series []ChartSeries
	for _, raw := range list {
		switch entry := raw.(type) {
		case string:
			name := strings.TrimSpace(entry)
			if name == "" {
				continue
			}
			series = append(series, ChartSeries{Label: headingOf(name), Aggregate: AggregateSum, Column: fieldOf(name)})
		case map[string]any:
			var s ChartSeries
			for key, field := range entry {
				text, ok := field.(string)
				if !ok {
					return nil, fmt.Errorf("a series' %s is text", key)
				}
				text = strings.TrimSpace(text)
				switch key {
				case "label":
					s.Label = text
				case "aggregate":
					s.Aggregate = strings.ToLower(text)
				case "column":
					s.Column = fieldOf(text)
				case "expression":
					s.Expression = text
				case "where":
					s.Where = text
				default:
					return nil, fmt.Errorf("a series has label, aggregate, column, expression and where, not %s", key)
				}
			}
			switch s.Aggregate {
			case "":
				s.Aggregate = AggregateCount
			case "average":
				s.Aggregate = AggregateAvg
			}
			if !slices.Contains(Aggregates, s.Aggregate) {
				return nil, fmt.Errorf("a series' aggregate is one of %s, not %q", strings.Join(Aggregates, ", "), s.Aggregate)
			}
			if s.Column != "" && s.Expression != "" {
				return nil, fmt.Errorf("a series adds up a column or an expression, not both")
			}
			if s.Label == "" {
				s.Label = seriesLabel(s)
			}
			series = append(series, s)
		default:
			return nil, fmt.Errorf("series is a list such as %s", example)
		}
	}
	return series, nil
}

// seriesLabel names a series that has no label: Total value, or Count.
func seriesLabel(s ChartSeries) string {
	words := map[string]string{AggregateCount: "Count", AggregateSum: "Total", AggregateAvg: "Average", AggregateMin: "Smallest", AggregateMax: "Largest"}
	of := s.Column
	if of == "" {
		of = s.Expression
	}
	if of == "" {
		return words[s.Aggregate]
	}
	return words[s.Aggregate] + " " + strings.ToLower(headingOf(of))
}

// headingOf is a field's name as a heading says it: unitPrice is Unit price.
func headingOf(field string) string {
	var out strings.Builder
	for i, r := range field {
		switch {
		case i == 0:
			out.WriteRune(unicode.ToUpper(r))
		case unicode.IsUpper(r):
			out.WriteRune(' ')
			out.WriteRune(unicode.ToLower(r))
		case r == '_':
			out.WriteRune(' ')
		default:
			out.WriteRune(r)
		}
	}
	return out.String()
}

// chartGroup is the rows of one bar.
type chartGroup struct {
	label string
	rows  []int
	when  time.Time
	dated bool
}

// Data is what the chart draws of rows, with eval working out its expressions and
// where. eval may be nil, when nothing can.
func (c ChartView) Data(rows RowReader, eval Expressions) ChartData {
	kept := TableView{Where: c.Where}.Rows(rows.Count, rows.Field, "", "", eval)
	groups := c.groups(rows, kept)
	data := ChartData{Labels: make([]string, len(groups))}
	for i, group := range groups {
		data.Labels[i] = group.label
	}
	for _, series := range c.Series {
		stat := StatView{Aggregate: series.Aggregate, Column: series.Column, Expression: series.Expression, Rows: TableView{Where: series.Where}}
		values := make([]float64, len(groups))
		for i, group := range groups {
			subset := RowReader{Count: len(group.rows), Field: func(row int, name string) (string, bool) { return rows.Field(group.rows[row], name) }}
			if number, ok, _ := stat.Number(subset, eval); ok && !math.IsNaN(number) && !math.IsInf(number, 0) {
				values[i] = number
			}
		}
		data.Series = append(data.Series, ChartDataSeries{Label: series.Label, Values: values})
	}
	c.order(&data, groups)
	return data
}

// groups gathers the rows kept into a bar each, in the order they first name it.
func (c ChartView) groups(rows RowReader, kept []int) []chartGroup {
	if c.X == "" {
		return []chartGroup{{label: "All rows", rows: kept}}
	}
	byKey := map[string]int{}
	var groups []chartGroup
	add := func(key string, group chartGroup, row int) {
		at, found := byKey[key]
		if !found {
			groups = append(groups, group)
			at = len(groups) - 1
			byKey[key] = at
		}
		if row >= 0 {
			groups[at].rows = append(groups[at].rows, row)
		}
	}
	for _, row := range kept {
		cell := strings.TrimSpace(text(rows.read(row), c.X))
		if c.Bucket != BucketNone {
			when, _, dated := storedTime(cell)
			if !dated {
				add("", chartGroup{label: chartNoneLabel}, row)
				continue
			}
			start := bucketStart(when, c.Bucket)
			add(start.Format(time.DateOnly), chartGroup{label: bucketLabel(start, c.Bucket), when: start, dated: true}, row)
			continue
		}
		if cell == "" {
			add("", chartGroup{label: chartNoneLabel}, row)
			continue
		}
		label := cell
		if checked, isBool := tickValue(cell); isBool {
			label = map[bool]string{true: "Yes", false: "No"}[checked]
		}
		add(strings.ToLower(label), chartGroup{label: label}, row)
	}
	if c.Bucket == BucketNone {
		return groups
	}
	var first, last time.Time
	for _, group := range groups {
		if group.dated && (first.IsZero() || group.when.Before(first)) {
			first = group.when
		}
		if group.dated && group.when.After(last) {
			last = group.when
		}
	}
	if !first.IsZero() && bucketCount(first, last, c.Bucket) <= chartMaxFilledBuckets {
		for when := first; !when.After(last); when = bucketNext(when, c.Bucket) {
			add(when.Format(time.DateOnly), chartGroup{label: bucketLabel(when, c.Bucket), when: when, dated: true}, -1)
		}
	}
	sort.SliceStable(groups, func(i, j int) bool {
		if groups[i].dated != groups[j].dated {
			return groups[i].dated // None last
		}
		return groups[i].when.Before(groups[j].when)
	})
	return groups
}

// ChoicesSource is the name a data-source's choices of a field bind by, from the
// name its rows bind by: tickets.rows and priority give tickets.choices.priority.
func ChoicesSource(rows, field string) string {
	source, found := strings.CutSuffix(rows, ".rows")
	if !found || field == "" {
		return ""
	}
	return source + ".choices." + field
}

// choicePlace is where a label is among choices, and after them all when it is not
// one; with no choices every label is in the same place.
func choicePlace(choices []string, label string) int {
	if at := slices.Index(choices, label); at >= 0 {
		return at
	}
	return len(choices)
}

// order sorts the bars, keeping buckets of dates in date order, and keeps the first
// Limit.
func (c ChartView) order(data *ChartData, groups []chartGroup) {
	if c.Bucket == BucketNone && c.X != "" && c.Sort != ChartSortNone && len(data.Labels) > 1 {
		order := make([]int, len(data.Labels))
		for i := range order {
			order[i] = i
		}
		numeric := !slices.ContainsFunc(data.Labels, func(label string) bool {
			_, err := strconv.ParseFloat(label, 64)
			return err != nil && label != chartNoneLabel
		})
		labels := data.Labels
		sort.SliceStable(order, func(i, j int) bool {
			a, b := labels[order[i]], labels[order[j]]
			if (a == chartNoneLabel) != (b == chartNoneLabel) {
				return b == chartNoneLabel
			}
			if c.Sort == ChartSortValue && len(data.Series) > 0 {
				if va, vb := data.Series[0].Values[order[i]], data.Series[0].Values[order[j]]; va != vb {
					return va > vb
				}
			}
			if pa, pb := choicePlace(c.Choices, a), choicePlace(c.Choices, b); c.Sort == ChartSortLabel && pa != pb {
				return pa < pb
			}
			if numeric {
				na, _ := strconv.ParseFloat(a, 64)
				nb, _ := strconv.ParseFloat(b, 64)
				if na != nb {
					return na < nb
				}
			}
			return strings.ToLower(a) < strings.ToLower(b)
		})
		data.Labels = permute(data.Labels, order)
		for i := range data.Series {
			data.Series[i].Values = permute(data.Series[i].Values, order)
		}
	}
	if c.Limit > 0 && len(data.Labels) > c.Limit {
		data.Labels = data.Labels[:c.Limit]
		for i := range data.Series {
			data.Series[i].Values = data.Series[i].Values[:c.Limit]
		}
	}
}

func permute[T any](values []T, order []int) []T {
	out := make([]T, len(order))
	for i, from := range order {
		out[i] = values[from]
	}
	return out
}

func bucketStart(when time.Time, bucket string) time.Time {
	day := time.Date(when.Year(), when.Month(), when.Day(), 0, 0, 0, 0, time.UTC)
	switch bucket {
	case BucketWeek:
		return day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7)) // from Monday
	case BucketMonth:
		return time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
	case BucketQuarter:
		return time.Date(day.Year(), (day.Month()-1)/3*3+1, 1, 0, 0, 0, 0, time.UTC)
	}
	return day
}

func bucketNext(when time.Time, bucket string) time.Time {
	switch bucket {
	case BucketWeek:
		return when.AddDate(0, 0, 7)
	case BucketMonth:
		return when.AddDate(0, 1, 0)
	case BucketQuarter:
		return when.AddDate(0, 3, 0)
	}
	return when.AddDate(0, 0, 1)
}

func bucketCount(first, last time.Time, bucket string) int {
	months := (last.Year()-first.Year())*12 + int(last.Month()-first.Month())
	switch bucket {
	case BucketWeek:
		return int(last.Sub(first).Hours()/24/7) + 1
	case BucketMonth:
		return months + 1
	case BucketQuarter:
		return months/3 + 1
	}
	return int(last.Sub(first).Hours()/24) + 1
}

// bucketLabel names a bucket as a table's short dates read: 21 Dec for a day or the
// Monday a week starts on, Dec 2026 for a month and Q4 2026 for a quarter.
func bucketLabel(start time.Time, bucket string) string {
	switch bucket {
	case BucketMonth:
		return start.Format("Jan 2006")
	case BucketQuarter:
		return fmt.Sprintf("Q%d %d", (int(start.Month())-1)/3+1, start.Year())
	}
	return start.Format("2 Jan")
}

// chartLimit is how many values a chart of a kind draws.
func chartLimit(kind fluidui.ChartType) int {
	if kind == fluidui.ChartPie || kind == fluidui.ChartDonut {
		return 64
	}
	return 4096
}

func (b *widgetCompiler) chart(n *Node, w *fluidui.Widget, p Props) {
	kind := fluidui.ChartType(p.str("chartType"))
	circular := kind == fluidui.ChartPie || kind == fluidui.ChartDonut
	limit := chartLimit(kind)
	var labels, names []string
	var rows [][]float64
	var view ChartView
	format := CellFormat{Format: FormatNumber, Decimals: -1}
	bound := rowsSource(n) != ""
	if bound {
		var issues []Issue
		view, issues = ReadChartView(n)
		view = view.WithDefaults(b.options.boundFormats(n))
		b.issues = append(b.issues, issues...)
		format = view.Format
		if bindings, _ := n.Bindings(); bindings["items"].Source != "" {
			b.issueOn(n, "items", "a chart bound to rows draws what they add up to: bind its items or its rows, not both")
		}
		if found, ok := b.boundRowsOf(n, p, RowsFields(n)); ok {
			view.Choices = b.options.BoundLists[ChoicesSource(rowsSource(n), view.X)]
			data := view.Data(found, b.options.Expressions)
			labels = data.Labels
			for _, series := range data.Series {
				names = append(names, series.Label)
			}
			rows = make([][]float64, len(labels))
			for i := range labels {
				for _, series := range data.Series {
					rows[i] = append(rows[i], series.Values[i])
				}
			}
		}
	} else {
		var err error
		if format, err = ParseValueFormat(p, "format"); err != nil {
			b.issueOn(n, "format", err.Error())
		}
		labels, rows = chartRows(p.list("items"))
		if bad := slices.IndexFunc(rows, func(row []float64) bool { return row == nil }); bad >= 0 {
			b.issueOn(n, "items", fmt.Sprintf("Line %d of the data has no number; write Label: value", bad+1))
		}
		names = p.list("series")
	}
	if len(labels) > limit {
		b.issueOn(n, map[bool]string{true: "limit", false: "items"}[bound], fmt.Sprintf("A %s chart shows at most %d values", kind, limit))
		labels, rows = labels[:limit], rows[:limit]
	}
	count := 1
	if !circular {
		for _, row := range rows {
			count = max(count, min(len(row), chartMaxSeries))
		}
	}
	chart := &fluidui.ChartOptions{Type: kind, Title: p.str("title"), Description: p.str("description"),
		HideAxes: !p.flag("axes"), HideLegend: !p.flag("legend"), HideTooltip: !p.flag("tooltip"), EmptyText: chartEmptyText(b, n, p)}
	if bound || !empty(p["format"]) || p.str("currency") != "" || !empty(p["decimals"]) {
		show := func(value float64) string { return format.Show(strconv.FormatFloat(value, 'f', -1, 64), time.Time{}) }
		chart.ValueFormat, chart.TooltipFormat = show, show
	}
	if len(labels) > 0 {
		chart.Labels = labels
		for s := range count {
			series := fluidui.ChartSeries{Key: "series" + strconv.Itoa(s), Label: "Value", Values: make([]float64, len(labels))}
			if s < len(names) {
				series.Label = names[s]
			} else if count > 1 {
				series.Label = "Series " + strconv.Itoa(s+1)
			}
			for i, row := range rows {
				if s < len(row) {
					series.Values[i] = row[s]
					if circular {
						series.Values[i] = max(0, row[s])
					}
				}
			}
			chart.Series = append(chart.Series, series)
		}
	}
	if !circular {
		chart.Max = RoundedScale(rows)
	}
	height := fluidui.Px(cssPixels(p.str("height"), 240))
	if !p.flag("showTable") {
		b.adopt(w, fluidui.NewChart(fluidui.ChartProps{Options: *chart}).ID(w.ID))
		w.Flex.Height = height
		return
	}
	// The chart, and below it its values in a table, which is what a screen reader
	// reads of it.
	w.Flex.Direction, w.Flex.Gap, w.Flex.Height = fluidui.Column, 12, fluidui.Length{}
	drawn := fluidui.NewChart(fluidui.ChartProps{Options: *chart}).ID(w.ID + "::chart").Widget
	drawn.Parent = w.ID
	drawn.Flex = &fluidui.FlexStyle{Height: height, NoShrink: true}
	drawn.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityPresentation}
	b.add(drawn)
	b.chartTable(w, p, chart, format)
}

// chartTable lists a chart's values below it: a row for each label, a column for
// each series.
func (b *widgetCompiler) chartTable(w *fluidui.Widget, p Props, chart *fluidui.ChartOptions, format CellFormat) {
	table := b.part(w, "table", fluidui.FlexKind, "", 0)
	table.Flex.Height, table.Flex.Direction = fluidui.Length{}, fluidui.Column
	table.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityTable, Label: ptr(firstOf(p.str("title"), "Chart values"))}
	sizing := make([]ColumnSizingSpec, len(chart.Series)+1)
	for i := 1; i < len(sizing); i++ {
		sizing[i].Number = true
	}
	columns := fluidui.NewColumns(sizing...)
	heading := b.part(table, "row0", fluidui.FlexKind, "", 0)
	tableRowStyle(heading, true)
	heading.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityRow}
	headings := append([]string{firstOf(headingOf(fieldOf(p.str("x"))), "Label")}, seriesLabels(chart)...)
	for col, text := range headings {
		cell := b.part(heading, fmt.Sprintf("cell%d", col), fluidui.TextKind, text, 0)
		tableCellStyle(cell, true)
		cell.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityColumnHeader}
		fluidui.Element{Widget: cell}.Column(columns, col)
	}
	for i, label := range chart.Labels {
		b.part(table, fmt.Sprintf("divider%d", i), fluidui.SeparatorKind, "", 1)
		row := b.part(table, fmt.Sprintf("row%d", i+1), fluidui.FlexKind, "", 0)
		tableRowStyle(row, true)
		row.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityRow}
		cells := []string{label}
		for _, series := range chart.Series {
			cells = append(cells, format.Show(strconv.FormatFloat(series.Values[i], 'f', -1, 64), time.Time{}))
		}
		for col, text := range cells {
			cell := b.part(row, fmt.Sprintf("cell%d", col), fluidui.TextKind, text, 0)
			tableCellStyle(cell, false)
			cell.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityCell}
			fluidui.Element{Widget: cell}.Column(columns, col)
		}
	}
	if len(chart.Labels) == 0 {
		empty := b.part(table, "empty", fluidui.TextKind, firstOf(chart.EmptyText, "No data"), 0)
		empty.Flex.Padding = fluidui.Edges{Left: 12, Right: 12, Top: 12, Bottom: 12}
	}
}

func seriesLabels(chart *fluidui.ChartOptions) []string {
	labels := make([]string, len(chart.Series))
	for i, series := range chart.Series {
		labels[i] = series.Label
	}
	return labels
}

func firstOf(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func ptr[T any](value T) *T { return &value }

// RoundedScale tops the value axis at a number whose four divisions read well, or
// returns nil for data the chart's own scale handles.
func RoundedScale(rows [][]float64) *float64 {
	highest := 0.
	for _, row := range rows {
		for _, value := range row {
			if value < 0 {
				return nil
			}
			highest = max(highest, value)
		}
	}
	if highest == 0 {
		return nil
	}
	magnitude := math.Pow(10, math.Floor(math.Log10(highest/4)))
	for _, step := range []float64{1, 2, 2.5, 5, 10} {
		if top := step * magnitude * 4; top >= highest {
			return &top
		}
	}
	return nil
}

// chartRows reads `Label: 1, 2` lines. A bare number takes its position as its
// label, and a row without a number is nil.
func chartRows(items []string) ([]string, [][]float64) {
	labels, rows := make([]string, 0, len(items)), make([][]float64, 0, len(items))
	for i, item := range items {
		label, values, found := strings.Cut(item, ":")
		if !found {
			label, values = strconv.Itoa(i+1), item
		}
		var row []float64
		for _, part := range strings.Split(values, ",") {
			value, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
			if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
				row = nil
				break
			}
			row = append(row, value)
		}
		if row == nil && !found {
			label = item
		}
		labels, rows = append(labels, strings.TrimSpace(label)), append(rows, row)
	}
	return labels, rows
}

// chartViewProperties are what a chart bound to rows takes beyond the catalogue's own.
func chartViewProperties(spec *ComponentSpec) {
	for i, field := range spec.Props {
		if field.Key == "series" {
			spec.Props[i].Help = `One name per line, shown in tooltips and the legend. With its rows bound to a data-source's rows, what each series adds up: [{"label": "Value", "aggregate": "sum", "column": "value", "where": "status = 'Open'"}], or a field's name to sum it.`
		}
	}
	spec.Props = append(spec.Props,
		PropertySpec{Key: "x", Label: "Bars from", Type: "string", Group: "Content", Default: "",
			Help: "With its rows bound to a data-source's rows, the field that names each bar, point or slice. The rows with the same value are added up into it."},
		PropertySpec{Key: "bucket", Label: "Group dates by", Type: "select", Group: "Content", Default: BucketNone, Options: ChartBuckets,
			Help: "Put the dates of x into a bar a day, week (from Monday), month or quarter."},
		PropertySpec{Key: "where", Label: "Where", Type: "string", Group: "Content", Default: "",
			Help: "Draw only the rows this holds for, such as status != 'Cancelled'."},
		PropertySpec{Key: "sort", Label: "Order bars by", Type: "select", Group: "Content", Default: ChartSortLabel, Options: ChartSorts,
			Help: "Bars that are not dates: by their label, by the first series' value, largest first, or as the rows first name them."},
		PropertySpec{Key: "limit", Label: "Most bars", Type: "number", Group: "Content", Default: 0,
			Help: "Draw only the first bars, after ordering them. 0 draws them all."},
		PropertySpec{Key: "format", Label: "Format", Type: "json", Group: "Appearance", Default: nil,
			Help: `How the values read on the axis, in tooltips and in the table: number, currency or percent, or {"format": "currency", "decimals": 0}.`},
		PropertySpec{Key: "currency", Label: "Currency", Type: "string", Group: "Appearance", Default: "",
			Help: "The currency's symbol, such as $ or €, which shows the values as money."},
		PropertySpec{Key: "decimals", Label: "Decimals", Type: "number", Group: "Appearance", Default: nil},
		PropertySpec{Key: "showTable", Label: "Show as a table too", Type: "bool", Group: "Appearance", Default: false,
			Help: "List the chart's values in a table below it, which is also what a screen reader reads."},
		PropertySpec{Key: "emptyText", Label: "Empty text", Type: "string", Group: "Content", Default: "",
			Help: "What the chart says while it has nothing to draw. Empty says No data."},
	)
	if spec.Defaults == nil {
		spec.Defaults = map[string]any{}
	}
	spec.Defaults["bucket"], spec.Defaults["sort"], spec.Defaults["limit"], spec.Defaults["showTable"] = BucketNone, ChartSortLabel, 0., false
}

// ChartViewProps are the properties a chart bound to rows takes: an importer carries
// them across once it binds the chart's rows.
var ChartViewProps = []string{"x", "series", "bucket", "where", "sort", "limit", "format", "currency", "decimals", "showTable", "emptyText"}

// chartEmptyText is what a chart says while it has nothing to draw: its emptyText, or,
// while its rows follow a record nothing has chosen, what to choose.
func chartEmptyText(b *widgetCompiler, n *Node, p Props) string {
	if prompt := b.options.Waiting[rowsSource(n)]; prompt != "" {
		return prompt
	}
	return p.str("emptyText")
}
