package main

import (
	"embed"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"runtime"
	"strings"
)

//go:embed demos.go demos_*.go
var demoFiles embed.FS

// sourceOf returns the exact source of a demo function from the embedded
// demo files, so the Code tab can never drift from what runs.
func sourceOf(fn any) (string, error) {
	full := runtime.FuncForPC(reflect.ValueOf(fn).Pointer()).Name()
	name := full[strings.LastIndex(full, ".")+1:]
	files, err := demoFiles.ReadDir(".")
	if err != nil {
		return "", err
	}
	for _, entry := range files {
		src, err := demoFiles.ReadFile(entry.Name())
		if err != nil {
			return "", err
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, entry.Name(), src, parser.ParseComments)
		if err != nil {
			return "", err
		}
		for _, decl := range file.Decls {
			if d, ok := decl.(*ast.FuncDecl); ok && d.Recv == nil && d.Name.Name == name {
				return string(src[fset.Position(d.Pos()).Offset:fset.Position(d.End()).Offset]), nil
			}
		}
	}
	return "", fmt.Errorf("demo %s is not in the demo files", name)
}
