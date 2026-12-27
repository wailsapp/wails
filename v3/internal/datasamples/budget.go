package datasamples

import (
	"math"
	"slices"
	"time"
)

var

// spendIn are the positions, in each twelve rows, of the salary In.
spendIn = []int{4, 10}

var

// spendAmounts are what each of sampleBudgetSpends costs, by position.
spendAmounts = []float64{64.20, 1200, 32.50, 74, 2400, 15, 18.40, 27.80, 38.50, 4.20, 2400, 52}

var

// spendDaysBack are how many days before today each row of a twelve
// is dated: the salary Ins oldest, so every Out follows the money it
// spends, as the samples' ledger check reads them in date order
// (checks.go).
spendDaysBack = []int{0, 1, 3, 4, 18, 5, 7, 8, 10, 12, 19, 13}

const

// salaryText names an In row when the table has a title.
salaryText = "Salary"

// settleSampleBudgetSpending makes a budget project's ledger with a
// category a household's month (see above).
func settleSampleBudgetSpending(meaning sampleRow, table *DatabaseTable, rows []map[string]any, start int, options map[string][]string) {
	if meaning.domain != sampleDomainBudget {
		return
	}
	l := sampleLedgerOf(table, options)
	if l == nil || l.direction == nil || l.date == nil || !l.money {
		return
	}
	var category, title *DatabaseColumn
	for _, c := range table.Columns {
		if c == nil || c == l.item {
			continue
		}
		name := sampleSnake(c.Name)
		switch {
		case category == nil && c.IsReference() && sampleNameHas(name, "category", "categories", "envelope", "budget"):
			category = c
		case title == nil && NormalizeDatabaseType(c.Type) == "text" && len(c.ChoiceList()) == 0 && (sampleIsTitle(name) || sampleNameHas(name, "description", "memo", "payee", "what", "details")):
			title = c
		}
	}
	categories := []string(nil)
	if category != nil {
		categories = options[category.Name]
	}
	// Without categories the ledger is still a household's month:
	// the salary in and the spending out of the current account, this month.
	accounts := options[l.item.Name]
	today := sampleToday()
	for position, row := range rows {
		index := start + position
		at := index % len(spendAmounts)
		in := slices.Contains(spendIn, at)
		if len(accounts) > 0 {
			row[l.item.Name] = ParseSampleInput(l.item, accounts[0]) // the current account
		}
		amount := spendAmounts[at]
		if NormalizeDatabaseType(l.qty.Type) == "integer" {
			amount = math.Round(amount)
		}
		l.write(row, in, l.fit(amount))
		switch {
		case len(categories) == 0:
		case in && !category.Required:
			delete(row, category.Name) // a salary is no spending
		default:
			kind := sampleBudgetKinds[at]
			pick := slices.Index(sampleBudgetCats, kind)
			if pick < 0 || pick >= len(categories) {
				pick = len(categories) - 1 // the last of fewer categories: Eating out for the cinema
			}
			row[category.Name] = ParseSampleInput(category, categories[pick])
		}
		if title != nil {
			if text, _ := row[title.Name].(string); in && slices.Contains(sampleBudgetSpends, text) {
				row[title.Name] = salaryText
			}
		}
		back := spendDaysBack[at]
		switch {
		case index >= len(spendDaysBack):
			back += 31 * (index / len(spendDaysBack)) // a month back for each twelve
		case in && at == spendIn[0]:
			back = today.Day() - 1 // this month's salary, on the 1st
		case in:
			back = today.Day() // last month's, on its last day
		default:
			back = min(back, max(today.Day()-2, 0)) // this month, after its salary
		}
		day := today.AddDate(0, 0, -back)
		if NormalizeDatabaseType(l.date.Type) == "datetime" {
			row[l.date.Name] = StoredDateTime(sampleTimeOn(day, ruleNow(), index))
		} else {
			row[l.date.Name] = day.Format(time.DateOnly)
		}
	}
}
