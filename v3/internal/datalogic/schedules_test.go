package datalogic

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// keyed is a schedule with id whose one slot is key, which logs the day and time it
// ran for.
func keyed(t *testing.T, id, key string) dataobject.Schedule {
	t.Helper()
	slot := slotFor(t, key)
	schedule := dataobject.Schedule{ID: id, At: json.RawMessage(fmt.Sprintf("%q", slot.At)), Actions: []json.RawMessage{json.RawMessage(`{"type": "log", "params": {"message": "${event.date} ${event.at}"}}`)}}
	if slot.On != "" {
		schedule.On = json.RawMessage(fmt.Sprintf("%q", slot.On))
		schedule.Every = EveryWeek
		if slot.monthly() {
			schedule.Every = EveryMonth
		} else if slot.CatchUp {
			schedule.CatchUp = CatchUpWeek
		}
	}
	return schedule
}

func notes(schedules ...dataobject.Schedule) *dataobject.Object {
	return &dataobject.Object{File: "note", Version: dataobject.Version, Name: "Note", Table: "notes", Fields: []dataobject.Field{
		{ID: "id", Name: "ID", Type: "int", Key: true},
		{ID: "text", Name: "Text", Type: "string"},
	}, Schedules: schedules}
}

// launch is the application starting at now with schedules, what ran kept in ran, and
// checking them once: the keys of the slots that ran, in order, and what they logged.
func launch(t *testing.T, ran ScheduleStore, now time.Time, schedules ...dataobject.Schedule) (keys, logged []string) {
	t.Helper()
	memory, err := NewMemory(notes(schedules...))
	if err != nil {
		t.Fatal(err)
	}
	logic, _ := memory.Logic("note")
	for _, run := range NewSchedules([]*Logic{logic}, memory, ran).Run(now) {
		if len(run.Effects.Problems) > 0 {
			t.Errorf("%s: %v", run.Schedule, run.Effects.Problems)
		}
		keys = append(keys, run.Slot.Key())
		for _, line := range run.Effects.Logs {
			logged = append(logged, line.Message)
		}
	}
	return keys, logged
}

// TestSchedulesRunOncePerSlot: each slot runs once on its day once its time has come;
// a launch after its time catches it up that day, once, earliest first; a restart
// does not repeat one; a day the application was closed is missed; and a weekly slot
// runs on its weekday only.
func TestSchedulesRunOncePerSlot(t *testing.T) {
	ran := &MemoryRan{}
	daily := scheduleFrom(t, `{"id": "twice", "at": ["17:00", "08:00"], "actions": [{"type": "log", "params": {"message": "${event.date} ${event.at}"}}]}`)
	weekly := keyed(t, "monday", "monday 08:00")
	for _, c := range []struct {
		now          time.Time
		want, logged []string
	}{
		{weekOf(0, 7, 59), nil, nil},
		{weekOf(0, 8, 0), []string{"08:00", "monday 08:00"}, []string{"2026-03-16 08:00", "2026-03-16 08:00"}},
		{weekOf(0, 9, 0), nil, nil},
		{weekOf(0, 18, 0), []string{"17:00"}, []string{"2026-03-16 17:00"}},
		{weekOf(1, 7, 0), nil, nil},
		{weekOf(1, 20, 0), []string{"08:00", "17:00"}, []string{"2026-03-17 08:00", "2026-03-17 17:00"}},
		{weekOf(1, 20, 1), nil, nil},
		// Wednesday was missed: Thursday's launch runs Thursday's, not Wednesday's.
		{weekOf(3, 9, 0), []string{"08:00"}, []string{"2026-03-19 08:00"}},
		{weekOf(6, 23, 0), []string{"08:00", "17:00"}, []string{"2026-03-22 08:00", "2026-03-22 17:00"}},
		{weekOf(7, 8, 30), []string{"08:00", "monday 08:00"}, []string{"2026-03-23 08:00", "2026-03-23 08:00"}},
	} {
		keys, logged := launch(t, ran, c.now, daily, weekly)
		if !slices.Equal(keys, c.want) || !slices.Equal(logged, c.logged) {
			t.Errorf("a launch on %s ran %q, logging %q; want %q, %q", c.now.Format("Mon 2 15:04"), keys, logged, c.want, c.logged)
		}
	}
	if got, _ := ran.Ran(); got["note/twice/08:00"] != "2026-03-23" || got["note/monday/monday 08:00"] != "2026-03-23" {
		t.Errorf("what ran is kept as %v", got)
	}
}

