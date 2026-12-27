package datasamples

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
)

const (
	sampleDomainHiring = "hiring"
	sampleDomainCafe   = "cafe"
)

// jobTitles and jobDepartments are a hiring project's roles
// and the departments they sit in, row by row.
var (

	// jobTitles and jobDepartments are a hiring project's roles
	// and the departments they sit in, row by row.
	jobTitles = []string{"Software engineer", "Product designer", "Account executive", "Marketing manager", "Data analyst", "Customer success manager", "Finance assistant", "Office manager", "Recruiter", "Frontend developer", "Sales development rep", "Content writer"}
)

var (
	jobDepartments = []string{"Engineering", "Design", "Sales", "Marketing", "Engineering", "Customer success", "Finance", "Operations", "People", "Engineering", "Sales", "Marketing"}
)

var (
	jobLocations = []string{"London", "Remote", "Manchester", "London", "Remote", "Bristol", "London", "Manchester", "Remote", "London", "Leeds", "Remote"}
)

// roleDepartments are what any department column repeats.
var (

	// roleDepartments are what any department column repeats.
	roleDepartments = []string{"Engineering", "Sales", "Marketing", "Operations", "Finance"}
)

// roleSalaries are a year's pay; hourlyWages an hour's.
var (

	// roleSalaries are a year's pay; hourlyWages an hour's.
	roleSalaries = []float64{32000, 45000, 28500, 52000, 38000, 61000, 41500, 74000, 35000, 48000, 56500, 85000}
)

var (
	hourlyWages = []float64{12.5, 14, 13.25, 16.75, 18.5, 12.75, 21, 15.5}
)

// rolePriorities and roleSeverities name a level table's rows, most
// pressing first; levelHours are their SLA hours, rising down them,
// a level's own however many rows there are.
var (

	// rolePriorities and roleSeverities name a level table's rows, most
	// pressing first; levelHours are their SLA hours, rising down them,
	// a level's own however many rows there are.
	rolePriorities = []string{"Urgent", "High", "Normal", "Low"}
)

var (
	roleSeverities = []string{"Critical", "Major", "Moderate", "Minor", "Cosmetic"}
)

var (
	levelHours = []float64{2, 4, 8, 24, 72}
)

var (
	levelDays = []float64{1, 2, 3, 5, 10}
)

// tableSeats are a café's tables' seats, partySizes its
// bookings' parties and cafeQuantities its order lines' counts.
var (

	// tableSeats are a café's tables' seats, partySizes its
	// bookings' parties and cafeQuantities its order lines' counts.
	tableSeats = []float64{2, 4, 2, 6, 4, 2, 8, 4, 2, 4, 6, 2}
)

var (
	partySizes = []float64{2, 4, 2, 3, 2, 6, 2, 4, 5, 2, 3, 2}
)

var (
	cafeQuantities = []float64{1, 2, 1, 3, 1, 2, 1, 1, 2, 1, 2, 1}
)

// answerDelays are how many minutes after it came in row index of
// a twelve-row cycle was first answered: some within an hour, some a
// day later, so against SLA hours of 2 to 24 some are late.
var (

	// answerDelays are how many minutes after it came in row index of
	// a twelve-row cycle was first answered: some within an hour, some a
	// day later, so against SLA hours of 2 to 24 some are late.
	answerDelays = []int{50, 290, 35, 380, 90, 1500, 25, 540, 140, 300, 20, 900}
)

// laterCounts are a later step's count on rows past the first.
var (

	// laterCounts are a later step's count on rows past the first.
	laterCounts = []float64{0, 1, 0, 0, 2, 0, 1, 0, 0, 3, 0, 1}
)

// orderDaysBack are how many days before today a café's order of a
// twelve-row cycle was placed: three today, then the week.
var (

	// orderDaysBack are how many days before today a café's order of a
	// twelve-row cycle was placed: three today, then the week.
	orderDaysBack = []int{0, 0, 0, 1, 1, 2, 3, 4, 5, 6, 6, 7}
)

type

// menuItem is a menu's dish or drink: its name, price and category.
menuItem struct {
	name     string
	price    float64
	category string
}

var

