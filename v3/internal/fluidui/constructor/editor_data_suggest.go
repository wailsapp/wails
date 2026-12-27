package constructor

import (
	"math"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Typing only a new object's name in the Data tab offers the fields an object of that
// name usually has, from viewgen.SuggestFields, which wails_data_suggest gives agents:
// "member" offers a name, an email and when they joined, and "bookings" beside members
// and classes offers one of each with a status. The suggestion shows in full under the
// line, wrapping as it needs, so it is never cut to its first words, and one press
// makes the object with those fields and their settings, as one step of history.

// dataSuggestionName is the name a New object line names, when it names nothing else:
// "member" or "member:", not "member: name".
func dataSuggestionName(text string) string {
	name, fields, _ := strings.Cut(text, ":")
	if strings.TrimSpace(fields) != "" {
		return ""
	}
	return strings.TrimSpace(name)
}

// dataSuggestionLines is how many lines words take at width, at the tab's small text.
func dataSuggestionLines(words string, width float64) float64 {
	perLine := math.Max(1, math.Floor(width/5.6))
	return math.Max(1, math.Ceil(float64(len([]rune(words)))/perLine))
}

// dataSuggestionTyped notices a New object line whose suggestion changes as it is
// typed, so that the tab is built again with the suggestion under it.
func (e *Editor) dataSuggestionTyped(objects []*dataobject.Object) func(string) string {
	return func(text string) string {
		before := e.dataObjects.draft("data:new", "")
		was := viewgen.SuggestedLine(viewgen.SuggestFields(dataSuggestionName(before), objects))
		now := viewgen.SuggestedLine(viewgen.SuggestFields(dataSuggestionName(text), objects))
		if was != now {
			e.inspectorFocus = e.UI.Focused()
			e.inspectorDirty = true
		}
		return ""
	}
}

// suggestion shows what the New object line's name suggests, with a button that makes
// the object from it. While it shows, the line leaving the keyboard makes nothing, so
// Tab goes on to the button rather than making the object with no fields; Return still
// makes it as typed.
func (p *dataPage) suggestion(line *fluidui.Widget, objects []*dataobject.Object) {
	e := p.e
	name := dataSuggestionName(e.dataObjects.draft("data:new", ""))
	fields := viewgen.SuggestFields(name, objects)
	if len(fields) == 0 {
		return
	}
	if handle := line.OnEvent; handle != nil {
		line.OnEvent = func(ev fluidui.Event) {
			if ev.Type == fluidui.Blur {
				return
			}
			handle(ev)
		}
	}
	file := dataObjectFile(name)
	words := "Suggested fields: " + viewgen.SuggestedWords(fields)
	height := 15 * dataSuggestionLines(words, p.width)
	p.text("data:new:suggested", words, 10, height, 400)
	use := p.button("data:new:suggested:use", "Make "+dataobject.GoName(file)+" with these fields", func() {
		e.dataNewSuggested(name, fields)
	})
	use.Accessibility = &fluidui.AccessibilityOptions{Label: ptr("Make " + dataobject.GoName(file) + " with the suggested fields")}
}

// dataNewSuggested makes an object named name with the suggested fields, and gives
// them their settings, as one step.
func (e *Editor) dataNewSuggested(name string, fields []viewgen.SuggestedField) {
	file := dataObjectFile(name)
	label := "Add " + dataobject.GoName(file)
	done, err := e.recordData(label, false, func(dir string) (viewgen.Change, error) {
		made, err := viewgen.NewObject(dir, file, viewgen.SuggestedSpecs(fields))
		if err != nil {
			return made, err
		}
		if !suggestionHasSettings(fields) {
			return made, nil
		}
		return viewgen.UpdateObject(dir, file, func(object *dataobject.Object) error {
			if err := viewgen.ApplySuggested(object, fields); err != nil {
				return err
			}
			return applySuggestedReferences(object, fields)
		})
	})
	if err != nil {
		e.Status = err.Error()
		e.inspectorDirty = true
		return
	}
	e.dataObjects.forget("data:new")
	e.dataObjects.open = map[string]bool{file: true}
	e.dataFinish(file, label+" with "+viewgen.SuggestedWords(fields), "", done, nil)
}

func suggestionHasSettings(fields []viewgen.SuggestedField) bool {
	for _, field := range fields {
		if !field.Settings.Empty() || field.Link != "" {
			return true
		}
	}
	return false
}

// applySuggestedReferences makes each suggested field that holds another object's
// record a reference to it, as an agent does with wails_data_suggest's holds and
// wails_data_set_field's references: a booking's member holds a member.
func applySuggestedReferences(object *dataobject.Object, fields []viewgen.SuggestedField) error {
	for _, field := range fields {
		if field.Link == "" {
			continue
		}
		held := field.Link
		if err := viewgen.ApplyFieldSettings(object, field.Spec.Name, viewgen.FieldSettings{References: &held}); err != nil {
			return err
		}
	}
	return nil
}
