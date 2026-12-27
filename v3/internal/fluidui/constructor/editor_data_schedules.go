package constructor

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// An object's schedules in the Data tab: what happens at a time each day, week or
// month while the application is open, each listed as a sentence with its times, how
// often and on which day, whether a weekly one catches up, and what is wrong with it.
// A new one is a daily notification at 08:00, named as typed. Each change is written
// through viewgen.ApplySchedule, as wails3 edit data schedule writes it, and refused,
// with nothing written, when the code the application runs refuses it.

func init() {
	registerDataObjectSection(dataObjectSection{
		Name:    "schedules",
		Widgets: (*Editor).dataScheduleWidgets,
	})
}

// scheduleEveryOptions are how often a schedule runs, as the Data tab offers them.
var scheduleEveryOptions = []fluidui.SelectOption{
	{Value: datalogic.EveryDay, Label: "Every day"},
	{Value: datalogic.EveryWeek, Label: "Every week"},
	{Value: datalogic.EveryMonth, Label: "Every month"},
}

func (e *Editor) dataScheduleWidgets(place dataSectionPlace, y *float64) []*fluidui.Widget {
	p := &dataPage{e: e, parent: place.Parent, width: place.Width, y: *y}
	object := place.Object
	p.text(place.Prefix+":title", "Schedules", 12, 20, 600)
	if len(object.Schedules) == 0 {
		p.text(place.Prefix+":none", "What happens at a time each day, week or month, while the app is open.", 10, 30, 400)
	}
	for _, schedule := range object.Schedules {
		e.dataSchedule(p, place, schedule)
	}
	p.input(place.Prefix+":new", "Add a schedule", "", "What it is for, such as Remind the day before", nil, func(text string) {
		name := strings.TrimSpace(text)
		if name == "" {
			return
		}
		action, _ := json.Marshal(map[string]any{"type": datalogic.ActionNotify, "params": map[string]any{"title": name}})
		place.Update("Add schedule "+name, checkedSchedule(dataobject.Schedule{Name: name, At: json.RawMessage(`"08:00"`), Actions: []json.RawMessage{action}}))
	})
	*y = p.y
	return p.defs
}

// dataSchedule is one schedule's lines.
func (e *Editor) dataSchedule(p *dataPage, place dataSectionPlace, schedule dataobject.Schedule) {
	prefix := place.Prefix + ":" + schedule.ID
	name := schedule.Name
	if name == "" {
		name = schedule.ID
	}
	p.text(prefix+":name", name, 11, 18, 600)
	p.text(prefix+":phrase", datalogic.Phrase(schedule), 10, 17, 400)
	change := func(label string, edit func(*dataobject.Schedule)) {
		changed := schedule
		changed.Actions = slices.Clone(schedule.Actions)
		edit(&changed)
		place.Update(label+" of "+name, checkedSchedule(changed))
	}
	times := strings.Join(scheduleTimes(schedule.At), ", ")
	p.input(prefix+":at", "At (24-hour times, with commas)", times, "08:00, 17:00", scheduleTimesProblem, func(text string) {
		change("Change the times", func(s *dataobject.Schedule) { s.At = scheduleAt(text) })
	})
	every := scheduleEvery(schedule)
	p.choose(prefix+":every", "How often", every, scheduleEveryOptions, func(value string) {
		change("Change how often", func(s *dataobject.Schedule) {
			s.Every = value
			if value == datalogic.EveryDay {
				s.On, s.CatchUp = nil, ""
			}
			// A weekly or monthly schedule needs its day: it starts on Monday, or on
			// the 1st, which the person then changes, as a day of the other kind
			// would not do.
			if value != every || len(s.On) == 0 {
				switch value {
				case datalogic.EveryWeek:
					s.On = json.RawMessage(`"monday"`)
				case datalogic.EveryMonth:
					s.On = json.RawMessage(`"1"`)
				}
			}
			if value != datalogic.EveryWeek {
				s.CatchUp = ""
			}
		})
	})
	if every != datalogic.EveryDay {
		on := ""
		if len(schedule.On) > 0 {
			var text any
			_ = json.Unmarshal(schedule.On, &text)
			on = fmt.Sprint(text)
		}
		label, placeholder := "On (a weekday)", "monday"
		if every == datalogic.EveryMonth {
			label, placeholder = "On (a day of the month, 1 to 31, or last)", "1"
		}
		p.input(prefix+":on", label, on, placeholder, nil, func(text string) {
			change("Change the day", func(s *dataobject.Schedule) {
				s.On, _ = json.Marshal(strings.TrimSpace(text))
			})
		})
	}
	if every == datalogic.EveryWeek {
		p.toggle(prefix+":catch-up", "If missed, run later that week", strings.EqualFold(schedule.CatchUp, datalogic.CatchUpWeek), func(on bool) {
			change("Change catching up", func(s *dataobject.Schedule) {
				s.CatchUp = ""
				if on {
					s.CatchUp = datalogic.CatchUpWeek
				}
			})
		})
	}
	if _, problems := datalogic.Slots(schedule); len(problems) > 0 {
		p.text(prefix+":problem", problems[0].Key+": "+problems[0].Message, 10, 28, 400)
	}
	p.button(prefix+":remove", "Remove schedule", func() {
		place.Update("Remove schedule "+name, func(object *dataobject.Object) error {
			return viewgen.ApplyRemoveSchedule(object, schedule.ID)
		})
	})
}

