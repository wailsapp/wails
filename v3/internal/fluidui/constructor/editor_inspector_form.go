package constructor

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// The Form page of the Inspector shows what a form on a data-source does: the record
// it saves, which of the record's fields it asks for and with which control, what it
// does after a save, and what will go wrong. Each field is a row: a field a control
// edits names the control, a required field the form leaves out says a save will be
// refused, and a control bound to a field the object does not have says so.

func init() {
	registerInspectorPage(inspectorPage{Label: "Form", Icon: lucide.ClipboardList, Before: "History",
		Offered: func(e *Editor) bool { return e.selectedDataForm() != nil },
		Fields:  (*Editor).formPageFields})
}

// dataFormInfo is what the Form page shows of a form on a data-source.
type dataFormInfo struct {
	form           *viewdoc.Node
	source, object string
	definition     *dataobject.Object
	// controls are the form's controls by the field each edits, in the view's spelling.
	controls map[string]string
	// order is the fields the controls edit, in the form's order.
	order []string
	// picks are the form's controls that pick many records, by the link they pick
	// through.
	picks map[string]string
}

// selectedDataForm is the form on a data-source that the selected node is, or is in.
func (e *Editor) selectedDataForm() *dataFormInfo {
	if e == nil || e.Document == nil || e.Document.Project == nil || e.Document.Selected == "" || !viewdoc.IsViewFile(e.Path) {
		return nil
	}
	var form *viewdoc.Node
	var root *viewdoc.Node
	for _, window := range e.Document.Project.Windows {
		if window == nil || window.Root == nil {
			continue
		}
		window.Root.Walk(func(n *viewdoc.Node) bool {
			if n.Type == "form" && holds(n, e.Document.Selected) {
				form, root = n, window.Root
			}
			return true
		})
	}
	if form == nil {
		return nil
	}
	return dataFormOf(os.DirFS(filepath.Dir(e.Path)), root, form)
}

// holds reports whether n is the node id or has it inside.
func holds(n *viewdoc.Node, id string) bool {
	found := false
	n.Walk(func(inner *viewdoc.Node) bool {
		found = found || inner.ID == id
		return !found
	})
	return found
}

// dataFormOf reads a form on a data-source: one whose submit saves source.save, for a
// data-source node of the view. The object's data file is read from files.
func dataFormOf(files fs.FS, root, form *viewdoc.Node) *dataFormInfo {
	var events map[string]string
	if raw, ok := form.Extra["events"]; !ok || json.Unmarshal(raw, &events) != nil {
		return nil
	}
	source, saves := strings.CutSuffix(events["submit"], ".save")
	if !saves || source == "" {
		return nil
	}
	info := &dataFormInfo{form: form, source: source, controls: map[string]string{}, picks: map[string]string{}}
	root.Walk(func(n *viewdoc.Node) bool {
		if n.Type != viewdoc.DataSourceType {
			return true
		}
		props := viewdoc.NodeProps(n)
		object, _ := props["object"].(string)
		name, _ := props["name"].(string)
		if name == "" {
			name = object + "s"
		}
		if name == source {
			info.object = object
		}
		return true
	})
	if info.object == "" {
		return nil
	}
	if content, err := fs.ReadFile(files, path.Join(dataobject.Folder, info.object+dataobject.Extension)); err == nil {
		if definition, err := dataobject.Parse(info.object, content); err == nil {
			info.definition = definition
		}
	}
	form.Walk(func(n *viewdoc.Node) bool {
		var bindings map[string]struct{ Source string }
		_ = json.Unmarshal(n.Extra["bindings"], &bindings)
		if link, picks := strings.CutPrefix(bindings["value"].Source, source+".picks."); picks && link != "" && !strings.HasSuffix(link, ".options") {
			info.picks[link] = n.ID
			return true
		}
		if !viewdoc.DataFormField(n) {
			return true
		}
		for _, target := range []string{"value", "checked"} {
			if parts := strings.Split(bindings[target].Source, "."); len(parts) == 3 && parts[0] == source {
				if _, seen := info.controls[parts[2]]; !seen {
					info.order = append(info.order, parts[2])
				}
				info.controls[parts[2]] = n.ID
			}
		}
		return true
	})
	return info
}

// formRow is one line of the Form page.
type formRow struct {
	text    string
	problem bool
}

// rows are the Form page's lines, after its heading: the record's fields, then the
// controls that edit no field of it, then what happens after a save.
func (info *dataFormInfo) rows() []formRow {
	var rows []formRow
	if info.definition == nil {
		return []formRow{{text: fmt.Sprintf("There is no %s%s in %s, so nothing here can be saved.", info.object, dataobject.Extension, dataobject.Folder), problem: true}}
	}
	known := map[string]bool{}
	for _, field := range info.definition.Fields {
		if field.Key {
			continue
		}
		view := dataobject.ViewName(field.Name)
		known[view] = true
		label := field.Label
		if label == "" {
			label = field.Name
		}
		switch control, asked := info.controls[view]; {
		case asked:
			rows = append(rows, formRow{text: fmt.Sprintf("%s · %s", label, control)})
		case field.Required:
			rows = append(rows, formRow{text: label + " · required, and the form does not ask for it", problem: true})
		default:
			rows = append(rows, formRow{text: label + " · not in the form"})
		}
	}
	for _, view := range info.order {
		if !known[view] {
			rows = append(rows, formRow{text: fmt.Sprintf("%s · edits %s, which %s does not have", info.controls[view], view, info.definition.Name), problem: true})
		}
	}
	after := "After a save it keeps the record, and the next save changes it."
	if reset, _ := viewdoc.NodeProps(info.form)["reset"].(bool); reset {
		after = "After a save it starts a new record."
	}
	return append(rows, formRow{text: after})
}

