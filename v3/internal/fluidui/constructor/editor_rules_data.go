package constructor

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// The Rules tab of a views project edits what its data objects' rules do: the rules
// key of each file in views/data, which an application reads as it runs, and which
// Constructor's canvas and Preview read too (internal/datalogic). A rule follows a
// create, a change or a delete of a record, checks its conditions, and then sets a
// field, refuses the write, shows a notification, writes to the log or creates a
// record of another object.
//
// The tab reads each rule as a sentence, "When a Task is changed and Done is true →
// set Stage to “Done” · show “Task finished”", above the pickers that make it. Every
// change is checked by the code the application runs before anything is written, goes
// through viewgen as wails3 edit data's does, and is one step of history.

// rulesTabLabel is the Inspector tab where a views project's data rules are edited.
// The Logic tab is a constructor.json project's, for the rules that file carries.
const rulesTabLabel = "Rules"

// rulesTabState is what the Rules tab keeps between builds.
type rulesTabState struct {
	folder  string            // the views folder this is about
	object  string            // the file of the object whose rules show
	open    map[string]bool   // rules, by file and ID
	refused map[string]string // why a rule's last change was not written, by file and ID
	reveal  string            // the control revealRule puts the keyboard on, once built
}

func init() {
	registerInspectorPage(inspectorPage{
		Label:   rulesTabLabel,
		Icon:    lucide.Workflow,
		Before:  "Project",
		Offered: func(e *Editor) bool { return viewdoc.IsViewFile(e.Path) && e.stage != stageComponent },
		Fields:  (*Editor).dataRuleFields,
	})
}

// rulesPage lays out the Rules tab, with the Data tab's fields.
type rulesPage struct {
	*dataPage
	object  *dataobject.Object
	objects []*dataobject.Object
	writers []viewWriter // the views' controls that write the object (editor_rules_writers.go)
}

func (e *Editor) dataRuleFields(parent string, width float64, y *float64) ([]*fluidui.Widget, error) {
	page := &rulesPage{dataPage: &dataPage{e: e, parent: parent, width: width, y: *y}}
	page.build()
	*y = page.y
	return page.defs, nil
}

func (p *rulesPage) build() {
	e := p.e
	dir := e.dataFolder()
	if e.rulesTab.folder != dir {
		e.rulesTab = rulesTabState{folder: dir}
	}
	p.text("rules:subtitle", "What happens when a record is created, changed or deleted. Rules are saved in each object's data file, and run the same in Preview and in the app.", 10, 42, 400)
	objects, err := viewgen.Objects(dir)
	if err != nil {
		p.text("rules:error", "Could not read the data files: "+err.Error(), 10, 56, 400)
		return
	}
	if len(objects) == 0 {
		p.text("rules:empty", "Rules belong to a data object. Make one in the Data tab, then say here what happens when its records are written.", 10, 42, 400)
		p.button("rules:open-data", "Open the Data tab", func() {
			e.inspectorTab = dataTabLabel
			e.inspectorDirty = true
		})
		return
	}
	p.objects = objects
	at := slices.IndexFunc(objects, func(o *dataobject.Object) bool { return o.File == e.rulesTab.object })
	if at < 0 {
		at = 0
	}
	p.object = objects[at]
	e.rulesTab.object = p.object.File
	p.writers = viewWriters(dir, p.object.File)
	if len(objects) > 1 {
		options := make([]fluidui.SelectOption, len(objects))
		for i, object := range objects {
			options[i] = fluidui.SelectOption{Value: object.File, Label: object.Name}
		}
		p.choose("rules:object", "Rules of", p.object.File, options, func(file string) {
			e.rulesTab.object = file
			e.inspectorDirty = true
		})
	} else {
		p.text("rules:object-name", p.object.Name, 13, 20, 600)
	}
	if len(p.object.Rules) == 0 {
		p.text("rules:none", "No rules yet. A rule follows a create, a change or a delete of a "+p.object.Name+", checks what you ask it to, and then sets a field, refuses the write, shows a notification, writes to the log or creates another record.", 10, 56, 400)
	}
	for index, rule := range p.object.Rules {
		p.rule(index, rule)
	}
	p.newRule()
	p.payload()
}

// --- the sentence a rule reads as ---

// ruleSentence is a rule as a sentence: its writes, its conditions and what it does.
func ruleSentence(object *dataobject.Object, rule dataobject.Rule) string {
	conditions, actions := ruleParts(rule)
	var text strings.Builder
	if !viewgen.RuleOn(rule) {
		text.WriteString("Off: ")
	}
	text.WriteString("When " + article(object.Name) + " " + object.Name + " is " + writesText(rule.On))
	for _, condition := range conditions {
		text.WriteString(" and " + conditionText(object, condition))
	}
	text.WriteString(" →")
	if len(actions) == 0 {
		text.WriteString(" nothing")
	}
	for i, action := range actions {
		if i > 0 {
			text.WriteString(" ·")
		}
		text.WriteString(" " + actionText(object, action))
	}
	return text.String()
}

