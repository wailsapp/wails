package datalogic

import (
	"maps"
	"strings"
	"time"
)

// A rule reads its record as a computed value does: a field by its ID, a computed
// value by its ID, and through a reference the record it points at, on through that
// record's references and computed values, so ${event.customer.tier} and
// ${event.order.total} read what a view shows of them. What the event holds as it is,
// the write as action, the object, the record as it was as before, and a schedule's
// run, is read first.

// eventValue is what ${event...}, one reference, reads of event.
func (w *Write) eventValue(token string, event map[string]any) any {
	if token == "${event}" {
		return event
	}
	path := strings.Split(strings.TrimSuffix(strings.TrimPrefix(token, "${event."), "}"), ".")
	if value, found := walk(event, path); found {
		return value
	}
	values := event
	if path[0] == "before" {
		before, _ := event["before"].(map[string]any)
		if before == nil {
			return nil
		}
		// The record as it was reads what it pointed at as the records are now.
		values, path = before, path[1:]
	}
	if len(path) == 0 {
		return nil
	}
	value, _ := w.atNow().lookup(values, w.related, 0, path)
	return value
}

// atNow is the write's logic reading now as the moment the write began, so that what
// its rules work out, and the computed values they read, read the now its text does.
func (w *Write) atNow() *Logic {
	if w.now.IsZero() {
		return w.logic
	}
	at := *w.logic
	at.clock = func() time.Time { return w.now }
	return &at
}

// walk reads path through maps, as the event holds them.
func walk(event map[string]any, path []string) (any, bool) {
	var current any = event
	for _, part := range path {
		held, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		if current, ok = held[part]; !ok {
			return nil, false
		}
	}
	return current, true
}

// interpolate replaces each ${event...} in text with what eventValue reads, as show
// gives it.
func (w *Write) interpolate(text string, event map[string]any, show func(token string, value any) string) string {
	var output strings.Builder
	for {
		start := strings.Index(text, "${event")
		if start < 0 {
			output.WriteString(text)
			return output.String()
		}
		relativeEnd := strings.IndexByte(text[start:], '}')
		if relativeEnd < 0 {
			output.WriteString(text)
			return output.String()
		}
		end := start + relativeEnd + 1
		token := text[start:end]
		output.WriteString(text[:start])
		if token == "${event}" || strings.HasPrefix(token, "${event.") {
			output.WriteString(show(token, w.eventValue(token, event)))
		} else {
			output.WriteString(token)
		}
		text = text[end:]
	}
}

// leaving is related as a write of values leaves it: the record added for a create,
// as it will be stored for an update, and taken out for a delete. A rule before the
// write reads the tables so, as one after it does, and a count of the records like
// this one includes it, once.
func (l *Logic) leaving(related Related, write string, values, before map[string]any) Related {
	if related == nil {
		return nil
	}
	key := l.object.Key().ID
	was := keyText(values[key])
	if before != nil {
		was = keyText(before[key])
	}
	return writing{Related: related, file: l.object.File, key: key, was: was, record: values, gone: write == "delete"}
}

// writing is Related with one record of one object as a write leaves it.
type writing struct {
	Related
	file, key string
	// was is the record's key as it is stored, or "" for one not stored yet.
	was string
	// record is the record as it will be stored, read as the rules change it.
	record map[string]any
	gone   bool
}

func (r writing) Get(object, key string) (map[string]any, bool) {
	if object == r.file && key != "" {
		if key == r.was || key == keyText(r.record[r.key]) {
			if r.gone {
				return nil, false
			}
			return r.shown(), true
		}
	}
	return r.Related.Get(object, key)
}

// unstored is what a new record's key reads as before the store gives it one, so that
// a count of the records counts it: count passes over a record with no key.
const unstored = "(new)"

// shown is the record as the write leaves it, as it changes, with a key.
func (r writing) shown() map[string]any {
	if keyText(r.record[r.key]) != "" {
		return r.record
	}
	record := maps.Clone(r.record)
	record[r.key] = unstored
	return record
}

func (r writing) Referring(object, field, key string) []map[string]any {
	found := r.Related.Referring(object, field, key)
	if object != r.file {
		return found
	}
	found = r.without(found)
	if !r.gone && keyText(r.record[field]) == key {
		found = append(found, r.shown())
	}
	return found
}

func (r writing) All(object string) []map[string]any {
	found := r.Related.All(object)
	if object != r.file {
		return found
	}
	found = r.without(found)
	if !r.gone {
		found = append(found, r.shown())
	}
	return found
}

// without is records with the one being written left out, as it was stored.
func (r writing) without(records []map[string]any) []map[string]any {
	if r.was == "" {
		return records
	}
	kept := make([]map[string]any, 0, len(records))
	for _, record := range records {
		if keyText(record[r.key]) != r.was {
			kept = append(kept, record)
		}
	}
	return kept
}
