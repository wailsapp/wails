package viewgen

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// These make the changes a person or an agent can make to a data object. Each writes
// plain files, so none of them compiles anything: a change is on disk before it
// returns, and what it takes to see it is in the Change.

// Change is what a change to an object did, and what it takes to see it.
type Change struct {
	Object string `json:"object"`
	// Files lists what was written, inside the views folder.
	Files []string `json:"files"`
	// Rebuild says that a running development application cannot show this until it
	// is rebuilt, and Why says why, or why not. wails3 dev rebuilds by itself.
	Rebuild bool   `json:"rebuild"`
	Why     string `json:"why"`
	// Problems lists what the change left wrong elsewhere, such as Go that still uses
	// an old name. The change has been made.
	Problems []string `json:"problems,omitempty"`
	// Restored means the field that was added is one that was removed, with its values.
	Restored bool `json:"restored,omitempty"`
}

const (
	whyFirst = "this is the project's first object, so a running application has no database in it yet. wails3 dev rebuilds by itself; anything else needs a build"
	whyLive  = "a running wails3 dev shows this straight away, on a type made from the file. A build you have already made needs building again, as wails3 build does"
	whyHook  = "%s has %s, and a type made from a file has no methods, so a running wails3 dev does not call it until its rebuild finishes. wails3 dev rebuilds by itself; anything else needs a build"
	whyGo    = "a hook is Go, so it needs a build. wails3 dev rebuilds by itself"
)

// HookNames lists the methods pkg/data calls.
func HookNames() []string { return []string{"BeforeSave", "BeforeDelete"} }

// hooksOf finds the hooks a person wrote for a struct.
func hooksOf(dir, name string) []string {
	files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	var found []string
	for _, path := range files {
		parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			continue
		}
		for _, declaration := range parsed.Decls {
			method, ok := declaration.(*ast.FuncDecl)
			if !ok || method.Recv == nil || len(method.Recv.List) != 1 || !slices.Contains(HookNames(), method.Name.Name) {
				continue
			}
			if pointer, ok := method.Recv.List[0].Type.(*ast.StarExpr); ok {
				if receiver, ok := pointer.X.(*ast.Ident); ok && receiver.Name == name {
					found = append(found, method.Name.Name)
				}
			}
		}
	}
	sort.Strings(found)
	return found
}

// finish syncs after a change and says what it takes to see it.
func finish(dir string, object *dataobject.Object, first bool, change Change) (Change, error) {
	change.Object = object.File
	written, err := Sync(dir)
	change.Files = append(change.Files, written...)
	sort.Strings(change.Files)
	var queries *QueryError
	switch {
	case errors.As(err, &queries):
		change.Problems = queries.Problems
	case err != nil:
		return change, err
	}
	hooks := hooksOf(dir, object.Name)
	switch {
	case change.Rebuild:
	case first:
		change.Rebuild, change.Why = true, whyFirst
	case len(hooks) > 0:
		change.Rebuild, change.Why = true, fmt.Sprintf(whyHook, object.Name, strings.Join(hooks, " and "))
	default:
		change.Why = whyLive
	}
	return change, nil
}

func objectPath(dir, file string) string {
	return filepath.Join(dir, dataobject.Folder, file+dataobject.Extension)
}

func relativeObject(file string) string {
	return filepath.ToSlash(filepath.Join(dataobject.Folder, file+dataobject.Extension))
}

// LoadObject reads one object by the name of its file.
func LoadObject(dir, file string) (*dataobject.Object, error) {
	object, err := readObject(objectPath(dir, file))
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s. wails3 edit data new makes one", ErrNoObject, file)
	}
	return object, err
}

// Objects lists a project's objects.
func Objects(dir string) ([]*dataobject.Object, error) { return readObjects(dir) }

func storeObject(dir string, object *dataobject.Object) error {
	if err := object.Validate(); err != nil {
		return err
	}
	data, err := dataobject.Marshal(object)
	if err != nil {
		return err
	}
	path := objectPath(dir, object.File)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return writeAtomic(path, data)
}

// FieldSpec is a field as a person types it: title, or body:text. A trailing ! makes
// it required.
type FieldSpec struct {
	Name, Type string
	Required   bool
}

