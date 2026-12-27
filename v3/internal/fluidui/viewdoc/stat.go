package viewdoc

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// A stat bound to rows shows what they add up to, in place of its value:
//
//	{"type": "stat", "props": {"label": "Stock value", "aggregate": "sum", "column": "value", "format": "currency"},
//	 "bindings": {"rows": {"source": "jobs.rows", "mode": "oneWay"}}}
//
// It keeps the rows filterBy, filterOp and filterValue pass, and those where holds
// for, as a table does, and then works out:
//
//	count     the rows, or with a column the rows where it is filled
//	sum, avg  of a column's numbers, or of an expression of each row's fields
//	min, max  of the same, or the earliest or latest of a column of dates
//
// in a format of table_format.go's, a number unless format says: a sum or a count of
// no rows is 0, and an average, smallest or largest of no values shows a dash.

// The aggregates a stat bound to rows works out.
const (
	AggregateCount = "count"
	AggregateSum   = "sum"
	AggregateAvg   = "avg"
	AggregateMin   = "min"
	AggregateMax   = "max"
)

// Aggregates lists the aggregates in the order the Inspector offers them.
var Aggregates = []string{AggregateCount, AggregateSum, AggregateAvg, AggregateMin, AggregateMax}

// AggregateStreak is how many days in a row, up to today or up to yesterday while
// today has none yet, a column of dates has a row on: a habit tracker's check-ins.
// Only a stat works it out.
const AggregateStreak = "streak"

// StatAggregates are what a stat can work out: the Aggregates, and a streak.
var StatAggregates = append(slices.Clone(Aggregates), AggregateStreak)

// noValue is what a stat shows for an average, smallest or largest of no values.
const noValue = "—"

// StatView is what a stat bound to rows works out from them.
type StatView struct {
	// Aggregate is one of Aggregates, of Column's values or of Expression's.
	Aggregate, Column, Expression string
	// Rows chooses the rows: its filter and where.
	Rows TableView
	// Format shows the value.
	Format CellFormat
	// formatGiven is set when the node gives a format, which a data file's money
	// default does not replace.
	formatGiven bool
}

// ReadStatView reads a stat node's view of its rows, and what is wrong with it.
// StatWaiting is what a stat shows while the rows it adds up follow a record nothing
// has chosen: a dash, with what to choose beneath it.
const StatWaiting = "—"

func ReadStatView(n *Node) (StatView, []Issue) {
	p := Props(NodeProps(n))
	view := StatView{
		Aggregate: strings.ToLower(strings.TrimSpace(p.str("aggregate"))), Column: fieldOf(p.str("column")),
		Expression: strings.TrimSpace(p.str("expression")),
		Rows: TableView{FilterBy: fieldOf(p.str("filterBy")), FilterOp: strings.TrimSpace(p.str("filterOp")),
			FilterValue: p.str("filterValue"), Where: strings.TrimSpace(p.str("where"))},
	}
	var issues []Issue
	report := func(property, format string, args ...any) {
		issues = append(issues, Issue{NodeID: n.ID, Property: property, Message: fmt.Sprintf(format, args...)})
	}
	switch view.Aggregate {
	case "":
		view.Aggregate = AggregateCount
	case "average":
		view.Aggregate = AggregateAvg
	}
	if !slices.Contains(StatAggregates, view.Aggregate) {
		report("aggregate", "aggregate is one of %s, not %q", strings.Join(StatAggregates, ", "), view.Aggregate)
		view.Aggregate = AggregateCount
	}
	if view.Column != "" && view.Expression != "" {
		report("expression", "a stat adds up a column or an expression, not both")
	}
	if view.Aggregate == AggregateStreak && view.Expression != "" {
		report("expression", "a streak counts the days of a column of dates, not an expression")
	}
	if view.Aggregate != AggregateCount && view.Column == "" && view.Expression == "" {
		report("column", "%s needs the column to read, or an expression such as qty * price", view.Aggregate)
	}
	var err error
	if view.Format, err = ParseValueFormat(p, "format"); err != nil {
		report("format", "%s", err)
	}
	view.formatGiven = valueFormatGiven(p)
	return view, issues
}

