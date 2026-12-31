package datasamples

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

const

// MaxSampleRows is the most sample rows a table shows; Validate warns above it.
MaxSampleRows = 200

const

// MaxGeneratedSampleRows bounds GenerateSampleRows.
MaxGeneratedSampleRows = 50

// sampleRowKey finds the key a row uses for a column: the exact name, or a
// case-insensitive match for hand-written files.
func sampleRowKey(row map[string]any, column string) (string, bool) {
	if _, ok := row[column]; ok {
		return column, true
	}
	for key := range row {
		if strings.EqualFold(key, column) {
			return key, true
		}
	}
	return "", false
}

// sampleRowValue returns a row's value for a column, nil when absent.
func sampleRowValue(row map[string]any, column string) any {
	if key, ok := sampleRowKey(row, column); ok {
		return row[key]
	}
	return nil
}

// sampleNumber reads a JSON number in any of the forms decoding produces.
func sampleNumber(value any) (float64, bool) {
	switch v := value.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case json.Number:
		f, err := v.Float64()
		return f, err == nil
	}
	return 0, false
}

// sampleOrdinal is id, a reference's value counted from 1, as an int. It
// is false for a value below 1, one that isn't a number, and one an int
// can't hold on every platform, since converting that to an int gives an
// index anywhere.
func sampleOrdinal(id float64) (int, bool) {
	if !(id >= 1 && id < math.MaxInt32+1) {
		return 0, false
	}
	whole := int64(id)
	if whole > math.MaxInt32 { // never, after the check above; it bounds the conversion for code scanning
		return 0, false
	}
	return int(whole), true
}

// sampleRowIndex is the index, in a list of n rows, of the row that id (a
// reference's value, counted from 1) names: false when it names none.
func sampleRowIndex(id float64, n int) (int, bool) {
	k, ok := sampleOrdinal(id)
	if !ok || k > n {
		return 0, false
	}
	return k - 1, true
}

// NormalizeSampleValue converts decoder-specific values (json.Number, Go
// integers) to the float64, string, bool, nil, map and slice values a
// project file round trip produces, so stored rows compare equal.
func NormalizeSampleValue(value any) any {
	switch v := value.(type) {
	case json.Number, int, int64, float32:
		f, _ := sampleNumber(v)
		return f
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			out[key] = NormalizeSampleValue(item)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = NormalizeSampleValue(item)
		}
		return out
	}
	return value
}

func describeSampleValue(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprint(value)
	}
	if len(data) > 40 {
		return string(data[:37]) + "…"
	}
	return string(data)
}

// SampleCellText is how a generated app's table cell shows value once it is
// stored in column: booleans read Yes or No, numbers use their shortest
// form, JSON values are compact JSON.
func SampleCellText(column *DatabaseColumn, value any) string {
	if value == nil {
		return ""
	}
	columnType := ""
	if column != nil {
		columnType = NormalizeDatabaseType(column.Type)
	}
	if columnType == "boolean" {
		switch v := value.(type) {
		case bool:
			if v {
				return "Yes"
			}
			return "No"
		case string:
			if v == "1" || strings.EqualFold(v, "true") {
				return "Yes"
			}
			return "No"
		}
		if number, ok := sampleNumber(value); ok {
			if number != 0 {
				return "Yes"
			}
			return "No"
		}
	}
	if text, ok := sampleTimeCellText(columnType, value); ok {
		return text // 9:30 as 09:30 (clock_alternatives.go)
	}
	switch v := value.(type) {
	case string:
		return v
	case bool:
		return strconv.FormatBool(v)
	}
	if number, ok := sampleNumber(value); ok {
		if columnType == "integer" && number == math.Trunc(number) && math.Abs(number) < 1<<53 {
			return strconv.FormatInt(int64(number), 10)
		}
		return strconv.FormatFloat(number, 'g', -1, 64)
	}
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprint(value)
	}
	return string(data)
}

