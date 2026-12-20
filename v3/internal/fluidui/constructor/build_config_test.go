package constructor

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// buildConfig is shaped like what wails3 init writes, with the things a person
// might add to it.
const buildConfig = `# This file contains the configuration for this project.
version: '3'
native: true

# This information is used to generate the build assets.
info:
  companyName: "My Company" # The name of the company
  productName: "Notes" # The name of the application
  productIdentifier: 'com.wails.notes' # single quotes, as a person might
  description: "It's \"good\""   # spaced oddly on purpose
  copyright: "(c) 2026, My Company" # Copyright text
  comments: plain words
  version: 0.1.0 # The application version
  # cfBundleIconName: "appicon" # stays a comment

# Dev mode configuration
dev_mode:
  root_path: .
  version: not-this-one
    # deliberately odd indent
  ignore:
    dir:
      - .git

fileAssociations:
`

func writeBuildConfig(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yml")
	if err := os.WriteFile(path, []byte(text), 0o640); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestBuildInfoReadsWhatInitWrites(t *testing.T) {
	values, err := readBuildInfo(writeBuildConfig(t, buildConfig))
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"companyName": "My Company", "productName": "Notes", "productIdentifier": "com.wails.notes", "description": `It's "good"`, "comments": "plain words", "version": "0.1.0"} {
		if values[key] != want {
			t.Errorf("%s = %q, want %q", key, values[key], want)
		}
	}
	if _, ok := values["cfBundleIconName"]; ok {
		t.Error("a comment was read as a value")
	}
	if _, ok := values["root_path"]; ok {
		t.Error("read past the section")
	}
}

// changed reports the lines that differ, which must be only the one edited.
func changed(t *testing.T, before, after string) []string {
	t.Helper()
	a, b := strings.Split(before, "\n"), strings.Split(after, "\n")
	if len(a) != len(b) {
		t.Fatalf("%d lines became %d", len(a), len(b))
	}
	var lines []string
	for i := range a {
		if a[i] != b[i] {
			lines = append(lines, b[i])
		}
	}
	return lines
}

func TestBuildInfoChangesOneValueAndNothingElse(t *testing.T) {
	for key, want := range map[string]string{
		"companyName":       `  companyName: "Acme \"Ltd\"" # The name of the company`,
		"productIdentifier": `  productIdentifier: "Acme \"Ltd\"" # single quotes, as a person might`,
		"description":       `  description: "Acme \"Ltd\""   # spaced oddly on purpose`,
		"comments":          `  comments: "Acme \"Ltd\""`,
		"version":           `  version: "Acme \"Ltd\"" # The application version`,
	} {
		path := writeBuildConfig(t, buildConfig)
		if err := writeBuildInfo(path, key, `Acme "Ltd"`); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		lines := changed(t, buildConfig, string(data))
		if len(lines) != 1 || lines[0] != want {
			t.Errorf("%s: changed %q, want %q", key, lines, want)
		}
		values, err := readBuildInfo(path)
		if err != nil || values[key] != `Acme "Ltd"` {
			t.Errorf("%s: read back %q, %v", key, values[key], err)
		}
		// Windows keeps no permission bits for the file to keep.
		if info, err := os.Stat(path); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o640 {
			t.Errorf("%s: mode %v, %v", key, info.Mode(), err)
		}
	}
}

