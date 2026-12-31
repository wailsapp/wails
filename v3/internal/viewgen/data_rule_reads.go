package viewgen

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// A rule reads the record it runs on as ${event.<id>}, by a field's or a computed
// value's ID, and the record a reference points at by going on through it:
// ${event.customer.tier} is the tier of an order's customer, and
// ${event.customer.region.name} the name of a visit's customer's region. Each of those
// is a use of what it reads and of every reference it reads through, wherever the rule
// is, so removing one, or taking a reference away, would leave the rule reading
// nothing.

// eventReference finds a rule's ${event...} references.
var eventReference = regexp.MustCompile(`\$\{event\.[^{}]+\}`)

// eventRead is one of a rule's ${event...} references, and the path it reads from the
// record the rule runs on: ${event.before.customer.tier} reads customer.tier, as it
// was.
type eventRead struct {
	token string
	path  []string
}

func eventReads(text string) []eventRead {
	var reads []eventRead
	for _, token := range eventReference.FindAllString(text, -1) {
		path := strings.Split(strings.TrimSuffix(strings.TrimPrefix(token, "${event."), "}"), ".")
		if path[0] == "before" {
			path = path[1:]
		}
		if len(path) > 0 {
			reads = append(reads, eventRead{token, path})
		}
	}
	return reads
}

// eventStep is a field or a computed value a rule's path reads, by its object's file
// and its ID.
type eventStep struct {
	file, id string
}

// maxEventHops bounds how many references a path is followed through, as a reference
// can point back at its own object.
const maxEventHops = 8

// eventSteps follows a rule's path from the object it runs on as the application reads
// it: by ID, through references, to a field or a computed value. It gives each step,
// the last being what the path ends at, and whether the path reads anything.
func eventSteps(objects []*dataobject.Object, from *dataobject.Object, path []string) ([]eventStep, bool) {
	var steps []eventStep
	at := from
	for i, id := range path {
		last := i == len(path)-1
		if i > maxEventHops || at == nil {
			return steps, false
		}
		if field := fieldWithID(at, id); field != nil {
			steps = append(steps, eventStep{at.File, id})
			if last {
				return steps, true
			}
			if field.References == "" {
				return steps, false
			}
			at = objectNamed(objects, field.References)
			continue
		}
		if last && slices.ContainsFunc(at.Computed, func(value dataobject.Computed) bool { return value.ID == id }) {
			return append(steps, eventStep{at.File, id}), true
		}
		return steps, false
	}
	return steps, false
}

func fieldWithID(object *dataobject.Object, id string) *dataobject.Field {
	for i := range object.Fields {
		if object.Fields[i].ID == id {
			return &object.Fields[i]
		}
	}
	return nil
}

// ruleTexts visits the text of each condition and action of a rule, with the part of
// the rule it is, as a Use names it.
func ruleTexts(rule dataobject.Rule, visit func(part string, text string)) {
	for i, raw := range rule.Conditions {
		visit(fmt.Sprintf("condition %d", i+1), string(raw))
	}
	for i, raw := range rule.Actions {
		var action ruleAction
		_ = json.Unmarshal(raw, &action)
		visit(fmt.Sprintf("action %d (%s)", i+1, action.Type), string(raw))
	}
}

// eachRuleRead visits every ${event...} reference of every rule of objects, each
// part of a rule once, until visit says it has found what it is after there.
func eachRuleRead(objects []*dataobject.Object, visit func(other *dataobject.Object, rule dataobject.Rule, part string, read eventRead) bool) {
	for _, other := range objects {
		for _, rule := range other.Rules {
			ruleTexts(rule, func(part, text string) {
				for _, read := range eventReads(text) {
					if visit(other, rule, part, read) {
						return
					}
				}
			})
		}
	}
}

// ruleReads lists the rules, any object's, that read object's field or computed value
// id: through a reference, or, for a reference, through it. A computed value read by
// its own object's rules is listed too; a field read that way is dataUses' to list,
// with the rest of what names it there.
func ruleReads(objects []*dataobject.Object, object *dataobject.Object, id string, computed bool) []Use {
	var uses []Use
	eachRuleRead(objects, func(other *dataobject.Object, rule dataobject.Rule, part string, read eventRead) bool {
		steps, reads := eventSteps(objects, other, read.path)
		if !reads {
			return false
		}
		for i, step := range steps {
			if step.file == object.File && step.id == id && (i > 0 || i < len(steps)-1 || computed) {
				uses = append(uses, Use{relativeObject(other.File), "rule " + rule.ID, part, read.token})
				return true
			}
		}
		return false
	})
	return uses
}

// ReferenceInUse refuses to take away or move a reference that a rule reads a record
// through.
type ReferenceInUse struct {
	Object, Field, Target string
	Uses                  []Use
}

func (e *ReferenceInUse) Error() string {
	return fmt.Sprintf("%s is still read through by %s, so it was left a reference to %s. Change or remove those first", e.Field, usesText(e.Uses), e.Target)
}

// referencesInUse refuses a change to object that takes away a reference, or moves it
// to an object without what is read through it, while a rule reads through it: a
// visit's ${event.customer.region.name}, with a customer's region made a value of its
// own. before and after are the project's objects as they were and as the change
// leaves them, the object's own among them. A field the change removed is nameUses'
// to refuse.
func referencesInUse(before, after []*dataobject.Object, was, now *dataobject.Object) error {
	for _, field := range was.Fields {
		kept := fieldWithID(now, field.ID)
		if field.References == "" || kept == nil || kept.References == field.References {
			continue
		}
		var broken []Use
		eachRuleRead(before, func(other *dataobject.Object, rule dataobject.Rule, part string, read eventRead) bool {
			steps, reads := eventSteps(before, other, read.path)
			through := slices.Index(steps, eventStep{was.File, field.ID})
			if !reads || through < 0 || through == len(steps)-1 {
				return false
			}
			if _, still := eventSteps(after, objectNamed(after, other.File), read.path); still {
				return false
			}
			broken = append(broken, Use{relativeObject(other.File), "rule " + rule.ID, part, read.token})
			return true
		})
		if len(broken) > 0 {
			target := field.References
			if object := objectNamed(before, target); object != nil {
				target = object.Name
			}
			return &ReferenceInUse{now.Name, field.Name, target, broken}
		}
	}
	return nil
}
