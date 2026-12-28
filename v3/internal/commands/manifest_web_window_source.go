package commands

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
)

const (
	wailsModule        = "github.com/wailsapp/wails/v3"
	applicationPackage = wailsModule + "/pkg/application"
	updaterPackage     = wailsModule + "/pkg/updater"
)

// webWindows is each place where the programs of a package open a web window, read from
// their source. The programs themselves do not say: Wails keeps every method of app.Window
// in them, called or not.
//
// The steps of all Linux packages ask, at the same time, and the source is read once.
func (h *manifestHandler) webWindows(ctx context.Context, spec pipeline.PackageSpec) (found []string, err error) {
	for _, program := range spec.Sources {
		read, _ := h.sources.LoadOrStore(program.Output, sync.OnceValues(func() ([]string, error) {
			return findWebWindows(ctx, h.root, program, h.environment)
		}))
		windows, readErr := read.(func() ([]string, error))()
		found, err = append(found, windows...), errors.Join(err, readErr)
	}
	return found, err
}

// findWebWindows reads the source that a program is compiled from, for the system and with
// the tags it is compiled for: its own packages and those of other modules, but not Wails.
// It downloads nothing. With an error, the source could not be read, or not all of it.
func findWebWindows(ctx context.Context, root string, program pipeline.CompileSpec, overrides []string) ([]string, error) {
	environment, err := nativeCompileEnvironment(program, overrides)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	arguments := []string{"list", "-e", "-deps", "-buildvcs=false", "-json=ImportPath,Dir,Standard,GoFiles,CgoFiles,Imports,Error"}
	if len(program.Tags) > 0 {
		arguments = append(arguments, "-tags", strings.Join(program.Tags, ","))
	}
	list := exec.CommandContext(ctx, "go", append(arguments, executablePackage(program.Package))...)
	list.Dir = root
	list.Env = mergeEnvironment(os.Environ(), append(environment, "GOPROXY=off", "PWD="+root))
	output, err := list.Output()
	if err != nil {
		var failed *exec.ExitError
		if errors.As(err, &failed) && len(failed.Stderr) > 0 {
			err = errors.New(firstLine(string(failed.Stderr)))
		}
		return nil, fmt.Errorf("go list: %w", err)
	}

	search := webWindowSearch{root: root}
	var missing []error
	// Go lists a package after those it imports. One that reaches neither of these opens
	// no window.
	reaches := map[string]bool{applicationPackage: true, updaterPackage: true}
	for packages := json.NewDecoder(bytes.NewReader(output)); ; {
		var listed listedPackage
		if err := packages.Decode(&listed); errors.Is(err, io.EOF) {
			return search.webWindows(), errors.Join(missing...)
		} else if err != nil {
			return search.webWindows(), fmt.Errorf("go list: %w", err)
		}
		files := slices.Concat(listed.GoFiles, listed.CgoFiles)
		inWails := strings.HasPrefix(listed.ImportPath, wailsModule+"/pkg/") || strings.HasPrefix(listed.ImportPath, wailsModule+"/internal/")
		if listed.Error != nil && len(files) == 0 && !inWails {
			missing = append(missing, fmt.Errorf("%s: %s", listed.ImportPath, firstLine(listed.Error.Err)))
		}
		if listed.Standard || !slices.ContainsFunc(listed.Imports, func(name string) bool { return reaches[name] }) {
			continue
		}
		reaches[listed.ImportPath] = true
		if inWails {
			continue
		}
		for _, name := range files {
			source, err := os.ReadFile(filepath.Join(listed.Dir, name))
			if err == nil {
				err = search.read(listed, name, source)
			}
			if err != nil {
				missing = append(missing, err)
			}
		}
	}
}

// listedPackage is what `go list` says about a package.
type listedPackage struct {
	ImportPath, Dir            string
	Standard                   bool
	GoFiles, CgoFiles, Imports []string
	Error                      *struct{ Err string }
}

// webWindowSearch is what the files read so far do about web windows.
type webWindowSearch struct {
	root     string
	opened   []string
	updaters []string // updaters set up with the window that comes with them
	changed  []string // where that window is changed, for updaters set up in another way
	updates  bool     // and something that opens it
}

