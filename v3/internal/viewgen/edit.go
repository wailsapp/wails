package viewgen

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/scanner"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// MemberLocation says where a model's member lives.
type MemberLocation struct {
	Name string `json:"name"` // the manifest name, such as notes.save
	File string `json:"file"` // the file, joined to the views directory, with forward slashes
	Line int    `json:"line"`
}

// Method is an action's source, from its doc comment to its closing brace. Hash
// identifies the file it was read from: WriteMethod refuses any other.
type Method struct {
	MemberLocation
	Source string `json:"source"`
	Hash   string `json:"hash"`
}

var errChanged = errors.New("changed since it was read, so nothing was written")

// PropertyKinds lists the plain types a property can hold. A property can also hold
// a struct beside the views, as Note, or rows of one, as []Note.
func PropertyKinds() []string { return []string{"string", "bool", "float64", "[]string"} }

// sourceFile is a Go file in the views directory. An all-CRLF file is edited as
// LF, which is what go/format emits, and turned back as it is written.
type sourceFile struct {
	path      string
	disk      []byte // what was read; nil for a file that does not exist yet
	text      []byte
	crlf      bool
	tidy      bool // gofmt would not change it, so gofmt can tidy what is added
	generated bool
	fset      *token.FileSet
	ast       *ast.File
	// typed is the import block as a person wrote it, which stays as it is unless
	// what it imports has to change.
	typed       []byte
	typedImport []string
}

// loadSource reads a file without looking at what it says, which is all a file
// with a syntax error can be asked for.
func loadSource(path string) (*sourceFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	f := &sourceFile{path: path, disk: data, text: data}
	lines := bytes.Count(data, []byte("\n"))
	if lines > 0 && bytes.Count(data, []byte("\r\n")) == lines {
		f.crlf, f.text = true, bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	}
	return f, nil
}

func readSource(path string) (*sourceFile, error) {
	f, err := loadSource(path)
	if err != nil {
		return nil, err
	}
	if err := f.parse(); err != nil {
		return nil, err
	}
	formatted, err := format.Source(f.text)
	f.tidy = err == nil && bytes.Equal(formatted, f.text)
	f.generated = filepath.Base(path) == GeneratedFile || ast.IsGenerated(f.ast)
	return f, nil
}

func (f *sourceFile) parse() error {
	f.fset = token.NewFileSet()
	parsed, err := parser.ParseFile(f.fset, f.path, f.text, parser.ParseComments)
	if err != nil {
		return err
	}
	f.ast = parsed
	return nil
}

// readSources parses every file Analyse would. A file that does not parse stops
// everything, because nothing can be said about the package it belongs to; the
// generated file is the exception, as the next sync replaces it.
func readSources(dir string) ([]*sourceFile, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []*sourceFile
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := readSource(filepath.Join(dir, name))
		if err != nil {
			if name == GeneratedFile {
				continue
			}
			return nil, fmt.Errorf("nothing was written: %w", firstError(err))
		}
		files = append(files, file)
	}
	return files, nil
}

// firstError shortens a parse failure to its first problem.
func firstError(err error) error {
	var list scanner.ErrorList
	if errors.As(err, &list) && len(list) > 0 {
		return list[0]
	}
	return err
}

func (f *sourceFile) offset(pos token.Pos) int { return f.fset.File(pos).Offset(pos) }

func (f *sourceFile) lineOf(offset int) int { return 1 + bytes.Count(f.text[:offset], []byte("\n")) }

func (f *sourceFile) hash() string {
	sum := sha256.Sum256(f.disk)
	return hex.EncodeToString(sum[:])
}

// splice replaces a byte range of the text and parses the result.
func (f *sourceFile) splice(start, end int, text string) error {
	f.text = slices.Concat(f.text[:start], []byte(text), f.text[end:])
	if err := f.parse(); err != nil {
		return fmt.Errorf("the edit would not parse, so nothing was written: %w", firstError(err))
	}
	return nil
}