// TestWeeklyCatchUpRunsOnceThatWeek: missed on Monday, the slot that catches up runs
// on Wednesday's launch, once, for Monday, and the one that does not stays missed;
// then nothing until next Monday at 08:00, when both run; turning catch-up on reads
// the slot's old record; and a launch that catches last week's up on Monday before
// 08:00 still runs this week's at 08:00, as it keeps the day it ran for.
func TestWeeklyCatchUpRunsOnceThatWeek(t *testing.T) {
	plain, catchUp := keyed(t, "plain", "monday 08:00"), keyed(t, "catch-up", "monday 08:00 catch-up")
	ran := &MemoryRan{}
	for _, c := range []struct {
		now          time.Time
		want, logged []string
	}{
		{weekOf(2, 10, 0), []string{"monday 08:00 catch-up"}, []string{"2026-03-16 08:00"}},
		{weekOf(2, 10, 1), nil, nil},
		{weekOf(3, 9, 0), nil, nil},
		{weekOf(6, 23, 59), nil, nil},
		{weekOf(7, 7, 59), nil, nil},
		{weekOf(7, 8, 0), []string{"monday 08:00", "monday 08:00 catch-up"}, []string{"2026-03-23 08:00", "2026-03-23 08:00"}},
		{weekOf(9, 8, 0), nil, nil},
		// Missed the next Monday too: Sunday's launch catches up, and Monday
		// before 08:00 does not run last week's again.
		{weekOf(20, 20, 0), []string{"monday 08:00 catch-up"}, []string{"2026-03-30 08:00"}},
		{weekOf(21, 7, 0), nil, nil},
	} {
		keys, logged := launch(t, ran, c.now, plain, catchUp)
		if !slices.Equal(keys, c.want) || !slices.Equal(logged, c.logged) {
			t.Errorf("a launch on %s ran %q, logging %q; want %q, %q", c.now.Format("Mon 2 15:04"), keys, logged, c.want, c.logged)
		}
	}
	turned := &MemoryRan{}
	_ = turned.Record("note/remind/monday 08:00", "2026-03-16")
	if keys, _ := launch(t, turned, weekOf(2, 9, 0), keyed(t, "remind", "monday 08:00 catch-up")); keys != nil {
		t.Errorf("after the slot ran under its old key, Wednesday ran %q", keys)
	}
	for name, start := range map[string]*MemoryRan{"missed last Monday": {ran: map[string]string{"note/c/monday 08:00 catch-up": "2026-03-02"}}, "never ran": {}} {
		for _, step := range []struct {
			now          time.Time
			want, logged []string
		}{
			{weekOf(0, 7, 0), []string{"monday 08:00 catch-up"}, []string{"2026-03-09 08:00"}},
			{weekOf(0, 7, 30), nil, nil},
			{weekOf(0, 8, 0), []string{"monday 08:00 catch-up"}, []string{"2026-03-16 08:00"}},
			{weekOf(0, 9, 0), nil, nil},
			{weekOf(2, 9, 0), nil, nil},
		} {
			keys, logged := launch(t, start, step.now, keyed(t, "c", "monday 08:00 catch-up"))
			if !slices.Equal(keys, step.want) || !slices.Equal(logged, step.logged) {
				t.Errorf("%s: a launch on %s ran %q, logging %q; want %q, %q", name, step.now.Format("Mon 2 15:04"), keys, logged, step.want, step.logged)
			}
		}
	}
	// A daily slot launched before its time runs nothing, then at its time once.
	for _, key := range []string{"08:00", "monday 08:00"} {
		fresh := &MemoryRan{}
		for _, step := range []struct {
			now  time.Time
			want []string
		}{{weekOf(0, 7, 0), nil}, {weekOf(0, 8, 0), []string{key}}, {weekOf(0, 9, 0), nil}} {
			if keys, _ := launch(t, fresh, step.now, keyed(t, "d", key)); !slices.Equal(keys, step.want) {
				t.Errorf("%s: a launch on %s ran %q, want %q", key, step.now.Format("Mon 2 15:04"), keys, step.want)
			}
		}
	}
}

