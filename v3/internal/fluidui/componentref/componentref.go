// Package componentref holds the examples behind the FluidUI component
// reference. Each Entry is one page of the documentation: its example is a
// function in this package that uses only package ui, and the page shows that
// function's source, a picture of it running, and the API it uses.
package componentref

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Entry is one component's page.
type Entry struct {
	ID, Name string
	// Summary is the page's first paragraph and its description.
	Summary string
	// Alt describes the picture for someone who cannot see it.
	Alt string
	// API names the package ui declarations the page documents, in order:
	// functions such as "NewButton", types such as "ButtonProps", and methods
	// such as "UI.AddDataGrid".
	API []string
	// Example builds what the picture shows. Its source is the page's example.
	Example func() fluidui.Element
	// Mount, in place of Example, adds what the picture shows to u inside the
	// element parent, for a component that is added to a live UI rather than
	// built as an Element.
	Mount func(u *fluidui.UI, parent string) error
	// Open, if set, puts the example in the state the picture shows, such as
	// a dialog opened, once it is laid out.
	Open func(u *fluidui.UI) error
	// Width and Height size the picture. Width zero is 600 and Height zero
	// fits the example.
	Width, Height float64
	// Frames is how many frames to draw before the picture is taken, for
	// content that arrives later, such as map tiles. Zero is 6.
	Frames int
	// Frame names the widgets the picture is cropped to, such as an open dialog,
	// so what opened it is left out. Otherwise the picture is cropped to what
	// the example draws.
	Frame []string
}

// Group is a heading of the reference, with its pages in order.
type Group struct {
	Name    string
	Entries []Entry
}

// Groups lists the reference's headings and pages in the order it shows them.
func Groups() []Group {
	return []Group{
		{"Actions", actionEntries},
		{"Forms", formEntries},
		{"Display", displayEntries},
		{"Overlays and menus", overlayEntries},
		{"Navigation", navigationEntries},
		{"Layout", layoutEntries},
		{"Data", dataEntries},
		{"Documents", documentEntries},
		{"Media", mediaEntries},
		{"Conversation", conversationEntries},
	}
}

// Entries lists every page, in the order the reference lists them.
func Entries() []Entry {
	var all []Entry
	for _, g := range Groups() {
		all = append(all, g.Entries...)
	}
	return all
}

// Lookup finds an entry by ID.
func Lookup(id string) (Entry, bool) {
	for _, e := range append(Entries(), Guides()...) {
		if e.ID == id {
			return e, true
		}
	}
	return Entry{}, false
}

// Source returns the example function's source, read from this package's
// files, so the page shows exactly the code that drew its picture. The
// package-level types, functions and variables it uses, such as a data source
// it implements, come first, with their methods.
func (e Entry) Source() (string, error) {
	var fn any = e.Example
	if e.Mount != nil {
		fn = e.Mount
	}
	if reflect.ValueOf(fn).IsNil() {
		return "", fmt.Errorf("componentref: %s has no Example or Mount", e.ID)
	}
	full := runtime.FuncForPC(reflect.ValueOf(fn).Pointer()).Name()
	name := full[strings.LastIndex(full, ".")+1:]
	_, self, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("componentref: cannot find its own source")
	}
	paths, err := filepath.Glob(filepath.Join(filepath.Dir(self), "example_*.go"))
	if err != nil {
		return "", err
	}
	// Every top-level declaration of the example files, by the name it declares
	// (a method by its receiver's type), with its text.
	type decl struct {
		node ast.Node
		text string
	}
	decls := map[string][]decl{}
	fset := token.NewFileSet()
	for _, path := range paths {
		src, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		// Git on Windows may check the examples out with CRLF: the page is LF everywhere.
		src = bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))
		file, err := parser.ParseFile(fset, path, src, parser.ParseComments)
		if err != nil {
			return "", err
		}
		text := func(n ast.Node, doc *ast.CommentGroup) string {
			start := n.Pos()
			if doc != nil {
				start = doc.Pos()
			}
			return string(src[fset.Position(start).Offset:fset.Position(n.End()).Offset])
		}
		for _, d := range file.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				key := d.Name.Name
				if d.Recv != nil && len(d.Recv.List) == 1 {
					t := d.Recv.List[0].Type
					if star, ok := t.(*ast.StarExpr); ok {
						t = star.X
					}
					if id, ok := t.(*ast.Ident); ok {
						key = id.Name
					}
				}
				decls[key] = append(decls[key], decl{d, text(d, d.Doc)})
			case *ast.GenDecl:
				if d.Tok == token.IMPORT {
					continue
				}
				for _, spec := range d.Specs {
					switch sp := spec.(type) {
					case *ast.TypeSpec:
						decls[sp.Name.Name] = append(decls[sp.Name.Name], decl{d, text(d, d.Doc)})
					case *ast.ValueSpec:
						for _, n := range sp.Names {
							decls[n.Name] = append(decls[n.Name], decl{d, text(d, d.Doc)})
						}
					}
				}
			}
		}
	}
	main, ok := decls[name]
	if !ok {
		return "", fmt.Errorf("componentref: example %s is not in an example_*.go file", name)
	}
	// Follow the names the example uses to the declarations it needs, in the
	// order they are first used, the example itself last.
	var order []string
	seen := map[string]bool{name: true}
	var visit func(n ast.Node)
	visit = func(n ast.Node) {
		ast.Inspect(n, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok || seen[id.Name] || decls[id.Name] == nil || isExample(id.Name) {
				return true
			}
			seen[id.Name] = true
			for _, d := range decls[id.Name] {
				visit(d.node)
			}
			order = append(order, id.Name)
			return true
		})
	}
	visit(main[0].node)
	var parts []string
	printed := map[string]bool{}
	for _, n := range order {
		for _, d := range decls[n] {
			if !printed[d.text] {
				printed[d.text] = true
				parts = append(parts, d.text)
			}
		}
	}
	return strings.Join(append(parts, main[0].text), "\n\n"), nil
}

// isExample is true of another entry's example function, which a page never
// pulls in.
func isExample(name string) bool {
	return strings.HasSuffix(name, "Example")
}
