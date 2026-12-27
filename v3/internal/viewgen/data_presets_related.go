package viewgen

import (
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/expr"
)

// Presets over related records: what the records that refer to an object, and the
// records it refers to, suggest as its computed values. A class whose bookings hold a
// status is offered its places left, its booked bookings and its count of each
// status; a product whose movements go In and Out is offered what is on hand; an
// invoice with payments is offered what is still owed; a course whose grades hold a
// score is offered their average; and a recipe line is offered its quantity times
// how often its recipe is planned. The totals read the records through CD-1's
// count(), sum() and avg() over references, so they work out alike on the canvas, in
// Preview and in the app.

var (
	// presetCapacityWords are an object's numbers that a count of the records that
	// refer to it is taken from, as what is left.
	presetCapacityWords = []string{"capacity", "places", "seats", "spaces", "slots", "spots", "needed", "limit", "quota", "max", "allowance", "budget", "monthly_budget"}
	// presetPartyWords are a referring record's numbers saying how many places it
	// takes: a booking's party.
	presetPartyWords = []string{"party", "party_size", "guests", "people", "covers", "size", "places", "seats", "headcount"}
	// presetScoreWords are numbers an average is offered of.
	presetScoreWords = []string{"score", "grade", "rating", "mark", "marks", "points", "result"}
	// presetOwedWords are what a record charges, which its payments pay off.
	presetOwedWords = []string{"total", "amount", "price", "fee", "cost", "charge", "balance_due", "due"}
	// presetPaidWords are what a payment pays.
	presetPaidWords = []string{"amount", "paid", "value", "sum"}
	// presetTargetWords are a goal a total is measured against.
	presetTargetWords = []string{"target", "goal", "budget", "quota", "allowance"}
	// presetInWords and presetOutWords are the choices that add to and take from a
	// balance: a movement In or Out, a transaction's Income or Expense.
	presetInWords  = []string{"in", "income", "credit", "deposit", "received", "receive", "add", "added", "restock", "purchase", "bought", "top up", "topup"}
	presetOutWords = []string{"out", "expense", "debit", "withdrawal", "spent", "spend", "sold", "sale", "used", "issued", "removed", "shipped", "lost", "waste"}
	// presetFinalWords are the statuses a record ends in, so the others are open.
	presetFinalWords = []string{"resolved", "closed", "done", "completed", "complete", "cancelled", "canceled", "paid", "won", "lost", "returned", "archived", "rejected", "declined", "withdrawn", "hired"}
	// presetDoneWords are dates a record gets when it is finished, so one without is
	// still open: a loan not yet returned.
	presetDoneWords = []string{"returned_on", "returned_at", "done_on", "done_at", "completed_on", "completed_at", "closed_on", "closed_at", "finished_on", "paid_on", "resolved_at", "resolved_on"}
	// presetGiftAidWords are flags that a donation's gift aid is claimed on.
	presetGiftAidWords = []string{"gift_aid", "gift_aid_eligible", "gift_aided"}
	// presetHoursWords are a related record's hours a moment is put off by: a
	// priority's hours to respond.
	presetHoursWords = []string{"sla_hours", "response_hours", "hours_to_respond", "respond_within_hours", "target_hours"}
)

// ComputedPresetsIn are the computed values object's fields, and the records of
// objects that refer to it, suggest, leaving out any whose expression the object
// already has. objects are the project's data objects, object among them or not.
func ComputedPresetsIn(object *dataobject.Object, objects []*dataobject.Object) []ComputedPreset {
	if object == nil {
		return nil
	}
	p := presetList{object: object, taken: map[string]bool{}}
	for _, field := range object.Fields {
		p.taken[strings.ToLower(field.ID)] = true
	}
	for _, value := range object.Computed {
		p.taken[strings.ToLower(value.ID)] = true
		p.taken[strings.ToLower(value.Name)] = true
	}
	for _, field := range object.Fields {
		p.taken[strings.ToLower(field.Name)] = true
	}
	for _, own := range ComputedPresets(object) {
		p.presets = append(p.presets, own)
		p.taken[strings.ToLower(own.Name)] = true
	}
	for _, child := range objects {
		if child == nil || child.File == object.File {
			continue
		}
		var refs []dataobject.Field
		for _, field := range child.Fields {
			if field.References == object.File {
				refs = append(refs, field)
			}
		}
		for _, ref := range refs {
			via := ""
			if len(refs) > 1 {
				via = " via " + ref.ID
			}
			p.child(objects, child, ref, via)
		}
	}
	p.lookups(objects)
	p.ownTotals()
	return p.presets
}

