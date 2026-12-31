package fluidui_test

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/build/constraint"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// The public API is recorded in testdata/api.txt, one declaration per line, so
// that a change to it shows up in review. After a deliberate change, run:
//
//	go test ./pkg/fluidui -run TestPublicAPI -update-api
var updateAPI = flag.Bool("update-api", false, "rewrite testdata/api.txt from the source")

const apiFile = "testdata/api.txt"

// TestPublicAPI compares every exported declaration under pkg/fluidui with the
// recording. Files are read whatever their build tags, so the recording is the
// same on every platform.
func TestPublicAPI(t *testing.T) {
	got, err := publicAPI(".")
	if err != nil {
		t.Fatal(err)
	}
	if *updateAPI {
		if err := os.WriteFile(apiFile, []byte(strings.Join(got, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	data, err := os.ReadFile(apiFile)
	if err != nil {
		t.Fatal(err)
	}
	// A Windows checkout may have turned the recording's line endings into CRLF.
	want := strings.Split(strings.TrimSuffix(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n"), "\n")
	var changes []string
	for _, line := range want {
		if _, found := slices.BinarySearch(got, line); !found {
			changes = append(changes, "- "+line)
		}
	}
	for _, line := range got {
		if _, found := slices.BinarySearch(want, line); !found {
			changes = append(changes, "+ "+line)
		}
	}
	if len(changes) > 0 {
		t.Errorf("the public API changed:\n%s\n\nIf that is deliberate, run: go test ./pkg/fluidui -run TestPublicAPI -update-api", strings.Join(changes, "\n"))
	}
}

// TestCoreDoesNotImportApplication keeps pkg/application out of package ui:
// Constructor builds the core with CGO_ENABLED=0, and windows belong to pkg/fluidui/window.
func TestCoreDoesNotImportApplication(t *testing.T) {
	output, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Skip("go list: ", err)
	}
	for _, dependency := range strings.Fields(string(output)) {
		if dependency == "github.com/wailsapp/wails/v3/pkg/application" {
			t.Fatal("package ui imports pkg/application")
		}
	}
}

// toolkitImport reports a package no web application should link. It is the renderer
// by name: every Wails application on macOS has github.com/ebitengine/purego.
func toolkitImport(dependency string) bool {
	return strings.Contains(dependency, "/internal/fluidui") ||
		dependency == "github.com/wailsapp/wails/v3/pkg/fluidui" || strings.HasPrefix(dependency, "github.com/wailsapp/wails/v3/pkg/fluidui/")
}

// TestApplicationDoesNotImportTheToolkit keeps a web application free of the toolkit
// on every platform, with or without GPU windows in pkg/application.
func TestApplicationDoesNotImportTheToolkit(t *testing.T) {
	for _, platform := range []struct{ goos, goarch, cgo, tags string }{
		{"darwin", "arm64", "1", ""},
		{"darwin", "amd64", "1", ""},
		{"darwin", "arm64", "1", "server"},
		{"linux", "amd64", "1", ""},
		{"linux", "amd64", "1", "gtk3"},
		{"linux", "amd64", "0", "purego"},
		{"linux", "amd64", "0", "purego,gtk3"},
		{"linux", "amd64", "0", "server"},
		{"windows", "amd64", "0", ""},
		{"windows", "amd64", "0", "server"},
		{"ios", "arm64", "1", ""},
		{"android", "arm64", "1", ""},
	} {
		cmd := exec.Command("go", "list", "-tags", platform.tags, "-deps", "../application")
		cmd.Env = append(os.Environ(), "GOOS="+platform.goos, "GOARCH="+platform.goarch, "CGO_ENABLED="+platform.cgo)
		output, err := cmd.Output()
		if err != nil {
			t.Fatalf("go list for %+v: %v", platform, err)
		}
		dependencies := strings.Fields(string(output))
		if !slices.Contains(dependencies, "github.com/wailsapp/wails/v3/pkg/application") {
			t.Fatalf("%+v: the listing is not of pkg/application", platform)
		}
		for _, dependency := range dependencies {
			if toolkitImport(dependency) {
				t.Errorf("%+v: pkg/application imports %s", platform, dependency)
			}
		}
	}
}

// TestToolkitFreeBuildsCompile covers the builds that have a window package but no
// toolkit behind it, which is where ErrUnsupportedPlatform comes from. Mobile builds
// need a platform's cgo toolchain, so they are not here.
func TestToolkitFreeBuildsCompile(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles the toolkit")
	}
	for _, platform := range []struct{ goos, cgo, tags string }{
		{runtime.GOOS, "1", "server"},
		{"linux", "0", "server"},
		{"linux", "0", "gtk3,purego"},
		{"windows", "0", "server"},
	} {
		cmd := exec.Command("go", "build", "-tags", platform.tags, "../application", "./window", "./view")
		cmd.Env = append(os.Environ(), "GOOS="+platform.goos, "CGO_ENABLED="+platform.cgo)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%+v: %v\n%s", platform, err, output)
		}
	}
}

const applicationAPIFile = "testdata/application_api.txt"

func applicationAPI(dir string) ([]string, error) {
	lines := map[string]bool{}
	if err := packageAPI(dir, lines); err != nil {
		return nil, err
	}
	result := make([]string, 0, len(lines))
	for line := range lines {
		_, rest, _ := strings.Cut(line, " ")
		result = append(result, "pkg/application "+rest)
	}
	slices.Sort(result)
	return result, nil
}

// TestApplicationAPIOnlyGrows holds pkg/application to what a current Wails application
// compiles against: the toolkit may add to it, and nothing else. Unlike api.txt, an
// addition does not fail. Removing or changing a line is a break for every Wails
// application, not a change to record, so -update-api is only for adding to the list.
func TestApplicationAPIOnlyGrows(t *testing.T) {
	got, err := applicationAPI("../application")
	if err != nil {
		t.Fatal(err)
	}
	if *updateAPI {
		if err := os.WriteFile(applicationAPIFile, []byte(strings.Join(got, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	data, err := os.ReadFile(applicationAPIFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSuffix(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n"), "\n") {
		if _, found := slices.BinarySearch(got, line); !found {
			t.Errorf("gone from pkg/application: %s", line)
		}
	}
}

// TestToolkitLeavesTheDatabaseOut keeps SQLite out of an application that does not
// use pkg/data. What a project imports for a window is covered as well as the core.
func TestToolkitLeavesTheDatabaseOut(t *testing.T) {
	output, err := exec.Command("go", "list", "-deps", ".", "./window", "./view").Output()
	if err != nil {
		t.Skip("go list: ", err)
	}
	for _, dependency := range strings.Fields(string(output)) {
		if dependency == "github.com/wailsapp/wails/v3/pkg/data" || strings.HasPrefix(dependency, "modernc.org/sqlite") {
			t.Fatalf("the toolkit imports %s", dependency)
		}
	}
}

// TestAWebAppLeavesTheToolkitOut: a web app, such as wails3 init's vanilla template,
// imports pkg/application, which links none of FluidUI, its data logic or SQLite on
// any desktop.
func TestAWebAppLeavesTheToolkitOut(t *testing.T) {
	for _, goos := range []string{"linux", "darwin", "windows"} {
		list := exec.Command("go", "list", "-deps", "../application")
		list.Env = append(os.Environ(), "GOOS="+goos)
		output, err := list.Output()
		if err != nil {
			t.Skip("go list: ", err)
		}
		for _, dependency := range strings.Fields(string(output)) {
			if strings.Contains(dependency, "/fluidui") || strings.HasSuffix(dependency, "/datalogic") || strings.HasPrefix(dependency, "modernc.org/sqlite") {
				t.Errorf("on %s pkg/application imports %s", goos, dependency)
			}
		}
	}
}

// TestViewsLeaveDataLogicOut keeps a data file's computed values and rules, and the
// expression language they use, out of an application with no data file: only
// pkg/fluidui/view/datasource, which such a project's Register imports, links them.
func TestViewsLeaveDataLogicOut(t *testing.T) {
	output, err := exec.Command("go", "list", "-deps", ".", "./window", "./view").Output()
	if err != nil {
		t.Skip("go list: ", err)
	}
	for _, dependency := range strings.Fields(string(output)) {
		if dependency == "github.com/wailsapp/wails/v3/internal/datalogic" || dependency == "github.com/wailsapp/wails/v3/internal/fluidui/constructor/expr" {
			t.Fatalf("a views application imports %s", dependency)
		}
	}
}

func publicAPI(root string) ([]string, error) {
	lines := map[string]bool{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.IsDir() {
			return err
		}
		if name := entry.Name(); name == "internal" || name == "testdata" {
			return filepath.SkipDir
		}
		return packageAPI(path, lines)
	})
	if err != nil {
		return nil, err
	}
	result := make([]string, 0, len(lines))
	for line := range lines {
		result = append(result, line)
	}
	slices.Sort(result)
	return result, nil
}

func packageAPI(dir string, lines map[string]bool) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	prefix := "pkg/fluidui"
	if dir != "." {
		prefix += "/" + filepath.ToSlash(dir)
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.ParseComments)
		if err != nil {
			return err
		}
		if file.Name.Name == "main" || ignored(file) {
			continue
		}
		add := func(format string, args ...any) { lines[prefix+" "+fmt.Sprintf(format, args...)] = true }
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				funcAPI(fset, d, add)
			case *ast.GenDecl:
				genAPI(fset, d, add)
			}
		}
	}
	return nil
}

// ignored reports a file that no build includes, such as a generator.
func ignored(file *ast.File) bool {
	for _, group := range file.Comments {
		if group.Pos() >= file.Package {
			break
		}
		for _, comment := range group.List {
			if expression, err := constraint.Parse(comment.Text); err == nil && strings.Contains(expression.String(), "ignore") {
				return true
			}
		}
	}
	return false
}

func funcAPI(fset *token.FileSet, d *ast.FuncDecl, add func(string, ...any)) {
	if !d.Name.IsExported() {
		return
	}
	signature := strings.TrimPrefix(source(fset, d.Type), "func")
	if d.Recv == nil {
		add("func %s%s", d.Name.Name, signature)
		return
	}
	receiver := d.Recv.List[0].Type
	if !ast.IsExported(baseName(receiver)) {
		return
	}
	add("func (%s) %s%s", source(fset, receiver), d.Name.Name, signature)
}

func baseName(expression ast.Expr) string {
	switch e := expression.(type) {
	case *ast.StarExpr:
		return baseName(e.X)
	case *ast.IndexExpr:
		return baseName(e.X)
	case *ast.IndexListExpr:
		return baseName(e.X)
	case *ast.Ident:
		return e.Name
	}
	return ""
}

func genAPI(fset *token.FileSet, d *ast.GenDecl, add func(string, ...any)) {
	for _, spec := range d.Specs {
		switch s := spec.(type) {
		case *ast.TypeSpec:
			if s.Name.IsExported() {
				typeAPI(fset, s, add)
			}
		case *ast.ValueSpec:
			for _, name := range s.Names {
				if !name.IsExported() {
					continue
				}
				if s.Type != nil {
					add("%s %s %s", d.Tok, name.Name, source(fset, s.Type))
				} else {
					add("%s %s", d.Tok, name.Name)
				}
			}
		}
	}
}

func typeAPI(fset *token.FileSet, s *ast.TypeSpec, add func(string, ...any)) {
	name := s.Name.Name
	head := name
	if s.TypeParams != nil {
		var params []string
		for _, param := range s.TypeParams.List {
			for _, paramName := range param.Names {
				params = append(params, paramName.Name+" "+source(fset, param.Type))
			}
		}
		head += "[" + strings.Join(params, ", ") + "]"
	}
	if s.Assign.IsValid() {
		add("type %s = %s", head, source(fset, s.Type))
		return
	}
	switch t := s.Type.(type) {
	case *ast.StructType:
		add("type %s struct", head)
		for _, field := range t.Fields.List {
			if len(field.Names) == 0 {
				if ast.IsExported(baseName(field.Type)) {
					add("%s embeds %s", name, source(fset, field.Type))
				}
				continue
			}
			for _, fieldName := range field.Names {
				if fieldName.IsExported() {
					add("%s.%s %s", name, fieldName.Name, source(fset, field.Type))
				}
			}
		}
	case *ast.InterfaceType:
		add("type %s interface", head)
		for _, method := range t.Methods.List {
			if len(method.Names) == 0 {
				add("%s embeds %s", name, source(fset, method.Type))
				continue
			}
			for _, methodName := range method.Names {
				if methodName.IsExported() {
					add("%s.%s%s", name, methodName.Name, strings.TrimPrefix(source(fset, method.Type), "func"))
				}
			}
		}
	default:
		add("type %s %s", head, source(fset, s.Type))
	}
}

var whitespace = regexp.MustCompile(`\s+`)

// source prints a node on one line, without its comments.
func source(fset *token.FileSet, node any) string {
	var out bytes.Buffer
	if err := (&printer.Config{Mode: printer.RawFormat}).Fprint(&out, fset, node); err != nil {
		panic(err)
	}
	return whitespace.ReplaceAllString(out.String(), " ")
}
