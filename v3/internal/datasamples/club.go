package datasamples

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

const

// sampleDomainClub is a membership club's project: members on plans who
// renew.
sampleDomainClub = "club"

// tierNames and tierPrices are a club's tiers and what each
// costs a month, in pounds.
var (

	// tierNames and tierPrices are a club's tiers and what each
	// costs a month, in pounds.
	tierNames = []string{"Basic", "Standard", "Premium", "Family", "Student", "Off-peak", "Senior", "Couple", "Corporate", "Junior", "Gold", "Platinum"}
)

var (
	tierPrices = []float64{30, 45, 70, 90, 20, 25, 22, 80, 60, 15, 100, 120}
)

// supplierNames are businesses a stockroom buys from;
// companySuffix is how a company in a region ends its name.
var (

	// supplierNames are businesses a stockroom buys from;
	// companySuffix is how a company in a region ends its name.
	supplierNames = []string{"Northgate Supplies", "Harbour Trading", "Pennine Wholesale", "Brightline Components", "Oakridge Distribution", "Castle Packaging", "Meridian Electronics", "Riverside Office Supplies", "Summit Parts", "Bluewater Imports", "Kingsway Trade Supplies", "Fenwick & Hale"}
)

var (
	companySuffix = map[string]string{
		"GB": "Ltd", "IE": "Ltd", "NZ": "Ltd", "US": "Inc.", "CA": "Inc.", "AU": "Pty Ltd",
		"DE": "GmbH", "AT": "GmbH", "CH": "AG", "FR": "SARL", "ES": "S.L.", "IT": "S.r.l.",
		"NL": "B.V.", "BE": "BV", "SE": "AB", "NO": "AS", "DK": "ApS", "FI": "Oy",
		"PL": "Sp. z o.o.", "PT": "Lda", "JP": "K.K.",
	}
)

// regionPriceScale is roughly how many of a region's currency
// buy what a pound does, for regions far from one.
var (

	// regionPriceScale is roughly how many of a region's currency
	// buy what a pound does, for regions far from one.
	regionPriceScale = map[string]float64{"JP": 150, "SE": 11, "NO": 11, "DK": 7, "PL": 4.5}
)

// renewalBack is how many days before today a member's latest
// renewal started, by the member's position: about to end, about to
// end, lapsed, current, current, long lapsed, ….
var (

	// renewalBack is how many days before today a member's latest
	// renewal started, by the member's position: about to end, about to
	// end, lapsed, current, current, long lapsed, ….
	renewalBack = []int{18, 24, 40, 6, 3, 70, 21, 10, 55, 1, 25, 33}
)

// joinedMonths is how many months before today a club's member
// joined, by position: never in the months their renewals cover.
var (

	// joinedMonths is how many months before today a club's member
	// joined, by position: never in the months their renewals cover.
	joinedMonths = []int{14, 9, 26, 7, 19, 31, 11, 23, 8, 16, 35, 12}
)

// currentPaid is how the current renewals, in order, are paid:
// not yet, in full, in part, ….
var (

	// currentPaid is how the current renewals, in order, are paid:
	// not yet, in full, in part, ….
	currentPaid = []float64{0, 1, 0.5, 1, 1, 0, 1, 0.5, 1, 1, 0, 1}
)

// enrolOffsets are days after the school year's start a student
// enrolled: most in its first fortnight, a few at January's term.
var (

	// enrolOffsets are days after the school year's start a student
	// enrolled: most in its first fortnight, a few at January's term.
	enrolOffsets = []int{0, 2, 3, 6, 1, 9, 125, 4, 7, 130, 12, 5}
)

// tierTable reports whether row's table is a club's plans: tiers,
// membership types, or plans in a club's project.
func (s sampleRow) tierTable() bool {
	if s.tableIs("tier") || s.tableIs("membership") && s.tableIs("type", "level", "category", "option", "package", "plan") {
		return true
	}
	return s.tableIs("plan") && s.domain == sampleDomainClub
}

// supplierTable reports whether row's table is a stockroom's
// suppliers: businesses, not people.
func (s sampleRow) supplierTable() bool {
	return s.tableIs("supplier", "vendor", "wholesaler", "distributor")
}

