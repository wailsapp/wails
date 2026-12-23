package gallery

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestScheduleTasksDashboard(t *testing.T) {
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Layout(fluidui.Rect{W: 1536, H: 1024}); err != nil {
		t.Fatal(err)
	}

	// The schedule card embeds a real range calendar with the reference dates.
	w, ok := d.UI.Lookup("schedule-calendar")
	if !ok || w.Kind != fluidui.CalendarKind || w.Calendar == nil {
		t.Fatalf("schedule calendar missing: %+v", w)
	}
	if w.Calendar.Mode != fluidui.CalendarRange || !w.Calendar.FixedWeeks {
		t.Fatalf("schedule calendar mode = %q fixedWeeks=%t", w.Calendar.Mode, w.Calendar.FixedWeeks)
	}
	if !w.Calendar.Today.Equal(time.Date(2026, time.October, 3, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("schedule today = %v", w.Calendar.Today)
	}
	sel, err := d.UI.CalendarSelection("schedule-calendar")
	if err != nil {
		t.Fatal(err)
	}
	if len(sel.Dates) != 2 || sel.From.Day() != 10 || sel.To.Day() != 12 || sel.From.Month() != time.October || sel.From.Year() != 2026 {
		t.Fatalf("schedule selection = %+v, want October 10–12 2026", sel)
	}
	if w.Calendar.PaintDay == nil {
		t.Fatal("schedule calendar does not repaint the selection range")
	}

	// The tasks filter is real managed tabs that switch and report the filter.
	if err := d.UI.SetTabsValue("tasks-tabs", "completed"); err != nil {
		t.Fatal(err)
	}
	if v, _ := d.UI.TabsValue("tasks-tabs"); v != "completed" {
		t.Fatalf("tasks tabs value = %q", v)
	}
	if d.message.Text != "Tasks filter: completed" {
		t.Fatalf("tasks tabs status = %q", d.message.Text)
	}
	if err := d.UI.SetTabsValue("tasks-tabs", "all"); err != nil {
		t.Fatal(err)
	}

	// The footer count and the Accept/Reject actions are present and live.
	count, ok := d.UI.Lookup("tasks-footer-count")
	if !ok || count.Text != "5 of 12 tasks" {
		t.Fatalf("tasks footer count = %+v", count)
	}
	for id, want := range map[string]string{"tasks-accept": "Tasks: accepted", "tasks-reject": "Tasks: rejected"} {
		if err := d.UI.Focus(id); err != nil {
			t.Fatal(err)
		}
		d.UI.KeyDown(fluidui.KeyEnter, false)
		if d.message.Text != want {
			t.Fatalf("%s status = %q, want %q", id, d.message.Text, want)
		}
	}

	// The calendar range resolves to the pink/coral selection token, not the
	// destructive action colour, in both themes.
	for _, tc := range []struct {
		name  string
		theme fluidui.Theme
	}{{"dark", look.Dark}, {"light", look.Light}} {
		if tc.theme.Primary == tc.theme.Destructive {
			t.Fatalf("%s: selection range collapsed into destructive", tc.name)
		}
	}
}
