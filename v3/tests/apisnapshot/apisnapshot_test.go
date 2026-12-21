// Package apisnapshot_test records the exported API of every public package
// under v3/pkg, once for each platform build configuration, so that a large
// merge cannot add, remove or change a declaration unnoticed.
//
// Nothing is compiled: go/build selects the files a configuration would use and
// go/parser reads them, so every configuration can be checked on any host
// without cgo or a cross toolchain.
//
// Accept an intended change with
//
//	go test ./tests/apisnapshot -update
package apisnapshot_test

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata")

const (
	modulePath = "github.com/wailsapp/wails/v3"
	moduleRoot = "../.."
)

type configuration struct {
	name, goos, goarch string
	cgo                bool
	tags               []string
}

// The tags and cgo settings follow the Taskfiles in internal/commands/build_assets.
var configurations = []configuration{
	{name: "linux", goos: "linux", goarch: "amd64", cgo: true},
	{name: "linux_gtk3", goos: "linux", goarch: "amd64", cgo: true, tags: []string{"gtk3"}},
	{name: "linux_purego", goos: "linux", goarch: "amd64", tags: []string{"purego"}},
	{name: "windows", goos: "windows", goarch: "amd64"},
	{name: "darwin", goos: "darwin", goarch: "arm64", cgo: true},
	{name: "darwin_purego", goos: "darwin", goarch: "arm64", tags: []string{"purego"}},
	{name: "server", goos: "linux", goarch: "amd64", tags: []string{"server"}},
	{name: "ios", goos: "ios", goarch: "arm64", cgo: true, tags: []string{"ios"}},
	{name: "android", goos: "android", goarch: "arm64", cgo: true, tags: []string{"android"}},
}

func TestPublicAPI(t *testing.T) {
	packages := publicPackageDirs(t)

	for _, config := range configurations {
		t.Run(config.name, func(t *testing.T) {
			var lines []string
			for _, dir := range packages {
				lines = append(lines, packageAPI(t, config, dir)...)
			}
			slices.Sort(lines)

			header := fmt.Sprintf("# Exported API of v3/pkg: GOOS=%s GOARCH=%s CGO_ENABLED=%t tags=%q\n",
				config.goos, config.goarch, config.cgo, strings.Join(config.tags, ","))
			got := header + strings.Join(lines, "\n") + "\n"
			compare(t, filepath.Join("testdata", config.name+".txt"), got)
		})
	}
}

func compare(t *testing.T, golden, got string) {
	t.Helper()
	if *update {
		if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}

	data, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("golden file is missing (create it with -update): %v", err)
	}
	// Git may check the golden files out with CRLF line endings on Windows.
	want := strings.ReplaceAll(string(data), "\r\n", "\n")
	if want == got {
		return
	}

	// Count rather than test membership, so that duplicated lines are reported.
	counts := map[string]int{}
	for _, line := range strings.Split(want, "\n") {
		counts[line]--
	}
	for _, line := range strings.Split(got, "\n") {
		counts[line]++
	}
	var added, removed []string
	for line, n := range counts {
		for ; n > 0; n-- {
			added = append(added, "+ "+line)
		}
		for ; n < 0; n++ {
			removed = append(removed, "- "+line)
		}
	}
	slices.Sort(added)
	slices.Sort(removed)
	if len(added)+len(removed) == 0 {
		t.Errorf("%s holds the same lines in a different order (accept with -update)", golden)
		return
	}
	t.Errorf("exported API differs from %s (accept with -update)\n%d removed:\n%s\n%d added:\n%s",
		golden, len(removed), strings.Join(removed, "\n"), len(added), strings.Join(added, "\n"))
}

