package datasamples

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var

// workTitles are a piece of work's titles: a quote's or a job's.
workTitles = []string{"Kitchen rewiring", "Boiler service", "Bathroom refit", "Garden fencing", "Loft insulation", "Roof repair", "Window replacement", "Driveway paving", "Fuse board upgrade", "Leak repair", "Office repaint", "Shelving install"}

var

// visitTitles are a job's own titles, a call-out with no quote: a
// job of a quote takes the quote's title.
visitTitles = []string{"Socket replacement", "Tap repair", "Gutter clearing", "Radiator bleed", "Lock change", "Light fitting", "Door hanging", "Fence panel repair", "Toilet repair", "Smoke alarm fit", "Patio jet wash", "Extractor fan fit"}

var

// partWords are table-name words of a table that is a part of the row
// it references, not a follow-on of it: a quote's lines, notes, files and
// activities exist whatever the quote's outcome.
partWords = []string{"item", "line", "part", "note", "comment", "attachment", "document", "file", "activity", "log", "history", "message", "revision", "version", "interview", "review", "meeting", "call", "question", "answer", "reminder", "task", "step", "contact", "photo", "image", "tag"}

var

// paymentWords are table-name words of rows that pay off another.
paymentWords = []string{"payment", "repayment", "receipt", "instalment", "installment", "deposit", "remittance"}

var

// paidShare is how much of what it owes each parent row is paid, by
// the parent's position (newest first): the newest not yet, the next in
// part, older ones in full, an older one not yet.
paidShare = []float64{0, 0.5, 1, 0, 1, 1, 0.5, 1, 1, 0, 1, 1}

const

// decisionCycle is a decided table's status by row age (newest
// first): D its first choice, S its next step, P a positive decision, N a
// negative one.
decisionCycle = "DSPNPPSPNPPS"

// obeyHas reports whether words (a table name's) holds one of want, plural
// or singular.
func obeyHas(words []string, want ...string) bool {
	for _, w := range words {
		if slices.Contains(want, w) || slices.Contains(want, sampleSingular(w)) {
			return true
		}
	}
	return false
}

// titleName reports whether a text column named name (snake_case)
// titles its row: title, name, summary, subject, or the table's own
// (quote_title, job_name).
func titleName(name string) bool {
	switch name {
	case "title", "name", "summary", "subject", "job", "work":
		return true
	}
	return strings.HasSuffix(name, "_title") || (strings.HasSuffix(name, "_name") && !samplePersonColumn(name) && !sampleNameHas(name, "customer", "client", "contact", "company", "supplier"))
}

// obeyTextValue is row index's text for a quote's, an estimate's or a
// job's title or number; ok is false when other rules decide.
func (s sampleRow) obeyTextValue(name string, index int) (string, bool) {
	switch {
	case s.kind == sampleKindInvoice && obeyHas(s.words, "quote", "estimate", "proposal", "quotation"):
		switch {
		case titleName(name):
			return workTitles[index%len(workTitles)], true
		case sampleNameHas(name, "number", "ref", "reference", "code", "no"):
			prefix := "Q"
			switch {
			case obeyHas(s.words, "estimate"):
				prefix = "EST"
			case obeyHas(s.words, "proposal"):
				prefix = "P"
			}
			return fmt.Sprintf("%s-%d", prefix, 1001+index), true
		}
	case obeyHas(s.words, "job", "visit", "callout") || (obeyHas(s.words, "work") && obeyHas(s.words, "order")):
		if titleName(name) {
			return visitTitles[index%len(visitTitles)], true
		}
	}
	return "", false
}

// decisionPick is which of choices row index of a quote-like table
// (an invoice-kind table whose status decides it both ways) takes by age
// (decisionCycle); ok is false for other columns.
func decisionPick(row sampleRow, column *DatabaseColumn, choices []string, index int) (int, bool) {
	if row.kind != sampleKindInvoice || column == nil || !sampleNameHas(sampleSnake(column.Name), "status", "state", "stage") {
		return 0, false
	}
	positive, negative := decisionChoices(choices)
	if positive <= 0 || negative <= 0 {
		return 0, false
	}
	step := 1
	if step == positive || step == negative || outcomeEnded(choices[step]) {
		step = 0
	}
	switch decisionCycle[index%len(decisionCycle)] {
	case 'S':
		return step, true
	case 'P':
		return positive, true
	case 'N':
		return negative, true
	}
	return 0, true
}