// annualColumn reports whether a price column is a year's.
func annualColumn(name string) bool {
	return sampleNameHas(name, "annual", "annually", "yearly", "year", "per_year", "pa")
}

// priceColumn reports whether a number column is what a plan costs.
func priceColumn(name string) bool {
	return sampleNameHas(name, "price", "fee", "fees", "cost", "amount", "rate", "charge", "dues", "subscription") && !sampleNameHas(name, "hour", "hourly", "count", "number")
}

// clubScaled is price, in pounds, in the region's currency: round
// figures of it.
func clubScaled(region string, price float64) float64 {
	scale, ok := regionPriceScale[region]
	if !ok {
		return price
	}
	value := price * scale
	step := 5.0
	if value >= 2000 {
		step = 100
	}
	return math.Round(value/step) * step
}

// clubTextValue is row index's text for a club's plan's name and a
// supplier's name and email.
func (s sampleRow) clubTextValue(name string, index int) (string, bool) {
	switch {
	case s.tierTable() && sampleNameHas(name, "name", "title", "tier", "plan", "level", "label"):
		return tierNames[index%len(tierNames)], true
	case !s.supplierTable() || sampleNameHas(name, "contact", "person", "rep", "manager", "first", "last", "buyer"):
		return "", false
	case sampleNameHas(name, "name", "company", "supplier", "vendor", "business", "organisation", "organization", "trading"):
		return supplierName(s.region, index), true
	case sampleNameHas(name, "email", "mail"):
		return "orders@" + clubSlug(supplierNames[index%len(supplierNames)], index) + ".example.com", true
	}
	return "", false
}

// supplierName is row index's supplier, every other one with its
// region's company ending (Ltd, GmbH).
func supplierName(region string, index int) string {
	name := supplierNames[index%len(supplierNames)]
	if index >= len(supplierNames) {
		name += " " + strconv.Itoa(index/len(supplierNames)+1)
	}
	if index%2 == 1 {
		return name
	}
	if region == "" {
		region = defaultRegion
	}
	if suffix, ok := companySuffix[region]; ok {
		return name + " " + suffix
	}
	return name
}

// clubSlug is a company name as an email domain's first label:
// northgatesupplies.
func clubSlug(name string, index int) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	if index >= len(supplierNames) {
		b.WriteString(strconv.Itoa(index/len(supplierNames) + 1))
	}
	return b.String()
}

// clubNumberValue is row index's price of a club's plan: a month's, or a
// year's (ten months') when the column says so.
func (s sampleRow) clubNumberValue(name string, index int) (float64, bool) {
	if !s.tierTable() || !priceColumn(name) {
		return 0, false
	}
	price := tierPrices[index%len(tierPrices)]
	if annualColumn(name) || s.tableIs("annual", "yearly") {
		price *= 10
	}
	return clubScaled(s.region, price), true
}

type

// clubClub is how a project's club tables refer to one another: members
// on a plan, renewals of a member's plan from a start to an end, and
// payments for a renewal.
clubClub struct {
	tiers      *DatabaseTable
	price      *DatabaseColumn // the tiers' price, nil without one
	members    *DatabaseTable
	memberPlan *DatabaseColumn // members' reference to tiers
	annual     bool
}

// readClub finds schema's club: a tier table (tierTable, read
// for domain) and a table that refers to it.
func readClub(schema DatabaseSchema, domain string) (club clubClub, ok bool) {
	for _, t := range schema.Tables {
		if t == nil {
			continue
		}
		row := sampleRow{domain: domain, words: sampleWords(firstNonEmpty(t.Key(), t.Name))}
		if !row.tierTable() {
			continue
		}
		club.tiers = t
		for _, c := range t.Columns {
			if c != nil && propertyNumeric(c) && priceColumn(sampleSnake(c.Name)) {
				club.price = c
				club.annual = annualColumn(sampleSnake(c.Name)) || row.tableIs("annual", "yearly")
				break
			}
		}
		break
	}
	if club.tiers == nil {
		return club, false
	}
	for _, t := range schema.Tables {
		if t == nil || t.Key() == club.tiers.Key() || sampleTableKind(t) != sampleKindPerson {
			continue
		}
		if c := clubReferenceTo(schema, t, club.tiers); c != nil {
			club.members, club.memberPlan = t, c
			break
		}
	}
	return club, true
}