// commit checks the edited text and writes it. Text that was already gofmt-clean
// stays clean, which realigns the struct it was added to and nothing else; a file
// kept in some other layout is left in it.
func (f *sourceFile) commit(verify func(*sourceFile) error) error {
	formatted, err := format.Source(f.text)
	if err != nil {
		return fmt.Errorf("%s: the edit would not format, so nothing was written: %w", f.path, err)
	}
	if f.tidy {
		f.text = formatted
	}
	if err := f.parse(); err != nil {
		return fmt.Errorf("the edit would not parse, so nothing was written: %w", firstError(err))
	}
	f.restoreTypedImports()
	if err := verify(f); err != nil {
		return err
	}
	return f.store()
}

// store writes the text as it stands, unless the file changed since it was read.
func (f *sourceFile) store() error {
	output := f.text
	if f.crlf {
		output = bytes.ReplaceAll(output, []byte("\n"), []byte("\r\n"))
	}
	current, err := os.ReadFile(f.path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if !bytes.Equal(current, f.disk) {
		return fmt.Errorf("%s %w", f.path, errChanged)
	}
	return writeSource(f.path, output, f.disk != nil)
}

// writeSource keeps the file's mode, and writes through a symbolic link rather
// than replacing it.
func writeSource(path string, data []byte, exists bool) error {
	if !exists {
		return writeAtomic(path, data)
	}
	target, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	info, err := os.Stat(target)
	if err != nil {
		return err
	}
	if err := writeAtomic(target, data); err != nil {
		return err
	}
	return os.Chmod(target, info.Mode())
}

// parseRef splits model.Name, accepting the manifest's lower-case form of either
// part. The model must pair with a view file, or nothing would ever register it.
func parseRef(dir, ref string) (string, string, error) {
	model, name, ok := strings.Cut(ref, ".")
	if !ok || model == "" || name == "" {
		return "", "", fmt.Errorf("%q must be <model>.<Name>, such as notes.Save", ref)
	}
	model, name = upperFirst(model), upperFirst(name)
	if !token.IsIdentifier(name) || !token.IsExported(name) {
		return "", "", fmt.Errorf("%q cannot be a name a view uses: it must be a letter followed by letters and digits", name)
	}
	if err := requireView(dir, model); err != nil {
		return "", "", err
	}
	return model, name, nil
}

// requireView says when no view pairs with a model.
func requireView(dir, model string) error {
	views, err := filepath.Glob(filepath.Join(dir, "*"+viewSuffix))
	if err != nil {
		return err
	}
	var known []string
	for _, view := range views {
		base := strings.TrimSuffix(filepath.Base(view), viewSuffix)
		if upperFirst(base) == model {
			return nil
		}
		known = append(known, base)
	}
	return fmt.Errorf("no view pairs with %s; the views here are: %s", model, strings.Join(known, ", "))
}

func manifestName(model, member string) string { return lowerFirst(model) + "." + lowerFirst(member) }

func findType(files []*sourceFile, model string) (*sourceFile, *ast.TypeSpec, error) {
	var file *sourceFile
	var found *ast.TypeSpec
	for _, f := range files {
		for _, decl := range f.ast.Decls {
			general, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range general.Specs {
				if typed, ok := spec.(*ast.TypeSpec); ok && typed.Name.Name == model {
					if file != nil {
						return nil, nil, fmt.Errorf("%s is declared in both %s and %s, so it is not clear which to change", model, file.path, f.path)
					}
					file, found = f, typed
				}
			}
		}
	}
	return file, found, nil
}

func findMethod(files []*sourceFile, model, name string) (*sourceFile, *ast.FuncDecl) {
	for _, f := range files {
		for _, decl := range f.ast.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == name && receiverType(fn) == model {
				return f, fn
			}
		}
	}
	return nil, nil
}

func receiverType(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) != 1 {
		return ""
	}
	receiver := fn.Recv.List[0].Type
	if pointer, ok := receiver.(*ast.StarExpr); ok {
		receiver = pointer.X
	}
	if ident, ok := receiver.(*ast.Ident); ok {
		return ident.Name
	}
	return ""
}

// embeddedName is what an embedded field is called.
func embeddedName(expression ast.Expr) string {
	switch value := expression.(type) {
	case *ast.Ident:
		return value.Name
	case *ast.StarExpr:
		return embeddedName(value.X)
	case *ast.SelectorExpr:
		return value.Sel.Name
	case *ast.IndexExpr:
		return embeddedName(value.X)
	case *ast.IndexListExpr:
		return embeddedName(value.X)
	}
	return ""
}

