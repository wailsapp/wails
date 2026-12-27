package datalogic

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/expr"
)

// A data file's schedules (dataobject.Schedule) run here, on a clock that is given,
// so that Constructor's Preview runs them on its simulated one, a test on a fixed one,
// and an application on the time of day. Their actions are a rule's, run by the rules'
// own engine: what a schedule tells, logs and creates is what a rule's action would.

// ScheduleActions are what a schedule can do. With no write, there is no record to
// set a field of or to refuse.
var ScheduleActions = []string{ActionNotify, ActionLog, ActionCreate}

// ScheduleWrite is the write a schedule's actions read as ${event.action}.
const ScheduleWrite = "schedule"

type schedule struct {
	id, name string
	slots    []Slot
	where    *expr.Expr
	order    *Query
	each     bool
	show     []*expr.Expr
	// logic runs the actions: the object's, with the schedule as its one rule.
	logic *Logic
}

func (s schedule) label() string {
	if s.name != "" {
		return s.name
	}
	return s.id
}

// compileSchedules reads the object's schedules into l, and says what is wrong with
// them.
func (l *Logic) compileSchedules() []error {
	object := l.object
	var problems []error
	for index, written := range object.Schedules {
		at := fmt.Sprintf("%s%s: schedule %s", object.File, dataobject.Extension, written.ID)
		if written.ID == "" {
			at = fmt.Sprintf("%s%s: schedule %d", object.File, dataobject.Extension, index+1)
		}
		fail := func(key, format string, args ...any) {
			problems = append(problems, fmt.Errorf("%s, %s: %s", at, key, fmt.Sprintf(format, args...)))
		}
		slots, slotProblems := Slots(written)
		for _, problem := range slotProblems {
			fail(problem.Key, "%s", problem.Message)
		}
		compiled := schedule{id: written.ID, name: written.Name, slots: slots, each: written.Each}
		if source := strings.TrimSpace(written.Where); source != "" {
			parsed, err := expr.Parse(source)
			if err == nil {
				_, err = parsed.Check(l.queryTypes())
			}
			if err != nil {
				fail("where", "%q: %v. It reads the fields and computed values of %s, and now", source, err, object.Name)
			} else {
				compiled.where = parsed
			}
		} else if written.Each {
			fail("each", "each runs the actions once for each record where finds; give where, such as \"true\" for every record")
		}
		if len(written.Order) > 0 {
			query, err := l.Query(Arrangement{Order: written.Order})
			if err != nil {
				fail("order", "%v", err)
			} else {
				compiled.order = query
			}
		}
		for _, part := range splitShow(written.Show) {
			parsed, err := expr.Parse(part)
			if err == nil {
				_, err = parsed.Check(l.queryTypes())
			}
			if err != nil {
				fail("show", "%q: %v. It lists each record found by its fields and computed values", part, err)
				continue
			}
			compiled.show = append(compiled.show, parsed)
		}
		for number, raw := range written.Actions {
			var given struct {
				Type string `json:"type"`
			}
			if json.Unmarshal(raw, &given) == nil && !slices.Contains(ScheduleActions, given.Type) {
				fail(fmt.Sprintf("action %d", number+1), "%q cannot run on a schedule. A schedule can use %s", given.Type, strings.Join(ScheduleActions, ", "))
			}
		}
		actions, actionProblems := l.compileRule(dataobject.Rule{ID: written.ID, Name: written.Name, On: []string{ScheduleWrite}, Actions: written.Actions})
		for _, problem := range actionProblems {
			problems = append(problems, fmt.Errorf("%v", strings.Replace(problem.Error(), ": rule ", ": schedule ", 1)))
		}
		compiled.logic = &Logic{object: object, set: l.set, computed: l.computed, rules: []rule{actions}, reads: l.reads}
		l.schedules = append(l.schedules, compiled)
	}
	return problems
}

// CheckSchedules reports what is wrong with the schedules of a set of objects taken
// together: a record created of an object there is not, or with a field it does not
// have, as CheckRules does for rules.
func CheckSchedules(objects []*dataobject.Object) error {
	if !slices.ContainsFunc(objects, func(o *dataobject.Object) bool { return len(o.Schedules) > 0 }) {
		return nil
	}
	asRules := make([]*dataobject.Object, 0, len(objects))
	for _, object := range objects {
		copied := *object
		copied.Rules, copied.Schedules = nil, nil
		for _, written := range object.Schedules {
			copied.Rules = append(copied.Rules, dataobject.Rule{ID: written.ID, On: []string{ScheduleWrite}, Actions: written.Actions})
		}
		asRules = append(asRules, &copied)
	}
	err := CheckRules(asRules)
	if err == nil {
		return nil
	}
	return errors.New(strings.ReplaceAll(err.Error(), ": rule ", ": schedule "))
}

