package commands

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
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

// windowNames is what of Wails has to do with web windows: a function, a variable, or a type
// and one of its fields or methods.
var windowNames = map[string][]string{
	applicationPackage: {"NewWindow", "WindowManager.New", "WindowManager.NewWithOptions", "WebviewWindowOptions.NativeContent"},
	updaterPackage: {"WindowNone", "BYOWindow", "Config.Window", "Config.CheckInterval",
		"Updater.CheckAndInstall", "BuiltinWindow.HTML", "BuiltinWindow.CSS"},
}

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
// It downloads nothing, and needs no C compiler. With an error, the source could not be read,
// or not all of it.
func findWebWindows(ctx context.Context, root string, program pipeline.CompileSpec, overrides []string) ([]string, error) {
	packages, err := listPackages(ctx, root, program, overrides)
	if err != nil {
		return nil, err
	}
	search := newWebWindowSearch(root)
	search.parse(packages)
	var missing []error
	for _, listed := range packages {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if listed.Error != nil && len(listed.GoFiles)+len(listed.CgoFiles) == 0 {
			missing = append(missing, fmt.Errorf("%s: %s", listed.ImportPath, firstLine(listed.Error.Err)))
		}
		if listed.read {
			missing = append(missing, listed.broken...)
		}
		// What is missing gives more errors, which say no more.
		if err := search.check(listed); len(missing) == 0 && err != nil {
			missing = append(missing, err)
		}
		if listed.ImportPath == fluidWindowPackage && !slices.Contains(program.Tags, "gtk3") {
			search.fluidUI = true
		}
	}
	return search.webWindows(), errors.Join(missing...)
}

// listedPackage is what `go list` says about a package.
type listedPackage struct {
	ImportPath, Dir            string
	GoFiles, CgoFiles, Imports []string
	ImportMap                  map[string]string // the packages that it knows by another path
	Error                      *struct{ Err string }

	read   bool // whether it can open a window
	files  []*ast.File
	broken []error // why others are not among them
}

// listPackages is all packages of a program, each after those it imports.
func listPackages(ctx context.Context, root string, program pipeline.CompileSpec, overrides []string) (packages []*listedPackage, err error) {
	environment, err := nativeCompileEnvironment(program, overrides)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	arguments := []string{"list", "-e", "-deps", "-buildvcs=false", "-json=ImportPath,Dir,GoFiles,CgoFiles,Imports,ImportMap,Error"}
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

	// One that reaches neither of these opens no window.
	reaches := map[string]bool{applicationPackage: true, updaterPackage: true}
	for all := json.NewDecoder(bytes.NewReader(output)); ; {
		listed := &listedPackage{}
		if err := all.Decode(listed); errors.Is(err, io.EOF) {
			return packages, nil
		} else if err != nil {
			return nil, fmt.Errorf("go list: %w", err)
		}
		if slices.ContainsFunc(listed.Imports, func(name string) bool { return reaches[name] }) {
			reaches[listed.ImportPath] = true
			listed.read = !strings.HasPrefix(listed.ImportPath, wailsModule+"/pkg/") && !strings.HasPrefix(listed.ImportPath, wailsModule+"/internal/")
		}
		packages = append(packages, listed)
	}
}

// webWindowSearch checks the types of a program's packages, and has what they do about web
// windows.
type webWindowSearch struct {
	root     string
	files    *token.FileSet
	packages map[string]*types.Package // those that are checked
	wails    map[types.Object]string   // what windowNames says, as the type checker has it
	config   *types.Struct             // and what the updater is set up with

	opened   []string
	updaters []string // updaters set up with a window, which may be the one that comes with them
	pages    []string // where that window gets HTML or CSS
	updates  []string // what opens it
	pageless bool     // an updater is set up without a page
	fluidUI  bool     // and has its window drawn, unless that has HTML or CSS
}

func newWebWindowSearch(root string) *webWindowSearch {
	return &webWindowSearch{
		root: root, files: token.NewFileSet(),
		packages: map[string]*types.Package{"unsafe": types.Unsafe}, wails: map[types.Object]string{},
	}
}

func (s *webWindowSearch) webWindows() []string {
	switch {
	case len(s.updates) == 0:
		return s.opened
	case s.fluidUI:
		return append(s.opened, s.pages...)
	case len(s.updaters) > 0:
		return append(s.opened, s.updaters...)
	case s.pageless:
		return s.opened
	}
	return append(s.opened, s.updates...) // it is set up where this does not see how
}

