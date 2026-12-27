package datalogic

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/expr"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// What a data file's rules can do. A rule follows the writes its on names, and runs
// when its conditions hold for the record. Its actions run in order, in two parts:
//
//   - record.set and record.refuse come before the write. A set changes a field of
//     the record being written, so the change is stored by that write, and a refuse
//     stops it with a message, so nothing is stored and nothing after it runs.
//   - notification.send, log and record.create come after the write has landed,
//     and read the record as it was stored, with its ID.
//
// Rules run in the order the file gives them, and each sees what the ones before it
// set. A rule is matched once, before the write, against the record as it will be
// stored. On an update and a delete, ${event.before.<field id>} reads the record as
// it was.
//
// A record a rule creates sets off the rules of its own object. Those run after
// every action of the write that created it, in the order the records were created,
// and a chain of rules creating records stops MaxRuleDepth deep, so that rules that
// create each other's records cannot run for ever.
const (
	ActionNotify = "notification.send"
	ActionLog    = "log"
	ActionSet    = "record.set"
	ActionCreate = "record.create"
	ActionRefuse = "record.refuse"
)

// Actions lists what a rule in a data file can do. Others of a project's actions
// need a window or a service, which a write does not have.
var Actions = []string{ActionNotify, ActionLog, ActionSet, ActionCreate, ActionRefuse}

// MaxRuleDepth is how deep rules may create records that set off rules: the write a
// person makes is 0 deep, a record its rules create 1, and so on.
const MaxRuleDepth = 8

// Notice is what a rule tells the person using the application, which a view shows
// as a toast.
type Notice struct {
	Title string `json:"title"`
	Body  string `json:"body,omitempty"`
}

// Log is a line a rule writes to the application's log.
type Log struct {
	Object, Rule, Message string
}

// RuleRefusal is a rule stopping a write. Its message is for the person who made it, and
// Field, when set, is the ID of the field it is about, which a form shows it by:
// record.refuse names it in its field param.
type RuleRefusal struct {
	Object, Rule, Field, Message string
}

func (r *RuleRefusal) Error() string { return r.Message }

// Field is one of the object's fields, by ID, name or view name.
func (l *Logic) Field(name string) (dataobject.Field, bool) {
	field, found := l.object.Field(name)
	if !found {
		return dataobject.Field{}, false
	}
	return *field, true
}

// Effects is what the rules of a write did after it landed.
type Effects struct {
	Notices []Notice
	Logs    []Log
	// Problems are records the rules could not create, and chains they had to stop.
	// With any, the write must not land: see Unlanded.
	Problems []error
	// Ran are the rules that ran, in order: the write's, then those of the records
	// they created. Set is what the write's own rules set, by field ID, and Created the
	// records its rules created, as stored. Constructor's Preview log and wails3 edit
	// data simulate say these.
	Ran     []Ran
	Set     map[string]any
	Created []Created
}

// Unlanded is a write that did not land because what its rules do after it could not
// all be done: a record they could not create, or a chain of them that had to stop. A
// write and what its rules write land together or not at all, so nothing of it was
// stored, and nothing its rules would have said was said.
type Unlanded struct {
	// Write is create, update or delete.
	Write string
	// Problems are what could not be done, each naming its rule.
	Problems []error
}

func (u *Unlanded) Error() string {
	done := map[string]string{"create": "saved", "update": "saved", "delete": "deleted"}[u.Write]
	if done == "" {
		done = "written"
	}
	if len(u.Problems) == 0 {
		return "Nothing was " + done
	}
	said := fmt.Sprintf("Nothing was %s, because %v", done, u.Problems[0])
	switch more := len(u.Problems) - 1; more {
	case 0:
		return said
	case 1:
		return said + ", and 1 more rule could not finish"
	default:
		return fmt.Sprintf("%s, and %d more rules could not finish", said, more)
	}
}

// Unlanded is what a write's effects make of it: nil when its rules did everything
// they set out to, and otherwise why the write must not land.
func (e Effects) Unlanded(write string) error {
	if len(e.Problems) == 0 {
		return nil
	}
	return &Unlanded{Write: write, Problems: e.Problems}
}

