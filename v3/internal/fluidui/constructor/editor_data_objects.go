package constructor

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// The Data tab of a views project edits its data objects: the files in
// views/data that wails3 edit data makes, from which wails3 edit sync writes a Go
// struct and the database keeps its records. Every change goes through viewgen, as
// the command's does, so that a person in Constructor, an agent with wails3 mcp and
// someone at a terminal write the same files; each is one step of history.

// dataObjectsState is what the Data tab keeps between builds: which objects and
// fields are open, the object changed last, which opens first, and text typed into a
// field that has not been written, with what is wrong with it.
type dataObjectsState struct {
	folder   string          // the views folder all this is about
	open     map[string]bool // objects, by file
	fields   map[string]bool // fields, by file and ID
	last     string
	drafts   map[string]string // by widget ID
	problems map[string]string // by widget ID
}

func (s *dataObjectsState) draft(id, saved string) string {
	if text, typed := s.drafts[id]; typed {
		return text
	}
	return saved
}

func (s *dataObjectsState) setDraft(id, text, problem string) {
	if s.drafts == nil {
		s.drafts, s.problems = map[string]string{}, map[string]string{}
	}
	s.drafts[id], s.problems[id] = text, problem
}

func (s *dataObjectsState) forget(id string) {
	delete(s.drafts, id)
	delete(s.problems, id)
}

// dataPage builds the tab's widgets, from y down.
type dataPage struct {
	e      *Editor
	parent string
	width  float64
	y      float64
	defs   []*fluidui.Widget
	names  *viewgen.NameIndex // where the project names what the page shows, read once a build
	// objects are the project's data objects, which an object's presets read beside it.
	objects []*dataobject.Object
}

// nameUses lists where the project names a field or a computed value of object, from
// one reading of the views and data files for the whole page.
func (p *dataPage) nameUses(object *dataobject.Object, name string) ([]viewgen.Use, error) {
	if p.names == nil {
		p.names = viewgen.NewNameIndex(p.e.dataFolder())
	}
	return p.names.Uses(object, name)
}

func (p *dataPage) text(id, text string, size, height float64, weight int) *fluidui.Widget {
	w := &fluidui.Widget{ID: id, Parent: p.parent, Kind: fluidui.TextKind, Text: text, Size: size, Weight: weight, Flex: absolute(0, p.y, p.width, height)}
	p.defs = append(p.defs, w)
	p.y += height + 3
	return w
}

func (p *dataPage) button(id, text string, action func()) *fluidui.Widget {
	w := &fluidui.Widget{ID: id, Parent: p.parent, Kind: fluidui.ButtonKind, Text: text, Variant: fluidui.Outline, Flex: absolute(0, p.y, p.width, 28), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Click {
			action()
		}
	}}
	p.defs = append(p.defs, w)
	p.y += 32
	return w
}

// input is a labelled field whose text is written as a whole, on Return or when the
// field loses the keyboard. typed, when given, sees every change as it is typed, and
// says what is wrong with it, which shows under the field without writing anything.
func (p *dataPage) input(id, label, value, placeholder string, typed func(string) string, commit func(string)) *fluidui.Widget {
	e := p.e
	p.text(id+":label", label, 10, 17, 500)
	shown := e.dataObjects.draft(id, value)
	field := &fluidui.Widget{ID: id, Parent: p.parent, Kind: fluidui.InputKind, Text: shown, Placeholder: placeholder, Flex: absolute(0, p.y, p.width, 30)}
	field.Accessibility = &fluidui.AccessibilityOptions{Label: ptr(label)}
	p.defs = append(p.defs, field)
	p.y += 34
	problem := e.dataObjects.problems[id]
	problemText := p.text(id+":problem", problem, 10, 28, 400)
	problemText.Hidden = problem == ""
	if problem == "" {
		p.y -= 31
	}
	field.OnEvent = func(ev fluidui.Event) {
		current, ok := e.UI.Lookup(id)
		if !ok {
			return
		}
		switch ev.Type {
		case fluidui.Change:
			message := ""
			if typed != nil {
				message = typed(current.Text)
			}
			e.dataObjects.setDraft(id, current.Text, message)
			if w, ok := e.UI.Lookup(id + ":problem"); ok && w.Text != message {
				w.Text, w.Hidden = message, message == ""
				e.inspectorFocus = e.UI.Focused()
				e.inspectorDirty = true
			}
		case fluidui.Commit, fluidui.Blur:
			// Only what was typed since the field was built is written: a field that
			// loses the keyboard after its own Return has nothing more to say.
			if _, typedHere := e.dataObjects.drafts[id]; !typedHere {
				return
			}
			if current.Text == value {
				e.dataObjects.forget(id)
				e.inspectorDirty = true
				return
			}
			e.inspectorFocus = e.UI.Focused()
			commit(current.Text)
		}
	}
	return field
}