// decisionChoices are the first positive and the first negative
// decision among choices, -1 when there is none.
func decisionChoices(choices []string) (positive, negative int) {
	positive, negative = -1, -1
	for i, c := range choices {
		roles := outcomeRoles(c)
		if positive < 0 && roles&outcomePositive != 0 {
			positive = i
		}
		if negative < 0 && roles&outcomeNegative != 0 {
			negative = i
		}
	}
	return positive, negative
}

// obeyDecision is table's status column whose choices decide a row both
// ways (Accepted and Declined), or nil.
func obeyDecision(table *DatabaseTable) *DatabaseColumn {
	if table == nil {
		return nil
	}
	for _, c := range table.Columns {
		if c == nil || !sampleNameHas(sampleSnake(c.Name), "status", "state", "stage") {
			continue
		}
		if positive, negative := decisionChoices(c.ChoiceList()); positive >= 0 && negative >= 0 {
			return c
		}
	}
	return nil
}

// partOf reports whether table's rows are parts of the rows it
// references (lines, notes, activities) rather than follow-ons of them.
func partOf(table *DatabaseTable) bool {
	for _, name := range []string{table.Key(), table.Name} {
		if obeyHas(sampleWords(name), partWords...) {
			return true
		}
	}
	return false
}

// obeyText is a sample cell as text.
func obeyText(value any) string {
	text, _ := value.(string)
	return strings.TrimSpace(text)
}

// obeyRow is the sample row of target that id (counted from 1) names.
func obeyRow(target *DatabaseTable, id any) (map[string]any, bool) {
	n, ok := sampleNumber(id)
	k, named := sampleRowIndex(n, len(target.SampleRows))
	if !ok || !named || n != math.Trunc(n) {
		return nil, false
	}
	return target.SampleRows[k], true
}

// obeySettleSamples settles of rows generated for table
// after existing: follow-on references, billed totals, then payments. It
// returns rows, fewer when payments past two an invoice have nothing left
// to pay.
func obeySettleSamples(schema DatabaseSchema, table *DatabaseTable, existing, rows []map[string]any) []map[string]any {
	if table == nil || len(rows) == 0 {
		return rows
	}
	settleFollowOn(schema, table, rows)
	settleBilled(schema, table, rows)
	settleDatedAfter(schema, table, rows) // on or after the row it follows (work_lines.go)
	if settlePaid(schema, table, existing, rows, false) {
		rows = slices.DeleteFunc(rows, func(row map[string]any) bool { return row[obeyUnpaid] == true })
	}
	return rows
}

const

// obeyUnpaid marks a spread payment row with nothing left to pay, for
// obeySettleSamples to drop.
obeyUnpaid = "\x00obey-unpaid"

// settleFollowOn points rows' references to decided rows at rows
// decided the positive way, least used first, with their title and the
// references they share.
func settleFollowOn(schema DatabaseSchema, table *DatabaseTable, rows []map[string]any) {
	if partOf(table) {
		return
	}
	for _, ref := range tableReferenceColumns(table) {
		source, ok := schema.ReferencedTable(ref)
		if !ok || source.Key() == table.Key() || len(source.SampleRows) == 0 {
			continue
		}
		status := obeyDecision(source)
		if status == nil {
			continue
		}
		var good []float64
		for i, row := range source.SampleRows {
			if outcomeRoles(obeyText(row[status.Name]))&outcomePositive != 0 {
				good = append(good, float64(i+1))
			}
		}
		if len(good) == 0 {
			continue
		}
		onePerSource(rows, ref, good)
		followSource(schema, table, rows, ref, source)
	}
}

