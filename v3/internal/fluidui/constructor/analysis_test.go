package constructor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func writeAnalysisFile(t *testing.T, root, name, contents string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestAnalyseProjectDiscoversServicesEventsAndConfiguration(t *testing.T) {
	root := t.TempDir()
	writeAnalysisFile(t, root, "go.mod", "module example.test/notes\n\nrequire github.com/wailsapp/wails/v3 v3.0.0\n")
	writeAnalysisFile(t, root, "build/config.yml", "name: Notes\ninfo:\n  productName: \"Notes # Desktop\" # app title\n  version: 1.2.3 # release\n")
	writeAnalysisFile(t, root, "main.go", `package main
import "github.com/wailsapp/wails/v3/pkg/application"
import "github.com/wailsapp/wails/v3/pkg/events"
const appReady = "app:ready"
type Notes struct{}
func (n *Notes) Save(title string) error { return nil }
func (n *Notes) ServiceName() string { return "notes" }
func (n *Notes) ServeHTTP() {}
func (n *Notes) ServiceStartup() error { return nil }
func (n *Notes) ServiceShutdown() error { return nil }
func (n *Notes) OnSecondInstanceLaunch() {}
func (n *Notes) hidden() {}
//wails:ignore
func (n *Notes) Internal() {}
func main() { app := application.New(application.Options{}); app.Event.Emit("note:saved"); app.Event.On(appReady, nil); app.Event.OnApplicationEvent(events.Common.ThemeChanged, nil) }
func emitDynamic(bus *Bus, name string, event Event) { bus.Emit(name); bus.Emit(event.Name) }
`)
	writeAnalysisFile(t, root, "frontend/src/app.ts", "Events.On('note:saved', handler)\nEvents.Emit('ui:ready')\n")
	writeAnalysisFile(t, root, "frontend/node_modules/pkg/ignored.js", "Events.Emit('should:not:appear')")

	analysis, err := AnalyseProject(root)
	if err != nil {
		t.Fatal(err)
	}
	if analysis.ModulePath != "example.test/notes" || analysis.WailsVersion != "v3.0.0" {
		t.Fatalf("module info: %+v", analysis)
	}
	if len(analysis.ConfigFiles) != 1 || analysis.ConfigFiles[0] != "build/config.yml" {
		t.Fatalf("config files: %v", analysis.ConfigFiles)
	}
	if analysis.AppConfig["info.productName"] != "Notes # Desktop" || analysis.AppConfig["info.version"] != "1.2.3" {
		t.Fatalf("app configuration values: %v", analysis.AppConfig)
	}
	if len(analysis.Services) != 1 || analysis.Services[0].Name != "Notes" || len(analysis.Services[0].Methods) != 1 {
		t.Fatalf("services: %+v", analysis.Services)
	}
	method := analysis.Services[0].Methods[0]
	if method.Name != "Save" || !strings.Contains(method.Signature, "title string") || method.SourceFile != "main.go" || method.Line != 6 {
		t.Fatalf("method: %+v", method)
	}
	if len(analysis.Events) != 4 {
		t.Fatalf("events: %+v", analysis.Events)
	}
	events := map[string]AnalyzedEvent{}
	for _, event := range analysis.Events {
		events[event.Name] = event
	}
	if len(events["note:saved"].Usages) != 2 || events["note:saved"].Kind != "mixed" {
		t.Fatalf("combined Go/frontend event: %+v", events["note:saved"])
	}
	if events["ui:ready"].Kind != "emit" || events["app:ready"].Kind != "listen" {
		t.Fatalf("event directions: %+v", events)
	}
	if events["events.Common.ThemeChanged"].Kind != "listen" {
		t.Fatalf("system event reference not found: %+v", events)
	}
	if _, exists := events["should:not:appear"]; exists {
		t.Fatal("scanned dependency directory")
	}
	if _, exists := events["name"]; exists {
		t.Fatal("reported a dynamic event name as a literal")
	}
	if _, exists := events["event.Name"]; exists {
		t.Fatal("reported a dynamic event field as a literal")
	}
}

func TestAnalyseProjectReportsMalformedAndOversizedFiles(t *testing.T) {
	root := t.TempDir()
	writeAnalysisFile(t, root, "broken.go", "package app\nfunc main( {\nfunc () Orphan() {}\n")
	writeAnalysisFile(t, root, "wails.json", `{"name":`)
	if err := os.WriteFile(filepath.Join(root, "large.ts"), make([]byte, maxAnalysisFileBytes+1), 0o644); err != nil {
		t.Fatal(err)
	}
	analysis, err := AnalyseProject(root)
	if err != nil {
		t.Fatal(err)
	}
	if !analysis.Partial {
		t.Fatal("partial scan was not reported")
	}
	joined := strings.Join(analysis.Warnings, "\n")
	if !strings.Contains(joined, "broken.go: parse warning") || !strings.Contains(joined, "large.ts: skipped oversized file") || !strings.Contains(joined, "wails.json: invalid JSON") {
		t.Fatalf("warnings: %s", joined)
	}
}

func TestAnalyseProjectSkipsSymlinkedSourceFiles(t *testing.T) {
	needSymlinks(t)
	root := t.TempDir()
	outside := t.TempDir()
	writeAnalysisFile(t, outside, "external.ts", "Events.Emit('outside:project')\n")
	if err := os.Symlink(filepath.Join(outside, "external.ts"), filepath.Join(root, "linked.ts")); err != nil {
		t.Fatal(err)
	}
	analysis, err := AnalyseProject(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range analysis.Events {
		if event.Name == "outside:project" {
			t.Fatal("analysis followed a source symlink outside the project")
		}
	}
	if !analysis.Partial || !strings.Contains(strings.Join(analysis.Warnings, "\n"), "linked.ts: skipped non-regular file") {
		t.Fatalf("symlink limitation not surfaced: %+v", analysis)
	}
}

func TestAnalyseProjectResolvesSymlinkedProjectRoot(t *testing.T) {
	needSymlinks(t)
	base := t.TempDir()
	root := filepath.Join(base, "real-project")
	writeAnalysisFile(t, root, "go.mod", "module example.test/real\n")
	writeAnalysisFile(t, root, "service.go", "package app\ntype Service struct{}\nfunc (*Service) Run() {}\n")
	link := filepath.Join(base, "project-link")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	analysis, err := AnalyseProject(link)
	if err != nil {
		t.Fatal(err)
	}
	canonicalRoot, _ := filepath.EvalSymlinks(root)
	if analysis.Directory != canonicalRoot || analysis.ModulePath != "example.test/real" || len(analysis.Services) != 1 {
		t.Fatalf("symlinked root was not analysed: %+v", analysis)
	}
}

func TestAnalyseProjectDoesNotReadConfigurationThroughExternalSymlink(t *testing.T) {
	needSymlinks(t)
	root := t.TempDir()
	outside := t.TempDir()
	writeAnalysisFile(t, outside, "config.yml", "info:\n  productName: secret outside value\n")
	if err := os.Symlink(outside, filepath.Join(root, "build")); err != nil {
		t.Fatal(err)
	}
	analysis, err := AnalyseProject(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(analysis.ConfigFiles) != 0 || len(analysis.AppConfig) != 0 {
		t.Fatalf("read configuration through external symlink: %+v", analysis)
	}
	if !analysis.Partial || !strings.Contains(strings.Join(analysis.Warnings, "\n"), "skipped configuration outside") {
		t.Fatalf("external config warning missing: %+v", analysis.Warnings)
	}
}

func TestAnalyseProjectSeparatesServicesInDifferentSourceDirectories(t *testing.T) {
	root := t.TempDir()
	writeAnalysisFile(t, root, "cmd/alpha/app.go", "package main\ntype App struct{}\nfunc (*App) Start() {}\n")
	writeAnalysisFile(t, root, "cmd/beta/app.go", "package main\ntype App struct{}\nfunc (*App) Stop() {}\n")
	analysis, err := AnalyseProject(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(analysis.Services) != 2 {
		t.Fatalf("same-named services were combined: %+v", analysis.Services)
	}
	if analysis.Services[0].SourceDirectory == analysis.Services[1].SourceDirectory || analysis.Services[0].Methods[0].Name == analysis.Services[1].Methods[0].Name {
		t.Fatalf("service package boundaries lost: %+v", analysis.Services)
	}
}

func TestAnalyseProjectDoesNotConfuseParentFrontendPathWithGeneratedBindings(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "frontend", "existing-app")
	writeAnalysisFile(t, root, "internal/bindings/service.go", "package bindings\ntype Service struct{}\nfunc (*Service) Run() {}\n")
	analysis, err := AnalyseProject(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(analysis.Services) != 1 || analysis.Services[0].Name != "Service" {
		t.Fatalf("project-relative source folder was skipped: %+v", analysis.Services)
	}
}

func TestAnalyseProjectRejectsInvalidPathsAndDoesNotModifySource(t *testing.T) {
	if _, err := AnalyseProject(" "); err == nil {
		t.Fatal("blank directory accepted")
	}
	if _, err := AnalyseProject(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("missing directory accepted")
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, []byte("source"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := AnalyseProject(file); err == nil {
		t.Fatal("file path accepted")
	}
	data, _ := os.ReadFile(file)
	if string(data) != "source" {
		t.Fatal("analysis modified selected project")
	}
}

func TestImportProjectAnalysisPreservesExistingProjectMetadata(t *testing.T) {
	project := viewdoc.NewProject()
	project.Extra["services"] = json.RawMessage(`[{"name":"Existing","custom":{"keep":true}}]`)
	project.Extra["private"] = json.RawMessage(`{"keep":true}`)
	analysis := &ProjectAnalysis{Directory: "/project", ModulePath: "example.test/app", Services: []AnalyzedService{{Name: "Notes", Package: "notes", SourceDirectory: "notes", SourceFile: "notes.go", Methods: []AnalyzedMethod{{Name: "Save", Signature: "func(value string) error", SourceFile: "notes.go", Line: 8}}}}, Events: []AnalyzedEvent{{Name: "note:saved", SourceFile: "notes.go", Line: 10, Kind: "emit"}}}
	if err := ImportProjectAnalysis(project, analysis); err != nil {
		t.Fatal(err)
	}
	var services []map[string]any
	if err := json.Unmarshal(project.Extra["services"], &services); err != nil {
		t.Fatal(err)
	}
	if len(services) != 2 || services[0]["name"] != "Existing" || services[1]["name"] != "Notes" {
		t.Fatalf("services: %s", project.Extra["services"])
	}
	if services[1]["importPath"] != "example.test/app/notes" || services[1]["modulePath"] != "example.test/app" || services[1]["projectDirectory"] != "/project" || services[1]["methods"].([]any)[0].(map[string]any)["signature"] != "func(value string) error" {
		t.Fatalf("analysis import metadata incomplete: %+v", services[1])
	}
	if string(project.Extra["private"]) != `{"keep":true}` {
		t.Fatalf("unknown metadata changed: %s", project.Extra["private"])
	}
	var rawServices []map[string]json.RawMessage
	if err := json.Unmarshal(project.Extra["services"], &rawServices); err != nil {
		t.Fatal(err)
	}
	rawServices[1]["custom"] = json.RawMessage(`{"keep":true}`)
	project.Extra["services"], _ = json.Marshal(rawServices)
	analysis.Services[0].Methods = []AnalyzedMethod{{Name: "Delete", SourceFile: "notes.go", Line: 20}}
	analysis.Services = append(analysis.Services, AnalyzedService{Name: "Notes", Package: "notes", SourceDirectory: "archive", SourceFile: "archive.go", Methods: []AnalyzedMethod{{Name: "List", SourceFile: "archive.go", Line: 4}}})
	if err := ImportProjectAnalysis(project, analysis); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(project.Extra["services"], &services); err != nil || len(services) != 3 {
		t.Fatalf("same-named services collapsed: %s (%v)", project.Extra["services"], err)
	}
	if services[1]["methods"].([]any)[0].(map[string]any)["name"] != "Delete" {
		t.Fatalf("rescanned service methods were not refreshed: %+v", services[1])
	}
	var merged []map[string]json.RawMessage
	if err := json.Unmarshal(project.Extra["services"], &merged); err != nil || string(merged[1]["custom"]) != `{"keep":true}` {
		t.Fatalf("unknown analysis metadata was not preserved: %s (%v)", project.Extra["services"], err)
	}
	if err := ImportProjectAnalysis(project, analysis); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(project.Extra["services"], &services); err != nil || len(services) != 3 {
		t.Fatalf("import is not idempotent: %s (%v)", project.Extra["services"], err)
	}
}

func TestImportProjectAnalysisKeepsManualImportMetadataWhenScanCannotResolveIt(t *testing.T) {
	project := viewdoc.NewProject()
	project.Extra["services"] = json.RawMessage(`[{"id":"notes:notes.Notes","name":"Notes","importPath":"example.test/app/notes","modulePath":"example.test/app","projectDirectory":"/manual/project"}]`)
	analysis := &ProjectAnalysis{Directory: "/new/project", Services: []AnalyzedService{{Name: "Notes", Package: "notes", SourceDirectory: "notes", SourceFile: "notes.go"}}}
	if err := ImportProjectAnalysis(project, analysis); err != nil {
		t.Fatal(err)
	}
	var services []map[string]any
	if err := json.Unmarshal(project.Extra["services"], &services); err != nil || len(services) != 1 {
		t.Fatalf("services: %s (%v)", project.Extra["services"], err)
	}
	service := services[0]
	if service["importPath"] != "example.test/app/notes" || service["modulePath"] != "example.test/app" || service["projectDirectory"] != "/manual/project" {
		t.Fatalf("manual import metadata was overwritten by an incomplete scan: %+v", service)
	}
}

func TestImportProjectAnalysisLeavesMetadataUntouchedOnInvalidExistingRows(t *testing.T) {
	project := viewdoc.NewProject()
	project.Extra["services"] = json.RawMessage(`[]`)
	project.Extra["events"] = json.RawMessage(`{"unexpected":"object"}`)
	before := project.Extra["services"]
	err := ImportProjectAnalysis(project, &ProjectAnalysis{Services: []AnalyzedService{{Name: "Service", Package: "app"}}})
	if err == nil {
		t.Fatal("invalid existing event metadata was accepted")
	}
	if string(project.Extra["services"]) != string(before) {
		t.Fatalf("partial import changed services: %s", project.Extra["services"])
	}
}

func TestEditorCanDisplayAndImportAnalysis(t *testing.T) {
	doc, err := NewDocument(viewdoc.NewProject())
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	e.SetProjectAnalysis(&ProjectAnalysis{ModulePath: "example.test/app", Services: []AnalyzedService{{Name: "AppService", Methods: []AnalyzedMethod{{Name: "Run", SourceFile: "service.go", Line: 12}}}}})
	e.inspectorFocus = "inspector:tab:Analysis"
	if err := e.buildInspector(); err != nil {
		t.Fatal(err)
	}
	if e.inspectorFocus != "" {
		t.Fatal("analysis tab focus was not consumed")
	}
	if _, ok := e.UI.Bounds("analysis:service:0"); !ok {
		t.Fatal("service details were not shown in the Inspector")
	}
	if _, ok := e.UI.Bounds("analysis:service:0:method:0"); !ok {
		t.Fatal("method details were not shown in the Inspector")
	}
	if _, ok := e.UI.Bounds("analysis:directory"); !ok {
		t.Fatal("project directory selector was not shown in the Inspector")
	}
	e.inspectorTab = "Properties"
	if err := e.buildInspector(); err != nil {
		t.Fatal(err)
	}
	if err := e.Layout(fluidui.Rect{W: 1440, H: 900}); err != nil {
		t.Fatal(err)
	}
	properties, _ := e.UI.Bounds("inspector:tab:Properties")
	style, _ := e.UI.Bounds("inspector:tab:Style")
	analysisTab, _ := e.UI.Bounds("inspector:tab:Analysis")
	if overlaps(properties, style) || overlaps(style, analysisTab) || overlaps(properties, analysisTab) {
		t.Fatalf("Inspector tabs overlap: properties=%+v style=%+v analysis=%+v", properties, style, analysisTab)
	}
	if err := e.Document.edit("Import Wails project references", func(next *Document) error { return ImportProjectAnalysis(next.Project, e.ProjectAnalysis) }); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(e.Document.Project.Extra["services"]), "AppService") {
		t.Fatalf("references were not imported: %s", e.Document.Project.Extra["services"])
	}
}

func TestAnalysisInspectorStaysAvailableWhenNoComponentIsSelected(t *testing.T) {
	doc, err := NewDocument(viewdoc.NewProject())
	if err != nil {
		t.Fatal(err)
	}
	doc.Selected = ""
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	e.SetProjectAnalysis(&ProjectAnalysis{Directory: "/tmp/project"})
	if err := e.buildInspector(); err != nil {
		t.Fatal(err)
	}
	if _, ok := e.UI.Bounds("analysis:directory"); !ok {
		t.Fatal("analysis view is unavailable with no selected component")
	}
	if _, ok := e.UI.Bounds("analysis:design"); ok {
		t.Fatal("empty Design inspector button would strand the user outside the analysis view")
	}
	e.inspectorTab = "Properties"
	if err := e.buildInspector(); err != nil {
		t.Fatal(err)
	}
	if _, ok := e.UI.Bounds("analysis:directory"); !ok {
		t.Fatal("deselecting a component hid the available analysis view")
	}
	if title := editorInfo(e, inspectorTabTitle); title.Text != "Analysis" || !editorInfo(e, "inspector:tab:Analysis").Checked {
		t.Fatalf("the strip says %q over the analysis view", title.Text)
	}
}
