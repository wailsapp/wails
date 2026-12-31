package viewgen

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// A field's name in a query is a string, so the compiler cannot say that a rename
// missed it. This is the build step that can: it finds the names in data.Where,
// data.OrderBy, data.Condition and data.Query across a project's Go, and compares them
// with the struct they apply to. An old name fails here, in every build, with what the
// field is called now, rather than when a person first reaches that query.
//
// It reads Go one way, with go/ast, and has no types. A store is known by what it was
// made from and how it is declared. A query it cannot tie to a store is compared with
// every struct, so it fails only on a name no struct has and a data file says is old.

const dataImportPath = "github.com/wailsapp/wails/v3/pkg/data"

// QueryError lists the names a project's queries get wrong. Sync returns it after
// writing what it generates, as a build should stop and nothing else depends on it.
type QueryError struct {
	Problems []string
}

func (e *QueryError) Error() string {
	return "data queries name fields that do not exist:\n  " + strings.Join(e.Problems, "\n  ")
}

// skippedFolders hold no Go of the project's own.
var skippedFolders = map[string]bool{"vendor": true, "node_modules": true, "testdata": true, "frontend": true, "build": true, "bin": true}

// projectGo parses a project's Go, and skips a file that does not parse: the compiler
// has more to say about that than this does.
func projectGo(root string) (map[string]*ast.File, *token.FileSet, error) {
	files := map[string]*ast.File{}
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if path != root && (skippedFolders[entry.Name()] || strings.HasPrefix(entry.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || entry.Name() == GeneratedFile {
			return nil
		}
		if parsed, err := parser.ParseFile(fset, path, nil, 0); err == nil {
			files[path] = parsed
		}
		return nil
	})
	return files, fset, err
}

// storeType finds the struct in data.Store[Note], or data.Open[Note], or views.Note.
func storeType(expression ast.Expr, alias string, functions ...string) string {
	if pointer, ok := expression.(*ast.StarExpr); ok {
		expression = pointer.X
	}
	index, ok := expression.(*ast.IndexExpr)
	if !ok {
		return ""
	}
	selector, ok := index.X.(*ast.SelectorExpr)
	if !ok || !slices.Contains(functions, selector.Sel.Name) {
		return ""
	}
	if pkg, ok := selector.X.(*ast.Ident); !ok || pkg.Name != alias {
		return ""
	}
	switch argument := index.Index.(type) {
	case *ast.Ident:
		return argument.Name
	case *ast.SelectorExpr:
		return argument.Sel.Name
	}
	return ""
}

// dataAlias is what a file calls pkg/data, if it imports it.
func dataAlias(file *ast.File) string {
	for _, spec := range file.Imports {
		if path, _ := strconv.Unquote(spec.Path.Value); path == dataImportPath {
			if spec.Name != nil {
				return spec.Name.Name
			}
			return "data"
		}
	}
	return ""
}

// storesIn finds what each variable and field holding a store holds. Names are not
// scoped here, so one that holds two kinds of store comes back empty, and is compared
// with every struct.
func storesIn(files map[string]*ast.File) map[string]string {
	stores := map[string]string{}
	found := func(name, row string) {
		if row == "" || name == "_" {
			return
		}
		if held, taken := stores[name]; taken && held != row {
			stores[name] = ""
			return
		}
		stores[name] = row
	}
	for _, file := range files {
		alias := dataAlias(file)
		if alias == "" {
			continue
		}
		ast.Inspect(file, func(node ast.Node) bool {
			switch typed := node.(type) {
			case *ast.AssignStmt:
				if len(typed.Rhs) == 1 {
					if call, ok := typed.Rhs[0].(*ast.CallExpr); ok {
						if name := lastName(typed.Lhs[0]); name != "" {
							found(name, storeType(call.Fun, alias, "Open", "OpenTable"))
						}
					}
				}
			case *ast.ValueSpec:
				for i, name := range typed.Names {
					if typed.Type != nil {
						found(name.Name, storeType(typed.Type, alias, "Store"))
					}
					if i < len(typed.Values) {
						if call, ok := typed.Values[i].(*ast.CallExpr); ok {
							found(name.Name, storeType(call.Fun, alias, "Open", "OpenTable"))
						}
					}
				}
			case *ast.Field:
				for _, name := range typed.Names {
					found(name.Name, storeType(typed.Type, alias, "Store"))
				}
			}
			return true
		})
	}
	return stores
}