// onePerSource gives each of ids (rows decided the positive way) one
// of rows, as accepting a quote adds its one job: a row already at one keeps
// it, the first rows left take the rest. The other rows reference none (a
// job with no quote, a call-out), or, when ref is required, the least used.
func onePerSource(rows []map[string]any, ref *DatabaseColumn, ids []float64) {
	used := map[float64]int{}
	taken := make([]bool, len(rows))
	for i, row := range rows {
		if id, ok := sampleNumber(row[ref.Name]); ok && slices.Contains(ids, id) && used[id] == 0 {
			used[id]++
			taken[i] = true
		}
	}
	for _, id := range ids {
		if used[id] > 0 {
			continue
		}
		for i, row := range rows {
			if !taken[i] {
				row[ref.Name] = id
				used[id]++
				taken[i] = true
				break
			}
		}
	}
	for i, row := range rows {
		if taken[i] {
			continue
		}
		if !ref.Required {
			delete(row, ref.Name)
			continue
		}
		best := ids[0]
		for _, id := range ids[1:] {
			if used[id] < used[best] {
				best = id
			}
		}
		row[ref.Name] = best
		used[best]++
	}
}

// followSource gives rows their source's (ref's row's) title and the
// references they share with it: a job of a quote is the quote's work for
// the quote's customer.
func followSource(schema DatabaseSchema, table *DatabaseTable, rows []map[string]any, ref *DatabaseColumn, source *DatabaseTable) {
	for _, own := range tableReferenceColumns(table) {
		if own == ref {
			continue
		}
		target, ok := schema.ReferencedTable(own)
		if !ok {
			continue
		}
		for _, theirs := range tableReferenceColumns(source) {
			if t, ok := schema.ReferencedTable(theirs); !ok || t.Key() != target.Key() {
				continue
			}
			for _, row := range rows {
				if from, ok := obeyRow(source, row[ref.Name]); ok && from[theirs.Name] != nil {
					row[own.Name] = from[theirs.Name]
				}
			}
			break
		}
	}
	title, theirs := titleColumn(table), titleColumn(source)
	if title == nil || theirs == nil || title.Unique {
		return
	}
	for _, row := range rows {
		if from, ok := obeyRow(source, row[ref.Name]); ok && obeyText(from[theirs.Name]) != "" {
			row[title.Name] = from[theirs.Name]
		}
	}
}

// titleColumn is table's text title column (titleName), or nil.
func titleColumn(table *DatabaseTable) *DatabaseColumn {
	for _, c := range table.Columns {
		if c != nil && !c.IsReference() && len(c.ChoiceList()) == 0 && NormalizeDatabaseType(c.Type) == "text" && titleName(sampleSnake(c.Name)) {
			return c
		}
	}
	return nil
}

// obeyStatusColumn is table's status column with choices, or nil.
func obeyStatusColumn(table *DatabaseTable) *DatabaseColumn {
	for _, c := range table.Columns {
		if c != nil && len(c.ChoiceList()) > 0 && sampleNameHas(sampleSnake(c.Name), "status", "state", "stage") {
			return c
		}
	}
	return nil
}

// totalColumn is table's stored money total, or nil.
func totalColumn(table *DatabaseTable) *DatabaseColumn {
	for _, c := range table.Columns {
		if c == nil || !propertyNumeric(c) {
			continue
		}
		switch sampleSnake(c.Name) {
		case "total", "amount", "amount_due", "grand_total", "total_amount", "invoice_total", "total_due":
			return c
		}
	}
	return nil
}