func (p *dataPage) toggle(id, label string, checked bool, change func(bool)) *fluidui.Widget {
	p.defs = append(p.defs, &fluidui.Widget{ID: id + ":label", Parent: p.parent, Kind: fluidui.TextKind, Text: label, Size: 11, Weight: 500, Flex: absolute(0, p.y, p.width, 20)})
	w := &fluidui.Widget{ID: id, Parent: p.parent, Kind: fluidui.SwitchKind, Checked: checked, Flex: absolute(p.width-38, p.y, 36, 20)}
	w.Accessibility = &fluidui.AccessibilityOptions{Label: ptr(label)}
	w.OnEvent = func(ev fluidui.Event) {
		if ev.Type == fluidui.Change {
			value, _ := ev.Value.(bool)
			change(value)
		}
	}
	p.defs = append(p.defs, w)
	p.y += 26
	return w
}

func (p *dataPage) choose(id, label, choice string, options []fluidui.SelectOption, change func(string)) *fluidui.Widget {
	p.text(id+":label", label, 10, 17, 500)
	w := &fluidui.Widget{ID: id, Parent: p.parent, Kind: fluidui.SelectKind, Choice: choice, Options: options, Flex: absolute(0, p.y, p.width, 30)}
	w.Accessibility = &fluidui.AccessibilityOptions{Label: ptr(label)}
	w.OnEvent = func(ev fluidui.Event) {
		if ev.Type == fluidui.Change {
			change(fmt.Sprint(ev.Value))
		}
	}
	p.defs = append(p.defs, w)
	p.y += 34
	return w
}

// dataTabLabel is the Inspector tab where a views project's data objects are edited.
// The Database tab is a constructor.json project's, for the schema that file carries.
const dataTabLabel = "Data"

func init() {
	registerInspectorPage(inspectorPage{
		Label:   dataTabLabel,
		Icon:    lucide.Database,
		Before:  "Project",
		Offered: func(e *Editor) bool { return viewdoc.IsViewFile(e.Path) && e.stage != stageComponent },
		Fields:  (*Editor).dataObjectFields,
	})
}

// dataObjectFields builds the Data tab: the project's data objects, the one changed
// last open, and a line to make another.
func (e *Editor) dataObjectFields(parent string, width float64, y *float64) ([]*fluidui.Widget, error) {
	page := &dataPage{e: e, parent: parent, width: width, y: *y}
	page.build()
	*y = page.y
	return page.defs, nil
}

func (p *dataPage) build() {
	e := p.e
	dir := e.dataFolder()
	if e.dataObjects.folder != dir {
		e.dataObjects = dataObjectsState{folder: dir} // another project's open objects and typing are not this one's
	}
	p.text("data:subtitle", "Data objects, saved in views/data. wails3 edit sync writes a Go struct for each, and the app keeps its records in a database.", 10, 42, 400)
	objects, err := viewgen.Objects(dir)
	p.objects = objects
	line := p.input("data:new", "New object", "", "contact: name, email, phone", e.dataSuggestionTyped(objects), func(text string) {
		e.dataNewObject(text)
	})
	p.suggestion(line, objects) // editor_data_suggest.go
	p.button("data:new:add", "Add object", func() {
		if w, ok := e.UI.Lookup("data:new"); ok {
			e.dataNewObject(w.Text)
		}
	})
	if err != nil {
		p.text("data:error", "Could not read the data files: "+err.Error(), 10, 56, 400)
		return
	}
	if len(objects) == 0 {
		p.text("data:empty", "No data objects yet. Name one above, with its fields after a colon, and Constructor writes views/data/<name>.data.json. A field is name, name:type, or name:type! when a form needs it.", 10, 70, 400)
		return
	}
	// The object changed last comes first and is open; the rest fold to their title.
	slices.SortStableFunc(objects, func(a, b *dataobject.Object) int {
		switch {
		case a.File == e.dataObjects.last:
			return -1
		case b.File == e.dataObjects.last:
			return 1
		}
		return 0
	})
	if e.dataObjects.open == nil {
		e.dataObjects.open = map[string]bool{objects[0].File: true}
	}
	for _, object := range objects {
		p.object(object)
	}
}