// TestMissedMonthRunsOnce: a launch after the 1st runs it once, for the 1st; a
// restart, or a launch later that month, runs nothing; several months missed run it
// once; a launch that has never run it runs it at once; and a launch on the 1st
// before 08:00 that catches March up does not take April's run.
func TestMissedMonthRunsOnce(t *testing.T) {
	monthly := keyed(t, "monthly", "1st 08:00")
	ran := &MemoryRan{}
	for _, c := range []struct {
		now    time.Time
		logged []string
	}{
		{on2026(time.March, 18, 10, 0), []string{"2026-03-01 08:00"}},
		{on2026(time.March, 18, 10, 1), nil},
		{on2026(time.March, 31, 23, 0), nil},
		{on2026(time.April, 1, 7, 59), nil},
		{on2026(time.April, 3, 9, 0), []string{"2026-04-01 08:00"}},
		{on2026(time.April, 3, 12, 0), nil},
		{on2026(time.April, 30, 9, 0), nil},
		{on2026(time.May, 1, 8, 0), []string{"2026-05-01 08:00"}},
		{on2026(time.August, 9, 8, 0), []string{"2026-08-01 08:00"}},
		{on2026(time.August, 9, 9, 0), nil},
	} {
		if _, logged := launch(t, ran, c.now, monthly); !slices.Equal(logged, c.logged) {
			t.Errorf("a launch on %s logged %q, want %q", c.now.Format("2 Jan 15:04"), logged, c.logged)
		}
	}
	early := &MemoryRan{}
	for _, step := range []struct {
		now  time.Time
		want string
	}{{on2026(time.April, 1, 7, 0), "2026-03-01 08:00"}, {on2026(time.April, 1, 8, 0), "2026-04-01 08:00"}} {
		if _, logged := launch(t, early, step.now, monthly); !slices.Equal(logged, []string{step.want}) {
			t.Errorf("on 1 April at %s it logged %q, want %q", step.now.Format("15:04"), logged, step.want)
		}
	}
}

// appointments is a clinic's appointments, for reminders on Tuesday 17 March 2026.
func appointments(t *testing.T, schedule string) *dataobject.Object {
	t.Helper()
	object := &dataobject.Object{File: "appointment", Version: dataobject.Version, Name: "Appointment", Table: "appointments", Fields: []dataobject.Field{
		{ID: "id", Name: "ID", Type: "int", Key: true},
		{ID: "patient", Name: "Patient", Type: "string"},
		{ID: "starts_at", Name: "StartsAt", Type: "time"},
		{ID: "status", Name: "Status", Type: "string"},
	}, Seed: true, Samples: []map[string]any{
		{"patient": "Sam Rivera", "starts_at": "2026-03-18 11:00", "status": "Booked"},
		{"patient": "Ada Park", "starts_at": "2026-03-18 09:15", "status": "Booked"},
		{"patient": "Noor Haddad", "starts_at": "2026-03-18 10:00", "status": "Cancelled"},
		{"patient": "Lee Chen", "starts_at": "2026-03-19 09:00", "status": "Booked"},
		{"patient": "Kai Morgan", "starts_at": "2026-03-17 14:00", "status": "Booked"},
	}}
	object.Schedules = []dataobject.Schedule{scheduleFrom(t, schedule)}
	return object
}