// settleBilled bills an invoice-kind table's rows for work that
// follows a decided row (a job of an accepted quote): done work first,
// each source once before any twice, at the source's total split across
// its invoices.
func settleBilled(schema DatabaseSchema, table *DatabaseTable, rows []map[string]any) {
	if sampleTableKind(table) != sampleKindInvoice || obeyDecision(table) != nil || partOf(table) {
		return
	}
	for _, ref := range tableReferenceColumns(table) {
		work, ok := schema.ReferencedTable(ref)
		if !ok || work.Key() == table.Key() || len(work.SampleRows) == 0 {
			continue
		}
		var via *DatabaseColumn
		var decided *DatabaseTable
		if obeyDecision(work) != nil {
			decided = work // an invoice of a quote: the follow-on step points it
		} else if !partOf(work) {
			for _, c := range tableReferenceColumns(work) {
				if t, ok := schema.ReferencedTable(c); ok && t.Key() != work.Key() && obeyDecision(t) != nil {
					via, decided = c, t
					break
				}
			}
		}
		if decided == nil {
			continue
		}
		sourceOf := func(row map[string]any) (any, bool) {
			if via == nil {
				return row[ref.Name], row[ref.Name] != nil
			}
			from, ok := obeyRow(work, row[ref.Name])
			if !ok {
				return nil, false
			}
			return from[via.Name], from[via.Name] != nil
		}
		if via != nil {
			pointAtDoneWork(table, rows, ref, work, via, decided)
			followSource(schema, table, rows, ref, work)
		}
		total := totalColumn(table)
		if total == nil {
			return
		}
		count := map[float64]int{}
		for _, row := range rows {
			if id, ok := sourceOf(row); ok {
				if n, ok := sampleNumber(id); ok {
					count[n]++
				}
			}
		}
		given := map[float64]float64{}
		seen := map[float64]int{}
		for _, row := range rows {
			id, ok := sourceOf(row)
			if !ok {
				continue
			}
			n, _ := sampleNumber(id)
			k, named := sampleRowIndex(n, len(decided.SampleRows))
			if !named {
				continue
			}
			whole, ok := sourceTotal(schema, decided, k+1)
			if !ok || whole <= 0 {
				continue
			}
			seen[n]++
			share := math.Round(whole/float64(count[n])*100) / 100
			if seen[n] == count[n] {
				share = math.Round((whole-given[n])*100) / 100
			}
			given[n] += share
			if NormalizeDatabaseType(total.Type) == "integer" {
				share = math.Round(share)
			}
			row[total.Name] = share
		}
		return
	}
}

// pointAtDoneWork points rows' ref (to work) at work rows with no
// source or whose source (via, to decided) was decided the positive way:
// done ones first, then ones under way (the furthest along first), never a
// cancelled one, each once before any twice.
func pointAtDoneWork(table *DatabaseTable, rows []map[string]any, ref *DatabaseColumn, work *DatabaseTable, via *DatabaseColumn, decided *DatabaseTable) {
	status := obeyDecision(decided)
	workStatus := obeyStatusColumn(work)
	type candidate struct {
		id   float64
		step int // how far along an open row is
	}
	var done, open []candidate
	for i, row := range work.SampleRows {
		if row[via.Name] != nil {
			from, ok := obeyRow(decided, row[via.Name])
			if !ok || outcomeRoles(obeyText(from[status.Name]))&outcomePositive == 0 {
				continue
			}
		}
		c := candidate{id: float64(i + 1)}
		value := ""
		if workStatus != nil {
			value = obeyText(row[workStatus.Name])
			c.step = slices.Index(workStatus.ChoiceList(), value)
		}
		switch {
		case workStatus == nil || doneIn(workStatus, value):
			done = append(done, c)
		case outcomeRoles(value)&outcomeCancelled == 0:
			open = append(open, c)
		}
	}
	slices.SortStableFunc(open, func(a, b candidate) int { return b.step - a.step })
	order := slices.Concat(done, open)
	if len(order) == 0 {
		return
	}
	ids := func(list []candidate) []float64 {
		out := make([]float64, len(list))
		for i, c := range list {
			out[i] = c.id
		}
		return out
	}
	pointByDate(table, rows, ref, work, ids(done), ids(order)) // done before the invoice is (work_lines.go)
}

var

// sumPattern is a computed total of a line table: sum(lines.a *
// lines.b) or sum(lines.a).
sumPattern = regexp.MustCompile(`^sum\(\s*([A-Za-z_][A-Za-z0-9_]*)\.([A-Za-z_][A-Za-z0-9_]*)\s*(?:\*\s*([A-Za-z_][A-Za-z0-9_]*)\.([A-Za-z_][A-Za-z0-9_]*)\s*)?\)$`)

