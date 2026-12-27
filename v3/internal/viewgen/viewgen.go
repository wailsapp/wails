// Package viewgen keeps a project's views package in step with its Go source.
//
// A view file pairs with the type of the same name: preferences.view.json pairs
// with type Preferences. Exported fluidui.Property fields of a type a view can bind
// become bindable properties, and exported func() error methods become actions. A
// property of any other type belongs to the Go code alone. From those, Sync writes
// views.manifest.json and the registrations in views_gen.go. Runtime registration
// stays explicit Go, so nothing depends on reflection.
//
// A struct declared beside the views is the truth about its own shape, read one way:
// fluidui.Property[Note] and fluidui.Property[[]Note] are bindable, the manifest lists Note's
// exported fields, and the struct's plain fields can be bound by name, as
// notes.current.title. A method func(n Note) error is an action that takes a row or
// a named property's value. One returning a fluidui.Snapshot is an action from fluidui.With.
//
// The hand-written model imports pkg/fluidui, where Property lives. views_gen.go imports
// pkg/fluidui/view, which is all a registration needs.
//
// This package must not import FluidUI: the wails3 CLI links it.
package viewgen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

const (
	// GeneratedFile is owned by Sync and is replaced on every run.
	GeneratedFile = "views_gen.go"
	// ManifestFile lists every name a view may reference.
	ManifestFile   = "views.manifest.json"
	uiImportPath   = "github.com/wailsapp/wails/v3/pkg/fluidui"
	viewImportPath = "github.com/wailsapp/wails/v3/pkg/fluidui/view"
	viewSuffix     = ".view.json"
	// assetsDirectory holds images. Unlike one beside the views, an image here never
	// changes the generated file.
	assetsDirectory = "assets"
	// keepFile holds a folder open. A go:embed pattern that matches nothing is a
	// compile error, and Git does not keep an empty folder.
	keepFile = ".gitkeep"
)

// dataFolders are embedded whether or not anything is in them yet, which is what
// lets a new component or theme appear without changing views_gen.go. That file
// changing is the only thing that rebuilds a running application: wails3 dev
// watches Go, and the application reads the data itself.
var dataFolders = []string{"components", "themes", assetsDirectory}

// Property is a bindable name.
type Property struct {
	Name string `json:"name"`
	Type string `json:"type"`
	// Fields lists what a struct holds, for {row.title} and for quick-bind.
	Fields []Field `json:"fields,omitempty"`
}

// Field is one exported field of a struct. Name is how a view spells it, and Go is
// the field when that is not just Name with a capital, as ID is to id.
type Field struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Go   string `json:"go,omitempty"`
}

// Manifest is the embedded list of names.
type Manifest struct {
	Version    int        `json:"version"`
	Properties []Property `json:"properties"`
	Actions    []string   `json:"actions"`
	// ActionArgs names what an action is given, by action.
	ActionArgs map[string]string `json:"actionArgs,omitempty"`
	// Snapshots lists the actions that are methods returning a fluidui.Snapshot.
	Snapshots []string `json:"snapshots,omitempty"`
	// Slots lists the methods that give a go-element its fluidui.Element.
	Slots []string `json:"slots,omitempty"`
	// Structs lists the structs beside the views that could be a list's rows, whether
	// or not a property holds one yet.
	Structs []Struct `json:"structs,omitempty"`
	// Objects lists the project's data files.
	Objects []ManifestObject `json:"objects,omitempty"`
	// Sources lists the views' data-source nodes.
	Sources []ManifestSource `json:"sources,omitempty"`
}

// Struct is a record type beside the views.
type Struct struct {
	Name   string  `json:"name"`
	Fields []Field `json:"fields"`
}

// ManifestObject is one data file. Its fields are in Property.Fields of what binds it,
// and in the file itself.
type ManifestObject struct {
	Object string `json:"object"` // the file's name, which a data-source names
	Struct string `json:"struct"`
	Table  string `json:"table"`
	Key    string `json:"key"`
}