// checkedSchedule puts a schedule in place and refuses the change when the code the
// application runs refuses the object it makes.
func checkedSchedule(schedule dataobject.Schedule) func(*dataobject.Object) error {
	return func(object *dataobject.Object) error {
		if err := viewgen.ApplySchedule(object, schedule); err != nil {
			return err
		}
		if _, err := datalogic.Compile(object); err != nil {
			return err
		}
		return nil
	}
}

// scheduleEvery is how often a schedule runs, as the Data tab chooses it.
func scheduleEvery(schedule dataobject.Schedule) string {
	every := strings.ToLower(strings.TrimSpace(schedule.Every))
	if every != "" {
		return every
	}
	if len(schedule.On) == 0 || string(schedule.On) == `""` {
		return datalogic.EveryDay
	}
	var on any
	_ = json.Unmarshal(schedule.On, &on)
	if _, number := on.(float64); number {
		return datalogic.EveryMonth
	}
	if text, _ := on.(string); text == "last" || strings.ContainsAny(text, "0123456789") {
		return datalogic.EveryMonth
	}
	return datalogic.EveryWeek
}

// scheduleTimes are a schedule's times as written.
func scheduleTimes(at json.RawMessage) []string {
	var one string
	if json.Unmarshal(at, &one) == nil {
		return []string{one}
	}
	var many []string
	_ = json.Unmarshal(at, &many)
	return many
}

// scheduleAt is times typed with commas, as a schedule's at: one, or a list.
func scheduleAt(text string) json.RawMessage {
	var times []string
	for _, part := range strings.Split(text, ",") {
		if part = strings.TrimSpace(part); part != "" {
			times = append(times, part)
		}
	}
	var raw []byte
	if len(times) == 1 {
		raw, _ = json.Marshal(times[0])
	} else {
		raw, _ = json.Marshal(times)
	}
	return raw
}

// scheduleTimesProblem says what is wrong with times as they are typed, with the
// time a loose one meant.
func scheduleTimesProblem(text string) string {
	for _, part := range strings.Split(text, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if _, ok := datalogic.TimeOfDay(part); ok {
			continue
		}
		if fix, ok := datalogic.TimeOfDayFix(part); ok {
			return fmt.Sprintf("%q is not a 24-hour time; use %q", part, fix)
		}
		return fmt.Sprintf("%q is not a 24-hour time, such as 08:00", part)
	}
	return ""
}
