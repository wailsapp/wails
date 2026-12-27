package viewgen

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// Suggested fields: the fields an object of a name usually has, offered when only its
// name is typed ("member" offers name, email and joined_on), so that the first table of
// an app is one step. They come from a vocabulary of common nouns, singular or plural,
// and from the project's other objects: a booking beside members and classes holds a
// member and a class, a plan beside recipes holds a recipe, and an object named after
// two others (recipe_ingredient) holds one of each. Constructor's Data tab offers
// them under its New object line, and wails_data_suggest offers them to agents, from
// this one list.

// SuggestedField is one field of a suggestion: what wails3 edit data new makes, and
// the settings it then gets. Link names the object whose record the field holds, by
// its file, when the field stands for one.
type SuggestedField struct {
	Spec     FieldSpec     `json:"field"`
	Settings FieldSettings `json:"settings,omitzero"`
	Link     string        `json:"link,omitempty"`
}

// suggestLinks stands, in a vocabulary line, for a field for each of up to three of
// the project's other objects, and suggestRef for one field for the object the
// context entry needs.
const (
	suggestLinks = "@links"
	suggestRef   = "@ref"
)

// suggestedVocabulary maps nouns to their usual fields. A field is written as the
// command's --fields writes one, name or name:type, with the extras a suggestion
// carries after it: (A, B) for its choices, = for what a new record starts with, and
// >= and <= for its bounds. A field with no type takes one from its name.
var suggestedVocabulary = []struct {
	nouns  []string
	fields string
}{
	{[]string{"member", "person", "user", "subscriber", "patron"}, "name!, email, joined_on"},
	{[]string{"customer", "borrower"}, "name!, email, phone"},
	{[]string{"client"}, "name!, email, phone, payment_days >= 0 = 30"},
	{[]string{"volunteer", "supplier", "vendor", "coach", "trainer", "instructor", "teacher", "tutor"}, "name!, email, phone"},
	{[]string{"student", "pupil"}, "name!, email, enrolled_on"},
	{[]string{"employee", "staff"}, "name!, email, role, started_on"},
	{[]string{"attendee", "guest", "participant", "registrant"}, "name!, email, " + suggestLinks + ", status (Booked, Waitlisted, Cancelled) = Booked, created_at = now"},
	{[]string{"class", "session", "event", "workshop", "lesson"}, "title!, starts_at, capacity >= 1"},
	{[]string{"shift"}, "role, starts_at, ends_at, capacity >= 1"},
	{[]string{"appointment", "meeting"}, suggestLinks + ", title, starts_at, ends_at"},
	{[]string{"booking", "signup", "registration", "reservation", "rsvp", "attendance"}, suggestLinks + ", status (Booked, Waitlisted, Cancelled) = Booked, created_at = now"},
	{[]string{"room", "venue", "location"}, "name!, capacity >= 1"},
	{[]string{"ingredient"}, "name!, unit"},
	{[]string{"recipe", "dish"}, "name!, minutes >= 0"},
	{[]string{"product", "item"}, "sku, name!, price >= 0, reorder_level >= 0"},
	{[]string{"movement", "stock_movement"}, suggestLinks + ", qty >= 1, direction (In, Out), moved_on = today"},
	{[]string{"order"}, suggestLinks + ", ordered_on = today, status (Open, Paid, Shipped, Cancelled) = Open"},
	{[]string{"order_item", "order_line", "line_item", "line"}, suggestLinks + ", qty >= 1, price >= 0"},
	{[]string{"invoice"}, suggestLinks + ", issued_on = today, due_on, total >= 0, paid"},
	{[]string{"payment"}, suggestLinks + ", amount > 0, paid_on = today"},
	{[]string{"expense", "purchase"}, "description!, amount > 0, spent_on = today, category"},
	{[]string{"visit", "check_in", "checkin"}, suggestLinks + ", checked_in_at = now"},
	{[]string{"task", "todo", "chore"}, "title!, due_on, done"},
	{[]string{"project"}, "name!, " + suggestLinks + ", hourly_rate >= 0, status (Planned, Active, Done) = Planned, due_on"},
	{[]string{"asset", "equipment", "appliance"}, "name!, location, purchased_on"},
	{[]string{"note"}, "title!, body, created_at = now"},
	{[]string{"review"}, suggestLinks + ", rating >= 1 <= 5, comment, created_at = now"},
	{[]string{"category", "tag"}, "name!"},
	{[]string{"contact"}, "name!, email, phone, company"},
	{[]string{"lead", "deal", "opportunity"}, suggestLinks + ", title!, value >= 0, stage (New, Qualified, Won, Lost) = New"},
	{[]string{"ticket", "issue"}, "title!, description, " + suggestLinks + ", status (Open, In progress, Resolved, Closed) = Open, created_at = now, first_response_at"},
	{[]string{"priority"}, "name!, sla_hours >= 1"},
	// A charity's campaigns, donors and gifts.
	{[]string{"campaign", "appeal", "fundraiser"}, "name!, target:money >= 0, ends_on"},
	{[]string{"donor", "supporter"}, "name!, email, address, gift_aid_declared"},
	{[]string{"donation", "gift"}, suggestLinks + ", amount > 0, given_on = today, gift_aid_eligible, thanked"},
	{[]string{"pledge", "standing_order"}, suggestLinks + ", amount > 0, day_of_month >= 1 <= 28, active"},
	// A household's or a small business's money.
	{[]string{"account", "bank_account"}, "name!, kind (Current, Savings, Credit card) = Current, opening_balance"},
	{[]string{"bill", "subscription_bill"}, "name!, amount > 0, " + suggestLinks + ", last_paid, every_months >= 1 = 1"},
	{[]string{"transaction", "entry"}, "description!, amount > 0, direction (In, Out) = Out, occurred_on = today, " + suggestLinks},
	// People's time: leave, timesheets, rotas and skills.
	{[]string{"leave_request", "leave", "absence", "time_off", "holiday_request"}, suggestLinks + ", starts_on, ends_on, type (Annual, Sick, Unpaid) = Annual, status (Requested, Approved, Declined) = Requested, note"},
	{[]string{"team", "department", "skill"}, "name!"},
	{[]string{"time_entry", "timesheet", "timesheet_entry"}, suggestLinks + ", description, starts_at, ends_at"},
	// Lending and hiring things out.
	{[]string{"loan", "lending", "checkout"}, suggestLinks + ", out_on = today, due_on, returned_on, notes"},
	{[]string{"hire", "rental"}, suggestLinks + ", out_on = today, days >= 1 = 1, returned_on, deposit_returned, notes"},
	// A sales pipeline and the companies in it.
	{[]string{"company", "organisation", "organization"}, "name!, industry, website"},
	{[]string{"activity", "follow_up", "followup"}, suggestLinks + ", kind (Call, Email, Meeting) = Call, due_on, done, notes"},
	// A school's courses, work and marks.
	{[]string{"course", "subject", "module"}, "title!, teacher"},
	{[]string{"assignment", "homework", "coursework"}, suggestLinks + ", title!, weight >= 0, due_on"},
	{[]string{"grade", "mark", "result", "submission"}, suggestLinks + ", score >= 0, submitted_on"},
	// Property: buildings, their units, tenants and repairs.
	{[]string{"property", "building"}, "name!, address, city"},
	{[]string{"unit", "flat", "apartment"}, suggestLinks + ", name!, bedrooms >= 0"},
	{[]string{"tenant", "lodger"}, "name!, " + suggestLinks + ", email, phone, lease_start, lease_end, rent >= 0, rent_day >= 1 <= 28 = 1"},
	{[]string{"request", "maintenance_request", "repair", "work_request"}, suggestLinks + ", title!, priority (Low, Normal, Urgent) = Normal, status (Open, Scheduled, Done) = Open, reported_on = today, due_on, hours >= 0, done_on"},
	{[]string{"contractor", "tradesperson", "tradesman", "plumber", "electrician"}, "name!, trade, hourly_rate >= 0, phone"},
	// A clinic's patients and practitioners.
	{[]string{"patient"}, "name!, phone, email, born_on"},
	{[]string{"practitioner", "doctor", "therapist", "dentist", "nurse", "physio"}, "name!, specialty, works_from, works_until"},
	// Trades: quotes, their lines and the jobs they become.
	{[]string{"quote", "estimate", "proposal"}, suggestLinks + ", title!, status (Draft, Sent, Accepted, Declined) = Draft, issued_on = today"},
	{[]string{"quote_item", "quote_line", "estimate_line", "estimate_item"}, suggestLinks + ", description!, quantity >= 1 = 1, unit_price >= 0"},
	{[]string{"job", "work_order"}, suggestLinks + ", title!, scheduled_on, status (Booked, In progress, Done, Invoiced) = Booked"},
	// Hiring: roles, candidates and their applications.
	{[]string{"role", "position", "vacancy"}, "title!, department, status (Open, On hold, Filled) = Open, opened_on = today"},
	{[]string{"candidate", "applicant"}, "name!, email, phone, source"},
	{[]string{"application"}, suggestLinks + ", stage (Applied, Screening, Interview, Offer, Hired, Rejected) = Applied, applied_on = today, stage_since = today"},
	// A café's tables, and a club's renewals.
	{[]string{"table", "dining_table"}, "label!, seats >= 1 = 2, area"},
	{[]string{"renewal", "subscription", "membership"}, suggestLinks + ", starts_on = today, ends_on"},
}