// Creates are the data files the object's rules create records of, sorted. A write
// may create records of these, and their rules of theirs.
func (l *Logic) Creates() []string {
	var files []string
	for _, rule := range l.rules {
		for _, made := range rule.actions {
			if made.kind == ActionCreate && !made.disabled && !slices.Contains(files, made.object) {
				files = append(files, made.object)
			}
		}
	}
	slices.Sort(files)
	return files
}

// Ran is a rule that ran on a write, by its object and its name, or ID.
type Ran struct {
	Object, Rule string
}

// Created is a record a rule created, by field ID, with the rule and its object.
type Created struct {
	Object, Rule string
	Record       map[string]any
}

// Records is where rules reach the records of a project's other objects: its
// database in an application, and memory in Constructor's Preview. Both run this
// package's rules, so they cannot disagree about what a write does.
type Records interface {
	// Logic is an object's computed values and rules, by its data file's name.
	Logic(object string) (*Logic, error)
	// Create stores a new record of an object, given by field ID, and returns it as
	// stored, by field ID.
	Create(object string, values map[string]any) (map[string]any, error)
}

type rule struct {
	id, name   string
	on         []string
	conditions []viewdoc.LogicCondition
	actions    []action
}

type action struct {
	kind     string
	disabled bool
	// title and body are a notice's, message a log's or a refusal's.
	title, body, message string
	// field is what a set changes, or a refusal is about.
	field *dataobject.Field
	// value is a set's value as written, or expr the expression it works out.
	value json.RawMessage
	expr  *expr.Expr
	// object and values are a create's: the data file, and its fields by name.
	object string
	values map[string]json.RawMessage
}

// compileRule reads one of l's rules. Its conditions, words and values read the
// record as l's computed values do: its fields and computed values, and through its
// references the records of the objects l was compiled with.
func (l *Logic) compileRule(written dataobject.Rule) (rule, []error) {
	object := l.object
	var problems []error
	fail := func(format string, args ...any) {
		problems = append(problems, fmt.Errorf("%s%s: rule %s%s", object.File, dataobject.Extension, written.ID, fmt.Sprintf(format, args...)))
	}
	compiled := rule{id: written.ID, name: written.Name, on: written.On}
	for index, raw := range written.Conditions {
		var condition viewdoc.LogicCondition
		if err := json.Unmarshal(raw, &condition); err != nil {
			fail(", condition %d: %v", index+1, err)
			continue
		}
		if problem := conditionProblem(condition); problem != "" {
			fail(", condition %d: %s", index+1, problem)
			continue
		}
		for _, side := range []string{condition.Left, condition.Right} {
			for _, problem := range l.referenceProblems(written.On, side) {
				fail(", condition %d: %s", index+1, problem)
			}
		}
		compiled.conditions = append(compiled.conditions, condition)
	}
	for index, raw := range written.Actions {
		var given viewdoc.LogicAction
		if err := json.Unmarshal(raw, &given); err != nil {
			fail(", action %d: %v", index+1, err)
			continue
		}
		at := fmt.Sprintf(", action %d (%s)", index+1, given.Type)
		if !slices.Contains(Actions, given.Type) {
			fail(", action %d: %q cannot run on a write. A data file's rules can use %s", index+1, given.Type, strings.Join(Actions, ", "))
			continue
		}
		if len(given.Then) > 0 || len(given.Else) > 0 {
			fail("%s: a data file's rule does not branch. Give each branch a rule of its own, with conditions", at)
			continue
		}
		made := action{kind: given.Type, disabled: given.Disabled}
		for _, text := range actionTexts(given) {
			for _, problem := range l.referenceProblems(written.On, text) {
				fail("%s: %s", at, problem)
			}
		}
		text := func(key string) string { return viewdoc.StringParam(given.Params, key) }
		switch given.Type {
		case ActionNotify:
			made.title, made.body = text("title"), text("body")
			if made.title == "" && made.body == "" {
				fail("%s: a notification needs a title or a body", at)
				continue
			}
		case ActionLog:
			made.message = text("message")
			if made.message == "" {
				fail("%s: give the message to log", at)
				continue
			}
		case ActionRefuse:
			made.message = text("message")
			if made.message == "" {
				fail("%s: a refusal needs the message the person sees", at)
				continue
			}
			if name := text("field"); name != "" {
				field, known := object.Field(name)
				if !known {
					fail("%s: %q is not a field of %s. Use %s", at, name, object.Name, strings.Join(fieldIDs(object), ", "))
					continue
				}
				made.field = field
			}
		case ActionSet:
			if slices.Contains(written.On, "delete") {
				fail("%s: a delete has no record to set a field of. Follow create and update only, or refuse the delete", at)
				continue
			}
			name := text("field")
			field, known := object.Field(name)
			switch {
			case name == "":
				fail("%s: say which field to set", at)
				continue
			case !known:
				fail("%s: %q is not a field of %s. Use %s", at, name, object.Name, strings.Join(fieldIDs(object), ", "))
				continue
			case field.Key:
				fail("%s: %s is the key, which a rule cannot change", at, field.Name)
				continue
			}
			made.field = field
			value, hasValue := given.Params["value"]
			source := text("expr")
			switch {
			case hasValue == (source != ""):
				fail("%s: give either a value or an expr", at)
				continue
			case hasValue:
				if problem := setValueProblem(*field, value, len(written.Conditions) == 0 && !given.Disabled); problem != "" {
					fail("%s: %s", at, problem)
					continue
				}
				made.value = value
			default:
				parsed, err := expr.Parse(source)
				if err == nil {
					// What it reads of other objects, a data-source holds as it holds what
					// the computed values read.
					_, err = parsed.Check(l.types(0, l.reads))
				}
				if err != nil {
					fail("%s: %q: %v. An expr reads the record's fields and computed values by ID, and other records through its references, as a computed value does: %s", at, source, err, strings.Join(fieldIDs(object), ", "))
					continue
				}
				made.expr = parsed
			}
		case ActionCreate:
			made.object = text("object")
			if made.object == "" {
				fail("%s: say which object to create a record of: the name of its data file", at)
				continue
			}
			if raw := given.Params["values"]; len(raw) > 0 {
				if err := json.Unmarshal(raw, &made.values); err != nil {
					fail("%s: values are the new record's fields by name, each with its value: %v", at, err)
					continue
				}
			}
		}
		compiled.actions = append(compiled.actions, made)
	}
	return compiled, problems
}