// ParseValueFormat reads the format of a single value, a stat's or a chart's: its
// format property, a format's name or an object as a column format is, with the
// currency and decimals properties beside it. currency alone chooses the currency
// format. A number is the default.
func ParseValueFormat(p Props, key string) (CellFormat, error) {
	format := CellFormat{Format: FormatNumber, Decimals: -1}
	if raw, set := p[key]; set && !empty(raw) {
		formats, err := ParseCellFormats(map[string]any{"value": raw})
		if err != nil {
			return format, fmt.Errorf("%s", strings.TrimPrefix(err.Error(), "column value: "))
		}
		format = formats["value"]
	}
	if currency := strings.TrimSpace(p.str("currency")); currency != "" {
		if _, set := p[key]; !set || empty(p[key]) {
			format.Format = FormatCurrency
		}
		if format.Format != FormatCurrency {
			return format, fmt.Errorf("currency is the symbol of the currency format")
		}
		format.Currency = currency
	}
	if raw, set := p["decimals"]; set && !empty(raw) {
		decimals, ok := raw.(float64)
		if !ok || decimals != math.Trunc(decimals) || decimals < 0 || decimals > 10 {
			return format, fmt.Errorf("decimals is a whole number from 0 to 10")
		}
		format.Decimals = int(decimals)
	}
	if format.IsDate() {
		return format, fmt.Errorf("a %s is a date's format; a value adds up numbers", format.Format)
	}
	return format, nil
}

// Value is what the stat shows of rows, now, with eval working out its expression
// and where. eval may be nil, when nothing can: then an expression is no value.
func (s StatView) Value(rows RowReader, eval Expressions, now time.Time) string {
	if s.Aggregate == AggregateStreak {
		return strconv.Itoa(s.Streak(rows, eval, now))
	}
	number, ok, date := s.Number(rows, eval)
	switch {
	case !date.IsZero():
		return showDate(date.Format(time.DateOnly), FormatShort, now)
	case !ok:
		return noValue
	}
	return s.Format.Show(strconv.FormatFloat(number, 'f', -1, 64), now)
}

// Number is what the stat works out of rows, before it is shown. ok is false for an
// average, smallest or largest of no values, and date is the earliest or latest of
// a column of dates.
func (s StatView) Number(rows RowReader, eval Expressions) (number float64, ok bool, date time.Time) {
	kept := s.Rows.Rows(rows.Count, rows.Field, "", "", eval)
	if s.Aggregate == AggregateCount && s.Expression == "" {
		count := len(kept)
		if s.Column != "" {
			count = 0
			for _, row := range kept {
				if strings.TrimSpace(text(rows.read(row), s.Column)) != "" {
					count++
				}
			}
		}
		return float64(count), true, time.Time{}
	}
	var values []float64
	var dates []time.Time
	for _, row := range kept {
		value, found := s.rowValue(rows.read(row), eval)
		if !found {
			continue
		}
		if parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64); err == nil && !math.IsNaN(parsed) && !math.IsInf(parsed, 0) {
			values = append(values, parsed)
		} else if when, _, dated := storedTime(value); dated {
			dates = append(dates, when)
		}
	}
	if s.Aggregate == AggregateCount {
		return float64(len(values) + len(dates)), true, time.Time{}
	}
	if len(values) == 0 && len(dates) > 0 && (s.Aggregate == AggregateMin || s.Aggregate == AggregateMax) {
		if s.Aggregate == AggregateMax {
			return 0, true, slices.MaxFunc(dates, func(a, b time.Time) int { return a.Compare(b) })
		}
		return 0, true, slices.MinFunc(dates, func(a, b time.Time) int { return a.Compare(b) })
	}
	total := 0.
	for _, value := range values {
		total += value
	}
	switch {
	case s.Aggregate == AggregateSum:
		return total, true, time.Time{}
	case len(values) == 0:
		return 0, false, time.Time{}
	case s.Aggregate == AggregateAvg:
		return total / float64(len(values)), true, time.Time{}
	case s.Aggregate == AggregateMin:
		return slices.Min(values), true, time.Time{}
	}
	return slices.Max(values), true, time.Time{}
}

// Streak is how many days in a row, counted back from now's day, or from the day
// before while now's day has none yet, the stat's rows have a date on in Column. A
// streak lasts until a whole day goes by without a row.
func (s StatView) Streak(rows RowReader, eval Expressions, now time.Time) int {
	seen := map[string]bool{}
	for _, row := range s.Rows.Rows(rows.Count, rows.Field, "", "", eval) {
		if when, _, ok := storedTime(strings.TrimSpace(text(rows.read(row), s.Column))); ok {
			seen[when.Format(time.DateOnly)] = true // the calendar day it was written on
		}
	}
	day := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.UTC)
	if !seen[day.Format(time.DateOnly)] {
		day = day.AddDate(0, 0, -1)
	}
	count := 0
	for seen[day.Format(time.DateOnly)] {
		count++
		day = day.AddDate(0, 0, -1)
	}
	return count
}

