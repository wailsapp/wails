package viewgen

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// RemoveProperty takes a fluidui.Property field off a model, then syncs. Only a field
// nobody has touched goes: one with a comment, or that code or a view anywhere in
// the project still uses, is refused and nothing is written, as is one no longer
// of kind, when kind is given.
func RemoveProperty(dir, ref, kind string) error {
	model, name, err := parseRef(dir, ref)
	if err != nil {
		return err
	}
	files, err := readSources(dir)
	if err != nil {
		return err
	}
	file, field, err := removableProperty(files, model, name, kind)
	if err != nil {
		return err
	}
	if err := refuseUsed(dir, files, model, name, ""); err != nil {
		return err
	}
	start, end := file.offset(field.Pos()), file.offset(field.End())
	line, after := file.lineStart(start), file.lineEnd(end)
	if (line == 0 || file.text[line-1] == '\n') && strings.TrimSpace(string(file.text[end:after])) == "" {
		start, end = line, after
	}
	record, _ := structOf(types.ExprString(propertyValue(field.Type, uiAlias(file.ast))))
	err = finishRemove(dir, file, start, end, func(f *sourceFile) error {
		if analysed(f, files, model).kinds[name] != "" {
			return fmt.Errorf("%s: %s would still be there, so nothing was written", f.path, name)
		}
		return nil
	})
	if err == nil && record != "" {
		removeStubRecord(dir, record)
	}
	return err
}

// removeStubRecord takes away the struct AddProperty wrote once nothing uses it, so
// that undoing a property leaves the file as it was. Anything else about it means a
// person has been there, and it stays. It is a tidy: a failure leaves a struct behind.
func removeStubRecord(dir, name string) {
	files, err := readSources(dir)
	if err != nil {
		return
	}
	file, spec, err := findType(files, name)
	if err != nil || spec == nil || file.generated || typeReached(files, spec, name) {
		return
	}
	for _, decl := range file.ast.Decls {
		general, ok := decl.(*ast.GenDecl)
		if !ok || !slices.Contains(general.Specs, ast.Spec(spec)) || general.Doc == nil {
			continue
		}
		start, end := file.offset(general.Doc.Pos()), file.lineEnd(file.offset(general.End()))
		if string(file.text[start:end]) != stubRecord(name) || refuseUsedOutside(dir, "", name) != nil {
			return
		}
		if bytes.HasSuffix(file.text[:start], []byte("\n\n")) {
			start--
		}
		_ = finishRemove(dir, file, start, end, func(*sourceFile) error { return nil })
		return
	}
}

// typeReached reports a name used anywhere in the views package beyond its declaration.
func typeReached(files []*sourceFile, declared *ast.TypeSpec, name string) bool {
	for _, file := range files {
		if file.generated {
			continue
		}
		reached := false
		ast.Inspect(file.ast, func(node ast.Node) bool {
			if ident, ok := node.(*ast.Ident); ok && ident.Name == name && ident != declared.Name {
				reached = true
			}
			return !reached
		})
		if reached {
			return true
		}
	}
	return false
}

// removableProperty is what the declaration alone says about removing a property.
func removableProperty(files []*sourceFile, model, name, kind string) (*sourceFile, *ast.Field, error) {
	file, spec, err := findType(files, model)
	if err != nil {
		return nil, nil, err
	}
	field := findField(spec, name)
	found := ""
	if field != nil {
		found = recordedKind(files, field.Type, uiAlias(file.ast))
	}
	switch {
	case found == "":
		return nil, nil, fmt.Errorf("%s has no property %s", model, name)
	case file.generated:
		return nil, nil, fmt.Errorf("%s is in %s, which is generated, so it cannot be removed here", name, file.path)
	case len(field.Names) != 1:
		return nil, nil, fmt.Errorf("%s shares its declaration in %s, so it was kept", name, file.path)
	case field.Doc != nil || field.Comment != nil:
		return nil, nil, fmt.Errorf("%s has a comment in %s, so it was kept", name, file.path)
	case kind != "" && found != kind:
		return nil, nil, fmt.Errorf("%s is no longer a %s property in %s, so it was kept", name, kind, file.path)
	}
	return file, field, nil
}