func fieldNames(field *ast.Field) []string {
	if len(field.Names) == 0 {
		return []string{embeddedName(field.Type)}
	}
	names := make([]string, len(field.Names))
	for i, ident := range field.Names {
		names[i] = ident.Name
	}
	return names
}

// refuseTaken reports a name already used on the model. Go gives fields and
// methods one namespace, so a member of either kind stops a new one of the other.
func refuseTaken(files []*sourceFile, model, name string) error {
	file, spec, err := findType(files, model)
	if err != nil {
		return err
	}
	if spec != nil {
		if structure, ok := spec.Type.(*ast.StructType); ok {
			for _, field := range structure.Fields.List {
				if !slices.Contains(fieldNames(field), name) {
					continue
				}
				if value := propertyValue(field.Type, uiAlias(file.ast)); value != nil {
					return fmt.Errorf("%s already has a property %s (%s)", model, name, types.ExprString(value))
				}
				return fmt.Errorf("%s already has a field %s", model, name)
			}
		}
	}
	if _, fn := findMethod(files, model, name); fn != nil {
		if isAction(fn, model) {
			return fmt.Errorf("%s already has an action %s", model, name)
		}
		return fmt.Errorf("%s already has a method %s that is not func() error", model, name)
	}
	return nil
}

// ensureModel finds the file holding the model's struct. A model that does not
// exist yet is added to the file named after its view, created if need be.
func ensureModel(dir string, files []*sourceFile, model string) (*sourceFile, error) {
	file, spec, err := findType(files, model)
	if err != nil {
		return nil, err
	}
	if spec != nil {
		switch {
		case file.generated:
			return nil, fmt.Errorf("%s is declared in %s, which is generated, so it cannot be added to", model, file.path)
		case spec.TypeParams != nil:
			return nil, fmt.Errorf("%s has type parameters, so a view cannot use it", model)
		case spec.Assign.IsValid():
			return nil, fmt.Errorf("%s is an alias, so nothing can be added to it", model)
		}
		if _, ok := spec.Type.(*ast.StructType); !ok {
			return nil, fmt.Errorf("%s in %s is not a struct, so it cannot hold properties", model, file.path)
		}
		return file, nil
	}
	lower := lowerFirst(model)
	declaration := fmt.Sprintf("// %s holds the state and actions of %s%s.\ntype %s struct {\n}\n", model, lower, viewSuffix, model)
	path := filepath.Join(dir, lower+".go")
	for _, candidate := range files {
		if candidate.path != path {
			continue
		}
		if candidate.generated {
			return nil, fmt.Errorf("%s is generated, so %s cannot be added to it", path, model)
		}
		return candidate, candidate.splice(len(candidate.text), len(candidate.text), tail(candidate.text)+declaration)
	}
	created := &sourceFile{path: path, tidy: true, text: []byte("package " + packageName(dir, files) + "\n\n" + declaration)}
	return created, created.parse()
}

func packageName(dir string, files []*sourceFile) string {
	for _, f := range files {
		if filepath.Base(f.path) != GeneratedFile {
			return f.ast.Name.Name
		}
	}
	return filepath.Base(dir)
}

// tail is what separates a file's text from a declaration added after it.
func tail(text []byte) string {
	switch {
	case len(text) == 0, bytes.HasSuffix(text, []byte("\n\n")):
		return ""
	case bytes.HasSuffix(text, []byte("\n")):
		return "\n"
	}
	return "\n\n"
}

