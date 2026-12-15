package constructor

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

const (
	maxAnalysisFileBytes  = 2 << 20
	maxAnalysisTotalBytes = 64 << 20
	maxAnalysisFiles      = 10000
)

var frontendEventCall = regexp.MustCompile(`\bEvents\s*\.\s*(On|Once|OnMultiple|Emit|Off)\s*\(\s*["'\x60]([^"'\x60\n]+)["'\x60]`)
var frontendEventObject = regexp.MustCompile(`\bEvents\s*\.\s*Emit\s*\(\s*\{\s*name\s*:\s*["'\x60]([^"'\x60\n]+)["'\x60]`)
var moduleLine = regexp.MustCompile(`(?m)^\s*module\s+([^\s]+)`)
var wailsVersion = regexp.MustCompile(`github\.com/wailsapp/wails/v3\s+(v[^\s]+)`)

var errAnalysisReadLimit = errors.New("analysis read limit exceeded")

// ProjectAnalysis is a read-only, syntax-based inventory of a Wails project.
// Source locations are relative to Directory and never contain generated
// bindings or files from ignored dependency/build folders.
type ProjectAnalysis struct {
	Directory    string            `json:"directory"`
	ModulePath   string            `json:"modulePath,omitempty"`
	WailsVersion string            `json:"wailsVersion,omitempty"`
	ConfigFiles  []string          `json:"configFiles"`
	AppConfig    map[string]string `json:"appConfig,omitempty"`
	Services     []AnalyzedService `json:"services"`
	Events       []AnalyzedEvent   `json:"events"`
	Warnings     []string          `json:"warnings"`
	FilesScanned int               `json:"filesScanned"`
	Partial      bool              `json:"partial"`
}

type AnalyzedService struct {
	Name            string           `json:"name"`
	Package         string           `json:"package,omitempty"`
	SourceDirectory string           `json:"sourceDirectory"`
	SourceFile      string           `json:"sourceFile"`
	Methods         []AnalyzedMethod `json:"methods"`
}

type AnalyzedMethod struct {
	Name       string `json:"name"`
	Signature  string `json:"signature,omitempty"`
	SourceFile string `json:"sourceFile"`
	Line       int    `json:"line"`
}

type AnalyzedEvent struct {
	Name       string       `json:"name"`
	SourceFile string       `json:"sourceFile"`
	Line       int          `json:"line"`
	Kind       string       `json:"kind"`
	Usages     []EventUsage `json:"usages,omitempty"`
}

type EventUsage struct {
	SourceFile string `json:"sourceFile"`
	Line       int    `json:"line"`
	Kind       string `json:"kind"`
}