var writeWords = map[string]string{"create": "created", "update": "changed", "delete": "deleted"}

func writesText(on []string) string {
	words := make([]string, 0, len(on))
	for _, write := range dataobject.RuleEvents {
		if slices.Contains(on, write) {
			words = append(words, writeWords[write])
		}
	}
	if len(words) == 0 {
		return "written"
	}
	if len(words) == 1 {
		return words[0]
	}
	return strings.Join(words[:len(words)-1], ", ") + " or " + words[len(words)-1]
}

func article(name string) string {
	if name != "" && strings.ContainsRune("AEIOUaeiou", rune(name[0])) {
		return "an"
	}
	return "a"
}

var conditionWords = map[string]string{"equals": "is", "notEquals": "is not", "contains": "contains", "truthy": "is set"}

// conditionTypes are the tests a data rule's condition can make, in the order the
// menu gives them.
var conditionTypes = []fluidui.SelectOption{
	{Value: "equals", Label: "is"},
	{Value: "notEquals", Label: "is not"},
	{Value: "contains", Label: "contains"},
	{Value: "truthy", Label: "is set"},
}

func conditionText(object *dataobject.Object, condition viewdoc.LogicCondition) string {
	words := conditionWords[condition.Type]
	if words == "" {
		words = condition.Type
	}
	if condition.Type == "truthy" {
		return valueText(object, condition.Left) + " " + words
	}
	return valueText(object, condition.Left) + " " + words + " " + valueText(object, condition.Right)
}

// valueText is how a sentence reads a value a rule gives: a field by its name, the
// record as it was, the write, or text in quotes.
func valueText(object *dataobject.Object, value string) string {
	value = strings.TrimSpace(value)
	if label, ok := tokenLabel(object, value); ok {
		return label
	}
	if value == "true" || value == "false" {
		return value
	}
	if _, err := strconv.ParseFloat(value, 64); err == nil {
		return value
	}
	return "“" + value + "”"
}

func tokenLabel(object *dataobject.Object, value string) (string, bool) {
	if !strings.HasPrefix(value, "${event.") || !strings.HasSuffix(value, "}") || strings.Count(value, "${") != 1 {
		return "", false
	}
	path := strings.TrimSuffix(strings.TrimPrefix(value, "${event."), "}")
	switch path {
	case "action":
		return "the write", true
	case "object":
		return "the object", true
	}
	before := strings.HasPrefix(path, "before.")
	field, known := object.Field(strings.TrimPrefix(path, "before."))
	if !known {
		return "", false
	}
	if before {
		return field.Name + " before", true
	}
	return field.Name, true
}

var actionWords = []fluidui.SelectOption{
	{Value: datalogic.ActionSet, Label: "Set a field"},
	{Value: datalogic.ActionRefuse, Label: "Refuse the write"},
	{Value: datalogic.ActionNotify, Label: "Show a notification"},
	{Value: datalogic.ActionLog, Label: "Write to the log"},
	{Value: datalogic.ActionCreate, Label: "Create a record"},
}

func actionText(object *dataobject.Object, action viewdoc.LogicAction) string {
	param := func(key string) string { return viewdoc.StringParam(action.Params, key) }
	var text string
	switch action.Type {
	case datalogic.ActionSet:
		name := param("field")
		if field, known := object.Field(name); known {
			name = field.Name
		}
		if source := param("expr"); source != "" {
			text = "set " + name + " to " + source
		} else {
			text = "set " + name + " to " + valueText(object, rawText(action.Params["value"]))
		}
	case datalogic.ActionRefuse:
		text = "refuse with “" + param("message") + "”"
	case datalogic.ActionNotify:
		text = "show “" + viewdoc.FirstNonEmpty(param("title"), param("body")) + "”"
	case datalogic.ActionLog:
		text = "log “" + param("message") + "”"
	case datalogic.ActionCreate:
		text = "create a record of " + param("object")
	default:
		text = action.Type
	}
	if action.Disabled {
		text += " (off)"
	}
	return text
}

// rawText is a parameter's value as the field that edits it shows it: text as it is,
// and a number or a bool as JSON writes it.
func rawText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return text
	}
	return string(raw)
}

// ruleParts reads a rule's conditions and actions. What does not read is left out:
// the problems under the rule say why.
func ruleParts(rule dataobject.Rule) ([]viewdoc.LogicCondition, []viewdoc.LogicAction) {
	var conditions []viewdoc.LogicCondition
	for _, raw := range rule.Conditions {
		var condition viewdoc.LogicCondition
		if json.Unmarshal(raw, &condition) == nil {
			conditions = append(conditions, condition)
		}
	}
	var actions []viewdoc.LogicAction
	for _, raw := range rule.Actions {
		var action viewdoc.LogicAction
		if json.Unmarshal(raw, &action) == nil {
			actions = append(actions, action)
		}
	}
	return conditions, actions
}

// --- values a rule can read ---