// clubReferenceTo is table's first reference column to target, or nil.
func clubReferenceTo(schema DatabaseSchema, table, target *DatabaseTable) *DatabaseColumn {
	if table == nil || target == nil {
		return nil
	}
	for _, c := range tableReferenceColumns(table) {
		if t, ok := schema.ReferencedTable(c); ok && t.Key() == target.Key() {
			return c
		}
	}
	return nil
}

// clubCell is row id's (from 1) cell column of rows, or nil.
func clubCell(rows []map[string]any, id any, column *DatabaseColumn) any {
	n, ok := sampleNumber(id)
	k, named := sampleRowIndex(n, len(rows))
	if !ok || !named || column == nil || rows[k] == nil {
		return nil
	}
	return rows[k][column.Name]
}

// clubDay reads a stored date or datetime as its day.
func clubDay(value any) (time.Time, bool) {
	text, ok := value.(string)
	if !ok {
		return time.Time{}, false
	}
	when, ok := parseDatabaseTime(text)
	if !ok {
		return time.Time{}, false
	}
	return time.Date(when.Year(), when.Month(), when.Day(), 0, 0, 0, 0, sampleToday().Location()), true
}

// joinedColumn is the date a member joined on, or nil.
func joinedColumn(table *DatabaseTable) *DatabaseColumn {
	for _, c := range table.Columns {
		if c != nil && dateDatabaseType(NormalizeDatabaseType(c.Type)) && sampleNameHas(sampleSnake(c.Name), "joined", "join", "since", "signed", "signup", "registered", "enrolled", "member_since", "started", "start") {
			return c
		}
	}
	return nil
}

// settleSamples is round 8's settling of a project's freshly
// generated rows of table (existing is empty): a club's members, renewals
// and payments, and a stockroom's orders and movements.
func settleSamples(schema DatabaseSchema, table *DatabaseTable, existing, rows []map[string]any, options map[string][]string) {
	if table == nil || len(existing) > 0 || len(rows) == 0 {
		return
	}
	domain := ""
	if d := options[sampleDomainOption]; len(d) > 0 {
		domain = d[0]
	}
	if club, ok := readClub(schema, domain); ok {
		switch {
		case club.members != nil && table.Key() == club.members.Key():
			club.settleMembers(rows)
		case renewalsOf(schema, club, table):
			club.settleRenewals(schema, table, rows)
		default:
			club.settlePayments(schema, table, rows)
		}
	}
	settleStock(schema, table, rows)
}

// settleMembers dates members' joining months back, a year more for a
// year's plans, so no renewal starts before its member joined.
func (club clubClub) settleMembers(rows []map[string]any) {
	joined := joinedColumn(club.members)
	if joined == nil {
		return
	}
	today := sampleToday()
	for i, row := range rows {
		months := joinedMonths[i%len(joinedMonths)]
		if club.annual {
			months += 72 // years of renewals
		}
		propertySetDate(row, joined, today.AddDate(0, -months, -(i*5)%23))
	}
}

// renewalsOf reports whether table is club's renewals: a start and an
// end, and a reference to its members or plans.
func renewalsOf(schema DatabaseSchema, club clubClub, table *DatabaseTable) bool {
	if _, ok := tableDateRange(table); !ok {
		return false
	}
	if club.members != nil && table.Key() != club.members.Key() && clubReferenceTo(schema, table, club.members) != nil {
		return true
	}
	return table.Key() != club.tiers.Key() && clubReferenceTo(schema, table, club.tiers) != nil
}

