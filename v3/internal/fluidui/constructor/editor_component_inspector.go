package constructor

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const componentTabLabel = "Component"

// categoryOptions lists the Library's sections a component can go in.
func categoryOptions() []fluidui.SelectOption {
	options := make([]fluidui.SelectOption, 0, len(viewdoc.ComponentCategories))
	for _, category := range viewdoc.ComponentCategories {
		options = append(options, fluidui.SelectOption{Value: category, Label: strings.ToUpper(category[:1]) + category[1:]})
	}
	return options
}

// buildComponentInspector is the tab that says what the component is to whoever uses it.
// Each change is a step of the document's history, so Undo reaches all of it.
func (e *Editor) buildComponentInspector(parent string, width float64) error {
	root := &fluidui.Widget{ID: "editor:inspector", Parent: parent, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100)}}
	defs := []*fluidui.Widget{root}
	y := 0.0
	text := func(id, value string, size, height float64, weight int) {
		defs = append(defs, &fluidui.Widget{ID: id, Parent: root.ID, Kind: fluidui.TextKind, Text: value, Size: size, Weight: weight, Flex: absolute(0, y, width, height)})
		y += height + 3
	}
	defs = append(defs, e.inspectorTabs(root.ID, width, &y)...)
	text("component-tab:title", e.component.name, 17, 26, 600)
	text("component-tab:subtitle", "What each use of it can set", 11, 20, 400)
	y += 6
	details, err := componentDetails(e.Document.Project)
	if err != nil {
		e.Status = err.Error()
		root.Flex.Height = fluidui.Px(y)
		return e.installInspector(defs)
	}
	change := func(label string, set func(*viewdoc.ProjectComponent)) {
		e.report(e.Document.editDetails(label, func(d *viewdoc.ProjectComponent) error { set(d); return nil }))
	}
	field := func(id, label, value string, kind fluidui.Kind, height float64, commit func(string)) {
		text(id+":label", label, 11, 18, 500)
		shown := value
		w := &fluidui.Widget{ID: id, Parent: root.ID, Kind: kind, Text: value, Flex: absolute(0, y, width, height)}
		w.OnEvent = func(ev fluidui.Event) {
			if ev.Type == fluidui.Commit || ev.Type == fluidui.Blur {
				if live, ok := e.UI.Lookup(id); ok && live.Text != shown {
					shown = live.Text
					commit(live.Text)
				}
			}
		}
		defs = append(defs, w)
		y += height + 12
	}
	field("component-tab:label", "Label in the Library", cmp.Or(details.Label, details.Spec().Label), fluidui.InputKind, 32, func(value string) {
		change("Rename", func(d *viewdoc.ProjectComponent) { d.Label = strings.TrimSpace(value) })
	})
	field("component-tab:description", "Description", details.Description, fluidui.TextareaKind, 64, func(value string) {
		change("Describe", func(d *viewdoc.ProjectComponent) { d.Description = strings.TrimSpace(value) })
	})
	text("component-tab:category:label", "Library section", 11, 18, 500)
	defs = append(defs, &fluidui.Widget{ID: "component-tab:category", Parent: root.ID, Kind: fluidui.SelectKind, Options: categoryOptions(), Choice: cmp.Or(details.Category, viewdoc.ProjectCategory), Flex: absolute(0, y, width, 32), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Change {
			choice := fmt.Sprint(ev.Value)
			if choice == viewdoc.ProjectCategory {
				choice = ""
			}
			change("Move in the Library", func(d *viewdoc.ProjectComponent) { d.Category = choice })
		}
	}})
	y += 46
	defs = append(defs, e.exposedWidgets(root.ID, details, width, &y)...)
	defs = append(defs, e.eventWidgets(root.ID, details, width, &y)...)
	defs = append(defs, e.childrenWidgets(root.ID, width, &y)...)
	root.Flex.Height = fluidui.Px(y + 16)
	for _, w := range defs[1:] {
		if w.Kind != fluidui.TabKind && !strings.HasPrefix(w.ID, "inspector:tab-") {
			w.Flex.Left = fluidui.Px(w.Flex.Left.Value + inspectorInset)
		}
	}
	if err := e.installInspector(defs); err != nil {
		return err
	}
	if e.inspectorFocus != "" {
		e.UI.RestoreFocus(e.inspectorFocus)
		e.inspectorFocus = ""
	}
	return nil
}

