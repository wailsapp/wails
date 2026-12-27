package datalogic

import (
	"maps"
	"strconv"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/datasamples"
)

// SampleOptions are the hooks datasamples generates sample records with, from
// the logic the application runs: computed values worked out as a view shows
// them, and a record refused as a save would refuse it, by a field's check or
// a rule. The Data tab and the CLI's generator both use them, so they make the
// same records.
func SampleOptions(domain string) datasamples.Options {
	compiled := map[*dataobject.Object]*Logic{}
	logicOf := func(object *dataobject.Object) *Logic {
		if logic, ok := compiled[object]; ok {
			return logic
		}
		logic, err := Compile(object)
		if err != nil {
			logic = nil // an object that does not compile has no logic to follow
		}
		compiled[object] = logic
		return logic
	}
	return datasamples.Options{
		Domain: domain,
		Computed: func(object *dataobject.Object, records []map[string]any) []map[string]any {
			logic := logicOf(object)
			if logic == nil {
				return nil
			}
			out := make([]map[string]any, len(records))
			for i, record := range records {
				values := map[string]any{}
				typed := typedSample(logic, record)
				for _, value := range object.Computed {
					text, known := logic.Value(typed, dataobject.ViewName(value.Name))
					if !known || text == "" {
						continue
					}
					if number, err := strconv.ParseFloat(text, 64); err == nil {
						values[value.Name] = number
					} else {
						values[value.Name] = text
					}
				}
				out[i] = values
			}
			return out
		},
		Refuses: func(object *dataobject.Object, record map[string]any, _ []map[string]any) bool {
			logic := logicOf(object)
			if logic == nil {
				return false
			}
			// A table is seeded with a sample as the data file keeps it, with no rules,
			// so it passes the checks as it stands (see SampleProblems).
			typed := typedSample(logic, record)
			if typed == nil || logic.Check(typed) != nil {
				return true
			}
			// A save of it takes the defaults of what it leaves empty and runs the rules
			// before a create, and the checks judge what they make of it. It fails with
			// any error of the rules, a refusal or a value one could not set.
			now := logic.moment()
			values := maps.Clone(typed)
			maps.Copy(values, Values(logic.Fill(values, now)))
			w, err := logic.Begin("create", values, nil)
			if err != nil {
				return true
			}
			// What the rules read of another object's records reads nothing here, where
			// a sample has none, so a field they leave empty is judged as it was given.
			for id, value := range w.Set {
				if !empty(value) {
					continue
				}
				if given, ok := typed[id]; ok {
					w.Values[id] = given
				} else {
					delete(w.Values, id)
				}
			}
			maps.Copy(w.Values, Values(logic.Fill(w.Values, now)))
			maps.Copy(w.Values, logic.Normalised(w.Values))
			return logic.Check(w.Values) != nil
		},
	}
}

// typedSample is a sample record by field ID with each value of its field's
// type, as a save gives the logic; nil when a value does not fit its field.
func typedSample(logic *Logic, sample map[string]any) map[string]any {
	record := logic.Sample(sample)
	for _, field := range logic.object.Fields {
		value, given := record[field.ID]
		if !given {
			continue
		}
		converted, err := Convert(field, value)
		if err != nil {
			return nil
		}
		record[field.ID] = converted
	}
	return record
}