// ParseFieldSpec reads name:type.
func ParseFieldSpec(text string) (FieldSpec, error) {
	name, kind, _ := strings.Cut(strings.TrimSpace(text), ":")
	spec := FieldSpec{Name: dataobject.GoName(name), Type: kind}
	spec.Type, spec.Required = strings.CutSuffix(spec.Type, "!")
	if name, required := strings.CutSuffix(spec.Name, "!"); required {
		spec.Name, spec.Required = name, true
	}
	if spec.Type == "" {
		spec.Type = "string"
	}
	if !dataobject.IsGoName(spec.Name) {
		return FieldSpec{}, fmt.Errorf("%q cannot name a field", name)
	}
	if _, known := dataobject.TypeNamed(spec.Type); !known {
		return FieldSpec{}, fmt.Errorf("%q is not a type. Use %s", spec.Type, strings.Join(dataobject.TypeNames(), ", "))
	}
	return spec, nil
}

// NewObject makes a data file, with a string key and the given fields.
func NewObject(dir, file string, fields []FieldSpec) (Change, error) {
	object := dataobject.New(file)
	for _, spec := range fields {
		if spec.Name == "ID" {
			continue
		}
		added, _, err := object.AddField(spec.Name, spec.Type)
		if err != nil {
			return Change{}, err
		}
		if spec.Required {
			field, _ := object.Field(added.Name)
			field.Required = true
		}
	}
	if err := object.Validate(); err != nil {
		return Change{}, err
	}
	if _, err := os.Stat(objectPath(dir, file)); err == nil {
		return Change{}, fmt.Errorf("%s already exists", relativeObject(file))
	}
	existing, err := readObjects(dir)
	if err != nil {
		return Change{}, err
	}
	if err := dataobject.Check(append(existing, object)); err != nil {
		return Change{}, err
	}
	if err := storeObject(dir, object); err != nil {
		return Change{}, err
	}
	return finish(dir, object, len(existing) == 0, Change{Files: []string{relativeObject(file)}})
}

// AddField adds a field to an object. A name that was removed, with the same type,
// comes back with its values, and the Change says so.
func AddField(dir, file string, spec FieldSpec) (Change, error) {
	object, err := LoadObject(dir, file)
	if err != nil {
		return Change{}, err
	}
	added, restored, err := object.AddField(spec.Name, spec.Type)
	if err != nil {
		return Change{}, err
	}
	if spec.Required {
		field, _ := object.Field(added.Name)
		field.Required = true
	}
	if err := storeObject(dir, object); err != nil {
		return Change{}, err
	}
	return finish(dir, object, false, Change{Files: []string{relativeObject(file)}, Restored: restored})
}

// RenameField changes a field's name and keeps its ID, so its column and values stay.
// The views that use it are changed to match. Go that uses the old name is not: it
// stops compiling, or the Change lists it, and that is the point.
func RenameField(dir, file, old, name string) (Change, error) {
	object, err := LoadObject(dir, file)
	if err != nil {
		return Change{}, err
	}
	field, found := object.Field(old)
	if !found {
		return Change{}, fmt.Errorf("%s has no field %s", object.Name, old)
	}
	before := field.Name
	if err := object.RenameField(old, name); err != nil {
		return Change{}, err
	}
	if err := storeObject(dir, object); err != nil {
		return Change{}, err
	}
	views, problems, err := renameInViews(dir, object, dataobject.ViewName(before), dataobject.ViewName(name))
	if err != nil {
		return Change{}, err
	}
	change, err := finish(dir, object, false, Change{Files: append(views, relativeObject(file))})
	change.Problems = append(problems, change.Problems...)
	return change, err
}

// viewUse is where a view uses a field of an object.
type viewUse struct {
	path   string
	data   []byte
	source []string // the sources of the object it has
	others bool     // it also lists rows of something else
}

// viewsUsing lists the views with a data-source on an object.
func viewsUsing(dir string, object *dataobject.Object) ([]viewUse, error) {
	paths, err := filepath.Glob(filepath.Join(dir, viewFileGlob))
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	sources, err := readDataSources(dir, []*dataobject.Object{object})
	if err != nil {
		// A view that names another object is that object's business.
		sources = allSourcesOf(dir, object)
	}
	sources = slices.DeleteFunc(sources, func(source dataSource) bool { return source.object != object.File })
	var uses []viewUse
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		use := viewUse{path: path, data: data}
		rows := map[string]bool{}
		for _, found := range rowsBinding.FindAllSubmatch(data, -1) {
			rows[string(found[1])] = true
		}
		for _, source := range sources {
			if bytes.Contains(data, []byte(`"`+source.name+`.`)) {
				use.source = append(use.source, source.name)
				delete(rows, source.name)
			}
		}
		use.others = len(rows) > 0
		if len(use.source) > 0 {
			uses = append(uses, use)
		}
	}
	return uses, nil
}