// ParseSampleInput turns text typed into the Database tab's sample grid into
// a value for column: numbers for integer and real columns, a boolean for
// boolean columns, any JSON value for json columns, otherwise the text.
// Empty text clears the cell. Text that doesn't parse is kept as text, so
// Validate can say what is wrong instead of the keystroke being lost.
func ParseSampleInput(column *DatabaseColumn, text string) any {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return nil
	}
	switch NormalizeDatabaseType(column.Type) {
	case "integer", ColumnTypeReference:
		if number, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
			return float64(number)
		}
	case "real":
		if number, err := strconv.ParseFloat(trimmed, 64); err == nil && !math.IsInf(number, 0) && !math.IsNaN(number) {
			return number
		}
	case "boolean":
		switch strings.ToLower(trimmed) {
		case "true", "yes", "1":
			return true
		case "false", "no", "0":
			return false
		}
	case "json":
		var value any
		if err := json.Unmarshal([]byte(trimmed), &value); err == nil {
			return value
		}
	case ColumnTypeTime:
		if clock, ok := formTimeValue(trimmed); ok { // 9:30 is stored 09:30 (time_of_day.go)
			return clock
		}
	}
	return text
}

var (
	sampleFirstNames = []string{"Ada", "Grace", "Alan", "Katherine", "Linus", "Margaret", "Dennis", "Barbara", "Ken", "Frances", "Tim", "Radia"}
)

var (
	sampleLastNames = []string{"Lovelace", "Hopper", "Turing", "Johnson", "Torvalds", "Hamilton", "Ritchie", "Liskov", "Thompson", "Allen", "Berners-Lee", "Perlman"}
)

var (
	sampleTitles = []string{"Plan the launch", "Review the design", "Write release notes", "Fix the login bug", "Call the printer", "Book team lunch", "Update the roadmap", "Prepare the demo", "Renew the domain", "Back up the laptop"}
)

var (
	sampleSentences = []string{"Short and to the point.", "Needs a second look before Friday.", "Waiting on feedback from the team.", "Ready to ship once tests pass.", "Discussed in Monday's meeting.", "Low priority, but nice to have."}
)

var (
	sampleStatuses = []string{"Open", "In progress", "Done", "Blocked"}
)

var (
	samplePriorities = []string{"Low", "Medium", "High"}
)

var (
	sampleRoles = []string{"Engineer", "Designer", "Manager", "Analyst", "Support"}
)

var (
	sampleCategories = []string{"Work", "Home", "Errands", "Ideas", "Health"}
)

var (
	sampleCompanies = []string{"Acme Ltd", "Globex", "Initech", "Umbrella Co", "Hooli", "Stark Industries"}
)

var (
	sampleCities = []string{"Sydney", "London", "Toronto", "Berlin", "Tokyo", "Nairobi", "Lima"}
)

var (
	sampleCountries = []string{"Australia", "United Kingdom", "Canada", "Germany", "Japan", "Kenya", "Peru"}
)

var (
	sampleStreets = []string{"12 High Street", "4 Station Road", "88 Park Lane", "7 Mill Road", "31 Church Street"}
)

var (
	sampleColours = []string{"Red", "Green", "Blue", "Orange", "Purple", "Teal"}
)

func sampleNameHas(name string, words ...string) bool {
	for _, word := range words {
		if name == word || strings.HasPrefix(name, word+"_") || strings.HasSuffix(name, "_"+word) || strings.Contains(name, "_"+word+"_") {
			return true
		}
	}
	return false
}

func samplePick(list []string, column string, index int) string {
	h := fnv.New32a()
	h.Write([]byte(strings.ToLower(column)))
	offset := int(h.Sum32() % uint32(len(list)))
	value := list[(index+offset)%len(list)]
	if index >= len(list) {
		value += " " + strconv.Itoa(index/len(list)+1)
	}
	return value
}