// RemoveAction takes an action off a model, then syncs. Only the stub AddAction
// writes goes: an action with anything in it, or that code or a view anywhere in
// the project still uses, is refused and nothing is written.
func RemoveAction(dir, ref string) error {
	f, fn, model, name, err := editableMethod(dir, ref)
	if err != nil {
		return err
	}
	if !isStub(f, fn) {
		return fmt.Errorf("%s has been written in %s, so it was kept", name, f.path)
	}
	files, err := readSources(dir)
	if err != nil {
		return err
	}
	if err := refuseUsed(dir, files, model, name, ""); err != nil {
		return err
	}
	start, end := methodRange(f, fn)
	end = f.lineEnd(end)
	if bytes.HasSuffix(f.text[:start], []byte("\n\n")) {
		start--
	}
	return finishRemove(dir, f, start, end, func(f *sourceFile) error {
		if _, fn := findMethod([]*sourceFile{f}, model, name); fn != nil {
			return fmt.Errorf("%s: %s would still be there, so nothing was written", f.path, name)
		}
		return nil
	})
}

func finishRemove(dir string, file *sourceFile, start, end int, verify func(*sourceFile) error) error {
	if err := file.splice(start, end, ""); err != nil {
		return err
	}
	file.fixImports()
	if err := file.commit(verify); err != nil {
		return err
	}
	if _, err := Sync(dir); err != nil {
		return fmt.Errorf("%s was written, but sync failed: %w", file.path, err)
	}
	return nil
}

func findField(spec *ast.TypeSpec, name string) *ast.Field {
	if spec == nil {
		return nil
	}
	structure, ok := spec.Type.(*ast.StructType)
	if !ok {
		return nil
	}
	for _, field := range structure.Fields.List {
		if len(field.Names) > 0 && slices.Contains(fieldNames(field), name) {
			return field
		}
	}
	return nil
}

// isStub reports the body and one-line comment AddAction writes.
func isStub(f *sourceFile, fn *ast.FuncDecl) bool {
	if fn.Doc != nil && (len(fn.Doc.List) != 1 || !strings.HasPrefix(fn.Doc.List[0].Text, "// "+fn.Name.Name+" ")) {
		return false
	}
	for _, group := range f.ast.Comments {
		if group.Pos() > fn.Body.Pos() && group.End() < fn.Body.End() {
			return false
		}
	}
	if len(fn.Body.List) != 1 {
		return false
	}
	result, ok := fn.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(result.Results) != 1 {
		return false
	}
	ident, ok := result.Results[0].(*ast.Ident)
	return ok && ident.Name == "nil"
}

// MemberUse is what the removal of one of a model's members would meet.
type MemberUse struct {
	// Name is the member as the manifest and the views know it.
	Name     string `json:"name"`
	Property bool   `json:"property"`
	// Used means something in the project reaches it.
	Used bool `json:"used"`
	// Refusal is why RemoveProperty or RemoveAction would say no, if it would.
	Refusal string `json:"refusal,omitempty"`
}

// Uses asks what a removal finds out by trying, of every member of the model a view
// pairs with, and writes nothing. It goes through the same checks, so what it calls
// removable is what is removed. The view itself is not read: whoever asks may hold
// a newer version than the file, as Constructor does.
func Uses(dir, view string) ([]MemberUse, error) {
	view = filepath.Base(view)
	name := upperFirst(strings.TrimSuffix(view, viewSuffix))
	if err := requireView(dir, name); err != nil {
		return nil, err
	}
	files, err := readSources(dir)
	if err != nil {
		return nil, err
	}
	members := &model{name: name, kinds: map[string]string{}, structs: structsIn(asts(files))}
	for _, file := range files {
		if !file.generated {
			members.read(file.ast)
		}
	}
	uses := []MemberUse{}
	add := func(field string, property bool, refused error) {
		use := MemberUse{Name: manifestName(name, field), Property: property}
		// Being used comes first: it is what decides whether the member is unused,
		// whatever else would stop it going.
		reached := refuseUsed(dir, files, name, field, view)
		var used *usedError
		use.Used = errors.As(reached, &used)
		if reached != nil {
			refused = reached
		}
		if refused != nil {
			use.Refusal = refused.Error()
		}
		uses = append(uses, use)
	}
	for _, property := range members.properties {
		_, _, refused := removableProperty(files, name, property.field, "")
		add(property.field, true, refused)
	}
	for _, action := range members.actions {
		add(action.field, false, actionRefusal(files, name, action.field))
	}
	return uses, nil
}

// actionRefusal is what the method alone says about removing an action.
func actionRefusal(files []*sourceFile, model, name string) error {
	f, fn := findMethod(files, model, name)
	switch {
	case fn == nil:
		return fmt.Errorf("%s has no method %s", model, name)
	case f.generated:
		return fmt.Errorf("%s is in %s, which is generated, so it cannot be edited here", name, f.path)
	case !isStub(f, fn):
		return fmt.Errorf("%s has been written in %s, so it was kept", name, f.path)
	}
	return nil
}

