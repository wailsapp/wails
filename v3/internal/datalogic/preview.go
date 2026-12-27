package datalogic

import (
	"io/fs"
	"path"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// PreviewRows are what Constructor's canvas shows for the lists and tables of a view
// that are bound to a data-source's rows: the samples of its object, with their
// computed values, in the order and number the data-source asks for, by the name the
// rows bind (products.rows). folder holds the views, and the data files in its data
// folder. A data file that cannot be read shows nothing: wails3 edit check says why.
func PreviewRows(files fs.FS, folder string, root *viewdoc.Node) map[string][]map[string]string {
	rows := map[string][]map[string]string{}
	previewSources(files, folder, root, func(name string, logic *Logic, props viewdoc.Props) {
		if propText(props, "follows") != "" {
			// Nothing is chosen on the canvas, so a following source shows nothing and
			// its views say what to choose (PreviewWaiting).
			rows[name+".rows"] = []map[string]string{}
			return
		}
		samples := logic.Samples()
		order, _ := props["order"].(string)
		where, _ := props["where"].(string)
		limit, _ := props["limit"].(float64)
		// The app arranges its rows through the same query, by fields and computed values.
		query, err := logic.Query(Arrangement{Order: splitOrder(order), Where: where, Limit: int(limit)})
		if err != nil {
			return
		}
		records := make([]map[string]any, len(logic.object.Samples))
		for i, sample := range logic.object.Samples {
			if records[i], err = logic.byID(sample); err != nil {
				records[i] = logic.Sample(sample)
			}
		}
		shown := make([]map[string]string, 0, len(samples))
		for _, index := range query.ApplyWith(records, logic.set.sampleRecords()) {
			shown = append(shown, samples[index])
		}
		rows[name+".rows"] = shown
	})
	return rows
}

// PreviewChoices are the choices of the fields of a view's data-sources, by the name
// a select binds them by (members.choices.level), which the canvas shows as a
// running application does.
func PreviewChoices(files fs.FS, folder string, root *viewdoc.Node) map[string][]string {
	lists := map[string][]string{}
	previewSources(files, folder, root, func(name string, logic *Logic, _ viewdoc.Props) {
		for field, choices := range logic.Choices() {
			lists[name+".choices."+field] = choices
		}
		for _, field := range logic.object.ReferenceFields() {
			target := logic.set.Logic(field.References)
			if target == nil {
				continue
			}
			var records []map[string]any
			if index := logic.set.sampleIndexOf(field.References); index != nil {
				records = index.All()
			}
			lists[name+".options."+dataobject.ViewName(field.Name)] = ReferenceOptions(target.object, field.Display, records)
		}
		// What a record picks through a link it picks from the samples of the object
		// at the link's far end.
		for _, link := range dataobject.Links(logic.set.objects(), logic.object.File) {
			picked := logic.set.Logic(link.Picked)
			if picked == nil {
				continue
			}
			var records []map[string]any
			if index := logic.set.sampleIndexOf(link.Picked); index != nil {
				records = index.All()
			}
			lists[name+".picks."+link.Name+".options"] = ReferenceOptions(picked.object, link.Pick.Display, records)
		}
	})
	return lists
}

// previewSources calls each with the data-sources of a view whose data files can be
// read, with the name their names begin with.
func previewSources(files fs.FS, folder string, root *viewdoc.Node, each func(name string, logic *Logic, props viewdoc.Props)) {
	if root == nil {
		return
	}
	set := previewSet(files, folder)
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
		logic := set.Logic(object)
		if logic == nil {
			return true
		}
		each(name, logic, props)
		return true
	})
}

// splitOrder reads a data-source's order: names with commas between them.
func splitOrder(order string) []string {
	var names []string
	for _, name := range strings.Split(order, ",") {
		if name = strings.TrimSpace(name); name != "" {
			names = append(names, name)
		}
	}
	return names
}

// previewSet compiles every data file in folder that can be read, so that a value
// can read the samples of the other objects. One that cannot be read is left out.
func previewSet(files fs.FS, folder string) *Set {
	paths, _ := fs.Glob(files, path.Join(folder, dataobject.Folder, "*"+dataobject.Extension))
	var objects []*dataobject.Object
	for _, name := range paths {
		content, err := fs.ReadFile(files, name)
		if err != nil {
			continue
		}
		definition, err := dataobject.Parse(strings.TrimSuffix(path.Base(name), dataobject.Extension), content)
		if err == nil {
			err = definition.Validate()
		}
		if err == nil {
			objects = append(objects, definition)
		}
	}
	set, _ := CompileSet(objects)
	return set
}