// ruleValues are what a rule's conditions and text can read for an object: each
// field, each field as it was before an update or a delete, and the write.
func ruleValues(object *dataobject.Object, on []string) []fluidui.SelectOption {
	var options []fluidui.SelectOption
	for _, field := range object.Fields {
		options = append(options, fluidui.SelectOption{Value: "${event." + field.ID + "}", Label: field.Name})
	}
	if slices.Contains(on, "update") || slices.Contains(on, "delete") {
		for _, field := range object.Fields {
			options = append(options, fluidui.SelectOption{Value: "${event.before." + field.ID + "}", Label: field.Name + " before"})
		}
	}
	options = append(options, fluidui.SelectOption{Value: "${event.action}", Label: "The write (create, update or delete)"})
	return options
}

// withValue is options with value among them, for a menu whose choice was typed by
// hand in the file.
func withValue(options []fluidui.SelectOption, value string) []fluidui.SelectOption {
	if value == "" || slices.ContainsFunc(options, func(o fluidui.SelectOption) bool { return o.Value == value }) {
		return options
	}
	return append(slices.Clone(options), fluidui.SelectOption{Value: value, Label: value})
}

// payload lists what a rule of the object can read, as the application gives it
// (what an event carries, named as a rule writes it).
func (p *rulesPage) payload() {
	var lines []string
	for _, option := range ruleValues(p.object, dataobject.RuleEvents) {
		lines = append(lines, option.Value+" · "+option.Label)
	}
	p.text("rules:payload-title", "What a rule can read", 12, 20, 600)
	p.text("rules:payload", "Conditions and text read these. "+strings.Join(lines, "; ")+". The ones before read the record as it was, on a change or a delete.", 10, float64(28+14*((len(lines)+1)/2)), 400)
}

// --- a rule ---

func rulePrefix(file, id string) string { return "rules:" + file + ":" + id }

func (p *rulesPage) rule(index int, rule dataobject.Rule) {
	e := p.e
	file := p.object.File
	prefix := rulePrefix(file, rule.ID)
	key := file + ":" + rule.ID
	open := e.rulesTab.open[key]
	from := len(p.defs)
	defer func() { p.nameControls(from, "", ruleName(rule)) }()
	sentence := ruleSentence(p.object, rule)
	p.text(prefix, sentence, 11, wrappedHeight(sentence, p.width, 11), 500)
	if follows := writersText(p.writers, rule.On); follows != "" {
		p.text(prefix+":follows", follows, 10, wrappedHeight(follows, p.width, 10), 400)
	}
	p.tools(prefix, rule, index, open)
	problem := p.ruleProblem(rule.ID)
	if refused := e.rulesTab.refused[key]; refused != "" {
		problem = strings.TrimSpace("Not written: " + refused + "\n" + problem)
	}
	if problem != "" {
		p.text(prefix+":problem", problem, 10, wrappedHeight(problem, p.width, 10), 400)
	}
	p.advice(prefix, rule) // editor_rules_advice.go
	if !open {
		return
	}
	p.input(prefix+":name", "Name", rule.Name, "Finish a task", nil, func(text string) {
		e.ruleEdit(file, rule.ID, "Rename rule", prefix+":name", func(r *editedRule) error {
			r.Name = strings.TrimSpace(text)
			return nil
		})
	})
	p.text(prefix+":on-title", "When "+article(p.object.Name)+" "+p.object.Name+" is", 11, 17, 600)
	for _, write := range dataobject.RuleEvents {
		write := write
		p.toggle(prefix+":on:"+write, strings.ToUpper(writeWords[write][:1])+writeWords[write][1:], slices.Contains(rule.On, write), func(on bool) {
			e.ruleEdit(file, rule.ID, "Change when "+ruleName(rule)+" runs", "", func(r *editedRule) error {
				r.On = slices.DeleteFunc(r.On, func(w string) bool { return w == write })
				if on {
					r.On = append(r.On, write)
				}
				r.On = orderedWrites(r.On)
				if len(r.On) == 0 {
					return errors.New("a rule follows at least one write: keep created, changed or deleted on")
				}
				return nil
			})
		})
	}
	conditions, actions := ruleParts(rule)
	p.conditions(rule, conditions)
	p.actions(rule, actions)
}

func ruleName(rule dataobject.Rule) string {
	if rule.Name != "" {
		return rule.Name
	}
	return rule.ID
}

func orderedWrites(on []string) []string {
	var ordered []string
	for _, write := range dataobject.RuleEvents {
		if slices.Contains(on, write) {
			ordered = append(ordered, write)
		}
	}
	return ordered
}