// ManifestSource is one data-source, whose names are in Properties and Actions as any
// model's are.
type ManifestSource struct {
	Name   string `json:"name"`
	Object string `json:"object"`
}

type member struct{ name, field string }

// action is a method a view may name. argument is the type of the value it takes,
// and snapshot means it returns a fluidui.Snapshot rather than being the action itself.
type action struct {
	member
	argument string
	snapshot bool
}

type model struct {
	name       string
	properties []member
	kinds      map[string]string
	actions    []action
	slots      []member
	// structs is every struct beside the views, by name.
	structs map[string][]Field
}

// structsIn reads the struct types of a package: the one description of their shape.
func structsIn(parsed []*ast.File) map[string][]Field {
	structs := map[string][]Field{}
	for _, file := range parsed {
		for _, decl := range file.Decls {
			general, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range general.Specs {
				typed, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				structure, ok := typed.Type.(*ast.StructType)
				if !ok {
					continue
				}
				fields := []Field{}
				for _, field := range structure.Fields.List {
					for _, name := range field.Names {
						if name.IsExported() {
							spelled := Field{Name: fieldName(name.Name), Type: types.ExprString(field.Type)}
							if upperFirst(spelled.Name) != name.Name {
								spelled.Go = name.Name
							}
							fields = append(fields, spelled)
						}
					}
				}
				structs[typed.Name.Name] = fields
			}
		}
	}
	return structs
}

func lowerFirst(name string) string {
	first, size := utf8.DecodeRuneInString(name)
	return string(unicode.ToLower(first)) + name[size:]
}

// fieldName is how a view spells a struct field: Title is title, and ID is id, as
// URLPath is urlPath. pkg/fluidui/view spells them the same way.
func fieldName(name string) string {
	runes := []rune(name)
	for i, r := range runes {
		if !unicode.IsUpper(r) {
			break
		}
		if i > 0 && i+1 < len(runes) && unicode.IsLower(runes[i+1]) {
			break
		}
		runes[i] = unicode.ToLower(r)
	}
	return string(runes)
}

func upperFirst(name string) string {
	first, size := utf8.DecodeRuneInString(name)
	return string(unicode.ToUpper(first)) + name[size:]
}

// Analyse finds the models for the view files in dir.
func Analyse(dir string) (string, []*model, error) { return analyse(dir, false) }

// analyse is Analyse, where a project of data files and no views yet can say so.
func analyse(dir string, viewsOptional bool) (string, []*model, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*"+viewSuffix))
	if err != nil {
		return "", nil, err
	}
	if len(files) == 0 && !viewsOptional {
		return "", nil, fmt.Errorf("no *%s files in %s", viewSuffix, dir)
	}
	sort.Strings(files)
	fset := token.NewFileSet()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", nil, err
	}
	var parsed []*ast.File
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || name == GeneratedFile {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, 0)
		if err != nil {
			return "", nil, err
		}
		parsed = append(parsed, file)
	}
	packageName := filepath.Base(dir)
	if len(parsed) > 0 {
		packageName = parsed[0].Name.Name
	}
	models := make([]*model, 0, len(files))
	structs := structsIn(parsed)
	for _, path := range files {
		base := strings.TrimSuffix(filepath.Base(path), viewSuffix)
		m := &model{name: upperFirst(base), kinds: map[string]string{}, structs: structs}
		for _, file := range parsed {
			m.read(file)
		}
		models = append(models, m)
	}
	return packageName, models, nil
}

func (m *model) read(file *ast.File) {
	alias := uiAlias(file)
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				if typed, ok := spec.(*ast.TypeSpec); ok && typed.Name.Name == m.name {
					if structure, ok := typed.Type.(*ast.StructType); ok {
						m.readFields(structure, alias)
					}
				}
			}
		case *ast.FuncDecl:
			if found, ok := m.action(d, alias); ok {
				m.actions = append(m.actions, found)
			} else if m.isSlot(d, alias) {
				m.slots = append(m.slots, member{lowerFirst(d.Name.Name), d.Name.Name})
			}
		}
	}
}