// ensureImport makes sure the file imports the fluidui package, and returns what the
// file calls it.
func ensureImport(f *sourceFile) (string, error) {
	if alias := uiAlias(f.ast); alias != "" {
		return alias, nil
	}
	for _, spec := range f.ast.Imports {
		path, _ := strconv.Unquote(spec.Path.Value)
		if spec.Name != nil && spec.Name.Name == "fluidui" || spec.Name == nil && filepath.Base(path) == "fluidui" {
			return "", fmt.Errorf("%s already imports %s as fluidui; give it another name and try again", f.path, path)
		}
	}
	line := strconv.Quote(uiImportPath)
	var last *ast.GenDecl
	for _, decl := range f.ast.Decls {
		if general, ok := decl.(*ast.GenDecl); ok && general.Tok == token.IMPORT {
			last = general
		}
	}
	if last != nil && last.Rparen.IsValid() {
		at, text := f.lineStart(f.offset(last.Rparen)), "\t"+line+"\n"
		if f.text[at-1] != '\n' {
			text = "\n" + text
		}
		return "fluidui", f.splice(at, at, text)
	}
	end := f.ast.Name.End()
	if last != nil {
		end = last.End()
	}
	at := f.lineEnd(f.offset(end))
	return "fluidui", f.splice(at, at, "\nimport "+line+"\n")
}

// lineStart is the start of offset's line when only indent precedes it there.
func (f *sourceFile) lineStart(offset int) int {
	at := offset
	for at > 0 && (f.text[at-1] == ' ' || f.text[at-1] == '\t') {
		at--
	}
	if at == 0 || f.text[at-1] == '\n' {
		return at
	}
	return offset
}

// lineEnd is just past the newline ending offset's line.
func (f *sourceFile) lineEnd(offset int) int {
	if at := bytes.IndexByte(f.text[offset:], '\n'); at >= 0 {
		return offset + at + 1
	}
	return len(f.text)
}

// insertField puts a property after the last property, so a block of state stays
// together, and otherwise after the last field. A struct written on one line has
// its closing brace pushed down.
func insertField(f *sourceFile, structure *ast.StructType, alias, text string) error {
	closing := f.offset(structure.Fields.Closing)
	var after *ast.Field
	for _, field := range structure.Fields.List {
		if propertyValue(field.Type, alias) != nil {
			after = field
		}
	}
	if fields := structure.Fields.List; after == nil && len(fields) > 0 {
		after = fields[len(fields)-1]
	}
	if after == nil {
		at := f.lineStart(closing)
		if f.text[at-1] != '\n' {
			return f.splice(at, at, "\n\t"+text+"\n")
		}
		return f.splice(at, at, "\t"+text+"\n")
	}
	end := after.End()
	if after.Comment != nil {
		end = after.Comment.End()
	}
	start := f.offset(after.Pos())
	indent := string(f.text[f.lineStart(start):start])
	if indent == "" {
		indent = "\t"
	}
	if at := f.lineEnd(f.offset(end)); at <= closing {
		return f.splice(at, at, indent+text+"\n")
	}
	return f.splice(closing, closing, "\n"+indent+text+"\n")
}

// structOf is the struct a property's kind names: Note, for Note or []Note.
func structOf(kind string) (string, bool) {
	name := strings.TrimPrefix(kind, "[]")
	if slices.Contains(PropertyKinds(), kind) || !token.IsIdentifier(name) || !token.IsExported(name) {
		return "", false
	}
	return name, true
}

// stubRecord is the struct AddProperty writes for a name that has none: an ID, because
// a row needs something that tells it from one with the same text, and a title to
// show. RemoveProperty takes it away again, unless a person has changed it.
func stubRecord(name string) string {
	return fmt.Sprintf("// %s is one record. ID identifies it, so keep it unique and unchanging: a list\n// follows its rows, and finds the chosen one, by this and never by what they say.\ntype %s struct {\n\tID    string\n\tTitle string\n}\n", name, name)
}

// ensureRecord adds the struct a property needs to the file holding the model.
func ensureRecord(dir string, files []*sourceFile, file *sourceFile, model, name string) error {
	if name == model || requireView(dir, name) == nil {
		return fmt.Errorf("%s is the state of a view, so it cannot be a row; choose another name", name)
	}
	found, spec, err := findType(withFile(files, file), name)
	switch {
	case err != nil:
		return err
	case spec == nil:
		return file.splice(len(file.text), len(file.text), tail(file.text)+stubRecord(name))
	}
	if _, ok := spec.Type.(*ast.StructType); !ok {
		return fmt.Errorf("%s in %s is not a struct, so a property cannot hold its fields", name, found.path)
	}
	return nil
}

