package viewgen

import (
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/expr"
)

// Computed value presets: the computed values an object's fields suggest, each one
// choice with a plain label and a name worth keeping, and an expression that can be
// changed afterwards like any typed one. A quantity beside a price suggests their total,
// a due date the days until it and whether it is overdue, a birth date an age, and a
// joining date the days since. Constructor's Data tab lists them under its computed
// values, and wails_data_suggest gives them to agents for an object that exists.

// ComputedPreset is one suggested computed value.
type ComputedPreset struct {
	// Group is the menu group the preset is listed under.
	Group string `json:"group"`
	// Label is the preset's plain name, as a menu shows it.
	Label string `json:"label"`
	// Name is the computed value's Go name, unlike any the object has.
	Name string `json:"name"`
	// Expression is what it is worked out as.
	Expression string `json:"expr"`
}

// presetThisRow is the group of presets over a record's own fields.
const presetThisRow = "This record"

var (
	presetCountWords  = []string{"qty", "quantity", "hours", "units", "count", "minutes", "nights", "seats", "places", "days"}
	presetAmountWords = []string{"price", "unit_price", "rate", "cost", "unit_cost", "fee", "amount"}
	presetDueWords    = []string{"due", "due_on", "due_at", "deadline", "ends_on", "expires_on", "return_by", "due_date", "renews_on", "renewal_on", "review_on", "next_due"}
	presetBornWords   = []string{"born_on", "birth_date", "birthday", "dob", "date_of_birth"}
	presetSinceWords  = []string{"joined_on", "started_on", "created_at", "created_on", "purchased_on", "enrolled_on", "opened_at", "opened_on", "hired_on"}
)

// ComputedPresets are what an object's fields suggest as computed values, leaving out
// any whose expression the object already has.
func ComputedPresets(object *dataobject.Object) []ComputedPreset {
	if object == nil {
		return nil
	}
	var presets []ComputedPreset
	taken := map[string]bool{}
	for _, field := range object.Fields {
		taken[strings.ToLower(field.Name)] = true
	}
	for _, value := range object.Computed {
		taken[strings.ToLower(value.Name)] = true
	}
	add := func(label, name, expression string) {
		if slices.ContainsFunc(object.Computed, func(c dataobject.Computed) bool { return sameExpression(c.Expr, expression) }) {
			return
		}
		if slices.ContainsFunc(presets, func(p ComputedPreset) bool { return p.Expression == expression }) {
			return
		}
		base := dataobject.GoName(name)
		name = presetName(base, taken)
		for FindComputed(object, name) >= 0 { // an ID such as Total, which choosing it would find
			taken[strings.ToLower(name)] = true
			name = presetName(base, taken)
		}
		taken[strings.ToLower(name)] = true
		presets = append(presets, ComputedPreset{Group: presetThisRow, Label: label, Name: name, Expression: expression})
	}
	for _, count := range object.Fields {
		if !count.IsNumber() || !slices.Contains(presetCountWords, strings.ToLower(count.ID)) {
			continue
		}
		for _, amount := range object.Fields {
			if !amount.IsNumber() || !slices.Contains(presetAmountWords, strings.ToLower(amount.ID)) {
				continue
			}
			add("Total ("+dataobject.Words(count.Name)+" × "+strings.ToLower(dataobject.Words(amount.Name))+")", "total",
				"round("+count.ID+" * "+amount.ID+", 2)")
		}
	}
	for _, field := range object.Fields {
		if field.Type != "time" {
			continue
		}
		id := strings.ToLower(field.ID)
		words := strings.ToLower(dataobject.Words(presetStem(field.ID)))
		switch {
		case slices.Contains(presetDueWords, id):
			add("Days until "+words, "days_until_"+presetStem(id), "days(now.date, "+field.ID+")")
			add("Overdue", "overdue", "days(now.date, "+field.ID+") < 0")
		case slices.Contains(presetBornWords, id):
			add("Age", "age", "age("+field.ID+")")
		case slices.Contains(presetSinceWords, id) || strings.HasSuffix(id, "_since"):
			add("Days since "+words, "days_since_"+presetStem(id), "days("+field.ID+", now.date)")
		}
	}
	// A start and an end: the hours between two moments, the days two dates take in
	// all and in working days, as a shift's or a leave request's.
	for _, pair := range presetSpans(object) {
		if timeTypeOf(pair[0]) == "datetime" {
			add("Hours", "hours", "hours("+pair[0]+", "+pair[1]+")")
			continue
		}
		add("Days", "days", "days("+pair[0]+", "+pair[1]+") + 1")
		add("Working days", "working_days", "workdays("+pair[0]+", "+pair[1]+")")
	}
	// A score weighted, so a course's grades add up as their weights say.
	for _, score := range object.Fields {
		if !score.IsNumber() || !slices.Contains([]string{"score", "mark", "grade", "points", "rating"}, strings.ToLower(score.ID)) {
			continue
		}
		for _, weight := range object.Fields {
			if weight.IsNumber() && slices.Contains([]string{"weight", "weighting"}, strings.ToLower(weight.ID)) {
				add("Points (score × weight)", "points", score.ID+" * "+weight.ID)
			}
		}
	}
	// What falls due next: a task done every few days or months is due again that
	// long after it was last done, and today when it never was.
	for _, last := range object.Fields {
		stem, isLast := strings.CutPrefix(strings.ToLower(last.ID), "last_")
		if last.Type != "time" || !isLast || stem == "" {
			continue
		}
		for _, every := range object.Fields {
			id := strings.ToLower(every.ID)
			if !every.IsNumber() || !strings.HasPrefix(id, "every") && id != "interval" && id != "frequency" {
				continue
			}
			next := func(step string) string { return step + "(" + last.ID + ", " + every.ID + ")" }
			switch {
			case strings.Contains(id, "month"):
				add("Next due", "next_due", "if(not "+last.ID+", now.date, "+next("add_months")+")")
			case strings.Contains(id, "day"):
				add("Next due", "next_due", "if(not "+last.ID+", now.date, "+next("add_days")+")")
			default:
				for _, unit := range object.Fields {
					// Days and months alone: any other unit would be worked out as months.
					if len(unit.Choices) == 2 && slices.Contains(unit.Choices, "Days") && slices.Contains(unit.Choices, "Months") {
						add("Next due", "next_due", "if(not "+last.ID+", now.date, if("+unit.ID+" = 'Days', "+next("add_days")+", "+next("add_months")+"))")
					}
				}
			}
		}
	}
	return presets
}