// AnalyseProject inventories services and event references without executing
// code, downloading modules, or modifying the selected project. It is
// intentionally tolerant of incomplete projects and returns parse and size
// limitations as warnings alongside any facts it could discover.
func AnalyseProject(directory string) (*ProjectAnalysis, error) {
	if strings.TrimSpace(directory) == "" {
		return nil, fmt.Errorf("project directory is required")
	}
	abs, err := filepath.Abs(directory)
	if err != nil {
		return nil, fmt.Errorf("resolve project directory: %w", err)
	}
	abs, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, fmt.Errorf("resolve project directory: %w", err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("open project directory: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("project path %q is not a directory", directory)
	}
	projectRoot, err := os.OpenRoot(abs)
	if err != nil {
		return nil, fmt.Errorf("open project directory: %w", err)
	}
	defer projectRoot.Close()

	a := &ProjectAnalysis{Directory: abs, ConfigFiles: []string{}, AppConfig: map[string]string{}, Services: []AnalyzedService{}, Events: []AnalyzedEvent{}, Warnings: []string{}}
	for _, config := range []string{"wails.json", "wails.yaml", "build/config.yml", "build/config.yaml"} {
		configPath := filepath.Join(abs, filepath.FromSlash(config))
		if _, statErr := os.Lstat(configPath); statErr == nil && !analysisPathWithin(abs, configPath) {
			a.Partial = true
			a.Warnings = append(a.Warnings, config+": skipped configuration outside the project directory")
			continue
		}
		if st, statErr := os.Lstat(configPath); statErr == nil && st.Mode().IsRegular() {
			a.ConfigFiles = append(a.ConfigFiles, config)
		} else if statErr == nil {
			a.Partial = true
			a.Warnings = append(a.Warnings, config+": skipped non-regular configuration file")
		}
	}
	for _, config := range a.ConfigFiles {
		readAnalysisConfig(projectRoot, abs, config, a)
	}
	serviceIndex := map[string]int{}
	eventIndex := map[string]int{}
	fset := token.NewFileSet()
	var total int64
	stop := false
	err = filepath.WalkDir(abs, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			a.Partial = true
			a.Warnings = append(a.Warnings, relativeAnalysisPath(abs, path)+": "+walkErr.Error())
			return nil
		}
		if stop {
			return filepath.SkipAll
		}
		if entry.IsDir() {
			relDir := "/" + relativeAnalysisPath(abs, path) + "/"
			if entry.Name() == "bindings" && strings.Contains(relDir, "/frontend/bindings/") {
				return filepath.SkipDir
			}
			if path != abs && ignoredAnalysisDir(entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		rel := relativeAnalysisPath(abs, path)
		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".go" && !isAnalysisFrontend(ext) && rel != "go.mod" && !strings.HasPrefix(rel, "build/config.") && rel != "wails.json" {
			return nil
		}
		if !entry.Type().IsRegular() {
			a.Partial = true
			a.Warnings = append(a.Warnings, rel+": skipped non-regular file")
			return nil
		}
		entryInfo, e := entry.Info()
		if e != nil {
			a.Partial = true
			a.Warnings = append(a.Warnings, rel+": "+e.Error())
			return nil
		}
		if entryInfo.Size() > maxAnalysisFileBytes {
			a.Partial = true
			a.Warnings = append(a.Warnings, fmt.Sprintf("%s: skipped oversized file (%d bytes; limit %d)", rel, entryInfo.Size(), maxAnalysisFileBytes))
			return nil
		}
		if a.FilesScanned >= maxAnalysisFiles || total+entryInfo.Size() > maxAnalysisTotalBytes {
			a.Partial, stop = true, true
			a.Warnings = append(a.Warnings, "analysis stopped at the project scan limit; results may be incomplete")
			return filepath.SkipAll
		}
		limit := int64(maxAnalysisFileBytes)
		if remaining := maxAnalysisTotalBytes - total; remaining < limit {
			limit = remaining
		}
		data, e := readBoundedProjectFile(projectRoot, rel, limit)
		if e != nil {
			a.Partial = true
			if errors.Is(e, errAnalysisReadLimit) && limit < maxAnalysisFileBytes {
				stop = true
				a.Warnings = append(a.Warnings, "analysis stopped at the project scan limit; results may be incomplete")
				return filepath.SkipAll
			}
			a.Warnings = append(a.Warnings, rel+": "+e.Error())
			return nil
		}
		a.FilesScanned++
		total += int64(len(data))
		switch {
		case rel == "go.mod":
			if m := moduleLine.FindSubmatch(data); m != nil {
				a.ModulePath = string(m[1])
			}
			if m := wailsVersion.FindSubmatch(data); m != nil {
				a.WailsVersion = string(m[1])
			}
		case ext == ".go" && !strings.HasSuffix(rel, "_test.go"):
			parseAnalysisGo(fset, rel, data, a, serviceIndex, eventIndex)
		case isAnalysisFrontend(ext):
			addFrontendEvents(rel, data, a, eventIndex)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scan project: %w", err)
	}
	if a.ModulePath == "" {
		a.Warnings = append(a.Warnings, "no Go module declaration found")
	}
	if len(a.ConfigFiles) == 0 {
		a.Warnings = append(a.Warnings, "no Wails app configuration found (checked wails.json, wails.yaml and build/config.yml)")
	}
	for i := range a.Services {
		sort.Slice(a.Services[i].Methods, func(x, y int) bool { return a.Services[i].Methods[x].Name < a.Services[i].Methods[y].Name })
	}
	sort.Slice(a.Services, func(i, j int) bool {
		if a.Services[i].Name != a.Services[j].Name {
			return a.Services[i].Name < a.Services[j].Name
		}
		if a.Services[i].Package != a.Services[j].Package {
			return a.Services[i].Package < a.Services[j].Package
		}
		return a.Services[i].SourceDirectory < a.Services[j].SourceDirectory
	})
	sort.Slice(a.Events, func(i, j int) bool { return a.Events[i].Name < a.Events[j].Name })
	return a, nil
}

// AnalyzeProject is the American-English spelling of AnalyseProject.
func AnalyzeProject(directory string) (*ProjectAnalysis, error) { return AnalyseProject(directory) }

// ImportProjectAnalysis makes discovered methods and events available as
// project metadata while retaining existing unknown JSON fields and rows.
// It does not copy or alter any file in the analyzed application directory.
func ImportProjectAnalysis(project *viewdoc.Project, analysis *ProjectAnalysis) error {
	if project == nil || analysis == nil {
		return fmt.Errorf("project and analysis are required")
	}
	services := make([]map[string]any, 0, len(analysis.Services))
	for _, service := range analysis.Services {
		id := service.SourceDirectory + ":" + service.Package + "." + service.Name
		importPath := ""
		if analysis.ModulePath != "" {
			importPath = strings.TrimSuffix(analysis.ModulePath, "/")
			if service.SourceDirectory != "." && service.SourceDirectory != "" {
				importPath += "/" + strings.TrimPrefix(service.SourceDirectory, "./")
			}
		}
		row := map[string]any{"id": id, "name": service.Name, "package": service.Package, "sourceDirectory": service.SourceDirectory, "sourceFile": service.SourceFile, "methods": service.Methods}
		if importPath != "" {
			row["importPath"] = importPath
			row["modulePath"] = analysis.ModulePath
			if analysis.Directory != "" {
				row["projectDirectory"] = analysis.Directory
			}
		}
		services = append(services, row)
	}
	events := make([]map[string]any, 0, len(analysis.Events))
	for _, event := range analysis.Events {
		events = append(events, map[string]any{"name": event.Name, "sourceFile": event.SourceFile, "line": event.Line, "kind": event.Kind, "usages": event.Usages})
	}
	extra := make(map[string]json.RawMessage, len(project.Extra)+2)
	for key, value := range project.Extra {
		extra[key] = value
	}
	var err error
	extra, err = mergeAnalysisMetadata(extra, "services", "id", services)
	if err != nil {
		return err
	}
	extra, err = mergeAnalysisMetadata(extra, "events", "name", events)
	if err == nil {
		project.Extra = extra
	}
	return err
}

func mergeAnalysisMetadata(extra map[string]json.RawMessage, key, identityField string, rows []map[string]any) (map[string]json.RawMessage, error) {
	if extra == nil {
		extra = map[string]json.RawMessage{}
	}
	var old []json.RawMessage
	if raw := extra[key]; len(raw) != 0 && string(raw) != "null" {
		if err := json.Unmarshal(raw, &old); err != nil {
			return nil, fmt.Errorf("existing project %s metadata is not an array: %w", key, err)
		}
	}
	newRows := map[string]map[string]json.RawMessage{}
	for _, row := range rows {
		identity, _ := row[identityField].(string)
		if identity == "" {
			identity, _ = row["name"].(string)
		}
		data, err := json.Marshal(row)
		if err != nil {
			return nil, err
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data, &fields); err != nil {
			return nil, err
		}
		newRows[identity] = fields
	}
	updated := make([]json.RawMessage, 0, len(old)+len(rows))
	for _, raw := range old {
		var item map[string]json.RawMessage
		if err := json.Unmarshal(raw, &item); err != nil || item == nil {
			updated = append(updated, raw)
			continue
		}
		identity := analysisMetadataIdentity(item, identityField)
		fresh, exists := newRows[identity]
		if exists {
			// Refresh fields owned by analysis while preserving fields maintained
			// by the user or a future Constructor version.
			for field, value := range item {
				if _, ok := fresh[field]; !ok {
					fresh[field] = value
				}
			}
			data, err := json.Marshal(fresh)
			if err != nil {
				return nil, err
			}
			updated = append(updated, data)
			delete(newRows, identity)
		} else {
			updated = append(updated, raw)
		}
	}
	for _, row := range rows {
		identity, _ := row[identityField].(string)
		if identity == "" {
			identity, _ = row["name"].(string)
		}
		if _, exists := newRows[identity]; !exists {
			continue
		}
		data, err := json.Marshal(row)
		if err != nil {
			return nil, err
		}
		updated = append(updated, data)
		delete(newRows, identity)
	}
	data, err := json.Marshal(updated)
	if err == nil {
		extra[key] = data
	}
	return extra, err
}

func analysisMetadataIdentity(item map[string]json.RawMessage, identityField string) string {
	var identity string
	_ = json.Unmarshal(item[identityField], &identity)
	if identity != "" || identityField != "id" {
		if identity == "" {
			_ = json.Unmarshal(item["name"], &identity)
		}
		return identity
	}
	var name, pkg string
	_ = json.Unmarshal(item["name"], &name)
	_ = json.Unmarshal(item["package"], &pkg)
	var directory string
	_ = json.Unmarshal(item["sourceDirectory"], &directory)
	if directory != "" {
		return directory + ":" + pkg + "." + name
	}
	if pkg == "" {
		return name
	}
	return pkg + "." + name
}

func readAnalysisConfig(projectRoot *os.Root, root, rel string, a *ProjectAnalysis) {
	path := filepath.Join(root, filepath.FromSlash(rel))
	if !analysisPathWithin(root, path) {
		a.Partial = true
		a.Warnings = append(a.Warnings, rel+": skipped configuration outside the project directory")
		return
	}
	f, err := projectRoot.Open(filepath.FromSlash(rel))
	if err != nil {
		a.Partial = true
		a.Warnings = append(a.Warnings, rel+": "+err.Error())
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		a.Partial = true
		a.Warnings = append(a.Warnings, rel+": "+err.Error())
		return
	}
	if !info.Mode().IsRegular() {
		a.Partial = true
		a.Warnings = append(a.Warnings, rel+": skipped non-regular configuration file")
		return
	}
	if info.Size() > maxAnalysisFileBytes {
		a.Partial = true
		a.Warnings = append(a.Warnings, fmt.Sprintf("%s: skipped oversized configuration (%d bytes; limit %d)", rel, info.Size(), maxAnalysisFileBytes))
		return
	}
	data, err := readBoundedProjectFile(projectRoot, rel, maxAnalysisFileBytes)
	if err != nil {
		a.Partial = true
		a.Warnings = append(a.Warnings, rel+": "+err.Error())
		return
	}
	if strings.HasSuffix(strings.ToLower(rel), ".json") {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data, &fields); err != nil {
			a.Partial = true
			a.Warnings = append(a.Warnings, rel+": invalid JSON: "+firstAnalysisLine(err.Error()))
			return
		}
		flattenConfigValues(a.AppConfig, "", fields)
		return
	}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	section := ""
	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "-") {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " \t"))
		key, value, ok := strings.Cut(trimmed, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(stripYAMLComment(strings.TrimSpace(value)), "\"'")
		if value == "" {
			if indent == 0 {
				section = key
			}
			continue
		}
		if section != "" && indent > 0 {
			a.AppConfig[section+"."+key] = value
		} else {
			section = ""
			a.AppConfig[key] = value
		}
	}
	if err := scanner.Err(); err != nil {
		a.Partial = true
		a.Warnings = append(a.Warnings, rel+": "+err.Error())
	}
}