// parse reads the files of all packages. Of one that opens no window only the declarations
// count, so it drops the rest, which is most of a program.
func (s *webWindowSearch) parse(packages []*listedPackage) {
	var parsing sync.WaitGroup
	free := make(chan struct{}, runtime.GOMAXPROCS(0))
	for _, listed := range packages {
		parsing.Go(func() {
			free <- struct{}{}
			defer func() { <-free }()
			for _, name := range slices.Concat(listed.GoFiles, listed.CgoFiles) {
				file, err := parser.ParseFile(s.files, filepath.Join(listed.Dir, name), nil, parser.SkipObjectResolution)
				if err != nil {
					listed.broken = append(listed.broken, err)
					continue
				}
				for _, declared := range file.Decls {
					if function, ok := declared.(*ast.FuncDecl); ok && !listed.read {
						function.Body = nil
					}
				}
				listed.files = append(listed.files, file)
			}
		})
	}
	parsing.Wait()
}

// check adds a package, after those it imports, and reads it if it can open a window. The
// error is what in it makes no sense, if there is no C. A program that compiles has nothing like it.
func (s *webWindowSearch) check(listed *listedPackage) (wrong error) {
	if len(listed.files) == 0 || s.packages[listed.ImportPath] != nil {
		return nil
	}
	config := types.Config{
		Importer: importedPackages{s.packages, listed.ImportMap}, FakeImportC: true, IgnoreFuncBodies: !listed.read,
		Error: func(err error) { // what comes from C is not known here, and looks wrong where it is used
			if wrong == nil && listed.read && len(listed.CgoFiles) == 0 {
				wrong = err
			}
		},
	}
	info := &types.Info{}
	if listed.read {
		info.Types, info.Uses = map[ast.Expr]types.TypeAndValue{}, map[*ast.Ident]types.Object{}
	}
	checked, _ := config.Check(listed.ImportPath, s.files, listed.files, info)
	s.packages[listed.ImportPath] = checked

	for _, name := range windowNames[listed.ImportPath] { // some are not in every version of Wails
		owner, member, inside := strings.Cut(name, ".")
		object := checked.Scope().Lookup(owner)
		if object == nil {
			continue
		}
		if owner == "Config" {
			s.config, _ = object.Type().Underlying().(*types.Struct)
		}
		if inside {
			object, _, _ = types.LookupFieldOrMethod(object.Type(), true, checked, member)
		}
		if object != nil {
			s.wails[object] = name
		}
	}
	if listed.read {
		s.read(listed, info)
	}
	listed.files = nil
	return wrong
}

// importedPackages is where the type checker finds what a package imports.
type importedPackages struct {
	checked map[string]*types.Package
	paths   map[string]string
}

func (p importedPackages) Import(name string) (*types.Package, error) {
	if other := p.paths[name]; other != "" {
		name = other
	}
	if found := p.checked[name]; found != nil {
		return found, nil
	}
	return nil, errors.New("it is missing")
}