// tools is a row of small buttons under a rule's sentence: open it to edit, move it
// up or down, switch it off or on, and remove it. Each is named for the rule it acts
// on, and the row keeps its own places, as the Inspector stretches only what is
// directly on the page.
func (p *rulesPage) tools(prefix string, rule dataobject.Rule, index int, open bool) {
	e := p.e
	file := p.object.File
	id, name, on := rule.ID, ruleName(rule), viewgen.RuleOn(rule)
	key := file + ":" + id
	type tool struct {
		key, text, label string
		run              func()
		enabled          bool
	}
	move := func(by int) func() {
		return func() {
			e.dataRulesUpdate(file, id, "Move "+name, "", func(object *dataobject.Object) error {
				return viewgen.ApplyMoveRule(object, id, by)
			})
		}
	}
	switchText := map[bool]string{true: "Turn off", false: "Turn on"}[on]
	tools := []tool{
		{"edit", map[bool]string{true: "Done", false: "Edit"}[open], map[bool]string{true: "Fold ", false: "Edit "}[open] + name, func() {
			if e.rulesTab.open == nil {
				e.rulesTab.open = map[string]bool{}
			}
			e.rulesTab.open[key] = !open
			e.inspectorFocus = prefix + ":tool:edit"
			e.inspectorDirty = true
		}, true},
		{"up", "Up", "Move " + name + " up", move(-1), index > 0},
		{"down", "Down", "Move " + name + " down", move(1), index < len(p.object.Rules)-1},
		{"switch", map[bool]string{true: "Off", false: "On"}[on], switchText + " " + name, func() {
			e.dataRulesUpdate(file, id, switchText+" "+name, "", func(object *dataobject.Object) error {
				return viewgen.ApplySwitchRule(object, id, !on)
			})
		}, true},
		{"remove", "Remove", "Remove " + name, func() {
			e.dataRulesUpdate(file, id, "Remove "+name, "", func(object *dataobject.Object) error {
				return viewgen.ApplyRemoveRule(object, id)
			})
		}, true},
	}
	row := &fluidui.Widget{ID: prefix + ":tools", Parent: p.parent, Kind: fluidui.FlexKind, Flex: absolute(0, p.y, p.width, 26)}
	row.Flex.Direction, row.Flex.Gap = fluidui.Row, 4
	p.defs = append(p.defs, row)
	for _, t := range tools {
		w := &fluidui.Widget{ID: prefix + ":tool:" + t.key, Parent: row.ID, Kind: fluidui.ButtonKind, Text: t.text, Variant: fluidui.Outline, Disabled: !t.enabled, Flex: &fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(26)}}
		w.Accessibility = &fluidui.AccessibilityOptions{Label: ptr(t.label)}
		run := t.run
		w.OnEvent = func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				run()
			}
		}
		p.defs = append(p.defs, w)
	}
	p.y += 30
}

// nameControls gives the controls built since from an accessible name that says what
// they belong to, as every rule's "Field" or "Message" would otherwise be one name to
// a screen reader: "Condition 2: Test", or the rule's name after it.
func (p *rulesPage) nameControls(from int, before, after string) {
	for _, w := range p.defs[from:] {
		switch w.Kind {
		case fluidui.ButtonKind, fluidui.SelectKind, fluidui.InputKind, fluidui.SwitchKind:
		default:
			continue
		}
		if w.Accessibility == nil {
			w.Accessibility = &fluidui.AccessibilityOptions{}
		}
		if w.Accessibility.Label == nil {
			w.Accessibility.Label = ptr(w.Text)
		}
		label := *w.Accessibility.Label
		if before != "" && !strings.HasPrefix(label, before) {
			label = before + ": " + label
		}
		if after != "" && !strings.Contains(label, after) {
			label += ", " + after
		}
		w.Accessibility.Label = ptr(label)
	}
}

// wrappedHeight is about the height text of size takes once wrapped at width, for a
// page laid out before it is measured.
func wrappedHeight(text string, width, size float64) float64 {
	perLine := max(1, int(width/(size*0.55)))
	lines := 0
	for _, line := range strings.Split(text, "\n") {
		lines += 1 + len([]rune(line))/perLine
	}
	return float64(lines)*(size+5) + 4
}

// ruleProblem is what the code the app runs says is wrong with a rule, written by
// hand in the file, or nothing. The tab itself writes nothing that fails.
func (p *rulesPage) ruleProblem(id string) string {
	_, err := datalogic.Compile(p.object)
	if err == nil {
		err = datalogic.CheckRules(p.objects)
	}
	if err == nil {
		return ""
	}
	var lines []string
	for _, line := range strings.Split(err.Error(), "\n") {
		if strings.Contains(line, "rule "+id+",") || strings.Contains(line, "rule "+id+":") {
			lines = append(lines, ruleMessage(line))
		}
	}
	return strings.Join(lines, "\n")
}

// ruleMessage drops the file and rule from a problem, which the card already shows.
func ruleMessage(message string) string {
	if at := strings.Index(message, ": rule "); at >= 0 {
		message = message[at+len(": rule "):]
		if _, after, found := strings.Cut(message, ": "); found {
			message = after
		}
	}
	return message
}

// --- conditions ---

