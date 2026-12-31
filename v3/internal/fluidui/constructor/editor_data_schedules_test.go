package constructor

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// A person adds a schedule to an object in the Data tab, is told what a loose time
// meant as they type it, gives it two times, makes it weekly on Monday, catching up,
// and removes it. Each change is written as wails3 edit data schedule writes it, and
// one the application could not run is not written.
func TestTheDataTabEditsSchedules(t *testing.T) {
	views := viewsProject(t)
	mustChange(t)(viewgen.NewObject(views, "appointment", []viewgen.FieldSpec{{Name: "Patient", Type: "string"}, {Name: "StartsAt", Type: "time"}}))
	e := openDataTab(t, filepath.Join(views, "home"+viewdoc.ViewFileSuffix))
	prefix := "data:object:appointment:schedules"
	if _, open := e.UI.Lookup(prefix + ":new"); !open {
		pressWidget(t, e, "data:object:appointment")
	}
	commitText(t, e, prefix+":new", "Remind the day before")
	object := readObject(t, views, "appointment")
	if len(object.Schedules) != 1 || object.Schedules[0].ID != "remind-the-day-before" || string(object.Schedules[0].At) != `"08:00"` || datalogic.Phrase(object.Schedules[0]) != "Every day at 08:00" {
		t.Fatalf("the schedule was written as %+v; status %q", object.Schedules, e.Status)
	}
	at := prefix + ":remind-the-day-before"
	if w, ok := e.UI.Lookup(at + ":phrase"); !ok || w.Text != "Every day at 08:00" {
		t.Fatalf("the schedule reads %+v", w)
	}
	if problem := typeText(t, e, at+":at", "8am, 17:00"); problem != `"8am" is not a 24-hour time; use "08:00"` {
		t.Errorf("a loose time shows %q", problem)
	}
	commitText(t, e, at+":at", "08:00, 17:00")
	// Weekly starts on Monday, which the person can change.
	chooseOption(t, e, at+":every", datalogic.EveryWeek)
	if object := readObject(t, views, "appointment"); len(object.Schedules) != 1 || object.Schedules[0].Every != datalogic.EveryWeek || strings.Join(scheduleTimes(object.Schedules[0].At), ",") != "08:00,17:00" || string(object.Schedules[0].On) != `"monday"` {
		t.Fatalf("choosing every week wrote %+v; status %q", object.Schedules, e.Status)
	}
	commitText(t, e, at+":on", "mon")
	flip(t, e, at+":catch-up", true)
	object = readObject(t, views, "appointment")
	if got := datalogic.Phrase(object.Schedules[0]); got != "Every Monday at 08:00 and 17:00, or later that week if missed" {
		t.Errorf("the schedule reads %q; status %q", got, e.Status)
	}
	sameAsWriter(t, views, "appointment")
	pressWidget(t, e, at+":remove")
	if object := readObject(t, views, "appointment"); len(object.Schedules) != 0 {
		t.Errorf("the schedule was not removed: %+v", object.Schedules)
	}
}