// standalone is the logic of object compiled with no other, for what of its rules
// does not depend on the objects it reads.
func standalone(object *dataobject.Object) *Logic {
	l := &Logic{object: object, reads: map[string]bool{}}
	l.set = &Set{logic: map[string]*Logic{object.File: l}, files: []string{object.File}, problems: map[string]error{}}
	return l
}

// CheckRules reports what is wrong with the rules of a set of objects taken
// together: a record created of an object there is not, or with a field it does not
// have. wails3 edit check runs it, and so does an application as its data loads.
func CheckRules(objects []*dataobject.Object) error {
	byFile := map[string]*dataobject.Object{}
	for _, object := range objects {
		byFile[object.File] = object
	}
	var problems []error
	for _, object := range objects {
		for _, written := range object.Rules {
			compiled, _ := standalone(object).compileRule(written)
			for index, made := range compiled.actions {
				if made.kind != ActionCreate {
					continue
				}
				at := fmt.Sprintf("%s%s: rule %s, action %d (%s)", object.File, dataobject.Extension, written.ID, index+1, ActionCreate)
				target := byFile[made.object]
				if target == nil {
					problems = append(problems, fmt.Errorf("%s: there is no data file %s%s to create a record of", at, made.object, dataobject.Extension))
					continue
				}
				for _, name := range sortedNames(made.values) {
					if _, known := target.Field(name); !known {
						problems = append(problems, fmt.Errorf("%s: %q is not a field of %s. Use %s", at, name, target.Name, strings.Join(fieldIDs(target), ", ")))
					}
				}
			}
		}
	}
	problems = append(problems, CheckSchedules(objects)) // schedules.go
	return errors.Join(problems...)
}