// publicPackageDirs lists every directory under v3/pkg that may hold a public
// package. It walks the disk rather than asking "go list", which omits packages
// that do not build on the host.
func publicPackageDirs(t *testing.T) []string {
	t.Helper()
	var dirs []string
	err := filepath.WalkDir(filepath.Join(moduleRoot, "pkg"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.IsDir() {
			return err
		}
		name := entry.Name()
		// FluidUI and its data package are experiments whose API is not frozen.
		if rel, _ := filepath.Rel(moduleRoot, path); rel == filepath.Join("pkg", "fluidui") || rel == filepath.Join("pkg", "data") {
			return filepath.SkipDir
		}
		if name == "internal" || name == "testdata" || name == "node_modules" ||
			strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
			return filepath.SkipDir
		}
		matches, err := filepath.Glob(filepath.Join(path, "*.go"))
		if err != nil {
			return err
		}
		if len(matches) > 0 {
			dirs = append(dirs, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) == 0 {
		t.Fatal("no packages found under pkg")
	}
	return dirs
}

func packageAPI(t *testing.T, config configuration, dir string) []string {
	t.Helper()

	rel, err := filepath.Rel(moduleRoot, dir)
	if err != nil {
		t.Fatal(err)
	}
	importPath := modulePath + "/" + filepath.ToSlash(rel)

	// Everything that could differ between hosts is set here.
	ctx := build.Default
	ctx.GOOS = config.goos
	ctx.GOARCH = config.goarch
	ctx.CgoEnabled = config.cgo
	ctx.BuildTags = config.tags
	ctx.ToolTags = nil
	ctx.Compiler = "gc"

	pkg, err := ctx.ImportDir(dir, 0)
	var noGo *build.NoGoError
	if errors.As(err, &noGo) {
		return []string{importPath + ": no Go files in this configuration"}
	}
	if err != nil {
		t.Fatalf("%s: %v", importPath, err)
	}
	if pkg.Name == "main" {
		return nil
	}

	fset := token.NewFileSet()
	var files []*ast.File
	// With cgo enabled, files that import "C" are listed separately.
	for _, name := range slices.Concat(pkg.GoFiles, pkg.CgoFiles) {
		file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}

	r := &renderer{
		t:       t,
		prefix:  importPath,
		types:   map[string]*ast.TypeSpec{},
		methods: map[string][]*ast.FuncDecl{},
		funcs:   map[string]*ast.FuncDecl{},
		seen:    map[string]bool{},
		lines:   []string{importPath + ": package " + pkg.Name},
	}
	r.collect(files)
	r.render(files)
	return r.lines
}

type renderer struct {
	t       *testing.T
	prefix  string
	types   map[string]*ast.TypeSpec
	methods map[string][]*ast.FuncDecl // by receiver type name
	funcs   map[string]*ast.FuncDecl
	seen    map[string]bool // types already rendered or queued
	queue   []string
	lines   []string
}

func (r *renderer) add(format string, args ...any) {
	r.lines = append(r.lines, r.prefix+": "+fmt.Sprintf(format, args...))
}

func (r *renderer) collect(files []*ast.File) {
	for _, file := range files {
		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				if decl.Recv == nil {
					r.funcs[decl.Name.Name] = decl
					continue
				}
				name := baseName(decl.Recv.List[0].Type)
				r.methods[name] = append(r.methods[name], decl)
			case *ast.GenDecl:
				for _, spec := range decl.Specs {
					if spec, ok := spec.(*ast.TypeSpec); ok {
						r.types[spec.Name.Name] = spec
					}
				}
			}
		}
	}
}

// render writes the exported funcs, consts, vars and types, followed by every
// unexported type that callers can reach through one of them (such as the type
// of the exported variable application.System, whose methods are public API).
func (r *renderer) render(files []*ast.File) {
	for _, file := range files {
		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				if decl.Recv == nil && decl.Name.IsExported() {
					r.add("func %s%s", decl.Name.Name, r.signature(decl.Type))
				}
			case *ast.GenDecl:
				switch decl.Tok {
				case token.CONST:
					r.consts(decl)
				case token.VAR:
					r.vars(decl)
				}
			}
		}
	}
	for name := range r.types {
		if ast.IsExported(name) {
			r.reach(name)
		}
	}
	// Rendering a type may queue further types. The output is sorted by the
	// caller, so the order of this loop does not matter.
	for len(r.queue) > 0 {
		name := r.queue[0]
		r.queue = r.queue[1:]
		r.typeDecl(r.types[name])
	}
}