func dataSummary(object *dataobject.Object) string {
	parts := []string{object.File + dataobject.Extension, dataCount(len(object.Fields), "field")}
	if n := len(object.Computed); n > 0 {
		parts = append(parts, dataCount(n, "computed value"))
	}
	if n := len(object.Samples); n > 0 {
		parts = append(parts, dataCount(n, "sample"))
	}
	return strings.Join(parts, " · ")
}

// dataCount is a number of things, in words.
func dataCount(n int, thing string) string {
	if n == 1 {
		return "1 " + thing
	}
	return fmt.Sprintf("%d %ss", n, thing)
}

func (p *dataPage) object(object *dataobject.Object) {
	e := p.e
	file := object.File
	prefix := "data:object:" + file
	open := e.dataObjects.open[file]
	marker := "▸ "
	if open {
		marker = "▾ "
	}
	title := p.button(prefix, marker+object.Name, func() {
		e.dataObjects.open[file] = !open
		e.inspectorDirty = true
	})
	title.Variant = fluidui.Ghost
	title.Accessibility = &fluidui.AccessibilityOptions{Label: ptr(object.Name)}
	p.text(prefix+":summary", dataSummary(object), 10, 18, 400)
	if !open {
		p.y += 6
		return
	}
	controls := len(p.defs)
	defer func() { nameFor(p.defs[controls:], object.Name) }()
	p.text(prefix+":fields-title", "Fields", 12, 20, 600)
	for _, field := range object.Fields {
		p.field(object, field)
	}
	p.input(prefix+":add-field", "Add fields", "", "name, or name:type!  Several with commas", nil, func(text string) {
		e.dataAddFields(file, text)
	})
	p.computed(object)
	p.samples(object)
	p.scaffold(object)
	for _, section := range objectSections(object) {
		place := dataSectionPlace{Parent: p.parent, Prefix: prefix + ":" + section.Name, Width: p.width, Object: object, Update: e.dataUpdater(file), Objects: p.objects}
		p.defs = append(p.defs, section.Widgets(e, place, &p.y)...)
	}
	p.y += 10
}

// scaffold offers the view wails3 edit data scaffold writes for an object, a list of
// its records beside a form, or opens it once it is there.
func (p *dataPage) scaffold(object *dataobject.Object) {
	e := p.e
	file := object.File
	view := strings.ReplaceAll(file, "-", "") + "s"
	path := filepath.Join(e.dataFolder(), view+viewdoc.ViewFileSuffix)
	prefix := "data:object:" + file + ":view"
	p.y += 4
	if _, err := os.Stat(path); err == nil {
		if path != e.Path {
			p.button(prefix+"-open", "Open "+filepath.Base(path), func() { e.data.nextUp = path })
		}
		return
	}
	p.button(prefix, "Make a view of "+dataobject.GoName(view), func() {
		label := "Make " + filepath.Base(path)
		done, err := e.recordData(label, false, func(dir string) (viewgen.Change, error) {
			return viewgen.Scaffold(dir, file, view, false)
		})
		e.dataFinish(file, label+": a list of "+object.Name+" records beside a form, with New, Save and Delete", "", done, err)
	})
}

func dataFieldTitle(field dataobject.Field) string {
	parts := []string{field.Name, field.Type}
	if field.Key {
		parts = append(parts, "key")
	}
	if field.Required {
		parts = append(parts, "required")
	}
	return strings.Join(parts, " · ")
}

