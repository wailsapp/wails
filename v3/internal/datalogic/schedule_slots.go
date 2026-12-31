package datalogic

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// When a schedule runs (dataobject.Schedule). Each of its times, on its weekday for a
// weekly schedule and on its day of the month for a monthly one, is a Slot. A slot
// runs once on its day once its time has come, so a launch after the time catches it
// up that day, once. A daily slot, and a weekly one without catchUp, is missed if the
// application was not open that day: a reminder belongs to its day. A weekly slot with
// catchUp "week" runs on the next launch that week instead, and a monthly one always
// does within its month. What ran is kept by slot, as the day it ran for, so a restart
// does not run it again.

// How often a schedule runs.
const (
	EveryDay   = "day"
	EveryWeek  = "week"
	EveryMonth = "month"
)

// CatchUpWeek runs a weekly slot the application was closed for later that week.
const CatchUpWeek = "week"

// lastDay is a monthly schedule's on for the month's last day.
const lastDay = "last"

// catchUpMark ends the key of a slot that catches up, so that a schedule that turns
// catching up on keeps a record of its own.
const catchUpMark = " catch-up"

// weekdays are the days on takes, in time.Weekday's order.
var weekdays = [...]string{"sunday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday"}

// Slot is one time a schedule runs: At, as HH:MM, every day, or only on On, a weekday
// (monday) or a day of the month (1st, 15th, last). CatchUp runs it later in its week
// or month when it was missed.
type Slot struct {
	At, On  string
	CatchUp bool
}

// Key is the slot as what ran is kept by: 08:00, monday 08:00, monday 08:00 catch-up,
// 1st 08:00.
func (s Slot) Key() string {
	switch {
	case s.On == "":
		return s.At
	case s.CatchUp && !s.monthly():
		return s.On + " " + s.At + catchUpMark
	}
	return s.On + " " + s.At
}

// Label is the slot as people read it: 08:00, Monday 08:00, Monday 08:00 (or later
// that week), the 1st of the month 08:00 (or later that month).
func (s Slot) Label() string {
	switch {
	case s.On == "":
		return s.At
	case s.monthly():
		return dayOfMonthName(s.On) + " of the month " + s.At + " (or later that month)"
	case s.CatchUp:
		return weekdayName(s.On) + " " + s.At + " (or later that week)"
	}
	return weekdayName(s.On) + " " + s.At
}

// ParseSlot reads a slot back from its Key.
func ParseSlot(key string) (Slot, bool) {
	key, catchUp := strings.CutSuffix(strings.TrimSpace(key), catchUpMark)
	day, at, found := strings.Cut(strings.TrimSpace(key), " ")
	if !found {
		day, at = "", key
	}
	normal, ok := TimeOfDay(at)
	if !ok {
		return Slot{}, false
	}
	if day != "" {
		if weekday, ok := weekdayOf(day); ok {
			day = weekday
		} else if monthDay, ok := dayOfMonth(day); ok {
			day = monthDay
		} else {
			return Slot{}, false
		}
	}
	if catchUp && day == "" {
		return Slot{}, false
	}
	slot := Slot{At: normal, On: day, CatchUp: catchUp}
	slot.CatchUp = slot.CatchUp || slot.monthly()
	return slot, true
}

// monthly reports whether the slot runs on a day of the month.
func (s Slot) monthly() bool {
	_, ok := monthDayNumber(s.On)
	return ok
}

// onDay reports whether now's day is one the slot runs on.
func (s Slot) onDay(now time.Time) bool {
	switch {
	case s.On == "":
		return true
	case s.monthly():
		return dayIn(s.On, now.Year(), now.Month(), now.Location()).Day() == now.Day()
	}
	return s.On == weekdays[now.Weekday()]
}

// Due reports whether the slot runs at now, given the day it last ran for: on its day
// once its time has come, and not twice for one day; or, catching up, when it has not
// run since its latest day came.
func (s Slot) Due(last string, now time.Time) bool {
	today := now.Format(time.DateOnly)
	if !s.CatchUp {
		return last != today && s.onDay(now) && timeHasCome(s.At, now)
	}
	// A record from the future means the clock went back.
	return last < s.Occurrence(now) || last > today
}