func (e *Editor) componentHeading(parent, id, title string, width float64, y *float64) *fluidui.Widget {
	w := &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.TextKind, Text: title, Size: 12, Weight: 600, Flex: absolute(0, *y, width, 22)}
	*y += 25
	return w
}

func (e *Editor) componentHelp(parent, id, words string, width float64, y *float64) *fluidui.Widget {
	height := paragraphHeight(words, width, 11)
	w := &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.CustomKind, Text: words, Size: 11, Flex: absolute(0, *y, width, height)}
	w.Paint = e.paragraph(words, 11, 400, e.mutedInk)
	*y += height + 8
	return w
}

// parseDefault keeps a default the type it had: text a person types into a number's
// field should stay a number.
func parseDefault(text string, old any) any {
	switch old.(type) {
	case float64:
		if number, err := strconv.ParseFloat(text, 64); err == nil {
			return number
		}
	case bool:
		if value, err := strconv.ParseBool(text); err == nil {
			return value
		}
	}
	return text
}

func (e *Editor) removeButton(parent, id, tooltip string, x, y float64, action func()) *fluidui.Widget {
	return &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.ButtonKind, Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: lucide.X}, Tooltip: tooltip, Flex: absolute(x, y, 32, 32), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Click {
			action()
		}
	}}
}

// exposedWidgets lists the component's properties, and offers those of the control
// that is selected.
func (e *Editor) exposedWidgets(parent string, details *viewdoc.ProjectComponent, width float64, y *float64) []*fluidui.Widget {
	defs := []*fluidui.Widget{e.componentHeading(parent, "component-tab:props", "Properties", width, y)}
	if len(details.Props) == 0 {
		defs = append(defs, e.componentHelp(parent, "component-tab:props-empty", "Nothing is exposed yet, so every use looks the same. Select a control and expose what should differ.", width, y))
	}
	for i, property := range details.Props {
		id := fmt.Sprintf("component-tab:prop:%d", i)
		name := property.Name
		shown := fmt.Sprint(cmp.Or(property.Default, any("")))
		defs = append(defs, &fluidui.Widget{ID: id + ":name", Parent: parent, Kind: fluidui.TextKind, Text: name, Size: 11, Weight: 500, Flex: absolute(0, *y, width, 18)})
		*y += 20
		field := &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.InputKind, Text: shown, Tooltip: "What a use shows if it does not say", Flex: absolute(0, *y, width-38, 32)}
		old := property.Default
		field.OnEvent = func(ev fluidui.Event) {
			if ev.Type != fluidui.Commit && ev.Type != fluidui.Blur {
				return
			}
			if live, ok := e.UI.Lookup(id); ok && live.Text != shown {
				shown = live.Text
				e.report(e.Document.SetPropertyDefault(name, parseDefault(live.Text, old)))
			}
		}
		defs = append(defs, field, e.removeButton(parent, id+":remove", "Stop exposing "+name, width-32, *y, func() { e.report(e.Document.RemoveProperty(name)); e.refresh() }))
		*y += 40
	}
	node := e.Document.Node(e.Document.Selected)
	if node == nil || node.ID == componentStageID || node.Type == viewdoc.SlotType {
		return defs
	}
	var options []fluidui.SelectOption
	for _, field := range e.offeredProps(node.Type) {
		if _, exposed := wholeProperty(node.Props[field.Key]); !exposed {
			options = append(options, fluidui.SelectOption{Value: field.Key, Label: cmp.Or(field.Label, field.Key)})
		}
	}
	if len(options) == 0 {
		return defs
	}
	id := node.ID
	var choice = options[0].Value
	pick := &fluidui.Widget{ID: "component-tab:expose", Parent: parent, Kind: fluidui.SelectKind, Options: options, Choice: choice, Tooltip: "A property of " + cmp.Or(node.Name, node.Type), Flex: absolute(0, *y, width-84, 32), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Change {
			choice = fmt.Sprint(ev.Value)
		}
	}}
	button := &fluidui.Widget{ID: "component-tab:expose-go", Parent: parent, Kind: fluidui.ButtonKind, Variant: fluidui.Outline, Text: "Expose", Flex: absolute(width-76, *y, 76, 32), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Click {
			e.exposeProperty(id, choice)
		}
	}}
	*y += 46
	return append(defs, pick, button)
}