// rowValue is the value of one row the stat adds up: its column's, or its
// expression's. ok is false for a row that has none.
func (s StatView) rowValue(read func(string) (string, bool), eval Expressions) (string, bool) {
	if s.Expression == "" {
		value, ok := read(s.Column)
		return value, ok && strings.TrimSpace(value) != ""
	}
	if eval == nil {
		return "", false
	}
	value, err := eval.Eval(s.Expression, read)
	if err != nil || value == nil {
		return "", false
	}
	switch typed := value.(type) {
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64), true
	case bool:
		return map[bool]string{true: "1", false: "0"}[typed], true
	case time.Time:
		return typed.Format(time.RFC3339), true
	}
	return fmt.Sprint(value), true
}

// storedTime reads a value stored as a date, or a date and a time.
func storedTime(value string) (time.Time, bool, bool) {
	text := strings.TrimSpace(value)
	for _, stored := range storedTimes {
		if when, err := time.Parse(stored.layout, text); err == nil {
			return when, stored.timed, true
		}
	}
	return time.Time{}, false, false
}

// Stat trends: which way an arrow beside the change points.
const (
	TrendUp   = "up"
	TrendDown = "down"
)

// trendUp is the green of a change for the better, which reads on light and dark.
var trendUp = color.NRGBA{R: 0x16, G: 0xa3, B: 0x4a, A: 0xff}

// stat is a caption, with an icon beside it if it has one, a big value and a change,
// with an arrow when its trend says which way. A bound value or change is shown on
// its own part, so a bound change has its line even while it is empty. A stat bound
// to rows shows what they add up to.
func (b *widgetCompiler) stat(n *Node, w *fluidui.Widget, p Props) {
	w.Variant = fluidui.Outline
	w.Flex.Padding = fluidui.AllEdges(20)
	labelParent := w
	if glyph := renderIcon(strings.TrimSpace(p.str("icon"))); glyph.Valid() {
		header := b.part(w, "header", fluidui.FlexKind, "", 22)
		header.Flex.Direction, header.Flex.AlignItems, header.Flex.Gap = fluidui.Row, fluidui.AlignCenter, 8
		labelParent = header
	} else if name := strings.TrimSpace(p.str("icon")); name != "" {
		b.issueOn(n, "icon", fmt.Sprintf("%q is not an icon", name))
	}
	label := b.add(&fluidui.Widget{ID: w.ID + "::label", Parent: labelParent.ID, Kind: fluidui.LabelKind, Text: p.str("label"),
		Flex: &fluidui.FlexStyle{Height: fluidui.Px(22), NoShrink: true}})
	if labelParent != w {
		label.Flex.Grow = 1
		icon := fluidui.NewIcon(renderIcon(strings.TrimSpace(p.str("icon"))), fluidui.IconOptions{Color: fluidui.ColorMutedForeground}).ID(w.ID + "::icon").Widget
		icon.Parent, icon.Flex = labelParent.ID, &fluidui.FlexStyle{Width: fluidui.Px(20), Height: fluidui.Px(20), NoShrink: true}
		b.add(icon)
	}
	shown := p.str("value")
	if rowsSource(n) != "" {
		view, issues := ReadStatView(n)
		view = view.WithDefaults(b.options.boundFormats(n))
		b.issues = append(b.issues, issues...)
		if bindings, _ := n.Bindings(); bindings["value"].Source != "" {
			b.issueOn(n, "value", "a stat bound to rows shows what they add up to: bind its value or its rows, not both")
		}
		if rows, ok := b.boundRowsOf(n, p, RowsFields(n)); ok {
			shown = view.Value(rows, b.options.Expressions, b.now())
			if prompt := b.options.Waiting[rowsSource(n)]; prompt != "" && rows.Count == 0 {
				// Its rows follow a record nothing has chosen: it adds up nothing yet,
				// rather than to nothing, and says what to choose.
				value := b.part(w, "value", fluidui.TextKind, StatWaiting, 44)
				value.Size, value.Weight = 32, 600
				b.part(w, "empty", fluidui.TextKind, prompt, 20)
				return
			}
		}
	}
	value := b.part(w, "value", fluidui.TextKind, shown, 44)
	value.Size = 32
	value.Weight = 600
	bindings, _ := n.Bindings()
	trend := strings.ToLower(strings.TrimSpace(p.str("trend")))
	if trend != TrendUp && trend != TrendDown {
		trend = ""
	}
	if _, bound := bindings["delta"]; !bound && p.str("delta") == "" && trend == "" {
		return
	}
	if trend == "" {
		b.part(w, "delta", fluidui.TextKind, p.str("delta"), 20)
		return
	}
	change := b.part(w, "change", fluidui.FlexKind, "", 20)
	change.Flex.Direction, change.Flex.AlignItems, change.Flex.Gap = fluidui.Row, fluidui.AlignCenter, 4
	glyph, ink, said := lucide.TrendingUp, color.Color(trendUp), "Up"
	if trend == TrendDown {
		glyph, ink, said = lucide.TrendingDown, fluidui.ColorDestructive, "Down"
	}
	arrow := fluidui.NewIcon(glyph, fluidui.IconOptions{Color: ink}).ID(w.ID + "::trend").Widget
	arrow.Parent, arrow.Flex = change.ID, &fluidui.FlexStyle{Width: fluidui.Px(16), Height: fluidui.Px(16), NoShrink: true}
	b.add(arrow)
	text := p.str("delta")
	if text == "" {
		text = said // a trend with no change still says which way it went
	}
	delta := b.add(&fluidui.Widget{ID: w.ID + "::delta", Parent: change.ID, Kind: fluidui.TextKind, Text: text,
		Flex: &fluidui.FlexStyle{Height: fluidui.Px(20), Grow: 1}})
	delta.Accessibility = &fluidui.AccessibilityOptions{Description: said}
}