func (p *rulesPage) conditions(rule dataobject.Rule, conditions []viewdoc.LogicCondition) {
	e := p.e
	file := p.object.File
	prefix := rulePrefix(file, rule.ID) + ":condition"
	p.text(prefix+"s-title", "Only when", 11, 17, 600)
	if len(conditions) == 0 {
		p.text(prefix+"s-empty", "Always, for every "+writesText(rule.On)+" "+p.object.Name+". Add a condition to narrow it.", 10, 28, 400)
	}
	values := ruleValues(p.object, rule.On)
	for index, condition := range conditions {
		index, condition := index, condition
		row := prefix + ":" + strconv.Itoa(index)
		from := len(p.defs)
		change := func(label string, update func(*viewdoc.LogicCondition)) {
			e.ruleEdit(file, rule.ID, label, "", func(r *editedRule) error {
				if index >= len(r.Conditions) {
					return fmt.Errorf("condition %d has gone", index+1)
				}
				update(&r.Conditions[index])
				return nil
			})
		}
		left := p.choose(row+":left", "Condition "+strconv.Itoa(index+1), condition.Left, withValue(values, condition.Left), func(value string) {
			change("Change condition", func(c *viewdoc.LogicCondition) { c.Left = value })
		})
		left.FilterMenu = true // typing filters it
		p.choose(row+":type", "Test", condition.Type, withValue(conditionTypes, condition.Type), func(value string) {
			change("Change condition", func(c *viewdoc.LogicCondition) {
				c.Type = value
				if value == "truthy" {
					c.Right = ""
				}
			})
		})
		if condition.Type != "truthy" {
			p.input(row+":right", "Compared with", condition.Right, "Done", func(text string) string {
				if strings.TrimSpace(text) == "" {
					return "Give the value to compare with"
				}
				return ""
			}, func(text string) {
				if strings.TrimSpace(text) == "" {
					e.dataObjects.setDraft(row+":right", text, "Give the value to compare with")
					e.inspectorDirty = true
					return
				}
				e.ruleEdit(file, rule.ID, "Change condition", row+":right", func(r *editedRule) error {
					if index >= len(r.Conditions) {
						return fmt.Errorf("condition %d has gone", index+1)
					}
					r.Conditions[index].Right = text
					return nil
				})
			})
			if strings.TrimSpace(condition.Right) == "" {
				p.text(row+":right-hint", "Until it has a value to compare with, the rule skips this write.", 10, 17, 400)
			}
			p.valueOf(row+":right-of", "Compare with the value of", values, func(token string) {
				change("Change condition", func(c *viewdoc.LogicCondition) { c.Right = token })
			})
		}
		p.button(row+":remove", "Remove condition "+strconv.Itoa(index+1), func() {
			e.ruleEdit(file, rule.ID, "Remove condition", "", func(r *editedRule) error {
				if index < len(r.Conditions) {
					r.Conditions = slices.Delete(r.Conditions, index, index+1)
				}
				return nil
			})
		})
		p.nameControls(from, "Condition "+strconv.Itoa(index+1), "")
	}
	p.button(prefix+":add", "Add condition", func() {
		e.ruleEdit(file, rule.ID, "Add condition", "", func(r *editedRule) error {
			left := "${event.action}"
			if field := firstPlainField(p.object); field != nil {
				left = "${event." + field.ID + "}"
			}
			r.Conditions = append(r.Conditions, viewdoc.LogicCondition{Type: "truthy", Left: left})
			return nil
		})
		// The keyboard goes on to what the new condition tests.
		e.inspectorFocus = prefix + ":" + strconv.Itoa(len(conditions)) + ":type"
	})
}

// valueOf is a menu that puts what a rule can read into the field beside it: a
// person picks Stage rather than typing ${event.stage}. The record's fields come
// first, the values as they were before the change open from one entry of their own,
// and typing filters the menu (editor_rules_values.go).
func (p *rulesPage) valueOf(id, label string, values []fluidui.SelectOption, use func(token string)) {
	p.choose(id, label, "", ruleValueMenu(values), use).FilterMenu = true
}

// firstPlainField is the object's first field that is not its key, or its key.
func firstPlainField(object *dataobject.Object) *dataobject.Field {
	for i := range object.Fields {
		if !object.Fields[i].Key {
			return &object.Fields[i]
		}
	}
	if len(object.Fields) > 0 {
		return &object.Fields[0]
	}
	return nil
}

// --- actions ---