// Occurrence is the day of the slot's latest run that has come at now: today for a
// slot that does not catch up, and for one that does the last of its days whose time
// has come, a week or a month back at most.
func (s Slot) Occurrence(now time.Time) string {
	switch {
	case !s.CatchUp:
		return now.Format(time.DateOnly)
	case s.monthly():
		this := dayIn(s.On, now.Year(), now.Month(), now.Location())
		if this.Day() < now.Day() || this.Day() == now.Day() && timeHasCome(s.At, now) {
			return this.Format(time.DateOnly)
		}
		return dayIn(s.On, now.Year(), now.Month()-1, now.Location()).Format(time.DateOnly)
	}
	for back := range 7 {
		day := now.AddDate(0, 0, -back)
		if weekdays[day.Weekday()] == s.On && (back > 0 || timeHasCome(s.At, now)) {
			return day.Format(time.DateOnly)
		}
	}
	return now.AddDate(0, 0, -7).Format(time.DateOnly)
}

// RanFor is what a run at now records: the day it ran for. A slot that catches up
// records its occurrence, not today, so that catching last week's run up on this
// week's day before its time leaves this week's still to run.
func (s Slot) RanFor(now time.Time) string {
	if s.CatchUp {
		return s.Occurrence(now)
	}
	return now.Format(time.DateOnly)
}

// Next is when the slot runs next, given the day it last ran for: now when it is due,
// and otherwise its time on its next day.
func (s Slot) Next(last string, now time.Time) time.Time {
	hour, minute := hourAndMinute(s.At)
	if s.CatchUp {
		if s.Due(last, now) {
			return now
		}
		occurred, _ := time.ParseInLocation(time.DateOnly, s.Occurrence(now), now.Location())
		if s.monthly() {
			next := dayIn(s.On, occurred.Year(), occurred.Month()+1, now.Location())
			return time.Date(next.Year(), next.Month(), next.Day(), hour, minute, 0, 0, now.Location())
		}
		return time.Date(occurred.Year(), occurred.Month(), occurred.Day()+7, hour, minute, 0, 0, now.Location())
	}
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	for offset := 0; offset <= 31; offset++ {
		date := day.AddDate(0, 0, offset)
		if !s.onDay(date) {
			continue
		}
		at := time.Date(date.Year(), date.Month(), date.Day(), hour, minute, 0, 0, now.Location())
		if offset == 0 {
			if last == date.Format(time.DateOnly) {
				continue
			}
			if !at.After(now) {
				return now
			}
		}
		return at
	}
	return day.AddDate(0, 0, 32)
}

// LastFor is the day the slot with key last ran for, from what ran: a slot that
// turned catching up on reads its plain key until it runs under its own, so that it
// does not run again for a day it ran for.
func LastFor(ran map[string]string, key string) string {
	if day, ok := ran[key]; ok {
		return day
	}
	if plain, catchUp := strings.CutSuffix(key, catchUpMark); catchUp {
		return ran[plain]
	}
	return ""
}

var (
	twentyFourHour = regexp.MustCompile(`^([0-9]{1,2}):([0-9]{2})(?::([0-9]{2}))?$`)
	looseTime      = regexp.MustCompile(`^([0-9]{1,2})(?:[:.h]?([0-9]{2}))?\s*(am|pm|a\.m\.|p\.m\.)?$`)
)

// TimeOfDay reads text as a time of day on a 24-hour clock, HH:MM: 8:00 reads 08:00.
func TimeOfDay(text string) (string, bool) {
	m := twentyFourHour.FindStringSubmatch(strings.TrimSpace(text))
	if m == nil {
		return "", false
	}
	hour, _ := strconv.Atoi(m[1])
	minute, _ := strconv.Atoi(m[2])
	if hour > 23 || minute > 59 || m[3] != "" && m[3] != "00" {
		return "", false
	}
	return fmt.Sprintf("%02d:%02d", hour, minute), true
}