// allSourcesOf reads the sources of one object when another object's are wrong.
func allSourcesOf(dir string, object *dataobject.Object) []dataSource {
	objects, err := readObjects(dir)
	if err != nil {
		return nil
	}
	sources, err := readDataSources(dir, objects)
	if err != nil {
		return nil
	}
	return slices.DeleteFunc(sources, func(source dataSource) bool { return source.object != object.File })
}

var (
	rowsBinding = regexp.MustCompile(`"rows"\s*:\s*\{\s*"source"\s*:\s*"([^".]+)\.`)
	orderProp   = regexp.MustCompile(`"order"\s*:\s*"[^"]*"`)
	rowKeyProp  = regexp.MustCompile(`"rowKey"\s*:\s*"[^"]*"`)
)

// renameInViews changes the name a view spells a field with. A view is plain text with
// few ways to name a field, so this is replacement, not parsing. {row.title} does not
// say which list it is in, so a view with lists of something else is left for a person.
func renameInViews(dir string, object *dataobject.Object, old, name string) (changed, problems []string, err error) {
	uses, err := viewsUsing(dir, object)
	if err != nil {
		return nil, nil, err
	}
	for _, use := range uses {
		updated := use.data
		for _, source := range use.source {
			updated = bytes.ReplaceAll(updated, []byte(`"`+source+`.current.`+old+`"`), []byte(`"`+source+`.current.`+name+`"`))
		}
		updated = orderProp.ReplaceAllFunc(updated, func(found []byte) []byte {
			return regexp.MustCompile(`([",-])`+regexp.QuoteMeta(old)+`([",])`).ReplaceAll(found, []byte("${1}"+name+"${2}"))
		})
		rowText := []byte("{row." + old + "}")
		if use.others && bytes.Contains(updated, rowText) {
			problems = append(problems, fmt.Sprintf("%s has %s and lists rows of something else as well, so it was left: change the ones in this object's lists to {row.%s}", filepath.Base(use.path), rowText, name))
		} else {
			updated = bytes.ReplaceAll(updated, rowText, []byte("{row."+name+"}"))
			updated = rowKeyProp.ReplaceAllFunc(updated, func(found []byte) []byte {
				return bytes.ReplaceAll(found, []byte(`"`+old+`"`), []byte(`"`+name+`"`))
			})
		}
		if !bytes.Equal(updated, use.data) {
			if err := writeAtomic(use.path, updated); err != nil {
				return changed, problems, err
			}
			changed = append(changed, filepath.Base(use.path))
		}
	}
	return changed, problems, nil
}

// FieldHasData refuses to remove a field with values in the database. The values would
// stay in their column, but nothing would show them.
type FieldHasData struct {
	Object, Field string
	Records       int
}

func (e *FieldHasData) Error() string {
	held := fmt.Sprintf("%d records of %s have", e.Records, e.Object)
	if e.Records == 1 {
		held = fmt.Sprintf("1 record of %s has", e.Object)
	}
	return fmt.Sprintf("%s a value in %s, so it was not removed. Removing keeps the column and values, and the application stops showing them: pass --force for that, or copy them elsewhere first. wails3 edit data add-field brings the field back with its values", held, e.Field)
}

// FieldUse lists what would stop working if a field went from the views.
func FieldUse(dir string, object *dataobject.Object, field dataobject.Field) ([]string, error) {
	uses, err := viewsUsing(dir, object)
	if err != nil {
		return nil, err
	}
	spelled := dataobject.ViewName(field.Name)
	var found []string
	for _, use := range uses {
		mentioned := bytes.Contains(use.data, []byte("{row."+spelled+"}"))
		for _, source := range use.source {
			mentioned = mentioned || bytes.Contains(use.data, []byte(`"`+source+`.current.`+spelled+`"`))
		}
		if mentioned {
			found = append(found, filepath.Base(use.path))
		}
	}
	return found, nil
}