// usedError is a refusal because something reaches the member, as opposed to one
// because of what the member is.
type usedError struct{ message string }

func (e *usedError) Error() string { return e.message }

// refuseUsed reports a member something still reaches: a view by its manifest name,
// or Go anywhere in the project by the member's name on anything, which errs
// towards keeping it. A view named skip is not read.
func refuseUsed(dir string, files []*sourceFile, model, name, skip string) error {
	views, err := filepath.Glob(filepath.Join(dir, "*"+viewSuffix))
	if err != nil {
		return err
	}
	quoted := []byte(strconv.Quote(manifestName(model, name)))
	for _, view := range views {
		if filepath.Base(view) == skip {
			continue
		}
		data, err := os.ReadFile(view)
		if err != nil {
			return err
		}
		if bytes.Contains(data, quoted) {
			return &usedError{fmt.Sprintf("%s still uses %s, so it was kept", filepath.Base(view), manifestName(model, name))}
		}
	}
	for _, f := range files {
		if f.generated {
			continue
		}
		if line := usedAt(f, model, name); line > 0 {
			return &usedError{fmt.Sprintf("%s:%d uses %s, so it was kept", f.path, line, name)}
		}
	}
	return refuseUsedOutside(dir, model, name)
}

// usedAt is the line of a file that reaches a member, or zero. A key counts only
// in a literal of the model, or one whose type is left out, so that the Name of
// application.Options is not taken for a property.
func usedAt(f *sourceFile, model, name string) int {
	var found *ast.Ident
	ast.Inspect(f.ast, func(node ast.Node) bool {
		switch value := node.(type) {
		case *ast.SelectorExpr:
			if value.Sel.Name == name {
				found = value.Sel
			}
		case *ast.CompositeLit:
			if !namesModel(value.Type, model) {
				break
			}
			for _, element := range value.Elts {
				if pair, ok := element.(*ast.KeyValueExpr); ok {
					if key, ok := pair.Key.(*ast.Ident); ok && key.Name == name {
						found = key
					}
				}
			}
		}
		return found == nil
	})
	if found == nil {
		return 0
	}
	return f.lineOf(f.offset(found.Pos()))
}

func namesModel(kind ast.Expr, model string) bool {
	switch value := kind.(type) {
	case nil:
		return true
	case *ast.Ident:
		return value.Name == model
	case *ast.SelectorExpr:
		return value.Sel.Name == model
	}
	return false
}

// notProjectGo are folders a project holds that its models cannot be reached from:
// build/ is packaging, generated for every platform, and the rest are not its Go.
var notProjectGo = []string{"bin", "build", "frontend", "node_modules", "testdata", "vendor"}

// refuseUsedOutside looks through the project's Go beyond the views package, and at
// that package's tests, which readSources leaves out. Nothing here has to compile:
// a file that does not parse is read as text, and mentioning the name keeps it.
func refuseUsedOutside(dir, model, name string) error {
	views, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	root := filepath.Dir(views)
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		return nil // Not laid out as a project: there is nothing around the views.
	}
	var refused error
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() {
			return skipFolder(root, path, entry.Name())
		}
		if !strings.HasSuffix(path, ".go") || filepath.Dir(path) == views && !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		refused = refuseUsedIn(root, path, model, name)
		if refused != nil {
			return filepath.SkipAll
		}
		return nil
	})
	if err != nil {
		return err
	}
	return refused
}

func skipFolder(root, path, name string) error {
	if path == root {
		return nil
	}
	if strings.HasPrefix(name, ".") || slices.Contains(notProjectGo, name) {
		return filepath.SkipDir
	}
	if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
		return filepath.SkipDir // A module of its own.
	}
	return nil
}

func refuseUsedIn(root, path, model, name string) error {
	f, err := loadSource(path)
	if err != nil {
		return nil
	}
	shown := path
	if relative, err := filepath.Rel(root, path); err == nil {
		shown = filepath.ToSlash(relative)
	}
	f.fset = token.NewFileSet()
	if f.ast, err = parser.ParseFile(f.fset, path, f.text, parser.SkipObjectResolution); err != nil {
		if bytes.Contains(f.text, []byte(name)) {
			return &usedError{fmt.Sprintf("%s does not parse and mentions %s, so it was kept", shown, name)}
		}
		return nil
	}
	if ast.IsGenerated(f.ast) {
		return nil
	}
	if line := usedAt(f, model, name); line > 0 {
		return &usedError{fmt.Sprintf("%s:%d uses %s, so it was kept", shown, line, name)}
	}
	return nil
}
