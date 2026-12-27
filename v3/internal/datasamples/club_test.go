package datasamples

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"
)

// samples round 8. Tests fix the day (walkthroughDay, Wednesday 18 March
// 2026, 10:30).

// clubProject is a membership club's project, generated table by table.
func clubProject(t *testing.T, name string, count int, lines ...string) DatabaseSchema {
	t.Helper()
	if len(lines) == 0 {
		lines = []string{
			"plans: name, monthly_price real",
			"members: name, email, joined_on, plan",
			"renewals: member, plan, starts_on, ends_on",
			"payments: member, renewal, amount real, paid_on",
		}
	}
	schema := generateAll(t, name, quickSchema(t, lines...), count)
	return schema
}

// TestClubTiers: a club's plans are tiers at round prices, a year's
// price ten months', in the currency's figures; plans of another kind of
// project keep their names.
func TestClubTiers(t *testing.T) {
	setRuleNow(t, walkthroughDay)
	schema := clubProject(t, "Membership club", 5)
	if got := strings.Join(columnTexts(schema, "plans", "name"), ","); got != "Basic,Standard,Premium,Family,Student" {
		t.Errorf("plans are named %s", got)
	}
	if got := strings.Join(columnTexts(schema, "plans", "monthly_price"), ","); got != "30,45,70,90,20" {
		t.Errorf("plans cost %s", got)
	}
	// A table of tiers is a club's anywhere; a year's price is ten months'.
	schema = generateAll(t, "Gym", quickSchema(t, "tiers: title, annual_fee real"), 3)
	if got := strings.Join(columnTexts(schema, "tiers", "title")[:3], ",") + " " + strings.Join(columnTexts(schema, "tiers", "annual_fee"), ","); got != "Basic,Standard,Premium 300,450,700" {
		t.Errorf("tiers read %s", got)
	}
	// In yen, round figures of as much.
	if got, ok := (sampleRow{domain: sampleDomainClub, words: []string{"plan"}, region: "JP"}).clubNumberValue("monthly_price", 0); !ok || got != 4500 {
		t.Errorf("a yen plan costs %v (%v)", got, ok)
	}
	// A project's plans that aren't a club's keep the generic names.
	schema = generateAll(t, "Floor plans", quickSchema(t, "plans: name, area real"), 3)
	if got := strings.Join(columnTexts(schema, "plans", "name"), ","); strings.Contains(got, "Basic") {
		t.Errorf("a floor plan is named %s", got)
	}
}

// TestRenewalsRunATerm: a renewal runs a month (a year on a year's
// plan) on its member's plan; a member's renewals follow one another,
// after the member joined; some end this month, some later and a member
// has lapsed.
func TestRenewalsRunATerm(t *testing.T) {
	setRuleNow(t, walkthroughDay)
	for _, c := range []struct {
		price  string
		annual bool
	}{{"monthly_price real", false}, {"annual_price real", true}} {
		for _, count := range []int{5, 12} {
			schema := clubProject(t, "Membership club", count,
				"plans: name, "+c.price,
				"members: name, email, joined_on, plan",
				"renewals: member, plan, starts_on, ends_on")
			members, _ := schema.Table("members")
			renewals, _ := schema.Table("renewals")
			today := sampleToday()
			byMember := map[string][][2]time.Time{}
			endsThisMonth, later, lapsed := 0, 0, 0
			for i, row := range renewals.SampleRows {
				start, end := leaseDay(t, row["starts_on"]), leaseDay(t, row["ends_on"])
				want := start.AddDate(0, 1, -1)
				if c.annual {
					want = start.AddDate(1, 0, -1)
				}
				if !end.Equal(want) {
					t.Errorf("%s, %d rows: renewal %d runs %s to %s", c.price, count, i, start.Format(time.DateOnly), end.Format(time.DateOnly))
				}
				member := referencedRow(t, schema, "members", row["member"])
				if fmt.Sprint(row["plan"]) != fmt.Sprint(member["plan"]) {
					t.Errorf("%s: renewal %d is on plan %v, its member's is %v", c.price, i, row["plan"], member["plan"])
				}
				if joined := leaseDay(t, member["joined_on"]); start.Before(joined) {
					t.Errorf("%s: renewal %d starts %s, before its member joined on %s", c.price, i, start.Format(time.DateOnly), joined.Format(time.DateOnly))
				}
				byMember[fmt.Sprint(row["member"])] = append(byMember[fmt.Sprint(row["member"])], [2]time.Time{start, end})
			}
			for member, terms := range byMember {
				slices.SortFunc(terms, func(a, b [2]time.Time) int { return a[0].Compare(b[0]) })
				for k := 1; k < len(terms); k++ {
					if !terms[k][0].Equal(terms[k-1][1].AddDate(0, 0, 1)) {
						t.Errorf("%s: member %s's renewals %v don't follow one another", c.price, member, terms)
					}
				}
				switch end := terms[len(terms)-1][1]; {
				case end.Before(today):
					lapsed++
				case end.Month() == today.Month() && end.Year() == today.Year():
					endsThisMonth++
				default:
					later++
				}
			}
			if !c.annual && (endsThisMonth == 0 || later == 0 || lapsed == 0) {
				t.Errorf("%s, %d rows: %d members' renewals end this month, %d later, %d lapsed", c.price, count, endsThisMonth, later, lapsed)
			}
			if len(members.SampleRows) == 0 {
				t.Fatal("no members")
			}
		}
	}
}