// menuGroups are a menu's items by the words a category column's
// value may read.
menuGroups = []struct {
	words []string
	items []menuItem
}{
	{[]string{"coffee", "coffees", "espresso", "hot drink", "hot drinks"}, []menuItem{{"Flat white", 3.4, "Coffee"}, {"Cappuccino", 3.5, "Coffee"}, {"Latte", 3.6, "Coffee"}, {"Americano", 3, "Coffee"}, {"Espresso", 2.6, "Coffee"}, {"Mocha", 3.8, "Coffee"}}},
	{[]string{"tea", "teas"}, []menuItem{{"English breakfast tea", 2.6, "Tea"}, {"Earl Grey", 2.8, "Tea"}, {"Green tea", 2.8, "Tea"}, {"Peppermint tea", 2.6, "Tea"}, {"Chai latte", 3.6, "Tea"}}},
	{[]string{"cake", "cakes", "bake", "bakes", "bakery", "pastry", "pastries", "dessert", "desserts", "sweet", "sweets", "treat", "treats", "pudding", "puddings"}, []menuItem{{"Carrot cake", 3.9, "Cakes"}, {"Chocolate brownie", 3.2, "Cakes"}, {"Croissant", 2.9, "Cakes"}, {"Lemon drizzle cake", 3.5, "Cakes"}, {"Scone with jam", 3.2, "Cakes"}, {"Pain au chocolat", 3.1, "Cakes"}}},
	{[]string{"soft drink", "soft drinks", "drink", "drinks", "cold drink", "cold drinks", "juice", "juices", "beverage", "beverages", "smoothie", "smoothies"}, []menuItem{{"Lemonade", 2.95, "Soft drinks"}, {"Orange juice", 3, "Soft drinks"}, {"Sparkling water", 2.2, "Soft drinks"}, {"Apple juice", 2.8, "Soft drinks"}, {"Cola", 2.5, "Soft drinks"}, {"Berry smoothie", 4.2, "Soft drinks"}}},
	{[]string{"breakfast", "brunch"}, []menuItem{{"Full breakfast", 11.5, "Breakfast"}, {"Eggs Benedict", 9.5, "Breakfast"}, {"Porridge", 4.5, "Breakfast"}, {"Granola bowl", 5.5, "Breakfast"}, {"Bacon roll", 4.8, "Breakfast"}}},
	{[]string{"lunch", "sandwich", "sandwiches", "salad", "salads", "light bites"}, []menuItem{{"Club sandwich", 8.9, "Lunch"}, {"Soup of the day", 6.5, "Lunch"}, {"Halloumi wrap", 8.2, "Lunch"}, {"Caesar salad", 8.5, "Lunch"}, {"Cheese toastie", 6.8, "Lunch"}}},
	{[]string{"main", "mains", "dinner", "entree", "entrees"}, []menuItem{{"Fish and chips", 13.5, "Mains"}, {"Mushroom risotto", 12.5, "Mains"}, {"Beef burger", 12, "Mains"}, {"Chicken curry", 11.5, "Mains"}, {"Lasagne", 11, "Mains"}}},
	{[]string{"side", "sides", "extra", "extras"}, []menuItem{{"Fries", 3.5, "Sides"}, {"Side salad", 3, "Sides"}, {"Garlic bread", 3.2, "Sides"}, {"Onion rings", 3.5, "Sides"}}},
	{[]string{"alcohol", "wine", "wines", "beer", "beers", "bar", "cocktail", "cocktails"}, []menuItem{{"House red", 6.5, "Wine"}, {"Pale ale", 5.8, "Beer"}, {"Prosecco", 7, "Wine"}, {"House white", 6.5, "Wine"}, {"Lager", 5.5, "Beer"}}},
	{[]string{"food", "hot food", "savoury", "savory", "meal", "meals", "snack", "snacks", "kitchen"}, []menuItem{{"Avocado toast", 8.5, "Food"}, {"Club sandwich", 8.9, "Food"}, {"Soup of the day", 6.5, "Food"}, {"Full breakfast", 11.5, "Food"}, {"Halloumi wrap", 8.2, "Food"}, {"Cheese toastie", 6.8, "Food"}}},
}

var