// statViewProperties are what a stat bound to rows takes beyond the catalogue's own.
func statViewProperties(spec *ComponentSpec) {
	spec.Props = append(spec.Props,
		PropertySpec{Key: "aggregate", Label: "Add up", Type: "select", Group: "Content", Default: "", Options: StatAggregates,
			Help: "With its rows bound to a data-source's rows, what the stat shows of them: how many, or the sum, average, smallest or largest of a column or an expression, or the streak of a column of dates: how many days in a row up to today have a row."},
		PropertySpec{Key: "column", Label: "Column", Type: "string", Group: "Content", Default: "",
			Help: "The field added up. A count with a column counts the rows where it is filled."},
		PropertySpec{Key: "expression", Label: "Expression", Type: "string", Group: "Content", Default: "",
			Help: "Instead of a column, a value worked out from each row's fields and added up, such as qty * price."},
		PropertySpec{Key: "where", Label: "Where", Type: "string", Group: "Content", Default: "",
			Help: "Add up only the rows this holds for, such as status = 'Open'."},
		PropertySpec{Key: "filterBy", Label: "Filter by", Type: "string", Group: "Content", Default: "",
			Help: "Add up only the rows whose field passes the filter, as a table's filter keeps rows."},
		PropertySpec{Key: "filterOp", Label: "Filter", Type: "select", Group: "Content", Default: "equals",
			Options: []string{"equals", "notEquals", "contains", "greater", "less", "atLeast", "atMost", "empty", "filled"}},
		PropertySpec{Key: "filterValue", Label: "Filter value", Type: "string", Group: "Content", Default: ""},
		PropertySpec{Key: "format", Label: "Format", Type: "json", Group: "Appearance", Default: nil,
			Help: `How the value reads: number, currency or percent, or {"format": "currency", "decimals": 0, "prefix": "", "suffix": " left"}. Money is in pounds unless currency says.`},
		PropertySpec{Key: "currency", Label: "Currency", Type: "string", Group: "Appearance", Default: "",
			Help: "The currency's symbol, such as $ or €, which shows the value as money."},
		PropertySpec{Key: "decimals", Label: "Decimals", Type: "number", Group: "Appearance", Default: nil,
			Help: "How many decimals the value shows. Empty is the format's own."},
	)
	if spec.Defaults == nil {
		spec.Defaults = map[string]any{}
	}
	spec.Defaults["filterOp"] = "equals"
}

// StatViewProps are the properties a stat bound to rows takes: an importer carries
// them across once it binds the stat's rows.
var StatViewProps = []string{"aggregate", "column", "expression", "where", "filterBy", "filterOp", "filterValue", "format", "currency", "decimals"}