// presetList gathers an object's presets, each with a name none of its fields,
// computed values or earlier presets has.
type presetList struct {
	object  *dataobject.Object
	presets []ComputedPreset
	taken   map[string]bool
}

func (p *presetList) add(group, label, name, expression string) {
	if slices.ContainsFunc(p.object.Computed, func(c dataobject.Computed) bool { return sameExpression(c.Expr, expression) }) {
		return
	}
	if slices.ContainsFunc(p.presets, func(have ComputedPreset) bool { return sameExpression(have.Expression, expression) }) {
		return
	}
	name = presetName(dataobject.GoName(name), p.taken)
	p.taken[strings.ToLower(name)] = true
	p.presets = append(p.presets, ComputedPreset{Group: group, Label: label, Name: name, Expression: expression})
}

// presetKey is how an expression names child's records: by its table, as a
// data-source names them.
func presetKey(child *dataobject.Object) string {
	key := strings.ReplaceAll(child.File, "-", "_")
	if table := strings.ToLower(strings.TrimSpace(child.Table)); table != "" && !strings.ContainsAny(table, " -") {
		key = table
	}
	// A singular takes the s a data-source's name does, where English adds only that.
	if key == strings.ReplaceAll(child.File, "-", "_") && !strings.HasSuffix(key, "s") && !strings.HasSuffix(key, "y") &&
		!strings.HasSuffix(key, "x") && !strings.HasSuffix(key, "ch") && !strings.HasSuffix(key, "sh") {
		key += "s"
	}
	return key
}