// exposeProperty names the property after what it holds, as Make component does.
func (e *Editor) exposeProperty(id, key string) {
	node := e.Document.Node(id)
	details, err := componentDetails(e.Document.Project)
	if node == nil || err != nil {
		return
	}
	taken := componentNames{}
	for _, property := range details.Props {
		taken[property.Name] = true
	}
	role := key
	if text, ok := node.Props[key].(string); ok && !strings.Contains(text, "{") {
		role = nameFrom(text, key)
	}
	e.report(e.Document.ExposeProperty(id, key, taken.unique(role), ""))
	e.refresh()
}

func (e *Editor) eventWidgets(parent string, details *viewdoc.ProjectComponent, width float64, y *float64) []*fluidui.Widget {
	defs := []*fluidui.Widget{e.componentHeading(parent, "component-tab:events", "Events", width, y)}
	if len(details.Events) == 0 {
		defs = append(defs, e.componentHelp(parent, "component-tab:events-empty", "A use can connect an event to an action, and it fires with no Go written.", width, y))
	}
	for i, name := range details.Events {
		id := fmt.Sprintf("component-tab:event:%d", i)
		defs = append(defs, &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.TextKind, Text: name, Size: 12, Flex: absolute(0, *y+6, width-38, 20)},
			e.removeButton(parent, id+":remove", "Stop raising "+name, width-32, *y, func() { e.report(e.Document.RemoveEvent(name)); e.refresh() }))
		*y += 36
	}
	node := e.Document.Node(e.Document.Selected)
	if node == nil || node.ID == componentStageID {
		return defs
	}
	targets := viewdoc.EventTargetsFor(node.Type)
	if len(targets) == 0 {
		return defs
	}
	var options []fluidui.SelectOption
	for _, target := range targets {
		options = append(options, fluidui.SelectOption{Value: target.Name, Label: target.Name})
	}
	id, choice := node.ID, options[0].Value
	pick := &fluidui.Widget{ID: "component-tab:raise", Parent: parent, Kind: fluidui.SelectKind, Options: options, Choice: choice, Tooltip: "An event of " + cmp.Or(node.Name, node.Type), Flex: absolute(0, *y, width-84, 32), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Change {
			choice = fmt.Sprint(ev.Value)
		}
	}}
	button := &fluidui.Widget{ID: "component-tab:raise-go", Parent: parent, Kind: fluidui.ButtonKind, Variant: fluidui.Outline, Text: "Raise", Flex: absolute(width-76, *y, 76, 32), OnEvent: func(ev fluidui.Event) {
		if ev.Type != fluidui.Click {
			return
		}
		taken := componentNames{}
		for _, name := range details.Events {
			taken[name] = true
		}
		e.report(e.Document.RaiseEvent(id, choice, taken.unique(nameFrom(choice, "press"))))
		e.refresh()
	}}
	*y += 46
	return append(defs, pick, button)
}

func (e *Editor) childrenWidgets(parent string, width float64, y *float64) []*fluidui.Widget {
	defs := []*fluidui.Widget{e.componentHeading(parent, "component-tab:children", "Children", width, y)}
	component, err := e.Document.component()
	if err != nil || component.Root == nil {
		return defs
	}
	if component.HasSlot() {
		return append(defs, e.componentHelp(parent, "component-tab:slot", "What a use puts inside goes where the slot is. Delete the slot on the canvas to stop that.", width, y))
	}
	defs = append(defs, e.componentHelp(parent, "component-tab:no-slot", "A use cannot put anything inside this. Select a container and add a slot to let it.", width, y))
	node := e.Document.Node(e.Document.Selected)
	if node == nil || !slices.Contains(containerTypes(), node.Type) {
		return defs
	}
	id := node.ID
	defs = append(defs, &fluidui.Widget{ID: "component-tab:add-slot", Parent: parent, Kind: fluidui.ButtonKind, Variant: fluidui.Outline, Text: "Add a slot here", Flex: absolute(0, *y, width, 32), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Click {
			e.report(e.Document.AddSlot(id))
			e.refresh()
		}
	}})
	*y += 46
	return defs
}

func containerTypes() []string {
	var types []string
	for _, spec := range viewdoc.Components() {
		if spec.Container {
			types = append(types, spec.Type)
		}
	}
	return types
}