func (p *dataPage) field(object *dataobject.Object, field dataobject.Field) {
	e := p.e
	file, id := object.File, field.ID
	prefix := "data:object:" + file + ":field:" + id
	key := file + "/" + id
	open := e.dataObjects.fields[key]
	marker := "▸ "
	if open {
		marker = "▾ "
	}
	header := p.button(prefix, marker+dataFieldTitle(field), func() {
		if e.dataObjects.fields == nil {
			e.dataObjects.fields = map[string]bool{}
		}
		e.dataObjects.fields[key] = !open
		e.inspectorDirty = true
	})
	header.Variant = fluidui.Ghost
	header.Accessibility = &fluidui.AccessibilityOptions{Label: ptr(field.Name + " field")}
	if !open {
		return
	}
	settings := len(p.defs)
	defer func() { nameFor(p.defs[settings:], field.Name) }()
	p.input(prefix+":name", "Name", field.Name, "", func(text string) string {
		if name := dataobject.GoName(text); !dataobject.IsGoName(name) {
			return fmt.Sprintf("%q cannot name a field", text)
		}
		return ""
	}, func(text string) {
		e.dataRenameField(file, id, text, prefix+":name")
	})
	p.input(prefix+":label", "Label", field.Label, field.Name, nil, func(text string) {
		e.dataUpdate(file, "Change "+field.Name+"'s label", prefix+":label", func(object *dataobject.Object) error {
			return viewgen.ApplyFieldSettings(object, id, viewgen.FieldSettings{Label: &text})
		})
	})
	options := make([]fluidui.SelectOption, 0, len(dataobject.Types))
	for _, kind := range dataobject.TypeNames() {
		options = append(options, fluidui.SelectOption{Value: kind, Label: kind})
	}
	p.choose(prefix+":type", "Type", field.Type, options, func(kind string) {
		objects, _ := viewgen.Objects(e.dataFolder())
		e.dataUpdate(file, "Change "+field.Name+"'s type", "", func(object *dataobject.Object) error {
			return viewgen.ApplyFieldSettings(object, id, viewgen.FieldSettings{Type: &kind}.WithProjectCurrency(objects, field))
		})
	})
	p.toggle(prefix+":key", "Key", field.Key, func(on bool) {
		if !on {
			e.Status = "An object has one key field. Make another field the key instead."
			e.inspectorDirty = true
			return
		}
		e.dataUpdate(file, "Make "+field.Name+" the key", "", func(object *dataobject.Object) error {
			return viewgen.ApplyFieldSettings(object, id, viewgen.FieldSettings{Key: true})
		})
	})
	p.toggle(prefix+":required", "Required", field.Required, func(on bool) {
		label := "Make " + field.Name + " required"
		if !on {
			label = "Make " + field.Name + " optional"
		}
		e.dataUpdate(file, label, "", func(object *dataobject.Object) error {
			return viewgen.ApplyFieldSettings(object, id, viewgen.FieldSettings{Required: &on})
		})
	})
	for _, section := range fieldSections(object, field) {
		place := dataSectionPlace{Parent: p.parent, Prefix: prefix + ":" + section.Name, Width: p.width, Object: object, Field: id, Update: e.dataUpdater(file), Objects: p.objects}
		p.defs = append(p.defs, section.Widgets(e, place, &p.y)...)
	}
	remove := p.button(prefix+":remove", "Remove "+field.Name, func() {
		e.dataRemoveField(file, field.Name)
	})
	if field.Key {
		remove.Disabled, remove.Tooltip = true, "The key identifies each record, so it stays"
	} else if used, err := p.nameUses(object, field.ID); err == nil && len(used) > 0 {
		places := dataUsePlaces(used)
		remove.Disabled = true
		remove.Tooltip = places + " uses " + field.Name + ". Take it out of those first."
		p.text(prefix+":used", "Used by "+places, 10, 18, 400)
		p.ruleLinks(prefix+":used", used) // editor_rules_reveal.go
	}
	p.y += 4
}