// child adds the presets over child's records, which refer to the object by ref.
func (p *presetList) child(objects []*dataobject.Object, child *dataobject.Object, ref dataobject.Field, via string) {
	key := presetKey(child)
	group := dataobject.Words(child.Name)
	if via != "" {
		group += " by " + strings.ToLower(ref.Title())
	}
	words := strings.ToLower(dataobject.Words(key))
	count := func(where string) string {
		if where == "" {
			return "count(" + key + via + ")"
		}
		return "count(" + key + via + " where " + where + ")"
	}
	sum := func(number, where string) string {
		if where == "" {
			return "sum(" + key + "." + number + via + ")"
		}
		return "sum(" + key + "." + number + via + " where " + where + ")"
	}
	var choices, flags, dates []dataobject.Field
	var numbers []string
	for _, field := range child.Fields {
		switch {
		case field.Key || field.ID == ref.ID || field.References != "":
		case len(field.Choices) > 0:
			choices = append(choices, field)
		case field.Type == "bool":
			flags = append(flags, field)
		case field.IsNumber():
			numbers = append(numbers, field.ID)
		case field.Type == "time":
			dates = append(dates, field)
		}
	}
	for _, value := range child.Computed {
		switch {
		case presetNumberExpression(value.Expr):
			numbers = append(numbers, value.ID)
		case presetTestExpression(value.Expr):
			flags = append(flags, dataobject.Field{ID: value.ID, Name: value.Name, Type: "bool"}) // late, worked out from the record
		}
	}
	equals := func(field dataobject.Field, value string) string { return field.ID + " = '" + value + "'" }
	// What is left of a capacity: by the first choice, the state that takes a place,
	// then of every record; a party takes as many places as it holds.
	for _, capacity := range p.object.Fields {
		id := strings.ToLower(capacity.ID)
		if !capacity.IsNumber() || !slices.Contains(presetCapacityWords, id) {
			continue
		}
		name, label := id+"_left", dataobject.Words(capacity.Name)+" left"
		if slices.Contains([]string{"capacity", "places", "seats", "spaces", "slots", "spots"}, id) {
			name, label = "places_left", "Places left"
		}
		party := ""
		for _, number := range numbers {
			if slices.Contains(presetPartyWords, strings.ToLower(number)) {
				party = number
			}
		}
		taken := func(where string) string {
			if party != "" {
				return sum(party, where)
			}
			return count(where)
		}
		for _, choice := range choices {
			where := equals(choice, choice.Choices[0])
			if done := p.computedOf(count(where)); done != "" {
				p.add(group, label, name, capacity.ID+" - "+done)
			}
			p.add(group, label, name, capacity.ID+" - "+taken(where))
		}
		if done := p.computedOf(count("")); done != "" {
			p.add(group, label, name, capacity.ID+" - "+done)
		}
		p.add(group, label, name, capacity.ID+" - "+taken(""))
	}
	// What is on hand: a number's total of each direction, added or taken away.
	for _, number := range numbers {
		for _, choice := range choices {
			in, out := presetDirection(choice.Choices, presetInWords), presetDirection(choice.Choices, presetOutWords)
			if in == "" || out == "" {
				continue
			}
			balance := sum(number, equals(choice, in)) + " - " + sum(number, equals(choice, out))
			field, _ := child.Field(number)
			money := field != nil && field.Type == dataobject.TypeMoney || slices.Contains(presetAmountWords, strings.ToLower(number))
			if opening := p.fieldLike("opening_balance", "opening", "starting_balance"); opening != "" && money {
				p.add(group, "Balance", "balance", opening+" + "+balance)
			}
			if money {
				p.add(group, "Balance", "balance", balance)
			} else {
				p.add(group, "On hand", "on_hand", balance)
			}
		}
	}
	p.add(group, dataobject.Words(key), key+"_count", count(""))
	for _, choice := range choices {
		var finals []string
		for _, value := range choice.Choices {
			p.add(group, value+" "+words, presetSlug(value)+"_"+key, count(equals(choice, value)))
			if slices.Contains(presetFinalWords, strings.ToLower(value)) {
				finals = append(finals, choice.ID+" != '"+value+"'")
			}
		}
		if len(finals) > 0 && len(finals) < len(choice.Choices) {
			p.add(group, "Open "+words, "open_"+key, count(strings.Join(finals, " and ")))
		}
	}
	for _, flag := range flags {
		label := strings.ToLower(dataobject.Words(flag.Name))
		p.add(group, dataobject.Words(key)+" "+label, flag.ID+"_count", count(flag.ID))
		p.add(group, dataobject.Words(key)+" not "+label, "not_"+flag.ID+"_count", count("not "+flag.ID))
	}
	for _, date := range dates {
		if id := strings.ToLower(date.ID); slices.Contains(presetDoneWords, id) {
			p.add(group, dataobject.Words(key)+" open", "open_"+key, count("not "+date.ID))
		}
		if id := strings.ToLower(date.ID); slices.Contains(presetDueWords, id) {
			p.add(group, "Overdue "+words, "overdue_"+key, count(date.ID+" < now.date"))
		}
	}
	for _, number := range numbers {
		words := strings.ToLower(dataobject.Words(number))
		p.add(group, "Total "+words, presetTotalName(number), sum(number, ""))
		for _, choice := range choices {
			for _, value := range choice.Choices {
				p.add(group, "Total "+words+" of "+value+" "+strings.ToLower(dataobject.Words(key)), number+"_"+presetSlug(value), sum(number, equals(choice, value)))
			}
		}
		for _, flag := range flags {
			if slices.Contains(presetGiftAidWords, strings.ToLower(flag.ID)) {
				p.add(group, "Gift aid", "gift_aid", sum(number, flag.ID)+" * 0.25") // a quarter on top of what a taxpayer gives
			}
			p.add(group, "Total "+words+" where "+strings.ToLower(dataobject.Words(flag.Name)), number+"_"+flag.ID, sum(number, flag.ID))
		}
		if slices.Contains(presetScoreWords, strings.ToLower(number)) {
			p.add(group, "Average "+words, "average_"+number, "avg("+key+"."+number+via+")")
		}
	}
	// What is still owed: a charge less what its payments paid.
	if slices.ContainsFunc(numbers, func(n string) bool { return slices.Contains(presetPaidWords, strings.ToLower(n)) }) {
		for _, charge := range p.object.Fields {
			if !charge.IsNumber() || !slices.Contains(presetOwedWords, strings.ToLower(charge.ID)) {
				continue
			}
			for _, paid := range numbers {
				if slices.Contains(presetPaidWords, strings.ToLower(paid)) {
					p.add(group, "Owed", "owed", charge.ID+" - "+sum(paid, ""))
				}
			}
		}
	}
	_ = objects
}

