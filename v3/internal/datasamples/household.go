package datasamples

import (
	"slices"
	"strings"
	"time"
)

const (
	sampleKindCourse sampleKind = "course"
	sampleKindShift  sampleKind = "shift"
	sampleKindLeave  sampleKind = "leave"
)

// The projects round 7 reads: what a project is about, when its rows need
// names of that world.
const (
	sampleDomainHome      = "home"
	sampleDomainVolunteer = "volunteer"
	sampleDomainBudget    = "budget"
)

const

// sampleDomainOption is the SampleColumnOptions key that carries what the
// project is about to the generator; no column can be named so.
sampleDomainOption = "\x00domain"

var (
	sampleCourseNames = []string{"Algebra", "Biology", "World history", "Creative writing", "Chemistry", "French", "Geography", "Physics", "Art and design", "Music", "Computer science", "English literature"}
)

var (
	sampleCourseAreas = []string{"Maths", "Science", "Humanities", "English", "Science", "Languages", "Humanities", "Science", "Arts", "Arts", "Computing", "English"}
)

var (
	sampleCourseRooms = []string{"Room 101", "Science lab", "Room 204", "Library", "Science lab", "Room 112", "Room 204", "Physics lab", "Art room", "Music room", "Computer lab", "Room 101"}
)

var (
	sampleVolunteerJob = []string{"Kitchen", "Front desk", "Driver", "Sorting", "Set-up", "Greeter", "Packing", "Clean-up", "Stock room", "Tea and coffee", "Deliveries", "Welcome table"}
)

var (
	sampleVolunteerAt = []string{"Community hall", "Food bank", "Food bank", "Warehouse", "Community hall", "Main entrance", "Warehouse", "Community hall", "Food bank", "Café", "Warehouse", "Main entrance"}
)

var (
	sampleHomeAssets = []string{"Boiler", "Car", "Gutters", "Smoke alarms", "Fridge", "Washing machine", "Lawn mower", "Dishwasher", "Water heater", "Roof", "Bike", "Chimney"}
)

var (
	sampleHomeAreas = []string{"Heating", "Vehicle", "Exterior", "Safety", "Kitchen", "Laundry", "Garden", "Kitchen", "Heating", "Exterior", "Vehicle", "Exterior"}
)

var (
	sampleHomePlaces = []string{"Utility room", "Driveway", "House", "Hallway", "Kitchen", "Utility room", "Garden shed", "Kitchen", "Loft", "House", "Garage", "Living room"}
)

var (
	sampleHomeTasks = []string{"Service boiler", "Check tyre pressure", "Clean gutters", "Test smoke alarms", "Defrost freezer", "Clean washer filter", "Sharpen mower blade", "Descale dishwasher", "Bleed radiators", "Inspect roof tiles", "Oil bike chain", "Sweep chimney"}
)

var (
	sampleHomeTaskKind = []string{"Servicing", "Safety", "Cleaning", "Safety", "Cleaning", "Cleaning", "Garden", "Cleaning", "Servicing", "Inspection", "Servicing", "Servicing"}
)

var (
	sampleLeaveTypes = []string{"Annual", "Sick", "Annual", "Parental", "Annual", "Unpaid", "Sick", "Annual", "Compassionate", "Annual", "Annual", "Sick"}
)

var (
	sampleLeaveReasons = []string{"Summer holiday", "Flu", "Long weekend", "New baby", "Family wedding", "Moving house", "Dentist", "Half term", "Funeral", "Ski trip", "Christmas break", "Back pain"}
)

var (
	sampleBudgetSpends = []string{"Weekly shop", "Rent", "Bus pass", "Electricity", "Pizza night", "Cinema", "Top-up shop", "Train to Leeds", "Water bill", "Coffee", "Concert tickets", "Petrol"}
)

var (
	sampleBudgetKinds = []string{"Groceries", "Rent", "Transport", "Utilities", "Eating out", "Entertainment", "Groceries", "Transport", "Utilities", "Eating out", "Entertainment", "Transport"}
)

var (
	sampleBudgetBills = []string{"Rent", "Electricity", "Internet", "Phone", "Council tax", "Water", "Streaming", "Gym membership", "Car insurance", "Home insurance", "Mobile data", "Gas"}
)