// suggestedContext are the lines a noun takes only beside an object it needs: a plan
// beside recipes is a meal plan.
var suggestedContext = []struct {
	nouns, needs []string
	fields       string
}{
	{[]string{"plan", "meal_plan", "menu", "planned_meal", "meal"}, []string{"recipe", "dish"}, "date, meal (Breakfast, Lunch, Dinner), " + suggestRef},
	{[]string{"enrolment", "enrollment"}, []string{"course", "class"}, suggestLinks + ", enrolled_on = today, status (Enrolled, Completed, Withdrawn) = Enrolled"},
	{[]string{"plan", "tier", "membership_plan"}, []string{"member", "subscriber"}, "name!, monthly_price >= 0"},
}

// SuggestFields is what a new object named name usually has in a project with
// objects, or nothing for a name it knows nothing of, or one already taken.
func SuggestFields(name string, objects []*dataobject.Object) []SuggestedField {
	key := suggestKey(name)
	if key == "" || slices.ContainsFunc(objects, func(o *dataobject.Object) bool { return singular(suggestKey(o.File)) == singular(key) }) {
		return nil
	}
	line, ok := suggestedContextLine(key, objects, false)
	if !ok {
		line, ok = suggestedVocabularyLine(key, false)
	}
	links := suggestedLinkObject(key, objects)
	if !ok && len(links) == 0 {
		line, ok = suggestedContextLine(key, objects, true)
	}
	if !ok && len(links) == 0 {
		line, ok = suggestedVocabularyLine(key, true)
	}
	var fields []SuggestedField
	add := func(field SuggestedField) {
		if field.Spec.Name == "" || strings.EqualFold(field.Spec.Name, "ID") || slices.ContainsFunc(fields, func(f SuggestedField) bool { return strings.EqualFold(f.Spec.Name, field.Spec.Name) }) {
			return
		}
		fields = append(fields, field)
	}
	if !ok {
		for _, link := range links {
			add(link)
		}
		return fields
	}
	for _, part := range splitSuggested(line) {
		switch {
		case part == suggestLinks:
			for _, link := range suggestedLinks(key, objects) {
				add(link)
			}
		case part == suggestRef:
			if target := suggestedNeeded(key, line, objects); target != nil {
				add(suggestedLink(target))
			}
		default:
			field, err := parseSuggestedField(part)
			if err == nil {
				add(field)
			}
		}
	}
	return fields
}

