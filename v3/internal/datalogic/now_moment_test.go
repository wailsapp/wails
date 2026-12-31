package datalogic_test

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// gymFiles are a gym's members, its classes and the bookings of a member onto a class,
// with the classes a member has had this month: those booked since the month began
// that have started by now.
const gymMemberFile = `{"version": 1, "name": "Member", "table": "members", "fields": [
	{"id": "id", "name": "ID", "type": "int", "key": true},
	{"id": "name", "name": "Name", "type": "string"}],
	"computed": [{"id": "attended_this_month", "name": "AttendedThisMonth",
	  "expr": "count(bookings where status = 'Booked' and class.starts_at >= now.monthStart and class.starts_at <= now)"}]}`

const gymClassFile = `{"version": 1, "name": "Class", "table": "classes", "fields": [
	{"id": "id", "name": "ID", "type": "int", "key": true},
	{"id": "starts_at", "name": "StartsAt", "type": "time"}]}`

const gymBookingFile = `{"version": 1, "name": "Booking", "table": "bookings", "fields": [
	{"id": "id", "name": "ID", "type": "int", "key": true},
	{"id": "member", "name": "Member", "type": "int", "references": "member"},
	{"id": "class", "name": "Class", "type": "int", "references": "class"},
	{"id": "status", "name": "Status", "type": "string"}]}`

// A data file reads now by itself as the moment, on the one clock, as a view's where
// does: a member's classes this month are those that began at or before it. A class
// at 09:00 has begun at 09:00:30; one at 09:01 has not, nor has one tomorrow. A view's
// where over the classes, with the same expression, picks the same ones.
func TestADataFileReadsNowAsTheMoment(t *testing.T) {
	at := time.Date(2027, time.March, 18, 9, 0, 30, 0, time.Local)
	defer dataobject.SetClock(func() time.Time { return at })()
	objects := []*dataobject.Object{object(t, "member", gymMemberFile), object(t, "class", gymClassFile), object(t, "booking", gymBookingFile)}
	memory, err := datalogic.NewMemory(objects...)
	if err != nil {
		t.Fatal(err)
	}
	classes := []string{"2027-03-01 18:00", "2027-03-18 09:00", "2027-03-18 09:01", "2027-03-19 07:00", "2027-02-27 10:00"}
	for _, starts := range classes {
		if _, _, err := memory.Save("class", map[string]any{"starts_at": starts}); err != nil {
			t.Fatal(err)
		}
	}
	ada, _, err := memory.Save("member", map[string]any{"name": "Ada"})
	if err != nil {
		t.Fatal(err)
	}
	for _, class := range memory.Rows("class") {
		if _, _, err := memory.Save("booking", map[string]any{"member": ada["id"], "class": class["id"], "status": "Booked"}); err != nil {
			t.Fatal(err)
		}
	}
	set, err := datalogic.CompileSet(objects)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := set.Logic("member").ValueWith(ada, "attendedThisMonth", memory.Reading()); got != "2" {
		t.Fatalf("Ada attended %s classes this month at 09:00:30 on the 18th, want 2: the one on the 1st and the one at 09:00", got)
	}
	view := datalogic.Expressions{}
	var begun []string
	for _, starts := range classes {
		passed, err := view.Eval("starts_at >= now.monthStart and starts_at <= now", func(name string) (string, bool) { return starts, name == "startsAt" || name == "starts_at" })
		if err != nil {
			t.Fatal(err)
		}
		if passed == true {
			begun = append(begun, starts)
		}
	}
	if len(begun) != 2 || begun[0] != classes[0] || begun[1] != classes[1] {
		t.Fatalf("a view's where picks %v, want the classes the data file counts: %v", begun, classes[:2])
	}
}
