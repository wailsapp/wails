package datalogic

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// Memory holds a project's records in memory, as Constructor's Preview does, and runs
// their rules with the engine an application runs them with, so a write in Preview
// does what it does in the application.
//
// A record is held by field ID, as a sample gives its values: numbers, bools, text,
// dates as text and lists.
type Memory struct {
	objects map[string]*memoryObject
	// clock is the time it reads as now: see SetClock.
	clock func() time.Time
}

type memoryObject struct {
	logic *Logic
	key   dataobject.Field
	rows  []map[string]any
	next  int
}

// NewMemory holds the records of objects, starting with the samples of each that
// seeds its table, as an application that makes its tables does.
func NewMemory(objects ...*dataobject.Object) (*Memory, error) {
	m := &Memory{objects: map[string]*memoryObject{}}
	// Compiled together, as an application's are, so that a value or a rule reads the
	// records of the others through references and totals.
	set, err := CompileSet(objects)
	if err != nil {
		return nil, err
	}
	for _, object := range objects {
		logic := set.Logic(object.File)
		held := &memoryObject{logic: logic, key: object.Key()}
		m.objects[object.File] = held
		if object.Seed {
			for _, sample := range object.Samples {
				values, err := logic.byID(sample)
				if err != nil {
					return nil, err
				}
				m.add(held, values)
			}
		}
	}
	if err := CheckRules(objects); err != nil {
		return nil, err
	}
	return m, nil
}

// SetClock gives memory a clock of its own, which Preview and simulate use to try a
// record on another day than today: what a write's defaults and onUpdate stamps are
// made at, and what now is to its rules, its computed values and a data-source's
// where and order. nil is the data logic's clock, Now. Memory's Logic reads it too, so
// a caller asks it for an object's.
func (m *Memory) SetClock(clock func() time.Time) {
	m.clock = clock
	for _, held := range m.objects {
		held.logic.clock = clock
	}
}

// Now is the time memory reads as now: its clock's, or the data logic's, Now.
func (m *Memory) Now() time.Time {
	if m.clock != nil {
		return m.clock()
	}
	return Now()
}

// Logic is an object's computed values and rules.
func (m *Memory) Logic(object string) (*Logic, error) {
	held, err := m.object(object)
	if err != nil {
		return nil, err
	}
	return held.logic, nil
}

func (m *Memory) object(name string) (*memoryObject, error) {
	held := m.objects[name]
	if held == nil {
		return nil, fmt.Errorf("there is no data file %s%s", name, dataobject.Extension)
	}
	return held, nil
}

// Create stores a new record of an object, and returns it as stored, with its key. Its
// checks judge it first, unique values included, as a store does, and a key a record
// already has is refused with KeyTaken: a create adds a record, and never replaces
// one.
func (m *Memory) Create(object string, values map[string]any) (map[string]any, error) {
	held, err := m.object(object)
	if err != nil {
		return nil, err
	}
	values = maps.Clone(values)
	if key := values[held.key.ID]; held.find(key) >= 0 {
		return nil, KeyTaken(key)
	}
	if err := held.checked(values, "create", m.Now()); err != nil {
		return nil, err
	}
	return m.add(held, values), nil
}

// KeyTaken is the refusal of a new record with the key of a record already held, in
// memory and in the app's database alike.
func KeyTaken(key any) error {
	return fmt.Errorf("there is already a record with the key %s", Text(key))
}

// together runs a write and what its rules do after it as the one change a store's
// transaction makes: when the rules could not do everything, memory goes back to how
// it was and the write is *Unlanded.
func (m *Memory) together(write string, change func() (Effects, error)) (Effects, error) {
	before := m.Snapshot()
	effects, err := change()
	if err == nil {
		err = effects.Unlanded(write)
	}
	if err != nil {
		m.Restore(before)
		return Effects{}, err
	}
	return effects, nil
}

// add stores a record, keyed as a store keys one: the next number for an integer key,
// past every key given, as the database numbers one, and for text a new ID, here the
// object's name and a count. Neither is ever a key a record has.
func (m *Memory) add(held *memoryObject, values map[string]any) map[string]any {
	record := maps.Clone(values)
	held.next++
	if key := record[held.key.ID]; key == nil || key == "" || key == 0.0 {
		record[held.key.ID] = held.made()
		for held.find(record[held.key.ID]) >= 0 {
			held.next++
			record[held.key.ID] = held.made()
		}
	} else if number, ok := key.(float64); ok && held.key.Type == "int" && number > float64(held.next) {
		held.next = int(number)
	}
	held.rows = append(held.rows, record)
	return maps.Clone(record)
}

