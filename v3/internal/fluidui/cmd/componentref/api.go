package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/doc"
	"go/doc/comment"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

// apiDocs is package ui's documentation, as go doc reads it.
type apiDocs struct {
	fset  *token.FileSet
	pkg   *doc.Package
	files []*ast.File
	// hooks are the methods of package ui's interfaces: a type has them for
	// the toolkit to call, so its page leaves them out.
	hooks map[string]bool
}

func loadAPI(dir string) (*apiDocs, error) {
	fset := token.NewFileSet()
	names, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	var files []*ast.File
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			return nil, err
		}
		f, err := parser.ParseFile(fset, name, src, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		if f.Name.Name != "fluidui" {
			continue
		}
		files = append(files, f)
	}
	pkg, err := doc.NewFromFiles(fset, files, "github.com/wailsapp/wails/v3/pkg/fluidui", doc.PreserveAST)
	if err != nil {
		return nil, err
	}
	hooks := map[string]bool{}
	for _, t := range pkg.Types {
		for _, spec := range t.Decl.Specs {
			if it, ok := spec.(*ast.TypeSpec).Type.(*ast.InterfaceType); ok {
				for _, m := range it.Methods.List {
					for _, n := range m.Names {
						hooks[n.Name] = true
					}
				}
			}
		}
	}
	return &apiDocs{fset: fset, pkg: pkg, files: files, hooks: hooks}, nil
}

// section documents one name: a function, a type with its constants, or a
// method written Type.Method. A type whose fields are all private, such as a
// controller, lists its methods instead.
func (a *apiDocs) section(name string) (string, error) {
	if typ, method, ok := strings.Cut(name, "."); ok {
		t := a.typ(typ)
		if t == nil {
			return "", fmt.Errorf("package fluidui has no type %s", typ)
		}
		for _, m := range t.Methods {
			if m.Name == method {
				return a.function(fmt.Sprintf("### %s.%s", typ, method), m), nil
			}
		}
		return "", fmt.Errorf("package fluidui has no method %s", name)
	}
	if f := a.fn(name); f != nil {
		return a.function("### "+name, f), nil
	}
	if t := a.typ(name); t != nil {
		return a.typeSection(t), nil
	}
	return "", fmt.Errorf("package fluidui has no %s", name)
}

func (a *apiDocs) fn(name string) *doc.Func {
	for _, f := range a.pkg.Funcs {
		if f.Name == name {
			return f
		}
	}
	for _, t := range a.pkg.Types {
		for _, f := range t.Funcs {
			if f.Name == name {
				return f
			}
		}
	}
	return nil
}

func (a *apiDocs) typ(name string) *doc.Type {
	for _, t := range a.pkg.Types {
		if t.Name == name {
			return t
		}
	}
	return nil
}

func (a *apiDocs) function(heading string, f *doc.Func) string {
	decl := *f.Decl
	decl.Doc, decl.Body = nil, nil
	return fmt.Sprintf("%s\n\n```go\n%s\n```\n\n%s", heading, a.print(&decl), a.markdown(f.Doc))
}

func (a *apiDocs) typeSection(t *doc.Type) string {
	var b strings.Builder
	decl := *t.Decl
	decl.Doc = nil
	fmt.Fprintf(&b, "### %s\n\n```go\n%s\n```\n\n%s", t.Name, a.print(&decl), a.markdown(t.Doc))
	for _, c := range t.Consts {
		d := *c.Decl
		d.Doc = nil
		fmt.Fprintf(&b, "\n```go\n%s\n```\n\n%s", a.print(&d), a.markdown(c.Doc))
	}
	if private(t) && len(t.Methods) > 0 {
		fmt.Fprintf(&b, "\n#### Methods\n\n")
		for _, m := range t.Methods {
			if a.hooks[m.Name] {
				continue
			}
			decl := *m.Decl
			decl.Doc, decl.Body = nil, nil
			fmt.Fprintf(&b, "```go\n%s\n```\n\n%s\n", a.print(&decl), a.markdown(m.Doc))
		}
	}
	return b.String()
}

// private is true of a struct with no exported fields, which is used through
// its methods.
func private(t *doc.Type) bool {
	for _, spec := range t.Decl.Specs {
		ts, ok := spec.(*ast.TypeSpec)
		if !ok {
			continue
		}
		st, ok := ts.Type.(*ast.StructType)
		if !ok {
			return false
		}
		for _, f := range st.Fields.List {
			for _, n := range f.Names {
				if n.IsExported() {
					return false
				}
			}
			if len(f.Names) == 0 {
				return false
			}
		}
	}
	return true
}

// print writes a declaration with the comments on what it keeps, such as a
// struct's exported fields, but not its doc comment or the private fields go
// doc leaves out, which the printer marks itself.
func (a *apiDocs) print(node ast.Node) string {
	var comments []*ast.CommentGroup
	ast.Inspect(node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Field:
			for _, c := range []*ast.CommentGroup{n.Doc, n.Comment} {
				if c != nil {
					comments = append(comments, c)
				}
			}
		}
		return true
	})
	var b bytes.Buffer
	cfg := printer.Config{Mode: printer.UseSpaces | printer.TabIndent, Tabwidth: 4}
	if err := cfg.Fprint(&b, a.fset, &printer.CommentedNode{Node: node, Comments: comments}); err != nil {
		return fmt.Sprintf("// %v", err)
	}
	return b.String()
}

// markdown turns a doc comment into Markdown under the page's headings. Links
// to other names in package ui stay plain text.
func (a *apiDocs) markdown(text string) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	p := a.pkg.Printer()
	p.HeadingLevel = 4
	p.DocLinkURL = func(*comment.DocLink) string { return "" }
	return string(p.Markdown(a.pkg.Parser().Parse(text)))
}