func (s *webWindowSearch) webWindows() []string {
	switch {
	case !s.updates:
		return s.opened
	case len(s.updaters) == 0:
		return append(s.opened, s.changed...)
	}
	return append(s.opened, s.updaters...)
}

// read adds what a file does. It goes by names, and by what the file imports, so a window
// opened in an unusual way escapes it. What is in a variable, or comes from a function, may
// be anything, nil too, so a window that depends on that counts.
func (s *webWindowSearch) read(from listedPackage, name string, source []byte) error {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, filepath.Join(from.Dir, name), source, parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	place := func(at token.Pos) string {
		shown := path.Join(from.ImportPath, name)
		if inside, err := filepath.Rel(s.root, filepath.Join(from.Dir, name)); err == nil && filepath.IsLocal(inside) {
			shown = filepath.ToSlash(inside)
		}
		return shown + ":" + strconv.Itoa(files.PositionFor(at, false).Line)
	}
	imports := importedPackages{}
	for _, imported := range file.Imports {
		from, err := strconv.Unquote(imported.Path.Value)
		if err != nil {
			return err
		}
		if imported.Name != nil {
			imports[imported.Name.Name] = from
		} else {
			imports[path.Base(from)] = from
		}
	}

	const page = " uses the updater's own window, a web page"
	pageless := imports.pagelessUpdaters(file)
	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.CallExpr:
			called, ok := node.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			options, _ := lastArgument(node).(*ast.CompositeLit)
			if options != nil && !imports.is(options.Type, applicationPackage, "WebviewWindowOptions") {
				options = nil
			}
			manager, _ := called.X.(*ast.SelectorExpr)
			onWindow := manager != nil && manager.Sel.Name == "Window" // app.Window
			switch {
			case imports.is(called, applicationPackage, "NewWindow"),
				called.Sel.Name == "New" && onWindow && len(node.Args) == 0,
				called.Sel.Name == "NewWithOptions" && len(node.Args) == 1 && (onWindow || options != nil):
				native := false
				if options != nil {
					address, ok := field(options, "NativeContent").(*ast.UnaryExpr)
					native = ok && address.Op == token.AND // which is never nil
				}
				if !native {
					s.opened = append(s.opened, place(called.Sel.Pos())+" opens a web window")
				}
			case called.Sel.Name == "CheckAndInstall":
				s.updates = true
			}
		case *ast.CompositeLit:
			switch {
			case imports.updaterConfig(node) != nil:
				if field(node, "CheckInterval") != nil {
					s.updates = true
				}
				if !pageless[node] {
					s.updaters = append(s.updaters, place(node.Pos())+page)
				}
			case imports.is(node.Type, updaterPackage, "BuiltinWindow"):
				s.changed = append(s.changed, place(node.Pos())+page)
			}
		case *ast.ValueSpec:
			if len(node.Values) == 0 && imports.updaterConfig(node.Type) != nil && !pageless[node.Type] {
				s.updaters = append(s.updaters, place(node.Pos())+page)
			}
		case *ast.AssignStmt:
			for i, to := range node.Lhs {
				never := len(node.Lhs) == len(node.Rhs) && zero(node.Rhs[i])
				if set, ok := to.(*ast.SelectorExpr); ok && set.Sel.Name == "CheckInterval" && !never {
					s.updates = true
				}
			}
		}
		return true
	})
	return nil
}

// importedPackages is the packages that a file imports, by the names it has for them.
type importedPackages map[string]string

// is reports whether an expression is a name from a package.
func (imports importedPackages) is(expression ast.Expr, from, name string) bool {
	selector, ok := expression.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != name {
		return false
	}
	on, ok := selector.X.(*ast.Ident)
	return ok && imports[on.Name] == from
}

// updaterConfig is what an updater configuration starts as: its literal, a pointer's too,
// or the type alone.
func (imports importedPackages) updaterConfig(value ast.Expr) ast.Expr {
	if address, ok := value.(*ast.UnaryExpr); ok {
		value = address.X
	}
	named := value
	if literal, ok := value.(*ast.CompositeLit); ok {
		named = literal.Type
	}
	if !imports.is(named, updaterPackage, "Config") {
		return nil
	}
	return value
}