// lookups add the values of the records the object refers to: a line's quantity
// times its product's price, a shift's hours, and a moment its priority's hours put
// off.
func (p *presetList) lookups(objects []*dataobject.Object) {
	for _, ref := range p.object.Fields {
		target := presetFile(objects, ref.References)
		if target == nil || target.File == p.object.File {
			continue
		}
		group := dataobject.Words(target.Name)
		var numbers []string
		for _, field := range target.Fields {
			if field.IsNumber() && !field.Key {
				numbers = append(numbers, field.ID)
			}
		}
		for _, value := range target.Computed {
			if presetNumberExpression(value.Expr) {
				numbers = append(numbers, value.ID)
			}
		}
		own := p.ownNumbers()
		for _, number := range numbers {
			through := ref.ID + "." + number
			p.add(group, dataobject.Words(target.Name)+" "+strings.ToLower(dataobject.Words(number)), number, through)
			if strings.Contains(strings.ToLower(number), "days") {
				for _, date := range p.object.Fields {
					if date.Type == "time" && slices.Contains([]string{"issued_on", "sent_on", "invoiced_on", "created_on", "ordered_on", "billed_on"}, strings.ToLower(date.ID)) {
						p.add(group, "Due on", "due_on", "add_days("+date.ID+", "+through+")") // an invoice is due its client's days after it is issued
					}
				}
			}
			for _, own := range own {
				if !slices.Contains(presetCountWords, strings.ToLower(own.ID)) && !slices.Contains(presetCountWords, strings.ToLower(number)) && !presetCountedValue(number) {
					continue
				}
				if slices.Contains(presetAmountWords, strings.ToLower(own.ID)) && slices.Contains(presetAmountWords, strings.ToLower(number)) {
					continue // money times money is nothing
				}
				name := own.ID + "_" + number
				if strings.EqualFold(own.ID, "hours") && slices.Contains(presetAmountWords, strings.ToLower(strings.TrimPrefix(number, "hourly_"))) {
					name = "amount"
				}
				p.add(group, dataobject.Words(own.Name)+" × "+strings.ToLower(dataobject.Words(target.Name)+" "+dataobject.Words(number)), name, own.ID+" * "+through)
			}
		}
		// Late: done after the date the related record set.
		for _, due := range target.Fields {
			if due.Type != "time" || !slices.Contains(presetDueWords, strings.ToLower(due.ID)) {
				continue
			}
			for _, done := range p.object.Fields {
				if done.Type == "time" && slices.Contains([]string{"submitted_on", "submitted_at", "returned_on", "done_on", "completed_on", "delivered_on", "handed_in_on"}, strings.ToLower(done.ID)) {
					p.add(group, "Late", "late", done.ID+" > "+ref.ID+"."+due.ID)
				}
			}
		}
		for _, number := range numbers {
			if !slices.Contains(presetHoursWords, strings.ToLower(number)) {
				continue
			}
			for _, moment := range p.object.Fields {
				if moment.Type == "time" && slices.Contains(presetSinceWords, strings.ToLower(moment.ID)) {
					p.add(group, "Response due", "response_due", "add_hours("+moment.ID+", "+ref.ID+"."+number+")")
				}
			}
		}
	}
}

// ownTotals add what the object's own totals come to: what is left of a budget
// once its total is spent, a total's share of its target, and whether a stock is
// below the level it is reordered at.
func (p *presetList) ownTotals() {
	for _, total := range p.object.Computed {
		if !presetNumberExpression(total.Expr) || !strings.Contains(total.Expr, "(") {
			continue
		}
		for _, field := range p.object.Fields {
			id := strings.ToLower(field.ID)
			switch {
			case !field.IsNumber():
			case slices.Contains(presetTargetWords, id):
				p.add(presetThisRow, "% of "+strings.ToLower(field.Title()), "percent_of_"+id, total.ID+" / "+field.ID)
				fallthrough
			case slices.Contains(presetCapacityWords, id):
				p.add(presetThisRow, field.Title()+" left", "left", field.ID+" - "+total.ID)
			case id == "reorder_level" || id == "reorder_at" || id == "minimum" || id == "min_stock":
				p.add(presetThisRow, "To reorder", "to_reorder", total.ID+" < "+field.ID)
			}
		}
	}
}

