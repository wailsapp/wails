package importer_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/importer"
)

// clubTables are members and their bookings, with totals of the bookings since the
// start of each period, and one up to now.
const clubTables = `"database": {"tables": [
	{"id": "members", "columns": [{"name": "name", "type": "text"}],
	 "computedColumns": [
		{"name": "this_week", "computed": "count(bookings where created >= now.weekStart)"},
		{"name": "this_month", "computed": "count(bookings where created >= now.monthStart and created <= now.monthEnd)"},
		{"name": "this_quarter", "computed": "count(bookings where created >= now.quarterStart)"},
		{"name": "this_year", "computed": "count(bookings where created >= now.yearStart)"},
		{"name": "so_far", "computed": "count(bookings where created <= now)"}],
	 "sampleRows": [{"name": "Ada"}]},
	{"id": "bookings", "columns": [{"name": "member", "type": "reference", "references": "members"}, {"name": "created", "type": "datetime"}]}]}`

// A computed value that counts another table's records from the day a week, month,
// quarter or year starts comes across, now that a data file reads now.weekStart and
// the other days a period starts and ends on, and so does one up to now itself, the
// moment. Over the corpus, no computed value is left behind: the gyms' classes this
// month, which end at now, came across last.
func TestAComputedValueOverAPeriodComesAcross(t *testing.T) {
	member := object(t, withData(t, project(``, clubTables)), "member")
	var came []string
	for _, value := range member.Computed {
		came = append(came, value.ID)
	}
	if want := []string{"this_week", "this_month", "this_quarter", "this_year", "so_far"}; !slices.Equal(came, want) {
		t.Errorf("computed values %v came across, want %v", came, want)
	}
	if left := notesAbout(withData(t, project(``, clubTables)), "table members computed so_far"); len(left) != 0 {
		t.Errorf("a total up to now left %v", left)
	}
	behind := map[string]string{}
	for _, name := range slices.Sorted(maps.Keys(corpus(t))) {
		result, err := importer.Convert(corpus(t)[name], nil, importer.Options{Name: "Starter", Data: importer.NewObjects()})
		if err != nil {
			t.Fatal(err)
		}
		for _, note := range result.Notes {
			if strings.Contains(note.Property, " computed ") {
				behind[name+" "+note.Property] = note.Reason
			}
		}
	}
	for _, at := range slices.Sorted(maps.Keys(behind)) {
		t.Errorf("%s is left behind: %s", at, behind[at])
	}
	for _, gym := range []string{"dogfood10-gym", "dogfood11-gym"} {
		result, err := importer.Convert(corpus(t)[gym], nil, importer.Options{Name: "Starter", Data: importer.NewObjects()})
		if err != nil {
			t.Fatal(err)
		}
		member := object(t, result, "member")
		if !slices.ContainsFunc(member.Computed, func(value dataobject.Computed) bool { return value.ID == "attended_this_month" }) {
			t.Errorf("%s's members have no classes this month: %v", gym, member.Computed)
		}
	}
}