// nameFor adds what controls belong to, such as a field, a sample or an object, to
// the name of each that does not say it already: with two fields open, a screen
// reader and an agent tell "Required, Qty" from "Required, Price", where both show
// Required. The words shown come first, as the control reads them.
func nameFor(defs []*fluidui.Widget, what string) {
	says := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(what) + `\b`)
	for _, w := range defs {
		if w.Kind == fluidui.TextKind || w.Kind == fluidui.FlexKind {
			continue
		}
		name := w.Text
		if w.Accessibility != nil && w.Accessibility.Label != nil {
			name = *w.Accessibility.Label
		}
		if strings.TrimSpace(name) == "" || says.MatchString(name) {
			continue
		}
		if w.Accessibility == nil {
			w.Accessibility = &fluidui.AccessibilityOptions{}
		}
		w.Accessibility.Label = ptr(name + ", " + what)
	}
}

func (p *dataPage) computed(object *dataobject.Object) {
	e := p.e
	file := object.File
	prefix := "data:object:" + file + ":computed"
	p.text(prefix+"-title", "Computed values", 12, 20, 600)
	if len(object.Computed) == 0 {
		p.text(prefix+"-empty", "Worked out from a record's fields, such as round(qty * price, 2). Fields are read by their ID: "+strings.Join(dataFieldIDs(object), ", ")+".", 10, 42, 400)
	}
	for _, value := range object.Computed {
		id := value.ID
		row := prefix + ":" + id
		controls := len(p.defs)
		p.dataComputedName(file, row, value)
		p.input(row+":expr", "Worked out as", value.Expr, "", func(text string) string {
			return computedProblem(object, id, text)
		}, func(text string) {
			if problem := computedProblem(object, id, text); problem != "" {
				e.dataObjects.setDraft(row+":expr", text, problem)
				e.inspectorDirty = true
				return
			}
			e.dataUpdate(file, "Change "+value.Name, row+":expr", func(object *dataobject.Object) error {
				if viewgen.FindComputed(object, id) < 0 {
					return fmt.Errorf("%s has no computed value %s", object.Name, value.Name)
				}
				return viewgen.ApplyComputed(object, id, text, nil)
			})
		})
		p.dataComputedRemove(object, row, value)
		nameFor(p.defs[controls:], value.Name)
	}
	name := prefix + "-new:name"
	expression := prefix + "-new:expr"
	p.input(name, "New computed value", "", "Total", nil, func(string) {})
	p.input(expression, "Worked out as", "", "qty * price", func(text string) string {
		if strings.TrimSpace(text) == "" {
			return ""
		}
		return computedProblem(object, "", text)
	}, func(string) { e.dataAddComputed(file, name, expression) })
	p.button(prefix+"-new:add", "Add computed value", func() { e.dataAddComputed(file, name, expression) })
	p.computedPresets(object) // editor_data_presets.go
}

func dataFieldIDs(object *dataobject.Object) []string {
	ids := make([]string, len(object.Fields))
	for i, field := range object.Fields {
		ids[i] = field.ID
	}
	return ids
}

// computedProblem is what is wrong with an expression for a computed value, by the
// code the app runs, or nothing. id is the value it would replace, or empty for a new
// one.
func computedProblem(object *dataobject.Object, id, text string) string {
	if strings.TrimSpace(text) == "" {
		return "A computed value needs an expression"
	}
	trial := *object
	trial.Computed = slices.Clone(object.Computed)
	trial.Rules = nil
	at := slices.IndexFunc(trial.Computed, func(c dataobject.Computed) bool { return c.ID == id })
	if at < 0 {
		trial.Computed = append(trial.Computed, dataobject.Computed{ID: "new_value", Name: "NewValue", Expr: text})
		at = len(trial.Computed) - 1
	} else {
		trial.Computed[at].Expr = text
	}
	trial.Computed = trial.Computed[at : at+1]
	if _, err := datalogic.Compile(&trial); err != nil {
		// The message names the file and the value, which the field already shows.
		message := err.Error()
		if _, after, found := strings.Cut(message, ": "); found {
			message = after
		}
		if strings.HasPrefix(message, "computed ") {
			if _, after, found := strings.Cut(message, ": "); found {
				message = after
			}
		}
		return message
	}
	return ""
}