// SuggestedLine is fields as the --fields of wails3 edit data new reads them: names,
// types and required, without the settings that follow.
func SuggestedLine(fields []SuggestedField) string {
	parts := make([]string, len(fields))
	for i, field := range fields {
		parts[i] = field.Spec.Name + ":" + field.Spec.Type
		if field.Spec.Required {
			parts[i] += "!"
		}
	}
	return strings.Join(parts, ", ")
}

// SuggestedWords is fields as a person reads them: each name with what it may be.
func SuggestedWords(fields []SuggestedField) string {
	parts := make([]string, len(fields))
	for i, field := range fields {
		var extras []string
		if field.Settings.Choices != nil {
			extras = append(extras, strings.Join(*field.Settings.Choices, ", "))
		}
		if field.Settings.Default != nil {
			extras = append(extras, "starts as "+*field.Settings.Default)
		}
		for _, bound := range []struct {
			value *float64
			words string
		}{{field.Settings.Min, "at least "}, {field.Settings.ExclusiveMin, "more than "}, {field.Settings.Max, "at most "}} {
			if bound.value != nil {
				extras = append(extras, bound.words+strconv.FormatFloat(*bound.value, 'f', -1, 64))
			}
		}
		parts[i] = dataobject.Words(field.Spec.Name)
		if field.Link != "" {
			parts[i] += " (a " + dataobject.Words(field.Link) + ")"
		} else if len(extras) > 0 {
			parts[i] += " (" + strings.Join(extras, "; ") + ")"
		}
	}
	return strings.Join(parts, ", ")
}

