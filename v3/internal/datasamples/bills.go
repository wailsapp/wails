package datasamples

import (
	"math"
	"slices"
	"strings"
)

var

// billIntervals are how many months each of sampleBudgetBills comes
// round in.
billIntervals = map[string]sampleInterval{
	"Rent": {1, false}, "Electricity": {3, false}, "Internet": {1, false},
	"Phone": {1, false}, "Council tax": {1, false}, "Water": {6, false},
	"Streaming": {1, false}, "Gym membership": {1, false}, "Car insurance": {12, false},
	"Home insurance": {12, false}, "Mobile data": {1, false}, "Gas": {3, false},
}

var

// billAmounts are what each of sampleBudgetBills costs each time.
billAmounts = map[string]float64{
	"Rent": 1200, "Electricity": 180, "Internet": 35, "Phone": 25, "Council tax": 145,
	"Water": 210, "Streaming": 10.99, "Gym membership": 39, "Car insurance": 540,
	"Home insurance": 260, "Mobile data": 15, "Gas": 160,
}

var

// billKinds are the category of each of sampleBudgetBills, as
// sampleBudgetCats names them.
billKinds = map[string]string{
	"Rent": "Rent", "Electricity": "Utilities", "Internet": "Utilities", "Phone": "Utilities",
	"Council tax": "Utilities", "Water": "Utilities", "Streaming": "Entertainment", "Gym membership": "Health",
	"Car insurance": "Transport", "Home insurance": "Rent", "Mobile data": "Utilities", "Gas": "Utilities",
}

// settleSampleBillIntervals gives a budget's bills the intervals they keep,
// what they cost, the current account and their category.
func settleSampleBillIntervals(meaning sampleRow, table *DatabaseTable, rows []map[string]any, options map[string][]string) {
	if meaning.domain != sampleDomainBudget || !meaning.tableIs("bill", "subscription", "recurring") {
		return
	}
	isTitle := func(name string) bool {
		return sampleIsTitle(name) || sampleNameHas(name, "payee", "description", "what")
	}
	settleSampleIntervals(table, rows, unknownBills(table, rows, isTitle), isTitle) // unknown names monthly (linked_rows.go)
	var title, amount, account, category *DatabaseColumn
	for _, c := range table.Columns {
		if c == nil {
			continue
		}
		name := sampleSnake(c.Name)
		switch kind := NormalizeDatabaseType(c.Type); {
		case c.IsReference():
			switch {
			case account == nil && sampleNameHas(name, "account", "wallet"):
				account = c
			case category == nil && sampleNameHas(name, "category", "categories", "envelope"):
				category = c
			}
		case title == nil && kind == "text" && len(c.ChoiceList()) == 0 && isTitle(name):
			title = c
		case amount == nil && (kind == "integer" || kind == "real") && readsAsMoney(c.Name, true):
			amount = c
		}
	}
	if title == nil {
		return
	}
	for _, row := range rows {
		text, _ := row[title.Name].(string)
		name := strings.TrimRight(text, " 0123456789")
		cost, ok := billAmounts[name]
		if !ok {
			if account != nil && len(options[account.Name]) > 0 && name != "" {
				row[account.Name] = ParseSampleInput(account, options[account.Name][0]) // the current account too
			}
			continue
		}
		if amount != nil {
			if NormalizeDatabaseType(amount.Type) == "integer" {
				cost = math.Round(cost)
			}
			row[amount.Name] = fitSampleValue(amount, cost)
		}
		if account != nil && len(options[account.Name]) > 0 {
			row[account.Name] = ParseSampleInput(account, options[account.Name][0]) // the current account
		}
		if category != nil {
			if picks := options[category.Name]; len(picks) > 0 {
				pick := slices.Index(sampleBudgetCats, billKinds[name])
				if pick < 0 || pick >= len(picks) {
					pick = len(picks) - 1
				}
				row[category.Name] = ParseSampleInput(category, picks[pick])
			}
		}
	}
}