// menuDefault is a menu's items row by row when no category picks
// them.
menuDefault = []menuItem{{"Flat white", 3.4, "Coffee"}, {"English breakfast tea", 2.6, "Tea"}, {"Avocado toast", 8.5, "Food"}, {"Carrot cake", 3.9, "Cakes"}, {"Lemonade", 2.95, "Soft drinks"}, {"Cappuccino", 3.5, "Coffee"}, {"Croissant", 2.9, "Cakes"}, {"Club sandwich", 8.9, "Food"}, {"Latte", 3.6, "Coffee"}, {"Chocolate brownie", 3.2, "Cakes"}, {"Orange juice", 3, "Soft drinks"}, {"Soup of the day", 6.5, "Food"}}

// lastWord is the table's name's last word, singular: "role" for
// open_roles.
func (s sampleRow) lastWord() string {
	if len(s.words) == 0 {
		return ""
	}
	return sampleSingular(s.words[len(s.words)-1])
}

// jobRoles reports whether the table holds a hiring project's roles.
func (s sampleRow) jobRoles() bool {
	if s.domain != sampleDomainHiring && !s.tableIs("vacancy", "vacancies", "requisition") {
		return false
	}
	return slices.Contains([]string{"role", "position", "vacancy", "vacancies", "opening", "job", "requisition", "posting"}, s.lastWord())
}

// roleLevels are the names of a priorities' or severities' table's rows,
// or nil for another table.
func (s sampleRow) roleLevels() []string {
	word := s.lastWord()
	if word == "level" && len(s.words) > 1 {
		word = sampleSingular(s.words[len(s.words)-2])
	}
	switch word {
	case "priority", "urgency":
		return rolePriorities
	case "severity":
		return roleSeverities
	}
	return nil
}

// diningTables reports whether the table holds a café's tables.
func (s sampleRow) diningTables() bool {
	return s.domain == sampleDomainCafe && s.lastWord() == "table"
}

// roleMenu reports whether the table holds a menu's items.
func (s sampleRow) roleMenu() bool {
	return s.tableIs("menu") || s.domain == sampleDomainCafe && s.kind == sampleKindProduct
}

// roleTextValue is a text value round 4's tables give.
func (s sampleRow) roleTextValue(name string, index int) (string, bool) {
	switch {
	case s.jobRoles():
		switch {
		case sampleNameHas(name, "department", "dept", "team", "function", "division"):
			return jobDepartments[index%len(jobDepartments)], true
		case sampleNameHas(name, "location", "office", "city", "site", "where", "base"):
			return jobLocations[index%len(jobLocations)], true
		case sampleIsTitle(name) || sampleNameHas(name, "role", "position", "job"):
			return sampleIndexed(jobTitles, index), true
		}
	case s.roleLevels() != nil:
		if sampleIsTitle(name) || sampleNameHas(name, "level", "priority", "severity", "urgency") {
			return sampleIndexed(s.roleLevels(), index), true
		}
	case s.diningTables():
		if sampleNameHas(name, "label", "name", "title", "number", "table", "code") {
			return fmt.Sprintf("Table %d", index+1), true
		}
	}
	return "", false
}

// roleNumberValue is a number round 4 gives: a level's SLA hours, a
// café table's seats, a salary or an hourly wage.
func (s sampleRow) roleNumberValue(name string, integer bool, index int) (float64, bool) {
	pick := func(values []float64) (float64, bool) {
		value := values[index%len(values)]
		if integer {
			value = math.Round(value)
		}
		return value, true
	}
	switch {
	case s.roleLevels() != nil && sampleNameHas(name, "days"):
		return pick(levelDays[:len(s.roleLevels())])
	case s.roleLevels() != nil && sampleNameHas(name, "hours", "hour", "sla", "response", "resolution", "target"):
		return pick(levelHours[:len(s.roleLevels())])
	case s.diningTables() && sampleNameHas(name, "seats", "capacity", "covers", "places", "size", "seat"):
		return pick(tableSeats)
	case sampleNameHas(name, "salary", "salaries"),
		sampleNameHas(name, "wage", "wages") && !sampleNameHas(name, "hour", "hourly", "rate", "per"):
		value, ok := pick(roleSalaries)
		if sampleNameHas(name, "max", "upper", "top", "to") {
			value = math.Round(value*1.2/500) * 500 // a range's top is above its bottom
		}
		return value, ok
	case sampleNameHas(name, "wage", "wages"):
		return pick(hourlyWages)
	case s.domain == sampleDomainCafe && sampleNameHas(name, "qty", "quantity"):
		return pick(cafeQuantities) // two flat whites, not ten
	case s.domain == sampleDomainCafe && sampleNameHas(name, "party", "guests", "people", "covers", "pax", "diners"):
		return pick(partySizes)
	}
	return 0, false
}