// RemoveField retires a field: it leaves the struct, and its ID, column and values
// stay. records says how many records hold a value in it, which only the database can
// know, and is not asked for a field no view or record uses.
func RemoveField(dir, file, name string, force bool, records func(table, id string) (int, error)) (Change, error) {
	object, err := LoadObject(dir, file)
	if err != nil {
		return Change{}, err
	}
	field, found := object.Field(name)
	if !found {
		return Change{}, fmt.Errorf("%s has no field %s", object.Name, name)
	}
	if !force {
		used, err := FieldUse(dir, object, *field)
		if err != nil {
			return Change{}, err
		}
		if len(used) > 0 {
			return Change{}, fmt.Errorf("%s uses %s, so it was not removed. Take it out of the view first, or pass --force", strings.Join(used, " and "), field.Name)
		}
		if records != nil {
			count, err := records(object.Table, field.ID)
			if err != nil {
				return Change{}, fmt.Errorf("could not find out what %s holds, so it was not removed: %w. Pass --force to remove it anyway", field.Name, err)
			}
			if count > 0 {
				return Change{}, &FieldHasData{object.Name, field.Name, count}
			}
		}
	}
	if _, err := object.RetireField(name); err != nil {
		return Change{}, err
	}
	if err := storeObject(dir, object); err != nil {
		return Change{}, err
	}
	return finish(dir, object, false, Change{Files: []string{relativeObject(file)}})
}

// AddHook adds a stub for a hook to a file beside the generated struct, which is
// handwritten Go from then on. It is the one change here that needs a build.
func AddHook(dir, file, hook string) (Change, error) {
	object, err := LoadObject(dir, file)
	if err != nil {
		return Change{}, err
	}
	if !slices.Contains(HookNames(), hook) {
		return Change{}, fmt.Errorf("%q is not a hook. Use %s", hook, strings.Join(HookNames(), ", "))
	}
	if slices.Contains(hooksOf(dir, object.Name), hook) {
		return Change{}, fmt.Errorf("%s already has %s", object.Name, hook)
	}
	name := strings.ReplaceAll(file, "-", "_") + ".go"
	path := filepath.Join(dir, name)
	source, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		source, err = []byte("package "+packageIn(dir)+"\n"), nil
	}
	if err != nil {
		return Change{}, err
	}
	if _, err := parser.ParseFile(token.NewFileSet(), path, source, parser.PackageClauseOnly); err != nil {
		return Change{}, fmt.Errorf("%s does not parse, so nothing was written: %w", name, err)
	}
	receiver := strings.ToLower(object.Name[:1])
	what := map[string]string{"BeforeSave": "written, and can change it", "BeforeDelete": "deleted"}[hook]
	stub := fmt.Sprintf("\n// %[1]s runs before a %[2]s is %[3]s. An error stops it, and is what the person sees.\nfunc (%[4]s *%[2]s) %[1]s() error {\n\treturn nil\n}\n", hook, object.Name, what, receiver)
	formatted, err := format.Source(append(source, stub...))
	if err != nil {
		return Change{}, err
	}
	if err := writeAtomic(path, formatted); err != nil {
		return Change{}, err
	}
	return finish(dir, object, false, Change{Files: []string{name}, Rebuild: true, Why: whyGo})
}

// A scaffold is a view for an object, written as a person would write one in JSON.
// Constructor's drops can use the same nodes.
type scaffoldNode struct {
	ID       string          `json:"id"`
	Type     string          `json:"type"`
	Props    map[string]any  `json:"props,omitempty"`
	Style    map[string]any  `json:"style,omitempty"`
	Bindings map[string]bind `json:"bindings,omitempty"`
	Events   map[string]any  `json:"events,omitempty"`
	Children []*scaffoldNode `json:"children,omitempty"`
}

type bind struct {
	Source string `json:"source"`
	Mode   string `json:"mode"`
}

func oneWay(source string) bind { return bind{source, "oneWay"} }
func twoWay(source string) bind { return bind{source, "twoWay"} }

// fieldControl is what edits a field in a form, or nil for a field a form cannot bind.
func fieldControl(source string, field dataobject.Field) *scaffoldNode {
	spelled := dataobject.ViewName(field.Name)
	id, name := "field-"+field.ID, source+".current."+spelled
	label := field.Label
	if label == "" {
		label = field.Name
	}
	switch field.Type {
	case "string", "text":
		props := map[string]any{"label": label}
		kind := "textarea"
		if field.Type == "string" {
			kind = "input"
			if field.Required {
				props["required"] = true // a textarea has no such property yet
			}
		}
		return &scaffoldNode{ID: id, Type: kind, Props: props, Bindings: map[string]bind{"value": twoWay(name)}}
	case "bool":
		return &scaffoldNode{ID: id, Type: "checkbox", Props: map[string]any{"label": label}, Bindings: map[string]bind{"checked": twoWay(name)}}
	case "float64":
		return &scaffoldNode{ID: id, Type: "slider", Props: map[string]any{"label": label}, Bindings: map[string]bind{"value": twoWay(name)}}
	}
	return nil
}