func (p *rulesPage) actions(rule dataobject.Rule, actions []viewdoc.LogicAction) {
	e := p.e
	file := p.object.File
	prefix := rulePrefix(file, rule.ID) + ":action"
	p.text(prefix+"s-title", "Then", 11, 17, 600)
	values := ruleValues(p.object, rule.On)
	for index, action := range actions {
		index, action := index, action
		row := prefix + ":" + strconv.Itoa(index)
		label := "Action " + strconv.Itoa(index+1)
		from := len(p.defs)
		update := func(what string, draft string, change func(*viewdoc.LogicAction)) {
			e.ruleEdit(file, rule.ID, what, draft, func(r *editedRule) error {
				if index >= len(r.Actions) {
					return fmt.Errorf("action %d has gone", index+1)
				}
				change(&r.Actions[index])
				return nil
			})
		}
		param := func(key string) string { return rawText(action.Params[key]) }
		setParam := func(key, text string) func(*viewdoc.LogicAction) {
			return func(a *viewdoc.LogicAction) {
				if a.Params == nil {
					a.Params = map[string]json.RawMessage{}
				}
				a.Params[key] = textJSON(text)
			}
		}
		text := func(key, name, placeholder string) {
			p.input(row+":"+key, name, param(key), placeholder, nil, func(value string) {
				update("Change "+strings.ToLower(name), row+":"+key, setParam(key, value))
			})
		}
		p.choose(row+":type", label, action.Type, withValue(actionWords, action.Type), func(kind string) {
			update("Change action", "", func(a *viewdoc.LogicAction) {
				*a = defaultAction(p.object, p.objects, kind)
			})
		})
		switch action.Type {
		case datalogic.ActionSet:
			var fields []fluidui.SelectOption
			for _, field := range p.object.Fields {
				if !field.Key {
					fields = append(fields, fluidui.SelectOption{Value: field.ID, Label: field.Name})
				}
			}
			p.choose(row+":field", "Field", param("field"), withValue(fields, param("field")), func(id string) {
				update("Change action", "", setParam("field", id))
			})
			worked := viewdoc.StringParam(action.Params, "expr") != ""
			p.toggle(row+":worked", "Work it out from the record", worked, func(on bool) {
				update("Change action", "", func(a *viewdoc.LogicAction) {
					field := viewdoc.StringParam(a.Params, "field")
					delete(a.Params, "value")
					delete(a.Params, "expr")
					if on {
						a.Params["expr"] = textJSON(field)
					} else {
						a.Params["value"] = textJSON("")
					}
				})
			})
			if worked {
				p.input(row+":expr", "Worked out as", param("expr"), "qty * price", func(text string) string {
					return p.trialProblem(rule.ID, func(r *editedRule) error {
						if index < len(r.Actions) {
							setParam("expr", text)(&r.Actions[index])
						}
						return nil
					})
				}, func(value string) {
					update("Change action", row+":expr", setParam("expr", value))
				})
			} else {
				p.input(row+":value", "To", param("value"), "Done", nil, func(value string) {
					update("Change action", row+":value", setParam("value", value))
				})
				p.valueOf(row+":value-of", "Set it to the value of", values, func(token string) {
					update("Change action", "", setParam("value", token))
				})
			}
		case datalogic.ActionRefuse:
			text("message", "Message", "A finished task cannot be changed")
			fields := []fluidui.SelectOption{{Value: wholeRecord, Label: "The whole record"}}
			for _, field := range p.object.Fields {
				fields = append(fields, fluidui.SelectOption{Value: field.ID, Label: field.Name})
			}
			about := viewdoc.FirstNonEmpty(param("field"), wholeRecord)
			p.choose(row+":field", "About", about, withValue(fields, about), func(id string) {
				update("Change action", "", func(a *viewdoc.LogicAction) {
					if id == wholeRecord {
						delete(a.Params, "field")
						return
					}
					setParam("field", id)(a)
				})
			})
		case datalogic.ActionNotify:
			text("title", "Title", "Task finished")
			text("body", "Body", "${event.title} is done")
			p.valueOf(row+":body-of", "Add the value of", values, func(token string) {
				update("Change action", "", setParam("body", strings.TrimSpace(param("body")+" "+token)))
			})
		case datalogic.ActionLog:
			text("message", "Message", "Task ${event.id} finished")
			p.valueOf(row+":message-of", "Add the value of", values, func(token string) {
				update("Change action", "", setParam("message", strings.TrimSpace(param("message")+" "+token)))
			})
		case datalogic.ActionCreate:
			p.createAction(row, action, update)
		}
		p.toggle(row+":on", "Runs", !action.Disabled, func(on bool) {
			update(map[bool]string{true: "Turn on action", false: "Turn off action"}[on], "", func(a *viewdoc.LogicAction) { a.Disabled = !on })
		})
		if index > 0 {
			p.button(row+":up", "Move "+strings.ToLower(label)+" up", func() {
				e.ruleEdit(file, rule.ID, "Move action", "", func(r *editedRule) error {
					r.Actions[index-1], r.Actions[index] = r.Actions[index], r.Actions[index-1]
					return nil
				})
			})
		}
		if len(actions) > 1 {
			p.button(row+":remove", "Remove "+strings.ToLower(label), func() {
				e.ruleEdit(file, rule.ID, "Remove action", "", func(r *editedRule) error {
					if index < len(r.Actions) {
						r.Actions = slices.Delete(r.Actions, index, index+1)
					}
					return nil
				})
			})
		}
		p.nameControls(from, label, "")
	}
	p.choose(prefix+":add", "Add an action", "", actionWords, func(kind string) {
		e.ruleEdit(file, rule.ID, "Add action", "", func(r *editedRule) error {
			r.Actions = append(r.Actions, defaultAction(p.object, p.objects, kind))
			return nil
		})
		e.inspectorFocus = prefix + ":" + strconv.Itoa(len(actions)) + ":type"
	})
}