// pagelessUpdaters is the updater configurations that are certain to open no page. Their
// literal says so, or a later statement beside it does, and nothing takes that back, even in
// an if or in a function. Init keeps a copy, so what comes after it is too late.
func (imports importedPackages) pagelessUpdaters(file *ast.File) map[ast.Expr]bool {
	noPage := func(value ast.Expr) bool {
		call, ok := value.(*ast.CallExpr)
		return imports.is(value, updaterPackage, "WindowNone") || ok && imports.is(call.Fun, updaterPackage, "BYOWindow")
	}
	pageless := map[ast.Expr]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		if literal, ok := node.(*ast.CompositeLit); ok && imports.updaterConfig(literal) != nil {
			pageless[literal] = noPage(field(literal, "Window"))
		}
		return true
	})
	ast.Inspect(file, func(node ast.Node) bool {
		block, ok := node.(*ast.BlockStmt)
		if !ok {
			return true
		}
		configured := map[string]ast.Expr{} // by the variable that has it
		withWindow := func(variable ast.Expr) ast.Expr {
			name, ok := strings.CutSuffix(types.ExprString(variable), ".Window")
			if !ok {
				return nil
			}
			return configured[name]
		}
		for _, statement := range block.List {
			variables, values := assigned(statement)
			for i, value := range values {
				if config := imports.updaterConfig(value); config != nil {
					configured[types.ExprString(variables[i])] = config
				} else if config := withWindow(variables[i]); config != nil {
					pageless[config] = noPage(value)
				}
			}
			ast.Inspect(statement, func(node ast.Node) bool {
				switch node := node.(type) {
				case *ast.AssignStmt:
					for i, variable := range node.Lhs {
						if config := withWindow(variable); config != nil && (len(node.Lhs) != len(node.Rhs) || !noPage(node.Rhs[i])) {
							pageless[config] = false
						}
					}
				case *ast.CallExpr:
					if called, ok := node.Fun.(*ast.SelectorExpr); ok && called.Sel.Name == "Init" && len(node.Args) == 1 {
						delete(configured, strings.TrimPrefix(types.ExprString(node.Args[0]), "*"))
					}
				}
				return true
			})
		}
		return true
	})
	return pageless
}

// assigned is the variables that a statement gives a value, and their values: the type, for
// one that is only declared.
func assigned(statement ast.Stmt) (variables, values []ast.Expr) {
	switch statement := statement.(type) {
	case *ast.AssignStmt:
		variables, values = statement.Lhs, statement.Rhs
	case *ast.DeclStmt:
		for _, spec := range statement.Decl.(*ast.GenDecl).Specs {
			if spec, ok := spec.(*ast.ValueSpec); ok {
				for _, name := range spec.Names {
					variables = append(variables, name)
				}
				if values = append(values, spec.Values...); len(spec.Values) == 0 {
					values = append(values, slices.Repeat([]ast.Expr{spec.Type}, len(spec.Names))...)
				}
			}
		}
	}
	if len(variables) != len(values) { // several from one call
		return nil, nil
	}
	return variables, values
}

func lastArgument(call *ast.CallExpr) ast.Expr {
	if len(call.Args) == 0 {
		return nil
	}
	return call.Args[len(call.Args)-1]
}

// field is the value a struct literal gives a field, unless that is nil or 0.
func field(literal *ast.CompositeLit, name string) ast.Expr {
	for _, element := range literal.Elts {
		pair, ok := element.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if key, ok := pair.Key.(*ast.Ident); !ok || key.Name != name {
			continue
		}
		if zero(pair.Value) {
			return nil
		}
		return pair.Value
	}
	return nil
}

// zero reports whether a value is nil or 0, as far as it shows.
func zero(value ast.Expr) bool {
	name, _ := value.(*ast.Ident)
	number, _ := value.(*ast.BasicLit)
	return name != nil && name.Name == "nil" || number != nil && number.Value == "0"
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	return line
}