// firstText is the field a row shows.
func firstText(object *dataobject.Object) dataobject.Field {
	for _, field := range object.Fields {
		if !field.Key && (field.Type == "string" || field.Type == "text") {
			return field
		}
	}
	return object.Key()
}

// scaffoldTree is a list of records beside a form for one.
func scaffoldTree(object *dataobject.Object, source string) *scaffoldNode {
	title := dataobject.ViewName(firstText(object).Name)
	key := dataobject.ViewName(object.Key().Name)
	row := &scaffoldNode{ID: "row-title", Type: "text", Props: map[string]any{"text": "{row." + title + "}"}}
	list := &scaffoldNode{ID: "records", Type: "list", Props: map[string]any{"rowKey": key},
		Bindings: map[string]bind{"rows": oneWay(source + ".rows"), "selected": twoWay(source + ".current")},
		Children: []*scaffoldNode{row}}
	header := &scaffoldNode{ID: "records-header", Type: "row", Props: map[string]any{"justify": "between", "padding": "12px"}, Children: []*scaffoldNode{
		{ID: "records-title", Type: "heading", Props: map[string]any{"text": object.Name + "s", "level": 4}},
		{ID: "new-record", Type: "button", Props: map[string]any{"label": "New", "variant": "outline"}, Events: map[string]any{"click": source + ".new"}},
	}}
	sidebar := &scaffoldNode{ID: "records-pane", Type: "column", Props: map[string]any{"gap": "0px"}, Style: map[string]any{"width": "280px"}, Children: []*scaffoldNode{header, list}}
	form := &scaffoldNode{ID: "record", Type: "form", Props: map[string]any{"gap": "12px", "padding": "16px"}, Style: map[string]any{"flex-grow": "1"}, Events: map[string]any{"submit": source + ".save"}}
	for _, field := range object.Fields {
		if control := fieldControl(source, field); control != nil && !field.Key {
			form.Children = append(form.Children, control)
		}
	}
	form.Children = append(form.Children, &scaffoldNode{ID: "record-actions", Type: "row", Props: map[string]any{"gap": "8px"}, Children: []*scaffoldNode{
		{ID: "save-record", Type: "button", Props: map[string]any{"label": "Save", "buttonType": "submit"}},
		{ID: "delete-record", Type: "button", Props: map[string]any{"label": "Delete", "variant": "outline"}, Events: map[string]any{"click": source + ".delete"}},
	}})
	return &scaffoldNode{ID: "content", Type: "page", Props: map[string]any{"padding": "0px", "gap": "0px", "scroll": false}, Children: []*scaffoldNode{
		{ID: "data", Type: dataSourceType, Props: map[string]any{"object": object.File, "name": source}},
		{ID: "split", Type: "row", Props: map[string]any{"gap": "0px", "align": "stretch"}, Style: map[string]any{"flex-grow": "1"}, Children: []*scaffoldNode{sidebar, form}},
	}}
}

// Scaffold writes a view for an object: a list of records beside a form, with New,
// Save and Delete, and no Go. It is a starting point in the same JSON as any view. An
// existing view is replaced only if told to, because that is the only copy of it.
func Scaffold(dir, file, view string, replace bool) (Change, error) {
	object, err := LoadObject(dir, file)
	if err != nil {
		return Change{}, err
	}
	source := strings.ReplaceAll(object.File, "-", "") + "s"
	if view == "" {
		view = source
	}
	if !sourceName.MatchString(view) || strings.ToLower(view) != view {
		return Change{}, fmt.Errorf("views pair with a Go type, so a view is one lowercase word, not %q", view)
	}
	path := filepath.Join(dir, view+viewSuffix)
	if _, err := os.Stat(path); err == nil && !replace {
		return Change{}, fmt.Errorf("%s already exists. Pass --replace to write over it", filepath.Base(path))
	}
	title := upperFirst(view)
	document := map[string]any{"version": 1, "requires": []string{"wails.native-views/1"}, "name": title,
		"theme": map[string]any{"family": "borealis", "mode": "system"},
		"windows": []any{map[string]any{"id": "main", "name": title, "title": title, "width": 860, "height": 560,
			"root": scaffoldTree(object, source)}}}
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(document); err != nil {
		return Change{}, err
	}
	if err := writeAtomic(path, out.Bytes()); err != nil {
		return Change{}, err
	}
	return finish(dir, object, false, Change{Files: []string{filepath.Base(path)}})
}