// sampleTextValue picks a plausible string for a text column from its name
// and what its table holds (meaning.go).
func sampleTextValue(row sampleRow, column string, index int) string {
	name := sampleSnake(column)
	n := index + 1
	if value, ok := row.roleTextValue(name, index); ok {
		return value // a hiring project's roles, a priority's levels (roles.go)
	}
	if value, ok := row.obeyTextValue(name, index); ok {
		return value // a quote's work and number, a job's work (obey.go)
	}
	if value, ok := row.clubTextValue(name, index); ok {
		return value // a club's tiers, a supplier's business (club.go)
	}
	if value, ok := row.kindTextValue(name, index); ok {
		return value
	}
	if value, ok := row.categoryValue(name, index); ok {
		return value // a few repeated values (realistic.go)
	}
	switch {
	case sampleNameHas(name, "email", "mail"):
		firsts, lasts := row.peopleNames(name) // staff and customers apart (everyday.go)
		first := strings.ToLower(firsts[index%len(firsts)])
		last := strings.ToLower(strings.ReplaceAll(lasts[index%len(lasts)], "-", ""))
		suffix := ""
		if index >= len(firsts) {
			suffix = strconv.Itoa(index/len(firsts) + 1)
		}
		return first + "." + last + suffix + "@example.com"
	case sampleNameHas(name, "first", "firstname", "given"):
		firsts, _ := row.peopleNames(name)
		return samplePick(firsts, column, index)
	case sampleNameHas(name, "last", "lastname", "surname", "family"):
		_, lasts := row.peopleNames(name)
		return samplePick(lasts, column, index)
	case sampleNameHas(name, "name", "fullname", "author", "owner", "assignee", "contact", "customer", "user", "person", "member"), samplePersonColumn(name):
		return sampleFullNameFrom(row.peopleNames(name))(index)
	case sampleNameHas(name, "title", "subject", "summary", "heading", "task", "label"):
		return samplePick(sampleTitles, column, index)
	case sampleNameHas(name, "description", "notes", "note", "body", "content", "comment", "message", "details", "text"):
		return samplePick(sampleSentences, column, index)
	case sampleNameHas(name, "phone", "mobile", "tel", "telephone"):
		return row.place().phone(n) // the project's country's (consistent.go)
	case sampleNameHas(name, "url", "website", "link", "homepage"):
		return fmt.Sprintf("https://example.com/page-%d", n)
	case sampleNameHas(name, "city", "town"):
		return samplePick(row.place().cities, column, index)
	case sampleNameHas(name, "country"):
		return row.place().country
	case sampleNameHas(name, "address", "street"):
		return leaseStreet(row.place().streets, column, index)
	case sampleNameHas(name, "role", "job", "position"):
		return samplePick(sampleRoles, column, index)
	case sampleNameHas(name, "company", "organisation", "organization", "org", "employer", "team"):
		return samplePick(sampleCompanies, column, index)
	case sampleNameHas(name, "colour", "color"):
		return samplePick(sampleColours, column, index)
	case sampleNameHas(name, "code", "sku", "ref", "reference"):
		return fmt.Sprintf("REF-%04d", 1000+n)
	}
	if value, ok := row.nounColumnValue(name, index); ok {
		return value // a room column holds rooms (everyday.go)
	}
	words := strings.Fields(strings.ReplaceAll(strings.TrimSpace(column), "_", " "))
	if len(words) == 0 {
		return "Value " + strconv.Itoa(n)
	}
	words[0] = strings.ToUpper(words[0][:1]) + words[0][1:]
	return strings.Join(words, " ") + " " + strconv.Itoa(n)
}

func sampleNumberValue(row sampleRow, column *DatabaseColumn, index int) float64 {
	name := sampleSnake(column.Name)
	n := float64(index + 1)
	integer := NormalizeDatabaseType(column.Type) == "integer"
	if value, ok := row.roleNumberValue(name, integer, index); ok {
		return value // salaries, SLA hours, a café table's seats (roles.go)
	}
	if value, ok := row.clubNumberValue(name, index); ok {
		return value // a club's tier's price (club.go)
	}
	if value, ok := row.numberValue(name, integer, index); ok {
		return value // rent, marks, weights (property.go)
	}
	if value, ok := row.kindNumberValue(name, integer, index); ok {
		return value
	}
	if value, ok := termsValue(column, name, index); ok {
		return value // payment terms in days, not money (linked_rows.go)
	}
	if value, ok := rateValue(name, integer, index); ok {
		return value // an hourly rate as money
	}
	if value, ok := hoursValue(name, integer, index); ok {
		return value // a day's work at most (invoices.go)
	}
	if value, ok := row.moneyValue(name, integer, index); ok {
		return value // a budget in hundreds, an opening balance (numbers.go)
	}
	if value, ok := targetMoney(column, name, integer, index); ok {
		return value // a target held as money, at a budget's scale (unbilled.go)
	}
	if value, ok := sampleLargeMoney(name, integer, index); ok {
		return value // realistic.go
	}
	switch {
	case sampleNameHas(name, "price", "amount", "cost", "total", "fee", "spent", "expense", "payment", "charge"):
		if integer {
			return float64(10 + (index*37)%190)
		}
		return math.Round((9.5+float64((index*37)%190)+0.25*float64(index%4))*100) / 100
	case sampleNameHas(name, "age"):
		return float64(24 + (index*7)%40)
	case sampleNameHas(name, "quantity", "qty", "count", "stock", "items"):
		return float64(1 + (index*3)%12)
	case sampleNameHas(name, "rating", "score", "stars"):
		return float64(1 + (index*2)%5)
	case sampleNameHas(name, "percent", "percentage", "progress"):
		return float64((index*23 + 10) % 101)
	case sampleNameHas(name, "year"):
		return float64(2020 + index%7)
	}
	if value, ok := defaultNumber(column, integer, index); ok {
		return value // around its default (numbers.go)
	}
	if integer {
		return n
	}
	return n * 1.5
}

