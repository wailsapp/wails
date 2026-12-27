package constructor

import (
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// nodeReferenceProps lists, by component, the properties whose value names another
// component of the page by its ID or its Name: a Label's control, and the controls
// whose text a List or a Table is narrowed by.
var nodeReferenceProps = map[string][]string{
	"label": {"for"},
	"list":  {"searchBox"},
	"table": {"searchBox", "filterValueFrom"},
}

// copyMapping maps the IDs and names of the components copied to those of their copies.
type copyMapping struct {
	ids, names map[string]string
}

// renameCopies gives every component in the copies an ID and a name of its own, unique
// in the project and among the copies, and then points what the copies name among
// themselves at the copies: a copied Label beside a copied input describes the copy,
// not the original. What they name outside the copies is left as it is. The copies are
// not in the document yet.
//
// keepFree keeps the ID and name a component had where nothing in the project has it
// now, as after Cut: a component cut and pasted is moved, and what names it from
// elsewhere, such as a Table's search box or the page's Go code, still finds it.
func (d *Document) renameCopies(keepFree bool, roots ...*viewdoc.Node) copyMapping {
	type identity struct{ id, name string }
	var before []identity
	originals := map[string]bool{}
	for _, root := range roots {
		root.Walk(func(n *viewdoc.Node) bool {
			before = append(before, identity{n.ID, n.Name})
			originals[n.ID] = true
			return true
		})
	}
	usedIDs, usedNames := map[string]bool{}, map[string]bool{}
	outside := map[string]bool{} // the IDs a reference might mean that are not copied
	for _, w := range d.Project.Windows {
		w.Root.Walk(func(n *viewdoc.Node) bool {
			usedIDs[n.ID], usedNames[n.Name] = true, true
			if !originals[n.ID] {
				outside[n.ID] = true
			}
			return true
		})
	}
	for _, root := range roots {
		root.Walk(func(n *viewdoc.Node) bool {
			if !keepFree || n.ID == "" || usedIDs[n.ID] {
				for i := 1; ; i++ {
					if id := n.Type + "_" + strconv.Itoa(i); !usedIDs[id] {
						n.ID = id
						break
					}
				}
			}
			usedIDs[n.ID] = true
			name := n.Name
			if name == "" {
				name = n.Type
			}
			candidate := name
			for i := 2; usedNames[candidate]; i++ {
				candidate = name + " " + strconv.Itoa(i)
			}
			n.Name = candidate
			usedNames[candidate] = true
			return true
		})
	}
	m := copyMapping{ids: map[string]string{}, names: map[string]string{}}
	i := 0
	for _, root := range roots {
		root.Walk(func(n *viewdoc.Node) bool {
			old := before[i]
			i++
			if old.id != "" {
				m.ids[old.id] = n.ID
			}
			// A name two originals share means the first, in page order, as a
			// lookup by name finds.
			if _, seen := m.names[old.name]; old.name != "" && !seen {
				m.names[old.name] = n.Name
			}
			return true
		})
	}
	for _, root := range roots {
		root.Walk(func(n *viewdoc.Node) bool {
			for _, key := range nodeReferenceProps[n.Type] {
				value, ok := n.Props[key].(string)
				if !ok {
					continue
				}
				if moved, ok := m.follow(strings.TrimSpace(value), outside); ok {
					n.Props[key] = moved
				}
			}
			return true
		})
	}
	return m
}

// follow is what a reference to target means among the copies: an ID first, then a
// Name. A value that is the ID of a component that was not copied means that one.
func (m copyMapping) follow(target string, outside map[string]bool) (string, bool) {
	if target == "" || outside[target] {
		return "", false
	}
	if id, ok := m.ids[target]; ok {
		return id, id != target
	}
	if name, ok := m.names[target]; ok {
		return name, name != target
	}
	return "", false
}