const reminder = `{"id": "remind", "name": "Remind the day before", "at": "08:00",
	"where": "days(now.date, starts_at) = 1 and status != 'No-show' and status != 'Cancelled'",
	"order": ["starts_at"], "show": "patient, time(starts_at)",
	"actions": [{"type": "notification.send", "params": {"title": "Reminders", "body": "${event.counted} tomorrow: ${event.list}"}}]}`

// TestRemindersListWhatTheyFind: the day before, at 08:00, a reminder tells of the
// appointments its where finds, in order, each as show says, on the schedule's clock
// rather than the machine's; and on a day it finds none, it says nothing.
func TestRemindersListWhatTheyFind(t *testing.T) {
	memory, err := NewMemory(appointments(t, reminder))
	if err != nil {
		t.Fatal(err)
	}
	logic, _ := memory.Logic("appointment")
	runs := NewSchedules([]*Logic{logic}, memory, &MemoryRan{}).Run(on2026(time.March, 17, 8, 0))
	if len(runs) != 1 || runs[0].Found != 2 || len(runs[0].Effects.Notices) != 1 {
		t.Fatalf("the reminder ran %+v", runs)
	}
	if got := runs[0].Effects.Notices[0]; got.Title != "Reminders" || got.Body != "2 appointments tomorrow: Ada Park 09:15, Sam Rivera 11:00" {
		t.Errorf("the reminder said %+v", got)
	}
	one := NewSchedules([]*Logic{logic}, memory, &MemoryRan{}).Run(on2026(time.March, 18, 8, 0))
	if len(one) != 1 || len(one[0].Effects.Notices) != 1 || one[0].Effects.Notices[0].Body != "1 appointment tomorrow: Lee Chen 09:00" {
		t.Errorf("on the 18th the reminder ran %+v", one)
	}
	none := NewSchedules([]*Logic{logic}, memory, &MemoryRan{}).Run(on2026(time.March, 25, 8, 0))
	if len(none) != 1 || none[0].Found != 0 || len(none[0].Effects.Notices) != 0 || len(none[0].Effects.Ran) != 0 {
		t.Errorf("with nothing to remind of, it ran %+v", none)
	}
	if got := counted(1, "Appointment"); got != "1 appointment" {
		t.Errorf("one reads %q", got)
	}
	for name, want := range map[string]string{"Appointment": "3 appointments", "Box": "3 boxes", "Company": "3 companies", "Day": "3 days", "PurchaseOrder": "3 purchase orders"} {
		if got := counted(3, name); got != want {
			t.Errorf("three of %s read %q, want %q", name, got, want)
		}
	}
}

