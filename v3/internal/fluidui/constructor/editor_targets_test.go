package constructor

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/defaults"
	"github.com/wailsapp/wails/v3/internal/deploytargets"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/fluidui/workspaces"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const targetProject = `# my project
version: 3
project:
  name: notes
  product_name: Notes
  identifier: com.example.notes
  version: 1.0.0
windows:
  formats: [nsis]
packages:
  nsis:
    language: French # le mien
`

// fakeTools is a computer with these tools on it.
// macTools is fakeTools on a Mac, which builds for iOS.
func macTools(tools ...string) *deploytargets.Host {
	host := fakeTools(tools...)
	host.OS = "darwin"
	return host
}

func fakeTools(tools ...string) *deploytargets.Host {
	return &deploytargets.Host{
		OS: runtime.GOOS,
		LookPath: func(name string) (string, error) {
			for _, tool := range tools {
				if tool == name {
					return "/fake/" + name, nil
				}
			}
			return "", errors.New("not found")
		},
		Output:     func(name string, args ...string) (string, error) { return "1.0", nil },
		Getenv:     func(string) string { return "" },
		IsDir:      func(string) bool { return false },
		Glob:       func(string) ([]string, error) { return nil, nil },
		NSISFolder: func() string { return "" },
	}
}

// targetFixture is a Wake project on the Deploy stage, with defaults of its own.
func targetFixture(t *testing.T, manifest, globals string, host *deploytargets.Host) (*Editor, string) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if globals != "" {
		path, err := defaults.GetDefaultsPath()
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(globals), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	root := t.TempDir()
	view := filepath.Join(root, "views", "home"+viewdoc.ViewFileSuffix)
	if err := os.MkdirAll(filepath.Dir(view), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(view, []byte(quickView), 0o644); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(root, wakeConfigName)
	if err := os.WriteFile(config, []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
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
	e.ToolHost = host
	e.OnPackageTarget = func(string, []string) {}
	return openDeploy(t, e), config
}

func openDeploy(t *testing.T, e *Editor) *Editor {
	t.Helper()
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 800})
	e.ShowStage(stageDeploy)
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 800})
	settleTools(t, e)
	return e
}

func settleTools(t *testing.T, e *Editor) {
	t.Helper()
	for range 2000 {
		e.Tick()
		if e.targets.started && e.targets.checks == nil {
			e.Tick()
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("the look at this computer never finished")
}

func openPage(t *testing.T, e *Editor, page string) {
	t.Helper()
	e.ShowTargets(page)
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 800})
	e.Tick()
}

func lookup(t *testing.T, e *Editor, id string) *fluidui.Widget {
	t.Helper()
	w, ok := e.UI.Lookup(id)
	if !ok {
		t.Fatalf("no %s", id)
	}
	return w
}

func leave(t *testing.T, e *Editor, id, text string) {
	t.Helper()
	w := lookup(t, e, id)
	w.Text = text
	w.OnEvent(fluidui.Event{Type: fluidui.Commit, ID: id})
	e.Tick()
}

func choose(t *testing.T, e *Editor, id, value string) {
	t.Helper()
	w := lookup(t, e, id)
	w.Choice = value
	w.OnEvent(fluidui.Event{Type: fluidui.Change, ID: id, Value: value})
	e.Tick()
}

func source(t *testing.T, e *Editor, field string) string {
	t.Helper()
	w, ok := e.UI.Lookup(fieldWidgetID(field) + ":source")
	if !ok {
		return ""
	}
	return w.Text
}

func globalText(t *testing.T, field string) string {
	t.Helper()
	global, err := defaults.Load()
	if err != nil {
		t.Fatal(err)
	}
	found, _ := deploytargets.Find(field)
	return deploytargets.TextOf(found.Kind, global.Value(found.Global...))
}

func TestATargetOpensWherePipelineWasAndPackageComesBack(t *testing.T) {
	e, _ := targetFixture(t, targetProject, "", fakeTools("go", "makensis"))
	if _, shown := e.Workspace.ContentBounds(pipelinePanel); !shown {
		t.Fatal("no Pipeline to start with")
	}
	before, _ := e.Workspace.ContentBounds(pipelinePanel)
	// Other targets are the systems this computer is not.
	other, field := "windows", "nsis.language"
	if runtime.GOOS == "windows" {
		other, field = "linux", "linux.maintainer"
	}
	pressWidget(t, e, "settings:target:"+other+":open")
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 800})
	if e.targets.page != other {
		t.Fatalf("page %q", e.targets.page)
	}
	page, shown := e.Workspace.ContentBounds(targetsPanel)
	if !shown || page.H <= before.H || page.W < 800 {
		t.Fatalf("the page has %+v, where the Pipeline had %+v", page, before)
	}
	lookup(t, e, fieldWidgetID(field))
	e.OnPackage = func() {}
	pressWidget(t, e, deployPackage)
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 800})
	if e.targets.page != "" {
		t.Fatalf("still on %q", e.targets.page)
	}
	if after, shown := e.Workspace.ContentBounds(pipelinePanel); !shown || after.H != before.H {
		t.Fatalf("the Pipeline is back at %+v, was %+v", after, before)
	}
}

func TestAnInheritedValueShowsAndCanBeSetRevertedAndSaved(t *testing.T) {
	e, config := targetFixture(t, targetProject, "targets:\n  nsis:\n    compression: lzma\n  linux:\n    maintainer: Ada\n", fakeTools("go", "makensis"))
	openPage(t, e, "windows")
	compression := fieldWidgetID("nsis.compression")

	// From the defaults: shown, not written.
	w := lookup(t, e, compression)
	if w.Choice != "" || w.Placeholder != "LZMA" || source(t, e, "nsis.compression") != "From your defaults" {
		t.Fatalf("inherited: choice %q placeholder %q source %q", w.Choice, w.Placeholder, source(t, e, "nsis.compression"))
	}

	// Set here, by choosing.
	choose(t, e, compression, "bzip2")
	if got, _ := projectText(t, config, "nsis.compression"); got != "bzip2" {
		t.Fatalf("project has %q", got)
	}
	if source(t, e, "nsis.compression") != "This project" || !strings.Contains(fileText(t, config), "# le mien") {
		t.Fatalf("source %q\n%s", source(t, e, "nsis.compression"), fileText(t, config))
	}

	// Saved as the default, which leaves the project as it is.
	pressWidget(t, e, compression+":default")
	if got := globalText(t, "nsis.compression"); got != "bzip2" {
		t.Fatalf("defaults have %q", got)
	}
	if _, offered := e.UI.Lookup(compression + ":default"); offered {
		t.Fatal("still offers to save what is saved")
	}

	// Back to inheriting.
	pressWidget(t, e, compression+":inherit")
	if _, set := projectText(t, config, "nsis.compression"); set {
		t.Fatal("still in the project")
	}
	if got := lookup(t, e, compression).Placeholder; got != "bzip2" || source(t, e, "nsis.compression") != "From your defaults" {
		t.Fatalf("placeholder %q", got)
	}

	// Pinned: the project keeps it whatever the defaults do.
	pressWidget(t, e, compression+":pin")
	if got, set := projectText(t, config, "nsis.compression"); !set || got != "bzip2" {
		t.Fatalf("project has %q %v", got, set)
	}
}

func TestClearingAFieldGoesBackToInheriting(t *testing.T) {
	e, config := targetFixture(t, targetProject, "targets:\n  linux:\n    maintainer: Ada\n", fakeTools("go"))
	openPage(t, e, "linux")
	id := fieldWidgetID("linux.maintainer")
	if w := lookup(t, e, id); w.Text != "" || w.Placeholder != "Ada" {
		t.Fatalf("field %q placeholder %q", w.Text, w.Placeholder)
	}
	leave(t, e, id, "Bob")
	if got, set := projectText(t, config, "linux.maintainer"); !set || got != "Bob" {
		t.Fatalf("project has %q", got)
	}
	leave(t, e, id, "")
	if _, set := projectText(t, config, "linux.maintainer"); set {
		t.Fatalf("still set\n%s", fileText(t, config))
	}
}

func TestSavingAProjectPathAsADefaultNamesItInFull(t *testing.T) {
	e, config := targetFixture(t, targetProject+"    license: eula.txt\n", "", fakeTools("go", "makensis"))
	if err := os.WriteFile(filepath.Join(filepath.Dir(config), "eula.txt"), []byte("terms"), 0o644); err != nil {
		t.Fatal(err)
	}
	openPage(t, e, "windows")
	id := fieldWidgetID("nsis.license")
	if lookup(t, e, id).Invalid {
		t.Fatal("a file that is there is marked")
	}
	pressWidget(t, e, id+":default")
	if got, want := globalText(t, "nsis.license"), filepath.Join(filepath.Dir(config), "eula.txt"); got != want {
		t.Fatalf("defaults have %q", got)
	}
}

func TestADefaultCanBeEditedFromTheDefaultsPage(t *testing.T) {
	e, _ := targetFixture(t, targetProject, "", fakeTools("go"))
	openPage(t, e, pageDefaults)
	choose(t, e, fieldWidgetID("nsis.install_scope"), "user")
	if got := globalText(t, "nsis.install_scope"); got != "user" {
		t.Fatalf("defaults have %q", got)
	}
	if source(t, e, "nsis.install_scope") != "Your default" {
		t.Fatalf("source %q", source(t, e, "nsis.install_scope"))
	}
	leave(t, e, fieldWidgetID("project.company"), "Analytical")
	if got := globalText(t, "project.company"); got != "Analytical" {
		t.Fatalf("defaults have %q", got)
	}
	leave(t, e, fieldWidgetID("project.company"), "")
	if got := globalText(t, "project.company"); got != "" {
		t.Fatalf("defaults still have %q", got)
	}
}

func TestAFormatWithoutItsToolIsDisabledAndSaysWhereToGo(t *testing.T) {
	e, config := targetFixture(t, strings.Replace(targetProject, "formats: [nsis]", "formats: []", 1), "", fakeTools("go"))
	openPage(t, e, "windows")
	flag := lookup(t, e, "target:format:nsis")
	if flag.Checked || !flag.Disabled {
		t.Fatalf("the switch: %+v", flag)
	}
	if language := lookup(t, e, fieldWidgetID("nsis.language")); !language.Disabled {
		t.Fatal("the language can still be set")
	}
	if got := lookup(t, e, fieldWidgetID("nsis.language")).Tooltip; got != "Needs NSIS" {
		t.Fatalf("says %q", got)
	}
	if lookup(t, e, "target:format:msix").Disabled {
		t.Fatal("MSIX needs no NSIS")
	}
	pressWidget(t, e, "target:format:nsis:needs")
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 800})
	if e.targets.page != pageTools {
		t.Fatalf("page %q", e.targets.page)
	}
	command := lookup(t, e, "target:tool:nsis:step:0:command")
	if !strings.Contains(command.Text, "makensis") && !strings.Contains(command.Text, "NSIS") && !strings.Contains(command.Text, "nsis") {
		t.Fatalf("command %q", command.Text)
	}
	if strings.Contains(fileText(t, config), "nsis]") {
		t.Fatal("the file changed")
	}
}

func TestAFormatLeftOnWithoutItsToolCanStillBeTurnedOff(t *testing.T) {
	e, config := targetFixture(t, targetProject, "", fakeTools("go"))
	openPage(t, e, "windows")
	flag := lookup(t, e, "target:format:nsis")
	if !flag.Checked || flag.Disabled {
		t.Fatalf("the switch: %+v", flag)
	}
	flag.OnEvent(fluidui.Event{Type: fluidui.Change, ID: flag.ID, Value: false})
	if chosen, _ := chosenFormats(config); slices.Contains(chosen, "nsis") {
		t.Fatalf("chose %v", chosen)
	}
}

type fakeClipboard struct{ text string }

func (c *fakeClipboard) ReadText() (string, error) { return c.text, nil }
func (c *fakeClipboard) WriteText(text string) error {
	c.text = text
	return nil
}

func TestCheckAgainFindsWhatWasInstalled(t *testing.T) {
	tools := []string{"go"}
	host := fakeTools("go")
	host.LookPath = func(name string) (string, error) {
		for _, tool := range tools {
			if tool == name {
				return "/fake/" + name, nil
			}
		}
		return "", errors.New("not found")
	}
	e, _ := targetFixture(t, targetProject, "", host)
	clipboard := &fakeClipboard{}
	e.UI.Clipboard = clipboard
	openPage(t, e, pageTools)
	pressWidget(t, e, "target:tool:nsis:install") // an optional tool's steps open when asked for
	e.Tick()
	lookup(t, e, "target:tool:nsis:step:0:command")
	pressWidget(t, e, "target:tool:nsis:step:0:copy")
	if !strings.Contains(strings.ToLower(clipboard.text), "nsis") {
		t.Fatalf("copied %q", clipboard.text)
	}

	// What is found is kept, and looked for again only when asked.
	tools = append(tools, "makensis")
	e.deployDirty = true
	e.Tick()
	if !e.targets.report.Lacks("nsis") {
		t.Fatal("looked again without being asked")
	}
	pressWidget(t, e, "target:tools:again")
	settleTools(t, e)
	if e.targets.report.Lacks("nsis") {
		t.Fatal("did not find it")
	}
	if _, stillThere := e.UI.Lookup("target:tool:nsis:step:0:command"); stillThere {
		t.Fatal("still says how to install what is here")
	}
}

func TestSigningSaysWhatItLacksOnce(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("about a Mac")
	}
	host := fakeTools("go")
	e, _ := targetFixture(t, targetProject, "", host)
	openPage(t, e, "darwin")
	lookup(t, e, "target:section:signing:needs")
	if !lookup(t, e, fieldWidgetID("darwin.identity")).Disabled {
		t.Fatal("a signing identity with nothing to sign with")
	}
	if lookup(t, e, fieldWidgetID("darwin.entitlements")).Disabled {
		t.Fatal("a path needs nothing installed to be written down")
	}
}

func TestLookingForToolsDoesNotHoldTheEditorUp(t *testing.T) {
	host := fakeTools("go", "makensis", "docker")
	release := make(chan struct{})
	defer close(release)
	host.Output = func(string, ...string) (string, error) {
		<-release
		return "", errors.New("gave up")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	// Every system has a package, so each row other than the host's counts them.
	project := strings.Replace(targetProject, "windows:\n  formats: [nsis]\n", "windows:\n  formats: [nsis]\nlinux:\n  formats: [deb]\ndarwin:\n  formats: [dmg]\n", 1)
	e, _ := targetFixtureNoWait(t, project, host)
	done := make(chan struct{})
	go func() {
		openPage(t, e, pageTools)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("the page waited for the tools")
	}
	if e.targets.report.Lacks("nsis") {
		t.Fatal("held something unknown against the project")
	}
	if got := lookup(t, e, "target:tools:title").Text; got != "Checking tools…" {
		t.Fatalf("says %q", got)
	}
	if !lookup(t, e, "target:tools:again").Disabled {
		t.Fatal("can check twice at once")
	}
	// The rows of other systems say which tools are being looked for, not just that
	// something is.
	e.ShowTargets("")
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 800})
	e.Tick()
	for _, system := range []string{"darwin", "windows", "linux"} {
		if system == host.OS {
			continue
		}
		id := "settings:target:" + system + ":count"
		w, ok := e.UI.Lookup(id)
		if !ok {
			// What it needs is known without looking, such as a Mac from Windows.
			if _, needs := e.UI.Lookup("settings:target:" + system + ":needs"); !needs {
				t.Errorf("%s says neither what it needs nor that it is looking", system)
			}
			continue
		}
		if !strings.HasPrefix(w.Text, "Checking the tools for ") {
			t.Errorf("%s says %q while it looks", id, w.Text)
		}
	}
}

func targetFixtureNoWait(t *testing.T, manifest string, host *deploytargets.Host) (*Editor, string) {
	t.Helper()
	root := t.TempDir()
	view := filepath.Join(root, "views", "home"+viewdoc.ViewFileSuffix)
	if err := os.MkdirAll(filepath.Dir(view), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(view, []byte(quickView), 0o644); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(root, wakeConfigName)
	if err := os.WriteFile(config, []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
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
	e.ToolHost = host
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 800})
	e.ShowStage(stageDeploy)
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 800})
	return e, config
}

func TestWhatIsFoundOutWaitsForSomeoneTyping(t *testing.T) {
	host := fakeTools("go", "makensis")
	gate := make(chan struct{})
	host.Output = func(string, ...string) (string, error) {
		<-gate
		return "1.0", nil
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	e, _ := targetFixtureNoWait(t, targetProject, host)
	e.ShowTargets("linux")
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 800})
	e.Tick()
	id := fieldWidgetID("linux.maintainer")
	if err := e.UI.Focus(id); err != nil {
		t.Fatal(err)
	}
	lookup(t, e, id).Text = "half typ"
	close(gate)
	for range 2000 {
		e.Tick()
		if e.targets.checks == nil {
			break
		}
		time.Sleep(time.Millisecond)
	}
	e.Tick()
	if got := lookup(t, e, id).Text; got != "half typ" {
		t.Fatalf("the field went: %q", got)
	}
	if !e.targets.pending {
		t.Fatal("what was found was dropped")
	}
	if err := e.UI.Focus("target:close"); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if e.targets.pending {
		t.Fatal("still waiting after they left")
	}
}

func TestWhatANativeProjectAndAnOwnScriptDecideIsSaid(t *testing.T) {
	manifest := strings.Replace(targetProject, "  version: 1.0.0\n", "  version: 1.0.0\n  native: true\n", 1)
	manifest = strings.Replace(manifest, "    language: French # le mien\n", "    template: build/my.nsi\n", 1)
	e, _ := targetFixture(t, manifest, "", fakeTools("go", "makensis"))
	openPage(t, e, "windows")
	for field, says := range map[string]string{"nsis.webview2": "Not in a native app", "nsis.language": "Your script decides", "nsis.shortcuts": "Your script decides"} {
		if w := lookup(t, e, fieldWidgetID(field)); !w.Disabled || source(t, e, field) != says {
			t.Errorf("%s: disabled %v, says %q", field, w.Disabled, source(t, e, field))
		}
	}
	if lookup(t, e, fieldWidgetID("nsis.compression")).Disabled || lookup(t, e, fieldWidgetID("nsis.install_scope")).Disabled {
		t.Fatal("these reach a script of one's own")
	}
}

func TestAnOlderProjectShowsWhatAppliesAndSaysWhy(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	e, config := deployFixture(t)
	settleTools(t, e)
	openPage(t, e, "windows")
	lookup(t, e, "target:task-note")
	if w := lookup(t, e, fieldWidgetID("nsis.language")); !w.Disabled {
		t.Fatal("a Taskfile project can set what it would ignore")
	}
	if source(t, e, "nsis.language") != "Wake only" {
		t.Fatalf("says %q", source(t, e, "nsis.language"))
	}
	// Signing is read by wails3 sign, from the defaults, in any project.
	id := fieldWidgetID("windows.timestamp_server")
	if lookup(t, e, id).Disabled {
		t.Fatal("wails3 sign reads this")
	}
	leave(t, e, id, "http://example.test/stamp")
	if got := globalText(t, "windows.timestamp_server"); got != "http://example.test/stamp" {
		t.Fatalf("defaults have %q", got)
	}
	if strings.Contains(fileText(t, config), "example.test") {
		t.Fatal("went in the project, which reads no such thing")
	}
	// Its maintainer is still its own.
	openPage(t, e, "linux")
	maintainer := fieldWidgetID("linux.maintainer")
	leave(t, e, maintainer, "Ada")
	if values, err := readBuildInfo(config); err != nil || values["maintainer"] != "Ada" {
		t.Fatalf("config has %v %v", values, err)
	}
}

func TestAProjectWithAPhoneShowsItsSettings(t *testing.T) {
	if !phonesOffered {
		t.Skip("Deploy offers no phone: see phonesOffered")
	}
	e, _ := targetFixture(t, targetProject+"ios:\n  bundle_id: com.example.notes\n", "", macTools("go")) // only a Mac opens iOS
	openPage(t, e, "ios")
	if !lookup(t, e, "target:format:ipa").Checked {
		t.Fatal("Wake makes an IPA for a project with iOS and no list, as the switch should say")
	}
	if got, set := e.readTargetFacts().layered(targetField(t, "ios.bundle_id")).Project, true; !set || got != "com.example.notes" {
		t.Fatalf("bundle ID %q", got)
	}
}

func TestPackagingForAnotherPlatformAsksForWhatIsOn(t *testing.T) {
	e, _ := targetFixture(t, targetProject, "", fakeTools("go", "makensis"))
	var target string
	var formats []string
	e.OnPackageTarget = func(asked string, chosen []string) { target, formats = asked, chosen }
	page := "windows"
	if runtime.GOOS == "windows" {
		page = "linux"
	}
	openPage(t, e, page)
	button := lookup(t, e, "target:package")
	if page == "windows" {
		if button.Disabled {
			t.Fatal("nothing stands in the way")
		}
		pressWidget(t, e, "target:package")
		if target != "windows/amd64" || len(formats) != 1 || formats[0] != "nsis" {
			t.Fatalf("asked for %q %v", target, formats)
		}
		if e.targets.page != "" {
			t.Fatal("the Pipeline should show what happens next")
		}
	}
}

func TestEveryPageFitsTheSmallestWindow(t *testing.T) {
	e, _ := targetFixture(t, phoneProject, "targets:\n  nsis:\n    compression: lzma\n", fakeTools("go"))
	size := fluidui.Rect{W: 900, H: 600}
	for _, page := range []string{"darwin", "windows", "linux", "ios", "android", pageDefaults, pageTools} {
		e.ShowTargets(page)
		layoutEditor(t, e, size)
		layoutEditor(t, e, size)
		e.Tick()
		layoutEditor(t, e, size)
		// The way back is the last thing along, so everything before it is on the panel.
		nav, _ := e.UI.Bounds(targetsNav)
		if back, found := e.UI.Bounds("target:close"); !found || back.X+back.W > nav.X+nav.W {
			t.Fatalf("on %s the way back is at %+v in %+v", page, back, nav)
		}
		content, shown := e.Workspace.ContentBounds(targetsPanel)
		if !shown || content.W < 400 {
			t.Fatalf("%s has %+v", page, content)
		}
		form, _ := e.UI.Bounds(targetsForm)
		for _, w := range e.UI.Inspect() {
			if !strings.HasPrefix(w.ID, "target:") {
				continue
			}
			b, ok := e.UI.Bounds(w.ID)
			if !ok || b.W <= 0 {
				continue
			}
			if b.X < form.X-1 || b.X+b.W > form.X+form.W+1 {
				t.Errorf("%s: %s runs from %.0f to %.0f in a page from %.0f to %.0f", page, w.ID, b.X, b.X+b.W, form.X, form.X+form.W)
			}
		}
	}
}

func TestALayoutSavedBeforeThePanelExistedIsKept(t *testing.T) {
	e, _ := targetFixture(t, targetProject, "", fakeTools("go"))
	e.ShowStage(stageDesign)
	state := e.Workspace.Snapshot()
	state.Widths[workspaces.Left] = 333
	state.Panels = slices.DeleteFunc(slices.Clone(state.Panels), func(p workspaces.PanelState) bool { return p.ID == targetsPanel })
	delete(state.Shares, targetsPanel)
	old, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	var saved workspaces.State
	if err := json.Unmarshal(old, &saved); err != nil {
		t.Fatal(err)
	}
	var strip func(*workspaces.LayoutNode) *workspaces.LayoutNode
	strip = func(n *workspaces.LayoutNode) *workspaces.LayoutNode {
		var children []*workspaces.LayoutNode
		var sizes []float64
		for i, child := range n.Children {
			if slices.Contains(child.Tabs, targetsPanel) && len(child.Tabs) == 1 {
				continue
			}
			children = append(children, strip(child))
			sizes = append(sizes, n.Sizes[i])
		}
		n.Children, n.Sizes = children, sizes
		n.Tabs = slices.DeleteFunc(n.Tabs, func(id string) bool { return id == targetsPanel })
		return n
	}
	saved.Root = strip(saved.Root)
	adopted := withTargetsPanel(saved)
	if err := e.Workspace.Restore(adopted); err != nil {
		t.Fatalf("the workspace refused it: %v", err)
	}
	if got := e.Workspace.Snapshot().Widths[workspaces.Left]; got != 333 {
		t.Fatalf("the arrangement went: width %v", got)
	}
	if again := withTargetsPanel(adopted); !reflect.DeepEqual(again, adopted) {
		t.Fatal("adopted it twice")
	}
}

// Package made the desktop formats only, with iOS and Android added, and said nothing.
func TestDeploySaysPackageLeavesOutAddedPhones(t *testing.T) {
	if !phonesOffered {
		t.Skip("Deploy offers no phone: see phonesOffered")
	}
	e, _ := targetFixture(t, targetProject, "", fakeTools("go"))
	if _, ok := e.UI.Lookup("settings:phones-note"); ok {
		t.Fatal("a note with no phone added")
	}
	phones, _ := targetFixture(t, phoneProject, "", macTools("go")) // where iOS is a target, not greyed out
	note, ok := phones.UI.Lookup("settings:phones-note")
	if !ok || !strings.Contains(note.Text, "Package leaves out iOS and Android") {
		t.Fatalf("with phones added the Deploy panel says %+v", note)
	}
}

// The Deploy page's list of other targets asks of Linux what Wake's planner does: a
// native project is built for it with cgo, as a webview project is, so from a Mac it
// needs Docker.
func TestTheDeployPageAsksTheSameOfLinuxForANativeProject(t *testing.T) {
	linux := strings.Replace(targetProject, "windows:\n  formats: [nsis]\n", "windows:\n  formats: [nsis]\nlinux:\n  formats: [deb]\n", 1)
	for _, native := range []bool{false, true} {
		manifest := linux
		if native {
			manifest = strings.Replace(manifest, "  version: 1.0.0\n", "  version: 1.0.0\n  native: true\n", 1)
		}
		host := fakeTools("go")
		host.OS = "darwin"
		e, _ := targetFixture(t, manifest, "", host)
		needs, asks := e.UI.Lookup("settings:target:linux:needs")
		if !asks || needs.Text != "Needs Docker" {
			t.Errorf("native %v: asks %v %q", native, asks, needs.Text)
		}
	}
}

func TestToolsSaysWhatIsNeededAndFoldsWhatIsNot(t *testing.T) {
	for _, haveGo := range []bool{true, false} {
		tools := []string{}
		if haveGo {
			tools = append(tools, "go")
		}
		e, _ := targetFixture(t, targetProject, "", fakeTools(tools...))
		e.ShowTargets(pageTools)
		e.Tick()
		e.Tick()
		has := func(id string) bool { _, ok := e.UI.Lookup(id); return ok }
		if !has("target:tools:required:title") || !has("target:tools:optional:title") {
			t.Fatal("the page does not say what is required and what is optional")
		}
		// A tool nothing builds without shows how to get it at once.
		if got := has("target:tool:go:step:0:command") || has("target:tool:go:step:0:label"); got == haveGo {
			t.Fatalf("Go installed %v: its steps showing %v", haveGo, got)
		}
		// One only some builds use waits to be asked.
		if has("target:tool:nsis:step:0:command") {
			t.Fatal("an optional tool's install steps show before they are asked for")
		}
		install, ok := e.UI.Lookup("target:tool:nsis:install")
		if !ok {
			t.Fatal("no way to see how to install NSIS")
		}
		install.OnEvent(fluidui.Event{Type: fluidui.Click, ID: install.ID})
		e.Tick()
		e.Tick()
		if !has("target:tool:nsis:step:0:command") {
			t.Fatal("How to install showed nothing")
		}
	}
}

// TestBuildAndPackageAreAtTheFootOfTheDeployPanel keeps them under what they make, in
// the panel and out of its scroll, and the navbar to what every stage has.
func TestBuildAndPackageAreAtTheFootOfTheDeployPanel(t *testing.T) {
	e, _ := wakeEditor(t)
	e.OnBuild, e.OnPackage = func() {}, func() {}
	openDeploy(t, e)
	panel, ok := e.Workspace.ContentBounds(deployPanelID)
	if !ok {
		t.Fatal("no Deploy panel")
	}
	scroll := editorBounds(t, e, deployScroll)
	build, pack := editorBounds(t, e, deployBuild), editorBounds(t, e, deployPackage)
	for name, b := range map[string]fluidui.Rect{deployBuild: build, deployPackage: pack} {
		if editorInfo(e, name).Hidden || e.widgets[name].Disabled {
			t.Fatalf("%s is not offered", name)
		}
		if b.Y < scroll.Y+scroll.H || b.Y+b.H > panel.Y+panel.H || b.X < panel.X || b.X+b.W > panel.X+panel.W {
			t.Fatalf("%s is at %+v, not at the foot of a panel at %+v under a form ending at %v", name, b, panel, scroll.Y+scroll.H)
		}
	}
	if build.X+build.W > pack.X || pack.W < build.W {
		t.Fatalf("Package, at %+v, is not after a narrower Build at %+v", pack, build)
	}
	if !e.widgets["editor:build-app"].Hidden {
		t.Fatal("the navbar still has Build on Deploy")
	}
}