var (
	sampleBudgetCats = []string{"Groceries", "Rent", "Transport", "Utilities", "Eating out", "Entertainment", "Health", "Clothes", "Gifts", "Holidays", "Savings", "Other"}
)

var (
	sampleBudgetAccts = []string{"Current account", "Savings", "Credit card", "Cash", "Joint account", "Travel card", "ISA", "Business account", "Pension", "Gift card", "PayPal", "Emergency fund"}
)

var (
	sampleBudgetActKin = []string{"Current", "Savings", "Credit", "Cash", "Current", "Prepaid", "Savings", "Current", "Savings", "Prepaid", "Current", "Savings"}
)

var

// sampleDomainWords name what a project is about, in its name or its
// tables' names.
sampleDomainWords = map[string][]string{
	sampleDomainHome:      {"home", "house", "household", "chore", "appliance", "garden", "diy", "flat", "apartment"},
	sampleDomainVolunteer: {"volunteer", "volunteering", "charity", "foodbank"},
	sampleDomainBudget:    {"budget", "finance", "finances", "money", "spending", "saving", "savings"},
}

var

// sampleHomeRooms are rooms of a home: two among a column's choices make
// the project a home's.
sampleHomeRooms = []string{"kitchen", "bathroom", "garage", "garden", "bedroom", "living room", "hallway", "loft", "attic", "utility room", "lounge", "basement", "cellar"}

// sampleDomainOf is what p is about, read from its name and every table of
// schema (names, columns and choices): home, volunteer, budget, or "".
func sampleDomainOf(schema DatabaseSchema) string {
	return sampleDomainIn(schema.domain, schema.Tables)
}

// sampleTableDomain is what table alone says its project is about.
func sampleTableDomain(table *DatabaseTable) string {
	return sampleDomainIn("", []*DatabaseTable{table})
}

func sampleDomainIn(name string, tables []*DatabaseTable) string {
	words := sampleWords(name)
	accounts, spends, assets, recurring := false, false, false, false
	for _, table := range tables {
		if table == nil {
			continue
		}
		tableWords := sampleWords(firstNonEmpty(table.Key(), table.Name))
		words = append(words, tableWords...)
		for _, word := range tableWords {
			switch sampleSingular(word) {
			case "account":
				accounts = true
			case "asset", "appliance":
				assets = true
			}
		}
		if sampleTableKind(table) == sampleKindExpense {
			spends = true
		}
		every, last := false, false
		for _, column := range table.Columns {
			if column == nil {
				continue
			}
			column := sampleSnake(column.Name)
			every = every || sampleNameHas(column, "every", "interval", "frequency")
			last = last || sampleNameHas(column, "last")
		}
		recurring = recurring || every && last
		for _, column := range table.Columns {
			if column == nil {
				continue
			}
			rooms := 0
			for _, choice := range column.ChoiceList() {
				if slices.Contains(sampleHomeRooms, strings.ToLower(strings.TrimSpace(choice))) {
					rooms++
				}
			}
			if rooms >= 2 {
				return sampleDomainHome
			}
		}
	}
	for _, domain := range []string{sampleDomainProperty, sampleDomainHome, sampleDomainVolunteer, sampleDomainBudget, sampleDomainSchool, sampleDomainClinic, sampleDomainClub, sampleDomainHiring, sampleDomainCafe} { // a landlord's flats aren't a household's
		for _, word := range words {
			if slices.Contains(sampleDomainWords[domain], sampleSingular(word)) || slices.Contains(sampleDomainWords[domain], word) {
				return domain
			}
		}
	}
	switch {
	case assets && recurring && householdAssets(words, tables): // a home's things, not a factory's (numbers.go)
		return sampleDomainHome // assets and the tasks that keep them going
	case accounts && spends:
		return sampleDomainBudget
	}
	return ""
}

