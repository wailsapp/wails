package importer

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// A column's settings come across to its field one at a time, each tried on the
// object as it stands, so that one a data file refuses is noted and the rest still
// come across: a default a field cannot have does not cost it its choices.
//
//	Constructor column        data file field
//	label                     label
//	required                  required
//	choices                   choices
//	default now on a date     default today
//	default now, today        default now, today
//	default a constant        default the constant
//	onUpdate now              onUpdate now
//	unique                    unique
//	min, max                  min, max
//	exclusiveMin, -Max        exclusiveMin, exclusiveMax
//	maxLength                 maxLength
//	format money              a money field in config.currency, which a view shows as money
//	type time                 a time of day, HH:MM

// fieldArithmetic is a default worked out from another field, as issued_on + 30d.
var fieldArithmetic = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*\s*[-+*/]`)

// following reports whether a default makes a date from another, as out_on + 14d.
func following(def string) bool {
	_, follows := dataobject.Field{Default: def}.Follows()
	return follows
}

// setting is one of a column's settings, ready to give a field.
type setting struct {
	key   string
	apply func(*dataobject.Field)
	// why is set, instead of apply, for a setting no data file can hold yet.
	why string
}

// columnSettings are the settings of c that a field takes, in the order a data file
// lists them, and the ones it cannot.
func columnSettings(c column, field dataobject.Field) []setting {
	var out []setting
	if c.Required {
		// A required reference must name a record, which a data file's checks refuse
		// to leave at none, as Constructor's form did.
		out = append(out, setting{key: "required", apply: func(f *dataobject.Field) { f.Required = true }})
	}
	if len(c.Choices) > 0 {
		choices := make([]string, 0, len(c.Choices))
		for _, choice := range c.Choices {
			switch typed := choice.(type) {
			case string:
				choices = append(choices, strings.TrimSpace(typed))
			case map[string]any:
				choices = append(choices, strings.TrimSpace(text(typed["value"])))
			default:
				choices = append(choices, text(typed))
			}
		}
		out = append(out, setting{key: "choices", apply: func(f *dataobject.Field) { f.Choices = choices }})
	}
	if def := text(c.Default); def != "" {
		out = append(out, defaultSetting(c, field, def))
	}
	if c.OnUpdate != "" {
		switch {
		case !strings.EqualFold(c.OnUpdate, dataobject.OnUpdateNow):
			out = append(out, setting{key: "onUpdate", why: fmt.Sprintf("onUpdate %q is not one a data file has: it has now", c.OnUpdate)})
		case c.Type == "time":
			out = append(out, setting{key: "onUpdate", why: "a time of day stamped on each update is not in data files yet"})
		default:
			out = append(out, setting{key: "onUpdate", apply: func(f *dataobject.Field) { f.OnUpdate = dataobject.OnUpdateNow }})
		}
	}
	if c.Unique {
		out = append(out, setting{key: "unique", apply: func(f *dataobject.Field) { f.Unique = true }})
	}
	for _, bound := range []struct {
		key   string
		value *float64
		set   func(*dataobject.Field, *float64)
	}{
		{"min", c.Min, func(f *dataobject.Field, v *float64) { f.Min = v }},
		{"max", c.Max, func(f *dataobject.Field, v *float64) { f.Max = v }},
		{"exclusiveMin", c.ExclusiveMin, func(f *dataobject.Field, v *float64) { f.ExclusiveMin = v }},
		{"exclusiveMax", c.ExclusiveMax, func(f *dataobject.Field, v *float64) { f.ExclusiveMax = v }},
	} {
		if bound.value != nil {
			value, set := *bound.value, bound.set
			out = append(out, setting{key: bound.key, apply: func(f *dataobject.Field) { set(f, &value) }})
		}
	}
	if c.MaxLength > 0 {
		length := c.MaxLength
		out = append(out, setting{key: "maxLength", apply: func(f *dataobject.Field) { f.MaxLength = &length }})
	}
	if c.Step != nil {
		out = append(out, setting{key: "step", why: "a number's step is not checked on save yet: a form's number field keeps it"})
	}
	if len(c.ChoiceRenames) > 0 || len(c.RenamedFrom) > 0 {
		// An imported project starts its database afresh, so there is nothing to rename.
		out = append(out, setting{key: "renames", why: "a fresh database has no values under former names, so the renames were left out"})
	}
	return out
}

// defaultSetting is the setting for a column's default, which a data file spells as
// now, today or a constant of the field's type.
func defaultSetting(c column, field dataobject.Field, def string) setting {
	switch {
	case strings.EqualFold(def, dataobject.DefaultNow) || strings.EqualFold(def, dataobject.DefaultToday):
		switch {
		case c.Type == "time":
			return setting{key: "default", why: "a time of day that starts as now is not in data files yet"}
		case c.Type == "date" || strings.EqualFold(def, dataobject.DefaultToday) && field.Type == "time":
			// A date column's now is the day it was made.
			return setting{key: "default", apply: func(f *dataobject.Field) { f.Default = dataobject.DefaultToday }}
		}
		word := strings.ToLower(def)
		return setting{key: "default", apply: func(f *dataobject.Field) { f.Default = word }}
	case field.Type == "time" && following(def):
		// A date that follows another, out_on + 14d, is a data file's too.
		return setting{key: "default", apply: func(f *dataobject.Field) { f.Default = def }}
	case fieldArithmetic.MatchString(def) && (field.Type == "time" || field.IsNumber()):
		return setting{key: "default", why: fmt.Sprintf("a default worked out from another field, %s, is not in data files yet: a rule on create can set it", def)}
	}
	if field.Type == "bool" {
		if truth, err := strconv.ParseBool(def); err == nil {
			def = strconv.FormatBool(truth)
		}
	}
	return setting{key: "default", apply: func(f *dataobject.Field) { f.Default = def }}
}

// carrySettings gives field each of c's settings that the object takes with it, and
// says why of each that it does not.
func carrySettings(object *dataobject.Object, field *dataobject.Field, c column) (left map[string]string) {
	left = map[string]string{}
	for _, s := range columnSettings(c, *field) {
		if s.apply == nil {
			left[s.key] = s.why
			continue
		}
		trial := *field
		s.apply(&trial)
		if problem := fieldProblem(object, trial); problem != "" {
			left[s.key] = problem
			continue
		}
		*field = trial
	}
	return left
}

// fieldProblem is what Validate says of the object with field added, or nothing.
func fieldProblem(object *dataobject.Object, field dataobject.Field) string {
	trial := *object
	trial.Fields = append(append([]dataobject.Field(nil), object.Fields...), field)
	trial.Computed, trial.Rules, trial.Samples, trial.Seed = nil, nil, nil, false
	if err := trial.Validate(); err != nil {
		message := err.Error()
		if _, after, found := strings.Cut(message, ": "); found {
			message = after
		}
		return message
	}
	return ""
}

// currencySymbols are the symbols of the currencies a project's config names, for a
// table's currency format.
var currencySymbols = map[string]string{
	"GBP": "£", "USD": "$", "EUR": "€", "AUD": "$", "CAD": "$", "NZD": "$", "JPY": "¥", "INR": "₹", "CHF": "CHF ", "SEK": "kr ",
	"NOK": "kr ", "DKK": "kr ", "ZAR": "R", "SGD": "$", "HKD": "$", "CNY": "¥",
}