// made is the key the count gives a new record.
func (held *memoryObject) made() any {
	if held.key.Type == "int" {
		return float64(held.next)
	}
	return held.logic.object.File + "-" + strconv.Itoa(held.next)
}

// Reading is what memory's values and rules read of other records: every record it
// holds, as it holds them now, which inside a write includes what the write's rules
// have created so far.
func (m *Memory) Reading() Related {
	return Indexes(func(object string) *Index {
		held := m.objects[object]
		if held == nil {
			return nil
		}
		return NewIndex(held.logic.object, held.rows)
	})
}

// Rows are an object's records, in the order they were added.
func (m *Memory) Rows(object string) []map[string]any {
	held := m.objects[object]
	if held == nil {
		return nil
	}
	rows := make([]map[string]any, len(held.rows))
	for i, row := range held.rows {
		rows[i] = maps.Clone(row)
	}
	return rows
}

// Save writes a record, by field ID, as an application's data source does: an update
// of the record with its key, or else a new one. It writes as write does, which
// Preview and simulate write through as well. A refusal stores nothing: a rule's is a
// *RuleRefusal, a check's a *Refusal. The write and the records its rules create land
// together: if one cannot be created, none is, the write is undone, and Save returns
// an *Unlanded.
func (m *Memory) Save(object string, record map[string]any) (map[string]any, Effects, error) {
	held, err := m.object(object)
	if err != nil {
		return nil, Effects{}, err
	}
	outcome, err := m.write(held, held.find(record[held.key.ID]), Values(record), m.Now())
	if err != nil {
		return nil, Effects{}, err
	}
	return outcome.Stored, outcome.Effects, nil
}

// write is the one way a record reaches memory, from Save and from Write, and so from
// Preview and wails3 edit data simulate. It goes step by step as
// datasource.Source.Save does, so that what they show is what the app stores:
//
//  1. a new record takes the defaults of what it leaves empty, so that the rules read
//     it as it will be stored;
//  2. the rules that come before the write run, and may change or refuse it;
//  3. checked: an update takes its onUpdate stamps and a new record the defaults of
//     what the rules left empty, and then the fields' checks judge the record, unique
//     among them;
//  4. the record is stored, and the rules that follow the write run.
//
// The app takes every step inside one transaction of its database, the rules before
// the write included, so two saves at one moment take turns and the second reads what
// the first wrote. Memory is one change at a time, so its steps read the same.
//
// at is the record's place in held for an update, or -1 for a new one. values is the
// whole record, by field ID, and write may change it.
func (m *Memory) write(held *memoryObject, at int, values map[string]any, now time.Time) (Outcome, error) {
	return m.writeThen(held, at, values, now, nil)
}

// writeThen is write, and then, within the same change, what then does with the
// record as it was stored: a save's links.
func (m *Memory) writeThen(held *memoryObject, at int, values map[string]any, now time.Time, then func(stored map[string]any) (Effects, error)) (Outcome, error) {
	write, outcome := "create", Outcome{}
	var before any
	if at >= 0 {
		write, outcome.Before = "update", maps.Clone(held.rows[at])
		before = outcome.Before
	} else {
		maps.Copy(values, Values(held.logic.Fill(values, now)))
	}
	w, err := held.logic.BeginWith(write, values, before, m.Reading())
	if err != nil {
		return Outcome{}, err
	}
	if err := held.checked(w.Values, write, now); err != nil {
		return Outcome{}, err
	}
	outcome.Effects, err = m.together(write, func() (Effects, error) {
		if at >= 0 {
			held.rows[at] = maps.Clone(w.Values)
			outcome.Stored = maps.Clone(w.Values)
		} else {
			outcome.Stored = m.add(held, w.Values)
		}
		effects := w.Landed(outcome.Stored, m)
		if then == nil || len(effects.Problems) > 0 {
			return effects, nil
		}
		linked, err := then(outcome.Stored)
		return JoinEffects(effects, linked), err
	})
	if err != nil {
		return Outcome{}, err
	}
	return outcome, nil
}

