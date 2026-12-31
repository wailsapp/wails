package datalogic

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// Outcome is what one write did to the records memory holds.
type Outcome struct {
	// Before is the record as it was, for an update or a delete, by field ID.
	Before map[string]any
	// Stored is the record as it was stored, by field ID, and nil for a delete.
	Stored  map[string]any
	Effects Effects
}

// Write runs a write of one of an object's records as an application's data-source
// does: create, update or delete, or save, which updates the record with values' key
// and else creates one. values are by field name, ID or view name. A create starts
// from a new record as a form's draft has it, its numbers 0, its yes or no false and
// its defaults, and an update from the record as it is, so each need name only what
// it gives; a delete names only the key.
// Then it writes as Save does, in the order the app's data-source writes: the rules
// that come before the write, then the checks, unique included, on the record the
// rules leave, so a rule may fill in a required field and a value a rule sets is
// checked. A refusal is a *Refusal or a *RuleRefusal, with nothing stored. The write
// and what its rules create land together, or neither does, with an *Unlanded.
func (m *Memory) Write(object, write string, values map[string]any) (Outcome, error) {
	held, err := m.object(object)
	if err != nil {
		return Outcome{}, err
	}
	given, err := held.logic.byID(values)
	if err != nil {
		return Outcome{}, err
	}
	key := given[held.key.ID]
	at := held.find(key)
	if write == "save" {
		write = "create"
		if at >= 0 {
			write = "update"
		}
	}
	now := m.Now()
	var record map[string]any
	switch write {
	case "create":
		if at >= 0 {
			return Outcome{}, fmt.Errorf("%s already has a record %s", object, Text(key))
		}
		record = held.draft(now)
	case "update", "delete":
		if at < 0 {
			return Outcome{}, fmt.Errorf("%s has no record with %s %s; %s", object, held.key.Name, Text(key), held.keys())
		}
		record = maps.Clone(held.rows[at])
	default:
		return Outcome{}, fmt.Errorf("%q is not a write: create, update, save or delete", write)
	}
	if write == "delete" {
		effects, err := m.Delete(object, key)
		return Outcome{Before: record, Effects: effects}, err
	}
	maps.Copy(record, given)
	return m.write(held, at, record, now)
}

// Simulation is what a write would do to a project's samples, which wails3 edit data
// simulate prints: the record as it would be stored, with its computed values worked
// out, what the rules set and said, and the records they would create. Nothing is
// written to any file.
type Simulation struct {
	Object string `json:"object"`
	Write  string `json:"write"`
	// Now is the time the write ran at, when it was given one, as a record's text
	// gives a time.
	Now string `json:"now,omitempty"`
	// Refused says why the write would not land, and Field the field it is about.
	Refused *SimulatedRefusal `json:"refused,omitempty"`
	// Before and Record are the record as it was and as it would be stored, by the
	// names a view uses, computed values included.
	Before  map[string]string   `json:"before,omitempty"`
	Record  map[string]string   `json:"record,omitempty"`
	Set     map[string]string   `json:"set,omitempty"`
	Rules   []string            `json:"rules"`
	Notices []Notice            `json:"notices"`
	Logs    []string            `json:"logs"`
	Created []SimulatedCreation `json:"created"`
	// Problems are records the rules could not create, though the write landed.
	Problems []string `json:"problems"`
}

// SimulatedRefusal is a write refused by a field's checks or by a rule.
type SimulatedRefusal struct {
	Field   string `json:"field,omitempty"`
	Rule    string `json:"rule,omitempty"`
	Message string `json:"message"`
}

// SimulatedCreation is a record a rule would create.
type SimulatedCreation struct {
	Object string            `json:"object"`
	Rule   string            `json:"rule"`
	Record map[string]string `json:"record"`
}

// Simulate runs one write on objects' samples, held as Preview holds them, and says
// what it did. object is the data file written, and write and values are as Write
// takes them. An error is a write that cannot be tried at all: an object or field
// that does not exist, or a record with no such key.
func Simulate(objects []*dataobject.Object, object, write string, values map[string]any) (*Simulation, error) {
	return SimulateAt(time.Time{}, objects, object, write, values)
}

