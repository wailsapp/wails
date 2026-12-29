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
	fluidWindowPackage = wailsModule + "/pkg/fluidui/window"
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
		if listed.ImportPath == fluidWindowPackage && !slices.Contains(program.Tags, "gtk3") {
			search.fluidUI = true
		}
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
	updaters []string        // updaters set up with a window, which may be the one that comes with them
	changed  []string        // where that window is changed
	pages    []string        // where it gets HTML or CSS
	styled   []styled        // where something does, which may be that window
	windows  map[string]bool // what has the type of that window, by its name
	aliases  []alias         // what has the type of something else
	near     []string        // the packages that speak of it
	updates  []string        // what opens it
	imported bool            // the updater is used at all
	pageless bool            // and set up without a page
	fluidUI  bool            // and has its window drawn, unless that has HTML or CSS
}

func (s *webWindowSearch) webWindows() []string {
	switch {
	case !s.imported || len(s.updates) == 0:
		return s.opened
	case s.fluidUI:
		for more := true; more; { // that can have it from yet another one
			more = false
			for _, a := range s.aliases {
				if s.windows[a.of] && !s.windows[a.name] {
					s.windows[a.name], more = true, true
				}
			}
		}
		for _, set := range s.styled {
			if slices.Contains(s.near, set.from) || s.windows[set.receiver] {
				s.pages = append(s.pages, set.place)
			}
		}
		return append(s.opened, s.pages...)
	case len(s.updaters) > 0:
		return append(s.opened, s.updaters...)
	case len(s.changed) > 0:
		return append(s.opened, s.changed...)
	case s.pageless:
		return s.opened
	}
	return append(s.opened, s.updates...) // it is set up where this does not see how
}

// styled is where a package gives something named receiver HTML or CSS.
type styled struct{ from, receiver, place string }

// alias is something called name that has the type of something else, if it does not say which.
type alias struct{ name, of string }

// read adds what a file does. It goes by names, and by what the file imports, so a window
// opened in an unusual way escapes it.
//
// In doubt a window counts: one too many costs the packages a dependency, one too few ends
// the application. So one that depends on a variable or a function counts, as that may be
// nil, and an updater has no page only if it is made that way. What is set later may come
// too late, or not in every case.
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
		s.imported = s.imported || from == updaterPackage
	}

	const (
		page    = " uses the updater's own window, a web page"
		ownPage = " makes the updater's window a web page with HTML or CSS"
	)
	noPage := func(window ast.Expr) bool {
		call, ok := window.(*ast.CallExpr)
		return imports.is(window, updaterPackage, "WindowNone") || ok && imports.is(call.Fun, updaterPackage, "BYOWindow")
	}
	pageless := map[string]bool{} // the variables with an updater that is made without a page
	configure := func(variable, value ast.Expr) {
		if address, ok := value.(*ast.UnaryExpr); ok {
			value = address.X
		}
		if made, ok := value.(*ast.CompositeLit); ok && imports.is(made.Type, updaterPackage, "Config") && noPage(field(made, "Window")) {
			pageless[types.ExprString(variable)] = true
		}
	}
	// Other packages see a name only if it is exported.
	named := func(expression ast.Expr) string {
		name := lastName(expression)
		if name != "" && !ast.IsExported(name) {
			name = from.ImportPath + "." + name
		}
		return name
	}
	declare := func(variable, as ast.Expr) {
		if s.windows == nil {
			s.windows = map[string]bool{}
		}
		switch name, of := named(variable), named(as); {
		case name == "":
		case isBuiltin(imports, as):
			s.windows[name] = true
		case of != "":
			s.aliases = append(s.aliases, alias{name, of})
		}
	}
	builtin := func(made *ast.CompositeLit) {
		s.changed = append(s.changed, place(made.Pos())+page)
		if field(made, "HTML") != nil || field(made, "CSS") != nil {
			s.pages = append(s.pages, place(made.Pos())+ownPage)
		}
	}
	type write struct{ variable, place string }
	var windows []write // what else is set as the window of a variable
	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.SelectorExpr:
			if imports.is(node, updaterPackage, "BuiltinWindow") {
				s.near = append(s.near, from.ImportPath)
			}
		case *ast.Field:
			for _, name := range node.Names {
				declare(name, node.Type)
			}
		case *ast.FuncDecl:
			declare(node.Name, node.Type)
		case *ast.TypeSpec:
			declare(node.Name, node.Type)
		case *ast.RangeStmt:
			declare(node.Value, node.X)
		case *ast.CallExpr:
			if made, ok := node.Fun.(*ast.Ident); ok && made.Name == "new" && imports.is(lastArgument(node), updaterPackage, "Config") {
				s.updaters = append(s.updaters, place(node.Pos())+page)
			}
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
				s.updates = append(s.updates, place(called.Sel.Pos())+page)
			}
		case *ast.CompositeLit:
			switch {
			case imports.is(node.Type, updaterPackage, "Config"):
				if field(node, "CheckInterval") != nil {
					s.updates = append(s.updates, place(node.Pos())+page)
				}
				if noPage(field(node, "Window")) {
					s.pageless = true
				} else {
					s.updaters = append(s.updaters, place(node.Pos())+page)
				}
			case imports.is(node.Type, updaterPackage, "BuiltinWindow"):
				builtin(node)
			case isBuiltin(imports, node.Type): // a map or a list of them, where each can go without its type
				for _, element := range node.Elts {
					if pair, ok := element.(*ast.KeyValueExpr); ok {
						element = pair.Value
					}
					if made, ok := element.(*ast.CompositeLit); ok && made.Type == nil {
						builtin(made)
					}
				}
			}
		case *ast.ValueSpec:
			if len(node.Values) == 0 && imports.is(node.Type, updaterPackage, "Config") {
				s.updaters = append(s.updaters, place(node.Pos())+page)
			}
			for i, name := range node.Names {
				declare(name, node.Type)
				if len(node.Names) == len(node.Values) {
					configure(name, node.Values[i])
				}
				if i < len(node.Values) { // of several from one call, the first
					declare(name, node.Values[i])
				}
			}
		case *ast.AssignStmt:
			for i, to := range node.Lhs {
				var value ast.Expr // none if one call sets several
				if len(node.Lhs) == len(node.Rhs) {
					value = node.Rhs[i]
				}
				configure(to, value)
				// What is there already, such as a field, has its type from elsewhere.
				if i < len(node.Rhs) && (node.Tok == token.DEFINE || isBuiltin(imports, value)) {
					declare(to, node.Rhs[i])
				}
				set, ok := to.(*ast.SelectorExpr)
				switch {
				case ok && set.Sel.Name == "CheckInterval" && !zero(value):
					s.updates = append(s.updates, place(set.Sel.Pos())+page)
				case ok && set.Sel.Name == "Window" && !noPage(value):
					windows = append(windows, write{types.ExprString(set.X), place(set.Sel.Pos())})
				case ok && (set.Sel.Name == "HTML" || set.Sel.Name == "CSS") && !zero(value):
					s.styled = append(s.styled, styled{from.ImportPath, named(set.X), place(set.Sel.Pos()) + ownPage})
				}
			}
		}
		return true
	})
	for _, set := range windows {
		if pageless[set.variable] {
			s.updaters = append(s.updaters, set.place+page)
		}
	}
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