// ownNumbers are the object's own numbers: its number fields, and its computed
// values that work out a number.
func (p *presetList) ownNumbers() []dataobject.Field {
	var numbers []dataobject.Field
	for _, field := range p.object.Fields {
		if field.IsNumber() && !field.Key && field.References == "" {
			numbers = append(numbers, field)
		}
	}
	for _, value := range p.object.Computed {
		if presetNumberExpression(value.Expr) {
			numbers = append(numbers, dataobject.Field{ID: value.ID, Name: value.Name, Type: "float64"})
		}
	}
	return numbers
}

// computedOf is the ID of the object's computed value worked out as expression, or "".
func (p *presetList) computedOf(expression string) string {
	for _, value := range p.object.Computed {
		if sameExpression(value.Expr, expression) {
			return value.ID
		}
	}
	return ""
}

// fieldLike is the ID of the object's number field named one of names, or "".
func (p *presetList) fieldLike(names ...string) string {
	for _, field := range p.object.Fields {
		if field.IsNumber() && slices.Contains(names, strings.ToLower(field.ID)) {
			return field.ID
		}
	}
	return ""
}

// presetFile is the object in file, or nil.
func presetFile(objects []*dataobject.Object, file string) *dataobject.Object {
	if file == "" {
		return nil
	}
	for _, object := range objects {
		if object != nil && object.File == file {
			return object
		}
	}
	return nil
}

// presetDirection is the first of choices a word of words says, or "".
func presetDirection(choices, words []string) string {
	for _, choice := range choices {
		if slices.Contains(words, strings.ToLower(strings.TrimSpace(choice))) {
			return choice
		}
	}
	return ""
}

// presetNumberExpression reports whether a computed value's expression works out a
// number: a total, a count or arithmetic, not a test or a date. What the expression
// itself comes to says so first, as a filtered count compared, count(bookings where
// status = 'Booked') > 0, is a test though its where compares too.
func presetNumberExpression(expression string) bool {
	if parsed, err := expr.Parse(expression); err == nil {
		if kind, err := parsed.Check(nil); err == nil && (kind == expr.Bool || kind == expr.DateType) {
			return false
		}
	}
	text := strings.ToLower(expression)
	for _, test := range []string{"<", ">", "=", " and ", " or ", "not ", "if(", "add_days(", "add_months(", "add_hours("} {
		if strings.Contains(text, test) && !strings.Contains(text, "where") {
			return false
		}
	}
	return true
}

// presetTestExpression reports whether a computed value's expression is a yes or no:
// a comparison, not a choice between values.
func presetTestExpression(expression string) bool {
	text := strings.ToLower(expression)
	return !strings.HasPrefix(text, "if(") && strings.ContainsAny(text, "<>=")
}

// presetCountedValue reports whether a value of a related record is a count, which
// a quantity is multiplied by: how often a recipe is planned this week.
func presetCountedValue(name string) bool {
	lower := strings.ToLower(name)
	return strings.Contains(lower, "this_week") || strings.Contains(lower, "this_month") || strings.HasPrefix(lower, "planned") || strings.HasPrefix(lower, "plan_")
}

// presetTotalName names the total of number: this_week for a number of this week's,
// or total_ and the number.
func presetTotalName(number string) string {
	lower := strings.ToLower(number)
	for _, period := range []string{"this_week", "this_month", "this_year", "today"} {
		if lower == period || strings.HasSuffix(lower, "_"+period) {
			return period
		}
	}
	return "total_" + lower
}

// presetSlug is a choice as a name: In progress is in_progress.
func presetSlug(value string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(value) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
		case b.Len() > 0 && !strings.HasSuffix(b.String(), "_"):
			b.WriteByte('_')
		}
	}
	return strings.Trim(b.String(), "_")
}