// settleRenewals makes each renewal a month (or a year) long on its
// member's plan, a member's renewals following one another, the latest
// started renewalBack days ago, and none before its member joined.
func (club clubClub) settleRenewals(schema DatabaseSchema, table *DatabaseTable, rows []map[string]any) {
	r, _ := tableDateRange(table)
	memberCol := clubReferenceTo(schema, table, club.members)
	planCol := clubReferenceTo(schema, table, club.tiers)
	var memberRows []map[string]any
	var joined *DatabaseColumn
	if club.members != nil {
		memberRows, joined = club.members.SampleRows, joinedColumn(club.members)
	}
	term := func(start time.Time, n int) time.Time {
		if club.annual {
			return start.AddDate(n, 0, 0)
		}
		return start.AddDate(0, n, 0)
	}
	today := sampleToday()
	chains := map[string][]int{}
	var order []string
	for i, row := range rows {
		key := "row:" + strconv.Itoa(i)
		if memberCol != nil {
			id, ok := sampleNumber(row[memberCol.Name])
			if member, named := sampleOrdinal(id); ok && named {
				key = strconv.Itoa(member)
				if planCol != nil && club.memberPlan != nil {
					if plan := clubCell(memberRows, id, club.memberPlan); plan != nil {
						row[planCol.Name] = plan // a member renews their own plan
					}
				}
			}
		}
		if _, seen := chains[key]; !seen {
			order = append(order, key)
		}
		chains[key] = append(chains[key], i)
	}
	for position, key := range order {
		at := position
		if n, err := strconv.Atoi(key); err == nil {
			at = n - 1 // a member's renewals by the member, whatever the order
		}
		back := renewalBack[at%len(renewalBack)]
		latest := today.AddDate(0, 0, -back)
		if club.annual {
			latest = latest.AddDate(0, 0, -335)
		}
		chain := chains[key]
		first := term(latest, 1-len(chain))
		if joined != nil && memberCol != nil {
			// Not before the member joined, nor the latest after today.
			if day, ok := clubDay(clubCell(memberRows, rows[chain[0]][memberCol.Name], joined)); ok && first.Before(day) {
				room := int(today.Sub(latest).Hours() / 24)
				first = first.AddDate(0, 0, min(int(day.Sub(first).Hours()/24)+2, room))
			}
		}
		// The oldest first, each from the day after the one before ends.
		start := first
		for k := len(chain) - 1; k >= 0; k-- {
			end := term(start, 1).AddDate(0, 0, -1)
			propertySetDate(rows[chain[k]], r.start, start)
			propertySetDate(rows[chain[k]], r.end, end)
			start = end.AddDate(0, 0, 1)
		}
	}
}

