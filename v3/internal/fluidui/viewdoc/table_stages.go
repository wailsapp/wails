package viewdoc

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// A row button can move a row along a field's choices, which are its stages in
// order, as Lead, Qualified, Won:
//
//	"rowActions": ["next = @next"],
//	"rowActionsSet": {"next": {"stage": "@next"}}
//
// writes the stage after the row's own. The stages are the field's choices before its
// outcomes: Won and Lost are a decision, each a button of its own, so the stages of
// Lead, Qualified, Proposal, Won, Lost end at Proposal, and Done beside Cancelled is an
// outcome too. A plain sequence, To do, Doing, Done, runs to its last choice, and a row
// with no value yet moves to the first. A button labelled @next names where it goes,
// row by row, as Qualified → on a Lead, and a row at the last stage, or at an outcome,
// does not show it. The canvas, Preview, a development run and a shipped
// application read the choices from the same data file, by the name a select binds them
// by: jobs.choices.stage.
//
// StatusButtons is one button per stage in a step: Arrived, Done, No-show, each hidden
// on the rows already at it, with outcomes such as Cancelled last.

// NextStage is what a row button writes to a field to move it to its next choice, and
// the label of a button that names where it goes.
const NextStage = "@next"

// nextArrow follows the stage a Next stage button names.
const nextArrow = " →"

// BindChoices gives the table's row buttons the choices of its rows' fields, in order,
// by the field's name in a view: what a button writing NextStage moves along.
func (t *TableView) BindChoices(choices func(field string) []string) {
	for i := range t.Buttons {
		t.Buttons[i].Choices = choices
	}
}

// ChoicesFrom reads the choices a view's data-sources bind by name, as
// jobs.choices.stage, for the rows bound as source (jobs.rows).
func ChoicesFrom(source string, lists map[string][]string) func(field string) []string {
	name := strings.TrimSuffix(source, ".rows")
	return func(field string) []string { return lists[name+".choices."+field] }
}

// stageField is the field a button moves to its next choice, if it moves one.
func (b RowButton) stageField() (string, bool) {
	for _, name := range slices.Sorted(mapKeys(b.Set)) {
		if strings.TrimSpace(b.Set[name]) == NextStage {
			return name, true
		}
	}
	return "", false
}

// nextStage is the stage after a row's value of field, if there is one.
func (b RowButton) nextStage(field string, read func(string) (string, bool)) (string, bool) {
	if b.Choices == nil {
		return "", false
	}
	steps := Stages(b.Choices(field))
	current := strings.TrimSpace(text(read, field))
	if current == "" && len(steps) > 0 {
		return steps[0], true
	}
	at := slices.IndexFunc(steps, func(step string) bool { return strings.EqualFold(step, current) })
	if at < 0 || at+1 >= len(steps) {
		return "", false
	}
	return steps[at+1], true
}

// Stages are the choices a Next stage button moves a row along: those before the first
// outcome, and before a finishing choice such as Done that sits beside one.
func Stages(choices []string) []string {
	var steps []string
	for _, choice := range choices {
		if choice = strings.TrimSpace(choice); choice != "" {
			steps = append(steps, choice)
		}
	}
	if at := slices.IndexFunc(steps, isOutcome); at >= 0 {
		if at > 0 && slices.Contains(finishing, strings.ToLower(steps[at-1])) {
			at--
		}
		steps = steps[:at]
	}
	return steps
}

// finishing are choices that end a flow well, which beside an outcome are a decision
// too: Done or Cancelled.
var finishing = []string{"done", "completed", "complete", "closed", "finished", "paid", "resolved", "delivered", "accepted"}

// movesOn reports whether a button that moves a stage has one to move to on a row.
// A button that moves none does.
func (b RowButton) movesOn(read func(string) (string, bool)) bool {
	field, moves := b.stageField()
	if !moves {
		return true
	}
	_, ok := b.nextStage(field, read)
	return ok
}