// sourceTotal is what row id of table comes to: its stored or
// computed total, else its lines' quantity times price.
func sourceTotal(schema DatabaseSchema, table *DatabaseTable, id int) (float64, bool) {
	if id < 1 || id > len(table.SampleRows) {
		return 0, false
	}
	if c := totalColumn(table); c != nil {
		return sampleNumber(table.SampleRows[id-1][c.Name])
	}
	for _, c := range table.Computed {
		if c == nil {
			continue
		}
		switch sampleSnake(c.Name) {
		case "total", "amount", "grand_total", "total_amount", "value", "price":
		default:
			continue
		}
		if value, ok := computedCell(schema, table, c.Name, id, ""); ok && value > 0 {
			return value, true // a total of no lines falls to the stored one
		}
	}
	// Its lines: a table referencing it with a quantity and a price.
	for _, lines := range schema.Tables {
		if lines == nil || lines.Key() == table.Key() || !partOf(lines) {
			continue
		}
		var ref, qty, price *DatabaseColumn
		for _, c := range lines.Columns {
			if c == nil {
				continue
			}
			name := sampleSnake(c.Name)
			switch {
			case c.IsReference():
				if t, ok := schema.ReferencedTable(c); ok && t.Key() == table.Key() && ref == nil {
					ref = c
				}
			case !propertyNumeric(c):
			case qty == nil && sampleNameHas(name, "quantity", "qty", "hours", "units", "count"):
				qty = c
			case price == nil && sampleNameHas(name, "price", "rate", "cost", "amount", "total"):
				price = c
			}
		}
		if ref == nil || price == nil {
			continue
		}
		sum, any := 0.0, false
		for _, row := range lines.SampleRows {
			if n, ok := sampleNumber(row[ref.Name]); !ok || int(n) != id {
				continue
			}
			p, ok := sampleNumber(row[price.Name])
			if !ok {
				continue
			}
			q := 1.0
			if qty != nil {
				if v, ok := sampleNumber(row[qty.Name]); ok {
					q = v
				}
			}
			sum += p * q
			any = true
		}
		if any {
			return math.Round(sum*100) / 100, true
		}
	}
	if c := storedTotal(table); c != nil {
		return sampleNumber(table.SampleRows[id-1][c.Name]) // a quote with no lines bills its price (work_lines.go)
	}
	return 0, false
}

// computedCell is computed column name's value for row id of table,
// its sample rows read as Preview reads them, with without's sample rows
// left out ("" for none).
func computedCell(schema DatabaseSchema, table *DatabaseTable, name string, id int, without string) (float64, bool) {
	all := schemaWithout(schema, without).SampleDatabaseRows()
	data, ok := all[table.Key()]
	if !ok {
		return 0, false
	}
	col := slices.Index(data.Columns, name)
	if col < 0 {
		return 0, false
	}
	for i, rowID := range data.IDs {
		if int(rowID) == id && col < len(data.Rows[i]) {
			return obeyNumber(data.Rows[i][col])
		}
	}
	return 0, false
}

// obeyNumber reads a cell's text as a number: "1,245.36" or "-73.5".
func obeyNumber(text string) (float64, bool) {
	text = strings.ReplaceAll(strings.TrimSpace(text), ",", "")
	if text == "" {
		return 0, false
	}
	n, err := strconv.ParseFloat(text, 64)
	return n, err == nil
}

// schemaWithout is schema with key's table carrying no sample rows.
func schemaWithout(schema DatabaseSchema, key string) DatabaseSchema {
	if key == "" {
		return schema
	}
	tables := make([]*DatabaseTable, len(schema.Tables))
	for i, t := range schema.Tables {
		if t != nil && t.Key() == key {
			copied := *t
			copied.SampleRows = nil
			t = &copied
		}
		tables[i] = t
	}
	schema.Tables = tables
	return schema
}