// settlePayments pays club's renewals from table's rows, when table refers
// to them and has an amount: current renewals in turn in full, not yet and
// in part, then the ended ones in full; each payment for its renewal's
// member, from its start, never after today.
func (club clubClub) settlePayments(schema DatabaseSchema, table *DatabaseTable, rows []map[string]any) {
	var renewals *DatabaseTable
	var renewalCol *DatabaseColumn
	for _, c := range tableReferenceColumns(table) {
		if t, ok := schema.ReferencedTable(c); ok && t.Key() != table.Key() && renewalsOf(schema, club, t) && len(t.SampleRows) > 0 {
			renewals, renewalCol = t, c
			break
		}
	}
	if renewals == nil || club.price == nil {
		return
	}
	var amount, paid *DatabaseColumn
	for _, c := range table.Columns {
		if c == nil {
			continue
		}
		name := sampleSnake(c.Name)
		switch {
		case amount == nil && propertyNumeric(c) && sampleNameHas(name, "amount", "paid", "total", "sum", "value", "payment"):
			amount = c
		case paid == nil && dateDatabaseType(NormalizeDatabaseType(c.Type)):
			paid = c
		}
	}
	if amount == nil {
		return
	}
	r, _ := tableDateRange(renewals)
	renewalPlan := clubReferenceTo(schema, renewals, club.tiers)
	renewalMember := clubReferenceTo(schema, renewals, club.members)
	paymentMember := clubReferenceTo(schema, table, club.members)
	priceOf := func(renewal map[string]any) (float64, bool) {
		var plan any
		if renewalPlan != nil {
			plan = renewal[renewalPlan.Name]
		}
		if plan == nil && renewalMember != nil && club.memberPlan != nil {
			plan = clubCell(club.members.SampleRows, renewal[renewalMember.Name], club.memberPlan)
		}
		price, ok := sampleNumber(clubCell(club.tiers.SampleRows, plan, club.price))
		if ok && club.annual && !annualColumn(sampleSnake(club.price.Name)) {
			price *= 12 // a year of a monthly price
		}
		return price, ok && price > 0
	}
	type slot struct {
		id    int
		total float64
		start time.Time
	}
	var current, ended []slot
	today := sampleToday()
	for i, renewal := range renewals.SampleRows {
		start, okStart := clubDay(renewal[r.start.Name])
		end, okEnd := clubDay(renewal[r.end.Name])
		price, okPrice := priceOf(renewal)
		if !okStart || !okEnd || !okPrice || start.After(today) {
			continue // a renewal yet to start isn't paid
		}
		s := slot{id: i + 1, total: price, start: start}
		if end.Before(today) {
			ended = append(ended, s)
			continue
		}
		share := currentPaid[len(current)%len(currentPaid)]
		s.total = math.Round(price*share/5) * 5
		if share > 0 && share < 1 && s.total <= 0 {
			s.total = math.Round(price*share*100) / 100
		}
		current = append(current, s)
	}
	var slots []slot
	for _, s := range current {
		if s.total > 0 {
			slots = append(slots, s)
		}
	}
	slots = append(slots, ended...)
	if len(slots) == 0 {
		return
	}
	// One payment a renewal; more than that pay the ended renewals in
	// instalments, never a current one twice.
	payments := map[int][]int{}
	paidCurrent := len(slots) - len(ended)
	for i := range rows {
		k := i
		switch {
		case i < len(slots):
		case len(ended) > 0:
			k = paidCurrent + (i-len(slots))%len(ended)
		default:
			k = (i - len(slots)) % len(slots)
		}
		payments[k] = append(payments[k], i)
	}
	for k, s := range slots {
		list := payments[k]
		for n, i := range list {
			row := rows[i]
			row[renewalCol.Name] = float64(s.id)
			if paymentMember != nil && renewalMember != nil {
				if member := renewals.SampleRows[s.id-1][renewalMember.Name]; member != nil {
					row[paymentMember.Name] = member
				}
			}
			share := math.Round(s.total/float64(len(list))*100) / 100
			if n == len(list)-1 {
				share = math.Round((s.total-share*float64(len(list)-1))*100) / 100
			}
			if integer := NormalizeDatabaseType(amount.Type) == "integer"; integer {
				share = math.Round(share)
			}
			row[amount.Name] = share
			if paid != nil {
				day := s.start.AddDate(0, 0, n*7+i%3)
				if day.After(today) {
					day = today
				}
				propertySetDate(row, paid, day)
			}
		}
	}
}

type

// clubStock is a stockroom's products with a reorder level and the
// movements their stock on hand totals.
clubStock struct {
	products  *DatabaseTable
	reorder   *DatabaseColumn
	movements *DatabaseTable
	product   *DatabaseColumn // movements' reference to products
	qty       *DatabaseColumn
	direction *DatabaseColumn // nil when quantities are signed
	moved     *DatabaseColumn // movements' date, nil without one
}

// reorderColumn is a product's reorder level, or nil.
func reorderColumn(table *DatabaseTable) *DatabaseColumn {
	for _, c := range table.Columns {
		if c != nil && propertyNumeric(c) && sampleNameHas(sampleSnake(c.Name), "reorder", "reorder_level", "reorder_point", "min_stock", "minimum", "par", "par_level", "threshold", "low") {
			return c
		}
	}
	return nil
}

// quantityColumn is a row's quantity, or nil.
func quantityColumn(table *DatabaseTable) *DatabaseColumn {
	for _, c := range table.Columns {
		if c != nil && propertyNumeric(c) && sampleNameHas(sampleSnake(c.Name), "qty", "quantity", "units", "count", "amount") {
			return c
		}
	}
	return nil
}

// directionIn reports whether a movement's direction adds stock (In,
// Received) and, as known, whether it is one of the two kinds at all.
func directionIn(value any) (in, known bool) {
	text := strings.ToLower(strings.TrimSpace(sampleCellString(value)))
	switch text {
	case "in", "stock in", "received", "receipt", "purchase", "purchased", "restock", "inbound", "delivery", "delivered":
		return true, true
	case "out", "stock out", "sold", "sale", "issued", "used", "shipped", "outbound", "dispatched", "dispatch", "write-off", "damaged":
		return false, true
	}
	return false, false
}