func (p *dataPage) samples(object *dataobject.Object) {
	e := p.e
	file := object.File
	prefix := "data:object:" + file + ":sample"
	p.text(prefix+"s-title", "Sample rows", 12, 20, 600)
	if len(object.Samples) == 0 {
		p.text(prefix+"s-empty", "Records the canvas and Preview show before there are any.", 10, 28, 400)
	}
	for index, sample := range object.Samples {
		row := fmt.Sprintf("%s:%d", prefix, index)
		p.text(row+":title", fmt.Sprintf("Sample %d", index+1), 11, 18, 500)
		cells := len(p.defs)
		for _, field := range object.Fields {
			if field.Key {
				continue
			}
			cell := row + ":" + field.ID
			value := sampleValue(object, sample, field)
			p.input(cell, field.Name, value, field.Type, func(text string) string {
				_, problem := sampleParse(field, text)
				return problem
			}, func(text string) {
				parsed, problem := sampleParse(field, text)
				if problem != "" {
					e.dataObjects.setDraft(cell, text, problem)
					e.inspectorDirty = true
					return
				}
				e.dataUpdate(file, fmt.Sprintf("Change sample %d", index+1), cell, func(object *dataobject.Object) error {
					if index >= len(object.Samples) {
						return errors.New("that sample has gone")
					}
					setSampleField(object, object.Samples[index], field, parsed)
					return nil
				})
			})
		}
		p.button(row+":remove", fmt.Sprintf("Remove sample %d", index+1), func() {
			e.dataUpdate(file, fmt.Sprintf("Remove sample %d", index+1), "", func(object *dataobject.Object) error {
				if index >= len(object.Samples) {
					return errors.New("that sample has gone")
				}
				object.Samples = slices.Delete(object.Samples, index, index+1)
				e.forgetSampleDrafts(file) // the rows after it move up, and typing in them is lost
				if len(object.Samples) == 0 {
					object.Seed = false
				}
				return nil
			})
		})
		nameFor(p.defs[cells:], fmt.Sprintf("sample %d", index+1))
	}
	p.button(prefix+"-add", "Add sample row", func() {
		e.dataUpdate(file, "Add a sample", "", func(object *dataobject.Object) error {
			object.Samples = append(object.Samples, map[string]any{})
			return nil
		})
	})
	if len(object.Samples) > 0 {
		p.toggle(prefix+"s-seed", "Put the samples in the table when the app makes it", object.Seed, func(on bool) {
			e.dataUpdate(file, "Change seeding", "", func(object *dataobject.Object) error {
				object.Seed = on
				return nil
			})
		})
	}
}

// forgetSampleDrafts drops what was typed in an object's sample rows and not written.
func (e *Editor) forgetSampleDrafts(file string) {
	prefix := "data:object:" + file + ":sample:"
	for id := range e.dataObjects.drafts {
		if strings.HasPrefix(id, prefix) {
			e.dataObjects.forget(id)
		}
	}
}

// sampleValue is a sample's value for a field as text, whichever way the file names it.
func sampleValue(object *dataobject.Object, sample map[string]any, field dataobject.Field) string {
	for name, value := range sample {
		if found, known := object.Field(name); known && found.ID == field.ID {
			if list, ok := value.([]any); ok {
				items := make([]string, len(list))
				for i, item := range list {
					items[i] = fmt.Sprint(item)
				}
				// Words joined by commas, unless an item has a comma of its own: then
				// JSON, which sampleParse reads back to the same items.
				if slices.ContainsFunc(items, func(item string) bool { return strings.Contains(item, ",") || strings.TrimSpace(item) == "" }) {
					data, _ := json.Marshal(items)
					return string(data)
				}
				return strings.Join(items, ", ")
			}
			return datalogic.Text(value)
		}
	}
	return ""
}

// setSampleField sets a field in a sample under its ID, as wails3 edit data does.
func setSampleField(object *dataobject.Object, sample map[string]any, field dataobject.Field, value any) {
	viewgen.SetSampleField(object, sample, field, value)
}

// sampleParse reads text typed for a field as the value a data file holds, as wails3
// edit data does, or says what is wrong with it. Empty text is no value.
func sampleParse(field dataobject.Field, text string) (any, string) {
	return viewgen.ParseSample(field, text)
}