// TimeOfDayFix is the time of day text likely meant: 8am, 8 pm, 8.30, 0830, 8h30 and
// 8 read 08:00, 20:00, 08:30, 08:30, 08:30 and 08:00. ok is false when nothing is
// clear, as for 25:00.
func TimeOfDayFix(text string) (string, bool) {
	text = strings.ToLower(strings.TrimSpace(text))
	if at, ok := TimeOfDay(text); ok {
		return at, true
	}
	m := looseTime.FindStringSubmatch(text)
	if m == nil {
		return "", false
	}
	hour, _ := strconv.Atoi(m[1])
	minute := 0
	if m[2] != "" {
		minute, _ = strconv.Atoi(m[2])
	}
	if suffix := strings.ReplaceAll(m[3], ".", ""); suffix != "" {
		if hour < 1 || hour > 12 {
			return "", false
		}
		hour %= 12
		if suffix == "pm" {
			hour += 12
		}
	}
	if hour > 23 || minute > 59 {
		return "", false
	}
	return fmt.Sprintf("%02d:%02d", hour, minute), true
}

// timeHasCome reports whether at, HH:MM, has come on now's day.
func timeHasCome(at string, now time.Time) bool {
	hour, minute := hourAndMinute(at)
	return now.Hour()*60+now.Minute() >= hour*60+minute
}

// hourAndMinute reads at, HH:MM, as its hour and minute.
func hourAndMinute(at string) (hour, minute int) {
	fmt.Sscanf(at, "%d:%d", &hour, &minute)
	return hour, minute
}

// weekdayOf reads text as a weekday: Monday, mon, mondays and MON read monday.
func weekdayOf(text string) (string, bool) {
	text = strings.ToLower(strings.TrimSpace(text))
	for _, day := range weekdays {
		if text == day || text == day+"s" || len(text) >= 3 && strings.HasPrefix(day, text) {
			return day, true
		}
	}
	return "", false
}

// weekdayName is a weekday as people write it: Monday.
func weekdayName(day string) string {
	first, size := utf8.DecodeRuneInString(day)
	if size == 0 {
		return ""
	}
	return string(unicode.ToUpper(first)) + day[size:]
}