func uiAlias(file *ast.File) string {
	for _, spec := range file.Imports {
		if path, _ := strconv.Unquote(spec.Path.Value); path == uiImportPath {
			if spec.Name != nil {
				return spec.Name.Name
			}
			return "fluidui"
		}
	}
	return ""
}

func (m *model) readFields(structure *ast.StructType, alias string) {
	for _, field := range structure.Fields.List {
		kind := m.propertyKind(field.Type, alias)
		if kind == "" {
			continue
		}
		for _, name := range field.Names {
			if name.IsExported() {
				m.properties = append(m.properties, member{lowerFirst(name.Name), name.Name})
				m.kinds[name.Name] = kind
			}
		}
	}
}

// propertyValue is T of a fluidui.Property[T], or nil for anything else.
func propertyValue(expression ast.Expr, alias string) ast.Expr {
	index, ok := expression.(*ast.IndexExpr)
	if !ok || alias == "" {
		return nil
	}
	selector, ok := index.X.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != "Property" {
		return nil
	}
	if pkg, ok := selector.X.(*ast.Ident); !ok || pkg.Name != alias {
		return nil
	}
	return index.Index
}

func propertyKind(expression ast.Expr, alias string) string {
	switch value := propertyValue(expression, alias).(type) {
	case *ast.Ident:
		if value.Name == "string" || value.Name == "bool" || value.Name == "float64" {
			return value.Name
		}
	case *ast.ArrayType:
		if element, ok := value.Elt.(*ast.Ident); ok && value.Len == nil && element.Name == "string" {
			return "[]string"
		}
	}
	return ""
}

// propertyKind is a property's kind, or a struct's name, or []Note for rows of one.
func (m *model) propertyKind(expression ast.Expr, alias string) string {
	if kind := propertyKind(expression, alias); kind != "" {
		return kind
	}
	switch value := propertyValue(expression, alias).(type) {
	case *ast.Ident:
		if _, known := m.structs[value.Name]; known {
			return value.Name
		}
	case *ast.ArrayType:
		if element, ok := value.Elt.(*ast.Ident); ok && value.Len == nil {
			if _, known := m.structs[element.Name]; known {
				return "[]" + element.Name
			}
		}
	}
	return ""
}

// action reads a method a view can name: func() error, func(T) error for a struct
// beside the views, or func() fluidui.Snapshot.
func (m *model) action(fn *ast.FuncDecl, alias string) (action, bool) {
	found := action{member: member{lowerFirst(fn.Name.Name), fn.Name.Name}}
	if fn.Type.Params == nil {
		return action{}, false
	}
	if isAction(fn, m.name) {
		return found, true
	}
	if fn.Recv == nil || len(fn.Recv.List) != 1 || !fn.Name.IsExported() {
		return action{}, false
	}
	receiver := fn.Recv.List[0].Type
	if pointer, ok := receiver.(*ast.StarExpr); ok {
		receiver = pointer.X
	}
	if ident, ok := receiver.(*ast.Ident); !ok || ident.Name != m.name {
		return action{}, false
	}
	results := fn.Type.Results
	if results == nil || len(results.List) != 1 {
		return action{}, false
	}
	params := fn.Type.Params.List
	if result, ok := results.List[0].Type.(*ast.SelectorExpr); ok {
		pkg, named := result.X.(*ast.Ident)
		found.snapshot = named && pkg.Name == alias && alias != "" && result.Sel.Name == "Snapshot"
		return found, found.snapshot && len(params) == 0
	}
	if result, ok := results.List[0].Type.(*ast.Ident); !ok || result.Name != "error" || len(params) != 1 || len(params[0].Names) > 1 {
		return action{}, false
	}
	found.argument = types.ExprString(params[0].Type)
	_, known := m.structs[found.argument]
	return found, known
}

