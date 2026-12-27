package viewgen

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// ScheduleID makes a schedule's ID from its name, unlike any schedule's the object
// has.
func ScheduleID(object *dataobject.Object, name string) string {
	base := strings.Trim(strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			return r
		case r >= 'A' && r <= 'Z':
			return r - 'A' + 'a'
		}
		return '-'
	}, name), "-")
	for strings.Contains(base, "--") {
		base = strings.ReplaceAll(base, "--", "-")
	}
	if base == "" {
		base = "schedule"
	}
	taken := func(candidate string) bool {
		return slices.ContainsFunc(object.Schedules, func(s dataobject.Schedule) bool { return s.ID == candidate })
	}
	candidate := base
	for n := 2; taken(candidate); n++ {
		candidate = fmt.Sprintf("%s-%d", base, n)
	}
	return candidate
}

// ApplySchedule puts a schedule in place of the one with its ID, or adds it. A
// schedule with no ID is new, and gets one from its name. Its times, day and actions
// are written with their keys in order, so that the same schedule is the same bytes
// however it was given.
func ApplySchedule(object *dataobject.Object, schedule dataobject.Schedule) error {
	if schedule.ID == "" {
		schedule.ID = ScheduleID(object, schedule.Name)
	}
	for _, raw := range []*json.RawMessage{&schedule.At, &schedule.On} {
		if len(*raw) == 0 {
			continue
		}
		ordered, err := orderedJSON(*raw)
		if err != nil {
			return fmt.Errorf("schedule %s: %w", schedule.ID, err)
		}
		*raw = ordered
	}
	if string(schedule.On) == "null" || string(schedule.On) == `""` {
		schedule.On = nil
	}
	for index, raw := range schedule.Actions {
		ordered, err := orderedJSON(raw)
		if err != nil {
			return fmt.Errorf("schedule %s, action %d: %w", schedule.ID, index+1, err)
		}
		schedule.Actions[index] = ordered
	}
	if at := slices.IndexFunc(object.Schedules, func(s dataobject.Schedule) bool { return s.ID == schedule.ID }); at >= 0 {
		object.Schedules[at] = schedule
		return nil
	}
	object.Schedules = append(object.Schedules, schedule)
	return nil
}

// ApplyRemoveSchedule takes a schedule out, by its ID.
func ApplyRemoveSchedule(object *dataobject.Object, id string) error {
	at := slices.IndexFunc(object.Schedules, func(s dataobject.Schedule) bool { return s.ID == id })
	if at < 0 {
		return fmt.Errorf("%s has no schedule %s", object.Name, id)
	}
	object.Schedules = slices.Delete(object.Schedules, at, at+1)
	return nil
}