// ordinal is n as a day of the month: 1st, 2nd, 3rd, 11th, 22nd, 31st.
func ordinal(n int) string {
	suffix := "th"
	if n%100 < 11 || n%100 > 13 {
		switch n % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	return strconv.Itoa(n) + suffix
}

// dayOfMonth reads text as a day of the month: 15, "15", "15th" and "the 15th" read
// 15th, and "last" and "the last day" read last.
func dayOfMonth(text string) (string, bool) {
	text = strings.ToLower(strings.TrimSpace(text))
	text = strings.TrimPrefix(text, "the ")
	text = strings.TrimSuffix(text, " of the month")
	text = strings.TrimSuffix(text, " day")
	if text == lastDay {
		return lastDay, true
	}
	number := text
	for _, suffix := range []string{"st", "nd", "rd", "th"} {
		if cut, ok := strings.CutSuffix(text, suffix); ok {
			number = cut
			break
		}
	}
	n, err := strconv.Atoi(number)
	if err != nil || n < 1 || n > 31 {
		return "", false
	}
	return ordinal(n), true
}

// monthDayNumber is a slot's On as a day of the month, 0 for last. ok is false for a
// weekday or nothing.
func monthDayNumber(on string) (int, bool) {
	if on == lastDay {
		return 0, true
	}
	if normal, valid := dayOfMonth(on); !valid || normal != on {
		return 0, false
	}
	day, _ := strconv.Atoi(strings.TrimRight(on, "stndrh"))
	return day, true
}

// dayIn is on's day in year's month: its own day, or the month's last when on is last
// or a day the month does not have, so the 31st runs on 30 April and on 28 February.
// month may be 0 or 13, as time.Date reads them.
func dayIn(on string, year int, month time.Month, location *time.Location) time.Time {
	first := time.Date(year, month, 1, 0, 0, 0, 0, location)
	last := first.AddDate(0, 1, -1).Day()
	day, _ := monthDayNumber(on)
	if day == 0 || day > last {
		day = last
	}
	return time.Date(first.Year(), first.Month(), day, 0, 0, 0, 0, location)
}

// dayOfMonthName names a monthly slot's day: the 15th, the last day.
func dayOfMonthName(on string) string {
	if on == lastDay {
		return "the last day"
	}
	return "the " + on
}

// ScheduleProblem is one thing wrong with a schedule: the key at fault, such as at,
// at[1], every or on, what is wrong, and for a time that is not one, the time it
// likely meant.
type ScheduleProblem struct {
	Key, Message, Suggestion string
}

// Slots are a schedule's slots, each once, earliest first, and what is wrong with it.
// A schedule with a problem has no slots, so it never runs.
func Slots(schedule dataobject.Schedule) ([]Slot, []ScheduleProblem) {
	var problems []ScheduleProblem
	texts, list := rawTexts(schedule.At)
	if list && len(texts) == 0 {
		problems = append(problems, ScheduleProblem{Key: "at", Message: `the list has no time; give one or more 24-hour times, such as ["08:00", "17:00"]`})
	}
	if !list && len(texts) == 1 && texts[0] == "" {
		problems = append(problems, ScheduleProblem{Key: "at", Message: `give the time of day it runs, on a 24-hour clock, such as "08:00"`})
		texts = nil
	}
	for index, text := range texts {
		if _, ok := TimeOfDay(text); ok {
			continue
		}
		key := "at"
		if list {
			key = fmt.Sprintf("at[%d]", index)
		}
		problem := ScheduleProblem{Key: key, Message: fmt.Sprintf("%q is not a 24-hour time of day; use HH:MM, such as \"08:00\"", text)}
		if fix, ok := TimeOfDayFix(text); ok {
			problem.Suggestion = fix
			problem.Message = fmt.Sprintf("%q is not a 24-hour time of day; use %q", text, fix)
		}
		problems = append(problems, problem)
	}
	every, on := scheduleEvery(schedule), rawText(schedule.On)
	weekday, isWeekday := weekdayOf(on)
	monthDay, isMonthDay := dayOfMonth(on)
	catchUp := strings.ToLower(strings.TrimSpace(schedule.CatchUp))
	switch {
	case every == EveryMonth && on == "":
		problems = append(problems, ScheduleProblem{Key: "on", Message: `a monthly schedule needs a day of the month, 1 to 31, or "last" for the month's last day`})
	case every == EveryMonth && !isMonthDay && isWeekday:
		problems = append(problems, ScheduleProblem{Key: "on", Message: fmt.Sprintf(`a monthly schedule runs on a day of the month, not a weekday; use 1 to 31 or "last", or set every to "week" to run every %s`, weekdayName(weekday))})
	case every == EveryMonth && !isMonthDay:
		problems = append(problems, ScheduleProblem{Key: "on", Message: fmt.Sprintf(`%q is not a day of the month; use 1 to 31, or "last" for the month's last day`, on)})
	case every == EveryMonth && catchUp != "" && catchUp != EveryMonth:
		problems = append(problems, ScheduleProblem{Key: "catchUp", Message: fmt.Sprintf(`a monthly schedule always catches up a missed run later in the month; leave catchUp out (not %q)`, schedule.CatchUp)})
	case every != EveryDay && every != EveryWeek && every != EveryMonth:
		problems = append(problems, ScheduleProblem{Key: "every", Message: fmt.Sprintf(`a schedule runs every "day", every "week" or every "month", not %q; leave every out for every day`, schedule.Every)})
	case every == EveryWeek && on == "":
		problems = append(problems, ScheduleProblem{Key: "on", Message: `a weekly schedule needs a weekday, such as "monday"`})
	case every == EveryWeek && !isWeekday:
		problems = append(problems, ScheduleProblem{Key: "on", Message: fmt.Sprintf("%q is not a weekday; use monday, tuesday, wednesday, thursday, friday, saturday or sunday", on)})
	case every == EveryDay && on != "":
		problem := ScheduleProblem{Key: "on", Message: `a schedule that runs every day takes no day of the month; set every to "month" to run only on it, or leave on out`}
		if !isMonthDay {
			problem.Message = `a schedule that runs every day takes no weekday; set every to "week" to run only on it, or leave on out`
		}
		problems = append(problems, problem)
	case every == EveryDay && catchUp != "" && catchUp != EveryDay:
		problems = append(problems, ScheduleProblem{Key: "catchUp", Message: `a schedule that runs every day catches up only on its day; set every to "week" and on to a weekday, or leave catchUp out`})
	case every == EveryWeek && catchUp != "" && catchUp != EveryDay && catchUp != CatchUpWeek:
		problems = append(problems, ScheduleProblem{Key: "catchUp", Message: fmt.Sprintf(`%q is not a catch-up; use "week" to run a missed weekly time later in the week, or leave it out (its day only)`, schedule.CatchUp)})
	}
	if len(problems) > 0 {
		return nil, problems
	}
	day := ""
	switch every {
	case EveryWeek:
		day = weekday
	case EveryMonth:
		day = monthDay
	}
	catchesUp := every == EveryMonth || every == EveryWeek && catchUp == CatchUpWeek
	var slots []Slot
	for _, text := range texts {
		at, _ := TimeOfDay(text)
		if slot := (Slot{At: at, On: day, CatchUp: catchesUp}); !slices.Contains(slots, slot) {
			slots = append(slots, slot)
		}
	}
	slices.SortFunc(slots, func(a, b Slot) int { return strings.Compare(a.At, b.At) })
	return slots, nil
}

// scheduleEvery is how often a schedule runs, as written in lower case: day when left
// out, or week or month when only on is given.
func scheduleEvery(schedule dataobject.Schedule) string {
	if every := strings.ToLower(strings.TrimSpace(schedule.Every)); every != "" {
		return every
	}
	if on := rawText(schedule.On); on != "" {
		if _, monthly := dayOfMonth(on); monthly {
			return EveryMonth
		}
		return EveryWeek
	}
	return EveryDay
}

// Phrase is a schedule as a sentence reads it: Every day at 08:00 and 17:00, Every
// Monday at 08:00, or later that week if missed, On the 1st of each month at 08:00, or
// later that month if missed.
func Phrase(schedule dataobject.Schedule) string {
	texts, _ := rawTexts(schedule.At)
	var times []string
	for _, text := range texts {
		if normal, ok := TimeOfDay(text); ok {
			text = normal
		}
		if text != "" && !slices.Contains(times, text) {
			times = append(times, text)
		}
	}
	when, after := "Every day", ""
	switch scheduleEvery(schedule) {
	case EveryWeek:
		day, ok := weekdayOf(rawText(schedule.On))
		if !ok {
			day = strings.ToLower(rawText(schedule.On))
		}
		if day == "" {
			day = "…"
		}
		when = "Every " + weekdayName(day)
		if strings.EqualFold(strings.TrimSpace(schedule.CatchUp), CatchUpWeek) {
			after = ", or later that week if missed"
		}
	case EveryMonth:
		when = "On … of each month"
		if day, ok := dayOfMonth(rawText(schedule.On)); ok {
			when = "On " + dayOfMonthName(day) + " of each month"
		}
		after = ", or later that month if missed"
	}
	if len(times) == 0 {
		return when + " at …" + after
	}
	return when + " at " + joinedWithAnd(times) + after
}

func joinedWithAnd(items []string) string {
	if len(items) < 2 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

// rawTexts is an at as written: its time, or each of a list's, and whether it is a
// list.
func rawTexts(raw json.RawMessage) (texts []string, list bool) {
	trimmed := strings.TrimSpace(string(raw))
	if strings.HasPrefix(trimmed, "[") {
		var items []json.RawMessage
		if json.Unmarshal([]byte(trimmed), &items) == nil {
			for _, item := range items {
				texts = append(texts, rawText(item))
			}
			return texts, true
		}
	}
	return []string{rawText(raw)}, false
}

// rawText is a value's text: a string's, or the JSON as written, so 1 reads 1.
func rawText(raw json.RawMessage) string {
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return strings.TrimSpace(text)
	}
	if trimmed := strings.TrimSpace(string(raw)); trimmed != "null" {
		return trimmed
	}
	return ""
}