// isSlot reports a method func() fluidui.Element, which a go-element node can show.
func (m *model) isSlot(fn *ast.FuncDecl, alias string) bool {
	if fn.Recv == nil || len(fn.Recv.List) != 1 || !fn.Name.IsExported() || alias == "" || len(fn.Type.Params.List) > 0 {
		return false
	}
	receiver := fn.Recv.List[0].Type
	if pointer, ok := receiver.(*ast.StarExpr); ok {
		receiver = pointer.X
	}
	if ident, ok := receiver.(*ast.Ident); !ok || ident.Name != m.name {
		return false
	}
	results := fn.Type.Results
	if results == nil || len(results.List) != 1 {
		return false
	}
	result, ok := results.List[0].Type.(*ast.SelectorExpr)
	if !ok || result.Sel.Name != "Element" {
		return false
	}
	pkg, ok := result.X.(*ast.Ident)
	return ok && pkg.Name == alias
}

// plainField reports a field a view can bind by name.
func plainField(kind string) bool {
	return kind == "string" || kind == "bool" || kind == "float64" || kind == "[]string"
}

// boundKind is how a view binds a struct's field of a Go type: as itself, an int as
// a number, and a time as its text. ok is false for a field a view cannot bind.
func boundKind(kind string) (bound string, ok bool) {
	switch {
	case plainField(kind):
		return kind, true
	case kind == "int":
		return "float64", true
	case kind == "time.Time":
		return "string", true
	}
	return "", false
}

// fieldsOf finds the fields of a property's kind, which is Note or []Note.
func (m *model) fieldsOf(kind string) []Field {
	return m.structs[strings.TrimPrefix(kind, "[]")]
}

func isAction(fn *ast.FuncDecl, typeName string) bool {
	if fn.Recv == nil || len(fn.Recv.List) != 1 || !fn.Name.IsExported() {
		return false
	}
	receiver := fn.Recv.List[0].Type
	if pointer, ok := receiver.(*ast.StarExpr); ok {
		receiver = pointer.X
	}
	if ident, ok := receiver.(*ast.Ident); !ok || ident.Name != typeName {
		return false
	}
	if fn.Type.Params != nil && len(fn.Type.Params.List) > 0 {
		return false
	}
	results := fn.Type.Results
	if results == nil || len(results.List) != 1 {
		return false
	}
	result, ok := results.List[0].Type.(*ast.Ident)
	return ok && result.Name == "error"
}