// read adds what a package does. It goes by what a name in the source stands for, whatever
// that is called there and however the source comes by it.
//
// In doubt a window counts: one too many costs the packages a dependency, one too few ends
// the application. So one that depends on a variable or a function counts, as that may be
// nil, and an updater has no page only if it is made that way. What is set later may come
// too late, or not in every case.
func (s *webWindowSearch) read(from *listedPackage, info *types.Info) {
	place := func(at token.Pos) string {
		position := s.files.PositionFor(at, false)
		shown := path.Join(from.ImportPath, filepath.Base(position.Filename))
		if inside, err := filepath.Rel(s.root, position.Filename); err == nil && filepath.IsLocal(inside) {
			shown = filepath.ToSlash(inside)
		}
		return shown + ":" + strconv.Itoa(position.Line)
	}
	const (
		page    = " uses the updater's own window, a web page"
		ownPage = " makes the updater's window a web page with HTML or CSS"
	)

	// named is the identifier at the end of an expression, and means what it is of windowNames.
	named := func(expression ast.Expr) *ast.Ident {
		expression = ast.Unparen(expression)
		if selector, ok := expression.(*ast.SelectorExpr); ok {
			return selector.Sel
		}
		name, _ := expression.(*ast.Ident)
		return name
	}
	means := func(expression ast.Expr) string {
		object := info.Uses[named(expression)]
		if name := s.wails[object]; name != "" {
			return name
		}
		// An interface can have the same method, and then what is behind it can be from Wails.
		if method, ok := object.(*types.Func); ok && inInterface(method) {
			for of, name := range s.wails {
				if like, ok := of.(*types.Func); ok && like.Signature().Recv() != nil && like.Name() == method.Name() && types.Identical(like.Signature(), method.Signature()) {
					return name
				}
			}
		}
		return ""
	}
	// zero reports whether a value is always nil, 0 or "".
	zero := func(value ast.Expr) bool {
		is := info.Types[value]
		switch {
		case is.Value == nil:
			return is.IsNil()
		case is.Value.Kind() == constant.String:
			return constant.StringVal(is.Value) == ""
		}
		return is.Value.Kind() == constant.Int && constant.Sign(is.Value) == 0
	}
	// given is what a struct literal has for the fields in windowNames, but not nil, 0 or "".
	given := func(literal *ast.CompositeLit) map[string]ast.Expr {
		fields := structOf(info.TypeOf(literal))
		if fields == nil {
			return nil
		}
		all := map[string]ast.Expr{}
		for i, value := range literal.Elts {
			name := ""
			if pair, ok := value.(*ast.KeyValueExpr); ok {
				name, value = means(pair.Key), pair.Value
			} else if i < fields.NumFields() {
				name = s.wails[fields.Field(i)]
			}
			if name != "" && !zero(value) {
				all[name] = value
			}
		}
		return all
	}
	noPage := func(window ast.Expr) bool {
		call, ok := ast.Unparen(window).(*ast.CallExpr)
		return means(window) == "WindowNone" || ok && means(call.Fun) == "BYOWindow"
	}
	// set is for a variable that gets a value. It is nil if that can be any.
	set := func(variable, value ast.Expr) {
		switch means(variable) {
		case "Config.CheckInterval":
			if !zero(value) {
				s.updates = append(s.updates, place(named(variable).Pos())+page)
			}
		case "Config.Window":
			if !noPage(value) {
				s.updaters = append(s.updaters, place(named(variable).Pos())+page)
			}
		case "BuiltinWindow.HTML", "BuiltinWindow.CSS":
			if !zero(value) {
				s.pages = append(s.pages, place(named(variable).Pos())+ownPage)
			}
		}
	}
	isConfig := func(expression ast.Expr) bool {
		is := info.Types[expression]
		return is.IsType() && is.Type.Underlying() == types.Type(s.config)
	}

	native := map[*ast.Ident]bool{} // what is called for a window that has other content than a page
	see := func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.Ident:
			switch means(node) {
			case "NewWindow", "WindowManager.New", "WindowManager.NewWithOptions":
				if !native[node] {
					s.opened = append(s.opened, place(node.Pos())+" opens a web window")
				}
			case "Updater.CheckAndInstall":
				s.updates = append(s.updates, place(node.Pos())+page)
			}
		case *ast.CallExpr:
			if len(node.Args) != 1 {
				return true
			}
			if options, ok := ast.Unparen(node.Args[0]).(*ast.CompositeLit); ok {
				content, ok := given(options)["WebviewWindowOptions.NativeContent"].(*ast.UnaryExpr)
				native[named(node.Fun)] = ok && content.Op == token.AND // which is never nil
			}
			if info.Types[node.Fun].IsBuiltin() && isConfig(node.Args[0]) { // new
				s.updaters = append(s.updaters, place(node.Pos())+page)
			}
		case *ast.CompositeLit:
			fields := given(node)
			if fields["BuiltinWindow.HTML"] != nil || fields["BuiltinWindow.CSS"] != nil {
				s.pages = append(s.pages, place(node.Pos())+ownPage)
			}
			if made := structOf(info.TypeOf(node)); made == nil || made != s.config {
				return true
			}
			if fields["Config.CheckInterval"] != nil {
				s.updates = append(s.updates, place(node.Pos())+page)
			}
			if noPage(fields["Config.Window"]) {
				s.pageless = true
			} else {
				s.updaters = append(s.updaters, place(node.Pos())+page)
			}
		case *ast.ValueSpec:
			if len(node.Values) == 0 && isConfig(node.Type) {
				s.updaters = append(s.updaters, place(node.Pos())+page)
			}
		case *ast.AssignStmt:
			for i, variable := range node.Lhs {
				var value ast.Expr // not known if one call sets several, or if it adds to what is there
				if len(node.Lhs) == len(node.Rhs) && node.Tok == token.ASSIGN {
					value = node.Rhs[i]
				}
				set(variable, value)
			}
		case *ast.IncDecStmt:
			set(node.X, nil)
		case *ast.RangeStmt:
			set(node.Key, nil)
			set(node.Value, nil)
		case *ast.UnaryExpr:
			if node.Op == token.AND {
				set(node.X, nil) // where it is taken to
			}
		}
		return true
	}
	for _, file := range from.files {
		ast.Inspect(file, see)
	}
}

// structOf is the struct that a type is, or points to. A type that is declared as another
// one has the same.
func structOf(of types.Type) *types.Struct {
	if of == nil {
		return nil
	}
	if pointer, ok := of.Underlying().(*types.Pointer); ok {
		of = pointer.Elem()
	}
	fields, _ := of.Underlying().(*types.Struct)
	return fields
}

func inInterface(method *types.Func) bool {
	receiver := method.Signature().Recv()
	return receiver != nil && types.IsInterface(receiver.Type())
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	return line
}