func (r *renderer) reach(name string) {
	if _, ok := r.types[name]; ok && !r.seen[name] {
		r.seen[name] = true
		r.queue = append(r.queue, name)
	}
}

// reachIn marks every local type named anywhere in an expression.
func (r *renderer) reachIn(node ast.Node) {
	ast.Inspect(node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			return false // a type from another package
		case *ast.Field:
			r.reachIn(n.Type) // skip field and parameter names
			return false
		case *ast.Ident:
			r.reach(n.Name)
		}
		return true
	})
}

// consts renders one const block. A spec without a value repeats the previous
// one, and its position in the block is recorded whenever iota is involved, so
// that reordering enumeration values is detected.
func (r *renderer) consts(decl *ast.GenDecl) {
	var typ ast.Expr
	var values []ast.Expr
	for iota, spec := range decl.Specs {
		spec := spec.(*ast.ValueSpec)
		if len(spec.Values) > 0 {
			typ, values = spec.Type, spec.Values
		}
		for i, name := range spec.Names {
			if !name.IsExported() {
				continue
			}
			line := "const " + name.Name
			if typ != nil {
				line += " " + r.expr(typ)
				r.reachIn(typ)
			}
			if i < len(values) {
				line += " = " + r.expr(values[i])
				if usesIota(values[i]) {
					line += " [iota=" + strconv.Itoa(iota) + "]"
				}
			}
			r.add("%s", line)
		}
	}
}

func usesIota(expr ast.Expr) bool {
	found := false
	ast.Inspect(expr, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok && ident.Name == "iota" {
			found = true
		}
		return !found
	})
	return found
}

func (r *renderer) vars(decl *ast.GenDecl) {
	for _, spec := range decl.Specs {
		spec := spec.(*ast.ValueSpec)
		for i, name := range spec.Names {
			if !name.IsExported() {
				continue
			}
			switch {
			case spec.Type != nil:
				r.add("var %s %s", name.Name, r.expr(spec.Type))
				r.reachIn(spec.Type)
			case i < len(spec.Values):
				r.add("var %s = %s", name.Name, r.value(spec.Values[i]))
			default: // several names assigned from one call
				r.add("var %s = %s [result %d]", name.Name, r.value(spec.Values[0]), i)
			}
		}
	}
}

// value describes the initialiser of a variable declared without a type, as far
// as it determines that type.
func (r *renderer) value(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.CompositeLit:
		r.reachIn(e.Type)
		return r.expr(e.Type) + "{…}"
	case *ast.UnaryExpr:
		return e.Op.String() + r.value(e.X)
	case *ast.FuncLit:
		return "func" + r.signature(e.Type)
	case *ast.CallExpr:
		if ident, ok := e.Fun.(*ast.Ident); ok {
			if fn := r.funcs[ident.Name]; fn != nil {
				return ident.Name + "(…) from func" + r.signature(fn.Type)
			}
			r.reach(ident.Name) // a conversion
		}
	}
	return r.expr(expr)
}