// TestPaymentsMatchPlans: a payment is for its renewal's member and
// pays its renewal's plan's price, from its start and not after today; an
// ended renewal is paid in full, and of the current ones some are paid,
// one in part and one not yet.
func TestPaymentsMatchPlans(t *testing.T) {
	setRuleNow(t, walkthroughDay)
	for _, count := range []int{5, 8, 12} {
		schema := clubProject(t, "Membership club", count)
		renewals, _ := schema.Table("renewals")
		payments, _ := schema.Table("payments")
		paid := map[int]float64{}
		for i, row := range payments.SampleRows {
			renewal := referencedRow(t, schema, "renewals", row["renewal"])
			if fmt.Sprint(row["member"]) != fmt.Sprint(renewal["member"]) {
				t.Errorf("%d rows: payment %d is member %v's for member %v's renewal", count, i, row["member"], renewal["member"])
			}
			on := leaseDay(t, row["paid_on"])
			if on.Before(leaseDay(t, renewal["starts_on"])) || on.After(sampleToday()) {
				t.Errorf("%d rows: payment %d paid on %s for a renewal from %v", count, i, on.Format(time.DateOnly), renewal["starts_on"])
			}
			id, _ := sampleNumber(row["renewal"])
			amount, _ := sampleNumber(row["amount"])
			paid[int(id)] += amount
		}
		owed, part, current := 0, 0, 0
		for i, row := range renewals.SampleRows {
			plan := referencedRow(t, schema, "plans", row["plan"])
			price, _ := sampleNumber(plan["monthly_price"])
			got := math.Round(paid[i+1]*100) / 100
			switch {
			case got > price:
				t.Errorf("%d rows: renewal %d at %v was paid %v", count, i+1, price, got)
			case leaseDay(t, row["ends_on"]).Before(sampleToday()):
				if got != price {
					t.Errorf("%d rows: ended renewal %d at %v was paid %v", count, i+1, price, got)
				}
			default:
				current++
				if got < price {
					owed++
				}
				if got > 0 && got < price {
					part++
				}
			}
		}
		if current > 2 && (owed < 2 || part == 0 || owed == current) {
			t.Errorf("%d rows: of %d current renewals %d owe, %d in part", count, current, owed, part)
		}
	}
}

// TestSuppliers: a supplier is a business, every other one with its
// country's company ending, written to at an orders address; a supplier's
// contact is still a person.
func TestSuppliers(t *testing.T) {
	setRuleNow(t, walkthroughDay)
	schema := generateAll(t, "Stock tracker", quickSchema(t, "suppliers: name, email, contact_name"), 4)
	if got := strings.Join(columnTexts(schema, "suppliers", "name"), ","); got != "Northgate Supplies Ltd,Harbour Trading,Pennine Wholesale Ltd,Brightline Components" {
		t.Errorf("suppliers are named %s", got)
	}
	if got := columnTexts(schema, "suppliers", "email")[0]; got != "orders@northgatesupplies.example.com" {
		t.Errorf("a supplier's email is %s", got)
	}
	if got := columnTexts(schema, "suppliers", "contact_name")[0]; strings.Contains(got, "Northgate") {
		t.Errorf("a supplier's contact is %s", got)
	}
	if got := supplierName("DE", 0); got != "Northgate Supplies GmbH" {
		t.Errorf("a German supplier is %s", got)
	}
	if got := supplierName("BR", 0); got != "Northgate Supplies" {
		t.Errorf("a supplier with no known ending is %s", got)
	}
}

// stockLines are a stock tracker's tables.
var stockLines = []string{
	"suppliers: name, email, phone",
	"products: sku, name, price real, reorder_level integer",
	"movements: supplier, product, qty integer, direction, moved_on",
	"purchase_orders: supplier, product, quantity integer, status, ordered_on",
}

// TestEnrolmentsSpread: a school's students enrol across the school
// year, mostly at its start, never after today; a teacher keeps the usual
// dates.
func TestEnrolmentsSpread(t *testing.T) {
	setRuleNow(t, walkthroughDay)
	schema := generateAll(t, "Gradebook", quickSchema(t, "students: name, email, enrolled_on"), 12)
	start := time.Date(2025, time.September, 1, 0, 0, 0, 0, sampleToday().Location())
	days := map[string]bool{}
	january := 0
	for i, cell := range columnTexts(schema, "students", "enrolled_on") {
		day := leaseDay(t, cell)
		if day.Before(start) || day.After(sampleToday()) {
			t.Errorf("student %d enrolled on %s", i, cell)
		}
		if day.Year() == 2026 {
			january++
		}
		days[cell] = true
	}
	if len(days) < 10 || january == 0 || january > 3 {
		t.Errorf("enrolments on %d days, %d in the new year", len(days), january)
	}
	if got := enrolDate(0); !got.Equal(start) {
		t.Errorf("the first student enrolled on %s", got.Format(time.DateOnly))
	}
	// A school's teachers start when they started.
	schema = generateAll(t, "Gradebook", quickSchema(t, "teachers: name, started_on"), 5)
	for i, cell := range columnTexts(schema, "teachers", "started_on") {
		if leaseDay(t, cell).Equal(enrolDate(i)) && i > 0 {
			t.Errorf("teacher %d started on the school year's %s", i, cell)
		}
	}
}
