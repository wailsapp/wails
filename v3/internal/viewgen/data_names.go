package viewgen

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/expr"
)

// A rename of a field or a computed value follows its name everywhere a project spells
// it, in one change: the views' bindings, {row...} text, columns, sorting, filters,
// formats, highlights, row buttons, stats, charts and data-sources, the expressions in
// any of them, and the rules of the data files that name a field rather than give its
// ID. Expressions are rewritten on their parsed form, so text in quotes and the names
// of functions stay as they are. What reads a field by its ID, as a computed value and
// ${event.id} do, needs nothing, because a rename keeps the ID.
//
// A removal asks the same places what still names the field or value, and is refused
// while anything does.

// The rule actions that name a field of the record they run on, and the one that names
// fields of another object's.
const (
	ruleSet    = "record.set"
	ruleRefuse = "record.refuse"
	ruleCreate = "record.create"
)

// Use is a place a project names a field or a computed value of an object.
type Use struct {
	// File is the view or data file, inside the views folder.
	File string `json:"file"`
	// Node is the view's node, or the data file's computed value or rule.
	Node string `json:"node,omitempty"`
	// Property is the node's property, binding or rule part.
	Property string `json:"property"`
	// Name is the name as it is written there.
	Name string `json:"name"`
}

func (u Use) String() string {
	if u.Node == "" {
		return fmt.Sprintf("%s (%s)", u.File, u.Property)
	}
	return fmt.Sprintf("%s (%s, %s)", u.File, u.Node, u.Property)
}

// usesText lists uses for a message, file by file.
func usesText(uses []Use) string {
	parts := make([]string, len(uses))
	for i, use := range uses {
		parts[i] = use.String()
	}
	return strings.Join(parts, ", ")
}

// usedFiles are the files uses are in, each once.
func usedFiles(uses []Use) []string {
	var files []string
	for _, use := range uses {
		if !slices.Contains(files, use.File) {
			files = append(files, use.File)
		}
	}
	return files
}

// viewFile is a view as inViews reads it: its bytes, the nodes sourcesOf reads, and
// the value viewNames walks. read is the error reading it, and a view whose text does
// not decode has no content or value.
type viewFile struct {
	path    string
	data    []byte
	read    error
	content *viewFileContent
	value   any
}

// readViews reads every view of a project, in order.
func readViews(dir string) ([]viewFile, error) {
	paths, err := viewPaths(dir)
	if err != nil {
		return nil, err
	}
	files := make([]viewFile, len(paths))
	for i, path := range paths {
		files[i].path = path
		files[i].data, files[i].read = os.ReadFile(path)
		if files[i].read != nil {
			continue
		}
		var content viewFileContent
		if json.Unmarshal(files[i].data, &content) == nil {
			files[i].content = &content
		}
		files[i].value, _ = decodeView(files[i].data)
	}
	return files, nil
}

// sourcesOf finds the names of an object's data-sources in every view, by reading the
// views as they are: one that names another object, or names nothing, still says
// which of its data-sources are this object's.
func sourcesOf(files []viewFile, object string) map[string]bool {
	sources := map[string]bool{}
	for _, file := range files {
		if file.content == nil {
			continue
		}
		for _, window := range file.content.Windows {
			if window.Root == nil {
				continue
			}
			window.Root.walk(func(node *viewFileNode) {
				if node.Type != dataSourceType {
					return
				}
				if named, _ := node.Props["object"].(string); named == object {
					name, _ := node.Props["name"].(string)
					sources[cmpOr(name, object+"s")] = true
				}
			})
		}
	}
	return sources
}

