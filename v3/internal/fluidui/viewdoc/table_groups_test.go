package viewdoc

import (
	"testing"
	"time"
)

func TestGroupLabelsNameTheirPeriodNearToday(t *testing.T) {
	now := time.Date(2027, 1, 6, 15, 0, 0, 0, time.UTC) // a Wednesday
	day := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }
	for _, c := range []struct {
		day    time.Time
		period string
		want   string
	}{
		{day(2027, 1, 6), GroupByDay, "Today"},
		{day(2027, 1, 5), GroupByDay, "Yesterday"},
		{day(2027, 1, 7), GroupByDay, "Tomorrow"},
		{day(2027, 1, 11), GroupByDay, "Mon 11 Jan"},
		{day(2026, 12, 21), GroupByDay, "Mon 21 Dec 2026"},
		{day(2027, 1, 4), GroupByWeek, "This week"},
		{day(2026, 12, 28), GroupByWeek, "Last week"},
		{day(2027, 1, 11), GroupByWeek, "Next week"},
		{day(2027, 2, 1), GroupByWeek, "Week of 1 Feb"},
		{day(2027, 3, 1), GroupByMonth, "March 2027"},
		{day(2027, 4, 1), GroupByQuarter, "Q2 2027"},
	} {
		if got := GroupLabel(c.day, c.period, now); got != c.want {
			t.Errorf("%s of %s: %q, want %q", c.period, c.day.Format("2 Jan 2006"), got, c.want)
		}
	}
}

func TestADateGroupsByTheWeekItFallsInFromMonday(t *testing.T) {
	now := time.Date(2027, 1, 6, 9, 0, 0, 0, time.UTC)
	rows := []map[string]string{{"due": "2027-01-10"}, {"due": "2027-01-04T08:30:00Z"}, {"due": "2027-01-11"}, {"due": ""}}
	view := TableView{GroupBy: "due", GroupPeriod: GroupByWeek}
	field := func(row int, name string) (string, bool) { value, ok := rows[row][name]; return value, ok }
	shown := view.Rows(len(rows), field, "", "", nil)
	groups := view.Groups(shown, field, now)
	var got []string
	for _, g := range groups {
		got = append(got, g.Summary("task", "tasks"))
		got[len(got)-1] = g.Label + " " + got[len(got)-1]
	}
	want := []string{"This week · 2 tasks", "Next week · 1 task", "No date · 1 task"}
	if len(got) != len(want) {
		t.Fatalf("groups %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("group %d: %q, want %q", i, got[i], want[i])
		}
	}
}

func TestAGroupIsCalledWhatItsDataSourceHolds(t *testing.T) {
	for rows, want := range map[string][2]string{
		"tasks.rows": {"task", "tasks"}, "entries.rows": {"entry", "entries"}, "classes.rows": {"class", "classes"},
		"purchaseOrders.rows": {"purchase order", "purchase orders"}, "stock.rows": {"stock", "stocks"}, "": {"row", "rows"},
	} {
		if one, many := GroupNouns(rows); one != want[0] || many != want[1] {
			t.Errorf("%q: %s and %s, want %s and %s", rows, one, many, want[0], want[1])
		}
	}
}

func TestAGroupingThatCannotBeReadIsSaid(t *testing.T) {
	n := &Node{ID: "t", Type: "table", Props: map[string]any{"columns": []any{"Name"}, "groupBy": "due", "groupByPeriod": "fortnight"}}
	if _, issues := ReadTableView(n); len(issues) != 1 || issues[0].Property != "groupByPeriod" {
		t.Errorf("issues %v, want one on groupByPeriod", issues)
	}
	n.Props = map[string]any{"columns": []any{"Name"}, "groupTotal": "amount"}
	if _, issues := ReadTableView(n); len(issues) != 1 || issues[0].Property != "groupTotal" || !issues[0].Note {
		t.Errorf("issues %v, want a note on groupTotal", issues)
	}
}

func TestARowButtonsIconIsAnIconItNames(t *testing.T) {
	buttons, err := ParseRowButtons(Props{"rowActions": []any{"done = Done", "open = Open"}, "rowActionIcons": map[string]any{"done": "check", "open": "none"}})
	if err != nil || buttons[0].Icon != "check" || buttons[1].Icon != "" {
		t.Fatalf("buttons %+v (%v): want done with check, open with none", buttons, err)
	}
	if kept, err := ParseRowButtons(Props{"rowActions": []any{"done = Done"}, "rowActionIcons": map[string]any{"done": "no-such-icon"}}); err == nil || len(kept) != 1 || kept[0].Icon != "" {
		t.Errorf("an icon that is not a Lucide icon: buttons %+v, %v; want the button without it, and an error", kept, err)
	}
	if _, err := ParseRowButtons(Props{"rowActions": []any{"done = Done"}, "rowActionIcons": map[string]any{"archive": "box"}}); err == nil {
		t.Error("an icon for a button the table does not have was taken")
	}
}