// createAction edits a create's object and the values its new record takes, one field
// each; a field left empty is not set.
func (p *rulesPage) createAction(row string, action viewdoc.LogicAction, update func(string, string, func(*viewdoc.LogicAction))) {
	target := viewdoc.StringParam(action.Params, "object")
	options := make([]fluidui.SelectOption, len(p.objects))
	var made *dataobject.Object
	for i, object := range p.objects {
		options[i] = fluidui.SelectOption{Value: object.File, Label: object.Name}
		if object.File == target {
			made = object
		}
	}
	p.choose(row+":object", "Of", target, withValue(options, target), func(file string) {
		update("Change action", "", func(a *viewdoc.LogicAction) {
			a.Params = map[string]json.RawMessage{"object": textJSON(file)}
		})
	})
	if made == nil {
		return
	}
	var values map[string]json.RawMessage
	_ = json.Unmarshal(action.Params["values"], &values)
	for _, field := range made.Fields {
		if field.Key {
			continue
		}
		id := field.ID
		p.input(row+":values:"+id, field.Name, rawText(values[id]), "${event.title}", nil, func(text string) {
			update("Change action", row+":values:"+id, func(a *viewdoc.LogicAction) {
				var current map[string]json.RawMessage
				_ = json.Unmarshal(a.Params["values"], &current)
				if current == nil {
					current = map[string]json.RawMessage{}
				}
				if strings.TrimSpace(text) == "" {
					delete(current, id)
				} else {
					current[id] = textJSON(text)
				}
				if len(current) == 0 {
					delete(a.Params, "values")
					return
				}
				encoded, _ := json.Marshal(current)
				a.Params["values"] = encoded
			})
		})
	}
}

// wholeRecord is the refusal menu's choice for a refusal of the record, not of one
// field, as a menu's choices cannot be empty.
const wholeRecord = "-"

func textJSON(text string) json.RawMessage {
	encoded, _ := json.Marshal(text)
	return encoded
}

// defaultAction is a new action of a kind, with what it needs to run, so that adding
// one writes a rule the app accepts.
func defaultAction(object *dataobject.Object, objects []*dataobject.Object, kind string) viewdoc.LogicAction {
	params := map[string]json.RawMessage{}
	switch kind {
	case datalogic.ActionSet:
		if field := firstPlainField(object); field != nil && !field.Key {
			params["field"] = textJSON(field.ID)
		}
		params["value"] = textJSON("")
	case datalogic.ActionRefuse:
		params["message"] = textJSON("This " + strings.ToLower(object.Name) + " cannot be saved")
	case datalogic.ActionNotify:
		params["title"] = textJSON(object.Name + " saved")
	case datalogic.ActionLog:
		params["message"] = textJSON(object.Name + " ${event.action}")
	case datalogic.ActionCreate:
		target := object.File
		for _, other := range objects {
			if other.File != object.File {
				target = other.File
				break
			}
		}
		params["object"] = textJSON(target)
	}
	return viewdoc.LogicAction{Type: kind, Params: params}
}

// --- a new rule ---

func (p *rulesPage) newRule() {
	e := p.e
	file := p.object.File
	options := []fluidui.SelectOption{{Value: "create", Label: "created"}, {Value: "update", Label: "changed"}, {Value: "delete", Label: "deleted"}}
	p.text("rules:new-title", "New rule", 12, 20, 600)
	p.choose("rules:new:on", "When "+article(p.object.Name)+" "+p.object.Name+" is", "", options, func(write string) {
		e.dataNewRule(file, write)
	})
}

// dataNewRule adds a rule that follows write and shows a notification, which a person
// then makes into what they want; it opens, and the sentence above it reads at once.
func (e *Editor) dataNewRule(file, write string) {
	var id string
	e.dataRulesUpdate(file, "", "Add rule", "", func(object *dataobject.Object) error {
		name := object.Name + " " + writeWords[write]
		action := viewdoc.LogicAction{Type: datalogic.ActionNotify, Params: map[string]json.RawMessage{"title": textJSON(name)}}
		if write == "delete" {
			action.Params["title"] = textJSON(object.Name + " deleted")
		}
		raw, err := json.Marshal(action)
		if err != nil {
			return err
		}
		id = viewgen.RuleID(object, name)
		return viewgen.ApplyRule(object, dataobject.Rule{ID: id, Name: name, On: []string{write}, Actions: []json.RawMessage{raw}})
	})
	if id != "" {
		if e.rulesTab.open == nil {
			e.rulesTab.open = map[string]bool{}
		}
		e.rulesTab.open[file+":"+id] = true
		e.inspectorFocus = rulePrefix(file, id) + ":name"
	}
}

// --- writing ---

// editedRule is a rule as the tab changes it: its parts read, so that a change is
// to a condition or an action rather than to JSON.
type editedRule struct {
	Name       string
	On         []string
	Conditions []viewdoc.LogicCondition
	Actions    []viewdoc.LogicAction
}