func cmpOr(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func viewPaths(dir string) ([]string, error) {
	paths, err := filepath.Glob(filepath.Join(dir, viewFileGlob))
	sort.Strings(paths)
	return paths, err
}

// inViews visits every name the views give an object's fields and computed values,
// and writes what visit returns in place of each one. It returns the views it changed.
func inViews(dir string, object *dataobject.Object, write bool, visit nameVisit) ([]string, error) {
	files, err := readViews(dir)
	if err != nil {
		return nil, err
	}
	return inViewFiles(files, object, write, visit)
}

// inViewFiles is inViews over views already read.
func inViewFiles(files []viewFile, object *dataobject.Object, write bool, visit nameVisit) ([]string, error) {
	sources := sourcesOf(files, object.File)
	var changed []string
	for _, file := range files {
		if file.read != nil {
			return changed, file.read
		}
		if file.value == nil {
			continue
		}
		edits := viewNames(filepath.Base(file.path), file.value, object.File, sources, visit)
		if !write || edits.empty() {
			continue
		}
		updated, err := edits.apply(file.data)
		if err != nil {
			return changed, fmt.Errorf("%s: %w", filepath.Base(file.path), err)
		}
		if string(updated) == string(file.data) {
			continue
		}
		if err := writeAtomic(file.path, updated); err != nil {
			return changed, err
		}
		changed = append(changed, filepath.Base(file.path))
	}
	return changed, nil
}

// ruleAction is what a rule's action says, as far as names go.
type ruleAction struct {
	Type   string         `json:"type"`
	Params map[string]any `json:"params"`
}

// eventField finds ${event.title} and ${event.before.title}.
var eventField = regexp.MustCompile(`\$\{event\.(?:before\.)?([^{}.]+)\}`)

// dataUses lists what an object's own computed values and rules, and the other
// objects' rules that create its records, say about one of its fields.
func dataUses(objects []*dataobject.Object, object *dataobject.Object, field dataobject.Field) []Use {
	var uses []Use
	file := relativeObject(object.File)
	isField := func(name string) bool {
		found, ok := object.Field(name)
		return ok && found.ID == field.ID
	}
	for _, value := range object.Computed {
		if parsed, err := expr.Parse(value.Expr); err == nil {
			for _, use := range parsed.Uses() {
				path := use.Path
				if len(path) == 2 && strings.EqualFold(path[0], "row") {
					path = path[1:]
				}
				if len(use.Totals) == 0 && len(path) == 1 && strings.EqualFold(path[0], field.ID) {
					uses = append(uses, Use{file, "computed " + value.Name, "expr", path[0]})
					break
				}
			}
		}
	}
	mentions := func(text string) bool {
		for _, found := range eventField.FindAllStringSubmatch(text, -1) {
			if strings.EqualFold(found[1], field.ID) {
				return true
			}
		}
		return false
	}
	for _, other := range objects {
		otherFile := relativeObject(other.File)
		for _, rule := range other.Rules {
			node := "rule " + rule.ID
			for i, raw := range rule.Actions {
				var action ruleAction
				if json.Unmarshal(raw, &action) != nil {
					continue
				}
				part := fmt.Sprintf("action %d (%s)", i+1, action.Type)
				if action.Type == ruleCreate {
					if target, _ := action.Params["object"].(string); target == object.File {
						values, _ := action.Params["values"].(map[string]any)
						for _, name := range sortedKeys(values) {
							if isField(name) {
								uses = append(uses, Use{otherFile, node, part + " values", name})
							}
						}
					}
				}
				if other != object {
					continue
				}
				if name, _ := action.Params["field"].(string); name != "" && (action.Type == ruleSet || action.Type == ruleRefuse) && isField(name) {
					uses = append(uses, Use{file, node, part + " field", name})
				}
				if text, _ := action.Params["expr"].(string); text != "" {
					if parsed, err := expr.Parse(text); err == nil && slices.ContainsFunc(parsed.Names(), func(path []string) bool {
						return strings.EqualFold(path[len(path)-1], field.ID) && (len(path) == 1 || strings.EqualFold(path[0], "row"))
					}) {
						uses = append(uses, Use{file, node, part + " expr", field.ID})
					}
				}
				if action.Type != ruleCreate && mentions(string(raw)) {
					uses = append(uses, Use{file, node, part, "${event." + field.ID + "}"})
				} else if action.Type == ruleCreate {
					values, _ := action.Params["values"].(map[string]any)
					for _, value := range values {
						if text, ok := value.(string); ok && mentions(text) {
							uses = append(uses, Use{file, node, part, "${event." + field.ID + "}"})
							break
						}
					}
				}
			}
			if other != object {
				continue
			}
			for i, raw := range rule.Conditions {
				if mentions(string(raw)) {
					uses = append(uses, Use{file, node, fmt.Sprintf("condition %d", i+1), "${event." + field.ID + "}"})
				}
			}
		}
	}
	return uses
}

func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// renameInRules follows fields' renames into the rules that name them rather than give
// their IDs: a set or a refusal of the object's own, and the values of a create of its
// records, in any object. It follows too into the display of a reference to the
// object that names a field by its name. Expressions, a total's among them, read
// a field by its ID, which a rename keeps. Each name is the field it named before
// all the renames, so a chain or a swap of them follows as one. It returns the
// objects it changed, not yet stored.
func renameInRules(objects []*dataobject.Object, object *dataobject.Object, changes []nameChange) []*dataobject.Object {
	var changed []*dataobject.Object
	for _, other := range objects {
		touched := false
		for f := range other.Fields {
			reference := &other.Fields[f]
			if reference.References != object.File {
				continue
			}
			for _, change := range changes {
				if reference.Display != change.from.id && change.from.means(reference.Display) {
					reference.Display = change.spelled(reference.Display)
					touched = true
					break
				}
			}
		}
		for r := range other.Rules {
			for i, raw := range other.Rules[r].Actions {
				var action ruleAction
				if json.Unmarshal(raw, &action) != nil {
					continue
				}
				var edits jsonEdits
				switch {
				case other == object && (action.Type == ruleSet || action.Type == ruleRefuse):
					name, _ := action.Params["field"].(string)
					if change, ok := changeOf(changes, name); ok {
						edits.value(jsonPath{"params", "field"}, change.spelled(name))
					}
				case action.Type == ruleCreate:
					if target, _ := action.Params["object"].(string); target == object.File {
						values, _ := action.Params["values"].(map[string]any)
						for name := range values {
							if change, ok := changeOf(changes, name); ok {
								edits.key(jsonPath{"params", "values"}, name, change.spelled(name))
							}
						}
					}
				}
				if edits.empty() {
					continue
				}
				if updated, err := edits.apply(raw); err == nil {
					other.Rules[r].Actions[i] = updated
					touched = true
				}
			}
		}
		if touched {
			changed = append(changed, other)
		}
	}
	return changed
}

// changeOf is the rename of the thing a name means, among changes.
func changeOf(changes []nameChange, written string) (nameChange, bool) {
	for _, change := range changes {
		if change.from.means(written) {
			return change, true
		}
	}
	return nameChange{}, false
}

// renameNames follows renames of an object's fields and computed values into the
// views, and the fields' into the rules, together: each name is read as what it named
// before them all. The object itself has been renamed and stored. It returns the files
// it wrote, and what it left for a person.
func renameNames(dir string, object *dataobject.Object, renames []objectRename) (files, problems []string, err error) {
	all := make([]nameChange, len(renames))
	var fields []nameChange
	for i, rename := range renames {
		all[i] = rename.change
		if rename.field {
			fields = append(fields, rename.change)
		}
	}
	views, err := inViews(dir, object, true, func(use nameUse, written string) (string, bool) {
		change, ok := changeOf(all, written)
		if !ok {
			return "", false
		}
		renamed := change.spelled(written)
		if use.property == "columns" {
			renamed = change.heading(written)
		}
		switch {
		case use.broken:
			problems = append(problems, fmt.Sprintf("%s's %s in %s does not parse, so %s in it was left: change it to %s", use.file, use.property, use.node, written, renamed))
			return "", false
		case use.loose:
			problems = append(problems, fmt.Sprintf("%s has {row.%s} in %s, which lists no rows of %s that it says, so it was left: if they are %s's, change it to {row.%s}", use.file, written, use.node, object.Name, object.Name, renamed))
			return "", false
		}
		return renamed, renamed != strings.TrimSpace(written)
	})
	if err != nil || len(fields) == 0 {
		return views, problems, err
	}
	objects, err := readEachObject(dir)
	if err != nil {
		return views, problems, err
	}
	at := slices.IndexFunc(objects, func(o *dataobject.Object) bool { return o.File == object.File })
	if at < 0 {
		return views, problems, nil
	}
	objects[at] = object
	files = views
	for _, other := range renameInRules(objects, object, fields) {
		if err := storeObject(dir, other); err != nil {
			return files, problems, err
		}
		if other != object {
			files = append(files, relativeObject(other.File))
		}
	}
	return files, problems, nil
}

// NameInUse refuses to remove a field or a computed value that something still names.
type NameInUse struct {
	Object, Name string
	Uses         []Use
}

func (e *NameInUse) Error() string {
	return fmt.Sprintf("%s is still used by %s, so it was not removed. Take it out of those first, or pass --force", e.Name, usesText(e.Uses))
}

// NameUses lists where a project names a field or a computed value of an object,
// found by its name in Go or in a view, or by its ID: the views, and the data files'
// computed values and rules, the object's own and those that read it through a
// reference.
func NameUses(dir string, object *dataobject.Object, name string) ([]Use, error) {
	if found, ok := object.Field(name); ok {
		return nameUses(dir, object, aName{found.Name, found.ID}, found)
	}
	if at := FindComputed(object, name); at >= 0 {
		return nameUses(dir, object, aName{object.Computed[at].Name, object.Computed[at].ID}, nil)
	}
	return nil, fmt.Errorf("%s has no field or computed value %s", object.Name, name)
}

// nameUses lists where a project names one field, or a computed value when field is
// nil.
func nameUses(dir string, object *dataobject.Object, named aName, field *dataobject.Field) ([]Use, error) {
	return namedIn(object, named, field, func() ([]writtenName, []viewFile, error) {
		files, err := readViews(dir)
		if err != nil {
			return nil, nil, err
		}
		names, err := writtenIn(files, object)
		return names, files, err
	}, func() ([]*dataobject.Object, error) { return readObjects(dir) })
}

// namedIn is nameUses from the names the views write for the object's file, the views
// and the project's data objects, read by the functions given (NameIndex reads them
// once).
func namedIn(object *dataobject.Object, named aName, field *dataobject.Field, written func() ([]writtenName, []viewFile, error), read func() ([]*dataobject.Object, error)) ([]Use, error) {
	names, views, err := written()
	if err != nil {
		return nil, err
	}
	var uses []Use
	for _, w := range names {
		if named.means(w.written) || strings.TrimSpace(w.written) == named.id && w.use.property != "columns" {
			uses = append(uses, Use{w.use.file, w.use.node, w.use.property, strings.TrimSpace(w.written)})
		}
	}
	sortUses(uses)
	objects, err := read()
	if err != nil {
		return uses, err
	}
	objects = slices.Clone(objects)
	if at := slices.IndexFunc(objects, func(o *dataobject.Object) bool { return o.File == object.File }); at >= 0 {
		objects[at] = object
	}
	if field == nil {
		uses = append(uses, referenceUses(objects, object, named.id)...)
		return append(uses, ruleReads(objects, object, named.id, true)...), nil
	}
	uses = append(uses, dataUses(objects, object, *field)...)
	uses = append(uses, referenceUses(objects, object, field.ID)...)
	uses = append(uses, ruleReads(objects, object, field.ID, false)...)
	return append(uses, followUses(views, objects, object, *field)...), nil
}

// followUses lists the data-sources of object that follow another by field without
// saying so, as it is the one reference there is to what they follow. Without it,
// wails3 edit sync cannot make them. One whose followsBy names it is found as the
// views' other names are, and follows its rename.
func followUses(views []viewFile, objects []*dataobject.Object, object *dataobject.Object, field dataobject.Field) []Use {
	if field.References == "" {
		return nil
	}
	var uses []Use
	for _, file := range views {
		if file.content == nil {
			continue
		}
		for _, window := range file.content.Windows {
			if window.Root == nil {
				continue
			}
			var sources []*viewFileNode
			window.Root.walk(func(node *viewFileNode) {
				if node.Type == dataSourceType {
					sources = append(sources, node)
				}
			})
			text := func(node *viewFileNode, key string) string {
				value, _ := node.Props[key].(string)
				return strings.TrimSpace(value)
			}
			for _, source := range sources {
				follows := text(source, "follows")
				if text(source, "object") != object.File || follows == "" {
					continue
				}
				at := slices.IndexFunc(sources, func(other *viewFileNode) bool {
					return other != source && cmpOr(text(other, "name"), text(other, "object")+"s") == follows
				})
				if at < 0 {
					continue
				}
				master := objectNamed(objects, text(sources[at], "object"))
				if master == nil {
					continue
				}
				if text(source, "followsBy") != "" {
					continue
				}
				if followed, err := dataobject.FollowField(object, master, ""); err == nil && followed.ID == field.ID {
					uses = append(uses, Use{filepath.Base(file.path), source.ID, "follows", follows})
				}
			}
		}
	}
	return uses
}

func sortUses(uses []Use) {
	sort.SliceStable(uses, func(i, j int) bool {
		if uses[i].File != uses[j].File {
			return uses[i].File < uses[j].File
		}
		if uses[i].Node != uses[j].Node {
			return uses[i].Node < uses[j].Node
		}
		return uses[i].Property < uses[j].Property
	})
}