// ApplySuggested gives the fields of an object made from fields the settings the
// suggestion carries.
func ApplySuggested(object *dataobject.Object, fields []SuggestedField) error {
	for _, field := range fields {
		if field.Settings.Empty() {
			continue
		}
		if err := ApplyFieldSettings(object, field.Spec.Name, field.Settings); err != nil {
			return fmt.Errorf("%s: %w", field.Spec.Name, err)
		}
	}
	return nil
}

// SuggestedSpecs are the fields to make.
func SuggestedSpecs(fields []SuggestedField) []FieldSpec {
	specs := make([]FieldSpec, len(fields))
	for i, field := range fields {
		specs[i] = field.Spec
	}
	return specs
}

// suggestKey is a name as the vocabulary spells its nouns: lower case, with
// underscores between words.
func suggestKey(name string) string {
	return strings.ReplaceAll(dataObjectFileName(name), "-", "_")
}

func dataObjectFileName(name string) string {
	var words []string
	var word strings.Builder
	runes := []rune(strings.TrimSpace(name))
	for i, r := range runes {
		switch {
		case r == ' ' || r == '-' || r == '_':
			if word.Len() > 0 {
				words, word = append(words, word.String()), strings.Builder{}
			}
		case r >= 'A' && r <= 'Z':
			if i > 0 && word.Len() > 0 && runes[i-1] >= 'a' && runes[i-1] <= 'z' {
				words, word = append(words, word.String()), strings.Builder{}
			}
			word.WriteRune(r + ('a' - 'A'))
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			word.WriteRune(r)
		}
	}
	if word.Len() > 0 {
		words = append(words, word.String())
	}
	return strings.Join(words, "-")
}

// singular is a noun's singular, by the endings English mostly uses.
func singular(word string) string {
	switch {
	case word == "people":
		return "person"
	case word == "staff" || strings.HasSuffix(word, "ss"):
		return word
	case strings.HasSuffix(word, "ies") && len(word) > 3:
		return word[:len(word)-3] + "y"
	case strings.HasSuffix(word, "sses"), strings.HasSuffix(word, "xes"), strings.HasSuffix(word, "ches"), strings.HasSuffix(word, "shes"):
		return word[:len(word)-2]
	case strings.HasSuffix(word, "s") && len(word) > 1:
		return word[:len(word)-1]
	}
	return word
}

// suggestCandidates are the nouns a key is looked up by: itself and its singular, or
// those of its last word.
func suggestCandidates(key string, lastWord bool) []string {
	if !lastWord {
		return []string{key, singular(key)}
	}
	at := strings.LastIndex(key, "_")
	if at <= 0 || at >= len(key)-1 {
		return nil
	}
	last := key[at+1:]
	return []string{last, singular(last)}
}

func suggestedVocabularyLine(key string, lastWord bool) (string, bool) {
	for _, candidate := range suggestCandidates(key, lastWord) {
		for _, entry := range suggestedVocabulary {
			if slices.Contains(entry.nouns, candidate) {
				return entry.fields, true
			}
		}
	}
	return "", false
}

func suggestedContextLine(key string, objects []*dataobject.Object, lastWord bool) (string, bool) {
	candidates := suggestCandidates(key, lastWord)
	for _, entry := range suggestedContext {
		if !slices.ContainsFunc(candidates, func(c string) bool { return slices.Contains(entry.nouns, c) }) {
			continue
		}
		for _, need := range entry.needs {
			if objectNamedLike(need, objects) != nil {
				return entry.fields, true
			}
		}
	}
	return "", false
}