// dataUpdater is dataUpdate for a section, which has no field of its own to keep.
func (e *Editor) dataUpdater(file string) func(label string, change func(object *dataobject.Object) error) {
	return func(label string, change func(object *dataobject.Object) error) {
		e.dataUpdate(file, label, "", change)
	}
}

// dataUpdate makes a change no command of its own makes, such as a label or a sample.
// draft is the field it was typed in, whose text is forgotten once it is written.
func (e *Editor) dataUpdate(file, label, draft string, change func(object *dataobject.Object) error) {
	done, err := e.recordData(label, false, func(dir string) (viewgen.Change, error) {
		return viewgen.UpdateObject(dir, file, change)
	})
	e.dataFinish(file, label, draft, done, err)
}

func (e *Editor) dataFinish(file, label, draft string, done viewgen.Change, err error) {
	e.dataObjects.last = file
	if e.dataObjects.open == nil {
		e.dataObjects.open = map[string]bool{}
	}
	e.dataObjects.open[file] = true
	e.inspectorDirty = true
	if err != nil {
		e.Status = err.Error()
		if draft != "" {
			text := e.dataObjects.drafts[draft]
			if w, ok := e.UI.Lookup(draft); ok {
				text = w.Text
			}
			e.dataObjects.setDraft(draft, text, err.Error())
		}
		return
	}
	if draft != "" {
		e.dataObjects.forget(draft)
	}
	e.Status = dataChangeStatus(label, done)
}

// dataObjectFile is the file a typed name gives an object: lowercase words joined by
// hyphens, as wails3 edit data new wants.
func dataObjectFile(name string) string {
	var words []string
	var word strings.Builder
	runes := []rune(strings.TrimSpace(name))
	for i, r := range runes {
		switch {
		case r == ' ' || r == '-' || r == '_':
			if word.Len() > 0 {
				words, word = append(words, word.String()), strings.Builder{}
			}
		case r >= 'A' && r <= 'Z':
			if i > 0 && word.Len() > 0 && runes[i-1] >= 'a' && runes[i-1] <= 'z' {
				words, word = append(words, word.String()), strings.Builder{}
			}
			word.WriteRune(r + ('a' - 'A'))
		default:
			word.WriteRune(r)
		}
	}
	if word.Len() > 0 {
		words = append(words, word.String())
	}
	return strings.Join(words, "-")
}

// parseDataFields reads fields typed as wails3 edit data's --fields reads them.
func parseDataFields(text string) ([]viewgen.FieldSpec, error) {
	var specs []viewgen.FieldSpec
	for _, part := range strings.Split(text, ",") {
		if part = strings.TrimSpace(part); part == "" {
			continue
		}
		spec, err := viewgen.ParseFieldSpec(part)
		if err != nil {
			return nil, err
		}
		specs = append(specs, spec)
	}
	return specs, nil
}

// dataNewObject makes an object from "name: field, field:type!", as
// wails3 edit data new name --fields does.
func (e *Editor) dataNewObject(text string) {
	name, fieldText, _ := strings.Cut(text, ":")
	file := dataObjectFile(name)
	if file == "" {
		e.dataObjects.setDraft("data:new", text, "Name the object, such as contact")
		e.inspectorDirty = true
		return
	}
	fields, err := parseDataFields(fieldText)
	if err != nil {
		e.dataObjects.setDraft("data:new", text, err.Error())
		e.inspectorDirty = true
		return
	}
	label := "Add " + dataobject.GoName(file)
	done, err := e.recordData(label, false, func(dir string) (viewgen.Change, error) {
		return viewgen.NewObject(dir, file, fields)
	})
	if err != nil {
		e.dataObjects.setDraft("data:new", text, err.Error())
		e.Status = err.Error()
		e.inspectorDirty = true
		return
	}
	e.dataObjects.forget("data:new")
	e.dataObjects.open = map[string]bool{file: true}
	e.dataFinish(file, label, "", done, nil)
}

