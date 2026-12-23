package objcblock

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoNewBlock fails if anything in the module calls objc.NewBlock, which is
// unsafe (see the package documentation). It needs no macOS, so it runs wherever
// the tests do.
func TestNoNewBlock(t *testing.T) {
	files := token.NewFileSet()
	err := filepath.WalkDir("../..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if name := entry.Name(); name == "node_modules" || name == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		file, err := parser.ParseFile(files, path, nil, 0)
		if err != nil {
			// Templates under internal/ are not always valid Go.
			return nil
		}
		ast.Inspect(file, func(node ast.Node) bool {
			selector, ok := node.(*ast.SelectorExpr)
			if !ok || selector.Sel.Name != "NewBlock" {
				return true
			}
			if pkg, ok := selector.X.(*ast.Ident); ok && pkg.Name == "objc" {
				t.Errorf("%s: use objcblock.New, not objc.NewBlock", files.Position(selector.Pos()))
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