// EnsureFolders gives dir the folders the generated file embeds. wails3 init calls
// it because a template cannot carry a dotfile, and Sync because a project may
// predate them or have lost one.
func EnsureFolders(dir string) error {
	for _, folder := range dataFolders {
		path := filepath.Join(dir, folder)
		if err := os.MkdirAll(path, 0o755); err != nil {
			return err
		}
		keep, err := os.OpenFile(filepath.Join(path, keepFile), os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		if err := keep.Close(); err != nil {
			return err
		}
	}
	return nil
}

// assetPatterns finds images beside the views, which image components load from
// the embedded files. A go:embed wildcard must match something and there is no
// file to hold it open with, so the first image of a type changes the generated
// file. An image in the assets folder does not.
func assetPatterns(dir string) []string {
	var patterns []string
	for _, pattern := range []string{"*.png", "*.jpg", "*.jpeg", "*.gif"} {
		if found, _ := filepath.Glob(filepath.Join(dir, pattern)); len(found) > 0 {
			patterns = append(patterns, pattern)
		}
	}
	return patterns
}

// Sync analyses dir and rewrites the generated files if they changed. It returns
// the names of the files it wrote.
func Sync(dir string) ([]string, error) {
	plan, err := loadPlan(dir)
	if err != nil {
		return nil, err
	}
	if err := EnsureFolders(dir); err != nil {
		return nil, err
	}
	written, err := writeObjects(dir, plan.objects)
	if err != nil {
		return written, err
	}
	packageName, models, err := analyse(dir, len(plan.objects) > 0)
	if err != nil {
		return written, err
	}
	fromData, err := sourceModels(&plan, models)
	if err != nil {
		return written, err
	}
	embeds := embedPatterns(dir)
	if len(plan.objects) > 0 {
		// The first object changes this file anyway, so an empty folder needs no holding open.
		embeds += " all:" + dataobject.Folder
	}
	source, err := generateProject(packageName, models, embeds, plan)
	if err != nil {
		return written, err
	}
	manifest, err := manifestFor(append(models, fromData...), plan)
	if err != nil {
		return written, err
	}
	for name, data := range map[string][]byte{GeneratedFile: source, ManifestFile: manifest} {
		path := filepath.Join(dir, name)
		// A checkout that ends lines with CRLF (git's autocrlf on Windows) holds the same file.
		if current, err := os.ReadFile(path); err == nil && bytes.Equal(bytes.ReplaceAll(current, []byte("\r\n"), []byte("\n")), data) {
			continue
		}
		if err := writeAtomic(path, data); err != nil {
			return written, err
		}
		written = append(written, name)
	}
	sort.Strings(written)
	return written, checkQueries(projectRoot(dir), plan.objects)
}

func manifestFor(models []*model, plan dataPlan) ([]byte, error) {
	manifest := Manifest{Version: 1, Properties: []Property{}, Actions: []string{}}
	for _, object := range plan.objects {
		manifest.Objects = append(manifest.Objects, ManifestObject{object.File, object.Name, object.Table, fieldName(object.Key().Name)})
	}
	for _, source := range plan.sources {
		manifest.Sources = append(manifest.Sources, ManifestSource{source.name, source.object})
		for _, object := range plan.objects {
			if object.File != source.object {
				continue
			}
			for _, field := range object.Fields {
				if len(field.Choices) > 0 {
					manifest.Properties = append(manifest.Properties, Property{Name: source.name + ".choices." + fieldName(field.Name), Type: "[]string"})
				}
			}
		}
	}
	for _, m := range models {
		prefix := lowerFirst(m.name) + "."
		for _, property := range m.properties {
			kind := m.kinds[property.field]
			manifest.Properties = append(manifest.Properties, Property{prefix + property.name, kind, m.fieldsOf(kind)})
			if strings.HasPrefix(kind, "[]") {
				continue
			}
			for _, field := range m.fieldsOf(kind) {
				if bound, ok := boundKind(field.Type); ok {
					manifest.Properties = append(manifest.Properties, Property{Name: prefix + property.name + "." + field.Name, Type: bound})
				}
			}
		}
		for _, action := range m.actions {
			manifest.Actions = append(manifest.Actions, prefix+action.name)
			if action.snapshot {
				manifest.Snapshots = append(manifest.Snapshots, prefix+action.name)
			}
			if action.argument != "" {
				if manifest.ActionArgs == nil {
					manifest.ActionArgs = map[string]string{}
				}
				manifest.ActionArgs[prefix+action.name] = action.argument
			}
		}
		for _, slot := range m.slots {
			manifest.Slots = append(manifest.Slots, prefix+slot.name)
		}
	}
	sort.Slice(manifest.Properties, func(i, j int) bool { return manifest.Properties[i].Name < manifest.Properties[j].Name })
	sort.Strings(manifest.Actions)
	sort.Strings(manifest.Snapshots)
	manifest.Structs = recordsOf(models)
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// recordsOf lists the exported structs that could be a row: not a view's model, and
// nothing holding properties of its own.
func recordsOf(models []*model) []Struct {
	if len(models) == 0 {
		return nil
	}
	var records []Struct
	for name, fields := range models[0].structs {
		record := token.IsExported(name)
		for _, m := range models {
			record = record && m.name != name
		}
		for _, field := range fields {
			record = record && !strings.Contains(field.Type, "Property[")
		}
		if record {
			records = append(records, Struct{name, fields})
		}
	}
	sort.Slice(records, func(i, j int) bool { return records[i].Name < records[j].Name })
	return records
}

// embedPatterns lists what a built application carries. The all: form keeps the
// folders' dotfiles, which is how an empty one satisfies go:embed.
func embedPatterns(dir string) string {
	patterns := []string{"*" + viewSuffix, ManifestFile}
	for _, folder := range dataFolders {
		patterns = append(patterns, "all:"+folder)
	}
	return strings.Join(append(patterns, assetPatterns(dir)...), " ")
}

func generate(packageName string, models []*model, embeds string) ([]byte, error) {
	return generateProject(packageName, models, embeds, dataPlan{})
}

// generateProject writes views_gen.go. A project with no data file does not import
// datasource, which is what keeps SQLite out of an application that does not use it.
func generateProject(packageName string, models []*model, embeds string, plan dataPlan) ([]byte, error) {
	var b bytes.Buffer
	fmt.Fprintf(&b, "// Cynhyrchwyd y ffeil hon yn awtomatig. PEIDIWCH Â MODIWL\n// Code generated by wails3 edit sync. DO NOT EDIT.\n\npackage %s\n\n", packageName)
	fmt.Fprintf(&b, "import (\n\t\"embed\"\n\n\t%q\n", viewImportPath)
	if len(plan.objects) > 0 {
		fmt.Fprintf(&b, "\t%q\n", dataSourceImport)
	}
	b.WriteString(")\n\n")
	fmt.Fprintf(&b, "// Files holds the view, component and theme files, their images and the manifest.\n//\n//go:embed %s\nvar Files embed.FS\n\n", embeds)
	b.WriteString("// Register names the state and actions that views may reference. Pass the models\n// the application holds; any it leaves out start empty, so adding a view never\n// stops the application compiling.\nfunc Register(b *view.Bindings, models ...any) {\n")
	writeRegistrations(&b, plan)
	for _, m := range models {
		if len(m.properties) == 0 && len(m.actions) == 0 && len(m.slots) == 0 {
			continue
		}
		receiver := lowerFirst(m.name)
		fmt.Fprintf(&b, "\t%s := modelOf[%s](models)\n", receiver, m.name)
		for _, property := range m.properties {
			kind := m.kinds[property.field]
			bind := "Bind"
			switch {
			case len(m.fieldsOf(kind)) > 0 || m.structs[strings.TrimPrefix(kind, "[]")] != nil:
				bind = "BindStruct"
				if strings.HasPrefix(kind, "[]") {
					bind = "BindRows"
				}
			}
			fmt.Fprintf(&b, "\tview.%s(b, %q, &%s.%s)\n", bind, receiver+"."+property.name, receiver, property.field)
		}
		for _, action := range m.actions {
			name := receiver + "." + action.name
			switch {
			case action.snapshot:
				fmt.Fprintf(&b, "\tb.ActionWith(%q, %s.%s())\n", name, receiver, action.field)
			case action.argument != "":
				fmt.Fprintf(&b, "\tview.ActionOf(b, %q, %s.%s)\n", name, receiver, action.field)
			default:
				fmt.Fprintf(&b, "\tb.Action(%q, %s.%s)\n", name, receiver, action.field)
			}
		}
		for _, slot := range m.slots {
			fmt.Fprintf(&b, "\tb.Slot(%q, %s.%s)\n", receiver+"."+slot.name, receiver, slot.field)
		}
	}
	b.WriteString("}\n\n")
	b.WriteString("func modelOf[T any](models []any) *T {\n\tfor _, model := range models {\n\t\tif typed, ok := model.(*T); ok {\n\t\t\treturn typed\n\t\t}\n\t}\n\treturn new(T)\n}\n")
	return format.Source(b.Bytes())
}

func writeAtomic(path string, data []byte) error {
	temp, err := os.CreateTemp(filepath.Dir(path), ".viewgen-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(temp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}