// splitShow is a show's expressions: what it lists, at its commas outside brackets
// and quotes, so "patient, round(cost, 2)" is two.
func splitShow(show string) []string {
	var parts []string
	depth, quote, start := 0, rune(0), 0
	for i, r := range show {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			}
		case r == '\'' || r == '"':
			quote = r
		case r == '(' || r == '[':
			depth++
		case r == ')' || r == ']':
			depth--
		case r == ',' && depth == 0:
			parts = append(parts, show[start:i])
			start = i + 1
		}
	}
	parts = append(parts, show[start:])
	kept := parts[:0]
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			kept = append(kept, part)
		}
	}
	return kept
}

// HasSchedules reports whether the object has schedules to run.
func (l *Logic) HasSchedules() bool { return len(l.schedules) > 0 }

// ScheduleRecords is where schedules find the records they are about, and create
// records: an application's database, or Preview's memory.
type ScheduleRecords interface {
	Records
	// All are an object's records, by field ID.
	All(object string) ([]map[string]any, error)
	// Together runs do, which creates records of objects and of what their rules
	// create, through the Records it is given, and keeps what it created only when do
	// returns nil: in one transaction of an application's database, or in memory put
	// back as it was. A run of a schedule lands whole or not at all, as a write does.
	Together(objects []string, do func(Records) error) error
}

// All are an object's records, by field ID, for a schedule to look through.
func (m *Memory) All(object string) ([]map[string]any, error) {
	if _, err := m.object(object); err != nil {
		return nil, err
	}
	return m.Rows(object), nil
}

// Together runs do on memory, and puts back what memory held when do fails.
func (m *Memory) Together(_ []string, do func(Records) error) error {
	before := m.Snapshot()
	if err := do(m); err != nil {
		m.Restore(before)
		return err
	}
	return nil
}

// ScheduleStore keeps what schedules ran: the day each slot last ran for, by the key
// Schedules gives it, so that a restart does not run a slot again.
type ScheduleStore interface {
	Ran() (map[string]string, error)
	Record(key, day string) error
}

// MemoryRan keeps what ran in memory, as Preview and a test do.
type MemoryRan struct {
	mu  sync.Mutex
	ran map[string]string
}

// Ran is what ran, slot key by day.
func (m *MemoryRan) Ran() (map[string]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return maps.Clone(m.ran), nil
}

// Record keeps that a slot ran for a day.
func (m *MemoryRan) Record(key, day string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ran == nil {
		m.ran = map[string]string{}
	}
	m.ran[key] = day
	return nil
}

// ScheduleKey is what a slot of an object's schedule is kept by.
func ScheduleKey(object, schedule string, slot Slot) string {
	return object + "/" + schedule + "/" + slot.Key()
}

// ScheduleRun is one slot of a schedule that ran, and what it did.
type ScheduleRun struct {
	Object, Schedule string
	Slot             Slot
	// Date is the day it ran for, which its actions read as ${event.date}.
	Date string
	// Found is how many records its where found, and Rows how many each ran for.
	Found, Rows int
	Effects     Effects
}

// Schedules runs the schedules of a project's objects.
type Schedules struct {
	mu      sync.Mutex
	logics  []*Logic
	records ScheduleRecords
	store   ScheduleStore
}

// NewSchedules runs the schedules of logics, finding and creating records in records
// and keeping what ran in store.
func NewSchedules(logics []*Logic, records ScheduleRecords, store ScheduleStore) *Schedules {
	s := &Schedules{records: records, store: store}
	for _, logic := range logics {
		if logic != nil && logic.HasSchedules() {
			s.logics = append(s.logics, logic)
		}
	}
	slices.SortFunc(s.logics, func(a, b *Logic) int { return strings.Compare(a.object.File, b.object.File) })
	return s
}

// Any reports whether there is a schedule to run.
func (s *Schedules) Any() bool { return len(s.logics) > 0 }

// Run runs each slot that is due at now, once: a slot is kept as run before its
// actions run, so one whose actions fail is not run again each time it is checked.
func (s *Schedules) Run(now time.Time) []ScheduleRun {
	var runs []ScheduleRun
	s.RunEach(now, func(run ScheduleRun) { runs = append(runs, run) })
	return runs
}

