package constructor

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// The Data tab renames a computed value as it renames a field, and both renames are
// one step of history that reaches every view naming the old name. A field or a
// computed value that something still names cannot be removed here, and the tab says
// what names it.

// dataUsePlacesShown is how many places a field's "Used by" line lists before it
// counts the rest.
const dataUsePlacesShown = 3

// dataUsePlaces says where a field or a computed value is used, briefly.
func dataUsePlaces(uses []viewgen.Use) string {
	shown := make([]string, 0, dataUsePlacesShown)
	for i, use := range uses {
		if i == dataUsePlacesShown {
			break
		}
		shown = append(shown, use.String())
	}
	text := strings.Join(shown, ", ")
	if more := len(uses) - len(shown); more > 0 {
		text += fmt.Sprintf(" and %d more", more)
	}
	return text
}

// dataComputedName is a computed value's name, which renames it.
func (p *dataPage) dataComputedName(file, row string, value dataobject.Computed) {
	id := value.ID
	p.input(row+":name", "Name", value.Name, "", func(text string) string {
		if name := dataobject.GoName(text); !dataobject.IsGoName(name) {
			return fmt.Sprintf("%q cannot name a computed value", text)
		}
		return ""
	}, func(text string) {
		p.e.dataRenameComputed(file, id, text, row+":name")
	})
}

// dataComputedRemove is a computed value's Remove button, which a view's or a rule's
// use of it turns off.
func (p *dataPage) dataComputedRemove(object *dataobject.Object, row string, value dataobject.Computed) {
	e := p.e
	file, id := object.File, value.ID
	remove := p.button(row+":remove", "Remove "+value.Name, func() { e.dataRemoveComputed(file, id) })
	if used, err := p.nameUses(object, id); err == nil && len(used) > 0 {
		places := dataUsePlaces(used)
		remove.Disabled = true
		remove.Tooltip = places + " uses " + value.Name + ". Take it out of those first."
		p.text(row+":used", "Used by "+places, 10, 18, 400)
		p.ruleLinks(row+":used", used) // editor_rules_reveal.go
	}
}

// dataRenameComputed renames the computed value with an ID, whatever it is called by
// now, and the views that name it follow.
func (e *Editor) dataRenameComputed(file, id, text, draft string) {
	object, err := viewgen.LoadObject(e.dataFolder(), file)
	if err != nil {
		e.dataFinish(file, "Rename", draft, viewgen.Change{}, err)
		return
	}
	at := viewgen.FindComputed(object, id)
	if at < 0 {
		e.dataFinish(file, "Rename", draft, viewgen.Change{}, fmt.Errorf("%s has no computed value %s", object.Name, id))
		return
	}
	old, name := object.Computed[at].Name, dataobject.GoName(text)
	if name == old {
		e.dataObjects.forget(draft)
		e.inspectorDirty = true
		return
	}
	label := "Rename " + old + " to " + name
	done, err := e.recordData(label, true, func(dir string) (viewgen.Change, error) {
		return viewgen.RenameComputed(dir, file, id, name)
	})
	e.dataFinish(file, label, draft, done, err)
}

// dataRemoveComputed takes a computed value out, as wails3 edit data remove-computed
// does: not while a view names it or a rule reads it.
func (e *Editor) dataRemoveComputed(file, id string) {
	object, err := viewgen.LoadObject(e.dataFolder(), file)
	if err != nil {
		e.dataFinish(file, "Remove", "", viewgen.Change{}, err)
		return
	}
	at := viewgen.FindComputed(object, id)
	if at < 0 {
		e.dataFinish(file, "Remove", "", viewgen.Change{}, fmt.Errorf("%s has no computed value %s", object.Name, id))
		return
	}
	label := "Remove " + object.Computed[at].Name
	done, err := e.recordData(label, false, func(dir string) (viewgen.Change, error) {
		return viewgen.RemoveComputed(dir, file, id, false)
	})
	e.dataFinish(file, label, "", done, err)
}
