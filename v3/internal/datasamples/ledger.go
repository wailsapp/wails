package datasamples

import (
	"slices"
	"strings"
	"time"
)

var (
	sampleLedgerInWords = []string{"in", "received", "receive", "receipt", "credit", "credited", "added", "add", "purchase", "purchased", "restock", "restocked", "incoming", "inbound", "deposit", "increase", "top up", "top-up", "returned"}
)

var (
	sampleLedgerOutWords = []string{"out", "sold", "sale", "sell", "debit", "debited", "removed", "remove", "outgoing", "outbound", "withdrawal", "withdraw", "decrease", "dispatched", "dispatch", "issued", "used", "consumed", "shipped", "write-off", "written off", "lost", "damaged"}
)

var

// sampleLedgerTableWords name a table of ledger entries, whose quantity may
// be signed when it has no direction column.
sampleLedgerTableWords = []string{"movement", "adjustment", "ledger", "transaction", "entry", "entries", "transfer", "stock", "inventory"}

var

// sampleLedgerQuantityWords name a ledger's quantity column.
sampleLedgerQuantityWords = []string{"qty", "quantity", "units", "amount", "count", "change", "delta"}

var

// sampleLedgerMoneyWords name a quantity that is money, so it is larger.
sampleLedgerMoneyWords = []string{"amount", "value", "total", "price", "cost", "sum"}

var (
	sampleLedgerInQty = []float64{40, 25, 30, 50, 20, 35, 45, 28}
)

var (
	sampleLedgerOutQty = []float64{12, 8, 15, 5, 10, 6, 14, 9}
)

var

// sampleLedgerDayOffsets are how many days before today each row of a
// twelve-row cycle is dated: pairs a few days apart (an item's In, then its
// Out), the pairs a few weeks apart, so five rows span more than two months
// and ten nearly four. Later cycles move 150 days further back.
sampleLedgerDayOffsets = []int{0, 5, 21, 30, 64, 70, 86, 95, 110, 118, 131, 140}

const

// sampleLedgerLow is the running total a low item ends on.
sampleLedgerLow = 2

const

// sampleLedgerKeep is what an ordinary item keeps at least.
sampleLedgerKeep = 12

type

// sampleLedger is how a ledger table's rows move its items.
sampleLedger struct {
	item      *DatabaseColumn // the reference to the items
	qty       *DatabaseColumn
	direction *DatabaseColumn // nil for a signed quantity
	in, out   string          // the direction's values
	date      *DatabaseColumn // the column rows are dated by, or nil
	money     bool
}

// sampleLedgerWord reports whether value is one of words, or ends in one
// ("Stock in").
func sampleLedgerWord(value string, words []string) bool {
	lower := strings.ToLower(strings.TrimSpace(value))
	if slices.Contains(words, lower) {
		return true
	}
	fields := strings.Fields(lower)
	return len(fields) > 1 && slices.Contains(words, fields[len(fields)-1])
}

// sampleLedgerOf is table's ledger, or nil when its rows don't move items.
// options are the values the project offers its columns
// (SampleColumnOptions).
func sampleLedgerOf(table *DatabaseTable, options map[string][]string) *sampleLedger {
	if table == nil {
		return nil
	}
	choices := func(c *DatabaseColumn) []string {
		if declared := c.ChoiceList(); len(declared) > 0 {
			return declared
		}
		return options[c.Name]
	}
	l := &sampleLedger{}
	for _, c := range table.Columns {
		if c == nil || strings.TrimSpace(c.Name) == "" {
			continue
		}
		name := sampleSnake(c.Name)
		kind := NormalizeDatabaseType(c.Type)
		switch {
		case l.item == nil && c.IsReference() && !c.Unique:
			l.item = c
		case l.qty == nil && (kind == "integer" || kind == "real") && len(c.ChoiceList()) == 0 && sampleNameHas(name, sampleLedgerQuantityWords...):
			l.qty = c
		case l.date == nil && (kind == "date" || kind == "datetime") && len(choices(c)) == 0:
			l.date = c
		case l.direction == nil && kind == "text":
			values := choices(c)
			in := slices.IndexFunc(values, func(v string) bool { return sampleLedgerWord(v, sampleLedgerInWords) })
			out := slices.IndexFunc(values, func(v string) bool { return sampleLedgerWord(v, sampleLedgerOutWords) })
			if in >= 0 && out >= 0 {
				l.direction, l.in, l.out = c, values[in], values[out]
			}
		}
	}
	if l.item == nil || l.qty == nil {
		return nil
	}
	if l.direction == nil {
		signed := l.qty.Min == nil || *l.qty.Min < 0
		if !signed || !slices.ContainsFunc(sampleWords(table.Key()+" "+table.Name), func(word string) bool {
			return slices.Contains(sampleLedgerTableWords, sampleSingular(word)) || slices.Contains(sampleLedgerTableWords, word)
		}) {
			return nil
		}
	}
	l.money = sampleNameHas(sampleSnake(l.qty.Name), sampleLedgerMoneyWords...)
	return l
}

