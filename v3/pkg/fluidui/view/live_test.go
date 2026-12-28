package view

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const liveView = `{
  "version": 1, "requires": ["wails.native-views/1"], "name": "Live",
  "theme": {"family": "australis", "mode": "light"},
  "windows": [{"id": "main", "name": "Live", "title": "Live", "width": 320, "height": 240,
    "root": {"id": "page", "type": "page", "children": [
      {"id": "title", "type": "heading", "props": {"text": "TITLE"}},
      {"id": "name", "type": "input", "bindings": {"value": {"source": "form.name", "mode": "twoWay"}}}
    ]}}]}`

func mountedView(t *testing.T, view *View) *window.View {
	t.Helper()
	native, err := view.mount()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(view.dispose)
	return native
}

func controlText(t *testing.T, view *View, native *window.View, node string) string {
	t.Helper()
	widget, ok := native.UI.Lookup(viewdoc.WidgetID(node))
	if !ok {
		t.Fatalf("no widget for %s", node)
	}
	return widget.Text
}

func liveProject(t *testing.T) (string, *Bindings, *fluidui.Property[string]) {
	t.Helper()
	if !liveViewsAllowed {
		t.Skip("production builds do not follow files")
	}
	dir := t.TempDir()
	write(t, filepath.Join(dir, "main.view.json"), strings.ReplaceAll(liveView, "TITLE", "First"))
	t.Setenv(LiveDirectoryEnv, dir)
	name := fluidui.NewProperty("kept")
	bindings := NewBindings()
	Bind(bindings, "form.name", name)
	return dir, bindings, name
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func waitFor(t *testing.T, native *window.View, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		native.Update()
		if ready() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("the view did not change")
}

func TestLiveViewFollowsFilesAndKeepsState(t *testing.T) {
	dir, bindings, name := liveProject(t)
	view, err := LoadView(fstest.MapFS{}, "main.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	native.Update()
	write(t, filepath.Join(dir, "main.view.json"), strings.ReplaceAll(liveView, "TITLE", "Second"))
	waitFor(t, native, func() bool { return controlText(t, view, native, "title") == "Second" })
	if got := view.control("name").Text; got != "kept" {
		t.Fatalf("input shows %q after reload", got)
	}
	name.Set("changed")
	native.Update()
	if got := view.control("name").Text; got != "changed" {
		t.Fatalf("bindings stopped working after reload: %q", got)
	}
	if view.scope.Closed() {
		t.Fatal("the view is using a disposed scope")
	}
}

func TestLiveViewShowsAMistakeAndRecovers(t *testing.T) {
	dir, bindings, _ := liveProject(t)
	view, err := LoadView(fstest.MapFS{}, "main.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	broken := strings.ReplaceAll(strings.ReplaceAll(liveView, "TITLE", "Broken"), `"heading"`, `"headng"`)
	write(t, filepath.Join(dir, "main.view.json"), broken)
	problem := func() (*fluidui.Widget, bool) { return native.UI.Lookup(problemWidget) }
	waitFor(t, native, func() bool { _, shown := problem(); return shown })
	banner, _ := problem()
	if !strings.Contains(banner.Content, "headng") {
		t.Fatalf("banner says %q", banner.Content)
	}
	if got := controlText(t, view, native, "title"); got != "First" {
		t.Fatalf("the last good view should stay: %q", got)
	}
	write(t, filepath.Join(dir, "main.view.json"), strings.ReplaceAll(liveView, "TITLE", "Fixed"))
	waitFor(t, native, func() bool { _, shown := problem(); return !shown })
	if got := controlText(t, view, native, "title"); got != "Fixed" {
		t.Fatalf("title = %q", got)
	}
}

func TestLiveViewRestylesFromAThemeFile(t *testing.T) {
	dir, bindings, _ := liveProject(t)
	write(t, filepath.Join(dir, "themes", "brand.theme.json"), `{"extends": "australis", "tokens": {"primary": "#6d28d9"}, "metrics": {"buttonHeight": 50}}`)
	write(t, filepath.Join(dir, "main.view.json"), strings.ReplaceAll(strings.ReplaceAll(liveView, "TITLE", "x"), `"family": "australis"`, `"family": "brand"`))
	view, err := LoadView(fstest.MapFS{}, "main.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	if native.Theme.Primary.R != 0x6d || native.UI.Skin().Metrics().ButtonHeight != 50 {
		t.Fatalf("theme file ignored: %+v", native.Theme.Primary)
	}
	write(t, filepath.Join(dir, "themes", "brand.theme.json"), `{"extends": "australis", "tokens": {"primary": "#ff0000"}}`)
	waitFor(t, native, func() bool { return native.Theme.Primary.R == 0xff })
}

func TestComponentFileAddedWhileRunning(t *testing.T) {
	dir, bindings, _ := liveProject(t)
	view, err := LoadView(fstest.MapFS{}, "main.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	write(t, filepath.Join(dir, "components", "stat-tile.component.json"), tile)
	write(t, filepath.Join(dir, "main.view.json"), strings.Replace(strings.ReplaceAll(liveView, "TITLE", "x"),
		`{"id": "name",`, `{"id": "t", "type": "stat-tile", "props": {"caption": "Users"}}, {"id": "name",`, 1))
	waitFor(t, native, func() bool { _, ok := native.UI.Lookup(viewdoc.WidgetID("t/caption")); return ok })
	if got := controlText(t, view, native, "t/caption"); got != "Users" {
		t.Fatalf("caption = %q", got)
	}
}

func TestProductionStyleViewIgnoresUnrelatedRegistration(t *testing.T) {
	bindings := NewBindings()
	Bind(bindings, "form.name", fluidui.NewProperty(""))
	files := fstest.MapFS{"main.view.json": {Data: []byte(strings.ReplaceAll(liveView, "TITLE", "x"))}}
	view, err := LoadView(files, "main.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	control := view.control("name")
	if err := bindings.RegisterComponent("stat-tile", []byte(tile)); err != nil {
		t.Fatal(err)
	}
	native.Update()
	if view.control("name") != control {
		t.Fatal("a component this view does not use rebuilt it")
	}
}

// A component can be sound in itself and still break the view that uses it.
func TestRegisteredComponentThatBreaksAViewReachesOnError(t *testing.T) {
	broken := strings.ReplaceAll(tile, `"events": {"click": "{press}"}`, `"events": {"click": "no.such.action"}`)
	for name, directory := range map[string]string{"production": "", "development": t.TempDir()} {
		t.Run(name, func(t *testing.T) {
			bindings := NewBindings()
			Bind(bindings, "form.name", fluidui.NewProperty(""))
			if err := bindings.RegisterComponent("stat-tile", []byte(tile)); err != nil {
				t.Fatal(err)
			}
			source := strings.Replace(liveView, `{"id": "name",`, `{"id": "t", "type": "stat-tile", "props": {"caption": "Users"}}, {"id": "name",`, 1)
			view, err := parseView(fstest.MapFS{"a.view.json": {Data: []byte(source)}}, "a.view.json", bindings, false)
			if err != nil {
				t.Fatal(err)
			}
			if directory != "" {
				view.live = &liveSource{directory: directory}
			}
			var reported error
			view.onError = func(err error) { reported = err }
			native := mountedView(t, view)
			if err := bindings.RegisterComponent("stat-tile", []byte(broken)); err != nil {
				t.Fatalf("a sound component was refused: %v", err)
			}
			native.Update()
			if reported == nil || !strings.Contains(reported.Error(), "no.such.action") {
				t.Fatalf("OnError got %v", reported)
			}
			_, banner := native.UI.Lookup(problemWidget)
			if banner != (directory != "") {
				t.Fatalf("banner shown: %v", banner)
			}
		})
	}
}

func TestRegisterComponentRefusesAComponentThatIsWrongInItself(t *testing.T) {
	bindings := NewBindings()
	err := bindings.RegisterComponent("stat-tile", []byte(strings.Replace(tile, `{"label": "Open"}`, `{"lable": "Open"}`, 1)))
	if err == nil || !strings.Contains(err.Error(), "did you mean label?") {
		t.Fatalf("err = %v", err)
	}
	if len(bindings.components) != 0 {
		t.Fatal("a refused component was kept")
	}
}

func TestProblemBannerNeverCutsAProblem(t *testing.T) {
	failure := &ViewError{View: "a.view.json"}
	for i := range 30 {
		failure.Diagnostics = append(failure.Diagnostics, Diagnostic{Node: fmt.Sprintf("node%d", i), Property: "icon", Message: "unknown icon \"sparklez\"; did you mean sparkle?"})
	}
	text := problemText(failure)
	if !strings.Contains(text, " more") || strings.Count(text, "sparkle?") < 3 {
		t.Fatalf("text = %q", text)
	}
	for part := range strings.SplitSeq(strings.Split(text, "…")[0], "; ") {
		if part != "" && !strings.HasPrefix(part, "node ") && !strings.HasPrefix(part, "a.view.json") && !strings.HasPrefix(part, "did you mean") {
			t.Fatalf("a problem was cut: %q in %q", part, text)
		}
	}
	long := &ViewError{View: "a.view.json", Diagnostics: []Diagnostic{{Message: strings.Repeat("x", 600)}, {Message: "second"}}}
	if text := problemText(long); !strings.Contains(text, strings.Repeat("x", 600)) || !strings.HasSuffix(text, "… and 1 more") {
		t.Fatalf("the first problem is not whole: %q", text)
	}
	if got := problemText(errors.New(strings.Repeat("word ", 100))); len(got) > problemLimit+len("…") || !strings.HasSuffix(got, "word…") {
		t.Fatalf("plain error = %q", got)
	}
}

func TestRegisteredComponentIsFirstClassAndItsEventsFireWithoutGo(t *testing.T) {
	bindings := NewBindings()
	Bind(bindings, "form.name", fluidui.NewProperty(""))
	source := strings.Replace(strings.ReplaceAll(liveView, "TITLE", "x"),
		`{"id": "name",`, `{"id": "t", "type": "stat-tile", "props": {"caption": "Users"}}, {"id": "name",`, 1)
	files := fstest.MapFS{"main.view.json": {Data: []byte(source)}}
	if _, err := LoadView(files, "main.view.json", bindings); err == nil {
		t.Fatal("an unknown component should be refused")
	}
	if err := bindings.RegisterComponent("button", []byte(tile)); err == nil {
		t.Fatal("a component must not replace a built-in")
	}
	if err := bindings.RegisterComponent("stat-tile", []byte(tile)); err != nil {
		t.Fatal(err)
	}
	view, err := LoadView(files, "main.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	if got := controlText(t, view, native, "t/caption"); got != "Users" {
		t.Fatalf("caption = %q", got)
	}
	raised := make(chan ComponentEvent, 1)
	view.OnComponentEvent(func(event ComponentEvent) { raised <- event })
	native.UI.Dispatch(fluidui.Event{ID: viewdoc.WidgetID("t/open"), Type: fluidui.Click})
	select {
	case event := <-raised:
		if event != (ComponentEvent{Component: "stat-tile", Node: "t", Event: "press"}) {
			t.Fatalf("event = %+v", event)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the event did not fire")
	}

	replacement := strings.ReplaceAll(tile, `"{caption}"`, `"Hello {caption}"`)
	if err := bindings.RegisterComponent("stat-tile", []byte(replacement)); err != nil {
		t.Fatal(err)
	}
	waitFor(t, native, func() bool { return controlText(t, view, native, "t/caption") == "Hello Users" })
}

func TestReloadsNeverReachAProductionBuildsDisk(t *testing.T) {
	t.Setenv(LiveDirectoryEnv, "")
	if liveDirectory() != "" {
		t.Fatal("no directory should mean the embedded files")
	}
}

func TestSetFamilyRestylesARunningViewAndOutlastsAReload(t *testing.T) {
	dir, bindings, name := liveProject(t)
	write(t, filepath.Join(dir, "themes", "brand.theme.json"), `{"extends": "australis", "tokens": {"primary": "#6d28d9"}}`)
	view, err := LoadView(fstest.MapFS{}, "main.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	if err := view.SetFamily("missing"); err == nil {
		t.Fatal("an unknown family should be refused")
	}
	if err := view.SetFamily("brand"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, native, func() bool { return native.Theme.Primary.R == 0x6d })
	if got := view.control("name").Text; got != name.Get() {
		t.Fatalf("input shows %q", got)
	}
	write(t, filepath.Join(dir, "main.view.json"), strings.ReplaceAll(liveView, "TITLE", "Later"))
	waitFor(t, native, func() bool { return controlText(t, view, native, "title") == "Later" })
	if native.Theme.Primary.R != 0x6d {
		t.Fatal("a reload undid the chosen family")
	}
}

func TestThemeToggleTellsTheApplication(t *testing.T) {
	bindings := NewBindings()
	source := strings.Replace(strings.ReplaceAll(strings.ReplaceAll(liveView, "TITLE", "x"), `, "bindings": {"value": {"source": "form.name", "mode": "twoWay"}}`, ""),
		`{"id": "name",`, `{"id": "toggle", "type": "theme-toggle"}, {"id": "name",`, 1)
	view, err := LoadView(fstest.MapFS{"main.view.json": {Data: []byte(source)}}, "main.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	changed := make(chan bool, 1)
	view.OnAppearanceChange(func(dark bool) { changed <- dark })
	native.UI.Dispatch(fluidui.Event{ID: viewdoc.WidgetID("toggle"), Type: fluidui.Click, Value: "dark"})
	select {
	case dark := <-changed:
		if !dark {
			t.Fatal("light turned to light")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the application was not told")
	}
	chose := make(chan Appearance, 1)
	view.OnAppearanceChoice(func(choice Appearance) { chose <- choice })
	native.UI.Dispatch(fluidui.Event{ID: viewdoc.WidgetID("toggle"), Type: fluidui.Click, Value: "system"})
	select {
	case choice := <-chose:
		if choice != AppearanceSystem {
			t.Fatalf("System was told as %v", choice)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the application was not told of System")
	}
	select {
	case <-changed:
		t.Fatal("System was told as a change between light and dark")
	case <-time.After(100 * time.Millisecond):
	}
}

// writeManifest stands in for wails3 edit sync, which runs before Go compiles.
func writeManifest(t *testing.T, dir string, types map[string]string, actions ...string) {
	t.Helper()
	listed := manifest{Version: 1, Actions: actions}
	for _, name := range sortedKeys(types) {
		listed.Properties = append(listed.Properties, manifestProperty{Name: name, Type: types[name]})
	}
	data, err := json.Marshal(listed)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, ManifestFile), string(data))
}

// settle runs long enough for the file watcher to have seen and read a save.
func settle(native *window.View) {
	for deadline := time.Now().Add(4 * livePollInterval); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		native.Update()
	}
}

func bannerText(native *window.View) string {
	banner, shown := native.UI.Lookup(problemWidget)
	if !shown {
		return ""
	}
	return banner.Content
}

func withTitle(title string) string { return strings.ReplaceAll(liveView, "TITLE", title) }

func withNode(title, node string) string {
	return strings.Replace(withTitle(title), `{"id": "name", "type": "input"`, node+`, {"id": "name", "type": "input"`, 1)
}

func TestManifestAheadOfTheBinaryDoesNotStopViewEdits(t *testing.T) {
	dir, bindings, _ := liveProject(t)
	writeManifest(t, dir, map[string]string{"form.name": "string"})
	view, err := LoadView(fstest.MapFS{}, "main.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)

	// The tester's save: Go gained a name and does not compile, so sync has written
	// the manifest and the binary is the old one.
	writeManifest(t, dir, map[string]string{"form.name": "string", "preferences.broken": "bool"}, "preferences.save")
	settle(native)
	if got := bannerText(native); got != "" {
		t.Fatalf("a save the view does not depend on was refused: %s", got)
	}
	write(t, filepath.Join(dir, "main.view.json"), withTitle("Edited"))
	waitFor(t, native, func() bool { return controlText(t, view, native, "title") == "Edited" })
	if got := bannerText(native); got != "" {
		t.Fatalf("the view changed but the banner stayed: %s", got)
	}

	// Using the new name cannot work yet, and a rebuild is coming, so nothing is said
	// and the last good view stands. It waits for that rather than giving up.
	bound := `{"id": "ok", "type": "switch", "props": {"label": "x"}, "bindings": {"checked": {"source": "preferences.broken", "mode": "twoWay"}}}`
	reloads := reloadsOf(view)
	write(t, filepath.Join(dir, "main.view.json"), withNode("Waiting", bound))
	waitFor(t, native, func() bool { return reloadsOf(view) > reloads })
	settle(native)
	if got := bannerText(native); got != "" {
		t.Fatalf("a banner for what a rebuild will fix: %s", got)
	}
	if title := controlText(t, view, native, "title"); title != "Edited" {
		t.Fatalf("the last good view was lost: %q", title)
	}

	// Taking the use out again is a working edit with Go still broken.
	write(t, filepath.Join(dir, "main.view.json"), withTitle("Recovered"))
	waitFor(t, native, func() bool { return controlText(t, view, native, "title") == "Recovered" })
	if got := bannerText(native); got != "" {
		t.Fatalf("banner stayed: %s", got)
	}
}

// reloadsOf counts the reloads a view has dealt with, kept or refused.
func reloadsOf(view *View) int64 { return view.reloads.Load() }

func TestReloadSaysNothingOfWhatARebuildWillBring(t *testing.T) {
	refused := func(pending ...bool) *ViewError {
		e := &ViewError{View: "main.view.json"}
		for _, waiting := range pending {
			e.Diagnostics = append(e.Diagnostics, Diagnostic{Message: "x", pending: waiting})
		}
		return e
	}
	if !refused(true, true).awaitsRebuild() {
		t.Fatal("all of it is the rebuild's")
	}
	if refused(true, false).awaitsRebuild() || refused().awaitsRebuild() {
		t.Fatal("a real problem went unsaid")
	}
}

func TestANewActionIsNoProblem(t *testing.T) {
	dir, bindings, _ := liveProject(t)
	view, err := LoadView(fstest.MapFS{}, "main.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	writeManifest(t, dir, map[string]string{"form.name": "string"}, "form.save")
	reloads := reloadsOf(view)
	write(t, filepath.Join(dir, "main.view.json"), withNode("X", `{"id": "go", "type": "button", "props": {"label": "x"}, "events": {"click": "form.save"}}`))
	waitFor(t, native, func() bool { return reloadsOf(view) > reloads })
	settle(native)
	if got := bannerText(native); got != "" {
		t.Fatalf("banner says %q", got)
	}
}

func TestANewTypeIsNoProblem(t *testing.T) {
	dir, bindings, _ := liveProject(t)
	view, err := LoadView(fstest.MapFS{}, "main.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	writeManifest(t, dir, map[string]string{"form.name": "bool"})
	reloads := reloadsOf(view)
	write(t, filepath.Join(dir, "main.view.json"), withNode("X", `{"id": "ok", "type": "switch", "props": {"label": "x"}, "bindings": {"checked": {"source": "form.name", "mode": "twoWay"}}}`))
	waitFor(t, native, func() bool { return reloadsOf(view) > reloads })
	settle(native)
	if got := bannerText(native); got != "" {
		t.Fatalf("banner says %q", got)
	}
}

func TestReloadStillReportsANameNobodyHas(t *testing.T) {
	dir, bindings, _ := liveProject(t)
	writeManifest(t, dir, map[string]string{"form.name": "string"})
	view, err := LoadView(fstest.MapFS{}, "main.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	write(t, filepath.Join(dir, "main.view.json"), withNode("X", `{"id": "t", "type": "text", "props": {"text": "x"}, "bindings": {"text": {"source": "form.nmae", "mode": "oneWay"}}}`))
	waitFor(t, native, func() bool { return bannerText(native) != "" })
	if got := bannerText(native); !strings.Contains(got, `unknown property "form.nmae"; did you mean form.name?`) {
		t.Fatalf("banner says %q", got)
	}
}

func TestReloadStillReportsABrokenManifest(t *testing.T) {
	dir, bindings, _ := liveProject(t)
	view, err := LoadView(fstest.MapFS{}, "main.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	write(t, filepath.Join(dir, ManifestFile), "{")
	waitFor(t, native, func() bool { return bannerText(native) != "" })
	if got := bannerText(native); !strings.Contains(got, ManifestFile+" is invalid") {
		t.Fatalf("banner says %q", got)
	}
}

func TestManifestAheadAtStartupIsStillAMismatch(t *testing.T) {
	dir, bindings, _ := liveProject(t)
	writeManifest(t, dir, map[string]string{"form.name": "string", "form.added": "string"})
	_, err := LoadView(fstest.MapFS{}, "main.view.json", bindings)
	if err == nil || !strings.Contains(err.Error(), `property "form.added": is out of date with the application; run wails3 edit sync`) {
		t.Fatalf("err = %v", err)
	}
}

const scrollingView = `{
  "version": 1, "requires": ["wails.native-views/1"], "name": "Live",
  "windows": [{"id": "main", "name": "Live", "title": "Live", "width": 320, "height": 240,
    "root": {"id": "page", "type": "page", "props": {"scroll": SCROLL}, "children": [
      {"id": "title", "type": "heading", "props": {"text": "TITLE"}},
      {"id": "tall", "type": "column", "style": {"height": "HEIGHT"}}
    ]}}]}`

func scrolling(title, scroll, height string) string {
	return strings.NewReplacer("TITLE", title, "SCROLL", scroll, "HEIGHT", height).Replace(scrollingView)
}

func TestReloadKeepsThePagesScrollPosition(t *testing.T) {
	if !liveViewsAllowed {
		t.Skip("production builds do not follow files")
	}
	dir := t.TempDir()
	t.Setenv(LiveDirectoryEnv, dir)
	write(t, filepath.Join(dir, "main.view.json"), scrolling("First", "true", "2000px"))
	view, err := LoadView(fstest.MapFS{}, "main.view.json", NewBindings())
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	layout := func() {
		t.Helper()
		if err := native.Layout(320, 240); err != nil {
			t.Fatal(err)
		}
		if err := native.UI.Layout(fluidui.Rect{W: 320, H: 240}); err != nil {
			t.Fatal(err)
		}
	}
	layout()
	id := viewdoc.WidgetID("page") + "::viewport"
	if err := native.UI.ScrollTo(id, 0, 600); err != nil {
		t.Fatal(err)
	}
	offset := func() float64 {
		viewport, ok := native.UI.Lookup(id)
		if !ok {
			t.Fatal("the viewport is gone")
		}
		return viewport.ScrollY
	}
	if offset() != 600 {
		t.Fatalf("scrolled to %v", offset())
	}

	write(t, filepath.Join(dir, "main.view.json"), scrolling("Second", "true", "2000px"))
	waitFor(t, native, func() bool { return controlText(t, view, native, "title") == "Second" })
	layout()
	if offset() != 600 {
		t.Fatalf("a reload moved the page to %v", offset())
	}

	// Content that has shrunk takes the page as far down as it now goes.
	write(t, filepath.Join(dir, "main.view.json"), scrolling("Third", "true", "400px"))
	waitFor(t, native, func() bool { return controlText(t, view, native, "title") == "Third" })
	layout()
	if got := offset(); got <= 0 || got >= 600 {
		t.Fatalf("the page is at %v", got)
	}

	// A page that stopped scrolling has no viewport to restore.
	write(t, filepath.Join(dir, "main.view.json"), scrolling("Fourth", "false", "400px"))
	waitFor(t, native, func() bool { return controlText(t, view, native, "title") == "Fourth" })
	layout()
	if _, ok := native.UI.Lookup(id); ok {
		t.Fatal("the viewport should have gone")
	}
}

func TestReloadKeepsAScrollNodesPosition(t *testing.T) {
	if !liveViewsAllowed {
		t.Skip("production builds do not follow files")
	}
	const source = `{
	  "version": 1, "requires": ["wails.native-views/1"], "name": "Live",
	  "windows": [{"id": "main", "name": "Live", "title": "Live", "width": 320, "height": 240,
	    "root": {"id": "page", "type": "page", "children": [
	      {"id": "title", "type": "heading", "props": {"text": "TITLE"}},
	      {"id": "list", "type": "scroll", "style": {"height": "100px"}, "children": [
	        {"id": "tall", "type": "column", "style": {"height": "900px"}}]}
	    ]}}]}`
	dir := t.TempDir()
	t.Setenv(LiveDirectoryEnv, dir)
	write(t, filepath.Join(dir, "main.view.json"), strings.ReplaceAll(source, "TITLE", "First"))
	view, err := LoadView(fstest.MapFS{}, "main.view.json", NewBindings())
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	if err := native.Layout(320, 240); err != nil {
		t.Fatal(err)
	}
	if err := native.UI.Layout(fluidui.Rect{W: 320, H: 240}); err != nil {
		t.Fatal(err)
	}
	id := viewdoc.WidgetID("list")
	if err := native.UI.ScrollTo(id, 0, 150); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "main.view.json"), strings.ReplaceAll(source, "TITLE", "Second"))
	waitFor(t, native, func() bool { return controlText(t, view, native, "title") == "Second" })
	if err := native.UI.Layout(fluidui.Rect{W: 320, H: 240}); err != nil {
		t.Fatal(err)
	}
	area, ok := native.UI.Lookup(id)
	if !ok || area.ScrollY != 150 {
		t.Fatalf("list at %v, found %v", area, ok)
	}
}
