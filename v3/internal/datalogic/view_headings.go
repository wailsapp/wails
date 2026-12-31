package datalogic

import (
	"slices"
	"strings"
	"unicode"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// Two tables of the same rows, one kept to this week and one to the pending ones, look
// alike until each is headed by what it shows. ViewHeading says what a view of an
// object's rows keeps, in the words a heading above it reads:
//
//	every row                                   Leave requests
//	status = 'Pending'                          Pending leave requests
//	the This week preset of Starts on           This week's shifts
//	the This week preset of Due on              Tasks due this week
//	the Overdue preset of Due on                Overdue tasks
//	the Last 30 days preset of Spent on         Spends in the last 30 days
//	not done, the object's open rows            Open chores
//	status != 'Cancelled'                       Appointments not cancelled
//	a table's chosen row, by filterValueFrom    Tasks for the chosen project
//
// Parts joined by and read together: "This month's approved leave requests". The date
// parts are the clauses DatePresets writes, matched whole, so a preset chosen in the
// editor always reads as its name. A where the words cannot say, an or, a comparison
// of two fields or a number typed by hand, gives no heading, and the view is left as it
// is headed.

// HeadingView is what a view of rows keeps, as its heading reads it.
type HeadingView struct {
	// Where is the view's where.
	Where string
	// Follows says the view keeps the rows a control chooses, its filterValueFrom, and
	// Chosen is how that reads: ChosenWords gives it. A view that follows a control
	// whose choice cannot be said gives no heading.
	Follows bool
	Chosen  string
}

// ViewHeading is the heading a view of object's rows reads as, or "" when what it keeps
// cannot be said.
func ViewHeading(object *dataobject.Object, view HeadingView) string {
	if object == nil || object.Name == "" {
		return ""
	}
	var words headingWords
	if where := strings.TrimSpace(view.Where); where != "" && !words.read(object, where) {
		return ""
	}
	if view.Follows {
		if view.Chosen == "" {
			return ""
		}
		words.suffixes = append(words.suffixes, view.Chosen)
	}
	return words.heading(nounOf(object.Name))
}

// ChosenWords are a heading's words for the rows a control chooses: the record a table
// or list of chosen shows, "for the chosen project"; or, for a select or an input, what
// its label names, "for the chosen person", or else the field it filters, by, "with the
// chosen status" for a field of choices and "for the chosen assignee" for another. ""
// when nothing names the choice.
func ChosenWords(chosen *dataobject.Object, label string, by *dataobject.Field) string {
	if chosen != nil && chosen.Name != "" {
		return "for the chosen " + singularOf(chosen.Name)
	}
	if noun := labelNoun(label); noun != "" {
		return "for the chosen " + noun
	}
	if by == nil {
		return ""
	}
	if len(by.Choices) > 0 {
		return "with the chosen " + strings.ToLower(by.Title())
	}
	return "for the chosen " + strings.ToLower(by.Title())
}

// labelNoun is the noun a control's label names, "Choose a person:" a person, or ""
// for a label that asks a question or says what it shows: "Who is this for?", "Show
// tasks for".
func labelNoun(label string) string {
	text := strings.ToLower(strings.TrimSpace(strings.TrimRight(strings.TrimSpace(label), ":")))
	if text == "" || strings.ContainsAny(text, "?!") {
		return ""
	}
	for _, lead := range []string{"choose an ", "choose a ", "choose the ", "choose ", "pick an ", "pick a ", "pick your ", "pick the ", "pick ", "select an ", "select a ", "select the ", "select ", "your "} {
		if rest, found := strings.CutPrefix(text, lead); found {
			text = rest
			break
		}
	}
	words := strings.Fields(text)
	if len(words) == 0 || len(words) > 2 {
		return ""
	}
	for _, word := range words {
		if slices.Contains([]string{"show", "shows", "for", "this", "these", "filter", "by", "all"}, word) {
			return ""
		}
	}
	return strings.Join(words, " ")
}

// headingWords are a heading's parts around its noun: "This week's" pending leave
// requests "for the chosen project".
type headingWords struct {
	possessive string
	adjectives []string
	suffixes   []string
	// nots are the choices a field of choices is kept from, said together after the
	// noun: not no-show or cancelled. notField is that field.
	nots     []string
	notField string
	// dated says a part keeps the rows of a period: Today's, due this week.
	dated bool
	// chose is the field a part keeps to one choice.
	chose []string
}

// heading joins the words around noun, which starts it when nothing comes before it.
func (w headingWords) heading(noun string) string {
	parts := []string{}
	if w.possessive != "" {
		parts = append(parts, w.possessive)
	}
	parts = append(parts, w.adjectives...)
	parts = append(parts, noun)
	nots := w.nots
	// A view of a period, or of one choice of the field, already leaves out what never
	// takes place, so the heading need not say so: Today's appointments, not Today's
	// appointments not cancelled; Booked appointments, not Booked appointments not
	// cancelled.
	if len(nots) > 0 && (slices.Contains(w.chose, w.notField) || w.dated && every(nots, noPlace)) {
		nots = nil
	}
	if len(nots) > 0 {
		parts = append(parts, "not "+strings.Join(nots, " or "))
	}
	parts = append(parts, w.suffixes...)
	text := []rune(strings.Join(parts, " "))
	text[0] = unicode.ToUpper(text[0])
	return string(text)
}

// noPlace says a choice is an outcome in which what a record books never takes place,
// which a view of a day leaves out without saying so.
func noPlace(choice string) bool {
	return slices.Contains([]string{"cancelled", "canceled", "no-show", "no show", "did not attend"}, choice)
}

func every(values []string, holds func(string) bool) bool {
	for _, value := range values {
		if !holds(value) {
			return false
		}
	}
	return true
}

// read adds the words for where's parts; false when a part cannot be said.
func (w *headingWords) read(object *dataobject.Object, where string) bool {
	atoms := whereAtoms(where)
	if len(atoms) == 0 {
		return false
	}
	clauses := knownClauses(object)
	for i := 0; i < len(atoms); {
		// A preset is several parts joined by and, This week's two or Overdue's past
		// and open: the longest run of parts that is one is read whole.
		took := 0
		for end := len(atoms); end > i && took == 0; end-- {
			joined := clauseKey(strings.Join(atoms[i:end], " and "))
			if clause, found := clauses[joined]; found {
				if !w.add(clause) {
					return false
				}
				took = end - i
			}
		}
		if took == 0 {
			clause, ok := atomWords(object, atoms[i])
			if !ok || !w.add(clause) {
				return false
			}
			took = 1
		}
		i += took
	}
	return true
}

// clauseWords are one part's words.
type clauseWords struct {
	possessive, adjective, suffix string
	dated                         bool
	// not is a choice the part keeps a field from, of field; chose is the field a part
	// keeps to one choice.
	not, notField, chose string
}

// add takes a part's words; false when they clash with what the heading has, two
// periods' possessives or nots of two fields.
func (w *headingWords) add(c clauseWords) bool {
	if c.dated && w.dated {
		return false // two periods: Tasks due today due this week says nothing clear
	}
	if c.possessive != "" {
		if w.possessive != "" {
			return false
		}
		w.possessive = c.possessive
	}
	if c.adjective != "" && !slices.Contains(w.adjectives, c.adjective) {
		w.adjectives = append(w.adjectives, c.adjective)
	}
	if c.suffix != "" && !slices.Contains(w.suffixes, c.suffix) {
		w.suffixes = append(w.suffixes, c.suffix)
	}
	if c.not != "" {
		if w.notField != "" && w.notField != c.notField {
			return false
		}
		w.notField = c.notField
		if !slices.Contains(w.nots, c.not) {
			w.nots = append(w.nots, c.not)
		}
	}
	if c.chose != "" {
		w.chose = append(w.chose, c.chose)
	}
	w.dated = w.dated || c.dated
	return true
}

// knownClauses are the wheres the editor writes whole for object, by clauseKey: each
// time field's date presets, and the open rows.
func knownClauses(object *dataobject.Object) map[string]clauseWords {
	clauses := map[string]clauseWords{}
	for _, field := range object.Fields {
		for _, preset := range DatePresets(object, field.ID) {
			clauses[clauseKey(preset.Where)] = presetWords(field, preset.Label)
		}
	}
	if open := OpenRows(object); open != "" {
		clauses[clauseKey(open)] = clauseWords{adjective: "open"}
	}
	return clauses
}

// presetWords are how a date preset of field reads: a possessive for most, after the
// noun for a due or an expiry date (Tasks due this week, Memberships expiring this
// week), and an adjective for Overdue: Overdue tasks, Expired memberships.
func presetWords(field dataobject.Field, label string) clauseWords {
	name := strings.ToLower(field.ID + " " + field.Name)
	due := strings.Contains(name, "due")
	expires := strings.Contains(name, "expir")
	period := strings.ToLower(label)
	switch {
	case label == "Overdue" && expires:
		return clauseWords{adjective: "expired", dated: true}
	case label == "Overdue":
		return clauseWords{adjective: "overdue", dated: true}
	case label == "Last 30 days":
		return clauseWords{suffix: "in the last 30 days", dated: true}
	case expires:
		return clauseWords{suffix: "expiring " + period, dated: true}
	case due:
		return clauseWords{suffix: "due " + period, dated: true}
	}
	return clauseWords{possessive: label + "'s", dated: true}
}

// atomWords are the words of one part that is no preset: a field kept to one of its
// choices or from one, or a yes or no field.
func atomWords(object *dataobject.Object, atom string) (clauseWords, bool) {
	field := func(name string) *dataobject.Field {
		name = strings.TrimPrefix(strings.TrimSpace(name), "row.")
		for i, f := range object.Fields {
			if strings.EqualFold(f.ID, name) || strings.EqualFold(dataobject.ViewName(f.Name), name) {
				return &object.Fields[i]
			}
		}
		return nil
	}
	for _, op := range []string{"!=", "="} {
		name, value, found := strings.Cut(atom, " "+op+" ")
		if !found {
			continue
		}
		f := field(name)
		if f == nil {
			return clauseWords{}, false
		}
		if f.Type == "bool" {
			switch strings.ToLower(strings.TrimSpace(value)) {
			case "true":
				return flagWords(*f, op == "="), true
			case "false":
				return flagWords(*f, op == "!="), true
			}
			return clauseWords{}, false
		}
		choice, quoted := unquote(value)
		if !quoted {
			return clauseWords{}, false
		}
		for _, given := range f.Choices {
			if !strings.EqualFold(given, choice) {
				continue
			}
			if op == "=" {
				return clauseWords{adjective: strings.ToLower(given), chose: f.ID}, true
			}
			return clauseWords{not: strings.ToLower(given), notField: f.ID}, true
		}
		return clauseWords{}, false
	}
	name, negated := strings.CutPrefix(atom, "not ")
	if f := field(name); f != nil && f.Type == "bool" && !strings.ContainsAny(name, " ()") {
		return flagWords(*f, !negated), true
	}
	return clauseWords{}, false
}

// flagWords are how a yes or no field reads, held or not: Paid invoices, Invoices not
// paid.
func flagWords(field dataobject.Field, held bool) clauseWords {
	word := strings.ToLower(field.Title())
	if held {
		return clauseWords{adjective: word}
	}
	return clauseWords{suffix: "not " + word}
}

// unquote reads a quoted choice, 'Pending', with ” for a quote inside it.
func unquote(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if len(value) < 2 || value[0] != '\'' || value[len(value)-1] != '\'' {
		return "", false
	}
	return strings.ReplaceAll(value[1:len(value)-1], "''", "'"), true
}

// whereAtoms are where's parts joined by and, with the brackets AndWhere puts round
// each taken off: (a and b) and (c) is a, b and c. A part with an or in it is kept
// whole, and cannot be said.
func whereAtoms(where string) []string {
	var atoms []string
	for _, part := range splitAnd(where) {
		part = strings.TrimSpace(part)
		if inner, wrapped := bracketed(part); wrapped {
			within := whereAtoms(inner)
			if within == nil {
				return nil // a bracket the words cannot say: neither can the whole
			}
			atoms = append(atoms, within...)
			continue
		}
		if part == "" || unquoted(part, func(rest string) bool { return strings.HasPrefix(strings.ToLower(rest), " or ") }) {
			return nil
		}
		atoms = append(atoms, part)
	}
	return atoms
}

// unquoted reports whether found holds at a place in text outside its quoted choices,
// given the text from there on.
func unquoted(text string, found func(rest string) bool) bool {
	quoted := false
	for i := 0; i < len(text); i++ {
		if text[i] == '\'' {
			quoted = !quoted
			continue
		}
		if !quoted && found(text[i:]) {
			return true
		}
	}
	return false
}

// squeeze puts one space between the words of text outside its quoted choices, which
// keep their own spacing.
func squeeze(text string) string {
	var out strings.Builder
	quoted, space := false, false
	for _, r := range strings.TrimSpace(text) {
		switch {
		case r == '\'':
			quoted = !quoted
		case !quoted && unicode.IsSpace(r):
			space = true
			continue
		}
		if space {
			out.WriteByte(' ')
			space = false
		}
		out.WriteRune(r)
	}
	return out.String()
}

// splitAnd splits text at each and outside brackets and quotes.
func splitAnd(text string) []string {
	text = squeeze(text)
	var parts []string
	depth, quoted, start := 0, false, 0
	const and = " and "
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '\'':
			quoted = !quoted
		case '(':
			if !quoted {
				depth++
			}
		case ')':
			if !quoted {
				depth--
			}
		case ' ':
			// The and is matched in text itself: lower-casing can shorten it, İ to i,
			// and text's offsets would then fall past the lower-cased end.
			if !quoted && depth == 0 && len(text)-i >= len(and) && strings.EqualFold(text[i:i+len(and)], and) {
				parts = append(parts, text[start:i])
				start = i + len(and)
				i += len(and) - 1
			}
		}
	}
	return append(parts, text[start:])
}

// bracketed is part without the brackets round all of it, if it has them.
func bracketed(part string) (string, bool) {
	if len(part) < 2 || part[0] != '(' || part[len(part)-1] != ')' {
		return "", false
	}
	depth, quoted := 0, false
	for i := 0; i < len(part); i++ {
		switch {
		case part[i] == '\'':
			quoted = !quoted
		case quoted:
		case part[i] == '(':
			depth++
		case part[i] == ')':
			depth--
			if depth == 0 && i < len(part)-1 {
				return "", false // (a) and (b): the first bracket closes early
			}
		}
	}
	return part[1 : len(part)-1], true
}

// clauseKey is a where as it is compared: its words one space apart, in lower case,
// so a typed where matches the preset it spells however it is spaced.
func clauseKey(where string) string {
	return strings.ToLower(squeeze(where))
}

// nounOf is an object's name as a heading's noun: LeaveRequest is leave requests.
func nounOf(name string) string { return strings.TrimPrefix(counted(2, name), "2 ") }

// singularOf is an object's name as one record: Project is project.
func singularOf(name string) string { return strings.TrimPrefix(counted(1, name), "1 ") }