// TestScheduleProblemsAreSaid: a data file's schedule that cannot run is refused as
// the object compiles, by its key, and one that creates a record of an object there is
// not, as the project's data is checked.
func TestScheduleProblemsAreSaid(t *testing.T) {
	for schedule, want := range map[string]string{
		`{"id": "r", "at": "8am", "actions": [{"type": "log", "params": {"message": "hi"}}]}`:                                                      `schedule r, at: "8am" is not a 24-hour time of day; use "08:00"`,
		`{"id": "r", "at": "08:00", "where": "nope = 1", "actions": [{"type": "log", "params": {"message": "hi"}}]}`:                               `schedule r, where: "nope = 1"`,
		`{"id": "r", "at": "08:00", "show": "nope", "where": "true", "actions": [{"type": "log", "params": {"message": "hi"}}]}`:                   `schedule r, show: "nope"`,
		`{"id": "r", "at": "08:00", "order": ["nope"], "where": "true", "actions": [{"type": "log", "params": {"message": "hi"}}]}`:                `schedule r, order: order names nope`,
		`{"id": "r", "at": "08:00", "each": true, "actions": [{"type": "log", "params": {"message": "hi"}}]}`:                                      `schedule r, each: each runs the actions once for each record`,
		`{"id": "r", "at": "08:00", "actions": [{"type": "record.set", "params": {"field": "patient", "value": "x"}}]}`:                            `schedule r, action 1: "record.set" cannot run on a schedule`,
		`{"id": "r", "at": "08:00", "actions": [{"type": "notification.send", "params": {}}]}`:                                                     `schedule r, action 1 (notification.send): a notification needs a title or a body`,
		`{"id": "r", "name": "R", "at": "08:00", "actions": [{"type": "record.create", "params": {"object": "visit", "values": {"x": "1"}}}]}`:     `schedule r, action 1 (record.create): there is no data file visit.data.json`,
		`{"id": "r", "name": "R", "at": "08:00", "actions": [{"type": "record.create", "params": {"object": "appointment", "values": {"x": 1}}}]}`: `"x" is not a field of Appointment`,
	} {
		object := appointments(t, schedule)
		_, err := Compile(object)
		if err == nil {
			err = CheckRules([]*dataobject.Object{object})
		}
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", schedule, err, want)
		}
	}
	if _, err := Compile(appointments(t, reminder)); err != nil {
		t.Errorf("the reminder is refused: %v", err)
	}
	if err := (&dataobject.Object{File: "note", Version: 1, Name: "Note", Table: "notes", Fields: notes().Fields, Schedules: []dataobject.Schedule{{ID: "a", Actions: []json.RawMessage{json.RawMessage(`{}`)}}, {ID: "a", Actions: []json.RawMessage{json.RawMessage(`{}`)}}}}).Validate(); err == nil || !strings.Contains(err.Error(), `each schedule needs an ID of its own, and "a" is not one`) {
		t.Errorf("two schedules with one ID: %v", err)
	}
}

// pledges are a charity's monthly pledges, and the donations they make.
func pledges(t *testing.T, least float64) []*dataobject.Object {
	t.Helper()
	pledge := &dataobject.Object{File: "pledge", Version: dataobject.Version, Name: "Pledge", Table: "pledges", Fields: []dataobject.Field{
		{ID: "id", Name: "ID", Type: "int", Key: true},
		{ID: "donor", Name: "Donor", Type: "string"},
		{ID: "amount", Name: "Amount", Type: "float64"},
		{ID: "active", Name: "Active", Type: "bool"},
	}, Seed: true, Samples: []map[string]any{
		{"donor": "Ada Park", "amount": 25.0, "active": true},
		{"donor": "Sam Rivera", "amount": 50.0, "active": false},
		{"donor": "Lee Chen", "amount": 10.0, "active": true},
	}}
	pledge.Schedules = []dataobject.Schedule{scheduleFrom(t, `{"id": "monthly", "name": "Monthly pledges", "at": "08:00", "every": "month", "on": 1,
		"where": "active", "order": ["donor"], "each": true,
		"actions": [{"type": "record.create", "params": {"object": "donation", "values": {"donor": "${event.donor}", "amount": "${event.amount}", "given_on": "${event.date}"}}}]}`)}
	donation := &dataobject.Object{File: "donation", Version: dataobject.Version, Name: "Donation", Table: "donations", Fields: []dataobject.Field{
		{ID: "id", Name: "ID", Type: "int", Key: true},
		{ID: "donor", Name: "Donor", Type: "string"},
		{ID: "amount", Name: "Amount", Type: "float64", Min: &least},
		{ID: "given_on", Name: "GivenOn", Type: "string"},
	}}
	return []*dataobject.Object{pledge, donation}
}