func sortedNames(values map[string]json.RawMessage) []string {
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// Write is one record's write as its rules see it. Begin runs what comes before it,
// and Landed what follows it.
type Write struct {
	logic  *Logic
	write  string
	before map[string]any
	// Values are the record by field ID, with what the rules set.
	Values map[string]any
	// Set is only what the rules changed, by field ID, as a sample gives a value: a
	// number, a bool, text, a date as text, or a list.
	Set     map[string]any
	matched []int
	depth   int
	// now is the moment the write began, which ${now} reads in its rules.
	now time.Time
	// related is what the rules read of other records, through references and
	// totals, with this record as the write leaves it: see BeginWith.
	related Related
}

// Begin runs the rules that come before a write, which is one of
// dataobject.RuleEvents, of record. before is the record as it was, for an update or
// a delete, or nil. A rule that refuses the write returns a *RuleRefusal, and then
// nothing must be stored. Otherwise the record to store is record with Set applied.
func (l *Logic) Begin(write string, record, before any) (*Write, error) {
	return l.BeginWith(write, record, before, nil)
}

// BeginWith is Begin with the records of other objects its rules read, as computed
// values read them: ${event.customer.tier} through a reference, and a computed value
// that totals the records referring to this one. related may be nil, and then they
// read nothing. The rules read the tables as the write leaves them: related with this
// record added for a create, as it will be stored for an update, and gone for a
// delete, so that a count of the records like it includes the one being saved.
func (l *Logic) BeginWith(write string, record, before any, related Related) (*Write, error) {
	return l.begin(write, Values(record), before, 0, related, l.moment())
}

// begin is BeginWith at now, the moment the write began: a record a rule creates
// begins at its write's, so that its rules read the now that write's did.
func (l *Logic) begin(write string, values map[string]any, before any, depth int, related Related, now time.Time) (*Write, error) {
	w := &Write{logic: l, write: write, Values: values, Set: map[string]any{}, depth: depth, now: now}
	if before != nil {
		w.before = Values(before)
	}
	w.related = l.leaving(related, write, w.Values, w.before)
	for index, rule := range l.rules {
		if !slices.Contains(rule.on, write) {
			continue
		}
		event := w.event(w.Values)
		if !w.matches(rule.conditions, event) {
			continue
		}
		w.matched = append(w.matched, index)
		for _, made := range rule.actions {
			if made.disabled {
				continue
			}
			switch made.kind {
			case ActionRefuse:
				refusal := &RuleRefusal{Object: l.object.File, Rule: rule.id, Message: w.shown(made.message, event)}
				if made.field != nil {
					refusal.Field = made.field.ID
				}
				return nil, refusal
			case ActionSet:
				var value any
				var err error
				if made.expr != nil {
					value, err = made.expr.Eval(w.atNow().envWith(w.Values, w.related, 0))
				} else {
					value, err = w.given(made.value, event)
				}
				if err == nil {
					value, err = Convert(*made.field, value)
				}
				if err != nil {
					return nil, fmt.Errorf("rule %s could not set %s: %w", rule.label(), made.field.Name, err)
				}
				w.Values[made.field.ID], w.Set[made.field.ID] = value, value
				event = w.event(w.Values)
			}
		}
	}
	return w, nil
}

// Landed runs the rules that follow the write, now that stored is the record as it
// was stored. records is where a rule creates records, and may be nil where there is
// nowhere to, which is then a problem of the write.
func (w *Write) Landed(stored any, records Records) Effects {
	effects := Effects{Set: maps.Clone(w.Set)}
	// What follows the write reads the records as they are now it is stored, with what
	// the rules create as they create it: where the records give a reading of
	// themselves, a database's inside the write's transaction, that is what they read.
	related := w.related
	if reading, ok := records.(Reading); ok {
		related = reading.Reading()
	}
	w.related = related
	type pending struct {
		object string
		values map[string]any
		depth  int
		rule   string
	}
	var queue []pending
	run := func(w *Write, stored map[string]any) {
		event := w.event(stored)
		for _, index := range w.matched {
			rule := w.logic.rules[index]
			effects.Ran = append(effects.Ran, Ran{Object: w.logic.object.File, Rule: rule.label()})
			for _, made := range rule.actions {
				if made.disabled {
					continue
				}
				switch made.kind {
				case ActionNotify:
					effects.Notices = append(effects.Notices, Notice{Title: w.shown(made.title, event), Body: w.shown(made.body, event)})
				case ActionLog:
					effects.Logs = append(effects.Logs, Log{Object: w.logic.object.File, Rule: rule.label(), Message: w.text(made.message, event)})
				case ActionCreate:
					values := map[string]any{}
					var problem error
					for _, name := range sortedNames(made.values) {
						value, err := w.given(made.values[name], event)
						if err != nil {
							problem = err
							break
						}
						values[name] = value
					}
					if problem != nil {
						effects.Problems = append(effects.Problems, fmt.Errorf("rule %s could not create a record of %s: %w", rule.label(), made.object, problem))
						continue
					}
					queue = append(queue, pending{object: made.object, values: values, depth: w.depth + 1, rule: rule.label()})
				}
			}
		}
	}
	run(w, Values(stored))
	for len(queue) > 0 {
		next := queue[0]
		queue = queue[1:]
		fail := func(err error) {
			effects.Problems = append(effects.Problems, fmt.Errorf("rule %s could not create a record of %s: %w", next.rule, next.object, err))
		}
		if next.depth >= MaxRuleDepth {
			fail(fmt.Errorf("rules were creating records %d deep, so they were stopped", MaxRuleDepth))
			continue
		}
		if records == nil {
			fail(errors.New("there are no records to create it in"))
			continue
		}
		logic, err := records.Logic(next.object)
		if err != nil {
			fail(err)
			continue
		}
		values, err := logic.byID(next.values)
		if err != nil {
			fail(err)
			continue
		}
		// A created record starts as a draft of its object does, with every default
		// of a field the rule leaves out; then its rules run, and its checks judge
		// what they made of it, as they judge a record a person saves.
		// On the write's own clock: a schedule's, Preview's or a test's.
		moment := w.now
		if moment.IsZero() {
			moment = logic.moment()
		}
		for id, value := range logic.Defaults(moment) {
			if _, set := values[id]; !set {
				values[id] = value
			}
		}
		created, err := logic.begin("create", values, nil, next.depth, related, moment)
		if err != nil {
			fail(err)
			continue
		}
		maps.Copy(created.Values, Values(logic.Fill(created.Values, moment)))
		if refusal := logic.Check(created.Values); refusal != nil {
			fail(refusal)
			continue
		}
		stored, err := records.Create(next.object, created.Values)
		if err != nil {
			fail(err)
			continue
		}
		effects.Created = append(effects.Created, Created{Object: next.object, Rule: next.rule, Record: maps.Clone(stored)})
		created.related = related
		run(created, stored)
	}
	return effects
}

// Reading is Records that can say what values read of other records as the records
// are in the middle of a write: a database's inside the write's transaction, which
// sees what the rules created a moment before, and memory's. Landed reads through it.
type Reading interface {
	Reading() Related
}

// Written runs the rules of a write in one step, with nowhere to create records:
// what they set is not stored, and what they would refuse is not refused. It is what
// a view's canvas uses to say what a write would tell the person.
func (l *Logic) Written(write string, record any) []Notice {
	w, err := l.Begin(write, record, nil)
	if err != nil {
		return nil
	}
	return w.Landed(record, nil).Notices
}

// event is what a rule's conditions and text read: the record's fields by ID, the
// write as action, the object, and on an update or delete the record as it was.
func (w *Write) event(values map[string]any) map[string]any {
	event := w.read(values)
	event["action"], event["object"] = w.write, w.logic.object.File
	if w.before != nil {
		event["before"] = w.read(w.before)
	}
	return event
}

// read is a record as its rules read it: an empty yes or no is no, as a form's
// checkbox and a table show it.
func (w *Write) read(values map[string]any) map[string]any {
	read := maps.Clone(values)
	if read == nil {
		read = map[string]any{}
	}
	for _, field := range w.logic.object.Fields {
		if field.Type == "bool" && read[field.ID] == nil {
			read[field.ID] = false
		}
	}
	return read
}

// text is a rule's text with ${now...} and ${event...} read into it.
func (w *Write) text(text string, event map[string]any) string {
	return w.interpolate(withNow(text, w.now), event, func(_ string, value any) string { return fmt.Sprint(value) })
}

// matches reports whether every one of a rule's conditions holds of event, with
// ${now...} read into their sides and each ${event...} side read as eventValue reads
// it, through references and computed values too.
func (w *Write) matches(conditions []viewdoc.LogicCondition, event map[string]any) bool {
	for _, condition := range conditions {
		// Each side is read here and handed to the one test views make too, by the
		// names it reads, so that what a condition holds never depends on where it ran.
		read, sides := condition, map[string]any{}
		for _, side := range []struct {
			text *string
			name string
		}{{&read.Left, "left"}, {&read.Right, "right"}} {
			text := strings.TrimSpace(withNow(*side.text, w.now))
			if text == "" {
				continue // as the test finds it, with nothing to compare
			}
			sides[side.name] = w.side(text, event)
			*side.text = "${event." + side.name + "}"
		}
		if matched, _ := viewdoc.LogicConditionsMatch([]viewdoc.LogicCondition{read}, sides, runtime.GOOS); !matched {
			return false
		}
	}
	return true
}

// side is what one side of a condition reads: the value of an ${event...}, or the
// text itself.
func (w *Write) side(text string, event map[string]any) any {
	if text == "${event}" || strings.HasPrefix(text, "${event.") && strings.HasSuffix(text, "}") && strings.Count(text, "${") == 1 {
		return w.eventValue(text, event)
	}
	return text
}

// given is a value a rule gives, with ${now...} read into it.
func (w *Write) given(raw json.RawMessage, event map[string]any) (any, error) {
	return w.givenAt(raw, event, w.now)
}

// withNow reads the moment into text where it says ${now} or ${now.datetime}, the
// date and time to the second, ${now.date}, ${now.time}, the hour and minute,
// ${now.monthStart}, ${now.quarterStart}, ${now.yearStart} or ${now.year}. Other text
// is left as it is.
func withNow(text string, moment time.Time) string {
	if !strings.Contains(text, "${now") {
		return text
	}
	return strings.NewReplacer(
		"${now}", moment.Format(time.DateTime),
		"${now.date}", moment.Format(time.DateOnly),
		"${now.datetime}", moment.Format(time.DateTime),
		"${now.time}", moment.Format("15:04"),
		"${now.monthStart}", time.Date(moment.Year(), moment.Month(), 1, 0, 0, 0, 0, moment.Location()).Format(time.DateOnly),
		"${now.quarterStart}", viewdoc.PeriodStart(moment, viewdoc.BucketQuarter).Format(time.DateOnly),
		"${now.yearStart}", time.Date(moment.Year(), time.January, 1, 0, 0, 0, 0, moment.Location()).Format(time.DateOnly),
		"${now.year}", strconv.Itoa(moment.Year()),
	).Replace(text)
}

func (r rule) label() string {
	if r.name != "" {
		return r.name
	}
	return r.id
}

// byID turns a create's values, by field name, ID or view name, into the object's
// field IDs and types.
func (l *Logic) byID(values map[string]any) (map[string]any, error) {
	record := map[string]any{}
	for name, value := range values {
		field, known := l.object.Field(name)
		if !known {
			return nil, fmt.Errorf("%q is not a field of %s", name, l.object.Name)
		}
		converted, err := Convert(*field, value)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", field.Name, err)
		}
		record[field.ID] = converted
	}
	return record, nil
}

