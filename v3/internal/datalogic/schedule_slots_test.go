package datalogic

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// weekOf is a moment in the week from Monday 16 March 2026, day 0, at h:m.
func weekOf(day, h, m int) time.Time {
	return time.Date(2026, time.March, 16+day, h, m, 0, 0, time.Local)
}

// on2026 is a moment in 2026.
func on2026(month time.Month, day, h, m int) time.Time {
	return time.Date(2026, month, day, h, m, 0, 0, time.Local)
}

// scheduleFrom reads a schedule from JSON as a data file gives it.
func scheduleFrom(t *testing.T, text string) dataobject.Schedule {
	t.Helper()
	var schedule dataobject.Schedule
	if err := json.Unmarshal([]byte(text), &schedule); err != nil {
		t.Fatalf("%s: %v", text, err)
	}
	return schedule
}

func slotKeys(slots []Slot) string {
	keys := make([]string, len(slots))
	for i, slot := range slots {
		keys[i] = slot.Key()
	}
	return strings.Join(keys, " ")
}

func slotFor(t *testing.T, key string) Slot {
	t.Helper()
	slot, ok := ParseSlot(key)
	if !ok {
		t.Fatalf("no slot %q", key)
	}
	return slot
}

// TestScheduleSlotsPhrasesAndProblems: a schedule's times, weekday and day of the
// month read as slots, each once and earliest first; it reads as a sentence; and what
// is wrong with one is said by its key, with the time a loose one meant.
func TestScheduleSlotsPhrasesAndProblems(t *testing.T) {
	for _, c := range []struct{ schedule, keys, phrase, problem string }{
		{`{"at": "08:00"}`, "08:00", "Every day at 08:00", ""},
		{`{"at": "8:00", "every": "day"}`, "08:00", "Every day at 08:00", ""},
		{`{"at": ["17:00", "08:00", "8:00"]}`, "08:00 17:00", "Every day at 17:00 and 08:00", ""},
		{`{"at": "08:00", "every": "week", "on": "monday"}`, "monday 08:00", "Every Monday at 08:00", ""},
		{`{"at": ["08:00", "17:30"], "every": "Week", "on": "Fri"}`, "friday 08:00 friday 17:30", "Every Friday at 08:00 and 17:30", ""},
		{`{"at": "09:00", "on": "sundays"}`, "sunday 09:00", "Every Sunday at 09:00", ""},
		{`{"at": "08:00", "every": "week", "on": "monday", "catchUp": "week"}`, "monday 08:00 catch-up", "Every Monday at 08:00, or later that week if missed", ""},
		{`{"at": "08:00", "every": "week", "on": "monday", "catchUp": "day"}`, "monday 08:00", "Every Monday at 08:00", ""},
		{`{"at": "08:00", "every": "month", "on": 1}`, "1st 08:00", "On the 1st of each month at 08:00, or later that month if missed", ""},
		{`{"at": "08:00", "every": "month", "on": "15"}`, "15th 08:00", "On the 15th of each month at 08:00, or later that month if missed", ""},
		{`{"at": ["17:00", "08:00"], "every": "Month", "on": "the 22nd"}`, "22nd 08:00 22nd 17:00", "On the 22nd of each month at 17:00 and 08:00, or later that month if missed", ""},
		{`{"at": "08:00", "every": "month", "on": 11}`, "11th 08:00", "On the 11th of each month at 08:00, or later that month if missed", ""},
		{`{"at": "08:00", "every": "month", "on": "Last day"}`, "last 08:00", "On the last day of each month at 08:00, or later that month if missed", ""},
		{`{"at": "08:00", "on": 31}`, "31st 08:00", "On the 31st of each month at 08:00, or later that month if missed", ""},
		{`{"at": "08:00", "every": "month", "catchUp": "month", "on": 3}`, "3rd 08:00", "On the 3rd of each month at 08:00, or later that month if missed", ""},
		{`{"at": "08:00", "every": "week"}`, "", "Every … at 08:00", `on: a weekly schedule needs a weekday, such as "monday"`},
		{`{"at": "08:00", "every": "week", "on": "funday"}`, "", "Every Funday at 08:00", `on: "funday" is not a weekday`},
		{`{"at": "08:00", "every": "day", "on": "monday"}`, "", "Every day at 08:00", "on: a schedule that runs every day takes no weekday"},
		{`{"at": "08:00", "every": "year"}`, "", "Every day at 08:00", `every: a schedule runs every "day", every "week" or every "month"`},
		{`{"at": ["08:00", "5pm"]}`, "", "Every day at 08:00 and 5pm", `at[1]: "5pm" is not a 24-hour time of day; use "17:00"`},
		{`{"at": []}`, "", "Every day at …", "at: the list has no time"},
		{`{"at": "8am"}`, "", "Every day at 8am", `at: "8am" is not a 24-hour time of day; use "08:00"`},
		{`{"at": "08:00", "catchUp": "week"}`, "", "Every day at 08:00", "catchUp: a schedule that runs every day catches up only on its day"},
		{`{"at": "08:00", "every": "week", "on": "monday", "catchUp": "month"}`, "", "Every Monday at 08:00", `catchUp: "month" is not a catch-up; use "week"`},
		{`{"at": "08:00", "every": "month"}`, "", "On … of each month at 08:00, or later that month if missed", `on: a monthly schedule needs a day of the month, 1 to 31, or "last"`},
		{`{"at": "08:00", "every": "month", "on": 32}`, "", "On … of each month at 08:00, or later that month if missed", `on: "32" is not a day of the month; use 1 to 31, or "last"`},
		{`{"at": "08:00", "every": "month", "on": "monday"}`, "", "On … of each month at 08:00, or later that month if missed", `on: a monthly schedule runs on a day of the month, not a weekday; use 1 to 31 or "last", or set every to "week" to run every Monday`},
		{`{"at": "08:00", "every": "month", "on": 1, "catchUp": "week"}`, "", "On the 1st of each month at 08:00, or later that month if missed", `catchUp: a monthly schedule always catches up a missed run later in the month; leave catchUp out (not "week")`},
	} {
		schedule := scheduleFrom(t, c.schedule)
		slots, problems := Slots(schedule)
		if got := slotKeys(slots); got != c.keys {
			t.Errorf("%s: slots %q, want %q", c.schedule, got, c.keys)
		}
		if got := Phrase(schedule); got != c.phrase {
			t.Errorf("%s reads %q, want %q", c.schedule, got, c.phrase)
		}
		problem := ""
		if len(problems) > 0 {
			problem = problems[0].Key + ": " + problems[0].Message
		}
		if (c.problem == "") != (problem == "") || !strings.HasPrefix(problem, c.problem) {
			t.Errorf("%s: problem %q, want %q", c.schedule, problem, c.problem)
		}
		for _, slot := range slots {
			if back, ok := ParseSlot(slot.Key()); !ok || back != slot {
				t.Errorf("%s: %q reads back as %+v %v", c.schedule, slot.Key(), back, ok)
			}
		}
	}
	for _, key := range []string{"08:00 catch-up", "32nd 08:00", "0th 08:00", "lastly 08:00", "funday 08:00", "monday 25:00"} {
		if _, ok := ParseSlot(key); ok {
			t.Errorf("%q is a key", key)
		}
	}
	for key, want := range map[string]string{
		"08:00":                 "08:00",
		"monday 08:00":          "Monday 08:00",
		"monday 08:00 catch-up": "Monday 08:00 (or later that week)",
		"last 08:00":            "the last day of the month 08:00 (or later that month)",
		"1st 08:00":             "the 1st of the month 08:00 (or later that month)",
	} {
		if got := slotFor(t, key).Label(); got != want {
			t.Errorf("%q is labelled %q, want %q", key, got, want)
		}
	}
}