// TestEachRecordRunsAllOrNone: a monthly schedule with each creates a donation for
// each active pledge, for its day of the month, on a catch-up launch too; and when
// one pledge's donation would be refused, none is kept, and it says which.
func TestEachRecordRunsAllOrNone(t *testing.T) {
	run := func(least float64, now time.Time) ([]string, ScheduleRun) {
		memory, err := NewMemory(pledges(t, least)...)
		if err != nil {
			t.Fatal(err)
		}
		logic, _ := memory.Logic("pledge")
		runs := NewSchedules([]*Logic{logic}, memory, &MemoryRan{}).Run(now)
		if len(runs) != 1 {
			t.Fatalf("ran %+v", runs)
		}
		var made []string
		for _, row := range memory.Rows("donation") {
			made = append(made, fmt.Sprintf("%v %v %v", row["donor"], row["amount"], row["given_on"]))
		}
		return made, runs[0]
	}
	made, ran := run(0, on2026(time.April, 1, 8, 0))
	if !slices.Equal(made, []string{"Ada Park 25 2026-04-01", "Lee Chen 10 2026-04-01"}) || ran.Found != 2 || ran.Rows != 2 || len(ran.Effects.Created) != 2 || len(ran.Effects.Problems) != 0 {
		t.Fatalf("on 1 April it made %q, running %+v", made, ran)
	}
	if made, _ := run(0, on2026(time.April, 3, 10, 0)); !slices.Equal(made, []string{"Ada Park 25 2026-04-01", "Lee Chen 10 2026-04-01"}) {
		t.Errorf("caught up on 3 April it made %q", made)
	}
	made, ran = run(20, on2026(time.April, 1, 8, 0))
	if len(made) != 0 || ran.Rows != 0 || len(ran.Effects.Problems) != 1 || !strings.Contains(ran.Effects.Problems[0].Error(), "was refused for record 2 (2 of 2), so it did not run for the records after it, and what it made for the records before it is not kept either: it could not create a record of donation: Amount must be 20 or more") {
		t.Errorf("with a donation refused it made %q, running %+v", made, ran)
	}
}

// TestAScheduleReadsNowOnItsOwnClock: a schedule's actions read ${now} as the moment
// on the clock it runs on, as a rule's read the moment of its write, not the
// machine's time or none.
func TestAScheduleReadsNowOnItsOwnClock(t *testing.T) {
	stamp := dataobject.Schedule{ID: "stamp", At: json.RawMessage(`"08:00"`), Actions: []json.RawMessage{json.RawMessage(`{"type": "log", "params": {"message": "${now.date} ${now.time}"}}`)}}
	_, logged := launch(t, &MemoryRan{}, on2026(time.March, 16, 8, 30), stamp)
	if !slices.Equal(logged, []string{"2026-03-16 08:30"}) {
		t.Errorf("a schedule on 16 March at 08:30 logged %q", logged)
	}
}

// TestARecordAScheduleCreatesStartsOnItsClock: a record a schedule creates takes its
// defaults at the schedule's moment: made today is the day the schedule ran for.
func TestARecordAScheduleCreatesStartsOnItsClock(t *testing.T) {
	entry := &dataobject.Object{File: "entry", Version: dataobject.Version, Name: "Entry", Table: "entries", Fields: []dataobject.Field{
		{ID: "id", Name: "ID", Type: "int", Key: true},
		{ID: "text", Name: "Text", Type: "string"},
		{ID: "made", Name: "Made", Type: "time", Default: "today"},
	}}
	daily := dataobject.Schedule{ID: "daily", At: json.RawMessage(`"08:00"`), Actions: []json.RawMessage{json.RawMessage(`{"type": "record.create", "params": {"object": "entry", "values": {"text": "made"}}}`)}}
	memory, err := NewMemory(notes(daily), entry)
	if err != nil {
		t.Fatal(err)
	}
	logic, _ := memory.Logic("note")
	for _, run := range NewSchedules([]*Logic{logic}, memory, &MemoryRan{}).Run(on2026(time.March, 16, 8, 30)) {
		if len(run.Effects.Problems) > 0 {
			t.Fatal(run.Effects.Problems)
		}
	}
	rows := memory.Rows("entry")
	if len(rows) != 1 {
		t.Fatalf("the schedule made %v", rows)
	}
	if made, _ := dateOf(rows[0]["made"]); made.Format(time.DateOnly) != "2026-03-16" {
		t.Errorf("a record made on 16 March starts with made %v", rows[0]["made"])
	}
}