// newSampleRowIn is newSampleRow for a project about options' domain, or,
// without one, what table says.
func newSampleRowIn(table *DatabaseTable, options map[string][]string) sampleRow {
	row := newSampleRow(table)
	if domain := options[sampleDomainOption]; len(domain) > 0 {
		row.domain = domain[0]
	} else {
		row.domain = sampleTableDomain(table)
	}
	if table != nil {
		row.words = sampleWords(firstNonEmpty(table.Key(), table.Name))
	}
	if row.tableIs("leave", "absence") {
		row.kind = sampleKindLeave // leave_requests are leave, not tickets
	}
	if row.domain == sampleDomainSchool && row.kind == sampleKindClass {
		row.kind = sampleKindCourse // a school's classes are Algebra, not Spin (school.go)
	}
	return leaseRead(propertyRead(row, table), options) // repairs and units, the country (property.go, consistent.go)
}

// tableIs reports whether the table's name has one of words, singular.
func (s sampleRow) tableIs(words ...string) bool {
	for _, word := range s.words {
		if slices.Contains(words, sampleSingular(word)) || slices.Contains(words, word) {
			return true
		}
	}
	return false
}

// sampleRound7Titles is the row-naming list of the kinds round 7 adds.
func sampleRound7Titles(kind sampleKind) (titles, categories []string) {
	switch kind {
	case sampleKindCourse:
		return sampleCourseNames, sampleCourseAreas
	case sampleKindShift:
		return sampleVolunteerJob, nil
	case sampleKindLeave:
		return sampleLeaveReasons, sampleLeaveTypes
	}
	return nil, nil
}

// sampleIsTitle reports whether a column named name holds what a row is
// called, as kindTextValue reads it.
func sampleIsTitle(name string) bool {
	return sampleNameHas(name, "name", "title", "label", "product", "item", "summary", "subject", "heading") && !sampleNameHas(name, "first", "last", "user", "customer", "author", "owner", "contact", "person", "email")
}

// sampleIsCategory reports whether a column named name sorts rows into a
// few kinds.
func sampleIsCategory(name string) bool {
	return sampleNameHas(name, "category", "genre", "type", "kind", "group", "department", "section", "area")
}

// round7TextValue is a value only round 7's kinds and projects give.
func (s sampleRow) round7TextValue(name string, index int) (string, bool) {
	title, category := sampleIsTitle(name), sampleIsCategory(name)
	place := sampleNameHas(name, "room", "location", "venue", "where", "place", "site")
	switch {
	case s.kind == sampleKindCourse:
		switch {
		case place:
			return sampleIndexed(sampleCourseRooms, index), true
		case category && !sampleNameHas(name, "type", "kind"):
			return sampleCourseAreas[index%len(sampleCourseAreas)], true
		}
	case s.kind == sampleKindShift:
		switch {
		case title || sampleNameHas(name, "role", "position", "job", "duty", "task", "activity"):
			return sampleIndexed(sampleVolunteerJob, index), true
		case place:
			return sampleVolunteerAt[index%len(sampleVolunteerAt)], true
		}
	case s.kind == sampleKindLeave:
		switch {
		case sampleNameHas(name, "type", "kind", "category"):
			return sampleLeaveTypes[index%len(sampleLeaveTypes)], true
		case title || sampleNameHas(name, "reason", "note", "notes", "description", "details"):
			return sampleIndexed(sampleLeaveReasons, index), true
		}
	}
	switch s.domain {
	case sampleDomainVolunteer:
		if sampleNameHas(name, "role", "position") && s.kind != sampleKindProduct {
			return sampleVolunteerJob[index%len(sampleVolunteerJob)], true
		}
	case sampleDomainHome:
		switch {
		case s.kind == sampleKindProduct || s.tableIs("asset", "appliance", "fixture", "vehicle"):
			switch {
			case title:
				return sampleIndexed(sampleHomeAssets, index), true
			case place:
				return sampleHomePlaces[index%len(sampleHomePlaces)], true
			case category:
				return sampleHomeAreas[index%len(sampleHomeAreas)], true
			}
		case s.kind == sampleKindTask:
			switch {
			case title || sampleNameHas(name, "task", "job", "what"):
				return sampleIndexed(sampleHomeTasks, index), true
			case category:
				return sampleHomeTaskKind[index%len(sampleHomeTaskKind)], true
			}
		}
	case sampleDomainBudget:
		switch {
		case s.tableIs("account", "wallet"):
			switch {
			case title:
				return sampleIndexed(sampleBudgetAccts, index), true
			case category:
				return sampleBudgetActKin[index%len(sampleBudgetActKin)], true
			}
		case s.tableIs("category", "categories", "budget"):
			if title {
				return sampleIndexed(sampleBudgetCats, index), true
			}
		case s.tableIs("bill", "subscription", "recurring"):
			switch {
			case title || sampleNameHas(name, "payee", "description", "what"):
				return sampleIndexed(sampleBudgetBills, index), true
			case category:
				return sampleBudgetKinds[index%len(sampleBudgetKinds)], true
			}
		case s.kind == sampleKindExpense:
			switch {
			case title || sampleNameHas(name, "description", "memo", "merchant", "payee", "what", "details"):
				return sampleIndexed(sampleBudgetSpends, index), true
			case category:
				return sampleBudgetKinds[index%len(sampleBudgetKinds)], true
			case sampleNameHas(name, "account"):
				return sampleBudgetAccts[index%4], true
			}
		}
	}
	return "", false
}