// amountColumn is a payment-like table's amount, or nil.
func amountColumn(table *DatabaseTable) *DatabaseColumn {
	var found *DatabaseColumn
	for _, c := range table.Columns {
		if c == nil || c.IsReference() || !propertyNumeric(c) {
			continue
		}
		name := sampleSnake(c.Name)
		if name == "amount" {
			return c
		}
		if found == nil && sampleNameHas(name, "amount", "paid", "payment", "value", "sum", "total") {
			found = c
		}
	}
	return found
}

// obeyOwes is what each of parent's rows owes before table's rows pay it
// (by position), through table's ref: a computed column of parent's that
// subtracts a total of table's (an invoice's owed, worked out with no
// payments), else, for a payment-like table, an invoice's total. ok is
// false when neither reads.
func obeyOwes(schema DatabaseSchema, table *DatabaseTable, parent *DatabaseTable) (owes []float64, computed, ok bool) {
	for _, c := range parent.Computed {
		if c == nil {
			continue
		}
		match := owedPattern.FindStringSubmatch(strings.TrimSpace(c.Computed))
		if match == nil || !strings.EqualFold(match[1], table.Key()) {
			continue
		}
		all := schemaWithout(schema, table.Key()).SampleDatabaseRows()
		data, ok := all[parent.Key()]
		col := slices.Index(data.Columns, c.Name)
		if !ok || col < 0 {
			continue
		}
		owes = make([]float64, len(parent.SampleRows))
		read := false
		for i, id := range data.IDs {
			if int(id) < 1 || int(id) > len(owes) || col >= len(data.Rows[i]) {
				continue
			}
			if n, ok := obeyNumber(data.Rows[i][col]); ok {
				owes[int(id)-1] = n
				read = true
			}
		}
		if read {
			return owes, true, true
		}
	}
	if !obeyHas(sampleWords(table.Key()), paymentWords...) || sampleTableKind(parent) != sampleKindInvoice || obeyDecision(parent) != nil {
		return nil, false, false
	}
	owes = make([]float64, len(parent.SampleRows))
	read := false
	for i := range parent.SampleRows {
		if n, ok := sourceTotal(schema, parent, i+1); ok {
			owes[i] = n
			read = true
		}
	}
	return owes, false, read
}

// settlePaid settles rows of a payment-like table against what their
// parents owe: fresh rows (no existing) of an invoice's payments are spread
// by paidShare; rows that would pay past what a computed owed allows
// (a club's renewals are settled already) are spread when fresh, else
// capped at what is left. It reports whether it changed anything.
//
// keep keeps every row (Regenerate keeps rows' positions, so references to
// them hold): rows past two an invoice pay its full ones in instalments.
func settlePaid(schema DatabaseSchema, table *DatabaseTable, existing, rows []map[string]any, keep bool) bool {
	amount := amountColumn(table)
	if amount == nil {
		return false
	}
	for _, ref := range tableReferenceColumns(table) {
		parent, ok := schema.ReferencedTable(ref)
		if !ok || parent.Key() == table.Key() || len(parent.SampleRows) == 0 {
			continue
		}
		owes, computed, ok := obeyOwes(schema, table, parent)
		if !ok {
			continue
		}
		left := slices.Clone(owes)
		pay := func(list []map[string]any) bool {
			over := false
			for _, row := range list {
				id, ok := sampleNumber(row[ref.Name])
				k, named := sampleRowIndex(id, len(left))
				if !ok || !named {
					continue
				}
				value, _ := sampleNumber(row[amount.Name])
				left[k] -= value
				if left[k] < -0.005 {
					over = true
				}
			}
			return over
		}
		pay(existing)
		start := slices.Clone(left)
		if over := pay(rows); !over && (computed || len(existing) > 0) {
			continue
		}
		if len(existing) == 0 {
			spreadPayments(schema, table, rows, ref, amount, parent, start, keep)
		} else {
			capPayments(rows, ref, amount, start)
		}
		followSource(schema, table, rows, ref, parent)
		return true
	}
	return false
}