// settle rewrites the rows a ledger table generated, rows[i] being row
// start+i: each names its item in turn, is dated over the last few months,
// and moves its item so no running total goes below zero.
func (l *sampleLedger) settle(rows []map[string]any, start int, options map[string][]string) {
	items := options[l.item.Name]
	type entry struct {
		row   map[string]any
		index int
	}
	byItem := map[string][]entry{}
	var order []string
	for position, row := range rows {
		index := start + position
		if len(items) > 0 {
			pick := items[(index/2)%len(items)]
			row[l.item.Name] = ParseSampleInput(l.item, pick)
		}
		if l.date != nil {
			day := sampleToday().AddDate(0, 0, -(sampleLedgerDayOffsets[index%len(sampleLedgerDayOffsets)] + 150*(index/len(sampleLedgerDayOffsets))))
			if NormalizeDatabaseType(l.date.Type) == "datetime" {
				row[l.date.Name] = StoredDateTime(sampleTimeOn(day, ruleNow(), index))
			} else {
				row[l.date.Name] = day.Format(time.DateOnly)
			}
		}
		key := describeSampleValue(row[l.item.Name])
		if _, seen := byItem[key]; !seen {
			order = append(order, key)
		}
		byItem[key] = append(byItem[key], entry{row, index})
	}
	for position, key := range order {
		entries := byItem[key]
		// Oldest first: by date when the table has one, else by row.
		slices.SortStableFunc(entries, func(a, b entry) int {
			if l.date != nil {
				textA, _ := a.row[l.date.Name].(string)
				textB, _ := b.row[l.date.Name].(string)
				ta, _ := sampleParseDate(textA)
				tb, _ := sampleParseDate(textB)
				if c := ta.Compare(tb); c != 0 {
					return c
				}
				return b.index - a.index // the same day: the later row is newer
			}
			return a.index - b.index
		})
		low := len(order) >= 3 && position%4 == 1
		balance := 0.0
		lastOut := -1
		for k, e := range entries {
			if k%2 == 0 || balance <= sampleLedgerLow {
				qty := l.fit(l.scale(sampleLedgerInQty[(position+k/2)%len(sampleLedgerInQty)]))
				if k > 0 {
					qty = l.fit(l.scale(10 + float64((5*k)%15)))
				}
				l.write(e.row, true, qty)
				balance += qty
				continue
			}
			keep := float64(sampleLedgerKeep)
			if low {
				keep = sampleLedgerLow
			}
			want := l.scale(sampleLedgerOutQty[(position+k/2)%len(sampleLedgerOutQty)])
			if low || balance-want < l.scale(keep) {
				want = balance - l.scale(keep)
			}
			qty := l.fitAtMost(want, balance)
			if qty <= 0 {
				l.write(e.row, true, l.fit(l.scale(10)))
				balance += sampleNumberOr(e.row[l.qty.Name])
				continue
			}
			l.write(e.row, false, qty)
			balance -= qty
			lastOut = k
		}
		if low && lastOut < 0 && len(entries) == 1 {
			qty := l.fit(sampleLedgerLow)
			l.write(entries[0].row, true, qty)
		}
	}
}

// scale is quantity q as this ledger moves it: money moves more.
func (l *sampleLedger) scale(q float64) float64 {
	if l.money {
		return q * 25
	}
	return q
}

// fit keeps a quantity inside the column's constraints.
func (l *sampleLedger) fit(q float64) float64 {
	if fitted, ok := fitSampleValue(l.qty, q).(float64); ok {
		return fitted
	}
	return q
}

// fitAtMost is want, fitted, but no more than the item holds; 0 when no
// quantity the column allows fits.
func (l *sampleLedger) fitAtMost(want, balance float64) float64 {
	if want <= 0 {
		return 0
	}
	qty := l.fit(want)
	if qty > balance {
		qty = l.fit(balance)
	}
	if qty > balance || qty <= 0 {
		return 0
	}
	if NormalizeDatabaseType(l.qty.Type) == "integer" && qty != float64(int64(qty)) {
		return 0
	}
	return qty
}

// write sets a row's direction and quantity: an In adds qty, an Out takes it.
func (l *sampleLedger) write(row map[string]any, in bool, qty float64) {
	if l.direction != nil {
		value := l.out
		if in {
			value = l.in
		}
		row[l.direction.Name] = ParseSampleInput(l.direction, value)
		row[l.qty.Name] = qty
		return
	}
	if !in {
		qty = -qty
	}
	row[l.qty.Name] = qty
}

// sampleNumberOr reads a generated number, 0 when it isn't one.
func sampleNumberOr(value any) float64 {
	number, _ := sampleNumber(value)
	return number
}

// settleSampleLedger balances table's generated rows when it is a ledger
// (sampleLedger).
func settleSampleLedger(table *DatabaseTable, rows []map[string]any, start int, options map[string][]string) {
	if l := sampleLedgerOf(table, options); l != nil {
		l.settle(rows, start, options)
	}
}