// settleMenu names each row of a menu for its category, at its price:
// a Coffee row is a Flat white at £3.40, and no name repeats one of
// existing's or an earlier row's. A category column without choices takes
// the item's own.
func settleMenu(meaning sampleRow, table *DatabaseTable, existing, rows []map[string]any, start int, options map[string][]string) {
	if table == nil || !meaning.roleMenu() {
		return
	}
	var name, category, price *DatabaseColumn
	for _, c := range table.Columns {
		if c == nil || strings.TrimSpace(c.Name) == "" {
			continue
		}
		snake := sampleSnake(c.Name)
		choices := len(c.ChoiceList()) > 0 || len(options[c.Name]) > 0
		switch {
		case NormalizeDatabaseType(c.Type) == "text" && category == nil && (choices || sampleIsCategory(snake) || sampleNameHas(snake, "course")) && sampleNameHas(snake, "category", "type", "kind", "group", "section", "course", "menu"):
			category = c
		case NormalizeDatabaseType(c.Type) == "text" && name == nil && !choices && (sampleIsTitle(snake) || sampleNameHas(snake, "dish", "drink")):
			name = c
		case propertyNumeric(c) && price == nil && sampleNameHas(snake, "price", "cost", "amount"):
			price = c
		}
	}
	if name == nil {
		return
	}
	used := map[string]bool{}
	for _, row := range existing {
		if text, ok := row[name.Name].(string); ok {
			used[text] = true
		}
	}
	for position, row := range rows {
		index := start + position
		item := menuDefault[index%len(menuDefault)]
		var group []menuItem
		if category != nil {
			if value, ok := row[category.Name].(string); ok && (len(category.ChoiceList()) > 0 || len(options[category.Name]) > 0) {
				group = menuGroup(value)
			}
		}
		if len(group) > 0 {
			item = group[0]
			for _, candidate := range group {
				if !used[candidate.name] {
					item = candidate
					break
				}
			}
		}
		if len(group) == 0 {
			for step := 0; step < len(menuDefault) && used[item.name]; step++ {
				item = menuDefault[(index+step)%len(menuDefault)]
			}
		}
		text := item.name
		for n := 2; used[text]; n++ {
			text = fmt.Sprintf("%s %d", item.name, n)
		}
		used[text] = true
		row[name.Name] = fitSampleValue(name, text)
		if category != nil && len(group) == 0 && len(category.ChoiceList()) == 0 && len(options[category.Name]) == 0 {
			row[category.Name] = fitSampleValue(category, item.category)
		}
		if price != nil {
			value := item.price
			if NormalizeDatabaseType(price.Type) == "integer" {
				value = math.Round(value)
			}
			row[price.Name] = fitSampleValue(price, value)
		}
	}
}

// menuGroup is the menu items a category value reads as, or nil.
func menuGroup(value string) []menuItem {
	lower := strings.ToLower(strings.TrimSpace(value))
	for _, group := range menuGroups {
		if slices.Contains(group.words, lower) || slices.Contains(group.words, sampleSingular(lower)) {
			return group.items
		}
	}
	for _, group := range menuGroups {
		for _, word := range strings.Fields(lower) {
			if slices.Contains(group.words, word) {
				return group.items
			}
		}
	}
	return nil
}

// roleAppointment reports whether the table's rows are appointments,
// some today: interviews, and a café's bookings.
func roleAppointment(meaning sampleRow) bool {
	return meaning.tableIs("interview") || meaning.domain == sampleDomainCafe && meaning.tableIs("booking", "reservation")
}