// isBuiltin reports whether an expression makes the updater's window, or is the type of it, of
// several of them or of a function that returns one.
func isBuiltin(imports importedPackages, expression ast.Expr) bool {
	return imports.is(subject(expression), updaterPackage, "BuiltinWindow")
}

// lastName is what the variable, the field, the function or the type is called that an
// expression comes down to.
func lastName(expression ast.Expr) string {
	switch expression := subject(expression).(type) {
	case *ast.Ident:
		return expression.Name
	case *ast.SelectorExpr:
		return expression.Sel.Name
	}
	return ""
}

// subject is what an expression comes down to, whether it means all of that, a pointer to it or
// one of the things in it.
func subject(expression ast.Expr) ast.Expr {
	switch expression := expression.(type) {
	case *ast.ParenExpr:
		return subject(expression.X)
	case *ast.UnaryExpr:
		return subject(expression.X)
	case *ast.StarExpr:
		return subject(expression.X)
	case *ast.IndexExpr:
		return subject(expression.X)
	case *ast.SliceExpr:
		return subject(expression.X)
	case *ast.TypeAssertExpr:
		return subject(expression.X)
	case *ast.CompositeLit:
		return subject(expression.Type)
	case *ast.MapType:
		return subject(expression.Value)
	case *ast.ArrayType:
		return subject(expression.Elt)
	case *ast.FuncType:
		if expression.Results != nil && len(expression.Results.List) > 0 {
			return subject(expression.Results.List[0].Type)
		}
		return nil
	case *ast.CallExpr:
		if made, ok := expression.Fun.(*ast.Ident); ok && made.Name == "new" {
			return subject(lastArgument(expression))
		}
		return subject(expression.Fun)
	}
	return expression
}

func lastArgument(call *ast.CallExpr) ast.Expr {
	if len(call.Args) == 0 {
		return nil
	}
	return call.Args[len(call.Args)-1]
}

// field is the value a struct literal gives a field, unless that is nil, 0 or "".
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

// zero reports whether a value is nil, 0 or "", as far as it shows.
func zero(value ast.Expr) bool {
	name, _ := value.(*ast.Ident)
	literal, _ := value.(*ast.BasicLit)
	return name != nil && name.Name == "nil" || literal != nil && slices.Contains([]string{"0", `""`, "``"}, literal.Value)
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	return line
}