func TestBuildInfoAddsAMissingKeyToItsSection(t *testing.T) {
	path := writeBuildConfig(t, buildConfig)
	if err := writeBuildInfo(path, "maintainer", "Ada <ada@example.com>"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(buildConfig, "  version: 0.1.0 # The application version\n", "  version: 0.1.0 # The application version\n  maintainer: \"Ada <ada@example.com>\"\n", 1)
	if string(data) != want {
		t.Fatalf("got:\n%s", data)
	}
}

func TestBuildInfoKeepsWindowsLineEndings(t *testing.T) {
	text := strings.ReplaceAll(buildConfig, "\n", "\r\n")
	path := writeBuildConfig(t, text)
	if err := writeBuildInfo(path, "comments", "new"); err != nil {
		t.Fatal(err)
	}
	if err := writeBuildInfo(path, "maintainer", "Ada"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ReplaceAll(string(data), "\r\n", ""), "\n") {
		t.Fatal("a bare line ending crept in")
	}
	if values, err := readBuildInfo(path); err != nil || values["comments"] != "new" || values["maintainer"] != "Ada" {
		t.Fatalf("%v %v", values, err)
	}
}

func TestBuildInfoFillsAnEmptyValue(t *testing.T) {
	path := writeBuildConfig(t, "info:\n  version:\n  comments: \n")
	for _, key := range []string{"version", "comments"} {
		if err := writeBuildInfo(path, key, "1"); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "info:\n  version: \"1\"\n  comments: \"1\"\n" {
		t.Fatalf("got %q", data)
	}
}

func TestBuildInfoRefusesWhatItCannotEditSafely(t *testing.T) {
	path := writeBuildConfig(t, "info:\n  description: |\n    two\n    lines\n")
	if err := writeBuildInfo(path, "description", "x"); err == nil || !strings.Contains(err.Error(), "several lines") {
		t.Fatalf("err = %v", err)
	}
	if err := writeBuildInfo(writeBuildConfig(t, "version: '3'\n"), "version", "x"); err == nil {
		t.Fatal("a file with no info section was changed")
	}
}

func projectTabFixture(t *testing.T) (*Editor, string) {
	t.Helper()
	root := t.TempDir()
	view := filepath.Join(root, "views", "home"+viewdoc.ViewFileSuffix)
	config := filepath.Join(root, "build", "config.yml")
	for path, text := range map[string]string{view: quickView, config: buildConfig} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	doc, err := Load(view)
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	e.SetPath(view)
	e.inspectorTab = "Project"
	e.inspectorDirty = true
	e.Tick()
	return e, config
}

// deployFixture is that project in the workspace that holds its identity.
func deployFixture(t *testing.T) (*Editor, string) {
	t.Helper()
	e, config := projectTabFixture(t)
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 800})
	e.ShowStage(stageDeploy)
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 800})
	e.Tick()
	return e, config
}

// Identity is found where the app is packaged, and the Inspector says where it went.
func TestIdentityLivesInDeploy(t *testing.T) {
	e, _ := projectTabFixture(t)
	if _, ok := e.UI.Lookup("settings:productName"); ok {
		t.Fatal("the Inspector still has the product name")
	}
	if !hasWidget(e, "settings:open-deploy") {
		t.Fatal("nothing says where the identity went")
	}
	if tabs := e.UI.Inspect(); !slices.ContainsFunc(tabs, func(w fluidui.WidgetInfo) bool { return w.ID == "inspector:tab:Project" }) {
		t.Fatal("the Project tab went, and it still holds the theme and windows")
	}
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 800})
	activateInspectorAction(t, e, "settings:open-deploy")
	e.Tick()
	if e.stage != stageDeploy {
		t.Fatalf("on %q", e.stage)
	}
}

func TestDeployBadIdentityIsSaidThere(t *testing.T) {
	e, _ := deployFixture(t)
	version, _ := e.UI.Lookup("settings:version")
	version.Text = "not a version"
	version.OnEvent(fluidui.Event{Type: fluidui.Blur, ID: version.ID})
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 800})
	w, ok := e.UI.Lookup("settings:issue:0")
	if !ok || !strings.Contains(w.Text, "numeric version") {
		t.Fatalf("issue %+v", w)
	}
}

func TestDeployKeepsEverySettingInReach(t *testing.T) {
	e, _ := deployFixture(t)
	for _, id := range []string{"settings:productName", "settings:companyName", "settings:productIdentifier", "settings:version", "settings:description"} {
		if _, ok := e.UI.Lookup(id); !ok {
			t.Errorf("no %s", id)
		}
	}
}

func TestDeployPanelStaysBesideWhatItShows(t *testing.T) {
	e, _ := deployFixture(t)
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 800})
	form, _ := e.Workspace.ContentBounds(deployPanelID)
	pipeline, _ := e.Workspace.ContentBounds(pipelinePanel)
	console, _ := e.Workspace.ContentBounds(consolePanel)
	if form.W > 2*deployPanelWidth || pipeline.X <= form.X || console.Y <= pipeline.Y {
		t.Fatalf("form %+v, pipeline %+v, console %+v", form, pipeline, console)
	}
	if pipeline.H <= console.H {
		t.Fatalf("the Pipeline is %v tall and the Console %v", pipeline.H, console.H)
	}
	before := form.W
	layoutEditor(t, e, fluidui.Rect{W: 1920, H: 1080})
	if form, _ = e.Workspace.ContentBounds(deployPanelID); form.W != before {
		t.Fatalf("the panel went from %v to %v with the window", before, form.W)
	}
}