// namesStage reports whether a button's label is where it moves the row to.
func (b RowButton) namesStage() bool { return strings.TrimSpace(b.Label) == NextStage }

// LabelFor is what a button reads on a row: its label, or for one labelled @next the
// stage it moves the row to, as Qualified →.
func (b RowButton) LabelFor(read func(string) (string, bool)) string {
	if !b.namesStage() {
		return b.Label
	}
	if field, moves := b.stageField(); moves {
		if next, ok := b.nextStage(field, read); ok {
			return next + nextArrow
		}
	}
	return "Next" + nextArrow
}

// Room is about the width the button takes, the same on every row so the columns
// before it line up: for one that names its stage, the widest stage it can name.
func (b RowButton) Room() float64 {
	if b.Icon != "" {
		return buttonRoom(b.Label) + 20 // the icon and the gap after it
	}
	if !b.namesStage() {
		return buttonRoom(b.Label)
	}
	widest := buttonRoom("Next" + nextArrow)
	if field, moves := b.stageField(); moves && b.Choices != nil {
		for _, choice := range b.Choices(field) {
			widest = max(widest, buttonRoom(choice+nextArrow))
		}
	}
	return widest
}

// stageProblem says what is wrong with a table's buttons that move a stage, given the
// choices of its rows' fields: a field with none has no stages to move along.
func stageProblem(buttons []RowButton) error {
	for _, button := range buttons {
		field, moves := button.stageField()
		if !moves || button.Choices == nil {
			continue
		}
		if choices := button.Choices(field); len(Stages(choices)) < 2 {
			if len(choices) == 0 {
				return fmt.Errorf("%s moves %s to its next stage, but %s has no choices to move along: give it choices in its data file", button.labelText(), field, field)
			}
			return fmt.Errorf("%s moves %s to its next stage, but %s has fewer than two stages before its outcomes (%s): give each outcome a button of its own", button.labelText(), field, field, strings.Join(choices, ", "))
		}
	}
	return nil
}

// labelText is how a problem names a button.
func (b RowButton) labelText() string {
	if b.namesStage() {
		return "the Next stage button"
	}
	return "the " + b.Label + " button"
}

// Outcomes are choices that end a row's flow without being a step of it, which status
// buttons put last: a no-show or a cancellation is not the next thing to do.
var Outcomes = []string{"won", "lost", "approved", "rejected", "cancelled", "canceled", "no-show", "no show", "noshow", "declined",
	"withdrawn", "abandoned", "void", "voided", "refused", "failed", "expired"}

// isOutcome reports whether a choice ends a flow without being a step of it.
func isOutcome(choice string) bool {
	return slices.Contains(Outcomes, strings.ToLower(strings.TrimSpace(choice)))
}

// StatusButtons are a table's row buttons for moving a row to each of a field's
// choices, one per choice in order, with outcomes last: each writes its choice and
// shows on the rows not already at it. ids and labels are the rowActions lines, set
// and showWhen what rowActionsSet and rowActionsShowWhen take for them.
func StatusButtons(field string, choices []string) (lines []string, set, showWhen map[string]any) {
	field = fieldOf(field)
	set, showWhen = map[string]any{}, map[string]any{}
	ordered := slices.Clone(choices)
	slices.SortStableFunc(ordered, func(a, b string) int {
		switch outcomeA, outcomeB := isOutcome(a), isOutcome(b); {
		case outcomeA == outcomeB:
			return 0
		case outcomeA:
			return 1
		}
		return -1
	})
	seen := map[string]bool{}
	for _, choice := range ordered {
		choice = strings.TrimSpace(choice)
		if choice == "" || seen[choice] {
			continue
		}
		seen[choice] = true
		// Choices that differ only in punctuation spell the same ID: the later ones are
		// numbered, so each has a button of its own.
		base := statusButtonID(field, choice)
		id := base
		for n := 2; set[id] != nil; n++ {
			id = base + strconv.Itoa(n)
		}
		lines = append(lines, id+" = "+choice)
		quoted := quoteText(choice)
		set[id] = map[string]any{field: quoted}
		showWhen[id] = field + " != " + quoted
	}
	return lines, set, showWhen
}