// dataAddFields adds each of several fields typed with commas, as one step.
func (e *Editor) dataAddFields(file, text string) {
	draft := "data:object:" + file + ":add-field"
	fields, err := parseDataFields(text)
	if err == nil && len(fields) == 0 {
		err = errors.New("Name a field, such as email, or email:string!")
	}
	if err != nil {
		e.dataObjects.setDraft(draft, text, err.Error())
		e.inspectorDirty = true
		return
	}
	names := make([]string, len(fields))
	for i, field := range fields {
		names[i] = field.Name
	}
	label := "Add " + strings.Join(names, ", ")
	done, err := e.recordData(label, false, func(dir string) (viewgen.Change, error) {
		var change viewgen.Change
		for _, field := range fields {
			added, err := viewgen.AddField(dir, file, field)
			if err != nil {
				return change, err
			}
			change.Files = append(change.Files, added.Files...)
			change.Rebuild, change.Why, change.Restored = change.Rebuild || added.Rebuild, added.Why, change.Restored || added.Restored
			change.Problems = append(change.Problems, added.Problems...)
		}
		return change, nil
	})
	if err == nil && done.Restored {
		label += ", with the values it had"
	}
	e.dataFinish(file, label, draft, done, err)
}

// dataRenameField renames the field with an ID, whatever it is called by now.
func (e *Editor) dataRenameField(file, id, text, draft string) {
	object, err := viewgen.LoadObject(e.dataFolder(), file)
	if err != nil {
		e.dataFinish(file, "Rename", draft, viewgen.Change{}, err)
		return
	}
	field, found := object.Field(id)
	if !found {
		e.dataFinish(file, "Rename", draft, viewgen.Change{}, fmt.Errorf("%s has no field %s", object.Name, id))
		return
	}
	old, name := field.Name, dataobject.GoName(text)
	if name == old {
		e.dataObjects.forget(draft)
		e.inspectorDirty = true
		return
	}
	label := "Rename " + old + " to " + name
	done, err := e.recordData(label, true, func(dir string) (viewgen.Change, error) {
		return viewgen.RenameField(dir, file, old, name)
	})
	e.dataFinish(file, label, draft, done, err)
}

// dataRemoveField retires a field, as wails3 edit data remove-field does: its ID,
// column and values stay, and adding it again with the same type brings them back.
func (e *Editor) dataRemoveField(file, name string) {
	label := "Remove " + name
	done, err := e.recordData(label, false, func(dir string) (viewgen.Change, error) {
		return viewgen.RemoveField(dir, file, name, false, nil)
	})
	if err == nil {
		label += ". Its values stay in the database; adding " + name + " again with the same type brings them back"
	}
	e.dataFinish(file, label, "", done, err)
}

func (e *Editor) dataAddComputed(file, nameID, exprID string) {
	read := func(id string) string {
		if w, ok := e.UI.Lookup(id); ok {
			return w.Text
		}
		return e.dataObjects.drafts[id]
	}
	nameText, expression := read(nameID), read(exprID)
	name := dataobject.GoName(nameText)
	if !dataobject.IsGoName(name) {
		e.dataObjects.setDraft(nameID, nameText, "Name the value, such as Total")
		e.dataObjects.setDraft(exprID, expression, e.dataObjects.problems[exprID])
		e.inspectorDirty = true
		return
	}
	label := "Add " + name
	done, err := e.recordData(label, false, func(dir string) (viewgen.Change, error) {
		return viewgen.UpdateObject(dir, file, func(object *dataobject.Object) error {
			if problem := computedProblem(object, "", expression); problem != "" {
				return errors.New(problem)
			}
			if viewgen.FindComputed(object, name) >= 0 {
				return fmt.Errorf("%s already has a computed value %s", object.Name, name)
			}
			return viewgen.ApplyComputed(object, name, expression, nil)
		})
	})
	if err != nil {
		e.dataObjects.setDraft(nameID, nameText, "")
		e.dataObjects.setDraft(exprID, expression, err.Error())
		e.Status = err.Error()
		e.inspectorDirty = true
		return
	}
	e.dataObjects.forget(nameID)
	e.dataFinish(file, label, exprID, done, nil)
}

// computedID makes a computed value's ID from its name, as wails3 edit data does.
func computedID(object *dataobject.Object, name string) string {
	return viewgen.ComputedID(object, name)
}