func sampleBooleanValue(column string, index int) bool {
	h := fnv.New32a()
	h.Write([]byte(strings.ToLower(column)))
	return (index+int(h.Sum32()%3))%3 == 0
}

// generateSampleRowsIn is GenerateSampleRowsWithOptions reading context
// from the rest of the project, or nothing when it is nil.
func generateSampleRowsIn(context *sampleContext, table *DatabaseTable, start, count int, options map[string][]string) []map[string]any {
	if table == nil || count <= 0 {
		return nil
	}
	if count > MaxGeneratedSampleRows {
		count = MaxGeneratedSampleRows
	}
	start = max(start, 0)
	meaning := newSampleRowIn(table, options) // what the project is about (household.go)
	sense := newSampleSense(table, options)   // sense.go
	sense.context = context                   // an invoice's client's terms
	if sense.status != nil && len(sense.statusValues()) == 0 {
		sense.madeUp = madeUpStatus(meaning, sense.status) // Open, In progress, Done follow age too (school.go)
	}
	eventStart := sampleEventStart(table, options) // events.go
	aged := agedStatus(table, sense)               // statuses follow the rows' age (aged.go)
	plan := newPropertyPlan(meaning, table, sense) // marks, weights, leases, appointments (property.go)
	rows := make([]map[string]any, count)
	for position := range rows {
		index := start + position
		row := map[string]any{}
		for _, column := range table.Columns {
			if column == nil || strings.TrimSpace(column.Name) == "" {
				continue
			}
			var value any
			choices := options[column.Name]
			if declared := column.ChoiceList(); len(declared) > 0 {
				choices = declared // the column's own choices win (choices.go)
			}
			if len(choices) > 0 {
				pick := index % len(choices)
				if byDecision, ok := decisionPick(meaning, column, choices, index); ok {
					pick = byDecision // a quote's are mostly Accepted (obey.go)
				} else if column == aged {
					if byAge, ok := agedPick(choices, index); ok {
						pick = byAge // a January invoice isn't a Draft
					}
				}
				if column.IsReference() && len(column.ChoiceList()) == 0 {
					pick = sense.referencePick(column, index, len(choices)) // a few rows each
				}
				value = ParseSampleInput(column, choices[pick])
				if column.Unique {
					if text, ok := value.(string); ok && position > 0 && slices.ContainsFunc(rows[:position], func(previous map[string]any) bool { return previous[column.Name] == text }) {
						value = text + " " + strconv.Itoa(index+1)
					}
				}
				row[column.Name] = value
				continue
			}
			switch NormalizeDatabaseType(column.Type) {
			case "integer", "real":
				value = sampleNumberValue(meaning, column, index)
			case "boolean":
				value = sampleBooleanFor(column, index)
			case "date":
				value = sampleDateValue(meaning, index)
				if birthday, ok := sampleBirthday(column, index); ok {
					value = birthday // never today
				}
				if meaning.enrolColumn(sampleSnake(column.Name)) {
					value = enrolDate(index).Format(time.DateOnly) // across the school year (club.go)
				}
			case "datetime":
				value = sampleDateTimeValue(meaning, index)
				if birthday, ok := sampleBirthday(column, index); ok {
					value = birthday
				}
			case ColumnTypeTime:
				value = sampleTimeValue(column, index) // samples_time.go
			case ColumnTypeReference:
				// Without the referenced table's sample ids
				// (SampleColumnOptions), a required reference names row 1.
				if !column.Required {
					continue
				}
				value = float64(1)
			case "json":
				value = map[string]any{"id": float64(index + 1), "label": sampleTextValue(meaning, column.Name, index)}
			case "blob":
				if !column.Required {
					continue
				}
				value = "sample-" + strconv.Itoa(index+1)
			default:
				value = sampleTextValue(meaning, column.Name, index)
				if column == aged && len(sense.madeUp) > 0 {
					value = agedMadeUp(sense.madeUp, value.(string), index) // an old deal isn't a Lead
				}
			}
			if column.Unique {
				if text, ok := value.(string); ok && position > 0 && slices.ContainsFunc(rows[:position], func(previous map[string]any) bool { return previous[column.Name] == text }) {
					value = text + " " + strconv.Itoa(index+1)
				}
			}
			if text, ok := value.(string); ok && column.Unique && column.MaxLength != nil {
				// Cutting to the max length must not repeat an earlier
				// row's value (sample_unique_fit.go).
				previous := rows[:position]
				row[column.Name] = fitSampleText(column, text, func(candidate string) bool {
					return slices.ContainsFunc(previous, func(earlier map[string]any) bool { return earlier[column.Name] == candidate })
				})
				continue
			}
			row[column.Name] = fitSampleValue(column, value)
		}
		settleSampleEventStart(eventStart, row, index)         // before settle, so a range's end follows it
		plan.settleAppointmentStart(eventStart, row, index)    // some appointments are today (property.go)
		schoolSettleEventStatus(sense, eventStart, row, index) // next week's appointment isn't Completed (school.go)
		plan.settleEventStatus(eventStart, row, index)         // no one is a no-show before it starts
		settleVisit(meaning, sense, eventStart, row, index)    // yesterday's booking was kept (roles.go)
		sense.settle(row, index)
		settleImpliedOrder(sense, row)      // a Shipped order isn't delivered yet
		plan.settleRow(row)                 // 72 of 100 is 14 of 20
		settleStepDates(sense, table, row)  // a Draft isn't submitted yet (work_lines.go)
		settleUnscored(table, row)          // no mark for work not handed in (samples_unscored.go)
		settleLaterSteps(table, row, index) // a New ticket isn't answered yet (roles.go)
		rows[position] = row
	}
	workSettleWorkDates(sense, rows)                                 // done work dated back, nothing under way ahead (work_lines.go)
	settleSampleLedger(table, rows, start, options)                  // ledger.go
	settleSampleBudgetSpending(meaning, table, rows, start, options) // a household's month (budget.go)
	settleSampleLinkPairs(table, rows, options)                      // each pair once (household.go)
	settleSampleHomeTasks(meaning, table, rows, options)
	settleSampleHomeIntervals(meaning, table, rows)          // numbers.go
	settleSampleBillIntervals(meaning, table, rows, options) // bills.go
	settleSampleEndDates(sense, table, rows, start, options) // loans out two weeks, mostly back (linked_rows.go)
	settleImpliedAfterStart(sense, table, rows)              // never paid before it was issued (aged.go)
	plan.settleRows(rows, start)                             // a course's weights add up to 100; leases run months
	plan.settleOccupancy(rows, nil, options)                 // one tenant in a unit at a time (consistent.go)
	settleDueAfterOpened(sense, table, rows, start)          // never due before it was reported
	settleEndDates(sense, table, rows, start)                // an open campaign hasn't ended (unbilled.go)
	settleMenu(meaning, table, nil, rows, start, options)    // a Coffee is a Flat white (roles.go)
	settleCafeOrders(meaning, sense, table, rows, start)     // a café's orders are today's
	settleSampleKindNames(table, rows)                       // a Camera named as one
	return rows
}

// fitSampleValue keeps a made-up value inside its column's constraints
// (constraints.go), so generated rows don't warn: a number moves
// into the range and onto the step, text is cut to the max length.
func fitSampleValue(column *DatabaseColumn, value any) any {
	if problem, _ := column.ConstraintProblem(value); problem == "" {
		return value
	}
	switch v := value.(type) {
	case float64:
		return column.fitToConstraints(v)
	case string:
		if column.MaxLength != nil && *column.MaxLength > 0 {
			return strings.TrimSpace(string([]rune(v)[:*column.MaxLength]))
		}
	}
	return value
}
