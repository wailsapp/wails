package datalogic

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// Refusal is a value a field's checks refuse, which a form shows by that field:
// "Rating must be 5 or less". Rule is one of dataobject's Rule names.
type Refusal struct {
	Field         dataobject.Field
	Rule, Problem string
}

func (r *Refusal) Error() string { return r.Field.Title() + " " + r.Problem }

// Check judges a record about to be written, a struct of the object or a map by
// field ID: a required field must have a value, and each value must be one its
// field's choices, bounds and length allow. It returns the first refusal, in the
// order of the fields, or nil. Unique needs the other records, so the store judges
// it: see Unique and UniqueRefusal.
//
// A number or a yes or no always has a value, as 0 and No are values a record
// holds: Required is about text, times, lists and references. A reference that
// names no record, empty or the key 0 that no record has, is empty, so a required
// one must be chosen.
func (l *Logic) Check(record any) *Refusal {
	values := Values(record)
	for _, field := range l.object.Fields {
		value := values[field.ID]
		if field.References != "" && referenceKey(field, value) == "" {
			if field.Required {
				return &Refusal{Field: field, Rule: dataobject.RuleRequired, Problem: "is required"}
			}
			continue
		}
		if empty(value) {
			if field.Required && !field.IsNumber() && field.Type != "bool" {
				return &Refusal{Field: field, Rule: dataobject.RuleRequired, Problem: "is required"}
			}
			continue
		}
		if problem, rule := field.Problem(value); problem != "" {
			return &Refusal{Field: field, Rule: rule, Problem: problem}
		}
	}
	return nil
}

func empty(value any) bool {
	text, isText := value.(string)
	return value == nil || isText && strings.TrimSpace(text) == ""
}

// Unique lists the fields whose values no two records may share. The key is
// unique already, and is not among them.
func (l *Logic) Unique() []dataobject.Field {
	var unique []dataobject.Field
	for _, field := range l.object.Fields {
		if field.Unique && !field.Key {
			unique = append(unique, field)
		}
	}
	return unique
}

// UniqueRefusal is the refusal of a value another record already has.
func UniqueRefusal(field dataobject.Field) *Refusal {
	return &Refusal{Field: field, Rule: dataobject.RuleUnique, Problem: "must be unique; that value is already in use"}
}

// Defaults are what a new record starts as, by field ID, made at now: every field
// with a default. A draft takes them all.
func (l *Logic) Defaults(now time.Time) map[string]any {
	defaults := map[string]any{}
	for _, field := range l.object.Fields {
		if value, ok := field.DefaultAt(now); ok {
			defaults[field.ID] = value
		}
	}
	// A date that follows another is left empty in a draft, so that it follows the
	// date the record is saved with rather than the one the draft started with.
	return defaults
}

// Follow is what the fields with a following default take from the dates they
// follow, by field ID: each one empty in record whose date has a value. A field
// given a value keeps it.
func (l *Logic) Follow(record any) map[string]any {
	values, followed := Values(record), map[string]any{}
	for _, field := range l.object.Fields {
		following, follows := field.Follows()
		if !follows || !empty(values[field.ID]) {
			continue
		}
		if from, dated := dateOf(values[following.From]); dated {
			followed[field.ID] = following.After(from)
		}
	}
	return followed
}

// dateOf is a field's value as a date: a time, or text that reads as one.
func dateOf(value any) (time.Time, bool) {
	switch value := value.(type) {
	case time.Time:
		return value, !value.IsZero()
	case *time.Time:
		return dateOf(deref(value))
	case string:
		return dataobject.ParseTime(value)
	}
	return time.Time{}, false
}

func deref(moment *time.Time) any {
	if moment == nil {
		return nil
	}
	return *moment
}

// Fill is what a record being created takes of its fields' defaults, made at now:
// those of the text, times and lists it leaves empty. A number or a yes or no
// cannot be told from one that was chosen, so it has its default from the draft
// alone.
func (l *Logic) Fill(record any, now time.Time) map[string]any {
	values, filled := Values(record), map[string]any{}
	for id, value := range l.Defaults(now) {
		field, _ := l.object.Field(id)
		if empty(values[id]) && !field.IsNumber() && field.Type != "bool" {
			filled[id] = value
		}
	}
	// A following date follows what the record has, or has been filled with: Out on
	// chosen as the 3rd makes Due the 17th.
	given := maps.Clone(values)
	maps.Copy(given, filled)
	maps.Copy(filled, l.Follow(given))
	return filled
}

// Stamps are what an update sets, by field ID, made at now: each field with
// onUpdate now.
func (l *Logic) Stamps(now time.Time) map[string]any {
	stamps := map[string]any{}
	for _, field := range l.object.Fields {
		if value, ok := field.StampAt(now); ok {
			stamps[field.ID] = value
		}
	}
	return stamps
}

// Choices are each field's choices, by the field's name in a view, for a select to
// offer: members.choices.level.
func (l *Logic) Choices() map[string][]string {
	choices := map[string][]string{}
	for _, field := range l.object.Fields {
		if len(field.Choices) > 0 {
			choices[dataobject.ViewName(field.Name)] = slices.Clone(field.Choices)
		}
	}
	return choices
}

// SampleProblems say which of a data file's samples a Save would refuse: one whose
// value is not a choice, is out of bounds or too long, or repeats a unique field's
// value in another sample. The canvas and Preview show samples as they are, so one
// that the app could never hold would show what it never will.
func (l *Logic) SampleProblems() []string {
	var problems []string
	defaults := l.Defaults(Now())
	seen := map[string]map[string]int{}
	for i, sample := range l.object.Samples {
		record := l.sampleRecord(sample, defaults)
		if refusal := l.Check(record); refusal != nil {
			problems = append(problems, fmt.Sprintf("sample %d's %s %s", i+1, refusal.Field.Title(), refusal.Problem))
		}
		for _, field := range l.Unique() {
			value := record[field.ID]
			if empty(value) {
				continue
			}
			text := Text(value)
			if seen[field.ID] == nil {
				seen[field.ID] = map[string]int{}
			}
			if first, repeated := seen[field.ID][text]; repeated {
				problems = append(problems, fmt.Sprintf("samples %d and %d have the same %s, %q, which must be unique", first, i+1, field.Title(), text))
				continue
			}
			seen[field.ID][text] = i + 1
		}
	}
	return problems
}