// formPageFields builds the Form page.
func (e *Editor) formPageFields(parent string, width float64, y *float64) ([]*fluidui.Widget, error) {
	info := e.selectedDataForm()
	if info == nil {
		return nil, fmt.Errorf("the selection is not in a form on a data-source")
	}
	name := info.object
	if info.definition != nil {
		name = info.definition.Name
	}
	defs := []*fluidui.Widget{{ID: "inspector:form:saves", Parent: parent, Kind: fluidui.TextKind, Size: 12,
		Text: fmt.Sprintf("Saves a %s to %s", name, info.source), Flex: absolute(0, *y, width, 18)}}
	*y += 26
	for index, row := range info.rows() {
		w := &fluidui.Widget{ID: fmt.Sprintf("inspector:form:row:%d", index), Parent: parent, Kind: fluidui.TextKind, Size: 11,
			Text: row.text, Flex: absolute(0, *y, width, 18)}
		if row.problem {
			w.Variant = fluidui.Destructive
			w.Text = "Problem: " + row.text
			w.Accessibility = &fluidui.AccessibilityOptions{Description: "A problem with this form"}
		}
		defs = append(defs, w)
		*y += 22
	}
	return append(defs, e.formOffers(info, parent, width, y)...), nil
}

// formOffers are the Form page's buttons that add to the form what it does not ask
// for: a field's control, made as a scaffold's form makes it, and for each link of
// the object a choice of many of the records it picks, as "Pick many: Courses". Each
// is one step of history, placed before the form's buttons.
func (e *Editor) formOffers(info *dataFormInfo, parent string, width float64, y *float64) []*fluidui.Widget {
	if info.definition == nil {
		return nil
	}
	type offer struct {
		id, text, name, label string
		control               json.RawMessage
	}
	var offers []offer
	for _, field := range info.definition.Fields {
		if _, asked := info.controls[dataobject.ViewName(field.Name)]; asked || field.Key {
			continue
		}
		control := viewgen.FormControl(info.source, field)
		if control == nil {
			continue
		}
		label := cmpOr(field.Label, field.Name)
		offers = append(offers, offer{"inspector:form:add:" + field.ID, "Add " + label, "Add " + label + " to the form", "Add " + label + " to the form", control})
	}
	objects, _ := viewgen.Objects(e.dataFolder())
	for _, link := range dataobject.Links(objects, info.object) {
		if _, asked := info.picks[link.Name]; asked {
			continue
		}
		var picked *dataobject.Object
		for _, object := range objects {
			if object.File == link.Picked {
				picked = object
			}
		}
		control := viewgen.PickManyControl(info.source, link, picked)
		var many struct {
			Props struct{ Label string }
		}
		_ = json.Unmarshal(control, &many)
		offers = append(offers, offer{"inspector:form:picks:" + link.Name, "Pick many: " + many.Props.Label,
			"Add a choice of many " + many.Props.Label + " to the form, through " + link.Object.Name, "Pick many " + many.Props.Label, control})
	}
	if len(offers) == 0 {
		return nil
	}
	*y += 6
	defs := []*fluidui.Widget{{ID: "inspector:form:offers", Parent: parent, Kind: fluidui.TextKind, Size: 12, Weight: 600, Text: "Add to the form", Flex: absolute(0, *y, width, 18)}}
	*y += 24
	form := info.form.ID
	for _, o := range offers {
		button := &fluidui.Widget{ID: o.id, Parent: parent, Kind: fluidui.ButtonKind, Text: o.text, Variant: fluidui.Outline, Flex: absolute(0, *y, width, 28),
			Accessibility: &fluidui.AccessibilityOptions{Label: ptr(o.name)}, OnEvent: func(ev fluidui.Event) {
				if ev.Type == fluidui.Click {
					e.addToForm(form, o.label, o.control)
				}
			}}
		defs = append(defs, button)
		*y += 32
	}
	return defs
}

// addToForm adds a control to a form, before the first of its children that holds a
// button, such as a row of Save and Delete, or at its end.
func (e *Editor) addToForm(formID, label string, control json.RawMessage) {
	form := e.Document.Node(formID)
	if form == nil {
		return
	}
	index := -1
	for i, child := range form.Children {
		if child.Type == "button" || slices.ContainsFunc(child.Children, func(n *viewdoc.Node) bool { return n.Type == "button" }) {
			index = i
			break
		}
	}
	_, err := e.Document.AddNode(label, formID, index, control)
	e.report(err)
	e.inspectorDirty = true
}