// statusButtonID is the ID of the button that moves field to choice: No-show on
// status is statusNoShow, and 待機 is status待機. Letters and digits of any script
// are kept.
func statusButtonID(field, choice string) string {
	words := strings.FieldsFunc(choice, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	id := field
	for _, word := range words {
		runes := []rune(strings.ToLower(word))
		runes[0] = unicode.ToUpper(runes[0])
		id += string(runes)
	}
	return id
}

// quoteText is text as an expression writes it.
func quoteText(text string) string { return "'" + strings.ReplaceAll(text, "'", "''") + "'" }

// AddStatusButtons gives a table one row button per choice of field, keeping the
// buttons it has: a button already moving the field to a choice is not added again,
// whatever its ID, as a view saved when an ID kept only the ASCII of its choice has
// statusCaf for Café. A button it adds has an ID no button has. It changes the table's
// rowActions, rowActionsSet and rowActionsShowWhen.
func AddStatusButtons(props map[string]any, field string, choices []string) error {
	if len(choices) == 0 {
		return fmt.Errorf("%s has no choices to make buttons for", field)
	}
	current, err := ParseRowButtons(Props(props))
	if err != nil {
		return err
	}
	field = fieldOf(field)
	lines, set, showWhen := StatusButtons(field, choices)
	actions := RenderList(props["rowActions"])
	sets, _ := jsonObject(props["rowActionsSet"], "rowActionsSet", "")
	shows, _ := jsonObject(props["rowActionsShowWhen"], "rowActionsShowWhen", "")
	if sets == nil {
		sets = map[string]any{}
	}
	if shows == nil {
		shows = map[string]any{}
	}
	for _, line := range lines {
		generated, choice, _ := strings.Cut(line, " = ")
		if slices.ContainsFunc(current, func(b RowButton) bool { return writesChoice(b, field, choice) }) {
			continue
		}
		base := statusButtonID(field, choice)
		id := base
		for n := 2; slices.ContainsFunc(current, func(b RowButton) bool { return b.ID == id }); n++ {
			id = base + strconv.Itoa(n)
		}
		current = append(current, RowButton{ID: id})
		actions = append(actions, id+" = "+choice)
		sets[id] = set[generated]
		shows[id] = showWhen[generated]
	}
	list := make([]any, len(actions))
	for i, line := range actions {
		list[i] = line
	}
	props["rowActions"], props["rowActionsSet"], props["rowActionsShowWhen"] = list, sets, shows
	return nil
}

// writesChoice reports whether a button moves field to choice: writes it as text, in
// either quotes.
func writesChoice(b RowButton, field, choice string) bool {
	expression := strings.TrimSpace(b.Set[field])
	return expression == quoteText(choice) || !strings.Contains(choice, `"`) && expression == `"`+choice+`"`
}

// AddNextStageButton gives a table a row button that moves field to its next choice
// and names where it goes. It changes the table's rowActions and rowActionsSet.
func AddNextStageButton(props map[string]any, field string) error {
	current, err := ParseRowButtons(Props(props))
	if err != nil {
		return err
	}
	id := "next"
	for n := 2; slices.ContainsFunc(current, func(b RowButton) bool { return b.ID == id }); n++ {
		id = fmt.Sprintf("next%d", n)
	}
	sets, _ := jsonObject(props["rowActionsSet"], "rowActionsSet", "")
	if sets == nil {
		sets = map[string]any{}
	}
	sets[id] = map[string]any{fieldOf(field): NextStage}
	list := []any{}
	for _, line := range RenderList(props["rowActions"]) {
		list = append(list, line)
	}
	props["rowActions"], props["rowActionsSet"] = append(list, id+" = "+NextStage), sets
	return nil
}
