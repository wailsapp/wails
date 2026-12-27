package commands

import (
	"fmt"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// scheduleExample is a schedule as wails3 edit data schedule takes it.
const scheduleExample = `{"name": "Remind the day before", "at": "08:00", "where": "days(now.date, starts_at) = 1", "show": "patient, time(starts_at)", "actions": [{"type": "notification.send", "params": {"title": "Reminders", "body": "${event.counted} tomorrow: ${event.list}"}}]}`

// setSchedule adds a schedule, or puts it in place of the one with its ID, checked by
// the code the application runs.
func setSchedule(root, file string, schedule dataobject.Schedule) (viewgen.Change, error) {
	return updateData(root, file, true, func(object *dataobject.Object) error {
		return viewgen.ApplySchedule(object, schedule)
	})
}

// removeSchedule takes a schedule out.
func removeSchedule(root, file, id string) (viewgen.Change, error) {
	return updateData(root, file, false, func(object *dataobject.Object) error {
		return viewgen.ApplyRemoveSchedule(object, id)
	})
}

// EditDataSchedule adds a schedule from JSON, or puts it in place of the one with its
// ID.
func EditDataSchedule(object, schedule string) error {
	return editDataCommand(func() (viewgen.Change, error) {
		var written dataobject.Schedule
		if err := readDataJSON(schedule, &written); err != nil {
			return viewgen.Change{}, fmt.Errorf("a schedule is JSON, such as %s: %w", scheduleExample, err)
		}
		return setSchedule(".", object, written)
	})
}

// EditDataRemoveSchedule takes a schedule out, by its ID.
func EditDataRemoveSchedule(object, id string) error {
	return editDataCommand(func() (viewgen.Change, error) {
		return removeSchedule(".", object, id)
	})
}