func analysisPathWithin(root, path string) bool {
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return false
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(resolvedRoot, resolved)
	if err != nil || filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return true
}

func flattenConfigValues(out map[string]string, prefix string, fields map[string]json.RawMessage) {
	for key, value := range fields {
		name := key
		if prefix != "" {
			name = prefix + "." + key
		}
		var nested map[string]json.RawMessage
		if json.Unmarshal(value, &nested) == nil {
			flattenConfigValues(out, name, nested)
			continue
		}
		var scalar string
		if json.Unmarshal(value, &scalar) == nil {
			out[name] = scalar
			continue
		}
		var number json.Number
		if json.Unmarshal(value, &number) == nil {
			out[name] = number.String()
		}
	}
}

func stripYAMLComment(value string) string {
	var quote byte
	for i := 0; i < len(value); i++ {
		c := value[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '#' && (i == 0 || value[i-1] == ' ' || value[i-1] == '\t'):
			return strings.TrimSpace(value[:i])
		}
	}
	return value
}

func parseAnalysisGo(fset *token.FileSet, rel string, source []byte, a *ProjectAnalysis, services map[string]int, events map[string]int) {
	f, err := parser.ParseFile(fset, rel, source, parser.ParseComments|parser.AllErrors)
	if err != nil {
		a.Partial = true
		a.Warnings = append(a.Warnings, rel+": parse warning: "+firstAnalysisLine(err.Error()))
	}
	if f == nil {
		return
	}
	constants := stringConstants(f)
	pkg := f.Name.Name
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || len(fn.Recv.List) == 0 || !ast.IsExported(fn.Name.Name) || isWailsLifecycleMethod(fn.Name.Name) {
			continue
		}
		if isIgnoredAnalysisMethod(fn.Doc) {
			continue
		}
		receiver := receiverName(fn.Recv.List[0].Type)
		if receiver == "" || !ast.IsExported(receiver) {
			continue
		}
		directory := filepath.ToSlash(filepath.Dir(rel))
		key := directory + ":" + pkg + "." + receiver
		idx, ok := services[key]
		if !ok {
			idx = len(a.Services)
			services[key] = idx
			a.Services = append(a.Services, AnalyzedService{Name: receiver, Package: pkg, SourceDirectory: directory, SourceFile: rel, Methods: []AnalyzedMethod{}})
		}
		var sig bytes.Buffer
		_ = format.Node(&sig, fset, fn.Type)
		pos := fset.Position(fn.Pos())
		methods := &a.Services[idx].Methods
		found := false
		for _, existing := range *methods {
			if existing.Name == fn.Name.Name {
				found = true
				break
			}
		}
		if !found {
			*methods = append(*methods, AnalyzedMethod{Name: fn.Name.Name, Signature: sig.String(), SourceFile: rel, Line: pos.Line})
		}
	}
	if f == nil {
		return
	}
	ast.Inspect(f, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || len(call.Args) == 0 {
			return true
		}
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		kind := ""
		switch selector.Sel.Name {
		case "Emit":
			kind = "emit"
		case "RegisterEvent":
			kind = "register"
		case "On", "Once", "OnMultiple", "OnApplicationEvent", "OnWindowEvent":
			kind = "listen"
		}
		if kind == "" {
			return true
		}
		name := staticEventName(call.Args[0], constants)
		if name == "" {
			return true
		}
		addAnalyzedEvent(a, events, name, rel, fset.Position(call.Pos()).Line, kind)
		return true
	})
}