// suggestedNeeded is the object a context line's @ref stands for.
func suggestedNeeded(key, line string, objects []*dataobject.Object) *dataobject.Object {
	for _, entry := range suggestedContext {
		if entry.fields != line {
			continue
		}
		for _, need := range entry.needs {
			if target := objectNamedLike(need, objects); target != nil {
				return target
			}
		}
	}
	return nil
}

// objectNamedLike is the object whose file, singular, is noun.
func objectNamedLike(noun string, objects []*dataobject.Object) *dataobject.Object {
	for _, object := range objects {
		if singular(suggestKey(object.File)) == noun {
			return object
		}
	}
	return nil
}

// suggestedLink is a field for target's record: named after it, of its key's type.
func suggestedLink(target *dataobject.Object) SuggestedField {
	name := dataobject.GoName(singular(suggestKey(target.File)))
	return SuggestedField{Spec: FieldSpec{Name: name, Type: target.Key().Type}, Link: target.File}
}

// SuggestedReference is the object, by its file, that a plain field of object holds a
// record of by its name, as a suggestion's holds names one: a booking's member field
// holds a member. The Data tab offers to make it a reference in one press. It is empty
// for a key, a field that references already, and a name no other object has.
func SuggestedReference(object *dataobject.Object, field dataobject.Field, objects []*dataobject.Object) string {
	if field.Key || field.References != "" {
		return ""
	}
	target := objectNamedLike(singular(suggestKey(field.Name)), objects)
	if target == nil || target.File == object.File {
		return ""
	}
	return target.File
}

// suggestedLinkObject is, for a key made of two objects' names, a field for each:
// recipe_ingredient, or bank_account_tag of a bank account and a tag.
func suggestedLinkObject(key string, objects []*dataobject.Object) []SuggestedField {
	parts := strings.Split(key, "_")
	if slices.Contains(parts, "") {
		return nil
	}
	for at := 1; at < len(parts); at++ {
		first := objectNamedLike(singular(strings.Join(parts[:at], "_")), objects)
		second := objectNamedLike(singular(strings.Join(parts[at:], "_")), objects)
		if first != nil && second != nil {
			return []SuggestedField{suggestedLink(first), suggestedLink(second)}
		}
	}
	return nil
}

// suggestedLinks are fields for up to three of the project's other objects: the ones
// that are things in their own right, not those that hold others' records (an order's
// lines) or that another object already holds a field for.
func suggestedLinks(owner string, objects []*dataobject.Object) []SuggestedField {
	held := map[string]bool{}
	holders := map[string]int{}
	for _, object := range objects {
		for _, field := range object.Fields {
			if target := objectNamedLike(strings.ToLower(field.ID), objects); target != nil && target != object {
				held[target.File] = true
				holders[object.File]++
			}
		}
	}
	var links []SuggestedField
	for _, object := range objects {
		if suggestKey(object.File) == owner || held[object.File] || holders[object.File] > 0 {
			continue
		}
		links = append(links, suggestedLink(object))
		if len(links) == 3 {
			break
		}
	}
	return links
}

// splitSuggested splits a vocabulary line at the commas between its fields, not those
// between a field's choices.
func splitSuggested(line string) []string {
	var parts []string
	depth, start := 0, 0
	for i, r := range line {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(line[start:i]))
				start = i + 1
			}
		}
	}
	return append(parts, strings.TrimSpace(line[start:]))
}

