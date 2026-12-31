package viewgen

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// fieldControl is what edits a field in a form, or nil for a field a form cannot bind:
// a text field, a text area, a tick box, a number, an amount, a time of day, a date
// picker, a list to choose from for a field with choices, and a list of the records a
// reference can point at.
func fieldControl(source string, field dataobject.Field) *scaffoldNode {
	spelled := dataobject.ViewName(field.Name)
	id, name := "field-"+field.ID, source+".current."+spelled
	label := field.Label
	if label == "" {
		label = field.Name
	}
	value := map[string]bind{"value": twoWay(name)}
	if field.References != "" {
		// A reference is chosen from the records it can point at, which the data-source
		// lists as key|display, so two with one name stay apart.
		return &scaffoldNode{ID: id, Type: "select", Props: map[string]any{"label": label, "placeholder": "Choose " + strings.ToLower(label)},
			Bindings: map[string]bind{"items": oneWay(source + ".options." + spelled), "value": twoWay(name)}}
	}
	if len(field.Choices) > 0 && (field.Type == "string" || field.Type == "text") {
		// The list reads the data file's choices, so a choice added there is offered.
		return &scaffoldNode{ID: id, Type: "select", Props: map[string]any{"label": label, "placeholder": "Choose " + strings.ToLower(label)},
			Bindings: map[string]bind{"items": oneWay(source + ".choices." + spelled), "value": twoWay(name)}}
	}
	switch field.Type {
	case "string", "text":
		props := map[string]any{"label": label}
		kind := "textarea"
		if field.Type == "string" {
			kind = "input"
		}
		if field.Required {
			props["required"] = true
		}
		if field.MaxLength != nil {
			props["maxlength"] = float64(*field.MaxLength)
		}
		return &scaffoldNode{ID: id, Type: kind, Props: props, Bindings: value}
	case "bool":
		return &scaffoldNode{ID: id, Type: "checkbox", Props: map[string]any{"label": label}, Bindings: map[string]bind{"checked": twoWay(name)}}
	case "int", "float64":
		// A number between two bounds is a slider along them; any other is typed, as
		// an amount or a count is, which a slider from 0 to 100 would not reach.
		if field.Min != nil && field.Max != nil {
			props := map[string]any{"label": label, "min": *field.Min, "max": *field.Max}
			if field.Type == "int" {
				props["step"] = 1.
			}
			return &scaffoldNode{ID: id, Type: "slider", Props: props, Bindings: value}
		}
		props := map[string]any{"label": label, "inputType": "number"}
		if field.Type == "int" {
			props["step"] = "1"
		}
		for key, bound := range map[string]*float64{"min": field.Min, "max": field.Max} {
			if bound != nil {
				props[key] = strconv.FormatFloat(*bound, 'f', -1, 64)
			}
		}
		if field.Required {
			props["required"] = true
		}
		return &scaffoldNode{ID: id, Type: "input", Props: props, Bindings: value}
	case dataobject.TypeMoney:
		// An amount is typed, as 4.50 or £4.50, and shown with its currency's decimals.
		return &scaffoldNode{ID: id, Type: "input", Props: map[string]any{"label": label, "placeholder": "0.00"}, Bindings: value}
	case dataobject.TypeTimeOfDay:
		return &scaffoldNode{ID: id, Type: "input", Props: map[string]any{"label": label, "placeholder": "09:30"}, Bindings: value}
	case "time":
		props := map[string]any{"label": label, "mode": "date"}
		if field.Required {
			props["required"] = true
		}
		return &scaffoldNode{ID: id, Type: "date", Props: props, Bindings: value}
	}
	return nil
}

// fillsItself lists, by ID, the fields of object that a form leaves out because they
// fill themselves: a time stamped when a record is made (default now) or changed
// (onUpdate), and a date or count that the object's rules set, such as the day a
// ticket closed or how often it reopened. A person who types them would only have
// the rules write over them.
func fillsItself(object *dataobject.Object) map[string]bool {
	fills := map[string]bool{}
	for _, field := range object.Fields {
		if field.Type == "time" && (field.Default == "now" || field.OnUpdate != "") {
			fills[field.ID] = true
		}
	}
	for _, rule := range object.Rules {
		for _, raw := range rule.Actions {
			var action struct {
				Type   string         `json:"type"`
				Params map[string]any `json:"params"`
			}
			if json.Unmarshal(raw, &action) != nil || action.Type != ruleSet {
				continue
			}
			name, _ := action.Params["field"].(string)
			for _, field := range object.Fields {
				if (field.ID == name || strings.EqualFold(field.Name, name)) && (field.Type == "time" || field.Type == "int") {
					fills[field.ID] = true
				}
			}
		}
	}
	return fills
}

// pickManyControl is what picks many records through a link in a form: a toggle-group
// of the records there are to pick, any number at once, which keeps one link record
// for each picked when the form saves.
func pickManyControl(source string, link dataobject.Link, picked *dataobject.Object) *scaffoldNode {
	label := link.Picked
	if picked != nil {
		label = pluralName(picked.Name)
	}
	id := "picks-" + strings.ReplaceAll(link.Name, ".", "-")
	return &scaffoldNode{ID: id, Type: "toggle-group", Props: map[string]any{"label": label, "multiple": true},
		Bindings: map[string]bind{"items": oneWay(source + ".picks." + link.Name + ".options"), "value": twoWay(source + ".picks." + link.Name)}}
}

// pluralName is a name for many of a thing, by the endings English mostly uses: a
// class's are Classes, a category's Categories, a box's Boxes and a course's Courses.
func pluralName(name string) string {
	lower := strings.ToLower(name)
	switch {
	case lower == "":
		return name
	case strings.HasSuffix(lower, "y") && len(lower) > 1 && !strings.ContainsRune("aeiou", rune(lower[len(lower)-2])):
		return name[:len(name)-1] + "ies"
	case strings.HasSuffix(lower, "s"), strings.HasSuffix(lower, "x"), strings.HasSuffix(lower, "z"), strings.HasSuffix(lower, "ch"), strings.HasSuffix(lower, "sh"):
		return name + "es"
	}
	return name + "s"
}

// FormControl is the JSON of the control that edits field in a form on the
// data-source source, as a scaffold's form has it, or nil for a field no control
// edits. Constructor's Form page adds it to a form.
func FormControl(source string, field dataobject.Field) json.RawMessage {
	control := fieldControl(source, field)
	if control == nil {
		return nil
	}
	data, _ := json.Marshal(control)
	return data
}

// PickManyControl is the JSON of the control that picks many records through link
// in a form on the data-source source, as a scaffold's form has it. picked is the
// object the link picks records of, which names the control, or nil.
func PickManyControl(source string, link dataobject.Link, picked *dataobject.Object) json.RawMessage {
	data, _ := json.Marshal(pickManyControl(source, link, picked))
	return data
}
