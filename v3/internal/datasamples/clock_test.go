package datasamples

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// The samples count their dates back from the one clock when no Generate pins
// its own, so moving that clock moves the samples with Preview and seeding.
func TestSamplesAreMadeAtTheOneClock(t *testing.T) {
	at := time.Date(2031, time.May, 6, 9, 30, 0, 0, time.Local)
	defer dataobject.SetClock(func() time.Time { return at })()
	if got := dataobject.Now(); !got.Equal(at) {
		t.Fatalf("the clock reads %v, want %v", got, at)
	}
	tasks := tasksObject()
	records := Generate([]*dataobject.Object{tasks}, tasks, 6, Options{})
	for _, record := range records {
		text, _ := record["DueDate"].(string)
		due, ok := parseSampleTime(text)
		if !ok {
			continue
		}
		if days := due.Sub(at).Hours() / 24; days < -120 || days > 120 {
			t.Errorf("due %s is %.0f days from the clock's %s", text, days, at.Format(time.DateOnly))
		}
	}
	restore := dataobject.SetClock(nil)
	if got := dataobject.Now(); got.Year() == 2031 {
		t.Fatalf("a nil clock still reads %v", got)
	}
	restore()
}