// settleVisit gives an appointment that has happened a status that
// says so: a past row still at its first step is Completed (now and then
// a No-show), and one earlier today is under way (Seated, Arrived).
func settleVisit(meaning sampleRow, sense *sampleSense, start *DatabaseColumn, row map[string]any, index int) {
	if sense == nil || sense.status == nil || start == nil || !roleAppointment(meaning) {
		return
	}
	text, _ := row[start.Name].(string)
	at, ok := sampleParseDate(text)
	if !ok {
		return
	}
	choices := sense.statusValues()
	value, _ := row[sense.status.Name].(string)
	if first := roleFirstStep(sense.status, choices); first == "" || value != first {
		return
	}
	find := func(words []string) string {
		for _, choice := range choices {
			if slices.Contains(words, strings.ToLower(strings.TrimSpace(choice))) {
				return choice
			}
		}
		return ""
	}
	pick := ""
	switch {
	case linkedDay(at).Before(sampleToday()):
		pick = find(completionWords)
		if missed := find(noShowWords); missed != "" && index%4 == 2 || pick == "" {
			pick = missed
		}
	case NormalizeDatabaseType(start.Type) == "datetime" && !at.After(ruleNow()):
		pick = find(underWayWords)
	}
	if pick != "" {
		row[sense.status.Name] = ParseSampleInput(sense.status, pick)
	}
}

// roleFirstStep is the status a row starts at: the column's default when
// it is a choice, else its first choice.
func roleFirstStep(status *DatabaseColumn, choices []string) string {
	if status == nil || len(choices) == 0 {
		return ""
	}
	if value := strings.TrimSpace(status.Default); slices.Contains(choices, value) {
		return value
	}
	return choices[0]
}

// settleCafeOrders dates a café's orders today and this week, the
// newest still at its first step (Open) and the rest done (Paid), so
// today's takings have orders.
func settleCafeOrders(meaning sampleRow, sense *sampleSense, table *DatabaseTable, rows []map[string]any, start int) {
	if table == nil || meaning.domain != sampleDomainCafe || !meaning.tableIs("order") || meaning.tableIs("line", "item") {
		return
	}
	var stamp *DatabaseColumn
	for _, c := range table.Columns {
		if c != nil && dateDatabaseType(c.Type) && (sampleStampColumn(c) || sampleNameHas(sampleSnake(c.Name), "ordered", "placed")) {
			stamp = c
			break
		}
	}
	var status *DatabaseColumn
	var choices []string
	if sense != nil && sense.status != nil {
		status, choices = sense.status, sense.statusValues()
	}
	first := roleFirstStep(status, choices)
	done := ""
	for _, choice := range choices {
		if slices.Contains([]string{"paid", "closed", "completed", "complete", "served", "settled", "done"}, strings.ToLower(strings.TrimSpace(choice))) {
			done = choice
			break
		}
	}
	for position, row := range rows {
		index := start + position
		if stamp != nil {
			day := sampleToday().AddDate(0, 0, -(orderDaysBack[index%len(orderDaysBack)] + 7*(index/len(orderDaysBack))))
			if NormalizeDatabaseType(stamp.Type) == "date" {
				row[stamp.Name] = day.Format(time.DateOnly)
			} else {
				row[stamp.Name] = StoredDateTime(sampleTimeOn(day, ruleNow(), index))
			}
		}
		if status == nil || first == "" || done == "" {
			continue
		}
		pick := done
		if index == 0 {
			pick = first
		}
		row[status.Name] = ParseSampleInput(status, pick)
	}
}

var

// roleStepWords name a step a row reaches after it is made, in a stamp's
// or a count's name: first_response_at, reopened_count.
roleStepWords = []string{"response", "responded", "reply", "replied", "answer", "answered", "acknowledged", "acknowledgement", "acknowledgment", "triaged", "contacted"}

var

// countWords name a count of a later step: reopened_count,
// times_escalated.
countWords = []string{"count", "times", "num", "number"}

// laterStepStamp is laterStepColumn's stamp: a date or datetime, neither
// required nor defaulted, named for a later step.
func laterStepStamp(table *DatabaseTable, c *DatabaseColumn) bool {
	if table == nil || c == nil || c.Required || strings.TrimSpace(c.Default) != "" || len(c.ChoiceList()) > 0 || !dateDatabaseType(c.Type) {
		return false
	}
	status := obeyStatusColumn(table)
	if status == nil {
		return false
	}
	name := sampleSnake(c.Name)
	if sampleNameHas(name, sampleDueWords...) || sampleNameHas(name, "by", "target", "expected", "sla", "within", "limit") {
		return false // when the step is due, not when it was reached (response_due, reply_by)
	}
	if sampleNameHas(name, roleStepWords...) {
		return true
	}
	choices := status.ChoiceList()
	first := roleFirstStep(status, choices)
	for _, choice := range choices {
		if choice != first && workNames(name, sampleSnake(choice)) {
			return true
		}
	}
	return false
}