// RunEach is Run, handing each run to ran as soon as it has landed, before the next
// begins: Preview makes each one its own step of Undo.
func (s *Schedules) RunEach(now time.Time, ran func(ScheduleRun)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	done, err := s.store.Ran()
	if err != nil {
		ran(ScheduleRun{Effects: Effects{Problems: []error{fmt.Errorf("could not read what the schedules ran: %w", err)}}})
		return
	}
	for _, logic := range s.logics {
		for _, scheduled := range logic.schedules {
			for _, slot := range scheduled.slots {
				key := ScheduleKey(logic.object.File, scheduled.id, slot)
				if !slot.Due(LastFor(done, key), now) {
					continue
				}
				run := ScheduleRun{Object: logic.object.File, Schedule: scheduled.label(), Slot: slot, Date: slot.RanFor(now)}
				if err := s.store.Record(key, run.Date); err != nil {
					run.Effects.Problems = append(run.Effects.Problems, fmt.Errorf("schedule %s did not run, as what it ran could not be kept: %w", scheduled.label(), err))
				} else {
					scheduled.run(&run, s.records, now)
				}
				ran(run)
			}
		}
	}
}

// Next is when the next of the schedules runs, after now, or the zero time when
// there are none.
func (s *Schedules) Next(now time.Time) time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	ran, _ := s.store.Ran()
	var next time.Time
	for _, logic := range s.logics {
		for _, scheduled := range logic.schedules {
			for _, slot := range scheduled.slots {
				at := slot.Next(LastFor(ran, ScheduleKey(logic.object.File, scheduled.id, slot)), now)
				if next.IsZero() || at.Before(next) {
					next = at
				}
			}
		}
	}
	return next
}

// run runs a schedule's actions for a slot: once; or, with where, once if it finds a
// record, with what it found; or, with each, once for each record found. What the
// actions create lands together or not at all: a record that cannot be created keeps
// every other one of the run out too, and nothing the run would have said is said.
func (sc schedule) run(run *ScheduleRun, records ScheduleRecords, now time.Time) {
	event := map[string]any{"at": run.Slot.At, "date": run.Date}
	landed := func(values map[string]any, into Records) Effects {
		// The run's moment is the schedule's clock's, which ${now} reads.
		w := &Write{logic: sc.logic, write: ScheduleWrite, Values: values, Set: map[string]any{}, matched: []int{0}, now: now}
		effects := w.Landed(values, into)
		// The rules' engine says what went wrong as a rule's; it was this schedule's.
		for i, problem := range effects.Problems {
			if text, ours := strings.CutPrefix(problem.Error(), "rule "+sc.label()+" "); ours {
				effects.Problems[i] = errors.New("schedule " + sc.label() + " " + text)
			}
		}
		return effects
	}
	// The records are looked through before anything is written.
	var found []map[string]any
	if sc.where != nil {
		var err error
		if found, err = sc.find(records, now); err != nil {
			run.Effects.Problems = append(run.Effects.Problems, fmt.Errorf("schedule %s could not look through %s: %w", sc.label(), sc.logic.object.File, err))
			return
		}
		run.Found = len(found)
		if len(found) == 0 {
			return
		}
		if !sc.each {
			maps.Copy(event, sc.found(found, now))
		}
	}
	err := records.Together(sc.logic.Creates(), func(into Records) error {
		if !sc.each {
			run.Effects = landed(event, into)
			return run.Effects.Unlanded(ScheduleWrite)
		}
		for index, row := range found {
			values := maps.Clone(row)
			maps.Copy(values, event)
			effects := landed(values, into)
			if len(effects.Problems) > 0 {
				said := make([]string, len(effects.Problems))
				for i, problem := range effects.Problems {
					said[i] = strings.TrimPrefix(problem.Error(), "schedule "+sc.label()+" ")
				}
				run.Effects.Problems = []error{fmt.Errorf("schedule %s was refused for record %d (%d of %d), so it did not run for the records after it, and what it made for the records before it is not kept either: it %s", sc.label(), index+1, index+1, len(found), strings.Join(said, "; "))}
				return run.Effects.Unlanded(ScheduleWrite)
			}
			run.Rows++
			run.Effects.Notices = append(run.Effects.Notices, effects.Notices...)
			run.Effects.Logs = append(run.Effects.Logs, effects.Logs...)
			run.Effects.Ran = append(run.Effects.Ran, effects.Ran...)
			run.Effects.Created = append(run.Effects.Created, effects.Created...)
		}
		return nil
	})
	if err == nil {
		return
	}
	// Nothing of the run landed, so it says only why.
	problems := run.Effects.Problems
	var unlanded *Unlanded
	if !errors.As(err, &unlanded) {
		problems = append(problems, fmt.Errorf("schedule %s could not run: %w", sc.label(), err))
	}
	run.Rows = 0
	run.Effects = Effects{Problems: problems}
}