func isWailsLifecycleMethod(name string) bool {
	switch name {
	case "ServiceName", "ServiceStartup", "ServiceShutdown", "ServeHTTP", "OnSecondInstanceLaunch":
		return true
	default:
		return false
	}
}

func isIgnoredAnalysisMethod(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	for _, comment := range doc.List {
		if strings.Contains(comment.Text, "wails:ignore") {
			return true
		}
	}
	return false
}

func staticEventName(expr ast.Expr, constants map[string]string) string {
	if lit, ok := expr.(*ast.BasicLit); ok && lit.Kind == token.STRING {
		s, _ := strconv.Unquote(lit.Value)
		return s
	}
	if selector, ok := expr.(*ast.SelectorExpr); ok {
		prefix := qualifiedEventRoot(selector.X)
		if prefix != "" {
			return prefix + "." + selector.Sel.Name
		}
	}
	if ident, ok := expr.(*ast.Ident); ok && ident.Obj != nil && ident.Obj.Kind == ast.Con {
		return constants[ident.Name]
	}
	return ""
}

func stringConstants(file *ast.File) map[string]string {
	values := map[string]string{}
	for _, decl := range file.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.CONST {
			continue
		}
		for _, spec := range group.Specs {
			valueSpec, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, name := range valueSpec.Names {
				if i >= len(valueSpec.Values) {
					continue
				}
				literal, ok := valueSpec.Values[i].(*ast.BasicLit)
				if !ok || literal.Kind != token.STRING {
					continue
				}
				value, err := strconv.Unquote(literal.Value)
				if err == nil {
					values[name.Name] = value
				}
			}
		}
	}
	return values
}