var

// sampleBirthdayWords name the day someone was born.
sampleBirthdayWords = []string{"birthday", "birth", "born", "dob", "birthdate"}

// sampleBirthday is row index's birthday when column is one: 22 to 61
// years ago, on a day that isn't today's (a birthday was today, as
// dates fall in the weeks up to today, the newest first). ok is false for
// any other column.
func sampleBirthday(column *DatabaseColumn, index int) (any, bool) {
	if column == nil || !sampleNameHas(sampleSnake(column.Name), sampleBirthdayWords...) {
		return nil, false
	}
	day := sampleToday().AddDate(-(22 + (index*7)%40), 0, -(11 + (index*53)%300))
	if NormalizeDatabaseType(column.Type) == "datetime" {
		return sampleStoredDateTime(day), true
	}
	return day.Format(time.DateOnly), true
}

// settleSampleLinkPairs makes a link table's generated rows pair each two
// rows once (a recipe listed Milk twice): a row that repeats an
// earlier row's references refers instead, by its last reference, then the
// one before, to the row of options' choices the rows refer to least
// (the first of those) that makes a new pair. A table whose rows have a
// text of their own, a task of a project for an assignee, isn't a link:
// two of its rows may share both.
func settleSampleLinkPairs(table *DatabaseTable, rows []map[string]any, options map[string][]string) {
	if !IsLinkTable(table) || len(rows) < 2 || moneyRecord(table) {
		return // a budget's transactions name an account and a category again and again
	}
	for _, column := range table.Columns {
		if column != nil && NormalizeDatabaseType(column.Type) == "text" && len(column.ChoiceList()) == 0 {
			return
		}
	}
	references := tableReferenceColumns(table)
	pairKey := func(row map[string]any) string {
		parts := make([]string, len(references))
		for i, column := range references {
			parts[i] = SampleCellText(column, sampleRowValue(row, column.Name))
		}
		return strings.Join(parts, "\x00")
	}
	// uses counts the rows referring to each value, by reference.
	uses := make([]map[string]int, len(references))
	for i, column := range references {
		uses[i] = map[string]int{}
		for _, row := range rows {
			uses[i][SampleCellText(column, sampleRowValue(row, column.Name))]++
		}
	}
	seen := map[string]bool{}
	for _, row := range rows {
		key := pairKey(row)
		if !seen[key] {
			seen[key] = true
			continue
		}
	retry:
		for i := len(references) - 1; i >= 0; i-- {
			column := references[i]
			was := row[column.Name]
			wasText := SampleCellText(column, was)
			choices := slices.Clone(options[column.Name])
			slices.SortStableFunc(choices, func(a, b string) int { return uses[i][a] - uses[i][b] })
			for _, choice := range choices {
				row[column.Name] = ParseSampleInput(column, choice)
				if next := pairKey(row); !seen[next] {
					seen[next] = true
					uses[i][wasText]--
					uses[i][choice]++
					break retry
				}
			}
			row[column.Name] = was
		}
	}
}

const

// sampleNamesOption is the SampleColumnOptions key, after which a reference
// column's name, that carries the names of the rows it can refer to.
sampleNamesOption = "\x00names:"