// changeRule applies change to the rule with id on object, through viewgen.ApplyRule.
func changeRule(object *dataobject.Object, id string, change func(*editedRule) error) error {
	at := slices.IndexFunc(object.Rules, func(r dataobject.Rule) bool { return r.ID == id })
	if at < 0 {
		return fmt.Errorf("%s has no rule %s", object.Name, id)
	}
	rule := object.Rules[at]
	conditions, actions := ruleParts(rule)
	if len(conditions) != len(rule.Conditions) || len(actions) != len(rule.Actions) {
		return fmt.Errorf("rule %s has a condition or an action that does not read; mend it in %s%s first", ruleName(rule), object.File, dataobject.Extension)
	}
	for i := range actions {
		if actions[i].Params == nil {
			actions[i].Params = map[string]json.RawMessage{}
		}
	}
	edited := &editedRule{Name: rule.Name, On: slices.Clone(rule.On), Conditions: conditions, Actions: actions}
	if err := change(edited); err != nil {
		return err
	}
	if len(edited.Actions) == 0 {
		return errors.New("a rule does something: keep at least one action, or remove the rule")
	}
	written := dataobject.Rule{ID: rule.ID, Name: edited.Name, On: edited.On}
	for _, condition := range edited.Conditions {
		raw, err := json.Marshal(condition)
		if err != nil {
			return err
		}
		written.Conditions = append(written.Conditions, raw)
	}
	for _, action := range edited.Actions {
		raw, err := json.Marshal(action)
		if err != nil {
			return err
		}
		written.Actions = append(written.Actions, raw)
	}
	return viewgen.ApplyRule(object, written)
}

// ruleEdit changes one rule as one step of history.
func (e *Editor) ruleEdit(file, id, label, draft string, change func(*editedRule) error) {
	e.dataRulesUpdate(file, id, label, draft, func(object *dataobject.Object) error {
		return changeRule(object, id, change)
	})
}

// trialProblem is what would be wrong with a rule after change, by the code the app
// runs, or nothing; nothing is written.
func (p *rulesPage) trialProblem(id string, change func(*editedRule) error) string {
	err := rulesTrial(p.objects, p.object.File, func(object *dataobject.Object) error {
		return changeRule(object, id, change)
	})
	if err == nil {
		return ""
	}
	return ruleMessage(strings.Split(err.Error(), "\n")[0])
}

// rulesTrial makes a change to a copy of one of the project's objects and checks it
// as wails3 edit check and the app do: the file's own checks, the object's logic, and
// the rules of every object together. Only what the change breaks counts: a rule
// already wrong in the file, by hand, does not stop another being changed.
func rulesTrial(objects []*dataobject.Object, file string, change func(*dataobject.Object) error) error {
	var trial []*dataobject.Object
	var changed, original *dataobject.Object
	for _, object := range objects {
		copied := *object
		copied.Rules = slices.Clone(object.Rules)
		if object.File == file {
			changed, original = &copied, object
		}
		trial = append(trial, &copied)
	}
	if changed == nil {
		return fmt.Errorf("there is no data file %s%s", file, dataobject.Extension)
	}
	if err := change(changed); err != nil {
		return err
	}
	if err := changed.Validate(); err != nil {
		return err
	}
	before := map[string]bool{}
	for _, line := range ruleProblems(original, objects) {
		before[line] = true
	}
	var added []string
	for _, line := range ruleProblems(changed, trial) {
		if !before[line] {
			added = append(added, line)
		}
	}
	if len(added) > 0 {
		return errors.New(strings.Join(added, "\n"))
	}
	return nil
}

// ruleProblems is what Compile and CheckRules say about an object's logic, a line each.
func ruleProblems(object *dataobject.Object, objects []*dataobject.Object) []string {
	var lines []string
	if _, err := datalogic.Compile(object); err != nil {
		lines = append(lines, strings.Split(err.Error(), "\n")...)
	}
	if err := datalogic.CheckRules(objects); err != nil {
		for _, line := range strings.Split(err.Error(), "\n") {
			if strings.HasPrefix(line, object.File+dataobject.Extension+":") {
				lines = append(lines, line)
			}
		}
	}
	return lines
}

// dataRulesUpdate checks a change to an object's rules as the app would, and only
// then writes it as the Data tab writes its changes: through viewgen, synced, and one
// step of history. A change that would not run says why, under the rule it was to and
// on the field it was typed in, and writes nothing. id is the rule, or empty for a new
// one.
func (e *Editor) dataRulesUpdate(file, id, label, draft string, change func(*dataobject.Object) error) {
	objects, err := viewgen.Objects(e.dataFolder())
	if err == nil {
		err = rulesTrial(objects, file, change)
	}
	e.rulesTab.object = file
	e.inspectorDirty = true
	key := file + ":" + id
	if err != nil {
		message := ruleMessage(strings.Split(err.Error(), "\n")[0])
		e.Status = "Not written: " + message
		if e.rulesTab.refused == nil {
			e.rulesTab.refused = map[string]string{}
		}
		e.rulesTab.refused[key] = message
		if draft != "" {
			text := e.dataObjects.drafts[draft]
			if w, ok := e.UI.Lookup(draft); ok {
				text = w.Text
			}
			e.dataObjects.setDraft(draft, text, message)
		}
		return
	}
	delete(e.rulesTab.refused, key)
	e.dataUpdate(file, label, draft, change)
}
