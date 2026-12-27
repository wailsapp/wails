package datalogic

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// ConditionTypes are the tests a data file's rule can make. platform tests the
// system the application runs on.
var ConditionTypes = []string{"equals", "notEquals", "contains", "truthy", "platform"}

// conditionProblem is what is wrong with a condition's shape: a key it does not have,
// such as params, which the original's actions take but a condition does not, or a
// test there is none of. Written as it is, the condition would read nothing and the
// rule would never run, saying nothing.
func conditionProblem(condition viewdoc.LogicCondition) string {
	if _, given := condition.Extra["params"]; given {
		return `a condition takes left and right beside type, not in params: {"type": "equals", "left": "${event.stage}", "right": "Done"}`
	}
	if len(condition.Extra) > 0 {
		keys := make([]string, 0, len(condition.Extra))
		for key := range condition.Extra {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		return fmt.Sprintf("a condition has type, left and right, and not %s", strings.Join(keys, " or "))
	}
	if condition.Type == "" {
		return "say what the condition tests: " + strings.Join(ConditionTypes, ", ")
	}
	if !slices.Contains(ConditionTypes, condition.Type) {
		said := fmt.Sprintf("%q is not a test a condition makes. Use %s", condition.Type, strings.Join(ConditionTypes, ", "))
		if near := dataobject.NearestChoice(condition.Type, ConditionTypes); near != "" {
			said = fmt.Sprintf("%q is not a test a condition makes: did you mean %s?", condition.Type, near)
		}
		return said
	}
	return ""
}

// eventWords are what the original's events wrapped a record's values in, which a
// data file's rule reads without: ${event.values.name} is ${event.name} here.
var eventWords = []string{"values", "row", "record", "data", "fields", "item", "new", "after"}

// referenceProblems are the ${event...} references in text that read nothing on the
// writes a rule follows, each with what was most likely meant. A rule's event holds
// the record's fields and computed values by ID, the write as action, the object, and
// on an update or a delete the record as it was, as before; through a reference it
// reads the record it points at, as a computed value does.
func (l *Logic) referenceProblems(on []string, text string) []string {
	var problems []string
	for _, token := range eventReferences(text) {
		if problem := l.referenceProblem(on, token); problem != "" {
			problems = append(problems, problem)
		}
	}
	return problems
}

func (l *Logic) referenceProblem(on []string, token string) string {
	object := l.object
	if token == "${event}" {
		return ""
	}
	path := strings.Split(strings.TrimSuffix(strings.TrimPrefix(token, "${event."), "}"), ".")
	prefix := "${event."
	if path[0] == "before" {
		if !slices.Contains(on, "update") && !slices.Contains(on, "delete") {
			said := fmt.Sprintf("%s reads the record as it was before an update or a delete, and the rule follows only creates, which have none", token)
			if len(path) > 1 {
				said += fmt.Sprintf(": read ${event.%s}", strings.Join(path[1:], "."))
			}
			return said
		}
		if len(path) == 1 {
			return ""
		}
		path, prefix = path[1:], "${event.before."
	} else if len(path) == 1 && (path[0] == "action" || path[0] == "object") {
		return ""
	}
	schedule := slices.Contains(on, ScheduleWrite)
	if schedule && slices.Contains(scheduleEvent, path[0]) {
		return ""
	}
	name := path[0]
	for _, field := range object.Fields {
		if field.ID != name {
			continue
		}
		if field.References != "" && len(path) > 1 {
			return l.throughProblem(token, prefix+name+".", field, path[1:], 1, l.reads)
		}
		if len(path) > 1 {
			return notThrough(token, prefix, field, path[1])
		}
		return ""
	}
	for _, computed := range object.Computed {
		if computed.ID == name {
			return "" // a computed value reads as a view shows it
		}
	}
	said := func(meant string) string {
		return fmt.Sprintf("%s reads nothing: did you mean %s%s}?", token, prefix, meant)
	}
	if field, known := object.Field(name); known {
		return fmt.Sprintf("%s reads nothing, because a rule reads a field by its ID: %s%s}", token, prefix, field.ID)
	}
	if slices.Contains(eventWords, strings.ToLower(name)) && len(path) > 1 {
		if field, known := object.Field(path[1]); known {
			return said(field.ID)
		}
	}
	for _, computed := range object.Computed {
		if strings.EqualFold(computed.ID, name) || strings.EqualFold(computed.Name, name) {
			return fmt.Sprintf("%s reads nothing, because a rule reads a computed value by its ID: %s%s}", token, prefix, computed.ID)
		}
	}
	names := readable(object)
	if schedule {
		names = append(names, scheduleEvent...)
	}
	if near := dataobject.NearestChoice(name, names); near != "" {
		return said(near)
	}
	if schedule {
		return fmt.Sprintf("%s reads nothing: %s has no field %s. It has %s, and a schedule can read %s", token, object.Name, name, strings.Join(fieldIDs(object), ", "), strings.Join(scheduleEvent, ", "))
	}
	return fmt.Sprintf("%s reads nothing: %s has no field %s. It has %s, and the rule can read action and object", token, object.Name, name, strings.Join(names, ", "))
}

// throughProblem is what is wrong with the rest of a reference's path, read on the
// object field references, or "" if it reads something. read is the path so far, as
// ${event.customer., for the meaning offered. Each object it reads through is noted
// in reads, so that a data-source holds its records for the rule to read.
func (l *Logic) throughProblem(token, read string, field dataobject.Field, path []string, depth int, reads map[string]bool) string {
	target := l.set.logic[field.References]
	if target == nil || depth > maxDepth {
		return "" // a reference to nothing is dataobject.Check's to say
	}
	if reads != nil {
		reads[target.object.File] = true
	}
	name := path[0]
	if next := target.fieldByID(name); next != nil && next.ID == name {
		if next.References != "" && len(path) > 1 {
			return target.throughProblem(token, read+name+".", *next, path[1:], depth+1, reads)
		}
		if len(path) > 1 {
			return notThrough(token, read, *next, path[1])
		}
		return ""
	}
	if value, written := target.computedByID(name); written && (value == nil || value.id == name) {
		return ""
	}
	if known, found := target.object.Field(name); found {
		return fmt.Sprintf("%s reads nothing, because a rule reads a field by its ID: %s%s}", token, read, known.ID)
	}
	if near := dataobject.NearestChoice(name, readable(target.object)); near != "" {
		return fmt.Sprintf("%s reads nothing: did you mean %s%s}?", token, read, near)
	}
	return fmt.Sprintf("%s reads nothing: %s has no field %s. It has %s", token, target.object.Name, name, strings.Join(readable(target.object), ", "))
}

// notThrough is the problem with reading past a field that is not a reference, which
// holds a value of its own and no record to read on into: ${event.customer.tier}
// once customer is no longer a reference, as a person can make it. read is the path
// up to the field, as ${event. or ${event.order., for what the rule can read instead.
func notThrough(token, read string, field dataobject.Field, next string) string {
	return fmt.Sprintf("%s reads nothing: %s is a value of its own, not a reference to a record, so it has no %s. Read %s%s}, or make %s a reference", token, field.Name, next, read, field.ID, field.Name)
}

// scheduleEvent is what a schedule's actions read beside a record's fields: the time
// and day of the slot that ran, and, with a where, how many records it found, those
// counted in words, listed, and their keys (schedules.go).
var scheduleEvent = []string{"at", "date", "count", "counted", "list", "ids"}

// eventReferences are the ${event...} references in text, in order.
func eventReferences(text string) []string {
	var tokens []string
	for {
		start := strings.Index(text, "${event")
		if start < 0 {
			return tokens
		}
		end := strings.IndexByte(text[start:], '}')
		if end < 0 {
			return tokens
		}
		token := text[start : start+end+1]
		if token == "${event}" || strings.HasPrefix(token, "${event.") {
			tokens = append(tokens, token)
		}
		text = text[start+end+1:]
	}
}

// actionTexts are the texts of an action's params that may read the event: its words,
// and the values it sets or creates.
func actionTexts(given viewdoc.LogicAction) []string {
	var texts []string
	for _, key := range []string{"title", "body", "message", "value"} {
		if text := viewdoc.StringParam(given.Params, key); text != "" {
			texts = append(texts, text)
		}
	}
	if raw := given.Params["values"]; len(raw) > 0 {
		var values map[string]json.RawMessage
		if json.Unmarshal(raw, &values) == nil {
			for _, name := range sortedNames(values) {
				var text string
				if json.Unmarshal(values[name], &text) == nil {
					texts = append(texts, text)
				}
			}
		}
	}
	return texts
}