func TestPressingAFormatsNameFlipsItsSwitch(t *testing.T) {
	e, config := deployFixture(t)
	taskfile := filepath.Join(configDirectory(config), "Taskfile.yml")
	if err := os.WriteFile(taskfile, []byte("sh: wails3 tool package-formats\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.UI.MeasureWidget = func(w *fluidui.Widget) (float64, float64) { return float64(len(w.Text))*8 + 8, 20 } // text has a width here
	e.deployDirty = true
	e.Tick()
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 800})
	format := packageFormatsFor(runtime.GOOS)[0].key
	flag, ok := e.UI.Lookup("settings:format:" + format)
	if !ok || !flag.Checked || flag.Disabled {
		t.Fatalf("switch %+v", flag)
	}
	label, ok := e.UI.Bounds("settings:format:" + format + ":label")
	if !ok || label.W <= 0 {
		t.Fatalf("label %+v", label)
	}
	e.UI.PointerDown(label.X+label.W/2, label.Y+label.H/2)
	e.UI.PointerUp(label.X+label.W/2, label.Y+label.H/2)
	e.Tick()
	chosen, err := chosenFormats(config)
	if err != nil || slices.Contains(chosen, format) {
		t.Fatalf("after pressing the name: %v, %v", chosen, err)
	}
}

func TestDeployFormColumnsFollowThePanel(t *testing.T) {
	for _, tc := range []struct {
		width float64
		count int
	}{{240, 1}, {340, 1}, {660, 2}, {1040, 3}, {2400, 3}} {
		count, across := deployColumns(tc.width)
		if count != tc.count || across > deployColumnMost || float64(count)*across+float64(count-1)*deployColumnGap+2*deployInset > tc.width {
			t.Fatalf("%v wide: %d of %v", tc.width, count, across)
		}
	}
}

func TestDeployFormFitsTheSmallWindow(t *testing.T) {
	e, _ := deployFixture(t)
	layoutEditor(t, e, fluidui.Rect{W: 900, H: 600})
	e.Tick()
	panel, ok := e.Workspace.ContentBounds(deployPanelID)
	if !ok {
		t.Fatal("no panel")
	}
	for _, id := range []string{"settings:productName", "settings:version", "settings:description"} {
		b, ok := e.UI.Bounds(id)
		if !ok {
			t.Fatalf("no %s", id)
		}
		if b.X < panel.X || b.X+b.W > panel.X+panel.W {
			t.Fatalf("%s %+v leaves %+v", id, b, panel)
		}
	}
}

func TestDeployShowsAndSavesBuildConfig(t *testing.T) {
	e, config := deployFixture(t)
	for id, want := range map[string]string{"settings:productName": "Notes", "settings:companyName": "My Company", "settings:productIdentifier": "com.wails.notes", "settings:version": "0.1.0", "settings:description": `It's "good"`} {
		w, ok := e.UI.Lookup(id)
		if !ok || w.Text != want {
			t.Errorf("%s shows %q, want %q", id, w.Text, want)
		}
	}
	version, _ := e.UI.Lookup("settings:version")
	version.Text = "2.0.0"
	version.OnEvent(fluidui.Event{Type: fluidui.Change, ID: version.ID, Value: "2.0.0"})
	if data, _ := os.ReadFile(config); string(data) != buildConfig {
		t.Fatal("wrote while typing")
	}
	version.OnEvent(fluidui.Event{Type: fluidui.Blur, ID: version.ID})
	e.Tick()
	if e.Status != "Saved build/config.yml" {
		t.Fatalf("status = %q", e.Status)
	}
	data, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	if lines := changed(t, buildConfig, string(data)); len(lines) != 1 || lines[0] != `  version: "2.0.0" # The application version` {
		t.Fatalf("changed %q", lines)
	}
	if e.Document.Dirty() {
		t.Fatal("the identity was also written to the view")
	}
}

// These would say something only a constructor.json has anywhere to put.
func TestProjectTabLeavesOutWhatAViewsProjectDoesNotRead(t *testing.T) {
	e, _ := projectTabFixture(t)
	if _, ok := e.UI.Lookup("settings:fileAssociations"); ok {
		t.Fatal("file associations are offered, and nothing would read them")
	}
}

func TestAViewOutsideAProjectKeepsItsIdentityInTheFile(t *testing.T) {
	if got := buildConfigPath(filepath.Join(t.TempDir(), "views", "home"+viewdoc.ViewFileSuffix)); got != "" {
		t.Fatalf("path = %q", got)
	}
	if got := buildConfigPath("constructor.json"); got != "" {
		t.Fatalf("path = %q", got)
	}
}