func (r *renderer) typeDecl(spec *ast.TypeSpec) {
	name := spec.Name.Name
	head := "type " + name
	if spec.TypeParams != nil {
		head += "[" + r.fields(spec.TypeParams, true) + "]"
		r.reachIn(spec.TypeParams)
	}
	if spec.Assign.IsValid() {
		head += " ="
	}

	switch t := spec.Type.(type) {
	case *ast.StructType:
		r.add("%s struct", head)
		for _, field := range t.Fields.List {
			tag := ""
			if field.Tag != nil {
				tag = " " + field.Tag.Value
			}
			if len(field.Names) == 0 { // embedded: promotes fields and methods
				r.add("%s embeds %s%s", name, r.expr(field.Type), tag)
				r.reachIn(field.Type)
				continue
			}
			for _, fieldName := range field.Names {
				if !fieldName.IsExported() {
					continue
				}
				r.add("%s field %s %s%s", name, fieldName.Name, r.expr(field.Type), tag)
				r.reachIn(field.Type)
			}
		}
	case *ast.InterfaceType:
		r.add("%s interface", head)
		for _, method := range t.Methods.List {
			if len(method.Names) == 0 {
				r.add("%s embeds %s", name, r.expr(method.Type))
				r.reachIn(method.Type)
				continue
			}
			for _, methodName := range method.Names {
				if !methodName.IsExported() {
					// Only code in this package can implement the interface.
					if !slices.Contains(r.lines, r.prefix+": "+name+" has unexported methods") {
						r.add("%s has unexported methods", name)
					}
					continue
				}
				r.add("%s method %s%s", name, methodName.Name, r.signature(method.Type.(*ast.FuncType)))
			}
		}
	default:
		r.add("%s %s", head, r.expr(t))
		r.reachIn(t)
	}

	for _, method := range r.methods[name] {
		if !method.Name.IsExported() {
			continue
		}
		receiver := name
		if _, pointer := method.Recv.List[0].Type.(*ast.StarExpr); pointer {
			receiver = "*" + name
		}
		r.add("method (%s) %s%s", receiver, method.Name.Name, r.signature(method.Type))
	}
}

func baseName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.StarExpr:
		return baseName(e.X)
	case *ast.IndexExpr:
		return baseName(e.X)
	case *ast.IndexListExpr:
		return baseName(e.X)
	case *ast.ParenExpr:
		return baseName(e.X)
	case *ast.Ident:
		return e.Name
	}
	return ""
}

// signature renders type parameters, parameters and results. Parameter names
// are left out because renaming one does not change the API.
func (r *renderer) signature(fn *ast.FuncType) string {
	out := ""
	if fn.TypeParams != nil {
		out += "[" + r.fields(fn.TypeParams, true) + "]"
		r.reachIn(fn.TypeParams)
	}
	out += "(" + r.fields(fn.Params, false) + ")"
	r.reachIn(fn.Params)
	if fn.Results != nil {
		results := r.fields(fn.Results, false)
		if fn.Results.NumFields() > 1 {
			results = "(" + results + ")"
		}
		out += " " + results
		r.reachIn(fn.Results)
	}
	return out
}

func (r *renderer) fields(list *ast.FieldList, named bool) string {
	var parts []string
	for _, field := range list.List {
		typ := r.expr(field.Type)
		if named {
			for _, name := range field.Names {
				parts = append(parts, name.Name+" "+typ)
			}
			continue
		}
		for range max(1, len(field.Names)) {
			parts = append(parts, typ)
		}
	}
	return strings.Join(parts, ", ")
}

// expr prints an expression on one line. Printing against an empty FileSet
// discards the source positions, so that the layout of the source (and any
// comments removed from it) has little influence on the result.
func (r *renderer) expr(expr ast.Expr) string {
	var buffer bytes.Buffer
	if err := printer.Fprint(&buffer, token.NewFileSet(), expr); err != nil {
		r.t.Fatal(err)
	}
	var out strings.Builder
	for _, line := range strings.Split(buffer.String(), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if out.Len() > 0 {
			previous := out.String()[out.Len()-1]
			switch {
			case previous == '{' || previous == '(' || line[0] == '}' || line[0] == ')':
				out.WriteByte(' ')
			default:
				out.WriteString("; ")
			}
		}
		out.WriteString(strings.ReplaceAll(line, "\t", " "))
	}
	return out.String()
}
