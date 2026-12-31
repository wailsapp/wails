package dataobject

import (
	"encoding/json"
	"fmt"
)

// Schedule is something that happens at a time of day, while the application is
// open: every day, every week on a weekday, or every month on a day of the month. It
// is read as the application runs, as Rules are, and internal/datalogic runs it, in
// Constructor's Preview, in wails3 dev and in the application that ships alike.
//
// At is a time of day on a 24-hour clock, "08:00", or a list of them. Every is day,
// which it is when left out, week or month. On is a week's weekday, "monday", or a
// month's day, 1 to 31 or "last"; given alone it says which. CatchUp "week" runs a
// weekly time the application was closed for on the next launch that week; a monthly
// one always catches up within its month.
//
// Where picks the object's records the schedule is about, as a data-source's where
// does, and Order orders them. With Each, the actions run once for each record found,
// reading its fields, and every record's creations land or none do; otherwise they
// run once, and only when Where finds one, reading how many it found and a list of
// them, each as Show says. With no Where, the actions run once each time. Actions are
// a rule's notification.send, log and record.create: with no write, there is no
// record to set or to refuse.
type Schedule struct {
	ID      string            `json:"id"`
	Name    string            `json:"name,omitempty"`
	At      json.RawMessage   `json:"at"`
	Every   string            `json:"every,omitempty"`
	On      json.RawMessage   `json:"on,omitempty"`
	CatchUp string            `json:"catchUp,omitempty"`
	Where   string            `json:"where,omitempty"`
	Order   []string          `json:"order,omitempty"`
	Each    bool              `json:"each,omitempty"`
	Show    string            `json:"show,omitempty"`
	Actions []json.RawMessage `json:"actions"`
}

// validateSchedules reports the first thing about an object's schedules that no
// reading of them gets past: an ID, and an action. Their times and days are
// internal/datalogic's to judge, with the fix for each.
func (o *Object) validateSchedules() string {
	seen := map[string]bool{}
	for _, schedule := range o.Schedules {
		if schedule.ID == "" || seen[schedule.ID] {
			return fmt.Sprintf("each schedule needs an ID of its own, and %q is not one", schedule.ID)
		}
		seen[schedule.ID] = true
		if len(schedule.Actions) == 0 {
			return fmt.Sprintf("schedule %s does nothing: give it an action", schedule.ID)
		}
	}
	return ""
}
