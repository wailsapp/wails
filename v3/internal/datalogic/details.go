package datalogic

import (
	"io/fs"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A data-source that follows another, its master, shows only the records whose
// reference points at the master's current record: an invoice's lines follow the
// invoice chosen. The canvas has nothing chosen, so it shows none of them and says what
// to choose, as the app does when it opens. Preview chooses as the app does, by a row
// pressed. pkg/fluidui/view/datasource picks the same records from the database.

// viewSourceProps are the data-sources of a view, by name, with their props.
func viewSourceProps(root *viewdoc.Node) map[string]viewdoc.Props {
	sources := map[string]viewdoc.Props{}
	if root == nil {
		return sources
	}
	root.Walk(func(node *viewdoc.Node) bool {
		if node.Type != viewdoc.DataSourceType {
			return true
		}
		props := viewdoc.NodeProps(node)
		object, _ := props["object"].(string)
		name, _ := props["name"].(string)
		if object == "" {
			return true
		}
		if name == "" {
			name = object + "s" // as pkg/fluidui/view names it
		}
		sources[name] = props
		return true
	})
	return sources
}

// propText is a data-source's prop as text.
func propText(props viewdoc.Props, key string) string {
	text, _ := props[key].(string)
	return strings.TrimSpace(text)
}

// followed is what a following data-source follows: the master's name and object, and
// the field of its own records that references the master's.
type followed struct {
	master, object string
	field          string
}

// followOf is what the data-source with props follows, of the view's sources, and
// false when it follows none. objects reads an object's definition by file.
func followOf(props viewdoc.Props, sources map[string]viewdoc.Props, objects func(string) *dataobject.Object) (followed, bool) {
	master := propText(props, "follows")
	if master == "" {
		return followed{}, false
	}
	details, chosen := objects(propText(props, "object")), objects(propText(sources[master], "object"))
	if details == nil || chosen == nil {
		return followed{master: master}, true // wails3 edit check says why
	}
	field, err := dataobject.FollowField(details, chosen, propText(props, "followsBy"))
	if err != nil {
		return followed{master: master, object: chosen.File}, true
	}
	return followed{master: master, object: chosen.File, field: field.ID}, true
}

// PreviewWaiting is what the views of a view's following data-sources say on the
// canvas, where nothing is chosen, by the name their rows are bound by: lines.rows says
// Choose an invoice.
func PreviewWaiting(files fs.FS, folder string, root *viewdoc.Node) map[string]string {
	set := previewSet(files, folder)
	return waitingOf(root, func(file string) *dataobject.Object {
		if logic := set.Logic(file); logic != nil {
			return logic.object
		}
		return nil
	}, func(string) bool { return false })
}

// waitingOf is what each following source of a view says, by its rows' name, while
// chosen reports that its master has nothing chosen.
func waitingOf(root *viewdoc.Node, objects func(string) *dataobject.Object, chosen func(master string) bool) map[string]string {
	sources := viewSourceProps(root)
	waiting := map[string]string{}
	for name, props := range sources {
		follow, follows := followOf(props, sources, objects)
		if !follows || chosen(follow.master) {
			continue
		}
		if master := objects(follow.object); master != nil {
			waiting[name+".rows"] = dataobject.ChoosePrompt(master)
		}
	}
	return waiting
}

// ViewWaiting is PreviewWaiting for the records memory holds, with current the record
// each data-source of the view has chosen, by its name, as Preview keeps them: a
// following source waits while its master's is not a stored record.
func (m *Memory) ViewWaiting(root *viewdoc.Node, current map[string]map[string]any) map[string]string {
	return waitingOf(root, m.definition, func(master string) bool { return m.chosenKey(root, master, current) != "" })
}

// definition is an object's data file, if memory holds it.
func (m *Memory) definition(file string) *dataobject.Object {
	if held := m.objects[file]; held != nil {
		return held.logic.object
	}
	return nil
}

// chosenKey is the key of the stored record data-source master has chosen, or "".
func (m *Memory) chosenKey(root *viewdoc.Node, master string, current map[string]map[string]any) string {
	object := propText(viewSourceProps(root)[master], "object")
	held := m.objects[object]
	if held == nil {
		return ""
	}
	key := Text(current[master][held.key.ID])
	if !dataobject.Chosen(key) || held.find(key) < 0 {
		return ""
	}
	return key
}

// following keeps, of records, those that refer to the record master has chosen: all
// of them for a source that follows nothing.
func (m *Memory) following(root *viewdoc.Node, source ViewSource, current map[string]map[string]any) func(record map[string]any) bool {
	if source.Follows == "" {
		return func(map[string]any) bool { return true }
	}
	sources := viewSourceProps(root)
	follow, _ := followOf(sources[source.Name], sources, m.definition)
	key := m.chosenKey(root, follow.master, current)
	return func(record map[string]any) bool {
		return key != "" && follow.field != "" && Text(record[follow.field]) == key
	}
}