// parseSuggestedField reads one field of a vocabulary line.
func parseSuggestedField(text string) (SuggestedField, error) {
	var field SuggestedField
	rest := strings.TrimSpace(text)
	if open := strings.Index(rest, "("); open >= 0 {
		end := strings.Index(rest[open:], ")")
		if end < 0 {
			return field, fmt.Errorf("%q opens its choices and does not close them", text)
		}
		var choices []string
		for _, part := range strings.Split(rest[open+1:open+end], ",") {
			if part = strings.TrimSpace(part); part != "" {
				choices = append(choices, part)
			}
		}
		field.Settings.Choices = &choices
		rest = rest[:open] + rest[open+end+1:]
	}
	words := strings.Fields(rest)
	if len(words) == 0 {
		return field, fmt.Errorf("%q names no field", text)
	}
	spec, err := ParseFieldSpec(words[0])
	if err != nil {
		return field, err
	}
	if !strings.Contains(words[0], ":") {
		spec.Type = typeFromName(words[0])
	}
	field.Spec = spec
	for i := 1; i+1 < len(words); i += 2 {
		value := words[i+1]
		switch words[i] {
		case "=":
			field.Settings.Default = &value
		case ">=", ">", "<=", "<":
			number, err := strconv.ParseFloat(value, 64)
			if err != nil {
				return field, fmt.Errorf("%q: %s is not a number", text, value)
			}
			switch words[i] {
			case ">=":
				field.Settings.Min = &number
			case ">":
				field.Settings.ExclusiveMin = &number
			case "<=":
				field.Settings.Max = &number
			case "<":
				field.Settings.ExclusiveMax = &number
			}
		default:
			return field, fmt.Errorf("%q: %s is not a setting", text, words[i])
		}
	}
	return field, nil
}

// GuessedType is the type a field's name says it holds, as a suggestion gives it: the
// type a person most likely means when they name a field and give no type.
func GuessedType(name string) string { return typeFromName(name) }

// typeFromName is the type a field's name says it holds: a date or a moment, a time
// of day, money, a count, a number, yes or no, prose, or text. Money is what a name
// says unambiguously is money (an amount, a price, a fee, a balance, a rent), and a
// yes or no what reads as a question (is_, has_, eligible, thanked).
func typeFromName(name string) string {
	id := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(name), "!"))
	words := strings.Split(id, "_")
	last := words[len(words)-1]
	has := func(list ...string) bool { return slices.Contains(list, id) }
	ends := func(list ...string) bool { return len(words) > 1 && slices.Contains(list, last) }
	switch {
	case has("opens", "closes", "works_from", "works_until", "open_from", "open_until", "start_time", "end_time", "opening_time", "closing_time") || ends("time") && !has("time"):
		return dataobject.TypeTimeOfDay
	case strings.HasSuffix(id, "_on"), strings.HasSuffix(id, "_at"), has("date", "deadline", "birthday", "dob", "expires", "created", "updated", "starts", "ends", "close", "closing", "expected_close", "signed_up", "joined"),
		ends("date", "since", "start", "end", "for", "until") && !has("works_until", "open_until"), has("due_by", "return_by", "reply_by"),
		words[0] == "last" && len(words) > 1 && !ends("name"):
		return "time"
	case has("amount", "price", "cost", "fee", "total", "value", "worth", "budget", "balance", "rent", "deposit", "salary", "wage", "wages", "charge", "subtotal", "tax", "discount", "refund", "payment", "paid_amount", "revenue", "income", "expense", "spend"),
		ends("price", "cost", "fee", "amount", "budget", "balance", "rate", "total", "rent", "charge", "wage", "salary") && !has("tax_rate", "interest_rate", "rate"):
		return dataobject.TypeMoney
	case has("day_of_month", "day_of_week", "qty", "quantity", "capacity", "minutes", "rating", "reorder_level", "places", "seats", "hours", "days", "nights", "spaces", "slots", "needed", "allowance", "every", "year", "floor", "bedrooms", "bathrooms", "age", "rank", "stock", "units"),
		ends("count", "days", "hours", "minutes", "size", "level", "qty", "day", "months", "weeks", "seats", "places", "nights", "number") && !ends("phone") && last != "number",
		words[0] == "every" || words[0] == "number" && len(words) > 1,
		ends("id") && len(words) > 1:
		return "int"
	case has("score", "weight", "weighting", "points", "percent", "percentage", "ratio", "distance", "length", "width", "height", "temperature", "rate", "tax_rate", "interest_rate"):
		return "float64"
	case has("done", "paid", "active", "available", "attended", "archived", "confirmed", "approved", "verified", "thanked", "receipted", "matched", "returned", "completed", "cancelled", "enabled", "published", "favourite", "favorite", "billable", "taxable", "urgent", "pinned"),
		words[0] == "is" || words[0] == "has" || words[0] == "can" || words[0] == "needs",
		ends("eligible", "declared", "returned", "required", "enabled", "confirmed", "approved", "verified", "paid", "done", "sent", "received", "signed", "ticked"):
		return "bool"
	case has("body", "comment", "description", "notes"):
		return "text"
	}
	return "string"
}