// withFile adds a file that may be new.
func withFile(files []*sourceFile, file *sourceFile) []*sourceFile {
	if slices.Contains(files, file) {
		return files
	}
	return append(slices.Clone(files), file)
}

// AddProperty adds an exported fluidui.Property field to the model paired with a view,
// creating the model if it has none, then syncs. ref is <model>.<Name>, and kind is
// one of PropertyKinds, or a struct beside the views as Note or []Note. A struct that
// does not exist yet is written with an ID and a Title.
func AddProperty(dir, ref, kind string) (MemberLocation, error) {
	model, name, err := parseRef(dir, ref)
	if err != nil {
		return MemberLocation{}, err
	}
	record, isRecord := structOf(kind)
	if !isRecord && !slices.Contains(PropertyKinds(), kind) {
		return MemberLocation{}, fmt.Errorf("%q is not a property type; use one of %s, or a struct such as Note or []Note", kind, strings.Join(PropertyKinds(), ", "))
	}
	files, err := readSources(dir)
	if err != nil {
		return MemberLocation{}, err
	}
	if err := refuseTaken(files, model, name); err != nil {
		return MemberLocation{}, err
	}
	file, err := ensureModel(dir, files, model)
	if err != nil {
		return MemberLocation{}, err
	}
	if isRecord {
		if err := ensureRecord(dir, files, file, model, record); err != nil {
			return MemberLocation{}, err
		}
	}
	alias, err := ensureImport(file)
	if err != nil {
		return MemberLocation{}, err
	}
	_, spec, err := findType([]*sourceFile{file}, model)
	if err != nil {
		return MemberLocation{}, err
	}
	field := fmt.Sprintf("%s %s.Property[%s]", name, alias, kind)
	if err := insertField(file, spec.Type.(*ast.StructType), alias, field); err != nil {
		return MemberLocation{}, err
	}
	if err := file.commit(requireProperty(files, model, name, kind)); err != nil {
		return MemberLocation{}, err
	}
	return finishAdd(dir, model, name, file)
}

// AddAction adds an exported func() error method to the model paired with a view,
// creating the model if it has none, then syncs. trigger finishes the sentence of
// the method's comment, such as "runs when the Save button is clicked".
func AddAction(dir, ref, trigger string) (MemberLocation, error) {
	return AddActionTaking(dir, ref, trigger, "")
}

// AddActionTaking adds an action that is given a value: func(row Note) error for the
// struct taken, which is what a list's row passes. An empty taken is AddAction.
func AddActionTaking(dir, ref, trigger, taken string) (MemberLocation, error) {
	model, name, err := parseRef(dir, ref)
	if err != nil {
		return MemberLocation{}, err
	}
	files, err := readSources(dir)
	if err != nil {
		return MemberLocation{}, err
	}
	if err := refuseTaken(files, model, name); err != nil {
		return MemberLocation{}, err
	}
	file, err := ensureModel(dir, files, model)
	if err != nil {
		return MemberLocation{}, err
	}
	parameter := ""
	if taken != "" {
		if _, known := structsIn(asts(withFile(files, file)))[taken]; !known {
			return MemberLocation{}, fmt.Errorf("there is no struct %s beside the views for %s to take", taken, name)
		}
		parameter = "row " + taken
		if trigger == "" {
			trigger = "runs with the row a person chose."
		}
	}
	stub := fmt.Sprintf("// %s %s\nfunc (%s *%s) %s(%s) error {\n\treturn nil\n}\n", name, sentence(trigger, model), receiverName(files, model), model, name, parameter)
	if err := file.splice(len(file.text), len(file.text), tail(file.text)+stub); err != nil {
		return MemberLocation{}, err
	}
	if err := file.commit(requireAction(files, model, name)); err != nil {
		return MemberLocation{}, err
	}
	return finishAdd(dir, model, name, file)
}

// recordedKind is a property's kind, knowing the structs in files.
func recordedKind(files []*sourceFile, expression ast.Expr, alias string) string {
	return (&model{structs: structsIn(asts(files))}).propertyKind(expression, alias)
}

func asts(files []*sourceFile) []*ast.File {
	parsed := make([]*ast.File, 0, len(files))
	for _, file := range files {
		parsed = append(parsed, file.ast)
	}
	return parsed
}