// find is the records the schedule's where makes true at now, in its order.
func (sc schedule) find(records ScheduleRecords, now time.Time) ([]map[string]any, error) {
	all, err := records.All(sc.logic.object.File)
	if err != nil {
		return nil, err
	}
	var found []map[string]any
	for _, record := range all {
		kept, err := sc.where.Eval(sc.logic.envAt(record, now))
		if err == nil && expr.Truthy(kept) {
			found = append(found, record)
		}
	}
	if sc.order != nil {
		ordered := make([]map[string]any, 0, len(found))
		for _, index := range sc.order.Apply(found) {
			ordered = append(ordered, found[index])
		}
		found = ordered
	}
	return found, nil
}

// found is what the actions of a schedule read of the records it found: count, the
// number; counted, as "2 appointments"; list, each as show says, joined; and ids,
// their keys.
func (sc schedule) found(rows []map[string]any, now time.Time) map[string]any {
	key := sc.logic.object.Key()
	shown, ids := make([]string, len(rows)), make([]any, len(rows))
	for i, row := range rows {
		ids[i] = row[key.ID]
		var parts []string
		for _, part := range sc.show {
			if value, err := part.Eval(sc.logic.envAt(row, now)); err == nil {
				if text := Text(value); text != "" {
					parts = append(parts, text)
				}
			}
		}
		if len(sc.show) == 0 {
			parts = append(parts, Text(row[sc.logic.shownField().ID]))
		}
		shown[i] = strings.Join(parts, " ")
	}
	return map[string]any{
		"count":   float64(len(rows)),
		"counted": counted(len(rows), sc.logic.object.Name),
		"list":    strings.Join(shown, ", "),
		"ids":     ids,
	}
}

// shownField is how a record found is listed with no show: its first text field, or
// else its key.
func (l *Logic) shownField() dataobject.Field {
	for _, field := range l.object.Fields {
		if !field.Key && (field.Type == "string" || field.Type == "text") {
			return field
		}
	}
	return l.object.Key()
}

// counted is n of what an object holds, in words: 1 appointment, 2 appointments.
func counted(n int, name string) string {
	var words strings.Builder
	for i, r := range name {
		if i > 0 && unicode.IsUpper(r) {
			words.WriteRune(' ')
		}
		words.WriteRune(unicode.ToLower(r))
	}
	noun := words.String()
	if n != 1 {
		switch {
		case strings.HasSuffix(noun, "s"), strings.HasSuffix(noun, "x"), strings.HasSuffix(noun, "ch"), strings.HasSuffix(noun, "sh"):
			noun += "es"
		case strings.HasSuffix(noun, "y") && len(noun) > 1 && !strings.ContainsRune("aeiou", rune(noun[len(noun)-2])):
			noun = noun[:len(noun)-1] + "ies"
		default:
			noun += "s"
		}
	}
	return fmt.Sprintf("%d %s", n, noun)
}

// envAt is what a schedule's expressions read of a record, with now at moment: its
// fields, as row.<id> too, and its computed values, by name.
func (l *Logic) envAt(values map[string]any, moment time.Time) expr.Env {
	// The record's computed values, and those they read, read now at moment too.
	at := *l
	at.clock = func() time.Time { return moment }
	var fields expr.Env
	fields = func(path []string) (any, bool) {
		if value, found := nowAt(path, moment); found {
			return value, true
		}
		if found, known := at.env(values)(path); known {
			return found, true
		}
		if len(path) == 2 && strings.EqualFold(path[0], "row") {
			path = path[1:]
		}
		if len(path) != 1 {
			return nil, false
		}
		if field, known := l.object.Field(path[0]); known {
			return values[field.ID], true
		}
		if at, computed := l.computedNamed(path[0]); computed {
			value, _ := l.computed[at].expr.Eval(fields)
			return value, true
		}
		return nil, false
	}
	return fields
}

// nowAt is what an expression reads as now, now.date, now.datetime, now.time and
// now.year, at moment.
func nowAt(path []string, moment time.Time) (any, bool) {
	if len(path) == 1 && strings.EqualFold(path[0], "now") {
		return momentText(moment), true
	}
	if len(path) != 2 || !strings.EqualFold(path[0], "now") {
		return nil, false
	}
	switch path[1] {
	case "date":
		return moment.Format(time.DateOnly), true
	case "datetime":
		return moment.Format("2006-01-02 15:04"), true
	case "time":
		return moment.Format("15:04"), true
	case "year":
		return float64(moment.Year()), true
	}
	return nil, false
}
