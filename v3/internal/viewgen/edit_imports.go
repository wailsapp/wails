package viewgen

import (
	"bytes"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/tools/imports"
)

// importsTimeout bounds the search for a package the standard library does not
// have, which walks the module cache and can reach for the module proxy.
const importsTimeout = 5 * time.Second

// fixImports adds the imports the text needs and drops the ones it stopped using.
// It is a convenience, so nothing about it can refuse an edit: without a go command,
// or with packages that cannot be found, the text stays as it was written and the
// compiler has the last word. A file kept in some other layout gets new imports and
// is otherwise left in it.
func (f *sourceFile) fixImports() {
	text, err := processImports(f.path, f.text)
	if err != nil {
		return
	}
	fixed := &sourceFile{path: f.path, text: text}
	if fixed.parse() != nil {
		return
	}
	before, after := importList(f.ast), importList(fixed.ast)
	if slices.Equal(before, after) {
		return
	}
	// An import that cannot be loaded is judged by its path's last element, so one
	// whose package is called something else looks unused while its name is in use.
	dropped := slices.ContainsFunc(before, func(entry string) bool { return !slices.Contains(after, entry) })
	if dropped && usesUnknownPackage(fixed) {
		return
	}
	if f.tidy {
		f.text = fixed.text
		f.ast, f.fset = fixed.ast, fixed.fset
		return
	}
	start, end := importSpan(f)
	from, to := importSpan(fixed)
	block := string(fixed.text[from:to])
	if start == end {
		block = "\n\n" + block
	}
	previous := f.text
	if f.splice(start, end, block) != nil {
		f.text = previous
		_ = f.parse()
	}
}

// noteTypedImports keeps the import block of text a person just wrote.
func (f *sourceFile) noteTypedImports() {
	start, end := importSpan(f)
	f.typed, f.typedImport = slices.Clone(f.text[start:end]), importList(f.ast)
}

// restoreTypedImports undoes what gofmt and fixImports did to the order of a block
// that imports the same things as when it was written.
func (f *sourceFile) restoreTypedImports() {
	if len(f.typed) == 0 || !slices.Equal(importList(f.ast), f.typedImport) {
		return
	}
	start, end := importSpan(f)
	if bytes.Equal(f.text[start:end], f.typed) {
		return
	}
	previous := f.text
	if f.splice(start, end, string(f.typed)) != nil {
		f.text = previous
		_ = f.parse()
	}
}

func processImports(path string, text []byte) ([]byte, error) {
	type result struct {
		text []byte
		err  error
	}
	done := make(chan result, 1)
	go func() {
		fixed, err := imports.Process(path, text, nil)
		done <- result{fixed, err}
	}()
	select {
	case r := <-done:
		return r.text, r.err
	case <-time.After(importsTimeout):
		return nil, errors.New("looking for imports took too long")
	}
}

func importList(file *ast.File) []string {
	list := make([]string, 0, len(file.Imports))
	for _, spec := range file.Imports {
		name := ""
		if spec.Name != nil {
			name = spec.Name.Name
		}
		list = append(list, name+" "+spec.Path.Value)
	}
	slices.Sort(list)
	return list
}

// usesUnknownPackage reports a name used as name.Member that no import, sibling
// file or the language explains.
func usesUnknownPackage(f *sourceFile) bool {
	known := packageLevelNames(f.path)
	for _, spec := range f.ast.Imports {
		imported, _ := strconv.Unquote(spec.Path.Value)
		if spec.Name != nil {
			known[spec.Name.Name] = true
		} else {
			known[path.Base(imported)] = true
		}
	}
	unresolved := make(map[*ast.Ident]bool, len(f.ast.Unresolved))
	for _, ident := range f.ast.Unresolved {
		unresolved[ident] = true
	}
	found := false
	ast.Inspect(f.ast, func(node ast.Node) bool {
		if selector, ok := node.(*ast.SelectorExpr); ok {
			if base, ok := selector.X.(*ast.Ident); ok && unresolved[base] && !known[base.Name] && types.Universe.Lookup(base.Name) == nil {
				found = true
			}
		}
		return !found
	})
	return found
}

// packageLevelNames collects what the other files of a directory declare. One that
// does not parse still gives what could be read of it.
func packageLevelNames(file string) map[string]bool {
	names := map[string]bool{}
	dir := filepath.Dir(file)
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || path == file {
			continue
		}
		parsed, _ := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if parsed == nil {
			continue
		}
		for _, decl := range parsed.Decls {
			switch value := decl.(type) {
			case *ast.FuncDecl:
				if value.Recv == nil {
					names[value.Name.Name] = true
				}
			case *ast.GenDecl:
				for _, spec := range value.Specs {
					switch declared := spec.(type) {
					case *ast.TypeSpec:
						names[declared.Name.Name] = true
					case *ast.ValueSpec:
						for _, ident := range declared.Names {
							names[ident.Name] = true
						}
					}
				}
			}
		}
	}
	return names
}

// importSpan is the byte range of a file's imports: empty, after the package
// clause, when it has none.
func importSpan(f *sourceFile) (int, int) {
	start, end := -1, f.offset(f.ast.Name.End())
	for _, decl := range f.ast.Decls {
		if general, ok := decl.(*ast.GenDecl); ok && general.Tok == token.IMPORT {
			if start < 0 {
				start = f.offset(general.Pos())
			}
			end = f.offset(general.End())
		}
	}
	if start < 0 {
		start = end
	}
	return start, end
}
