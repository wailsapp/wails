package constructor

import (
	"encoding/json"
	"strconv"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// advice says, under a rule, what would stop it doing what it means though it is
// written well: a record it creates without a field the record's object requires,
// which would undo every write the rule follows. Where the record the rule follows has
// a value that would do, a button gives the field that value, as one step of history.
func (p *rulesPage) advice(prefix string, rule dataobject.Rule) {
	e := p.e
	file := p.object.File
	for _, advice := range datalogic.AdviseRules(p.objects) {
		if advice.Object != file || advice.Rule != rule.ID {
			continue
		}
		id := prefix + ":advice:" + strconv.Itoa(advice.Action) + ":" + advice.Field
		p.text(id, advice.Message, 10, wrappedHeight(advice.Message, p.width, 10), 400)
		if advice.Value == "" {
			continue
		}
		title := advice.Field
		for _, object := range p.objects {
			if object.File == advice.Creates {
				if field, known := object.Field(advice.Field); known {
					title = field.Title()
				}
			}
		}
		p.button(id+":give", "Give "+title+" "+advice.Value, func() {
			e.ruleEdit(file, rule.ID, "Give "+title+" a value", "", func(r *editedRule) error {
				return giveCreatedValue(r, advice)
			})
		})
	}
}

// giveCreatedValue sets the value advice gives the field of the record its rule's
// create makes, beside the values the create already gives.
func giveCreatedValue(r *editedRule, advice datalogic.Advice) error {
	if advice.Action < 0 || advice.Action >= len(r.Actions) {
		return nil
	}
	action := &r.Actions[advice.Action]
	values := map[string]json.RawMessage{}
	if raw := action.Params["values"]; len(raw) > 0 {
		if err := json.Unmarshal(raw, &values); err != nil {
			return err
		}
	}
	value, err := json.Marshal(advice.Value)
	if err != nil {
		return err
	}
	values[advice.Field] = value
	raw, err := json.Marshal(values)
	if err != nil {
		return err
	}
	action.Params["values"] = raw
	return nil
}
