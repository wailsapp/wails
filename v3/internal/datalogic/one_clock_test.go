package datalogic_test

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/datasamples"
)

// There is one now for data: pinning it through the data logic or through the data
// objects moves the other, and the samples Generate makes count from it.
func TestPinningAnyClockMovesTheOthers(t *testing.T) {
	at := time.Date(2031, time.May, 6, 9, 30, 0, 0, time.Local)
	for _, pin := range []struct {
		name string
		set  func(func() time.Time) func()
	}{{"datalogic", datalogic.SetClock}, {"dataobject", dataobject.SetClock}} {
		restore := pin.set(func() time.Time { return at })
		if !datalogic.Now().Equal(at) || !dataobject.Now().Equal(at) {
			t.Errorf("pinned through %s: datalogic reads %v, dataobject %v", pin.name, datalogic.Now(), dataobject.Now())
		}
		task := &dataobject.Object{Version: 1, File: "task", Name: "Task", Table: "tasks", Fields: []dataobject.Field{
			{ID: "id", Name: "ID", Type: "int", Key: true},
			{ID: "title", Name: "Title", Type: "string"},
			{ID: "due", Name: "DueDate", Type: "time"},
		}}
		for _, record := range datasamples.Generate([]*dataobject.Object{task}, task, 4, datasamples.Options{}) {
			text, _ := record["DueDate"].(string)
			due, err := time.ParseInLocation("2006-01-02", text[:min(len(text), 10)], time.Local)
			if err == nil && (due.Before(at.AddDate(0, -4, 0)) || due.After(at.AddDate(0, 4, 0))) {
				t.Errorf("pinned through %s: a sample is due %s, far from %s", pin.name, text, at.Format(time.DateOnly))
			}
		}
		restore()
	}
}