// laterStepCount is laterStepColumn's count: a number defaulting to 0
// named a count of something done (reopened_count, times_escalated).
func laterStepCount(table *DatabaseTable, c *DatabaseColumn) bool {
	if table == nil || c == nil || !propertyNumeric(c) || strings.TrimSpace(c.Default) != "0" || obeyStatusColumn(table) == nil {
		return false
	}
	words := strings.Split(sampleSnake(c.Name), "_")
	if !slices.ContainsFunc(words, func(word string) bool { return slices.Contains(countWords, word) }) {
		return false
	}
	return slices.ContainsFunc(words, func(word string) bool {
		return len(word) > 4 && strings.HasSuffix(word, "ed") || slices.Contains([]string{"reopen", "reopens", "escalation", "escalations", "reassignment", "reassignments"}, word)
	})
}

// settleLaterSteps leaves row index's later steps undone while it is
// at its first status, and otherwise stamps a later step's answer after
// the row came in, by a varied delay, never after now: a stamp named by
// a status choice is left to the status's own rules.
func settleLaterSteps(table *DatabaseTable, row map[string]any, index int) {
	status := obeyStatusColumn(table)
	if status == nil {
		return
	}
	value, _ := row[status.Name].(string)
	firstStep := value == roleFirstStep(status, status.ChoiceList())
	var made time.Time
	for _, c := range table.Columns {
		if c != nil && dateDatabaseType(c.Type) && sampleStampColumn(c) {
			text, _ := row[c.Name].(string)
			if at, ok := sampleParseDate(text); ok {
				made = at
				break
			}
		}
	}
	for _, c := range table.Columns {
		switch {
		case laterStepCount(table, c):
			if firstStep {
				row[c.Name] = float64(0)
			} else {
				row[c.Name] = fitSampleValue(c, laterCounts[index%len(laterCounts)])
			}
		case laterStepStamp(table, c) && sampleNameHas(sampleSnake(c.Name), roleStepWords...):
			if firstStep {
				delete(row, c.Name)
				continue
			}
			if made.IsZero() {
				continue
			}
			at := made.Add(time.Duration(answerDelays[index%len(answerDelays)]) * time.Minute)
			if now := ruleNow(); at.After(now) {
				at = now.Truncate(time.Minute)
			}
			if NormalizeDatabaseType(c.Type) == "date" {
				row[c.Name] = at.Format(time.DateOnly)
			} else {
				row[c.Name] = StoredDateTime(at)
			}
		}
	}
}

// settleStageReferences points each row of a later step's table (an
// interview, an offer) at a referenced row that has reached the step its
// table is named for (an application at Interview or after): an accepted
// offer at a row past the step (Hired) that no other accepted offer, of
// existing's or an earlier row, is on, a pending one at the step itself.
// A row whose reference has reached the step already keeps it.
func settleStageReferences(schema DatabaseSchema, table *DatabaseTable, existing, rows []map[string]any) {
	if table == nil || len(rows) == 0 {
		return
	}
	own := obeyStatusColumn(table)
	var ownChoices []string
	if own != nil {
		ownChoices = own.ChoiceList()
	}
	pending := roleFirstStep(own, ownChoices)
	accepted := ""
	for _, choice := range ownChoices {
		if outcomeRoles(choice)&outcomePositive != 0 {
			accepted = choice
			break
		}
	}
	// The reference and how far its rows got (offers.go).
	if s, ok := stageOf(schema, table); ok {
		ref, reached, atStep, past := s.ref, s.reached, s.atStep, s.past
		counts := map[string]int{}
		next := func(bucket string, ids []float64) float64 {
			id := ids[counts[bucket]%len(ids)]
			counts[bucket]++
			return id
		}
		taken := map[float64]bool{} // past rows an accepted offer is on
		for _, row := range existing {
			if own == nil || accepted == "" {
				break
			}
			if value, _ := row[own.Name].(string); value == accepted {
				id, _ := sampleNumber(row[ref.Name])
				taken[id] = true
			}
		}
		free := func() (float64, bool) {
			for _, id := range past {
				if !taken[id] {
					return id, true
				}
			}
			return 0, false
		}
		for _, row := range rows {
			value := ""
			if own != nil {
				value, _ = row[own.Name].(string)
			}
			current, _ := sampleNumber(row[ref.Name])
			id, hasFree := free()
			switch {
			case accepted != "" && value == accepted && slices.Contains(past, current) && !taken[current]:
				taken[current] = true // already on a hired row of its own
			case accepted != "" && value == accepted && hasFree:
				row[ref.Name], taken[id] = id, true // one accepted offer each
			case accepted != "" && value == accepted && pending != "":
				row[own.Name] = ParseSampleInput(own, pending) // nothing else hired to accept
				if len(atStep) > 0 {
					row[ref.Name] = next("at", atStep)
				} else {
					row[ref.Name] = next("reached", reached)
				}
			case own != nil && value == pending && len(atStep) > 0:
				if !slices.Contains(atStep, current) {
					row[ref.Name] = next("at", atStep)
				}
			case !slices.Contains(reached, current):
				row[ref.Name] = next("reached", reached)
			}
		}
	}
}