// sentence makes one line of comment out of what triggers an action.
func sentence(trigger, model string) string {
	text := strings.Join(strings.Fields(trigger), " ")
	if text == "" {
		return fmt.Sprintf("is an action %s%s can call.", lowerFirst(model), viewSuffix)
	}
	if last := text[len(text)-1]; last != '.' && last != '!' && last != '?' {
		text += "."
	}
	return text
}

// receiverName follows the methods the model already has. A model with none takes the
// first letter of its name, as Go code does and as the templates' models are written.
func receiverName(files []*sourceFile, model string) string {
	for _, f := range files {
		for _, decl := range f.ast.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && receiverType(fn) == model && len(fn.Recv.List[0].Names) == 1 {
				if name := fn.Recv.List[0].Names[0].Name; name != "_" {
					return name
				}
			}
		}
	}
	if first, _ := utf8.DecodeRuneInString(model); unicode.IsLetter(first) {
		return string(unicode.ToLower(first))
	}
	return "m"
}

// analysed reads a file the way Analyse will, so what was added is what the
// manifest lists. files says which structs there are, as f has changed.
func analysed(f *sourceFile, files []*sourceFile, name string) *model {
	m := &model{name: name, kinds: map[string]string{}, structs: structsIn(append(asts(files), f.ast))}
	m.read(f.ast)
	return m
}

func requireProperty(files []*sourceFile, model, name, kind string) func(*sourceFile) error {
	return func(f *sourceFile) error {
		if analysed(f, files, model).kinds[name] != kind {
			return fmt.Errorf("%s: the new property would not be recognised, so nothing was written", f.path)
		}
		return nil
	}
}

func requireAction(files []*sourceFile, model, name string) func(*sourceFile) error {
	return func(f *sourceFile) error {
		if !slices.ContainsFunc(analysed(f, files, model).actions, func(a action) bool { return a.field == name }) {
			return fmt.Errorf("%s: the action would not be recognised, so nothing was written", f.path)
		}
		return nil
	}
}

func finishAdd(dir, model, name string, file *sourceFile) (MemberLocation, error) {
	if _, err := Sync(dir); err != nil {
		return MemberLocation{}, fmt.Errorf("%s was written, but sync failed: %w", file.path, err)
	}
	return LocateMember(dir, model+"."+name)
}

// LocateMember finds a model's field or method.
func LocateMember(dir, ref string) (MemberLocation, error) {
	model, name, err := parseRef(dir, ref)
	if err != nil {
		return MemberLocation{}, err
	}
	files, err := readSources(dir)
	if err != nil {
		return MemberLocation{}, err
	}
	location := MemberLocation{Name: manifestName(model, name)}
	if f, fn := findMethod(files, model, name); fn != nil {
		location.File, location.Line = filepath.ToSlash(f.path), f.lineOf(f.offset(fn.Pos()))
		return location, nil
	}
	file, spec, err := findType(files, model)
	if err != nil {
		return MemberLocation{}, err
	}
	if spec != nil {
		if structure, ok := spec.Type.(*ast.StructType); ok {
			for _, field := range structure.Fields.List {
				for _, ident := range field.Names {
					if ident.Name == name {
						location.File, location.Line = filepath.ToSlash(file.path), file.lineOf(file.offset(ident.Pos()))
						return location, nil
					}
				}
			}
		}
	}
	return MemberLocation{}, fmt.Errorf("%s has no property or action %s in %s", model, name, dir)
}

func methodRange(f *sourceFile, fn *ast.FuncDecl) (int, int) {
	start := fn.Pos()
	if fn.Doc != nil {
		start = fn.Doc.Pos()
	}
	return f.offset(start), f.offset(fn.End())
}