// TestLooseTimesGetAFix: a time that is not on a 24-hour clock is given the one it
// likely meant, and one with no clear meaning none.
func TestLooseTimesGetAFix(t *testing.T) {
	for text, want := range map[string]string{
		"8am": "08:00", "8 pm": "20:00", "12am": "00:00", "12pm": "12:00", "8.30": "08:30",
		"0830": "08:30", "8h30": "08:30", "8": "08:00", "8:00": "08:00", "8:30 p.m.": "20:30",
		"25:00": "", "13pm": "", "noon": "", "": "", "8:61": "",
	} {
		got, ok := TimeOfDayFix(text)
		if got != want || ok != (want != "") {
			t.Errorf("%q is fixed as %q %v, want %q", text, got, ok, want)
		}
	}
	for text, want := range map[string]string{"8:00": "08:00", "23:59": "23:59", "08:00:00": "08:00", "08:00:30": "", "24:00": "", "8am": ""} {
		if got, _ := TimeOfDay(text); got != want {
			t.Errorf("%q reads %q, want %q", text, got, want)
		}
	}
}

// TestMonthEnds: "last" runs on 31 January, 28 February and, in a leap year, 29
// February; the 31st runs on a 30-day month's 30th and on February's last day, the
// 30th too; December's runs come round in January.
func TestMonthEnds(t *testing.T) {
	for _, c := range []struct {
		on        string
		day       time.Time
		runs      bool
		occurs    string // the run that has come by 09:00 that day
		nextAfter string // when it runs next after running that day
	}{
		{"last", on2026(time.January, 31, 9, 0), true, "2026-01-31", "2026-02-28 08:00"},
		{"last", on2026(time.January, 30, 9, 0), false, "2025-12-31", "2026-01-31 08:00"},
		{"last", on2026(time.February, 28, 9, 0), true, "2026-02-28", "2026-03-31 08:00"},
		{"last", time.Date(2028, time.January, 31, 9, 0, 0, 0, time.Local), true, "2028-01-31", "2028-02-29 08:00"},
		{"last", time.Date(2028, time.February, 28, 9, 0, 0, 0, time.Local), false, "2028-01-31", "2028-02-29 08:00"},
		{"31st", on2026(time.April, 30, 9, 0), true, "2026-04-30", "2026-05-31 08:00"},
		{"31st", on2026(time.March, 30, 9, 0), false, "2026-02-28", "2026-03-31 08:00"},
		{"31st", on2026(time.January, 31, 9, 0), true, "2026-01-31", "2026-02-28 08:00"},
		{"30th", on2026(time.February, 28, 9, 0), true, "2026-02-28", "2026-03-30 08:00"},
		{"15th", on2026(time.January, 5, 9, 0), false, "2025-12-15", "2026-01-15 08:00"},
		{"15th", on2026(time.December, 15, 9, 0), true, "2026-12-15", "2027-01-15 08:00"},
	} {
		s := slotFor(t, c.on+" 08:00")
		if got := s.onDay(c.day); got != c.runs {
			t.Errorf("the %s on %s runs %v, want %v", c.on, c.day.Format("2 Jan 2006"), got, c.runs)
		}
		if got := s.Occurrence(c.day); got != c.occurs {
			t.Errorf("the %s on %s is for %s, want %s", c.on, c.day.Format("2 Jan 2006"), got, c.occurs)
		}
		if got := s.Next(c.day.Format(time.DateOnly), c.day).Format("2006-01-02 15:04"); got != c.nextAfter {
			t.Errorf("the %s run on %s runs next %s, want %s", c.on, c.day.Format("2 Jan 2006"), got, c.nextAfter)
		}
	}
	s := slotFor(t, "1st 08:00")
	if got := s.Occurrence(on2026(time.April, 1, 7, 59)); got != "2026-03-01" {
		t.Errorf("at 07:59 on 1 April it is for %s", got)
	}
	if got := s.RanFor(on2026(time.April, 1, 8, 0)); got != "2026-04-01" {
		t.Errorf("at 08:00 on 1 April it runs for %s", got)
	}
	if got := s.Next("2026-03-01", on2026(time.April, 1, 7, 0)); !got.Equal(on2026(time.April, 1, 8, 0)) {
		t.Errorf("after March's, at 07:00 on 1 April it runs next %s", got)
	}
}