// settleSeats seats each booking's party at a table with room for it:
// a row of a table that references one with seats (capacity, covers) and
// has a party size points at a referenced row seating at least as many,
// its own if it does, else the next that does.
func settleSeats(schema DatabaseSchema, table *DatabaseTable, rows []map[string]any) {
	if table == nil {
		return
	}
	var party *DatabaseColumn
	for _, c := range table.Columns {
		if c != nil && propertyNumeric(c) && sampleNameHas(sampleSnake(c.Name), "party", "guests", "people", "covers", "pax", "diners", "group_size") {
			party = c
			break
		}
	}
	if party == nil {
		return
	}
	for _, ref := range table.Columns {
		if ref == nil || !ref.IsReference() {
			continue
		}
		target, ok := schema.ReferencedTable(ref)
		if !ok || target.Key() == table.Key() || len(target.SampleRows) == 0 {
			continue
		}
		var seats *DatabaseColumn
		for _, c := range target.Columns {
			if c != nil && propertyNumeric(c) && sampleNameHas(sampleSnake(c.Name), "seats", "capacity", "covers", "places", "seat") {
				seats = c
				break
			}
		}
		if seats == nil {
			continue
		}
		room := func(id int) float64 {
			if id < 1 || id > len(target.SampleRows) {
				return 0
			}
			n, _ := sampleNumber(target.SampleRows[id-1][seats.Name])
			return n
		}
		for _, row := range rows {
			size, ok := sampleNumber(row[party.Name])
			id, _ := sampleNumber(row[ref.Name])
			at, _ := sampleOrdinal(id) // 0, before the first row, for none
			if !ok || room(at) >= size {
				continue
			}
			for step := 1; step <= len(target.SampleRows); step++ {
				candidate := (at-1+step)%len(target.SampleRows) + 1
				if room(candidate) >= size {
					row[ref.Name] = float64(candidate)
					break
				}
			}
		}
		return
	}
}

func init() {
	sampleDomainWords[sampleDomainHiring] = []string{"recruitment", "recruiting", "recruiter", "hiring", "candidate", "applicant", "vacancy", "vacancies", "interview", "interviewer"}
	sampleDomainWords[sampleDomainCafe] = []string{"cafe", "café", "coffee", "restaurant", "bistro", "bakery", "diner", "menu", "brasserie", "takeaway", "tearoom", "canteen", "eatery"}
	sampleEventTableWords = append(sampleEventTableWords, "interview")
	samplePersonColumnWords = append(samplePersonColumnWords, "interviewer", "recruiter")
	for i, pool := range samplePeoplePools {
		if slices.Contains(pool.words, "agent") {
			samplePeoplePools[i].words = append(slices.Clone(pool.words), "interviewer", "recruiter")
		}
	}
	notYetWords = append(notYetWords, "seated")
	// A department column holds departments, not Work and Home.
	for i, list := range sampleCategoryLists {
		if slices.Contains(list.words, "department") {
			sampleCategoryLists = slices.Insert(sampleCategoryLists, i, struct {
				words  []string
				values []string
			}{[]string{"department", "dept", "division"}, roleDepartments})
			break
		}
	}
}