// SimulateAt is Simulate at another time than now, the zero time being now: the
// samples' defaults, the write's, its stamps and what its rules, computed values and
// a view's where read as now are made at it, so a record due yesterday can be tried
// tomorrow.
func SimulateAt(at time.Time, objects []*dataobject.Object, object, write string, values map[string]any) (*Simulation, error) {
	var clock func() time.Time
	if !at.IsZero() {
		clock = func() time.Time { return at }
	}
	memory, err := NewSampleMemoryAt(clock, objects...)
	if err != nil {
		return nil, err
	}
	logic, err := memory.Logic(object)
	if err != nil {
		return nil, err
	}
	sim := &Simulation{Object: object, Write: write, Now: dataobject.FormatTime(at), Rules: []string{}, Notices: []Notice{}, Logs: []string{}, Created: []SimulatedCreation{}, Problems: []string{}}
	outcome, err := memory.Write(object, write, values)
	var refusal *Refusal
	var ruled *RuleRefusal
	var unlanded *Unlanded
	switch {
	case errors.As(err, &unlanded):
		// What the rules could not do after the write undoes it, so the write is
		// refused, by the first rule at fault.
		sim.Refused = &SimulatedRefusal{Message: unlanded.Error()}
		for _, problem := range unlanded.Problems {
			sim.Problems = append(sim.Problems, problem.Error())
			if errors.As(problem, &ruled) && sim.Refused.Rule == "" {
				sim.Refused.Rule = ruled.Object + ": " + ruled.Rule
			}
		}
		return sim, nil
	case errors.As(err, &refusal):
		sim.Refused = &SimulatedRefusal{Field: dataobject.ViewName(refusal.Field.Name), Message: refusal.Error()}
		return sim, nil
	case errors.As(err, &ruled):
		sim.Refused = &SimulatedRefusal{Rule: ruled.Rule, Message: ruled.Message}
		if field, ok := logic.object.Field(ruled.Field); ok && ruled.Field != "" {
			sim.Refused.Field = dataobject.ViewName(field.Name)
		}
		return sim, nil
	case err != nil:
		return nil, err
	}
	// As a view shows them: a reference as the record it points at, and the totals of
	// the records as the write left them.
	if outcome.Before != nil {
		sim.Before = logic.RowWith(outcome.Before, memory.Reading())
	}
	if outcome.Stored != nil {
		sim.Record = logic.RowWith(outcome.Stored, memory.Reading())
	}
	if len(outcome.Effects.Set) > 0 {
		sim.Set = map[string]string{}
		for _, id := range slices.Sorted(maps.Keys(outcome.Effects.Set)) {
			if field, ok := logic.object.Field(id); ok {
				sim.Set[dataobject.ViewName(field.Name)] = Text(outcome.Effects.Set[id])
			}
		}
	}
	for _, ran := range outcome.Effects.Ran {
		sim.Rules = append(sim.Rules, ran.Object+": "+ran.Rule)
	}
	sim.Notices = append(sim.Notices, outcome.Effects.Notices...)
	for _, log := range outcome.Effects.Logs {
		sim.Logs = append(sim.Logs, log.Object+": "+log.Message)
	}
	for _, created := range outcome.Effects.Created {
		row := map[string]string{}
		if made, err := memory.Logic(created.Object); err == nil {
			row = made.Row(created.Record)
		}
		sim.Created = append(sim.Created, SimulatedCreation{Object: created.Object, Rule: created.Rule, Record: row})
	}
	for _, problem := range outcome.Effects.Problems {
		sim.Problems = append(sim.Problems, problem.Error())
	}
	return sim, nil
}

// keys says the keys of an object's records, for a write that named none of them.
func (held *memoryObject) keys() string {
	if len(held.rows) == 0 {
		return "it has no records"
	}
	var keys []string
	for i, row := range held.rows {
		if i == 10 {
			keys = append(keys, fmt.Sprintf("and %d more", len(held.rows)-i))
			break
		}
		keys = append(keys, Text(row[held.key.ID]))
	}
	return "its records' " + held.key.Name + "s are " + strings.Join(keys, ", ")
}
