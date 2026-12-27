package constructor

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// What a field's value may be, beyond its type, as the Data tab sets it: the choices a
// string or text field allows, a string's most characters, a number's bounds, and
// whether another record may share the value. The data file keeps these as choices,
// maxLength, min, max, exclusiveMin, exclusiveMax and unique, the app checks every
// write against them, and the tab writes them through viewgen.ApplyFieldSettings, as
// wails3 edit data set-field and wails_data_set_field do. An empty box takes the
// setting away. A default and onUpdate are the fill section's (editor_rules_fill.go).

func init() {
	registerDataFieldSection(dataFieldSection{
		Name: "checks",
		Offered: func(object *dataobject.Object, field dataobject.Field) bool {
			return !field.Key && (field.IsText() || field.IsNumber() || field.Type == "time")
		},
		Widgets: (*Editor).dataChecksWidgets,
	})
}

// dataBound is one of a number field's four bounds: its setting's key in the data
// file, the box's label, and where its value is in a field and in the settings.
type dataBound struct {
	key, label string
	of         func(dataobject.Field) *float64
	set        func(*viewgen.FieldSettings, *float64)
}

var dataBounds = []dataBound{
	{"min", "At least", func(f dataobject.Field) *float64 { return f.Min }, func(s *viewgen.FieldSettings, v *float64) { s.Min = v }},
	{"max", "At most", func(f dataobject.Field) *float64 { return f.Max }, func(s *viewgen.FieldSettings, v *float64) { s.Max = v }},
	{"exclusiveMin", "More than", func(f dataobject.Field) *float64 { return f.ExclusiveMin }, func(s *viewgen.FieldSettings, v *float64) { s.ExclusiveMin = v }},
	{"exclusiveMax", "Less than", func(f dataobject.Field) *float64 { return f.ExclusiveMax }, func(s *viewgen.FieldSettings, v *float64) { s.ExclusiveMax = v }},
}

// dataChoicesText is choices as the box shows them, and dataChoicesOf reads them back:
// a comma between each, so a choice can't hold one.
func dataChoicesText(choices []string) string { return strings.Join(choices, ", ") }

func dataChoicesOf(text string) []string {
	var choices []string
	for _, part := range strings.Split(text, ",") {
		if part = strings.TrimSpace(part); part != "" {
			choices = append(choices, part)
		}
	}
	return choices
}

// dataChoicesProblem is what is wrong with choices as typed: one given twice.
func dataChoicesProblem(text string) string {
	seen := map[string]bool{}
	for _, choice := range dataChoicesOf(text) {
		folded := strings.ToLower(choice)
		if seen[folded] {
			return fmt.Sprintf("%s is there twice", choice)
		}
		seen[folded] = true
	}
	return ""
}

func dataNumberText(value *float64) string {
	if value == nil {
		return ""
	}
	return strconv.FormatFloat(*value, 'f', -1, 64)
}

// dataNumberProblem is what is wrong with a bound as typed: it isn't a number, or a
// whole number for an int field.
func dataNumberProblem(field dataobject.Field, text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return fmt.Sprintf("%q is not a number", text)
	}
	if field.Type == "int" && value != float64(int64(value)) {
		return field.Name + " holds whole numbers, so its bounds are whole numbers too"
	}
	return ""
}

func (e *Editor) dataChecksWidgets(place dataSectionPlace, y *float64) []*fluidui.Widget {
	found, ok := place.Object.Field(place.Field)
	if !ok {
		return nil
	}
	field := *found
	p := &dataPage{e: e, parent: place.Parent, width: place.Width, y: *y}
	file, id, name := place.Object.File, field.ID, field.Name
	write := func(label, draft string, settings viewgen.FieldSettings) {
		e.dataUpdate(file, label, draft, func(object *dataobject.Object) error {
			return viewgen.ApplyFieldSettings(object, id, settings)
		})
	}
	if field.IsText() {
		box := place.Prefix + ":choices"
		p.input(box, "Only these values", dataChoicesText(field.Choices), "Open, Doing, Done", dataChoicesProblem, func(text string) {
			if problem := dataChoicesProblem(text); problem != "" {
				e.dataObjects.setDraft(box, text, problem)
				e.inspectorDirty = true
				return
			}
			if choices := dataChoicesOf(text); len(choices) > 0 {
				write("Give "+name+" its choices", box, viewgen.FieldSettings{Choices: &choices})
				return
			}
			write("Let "+name+" hold any value", box, viewgen.FieldSettings{Clear: []string{"choices"}})
		})
		box = place.Prefix + ":maxLength"
		lengthText := ""
		if field.MaxLength != nil {
			lengthText = strconv.Itoa(*field.MaxLength)
		}
		lengthProblem := func(text string) string {
			text = strings.TrimSpace(text)
			if text == "" {
				return ""
			}
			if n, err := strconv.Atoi(text); err != nil || n < 1 {
				return "The most characters is a whole number, 1 or more"
			}
			return ""
		}
		p.input(box, "At most this many characters", lengthText, "No limit", lengthProblem, func(text string) {
			if problem := lengthProblem(text); problem != "" {
				e.dataObjects.setDraft(box, text, problem)
				e.inspectorDirty = true
				return
			}
			if text = strings.TrimSpace(text); text == "" {
				write("Let "+name+" be any length", box, viewgen.FieldSettings{Clear: []string{"maxLength"}})
				return
			}
			n, _ := strconv.Atoi(text)
			write("Keep "+name+" to "+text+" characters", box, viewgen.FieldSettings{MaxLength: &n})
		})
	}
	if field.IsNumber() {
		for _, bound := range dataBounds {
			box := place.Prefix + ":" + bound.key
			p.input(box, bound.label, dataNumberText(bound.of(field)), "No bound", func(text string) string {
				return dataNumberProblem(field, text)
			}, func(text string) {
				if problem := dataNumberProblem(field, text); problem != "" {
					e.dataObjects.setDraft(box, text, problem)
					e.inspectorDirty = true
					return
				}
				if text = strings.TrimSpace(text); text == "" {
					write("Take "+strings.ToLower(bound.label)+" off "+name, box, viewgen.FieldSettings{Clear: []string{bound.key}})
					return
				}
				value, _ := strconv.ParseFloat(text, 64)
				var settings viewgen.FieldSettings
				bound.set(&settings, &value)
				write("Make "+name+" "+strings.ToLower(bound.label)+" "+text, box, settings)
			})
		}
	}
	{
		p.toggle(place.Prefix+":unique", "No two records share it", field.Unique, func(on bool) {
			label := "Make " + name + " unique"
			if !on {
				label = "Let records share " + name
			}
			write(label, "", viewgen.FieldSettings{Unique: &on})
		})
	}
	*y = p.y
	return p.defs
}