// given reads a value a rule gives: text, with ${now...} and ${event...} read into
// it, or a number or a bool as it is. Text that is one ${event...} and nothing else is
// the value it reads, so that a number stays a number.
func (w *Write) givenAt(raw json.RawMessage, event map[string]any, moment time.Time) (any, error) {
	var value any
	if len(raw) == 0 {
		return nil, nil
	}
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, err
	}
	text, ok := value.(string)
	if !ok {
		return value, nil
	}
	text = withNow(text, moment)
	if trimmed := strings.TrimSpace(text); strings.HasPrefix(trimmed, "${event") && strings.Count(trimmed, "${") == 1 && strings.HasSuffix(trimmed, "}") {
		return w.eventValue(trimmed, event), nil
	}
	return w.interpolate(text, event, func(_ string, value any) string { return fmt.Sprint(value) }), nil
}

// Convert makes a value what a field of its type holds, as a sample gives it: a
// number, a bool, text, a date as text, or a list. Nothing is an empty field.
func Convert(field dataobject.Field, value any) (any, error) {
	if value == nil {
		return nil, nil
	}
	switch field.Type {
	case "string", "text":
		if number, ok := value.(float64); ok {
			return Text(number), nil
		}
		return expr.Text(value), nil
	case "int", "float64":
		if text, ok := value.(string); ok && strings.TrimSpace(text) == "" {
			return nil, nil
		}
		number, isNull, ok := expr.Number(value)
		switch {
		case isNull:
			return nil, nil
		case !ok:
			return nil, fmt.Errorf("%v is not a number", Text(value))
		case field.Type == "int" && number != float64(int64(number)):
			return nil, fmt.Errorf("%v is not a whole number", Text(number))
		}
		return number, nil
	case dataobject.TypeMoney:
		// Money is read as it is written, £4.50 or 1.234,50 €, and kept to its
		// currency's smallest unit, as a save keeps it.
		amount, isNull, ok := expr.Number(value)
		if text, isText := value.(string); isText {
			if strings.TrimSpace(text) == "" {
				return nil, nil
			}
			amount, ok = dataobject.ParseNumber(text, "")
			isNull = false
		}
		switch {
		case isNull:
			return nil, nil
		case !ok:
			return nil, fmt.Errorf("%v is not an amount of money", Text(value))
		}
		return dataobject.RoundMoney(amount, field.Currency), nil
	case dataobject.TypeTimeOfDay:
		text := Text(value)
		if strings.TrimSpace(text) == "" {
			return nil, nil
		}
		clock, ok := dataobject.ParseTimeOfDay(text)
		if !ok {
			return nil, fmt.Errorf("%v is not a time of day, such as 09:30", text)
		}
		return clock, nil
	case "bool":
		switch v := value.(type) {
		case bool:
			return v, nil
		case float64:
			return v != 0, nil
		case string:
			switch strings.ToLower(strings.TrimSpace(v)) {
			case "true", "yes", "1":
				return true, nil
			case "false", "no", "0", "":
				return false, nil
			}
		}
		return nil, fmt.Errorf("%v is not yes or no", Text(value))
	case "time":
		if text, ok := value.(string); ok && strings.TrimSpace(text) == "" {
			return nil, nil
		}
		moment, ok := expr.Date(value)
		if !ok {
			return nil, fmt.Errorf("%v is not a date", Text(value))
		}
		return plain(reflect.ValueOf(moment)), nil
	case "[]string":
		switch v := value.(type) {
		case []any:
			return v, nil
		case string:
			var items []any
			for _, item := range strings.Split(v, ",") {
				if item = strings.TrimSpace(item); item != "" {
					items = append(items, item)
				}
			}
			return items, nil
		}
		return []any{Text(value)}, nil
	}
	return value, nil
}

