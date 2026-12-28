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
	updates  bool     // and something that opens it
}

func (s *webWindowSearch) webWindows() []string {
	if s.updates {
		return append(s.opened, s.updaters...)
	}
	return s.opened
}

// read adds what a file does. It goes by names, and by what the file imports, so a window
// opened in an unusual way escapes it. One whose options are in a variable counts, though
// what they give it may be native content.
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
	imports := map[string]string{} // by the name the file has for the package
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
	is := func(expression ast.Expr, from, name string) bool {
		selector, ok := expression.(*ast.SelectorExpr)
		if !ok || selector.Sel.Name != name {
			return false
		}
		on, ok := selector.X.(*ast.Ident)
		return ok && imports[on.Name] == from
	}

	// updaterConfig is the literal of an updater configuration, or of a pointer to one.
	updaterConfig := func(expression ast.Expr) *ast.CompositeLit {
		if address, ok := expression.(*ast.UnaryExpr); ok {
			expression = address.X
		}
		if literal, ok := expression.(*ast.CompositeLit); ok && is(literal.Type, updaterPackage, "Config") {
			return literal
		}
		return nil
	}
	// A configuration has another window only if one is certain to be set: in a later
	// statement beside it, and not in an if, say, or in another function. Init keeps a
	// copy, so after it is too late.
	ownWindow := map[*ast.CompositeLit]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.BlockStmt:
			configured := map[string]*ast.CompositeLit{} // by the variable that has it
			for _, statement := range node.List {
				variables, values := assigned(statement)
				for i, value := range values {
					variable := types.ExprString(variables[i])
					if literal := updaterConfig(value); literal != nil {
						configured[variable] = literal
						continue
					}
					if call, ok := value.(*ast.CallExpr); ok {
						value = call.Fun
					}
					config, sets := strings.CutSuffix(variable, ".Window")
					if literal := configured[config]; sets && literal != nil {
						ownWindow[literal] = is(value, updaterPackage, "WindowNone") || is(value, updaterPackage, "BYOWindow")
					}
				}
				ast.Inspect(statement, func(node ast.Node) bool {
					call, ok := node.(*ast.CallExpr)
					if !ok || len(configured) == 0 {
						return len(configured) > 0
					}
					if called, ok := call.Fun.(*ast.SelectorExpr); ok && called.Sel.Name == "Init" && len(call.Args) == 1 {
						delete(configured, strings.TrimPrefix(types.ExprString(call.Args[0]), "*"))
					}
					return true
				})
			}
		case *ast.CallExpr:
			called, ok := node.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			options, _ := lastArgument(node).(*ast.CompositeLit)
			if options != nil && !is(options.Type, applicationPackage, "WebviewWindowOptions") {
				options = nil
			}
			manager, _ := called.X.(*ast.SelectorExpr)
			onWindow := manager != nil && manager.Sel.Name == "Window" // app.Window
			switch {
			case is(called, applicationPackage, "NewWindow"),
				called.Sel.Name == "New" && onWindow && len(node.Args) == 0,
				called.Sel.Name == "NewWithOptions" && len(node.Args) == 1 && (onWindow || options != nil):
				if options == nil || field(options, "NativeContent") == nil {
					s.opened = append(s.opened, place(called.Sel.Pos())+" opens a web window")
				}
			case called.Sel.Name == "CheckAndInstall":
				s.updates = true
			}
		case *ast.CompositeLit:
			config := updaterConfig(node) != nil
			if config && field(node, "CheckInterval") != nil {
				s.updates = true
			}
			if config && field(node, "Window") == nil && !ownWindow[node] || is(node.Type, updaterPackage, "BuiltinWindow") {
				s.updaters = append(s.updaters, place(node.Pos())+" uses the updater's own window, a web page")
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

// assigned is the variables that a statement gives a value, and their values.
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
				values = append(values, spec.Values...)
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
