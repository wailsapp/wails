package expr

import (
	"strings"
	"time"
)

// readsTableWhole reports whether n's argument i is read as a table's
// column whole when it names one (table.column): workdays' holidays, its
// fourth argument (NameUse.Table).
func (n *callNode) readsTableWhole(i int) bool {
	return n.fn == "workdays" && i == 3
}

// The week from a column. workdays' working week may be a text
// column, a person's own pattern, read through a reference as any name is:
//
//	workdays(starts_on, ends_on, person.work_pattern, holidays.on)
//
// It reads as a week written out does ("Mon-Thu", "Sun-Thu", "Mon, Wed,
// Fri"). A cell that is empty is Monday to Friday, as a null week is; a cell
// that isn't a week makes the count empty, not an error, since it is data
// the expression can't vouch for (validation names the row, with a fix:
// constructor's workweekCellProblems), where a week written out that isn't
// one is refused when the expression is checked.

// weekFromData reports whether arg, workdays' week, is read from the data
// rather than written out: a cell that isn't a week then counts nothing.
func weekFromData(arg node) bool {
	literal, ok := arg.(*literalNode)
	return !ok || !literal.text
}

// WorkdaysWeekUses are the names e reads as workdays' working week (its
// third argument, when that is a name), each with the totals around it:
// the columns a person's own pattern is read from.
func (e *Expr) WorkdaysWeekUses() []NameUse {
	at := map[int]bool{}
	walk(e.root, func(n node) {
		if call, ok := n.(*callNode); ok && call.fn == "workdays" && len(call.args) > 2 {
			if name, ok := call.args[2].(*nameNode); ok {
				at[name.pos] = true
			}
		}
	})
	var out []NameUse
	for _, use := range e.Uses() {
		if at[use.Pos] && !use.Table {
			out = append(out, use)
		}
	}
	return out
}

// FormatWorkWeek is week written as ParseWorkWeek reads it, Monday first:
// runs of three or more days as ranges ("Mon-Fri"), the rest by name
// ("Mon, Wed, Fri"); a week that wraps the weekend starts where its run
// does ("Sun-Thu").
func FormatWorkWeek(week [7]bool) string {
	names := [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
	all := true
	for _, worked := range week {
		all = all && worked
	}
	if all {
		return "Mon-Sun"
	}
	// Start after a day off, Monday's turn first, so a run is never split.
	start := time.Monday
	for i := 0; i < 7; i++ {
		day := (time.Monday + time.Weekday(i)) % 7
		if !week[(day+6)%7] && week[day] {
			start = day
			break
		}
	}
	var parts []string
	for i := 0; i < 7; {
		day := (start + time.Weekday(i)) % 7
		if !week[day] {
			i++
			continue
		}
		run := 1
		for i+run < 7 && week[(start+time.Weekday(i+run))%7] {
			run++
		}
		last := (day + time.Weekday(run-1)) % 7
		switch run {
		case 1:
			parts = append(parts, names[day])
		case 2:
			parts = append(parts, names[day], names[last])
		default:
			parts = append(parts, names[day]+"-"+names[last])
		}
		i += run
	}
	return strings.Join(parts, ", ")
}

// SuggestWorkWeek is the week text most likely meant, written as
// ParseWorkWeek reads it: seven 1s and 0s, Monday first ("1111000" is
// Mon-Thu), days joined by "to", "/", "&", "+" or "and", or days by their
// first three letters ("Weds"); ok is false when text reads as no week.
func SuggestWorkWeek(text string) (string, bool) {
	trimmed := strings.TrimSpace(text)
	if len(trimmed) == 7 && strings.Trim(trimmed, "01") == "" && strings.Contains(trimmed, "1") {
		var week [7]bool
		for i, c := range trimmed {
			week[(time.Monday+time.Weekday(i))%7] = c == '1'
		}
		return FormatWorkWeek(week), true
	}
	lower := " " + strings.ToLower(trimmed) + " "
	for _, sep := range []string{" to ", " through ", " thru ", "–", "—"} {
		lower = strings.ReplaceAll(lower, sep, "-")
	}
	for _, sep := range []string{"/", "&", "+", " and ", "|"} {
		lower = strings.ReplaceAll(lower, sep, ",")
	}
	for strings.Contains(lower, " -") || strings.Contains(lower, "- ") {
		lower = strings.ReplaceAll(strings.ReplaceAll(lower, " -", "-"), "- ", "-")
	}
	fields := strings.FieldsFunc(lower, func(r rune) bool { return r == ',' || r == ';' || r == ' ' || r == '\t' })
	for i, field := range fields {
		from, to, isRange := strings.Cut(field, "-")
		from, to = firstThree(from), firstThree(to)
		if isRange {
			fields[i] = from + "-" + to
		} else {
			fields[i] = from
		}
	}
	week, err := ParseWorkWeek(strings.Join(fields, ","))
	if err != nil {
		return "", false
	}
	return FormatWorkWeek(week), true
}

// firstThree is name's first three letters, a day's short name.
func firstThree(name string) string {
	name = strings.TrimSpace(name)
	if len(name) > 3 {
		return name[:3]
	}
	return name
}