// lastName is the name a value is reached by: notes, or the notes of m.notes.
func lastName(expression ast.Expr) string {
	switch typed := expression.(type) {
	case *ast.Ident:
		return typed.Name
	case *ast.SelectorExpr:
		return typed.Sel.Name
	}
	return ""
}

// queryName is a field a query names, and where.
type queryName struct {
	name     string
	position token.Pos
	how      string
	row      string // the struct, if the query could be tied to a store
}

func stringValue(expression ast.Expr) (string, bool) {
	literal, ok := expression.(*ast.BasicLit)
	if !ok || literal.Kind != token.STRING {
		return "", false
	}
	text, err := strconv.Unquote(literal.Value)
	return text, err == nil
}

// isDataName reports alias.Name.
func isDataName(expression ast.Expr, alias string, names ...string) (string, bool) {
	selector, ok := expression.(*ast.SelectorExpr)
	if !ok || !slices.Contains(names, selector.Sel.Name) {
		return "", false
	}
	if pkg, ok := selector.X.(*ast.Ident); !ok || pkg.Name != alias {
		return "", false
	}
	return selector.Sel.Name, true
}

// namesInQuery reads the fields named by one expression, whatever a Query it builds
// goes on to. row is the struct, where the call around it says.
func namesInQuery(expression ast.Expr, alias, row string, add func(queryName)) {
	ast.Inspect(expression, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.CallExpr:
			name, ok := isDataName(typed.Fun, alias, "Where", "OrderBy")
			if !ok {
				return true
			}
			switch {
			case name == "Where" && len(typed.Args) > 0:
				if field, ok := stringValue(typed.Args[0]); ok {
					add(queryName{field, typed.Args[0].Pos(), "data.Where", row})
				}
			case name == "OrderBy":
				for _, argument := range typed.Args {
					if field, ok := stringValue(argument); ok {
						add(queryName{strings.TrimPrefix(field, "-"), argument.Pos(), "data.OrderBy", row})
					}
				}
			}
		case *ast.CompositeLit:
			name, ok := isDataName(typed.Type, alias, "Condition", "Query")
			if !ok {
				return true
			}
			for _, element := range typed.Elts {
				pair, ok := element.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				key := lastName(pair.Key)
				switch {
				case name == "Condition" && key == "Field":
					if field, ok := stringValue(pair.Value); ok {
						add(queryName{field, pair.Value.Pos(), "data.Condition", row})
					}
				case name == "Query" && key == "Order":
					if list, ok := pair.Value.(*ast.CompositeLit); ok {
						for _, entry := range list.Elts {
							if field, ok := stringValue(entry); ok {
								add(queryName{strings.TrimPrefix(field, "-"), entry.Pos(), "data.Query", row})
							}
						}
					}
				case name == "Query" && key == "Where":
					// data.Query{Where: []data.Condition{{Field: "Title"}}} leaves the type out.
					if list, ok := pair.Value.(*ast.CompositeLit); ok {
						for _, entry := range list.Elts {
							condition, ok := entry.(*ast.CompositeLit)
							if !ok || condition.Type != nil {
								continue
							}
							for _, part := range condition.Elts {
								if pair, ok := part.(*ast.KeyValueExpr); ok && lastName(pair.Key) == "Field" {
									if field, ok := stringValue(pair.Value); ok {
										add(queryName{field, pair.Value.Pos(), "data.Condition", row})
									}
								}
							}
						}
					}
				}
			}
		}
		return true
	})
}