// sampleDomainOptions adds what p is about to table's options, for the
// generator, and in a home the names of the assets its references pick.
func sampleDomainOptions(schema DatabaseSchema, table *DatabaseTable, options map[string][]string) map[string][]string {
	domain := sampleDomainOf(schema)
	if domain == "" {
		return options
	}
	if options == nil {
		options = map[string][]string{}
	}
	options[sampleDomainOption] = []string{domain}
	if domain != sampleDomainHome {
		return options
	}
	for _, column := range table.Columns {
		target, ok := schema.ReferencedTable(column)
		if column == nil || !column.IsReference() || !ok || len(target.SampleRows) == 0 {
			continue
		}
		var named *DatabaseColumn
		for _, c := range target.Columns {
			if c != nil && NormalizeDatabaseType(c.Type) == "text" && len(c.ChoiceList()) == 0 {
				named = c
				break
			}
		}
		if named == nil {
			continue
		}
		names := make([]string, len(target.SampleRows))
		for i, row := range target.SampleRows {
			names[i], _ = sampleRowValue(row, named.Name).(string)
		}
		options[sampleNamesOption+column.Name] = names
	}
	return options
}

var

// sampleHomeAssetTasks are what keeps each of sampleHomeAssets going.
sampleHomeAssetTasks = [][]string{
	{"Service boiler", "Bleed radiators"},
	{"Check tyre pressure", "Book car service"},
	{"Clean gutters", "Check downpipes"},
	{"Test smoke alarms", "Replace alarm batteries"},
	{"Defrost freezer", "Clean fridge coils"},
	{"Clean washer filter", "Run a hot wash"},
	{"Sharpen mower blade", "Change mower oil"},
	{"Clean dishwasher filter", "Descale dishwasher"},
	{"Flush water heater", "Check heater valve"},
	{"Inspect roof tiles", "Clear moss from roof"},
	{"Oil bike chain", "Pump bike tyres"},
	{"Sweep chimney", "Check chimney cowl"},
}

// settleSampleHomeTasks names a home's tasks after the assets they keep
// going: a task of the Boiler is Service boiler, not Clean gutters. Only a
// task whose asset is one of sampleHomeAssets, by the names options carry,
// is renamed.
func settleSampleHomeTasks(meaning sampleRow, table *DatabaseTable, rows []map[string]any, options map[string][]string) {
	if meaning.domain != sampleDomainHome || meaning.kind != sampleKindTask {
		return
	}
	var title *DatabaseColumn
	for _, c := range table.Columns {
		if c != nil && NormalizeDatabaseType(c.Type) == "text" && len(c.ChoiceList()) == 0 && len(options[c.Name]) == 0 && (sampleIsTitle(sampleSnake(c.Name)) || sampleNameHas(sampleSnake(c.Name), "task")) {
			title = c
			break
		}
	}
	if title == nil {
		return
	}
	for _, column := range table.Columns {
		names := options[sampleNamesOption+column.Name]
		if column == nil || len(names) == 0 {
			continue
		}
		seen := map[int]int{}
		for _, row := range rows {
			id, ok := sampleNumber(sampleRowValue(row, column.Name))
			k, named := sampleRowIndex(id, len(names))
			if !ok || !named {
				continue
			}
			asset := slices.IndexFunc(sampleHomeAssets, func(a string) bool { return strings.EqualFold(a, strings.TrimSpace(names[k])) })
			if asset < 0 {
				continue
			}
			row[title.Name] = sampleIndexed(sampleHomeAssetTasks[asset], seen[asset])
			seen[asset]++
		}
		return
	}
}

func init() {
	sampleKindWords = append(sampleKindWords,
		struct {
			kind  sampleKind
			words []string
		}{sampleKindCourse, []string{"course", "lesson", "module", "subject", "lecture", "seminar"}},
		struct {
			kind  sampleKind
			words []string
		}{sampleKindShift, []string{"shift", "duty", "duties", "rota"}},
		struct {
			kind  sampleKind
			words []string
		}{sampleKindLeave, []string{"leave", "absence", "vacation", "pto"}},
	)
}