// Delete removes the record with a key through its object's rules. A refusal keeps
// it, and so does a record its rules could not create, with an *Unlanded.
func (m *Memory) Delete(object string, key any) (Effects, error) {
	held, err := m.object(object)
	if err != nil {
		return Effects{}, err
	}
	at := held.find(key)
	if at < 0 {
		return Effects{}, nil
	}
	record := held.rows[at]
	w, err := held.logic.BeginWith("delete", record, record, m.Reading())
	if err != nil {
		return Effects{}, err
	}
	return m.together("delete", func() (Effects, error) {
		held.rows = slices.Delete(held.rows, at, at+1)
		return w.Landed(record, m), nil
	})
}

// checked is what a data source's checks do to a record about to be written: it
// stamps an update, fills what the rules left empty on a create, and refuses a value
// its field's checks refuse or another record holds of a unique field.
func (held *memoryObject) checked(values map[string]any, write string, now time.Time) error {
	stamps := held.logic.Stamps(now)
	if write == "create" {
		stamps = held.logic.Fill(values, now)
	}
	maps.Copy(values, Values(stamps))
	maps.Copy(values, held.logic.Normalised(values))
	if refusal := held.logic.Check(values); refusal != nil {
		return refusal
	}
	// An update keeps its own values; a create's record is none of the records held.
	key := ""
	if write == "update" {
		key = Text(values[held.key.ID])
	}
	for _, field := range held.logic.Unique() {
		value := Text(values[field.ID])
		if value == "" {
			continue
		}
		if slices.ContainsFunc(held.rows, func(row map[string]any) bool {
			return Text(row[field.ID]) == value && (key == "" || Text(row[held.key.ID]) != key)
		}) {
			return UniqueRefusal(field)
		}
	}
	return nil
}

// draft is a new record as a data-source starts one, by field ID: every number 0 and
// every yes or no false, as the app's struct holds them, and then the defaults.
func (held *memoryObject) draft(now time.Time) map[string]any {
	record := map[string]any{}
	for _, field := range held.logic.object.Fields {
		switch {
		case field.Key:
		case field.IsNumber():
			record[field.ID] = 0.0
		case field.Type == "bool":
			record[field.ID] = false
		}
	}
	maps.Copy(record, Values(held.logic.Defaults(now)))
	return record
}

func (held *memoryObject) find(key any) int {
	if key == nil || key == "" {
		return -1
	}
	return slices.IndexFunc(held.rows, func(row map[string]any) bool { return Text(row[held.key.ID]) == Text(key) })
}

// SaveLinked saves a record as Save does, and with it, as one change, the links picks
// gives it (SaveLinks): a link that cannot be made keeps the record unsaved too, with
// a *LinkRefusal.
func (m *Memory) SaveLinked(object string, record map[string]any, picks Picks) (Outcome, error) {
	held, err := m.object(object)
	if err != nil {
		return Outcome{}, err
	}
	links := m.Links(object)
	now := m.Now()
	return m.writeThen(held, held.find(record[held.key.ID]), Values(record), now, func(stored map[string]any) (Effects, error) {
		return SaveLinks(links, stored[held.key.ID], picks, m, now)
	})
}

// Links are the links through which records of object pick many of another.
func (m *Memory) Links(object string) []dataobject.Link {
	objects := make([]*dataobject.Object, 0, len(m.objects))
	for _, name := range slices.Sorted(maps.Keys(m.objects)) {
		objects = append(objects, m.objects[name].logic.object)
	}
	return dataobject.Links(objects, object)
}

// Picked are the keys of the records the record with key picks through each of its
// object's links, as a form editing it shows them.
func (m *Memory) Picked(object string, key any) Picks {
	picks, _ := Linked(m.Links(object), key, m)
	return picks
}

// Linked lists the records of an object whose field, by ID, holds value.
func (m *Memory) Linked(object, field string, value any) ([]map[string]any, error) {
	held, err := m.object(object)
	if err != nil {
		return nil, err
	}
	var found []map[string]any
	for _, row := range held.rows {
		if Text(row[field]) == Text(value) {
			found = append(found, maps.Clone(row))
		}
	}
	return found, nil
}

// Remove deletes the record of an object with a key, with no rules: a save's links
// run theirs.
func (m *Memory) Remove(object string, key any) error {
	held, err := m.object(object)
	if err != nil {
		return err
	}
	if at := held.find(key); at >= 0 {
		held.rows = slices.Delete(held.rows, at, at+1)
	}
	return nil
}