// sampleCellString is a cell's text, numbers written plainly.
func sampleCellString(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case nil:
		return ""
	}
	if n, ok := sampleNumber(value); ok {
		return strconv.FormatFloat(n, 'f', -1, 64)
	}
	return ""
}

// readStock finds schema's products and movements, or ok false.
func readStock(schema DatabaseSchema, skip *DatabaseTable) (s clubStock, ok bool) {
	for _, t := range schema.Tables {
		if t == nil {
			continue
		}
		if reorder := reorderColumn(t); reorder != nil {
			s.products, s.reorder = t, reorder
			break
		}
	}
	if s.products == nil {
		return s, false
	}
	for _, t := range schema.Tables {
		if t == nil || t.Key() == s.products.Key() || skip != nil && t.Key() == skip.Key() {
			continue
		}
		product := clubReferenceTo(schema, t, s.products)
		qty := quantityColumn(t)
		if product == nil || qty == nil || statusColumn(t) != nil {
			continue
		}
		s.movements, s.product, s.qty = t, product, qty
		for _, c := range t.Columns {
			if c == nil {
				continue
			}
			if s.direction == nil && NormalizeDatabaseType(c.Type) == "text" && sampleNameHas(sampleSnake(c.Name), "direction", "type", "kind", "movement", "in_out") {
				s.direction = c
			}
			if s.moved == nil && dateDatabaseType(NormalizeDatabaseType(c.Type)) {
				s.moved = c
			}
		}
		break
	}
	return s, true
}

// onHand is each product's (by id) stock: the movements in, less those out.
func (s clubStock) onHand() map[int]float64 {
	out := map[int]float64{}
	if s.movements == nil {
		return out
	}
	for _, row := range s.movements.SampleRows {
		id, ok := sampleNumber(row[s.product.Name])
		qty, okQty := sampleNumber(row[s.qty.Name])
		if !ok || !okQty {
			continue
		}
		if s.direction != nil {
			in, known := directionIn(row[s.direction.Name])
			if !known {
				continue
			}
			if !in {
				qty = -math.Abs(qty)
			}
		}
		out[int(id)] += qty
	}
	return out
}

// statusColumn is a purchase order's status: a column whose choices
// name an order received, or nil.
func statusColumn(table *DatabaseTable) *DatabaseColumn {
	for _, c := range table.Columns {
		if c == nil {
			continue
		}
		for _, choice := range c.ChoiceList() {
			if in, known := directionIn(choice); known && in && !strings.EqualFold(choice, "in") {
				return c
			}
		}
	}
	return nil
}

// purchaseOrders reports whether table is orders placed with
// suppliers, not a shop's customers' orders: its name says so, or it
// refers to suppliers.
func purchaseOrders(schema DatabaseSchema, table *DatabaseTable) bool {
	row := sampleRow{words: sampleWords(firstNonEmpty(table.Key(), table.Name))}
	if row.tableIs("purchase", "restock", "reorder", "procurement", "po") || row.supplierTable() {
		return true
	}
	for _, c := range tableReferenceColumns(table) {
		if target, ok := schema.ReferencedTable(c); ok && (sampleRow{words: sampleWords(firstNonEmpty(target.Key(), target.Name))}).supplierTable() {
			return true
		}
	}
	return false
}

var

// openWords are an order's statuses before it arrives.
openWords = []string{"ordered", "on order", "pending", "open", "placed", "sent", "submitted", "awaiting delivery", "awaiting", "in transit", "draft", "requested", "approved"}