// TestWhenAWeeklyCatchUpRunsNext: missed, it runs now; run, it runs next Monday; and
// a record from the future, the clock having gone back, runs it now.
func TestWhenAWeeklyCatchUpRunsNext(t *testing.T) {
	slot := slotFor(t, "monday 08:00 catch-up")
	for _, c := range []struct {
		last      string
		now, want time.Time
	}{
		{"", weekOf(2, 9, 0), weekOf(2, 9, 0)},
		{"2026-03-16", weekOf(2, 9, 0), weekOf(7, 8, 0)},
		{"2026-03-22", weekOf(7, 7, 0), weekOf(7, 8, 0)},
		{"2026-03-17", weekOf(0, 7, 0), weekOf(0, 7, 0)},
		{"", weekOf(0, 7, 0), weekOf(0, 7, 0)},
	} {
		if got := slot.Next(c.last, c.now); !got.Equal(c.want) {
			t.Errorf("after %q at %s it next runs %s, want %s", c.last, c.now.Format("Mon 2 15:04"), got.Format("Mon 2 15:04"), c.want.Format("Mon 2 15:04"))
		}
	}
	if got := slot.RanFor(weekOf(2, 9, 0)); got != "2026-03-16" {
		t.Errorf("a catch-up on Wednesday runs for %s", got)
	}
	daily := slotFor(t, "08:00")
	if got := daily.Next("2026-03-16", weekOf(0, 9, 0)); !got.Equal(weekOf(1, 8, 0)) {
		t.Errorf("a daily slot that ran today runs next %s", got.Format("Mon 2 15:04"))
	}
	if got := daily.Next("", weekOf(0, 7, 0)); !got.Equal(weekOf(0, 8, 0)) {
		t.Errorf("a daily slot before its time runs next %s", got.Format("Mon 2 15:04"))
	}
	if got := fmt.Sprint(slotFor(t, "friday 17:00").Next("", weekOf(0, 9, 0)).Format("Mon 2 15:04")); got != "Fri 20 17:00" {
		t.Errorf("a Friday slot on Monday runs next %s", got)
	}
}