// editableMethod finds an action that may be changed, or says why not.
func editableMethod(dir, ref string) (*sourceFile, *ast.FuncDecl, string, string, error) {
	model, name, err := parseRef(dir, ref)
	if err != nil {
		return nil, nil, "", "", err
	}
	files, err := readSources(dir)
	if err != nil {
		return nil, nil, "", "", err
	}
	f, fn := findMethod(files, model, name)
	switch {
	case fn == nil:
		return nil, nil, "", "", fmt.Errorf("%s has no method %s in %s", model, name, dir)
	case f.generated:
		return nil, nil, "", "", fmt.Errorf("%s is in %s, which is generated, so it cannot be edited here", name, f.path)
	case !isAction(fn, model) && actionTakes(files, fn, model) == "":
		return nil, nil, "", "", fmt.Errorf("%s in %s is not func() error, so it is not an action", name, f.path)
	}
	return f, fn, model, name, nil
}

// actionTakes is the struct an action is given, for one that is given a struct.
func actionTakes(files []*sourceFile, fn *ast.FuncDecl, name string) string {
	m := &model{name: name, structs: structsIn(asts(files))}
	found, ok := m.action(fn, "")
	if !ok {
		return ""
	}
	return found.argument
}

// ReadMethod returns an action's source.
func ReadMethod(dir, ref string) (Method, error) {
	f, fn, model, name, err := editableMethod(dir, ref)
	if err != nil {
		return Method{}, err
	}
	start, end := methodRange(f, fn)
	return Method{MemberLocation{manifestName(model, name), filepath.ToSlash(f.path), f.lineOf(start)}, string(f.text[start:end]), f.hash()}, nil
}

// WriteMethod replaces an action's byte range with source, which must parse as
// that same action. hash is what ReadMethod returned: anything else means the file
// changed, and nothing is written. Beyond the method only the imports change, to
// match what the file now uses.
func WriteMethod(dir, ref, source, hash string) (Method, error) {
	f, fn, model, name, err := editableMethod(dir, ref)
	if err != nil {
		return Method{}, err
	}
	if hash != f.hash() {
		return Method{}, fmt.Errorf("%s %w", f.path, errChanged)
	}
	start, end := methodRange(f, fn)
	text := strings.TrimRight(strings.ReplaceAll(source, "\r\n", "\n"), " \t\n")
	files, err := readSources(dir)
	if err != nil {
		return Method{}, err
	}
	if err := checkMethod(text, model, name, actionTakes(files, fn, model), f.path, f.lineOf(start)); err != nil {
		return Method{}, err
	}
	if err := f.splice(start, end, text); err != nil {
		return Method{}, err
	}
	f.fixImports()
	if err := f.commit(requireAction(files, model, name)); err != nil {
		return Method{}, err
	}
	if _, err := Sync(dir); err != nil {
		return Method{}, fmt.Errorf("%s was written, but sync failed: %w", f.path, err)
	}
	return ReadMethod(dir, ref)
}

// checkMethod parses the new source alone, so a mistake is reported at its line
// in the file, and a fragment that closes the method and opens another cannot pass
// as an edit of it.
func checkMethod(source, owner, name, taken, path string, line int) error {
	const header = "package p\n"
	parsed, err := parser.ParseFile(token.NewFileSet(), "", header+source, parser.ParseComments)
	if err != nil {
		var list scanner.ErrorList
		if !errors.As(err, &list) || len(list) == 0 {
			return err
		}
		message := fmt.Sprintf("%s:%d:%d: %s", path, line+list[0].Pos.Line-2, list[0].Pos.Column, list[0].Msg)
		if len(list) > 1 {
			message += fmt.Sprintf(" (and %d more)", len(list)-1)
		}
		return errors.New(message + "; nothing was written")
	}
	signature := fmt.Sprintf("func (m *%s) %s() error", owner, name)
	if taken != "" {
		signature = fmt.Sprintf("func (m *%s) %s(row %s) error", owner, name, taken)
	}
	if len(parsed.Decls) != 1 {
		return fmt.Errorf("this must be the one method, %s; nothing was written", signature)
	}
	fn, ok := parsed.Decls[0].(*ast.FuncDecl)
	if ok && taken != "" {
		found, typed := (&model{name: owner, structs: map[string][]Field{taken: nil}}).action(fn, "")
		ok = typed && found.argument == taken
	} else if ok {
		ok = isAction(fn, owner)
	}
	if !ok || fn.Name.Name != name {
		return fmt.Errorf("keep the signature %s, because views call it; nothing was written", signature)
	}
	return nil
}