func qualifiedEventRoot(expr ast.Expr) string {
	switch value := expr.(type) {
	case *ast.Ident:
		if value.Obj == nil {
			return value.Name
		}
	case *ast.SelectorExpr:
		if prefix := qualifiedEventRoot(value.X); prefix != "" {
			return prefix + "." + value.Sel.Name
		}
	}
	return ""
}
func receiverName(expr ast.Expr) string {
	if p, ok := expr.(*ast.StarExpr); ok {
		expr = p.X
	}
	if id, ok := expr.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}
func addFrontendEvents(rel string, data []byte, a *ProjectAnalysis, index map[string]int) {
	source := string(data)
	lineStarts := []int{0}
	for i := 0; i < len(source); i++ {
		if source[i] == '\n' {
			lineStarts = append(lineStarts, i+1)
		}
	}
	lineAt := func(offset int) int { return sort.SearchInts(lineStarts, offset+1) }
	for _, match := range frontendEventCall.FindAllStringSubmatchIndex(source, -1) {
		fn, name := source[match[2]:match[3]], source[match[4]:match[5]]
		kind := "listen"
		if fn == "Emit" {
			kind = "emit"
		}
		if fn == "Off" {
			continue
		}
		addAnalyzedEvent(a, index, name, rel, lineAt(match[0]), kind)
	}
	for _, match := range frontendEventObject.FindAllStringSubmatchIndex(source, -1) {
		addAnalyzedEvent(a, index, source[match[2]:match[3]], rel, lineAt(match[0]), "emit")
	}
}
func addAnalyzedEvent(a *ProjectAnalysis, index map[string]int, name, file string, line int, kind string) {
	idx, ok := index[name]
	if !ok {
		idx = len(a.Events)
		index[name] = idx
		a.Events = append(a.Events, AnalyzedEvent{Name: name, SourceFile: file, Line: line, Kind: kind, Usages: []EventUsage{}})
	}
	event := &a.Events[idx]
	if event.Kind != kind {
		event.Kind = "mixed"
	}
	for _, usage := range event.Usages {
		if usage.SourceFile == file && usage.Line == line && usage.Kind == kind {
			return
		}
	}
	event.Usages = append(event.Usages, EventUsage{SourceFile: file, Line: line, Kind: kind})
}

func relativeAnalysisPath(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(rel)
}

func readBoundedProjectFile(root *os.Root, rel string, limit int64) ([]byte, error) {
	f, err := root.Open(filepath.FromSlash(rel))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errAnalysisReadLimit
	}
	return data, nil
}
func ignoredAnalysisDir(name string) bool {
	return name == ".git" || name == "vendor" || name == "node_modules" || name == "build" || name == "dist" || name == "bin" || strings.HasPrefix(name, ".")
}
func isAnalysisFrontend(ext string) bool {
	switch ext {
	case ".js", ".mjs", ".cjs", ".ts", ".tsx", ".jsx", ".html", ".htm", ".vue", ".svelte":
		return true
	}
	return false
}
func firstAnalysisLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