// typeEnv is what an expression over an object's records may read: a field by ID,
// as row.<id> too, and now.
func typeEnv(object *dataobject.Object) expr.TypeEnv {
	known := map[string]bool{}
	for _, field := range object.Fields {
		known[strings.ToLower(field.ID)] = true
	}
	return func(path []string) (expr.Type, bool) {
		if _, found := now(path, Now); found {
			return expr.Any, true
		}
		if len(path) == 2 && strings.EqualFold(path[0], "row") {
			path = path[1:]
		}
		return expr.Any, len(path) == 1 && known[strings.ToLower(path[0])]
	}
}

// now is what an expression reads as now, now.date, now.datetime, now.time and
// now.year, and the days a period starts and ends on (now_periods.go), on clock.
func now(path []string, clock func() time.Time) (any, bool) {
	if len(path) == 1 && strings.EqualFold(path[0], "now") {
		return momentText(clock()), true
	}
	if len(path) != 2 || !strings.EqualFold(path[0], "now") {
		return nil, false
	}
	moment := clock()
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
	if day, found := dataPeriod(path[1], moment); found { // now_periods.go
		return day, true
	}
	return nil, false
}

// momentText is now by itself: the moment, to the second, written as a time field's
// value is, so that class.starts_at <= now orders a time and the moment as times,
// as a view's where does.
func momentText(moment time.Time) string { return moment.Format("2006-01-02 15:04:05") }