// queriesIn finds every name a file's queries use. A call on a store ties the names in
// its arguments to the store's struct.
func queriesIn(file *ast.File, stores map[string]string) []queryName {
	alias := dataAlias(file)
	if alias == "" {
		return nil
	}
	var names []queryName
	seen := map[token.Pos]bool{}
	add := func(name queryName) {
		if !seen[name.position] {
			seen[name.position] = true
			names = append(names, name)
		}
	}
	reading := []string{"List", "Rows", "Count"}
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || !slices.Contains(reading, selector.Sel.Name) {
			return true
		}
		row := stores[lastName(selector.X)]
		if row == "" {
			return true
		}
		for _, argument := range call.Args {
			namesInQuery(argument, alias, row, add)
		}
		return true
	})
	ast.Inspect(file, func(node ast.Node) bool {
		if expression, ok := node.(ast.Expr); ok {
			namesInQuery(expression, alias, "", add)
			return false
		}
		return true
	})
	return names
}

// goFieldNames reads the Go names of a struct's fields from what structsIn found.
func goFieldNames(fields []Field) []string {
	names := make([]string, len(fields))
	for i, field := range fields {
		names[i] = field.Go
		if names[i] == "" {
			names[i] = upperFirst(field.Name)
		}
	}
	return names
}

// oldNames maps a name a field used to have to what the object calls it now.
type oldName struct {
	object *dataobject.Object
	now    string
}

// checkQueries compares the names in a project's queries with its structs. An untagged
// struct has no record of its old names outside its database: a name there that it
// does not have is reported, though not what it became.
func checkQueries(root string, objects []*dataobject.Object) error {
	files, fset, err := projectGo(root)
	if err != nil {
		return err
	}
	parsed := make([]*ast.File, 0, len(files))
	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		parsed = append(parsed, files[path])
	}
	structs := structsIn(parsed)
	old := map[string][]oldName{}
	for _, object := range objects {
		if _, ok := structs[object.Name]; !ok {
			structs[object.Name] = fieldsOfObject(object)
		}
		for _, field := range object.Fields {
			for _, was := range field.Was {
				old[was] = append(old[was], oldName{object, field.Name})
			}
		}
	}
	stores := storesIn(files)
	var problems []string
	report := func(name queryName, message string) {
		position := fset.Position(name.position)
		file, err := filepath.Rel(root, position.Filename)
		if err != nil {
			file = position.Filename
		}
		problems = append(problems, fmt.Sprintf("%s:%d: %s names %s: %s", filepath.ToSlash(file), position.Line, name.how, name.name, message))
	}
	for _, path := range paths {
		for _, name := range queriesIn(files[path], stores) {
			if fields, known := structs[name.row]; name.row != "" && known {
				if slices.Contains(goFieldNames(fields), name.name) {
					continue
				}
				renamed := slices.IndexFunc(old[name.name], func(was oldName) bool { return was.object.Name == name.row })
				if renamed >= 0 {
					report(name, fmt.Sprintf("that is an old name, and %s calls it %s now", name.row, old[name.name][renamed].now))
				} else {
					report(name, fmt.Sprintf("%s has no such field", name.row))
				}
				continue
			}
			everywhere := false
			for _, fields := range structs {
				everywhere = everywhere || slices.Contains(goFieldNames(fields), name.name)
			}
			if !everywhere && len(old[name.name]) > 0 {
				report(name, fmt.Sprintf("that is an old name, and %s calls it %s now", old[name.name][0].object.Name, old[name.name][0].now))
			}
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return &QueryError{Problems: problems}
	}
	return nil
}

// projectRoot is the folder a project's Go is under: the one with go.mod, or, if the
// views have none above them, their parent.
func projectRoot(dir string) string {
	absolute, err := filepath.Abs(dir)
	if err != nil {
		return filepath.Dir(dir)
	}
	for current := absolute; ; current = filepath.Dir(current) {
		if _, err := os.Stat(filepath.Join(current, "go.mod")); err == nil {
			return current
		}
		if current == filepath.Dir(current) {
			return filepath.Dir(absolute)
		}
	}
}