// spreadPayments makes rows pay parent's rows (owing owes) by
// paidShare: one payment a paid row, then a second (a deposit and the
// balance) for those paid in full; rows past that are marked obeyUnpaid.
// Each is dated from its parent's date, never after today.
func spreadPayments(schema DatabaseSchema, table *DatabaseTable, rows []map[string]any, ref, amount *DatabaseColumn, parent *DatabaseTable, owes []float64, keep bool) {
	type slot struct {
		id    int
		total float64
		full  bool
	}
	var slots []slot
	for i, owed := range owes {
		share := paidShare[i%len(paidShare)]
		if owed <= 0 || share == 0 {
			continue
		}
		total := math.Round(owed*share*100) / 100
		if share < 1 && owed >= 20 {
			total = math.Round(owed * share)
		}
		slots = append(slots, slot{id: i + 1, total: total, full: share >= 1})
	}
	if len(slots) == 0 {
		return
	}
	var full []int
	for k, s := range slots {
		if s.full {
			full = append(full, k)
		}
	}
	payments := map[int][]int{}
	for i, row := range rows {
		k := i
		if i >= len(slots) {
			switch {
			case i-len(slots) < len(full):
				k = full[i-len(slots)]
			case keep && len(full) > 0:
				k = full[(i-len(slots))%len(full)]
			case keep:
				k = (i - len(slots)) % len(slots)
			default:
				row[obeyUnpaid] = true
				continue
			}
		}
		payments[k] = append(payments[k], i)
	}
	var paid, parentDate *DatabaseColumn
	for _, c := range table.Columns {
		if c != nil && dateDatabaseType(NormalizeDatabaseType(c.Type)) {
			paid = c
			break
		}
	}
	for _, c := range parent.Columns {
		if c != nil && dateDatabaseType(NormalizeDatabaseType(c.Type)) && !sampleNameHas(sampleSnake(c.Name), "due") {
			parentDate = c
			break
		}
	}
	today := sampleToday()
	for k, s := range slots {
		list := payments[k]
		for n, i := range list {
			row := rows[i]
			row[ref.Name] = float64(s.id)
			share := math.Round(s.total/float64(len(list))*100) / 100
			if n == len(list)-1 {
				share = math.Round((s.total-share*float64(len(list)-1))*100) / 100
			}
			if NormalizeDatabaseType(amount.Type) == "integer" {
				share = math.Round(share)
			}
			row[amount.Name] = share
			if paid == nil || parentDate == nil {
				continue
			}
			if from, ok := clubDay(parent.SampleRows[s.id-1][parentDate.Name]); ok {
				day := from.AddDate(0, 0, 3+n*14+i%3)
				if day.After(today) {
					day = today
				}
				if day.Before(from) {
					day = from
				}
				propertySetDate(row, paid, day)
			}
		}
	}
}

// capPayments keeps appended rows within what their parents have left
// (left, by position): a row past it pays what is left, or moves to the row
// that has most left, or pays nothing more than that.
func capPayments(rows []map[string]any, ref, amount *DatabaseColumn, left []float64) {
	for _, row := range rows {
		id, ok := sampleNumber(row[ref.Name])
		k, named := sampleRowIndex(id, len(left))
		if !ok || !named {
			continue
		}
		if left[k] <= 0.005 {
			best := slices.Index(left, slices.Max(left))
			if left[best] <= 0.005 {
				continue
			}
			k = best
			row[ref.Name] = float64(k + 1)
		}
		value, _ := sampleNumber(row[amount.Name])
		if value > left[k] {
			value = math.Round(left[k]*100) / 100
			if NormalizeDatabaseType(amount.Type) == "integer" {
				value = math.Floor(left[k])
			}
			row[amount.Name] = value
		}
		left[k] -= value
	}
}

var

// overpayPattern is a check that refuses going past what a referenced
// row owes: form.invoice.owed < 0.
overpayPattern = regexp.MustCompile(`^form\.([A-Za-z_][A-Za-z0-9_]*)\.([A-Za-z_][A-Za-z0-9_]*)\s*<\s*0$`)
