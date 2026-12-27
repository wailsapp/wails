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

// Picks are what a form picks through each of an object's links, by the link's name
// (dataobject.Links): the keys of the records picked, as a select gives them.
type Picks map[string][]string

// SplitPicks reads the keys a choice of many gives, comma-separated, as a multiple
// toggle-group gives them: "3,7" is 3 and 7. Empty is none.
func SplitPicks(text string) []string {
	var keys []string
	for key := range strings.SplitSeq(text, ",") {
		if key = strings.TrimSpace(key); key != "" && !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	}
	return keys
}

// LinkRecords is where a save writes its links, within the save: memory, or a
// database's transaction.
type LinkRecords interface {
	Records
	// Linked lists the records of an object whose field, by ID, holds value.
	Linked(object, field string, value any) ([]map[string]any, error)
	// Remove deletes the record of an object with a key.
	Remove(object string, key any) error
}

// LinkRefusal is a save that did not land because one of the records it picks could
// not be linked: the link record's checks or rules refused it. Nothing of the save
// was stored.
type LinkRefusal struct {
	// Link is the link's name, and Picked the record picked, as it shows.
	Link, Picked string
	Err          error
}

func (r *LinkRefusal) Error() string {
	return fmt.Sprintf("%s could not be linked: %v", r.Picked, r.Err)
}
func (r *LinkRefusal) Unwrap() error { return r.Err }

// SaveLinks makes the links of the record with key what picks says, through each link
// picks names: a link record for each record picked that has none, made as a rule
// makes a record, with its defaults, rules and checks; and the link record of each
// record no longer picked deleted, through its rules. The others are kept as they
// are, with what they say of themselves. A link picks does not name is left alone.
//
// It is meant to run within the save of the record, so that a link that cannot be
// made keeps the record unsaved too: memory's together, or a store's transaction.
func SaveLinks(links []dataobject.Link, key any, picks Picks, records LinkRecords, now time.Time) (Effects, error) {
	var effects Effects
	for _, link := range links {
		picked, given := picks[link.Name]
		if !given {
			continue
		}
		logic, err := records.Logic(link.Object.File)
		if err != nil {
			return Effects{}, err
		}
		linked, err := records.Linked(link.Object.File, link.Via.ID, key)
		if err != nil {
			return Effects{}, err
		}
		have := map[string]bool{}
		for _, record := range linked {
			text := Text(record[link.Pick.ID])
			if slices.Contains(picked, text) && !have[text] {
				have[text] = true
				continue
			}
			// No longer picked, or a second link to one record, which a pick cannot say.
			w, err := logic.Begin("delete", record, record)
			if err != nil {
				return Effects{}, &LinkRefusal{Link: link.Name, Picked: pickedName(link, text, records), Err: err}
			}
			if err := records.Remove(link.Object.File, record[link.Object.Key().ID]); err != nil {
				return Effects{}, err
			}
			effects = JoinEffects(effects, w.Landed(record, records))
		}
		for _, text := range picked {
			if have[text] {
				continue
			}
			made, err := makeLink(link, logic, key, text, records, now)
			if err != nil {
				return Effects{}, &LinkRefusal{Link: link.Name, Picked: pickedName(link, text, records), Err: err}
			}
			effects = JoinEffects(effects, made)
		}
	}
	return effects, nil
}

// makeLink stores a link record from key to the record picked, as a rule creates a
// record: with every default of what it leaves out, through the rules before it and
// the checks, and then the rules that follow it.
func makeLink(link dataobject.Link, logic *Logic, key any, picked string, records LinkRecords, now time.Time) (Effects, error) {
	value, err := FromText(link.Pick, picked)
	if err != nil {
		return Effects{}, err
	}
	values := logic.Defaults(now)
	values[link.Via.ID], values[link.Pick.ID] = key, value
	w, err := logic.Begin("create", values, nil)
	if err != nil {
		return Effects{}, err
	}
	maps.Copy(w.Values, Values(logic.Fill(w.Values, now)))
	if refusal := logic.Check(w.Values); refusal != nil {
		return Effects{}, refusal
	}
	stored, err := records.Create(link.Object.File, w.Values)
	if err != nil {
		return Effects{}, err
	}
	effects := w.Landed(stored, records)
	effects.Created = append([]Created{{Object: link.Object.File, Record: maps.Clone(stored)}}, effects.Created...)
	return effects, nil
}

// pickedName is how the record picked shows, as a reference to it does, or its key
// where it cannot be read.
func pickedName(link dataobject.Link, key string, records LinkRecords) string {
	logic, err := records.Logic(link.Picked)
	if err != nil {
		return key
	}
	object := logic.object
	value, err := FromText(object.Key(), key)
	if err != nil {
		return key
	}
	found, err := records.Linked(link.Picked, object.Key().ID, value)
	if err != nil || len(found) == 0 {
		return key
	}
	if shown := Text(found[0][object.Shown(link.Pick.Display).ID]); shown != "" {
		return shown
	}
	return key
}

// Linked are the keys of the records picked through each link, for the record with
// key, as Picks holds them: what a form editing the record shows ticked.
func Linked(links []dataobject.Link, key any, records LinkRecords) (Picks, error) {
	picks := Picks{}
	var problems []error
	for _, link := range links {
		linked, err := records.Linked(link.Object.File, link.Via.ID, key)
		if err != nil {
			problems = append(problems, err)
			continue
		}
		picks[link.Name] = []string{}
		for _, record := range linked {
			if text := Text(record[link.Pick.ID]); text != "" && !slices.Contains(picks[link.Name], text) {
				picks[link.Name] = append(picks[link.Name], text)
			}
		}
	}
	return picks, errors.Join(problems...)
}

// JoinEffects is what two writes' rules did, one after the other: a save's and its
// links'. Set stays a's, which is what the save's own rules set.
func JoinEffects(a, b Effects) Effects {
	a.Notices = append(a.Notices, b.Notices...)
	a.Logs = append(a.Logs, b.Logs...)
	a.Problems = append(a.Problems, b.Problems...)
	a.Ran = append(a.Ran, b.Ran...)
	a.Created = append(a.Created, b.Created...)
	return a
}