// presetSpans are an object's starts and ends, as pairs of time field IDs: starts_at
// and ends_at, starts_on and ends_on, start_date and end_date.
func presetSpans(object *dataobject.Object) [][2]string {
	var spans [][2]string
	for _, start := range object.Fields {
		if start.Type != "time" {
			continue
		}
		id := strings.ToLower(start.ID)
		for _, pair := range [][2]string{{"starts", "ends"}, {"start", "end"}, {"from", "to"}, {"begins", "ends"}} {
			rest, ok := strings.CutPrefix(id, pair[0])
			if !ok {
				continue
			}
			for _, end := range object.Fields {
				if end.Type == "time" && strings.EqualFold(end.ID, pair[1]+rest) {
					spans = append(spans, [2]string{start.ID, end.ID})
				}
			}
		}
	}
	return spans
}

// timeTypeOf is whether a time field holds a moment or a day, read from its name:
// starts_at is a moment, starts_on a day.
func timeTypeOf(id string) string {
	lower := strings.ToLower(id)
	for _, word := range []string{"_at", "_time", "datetime", "timestamp"} {
		if strings.HasSuffix(lower, word) {
			return "datetime"
		}
	}
	return "date"
}

// presetStem is a date field's name without the ending that says it is a date.
func presetStem(id string) string {
	for _, suffix := range []string{"_on", "_at", "_date"} {
		if stem, cut := strings.CutSuffix(id, suffix); cut && stem != "" {
			return stem
		}
	}
	return id
}

// presetName is a Go name, or the name with a number after it when the object has
// one.
func presetName(name string, taken map[string]bool) string {
	if !taken[strings.ToLower(name)] {
		return name
	}
	for n := 2; ; n++ {
		if candidate := name + strconv.Itoa(n); !taken[strings.ToLower(candidate)] {
			return candidate
		}
	}
}

// sameExpression compares two expressions as written, ignoring spaces and the case of
// names, but not the text in quotes: status = 'In progress' is not status =
// 'Inprogress'. Text that does not read as an expression is compared without spaces.
func sameExpression(a, b string) bool {
	left, right := expr.Tokens(a), expr.Tokens(b)
	if left == nil || right == nil {
		strip := func(s string) string { return strings.Join(strings.Fields(s), "") }
		return strings.EqualFold(strip(a), strip(b))
	}
	return slices.EqualFunc(left, right, func(x, y expr.Token) bool {
		if strings.HasPrefix(x.Text, "'") || strings.HasPrefix(x.Text, `"`) {
			return x.Text == y.Text
		}
		return strings.EqualFold(x.Text, y.Text)
	})
}