// A schedule's actions read the slot that ran and what its where found beside the
// record's fields, so the reference check that reads a rule's text lets them through,
// and a misspelling of one is answered with the word meant.
func TestAScheduleReadsWhatItsRunGives(t *testing.T) {
	read := dataobject.Schedule{ID: "reads", At: json.RawMessage(`"08:00"`), Actions: []json.RawMessage{json.RawMessage(
		`{"type": "log", "params": {"message": "${event.date} ${event.at}: ${event.counted} (${event.count}) ${event.list} ${event.ids} ${event.text}"}}`)}}
	if _, err := Compile(notes(read)); err != nil {
		t.Fatalf("a schedule reading its run's values does not compile: %v", err)
	}
	misspelt := dataobject.Schedule{ID: "misspelt", At: json.RawMessage(`"08:00"`), Actions: []json.RawMessage{json.RawMessage(
		`{"type": "log", "params": {"message": "${event.cuonted}"}}`)}}
	if _, err := Compile(notes(misspelt)); err == nil || !strings.Contains(err.Error(), "${event.cuonted} reads nothing: did you mean ${event.counted}?") {
		t.Fatalf("a misspelt schedule value says %v", err)
	}
	unknown := dataobject.Schedule{ID: "unknown", At: json.RawMessage(`"08:00"`), Actions: []json.RawMessage{json.RawMessage(
		`{"type": "log", "params": {"message": "${event.weather}"}}`)}}
	if _, err := Compile(notes(unknown)); err == nil || !strings.Contains(err.Error(), "a schedule can read at, date, count, counted, list, ids") {
		t.Fatalf("a schedule reading nothing says %v", err)
	}
}

// A schedule's where and show read the record's computed values at the schedule's
// moment, as they read now themselves, and so does a computed value read through
// another: a reminder run for 17 March finds the appointments of the 18th by the days
// left, whatever the day on the data logic's clock.
func TestAScheduleReadsComputedValuesAtItsMoment(t *testing.T) {
	defer SetClock(func() time.Time { return on2026(time.March, 10, 8, 0) })()
	object := appointments(t, `{"id": "remind", "at": "08:00", "where": "days_left = 1 and status != 'Cancelled'",
		"order": ["starts_at"], "show": "patient, days_left",
		"actions": [{"type": "notification.send", "params": {"title": "Reminders", "body": "${event.list}"}}]}`)
	object.Schedules = append(object.Schedules, scheduleFrom(t, `{"id": "nested", "at": "08:00", "where": "tomorrow and status != 'Cancelled'",
		"order": ["starts_at"], "show": "patient",
		"actions": [{"type": "notification.send", "params": {"title": "Tomorrow", "body": "${event.list}"}}]}`))
	object.Computed = []dataobject.Computed{
		{ID: "days_left", Name: "DaysLeft", Expr: "days(now.date, starts_at)"},
		{ID: "tomorrow", Name: "Tomorrow", Expr: "days_left = 1"},
	}
	memory, err := NewMemory(object)
	if err != nil {
		t.Fatal(err)
	}
	logic, _ := memory.Logic("appointment")
	said := map[string]string{}
	for _, run := range NewSchedules([]*Logic{logic}, memory, &MemoryRan{}).Run(on2026(time.March, 17, 8, 0)) {
		if len(run.Effects.Problems) > 0 {
			t.Fatal(run.Effects.Problems)
		}
		for _, notice := range run.Effects.Notices {
			said[notice.Title] = notice.Body
		}
	}
	if want := map[string]string{"Reminders": "Ada Park 1, Sam Rivera 1", "Tomorrow": "Ada Park, Sam Rivera"}; !maps.Equal(said, want) {
		t.Errorf("run for 17 March, the schedules said %v, want %v", said, want)
	}
}