// settleStock settles table's rows when it is a stockroom's purchase
// orders: open orders are for products at or below their reorder level,
// for enough to bring them above it; a received order is a stock-in
// movement's product, quantity and supplier, ordered days before it came.
func settleStock(schema DatabaseSchema, table *DatabaseTable, rows []map[string]any) {
	status := statusColumn(table)
	if status == nil || !purchaseOrders(schema, table) {
		return
	}
	stock, ok := readStock(schema, table)
	if !ok {
		return
	}
	product := clubReferenceTo(schema, table, stock.products)
	qty := quantityColumn(table)
	if product == nil || qty == nil {
		return
	}
	var ordered *DatabaseColumn
	for _, c := range table.Columns {
		if c != nil && dateDatabaseType(NormalizeDatabaseType(c.Type)) {
			ordered = c
			break
		}
	}
	onHand := stock.onHand()
	var low []int
	for i, row := range stock.products.SampleRows {
		level, ok := sampleNumber(row[stock.reorder.Name])
		if ok && onHand[i+1] <= level {
			low = append(low, i+1)
		}
	}
	// The stock-in movements, latest first as generated.
	var ins []map[string]any
	if stock.movements != nil {
		for _, row := range stock.movements.SampleRows {
			if stock.direction == nil {
				if q, ok := sampleNumber(row[stock.qty.Name]); ok && q > 0 {
					ins = append(ins, row)
				}
				continue
			}
			if in, known := directionIn(row[stock.direction.Name]); known && in {
				ins = append(ins, row)
			}
		}
	}
	var supplier, movementSupplier *DatabaseColumn
	for _, c := range tableReferenceColumns(table) {
		if c == product {
			continue
		}
		if target, ok := schema.ReferencedTable(c); ok && stock.movements != nil {
			if m := clubReferenceTo(schema, stock.movements, target); m != nil {
				supplier, movementSupplier = c, m
				break
			}
		}
	}
	integer := NormalizeDatabaseType(qty.Type) == "integer"
	opened, received := 0, 0
	for i, row := range rows {
		value := strings.ToLower(strings.TrimSpace(sampleCellString(row[status.Name])))
		in, known := directionIn(value)
		switch {
		case slices.Contains(openWords, value) && len(low) > 0:
			id := low[opened%len(low)]
			opened++
			level, _ := sampleNumber(stock.products.SampleRows[id-1][stock.reorder.Name])
			need := level - onHand[id] + 1
			amount := math.Ceil((need+2*math.Max(level, 1))/5) * 5
			if !integer {
				amount = math.Ceil(amount)
			}
			row[product.Name] = float64(id)
			row[qty.Name] = amount
			if ordered != nil {
				propertySetDate(row, ordered, sampleToday().AddDate(0, 0, -(2+6*(opened-1)))) // placed lately
			}
		case known && in && received < len(ins):
			movement := ins[received]
			received++
			row[product.Name] = movement[stock.product.Name]
			if q, ok := sampleNumber(movement[stock.qty.Name]); ok {
				row[qty.Name] = math.Abs(q)
			}
			if supplier != nil && movement[movementSupplier.Name] != nil {
				row[supplier.Name] = movement[movementSupplier.Name]
			}
			if ordered != nil && stock.moved != nil {
				if day, ok := clubDay(movement[stock.moved.Name]); ok {
					propertySetDate(row, ordered, day.AddDate(0, 0, -(4+i%5)))
				}
			}
		}
	}
}

// settleRegenerated settles a row generated again to pass a check as
// the first rows were: a deal's contact works at its company, a grade's
// course is one its student takes.
func settleRegenerated(schema DatabaseSchema, table *DatabaseTable, rows []map[string]any) {
	settleBelongsTo(schema, table, rows)     // invoices.go
	settleEnrolledParts(schema, table, rows) // aged.go
}

// enrolColumn reports whether a school's date column is when a
// student enrolled.
func (s sampleRow) enrolColumn(name string) bool {
	return s.domain == sampleDomainSchool && s.tableIs("student", "pupil", "learner", "enrolment", "enrollment") && sampleNameHas(name, "enrolled", "enrolment", "enrollment", "enrolled_on", "registered", "admitted", "joined", "started", "start")
}

// enrolDate is row index's enrolment: days into the school year that
// holds today, never after today.
func enrolDate(index int) time.Time {
	today := sampleToday()
	year := today.Year()
	if today.Month() < time.September {
		year--
	}
	day := time.Date(year, time.September, 1, 0, 0, 0, 0, today.Location()).AddDate(0, 0, enrolOffsets[index%len(enrolOffsets)])
	if day.After(today) {
		return today
	}
	return day
}

func init() {
	sampleDomainWords[sampleDomainClub] = []string{"club", "membership", "memberships", "renewal", "subscriber"}
}
