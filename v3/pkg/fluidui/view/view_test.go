package view

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/internal/fluidui/uitest"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const validView = `{
  "version": 1,
  "requires": ["wails.native-views/1"],
  "name": "Preferences",
  "futureField": {"kept": true},
  "theme": {"family": "borealis", "mode": "light"},
  "windows": [{
    "id": "main", "name": "Main", "title": "Preferences", "width": 480, "height": 400,
    "root": {
      "id": "content", "type": "page",
      "children": [
        {"id": "status", "type": "text", "props": {"text": "x"},
         "bindings": {"text": {"source": "profile.status", "mode": "oneWay"}}},
        {"id": "name", "type": "input", "props": {"placeholder": "Name"},
         "bindings": {"value": {"source": "profile.name", "mode": "twoWay"}}},
        {"id": "news", "type": "checkbox", "props": {"label": "News"},
         "bindings": {"checked": {"source": "profile.news", "mode": "twoWay"}}},
        {"id": "alerts", "type": "switch", "props": {"label": "Alerts"},
         "bindings": {"checked": {"source": "profile.alerts", "mode": "twoWay"}}},
        {"id": "save", "type": "button", "props": {"label": "Save", "fullWidth": true},
         "bindings": {"enabled": {"source": "profile.dirty", "mode": "oneWay"}},
         "events": {"click": "profile.save"}}
      ]
    }
  }]
}`

type fixture struct {
	name, status *fluidui.Property[string]
	news, dirty  *fluidui.Property[bool]
	alerts       *fluidui.Property[bool]
	saved        chan struct{}
	bindings     *Bindings
}

func newFixture() *fixture {
	f := &fixture{
		name: fluidui.NewProperty("Ada"), status: fluidui.NewProperty("Ready"),
		news: fluidui.NewProperty(true), dirty: fluidui.NewProperty(true), alerts: fluidui.NewProperty(false),
		saved: make(chan struct{}, 4), bindings: NewBindings(),
	}
	Bind(f.bindings, "profile.name", f.name)
	Bind(f.bindings, "profile.status", f.status)
	Bind(f.bindings, "profile.news", f.news)
	Bind(f.bindings, "profile.alerts", f.alerts)
	BindReadOnly(f.bindings, "profile.dirty", f.dirty)
	f.bindings.Action("profile.save", func() error { f.saved <- struct{}{}; return nil })
	return f
}

func load(t *testing.T, source string, bindings *Bindings) (*View, error) {
	t.Helper()
	return LoadView(fstest.MapFS{"a.view.json": {Data: []byte(source)}}, "a.view.json", bindings)
}

func mounted(t *testing.T, f *fixture) (*View, *window.View) {
	t.Helper()
	view, err := load(t, validView, f.bindings)
	if err != nil {
		t.Fatal(err)
	}
	native, err := view.mount()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(view.dispose)
	return view, native
}

func TestBindingsApplyInitialValues(t *testing.T) {
	view, _ := mounted(t, newFixture())
	if got := view.control("name").Text; got != "Ada" {
		t.Fatalf("input = %q", got)
	}
	if !view.control("news").Checked {
		t.Fatal("checkbox was not checked")
	}
	if got := view.control("status").Text; got != "Ready" {
		t.Fatalf("text = %q", got)
	}
}

func TestModelChangesReachControlsWithoutRebuilding(t *testing.T) {
	f := newFixture()
	view, native := mounted(t, f)
	control := view.control("name")
	f.name.Set("Grace")
	if control.Text != "Ada" {
		t.Fatal("model change touched the widget off the render thread")
	}
	if !native.Update() {
		t.Fatal("update reported no work")
	}
	if control.Text != "Grace" || view.control("name") != control {
		t.Fatalf("input = %q, rebuilt = %v", control.Text, view.control("name") != control)
	}
}

func TestEditsWriteThroughWithoutEcho(t *testing.T) {
	f := newFixture()
	view, native := mounted(t, f)
	control := view.control("name")
	writes := 0
	f.name.Watch(func(string) { writes++ })
	control.Text = "Lin"
	native.UI.Dispatch(fluidui.Event{Type: fluidui.Change, ID: control.ID, Value: "Lin"})
	native.Update()
	native.UI.Dispatch(fluidui.Event{Type: fluidui.Change, ID: control.ID, Value: "Lin"})
	if f.name.Get() != "Lin" || writes != 1 {
		t.Fatalf("name = %q after %d writes", f.name.Get(), writes)
	}
	check := view.control("news")
	native.UI.Dispatch(fluidui.Event{Type: fluidui.Change, ID: check.ID, Value: false})
	if f.news.Get() {
		t.Fatal("checkbox edit did not reach the model")
	}
}

func TestFocusedFieldKeepsEditingOwnership(t *testing.T) {
	f := newFixture()
	view, native := mounted(t, f)
	control := view.control("name")
	if err := native.UI.Focus(control.ID); err != nil {
		t.Fatal(err)
	}
	control.Text = "typing"
	f.name.Set("from model")
	native.Update()
	if control.Text != "typing" {
		t.Fatalf("model overwrote a focused field: %q", control.Text)
	}
	if err := native.UI.Focus(view.control("save").ID); err != nil {
		t.Fatal(err)
	}
	native.UI.Dispatch(fluidui.Event{Type: fluidui.Blur, ID: control.ID})
	if control.Text != "from model" {
		t.Fatalf("blur did not deliver the latest value: %q", control.Text)
	}
}

func TestDisposeStopsSubscriptions(t *testing.T) {
	f := newFixture()
	view, native := mounted(t, f)
	control := view.control("name")
	f.name.Set("before close")
	native.Update()
	if control.Text != "before close" {
		t.Fatal("binding did not subscribe")
	}
	view.dispose()
	f.name.Set("after close")
	native.Update()
	if control.Text == "after close" {
		t.Fatal("disposed view still updated")
	}
}

func TestClickRunsActionOffTheEventLoop(t *testing.T) {
	f := newFixture()
	view, native := mounted(t, f)
	native.UI.Dispatch(fluidui.Event{Type: fluidui.Click, ID: view.control("save").ID})
	<-f.saved
}

func TestActionFailuresReachOnError(t *testing.T) {
	f := newFixture()
	failure := errors.New("disk full")
	f.bindings.Action("profile.save", func() error { return failure })
	view, native := mounted(t, f)
	reported := make(chan error, 1)
	view.onError = func(err error) { reported <- err }
	native.UI.Dispatch(fluidui.Event{Type: fluidui.Click, ID: view.control("save").ID})
	if err := <-reported; !errors.Is(err, failure) {
		t.Fatalf("reported %v", err)
	}
}

func TestReadOnlyPropertyBindsOneWay(t *testing.T) {
	f := newFixture()
	view, native := mounted(t, f)
	f.dirty.Set(false)
	native.Update()
	if !view.control("save").Disabled {
		t.Fatal("enabled binding did not disable the button")
	}
}

func TestThemeChangeKeepsValues(t *testing.T) {
	f := newFixture()
	view, native := mounted(t, f)
	control := view.control("name")
	control.Text = "unsaved"
	view.SetAppearance(AppearanceDark)
	native.Update()
	if !native.Theme.Dark {
		t.Fatal("theme did not change")
	}
	// The window reports every theme it shows, including each step of a morph.
	halfway := fluidui.MixTheme(borealis.Light(), borealis.Dark(), .5)
	native.OnThemeFrame(halfway)
	root, _ := native.UI.Lookup(view.rootID)
	if root.Surface.Fill.Color != halfway.Background {
		t.Fatal("root did not follow the theme being shown")
	}
	native.OnThemeFrame(native.Theme)
	if root.Surface.Fill.Color != borealis.Dark().Background {
		t.Fatal("root kept its light background")
	}
	if view.control("name") != control || control.Text != "unsaved" {
		t.Fatalf("theme change lost control state: %q", control.Text)
	}
}

func TestDiagnosticsNameNodeAndProperty(t *testing.T) {
	for name, test := range map[string]struct{ from, to, node, property, want string }{
		"unknown property": {`"profile.name"`, `"profile.missing"`, "name", "value", "unknown property"},
		"unknown action":   {`"profile.save"`, `"profile.gone"`, "save", "click", "unknown action"},
		"wrong type":       {`"source": "profile.news"`, `"source": "profile.name"`, "news", "checked", "needs a bool"},
		"read-only":        {`"source": "profile.dirty", "mode": "oneWay"`, `"source": "profile.dirty", "mode": "twoWay"`, "save", "enabled", "only bind one-way"},
		"bad mode": {`"mode": "oneWay"}}},
        {"id": "name"`, `"mode": "sometimes"}}},
        {"id": "name"`, "status", "text", "mode must be"},
		"bad target":  {`"bindings": {"checked"`, `"bindings": {"value"`, "news", "value", "cannot bind"},
		"unsupported": {`"type": "checkbox"`, `"type": "dropzone"`, "news", "", "not supported at runtime"},
	} {
		t.Run(name, func(t *testing.T) {
			source := strings.Replace(validView, test.from, test.to, 1)
			if source == validView {
				t.Fatal("test did not change the document")
			}
			_, err := load(t, source, newFixture().bindings)
			var failure *ViewError
			if !errors.As(err, &failure) {
				t.Fatalf("err = %v", err)
			}
			for _, diagnostic := range failure.Diagnostics {
				if diagnostic.Node == test.node && diagnostic.Property == test.property && strings.Contains(diagnostic.Message, test.want) {
					return
				}
			}
			t.Fatalf("no matching diagnostic in %v", failure.Diagnostics)
		})
	}
}

func TestDocumentLevelRejections(t *testing.T) {
	for name, test := range map[string]struct{ from, to, property string }{
		"future feature": {"wails.native-views/1", "wails.native-views/2", "requires"},
		"bad family":     {`"family": "borealis"`, `"family": "aqua"`, "theme.family"},
		"bad mode":       {`"mode": "light"`, `"mode": "dusk"`, "theme.mode"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := load(t, strings.Replace(validView, test.from, test.to, 1), newFixture().bindings)
			var failure *ViewError
			if !errors.As(err, &failure) || failure.Diagnostics[0].Property != test.property {
				t.Fatalf("err = %v", err)
			}
		})
	}
	if _, err := load(t, "{", nil); err == nil {
		t.Fatal("invalid JSON was accepted")
	}
	if _, err := load(t, strings.Replace(validView, `"id": "news"`, `"id": "name"`, 1), newFixture().bindings); err == nil {
		t.Fatal("duplicate IDs were accepted")
	}
}

func TestManifestDetectsStaleRegistrations(t *testing.T) {
	f := newFixture()
	files := fstest.MapFS{
		"a.view.json": {Data: []byte(validView)},
		ManifestFile:  {Data: []byte(`{"version":1,"properties":[{"name":"profile.added","type":"string"}],"actions":["profile.save"]}`)},
	}
	_, err := LoadView(files, "a.view.json", f.bindings)
	var failure *ViewError
	if !errors.As(err, &failure) || failure.Diagnostics[0].Property != "profile.added" {
		t.Fatalf("err = %v", err)
	}
}

func TestUnknownFieldsSurviveTheDocumentModel(t *testing.T) {
	var project viewdoc.Project
	if err := json.Unmarshal([]byte(validView), &project); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(project)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"futureField", "requires", `"bindings"`, `"events"`, `"theme"`} {
		if !strings.Contains(string(data), field) {
			t.Fatalf("%s was lost", field)
		}
	}
}

func TestViewMountsOnce(t *testing.T) {
	view, _ := mounted(t, newFixture())
	if _, err := view.mount(); err == nil {
		t.Fatal("a view mounted twice")
	}
}

// These events come through the real input path, so they prove the event shapes
// the bindings rely on rather than assuming them.
func TestRealInputDrivesBindingsAndActions(t *testing.T) {
	f := newFixture()
	view, native := mounted(t, f)
	bounds := fluidui.Rect{W: 480, H: 400}
	if err := native.Layout(480, 400); err != nil {
		t.Fatal(err)
	}
	app := uitest.App{Driver: uitest.Headless{UI: native.UI, Settle: func() error {
		native.Update()
		return native.UI.Layout(bounds)
	}}}
	ctx := context.Background()
	if err := app.Type(ctx, view.control("name").ID, "Z"); err != nil {
		t.Fatal(err)
	}
	if got := f.name.Get(); !strings.Contains(got, "Z") {
		t.Fatalf("typing did not reach the model: %q", got)
	}
	if err := app.Press(ctx, view.control("news").ID); err != nil {
		t.Fatal(err)
	}
	if f.news.Get() {
		t.Fatal("clicking the checkbox did not reach the model")
	}
	if err := app.Press(ctx, view.control("save").ID); err != nil {
		t.Fatal(err)
	}
	<-f.saved
}

func TestBoundTextPaintsLiveContent(t *testing.T) {
	f := newFixture()
	view, native := mounted(t, f)
	if view.control("status").Text != "Ready" {
		t.Fatalf("initial text = %q", view.control("status").Text)
	}
	f.status.Set("Saved")
	native.Update()
	if view.control("status").Text != "Saved" {
		t.Fatalf("updated text = %q", view.control("status").Text)
	}
}

func templateBindings() *Bindings {
	b := NewBindings()
	Bind(b, "preferences.name", fluidui.NewProperty(""))
	Bind(b, "preferences.status", fluidui.NewProperty(""))
	Bind(b, "preferences.updates", fluidui.NewProperty(false))
	Bind(b, "preferences.appearance", fluidui.NewProperty("system"))
	b.Action("preferences.open", func() error { return nil })
	b.Action("preferences.save", func() error { return nil })
	return b
}

// An edit in Constructor must leave a file the runtime still accepts, with its
// bindings, events, theme and requirements intact.
func TestConstructorEditsKeepTheViewRunnable(t *testing.T) {
	const source = "../../../internal/templates/fluid-views/views/preferences.view.json"
	doc, err := constructor.Load(source)
	if err != nil {
		t.Fatal(err)
	}
	added, err := doc.Add("content", -1, "button")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "preferences.view.json")
	if err := doc.Save(path); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadView(os.DirFS(dir), "preferences.view.json", templateBindings()); err != nil {
		t.Fatalf("edited view no longer loads: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{added, "wails.native-views/1", `"source": "preferences.name"`, `"click": "preferences.save"`, `"family": "borealis"`} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("%s was lost by the edit", want)
		}
	}
}

func TestClickingALabelActivatesItsControl(t *testing.T) {
	f := newFixture()
	_, native := mounted(t, f)
	label := func(node string) string {
		id := viewdoc.WidgetID(node) + "::label"
		widget, ok := native.UI.Lookup(id)
		if !ok {
			t.Fatalf("%s has no label", node)
		}
		// Headless layout cannot measure text, so give the label a size to click.
		widget.Flex.Width = fluidui.Px(120)
		return id
	}
	ids := map[string]string{"news": label("news"), "alerts": label("alerts")}
	bounds := fluidui.Rect{W: 480, H: 400}
	if err := native.Layout(480, 400); err != nil {
		t.Fatal(err)
	}
	app := uitest.App{Driver: uitest.Headless{UI: native.UI, Settle: func() error {
		native.Update()
		return native.UI.Layout(bounds)
	}}}
	ctx := context.Background()
	if err := app.Press(ctx, ids["news"]); err != nil {
		t.Fatal(err)
	}
	if f.news.Get() {
		t.Fatal("clicking the checkbox label did not toggle it")
	}
	if err := app.Press(ctx, ids["alerts"]); err != nil {
		t.Fatal(err)
	}
	if !f.alerts.Get() {
		t.Fatal("clicking the switch label did not toggle it")
	}
	if err := app.Press(ctx, ids["news"]); err != nil {
		t.Fatal(err)
	}
	if !f.news.Get() {
		t.Fatal("a second label click did not toggle back")
	}
}

func TestDisabledControlIgnoresItsLabel(t *testing.T) {
	f := newFixture()
	view, native := mounted(t, f)
	view.control("news").Disabled = true
	id := viewdoc.WidgetID("news") + "::label"
	widget, ok := native.UI.Lookup(id)
	if !ok {
		t.Fatal("checkbox has no label")
	}
	widget.Flex.Width = fluidui.Px(120)
	bounds := fluidui.Rect{W: 480, H: 400}
	if err := native.UI.Layout(bounds); err != nil {
		t.Fatal(err)
	}
	app := uitest.App{Driver: uitest.Headless{UI: native.UI, Settle: func() error { return native.UI.Layout(bounds) }}}
	if err := app.Press(context.Background(), id); err == nil {
		t.Fatal("the label of a disabled control accepted a press")
	}
	if !f.news.Get() {
		t.Fatal("a disabled checkbox toggled through its label")
	}
	view.control("news").Disabled = false
	if err := app.Press(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if f.news.Get() {
		t.Fatal("the label did nothing, so this test proves nothing about the disabled case")
	}
}

func TestHoveringALabelShowsItCanBeClicked(t *testing.T) {
	f := newFixture()
	_, native := mounted(t, f)
	id := viewdoc.WidgetID("news") + "::label"
	widget, ok := native.UI.Lookup(id)
	if !ok {
		t.Fatal("checkbox has no label")
	}
	widget.Flex.Width = fluidui.Px(120)
	if err := native.UI.Layout(fluidui.Rect{W: 480, H: 400}); err != nil {
		t.Fatal(err)
	}
	for _, info := range native.UI.Inspect() {
		if info.ID == id {
			native.UI.PointerMove(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
		}
	}
	if got := native.UI.Cursor(); got != fluidui.CursorPointer {
		t.Fatalf("cursor over a label = %v", got)
	}
}

// Painted values prove the transition reaches the control, not just the model.
func TestCheckboxPaintsThroughItsTransition(t *testing.T) {
	f := newFixture()
	view, native := mounted(t, f)
	native.UI.UseSkinMotion() // the window host does this when it opens
	bounds := fluidui.Rect{W: 480, H: 400}
	if err := native.Layout(480, 400); err != nil {
		t.Fatal(err)
	}
	if err := native.UI.Layout(bounds); err != nil {
		t.Fatal(err)
	}
	renderer, err := testrender.New(480, 400, 1, native.Theme)
	if err != nil {
		t.Fatal(err)
	}
	defer renderer.Close()
	control := view.control("news")
	var painted []float64
	control.PaintControl = func(_ *fluidui.Renderer, _ *fluidui.Widget, state fluidui.ControlState) bool {
		if state.Progress != nil {
			painted = append(painted, state.Progress.Checked)
		}
		return true
	}
	native.UI.Draw(renderer)
	native.UI.StepEffects()
	start := native.UI.AnimationTime
	app := uitest.App{Driver: uitest.Headless{UI: native.UI, Settle: func() error {
		native.Update()
		return native.UI.Layout(bounds)
	}}}
	if err := app.Press(context.Background(), control.ID); err != nil {
		t.Fatal(err)
	}
	var between bool
	for step := 1; step <= 40; step++ {
		native.UI.AnimationTime = start + float64(step)/100
		native.UI.StepEffects()
		native.UI.Draw(renderer)
		for _, value := range painted {
			between = between || value > 0.01 && value < 0.99
		}
	}
	if !between {
		t.Fatalf("checkbox jumped between states: painted %v", painted)
	}
	if native.UI.HasPendingTimers() {
		t.Fatal("transition never settled, so the host would keep drawing")
	}
}

// A family is a skin: same widgets and behaviour, different paint and metrics.
func australisSkin(t *testing.T) fluidui.Skin {
	t.Helper()
	family, ok := skins.Lookup(skins.Australis)
	if !ok {
		t.Fatal("australis is not a family")
	}
	return family.Skin
}

func TestFamilyChoosesSkinMetricsAndMotion(t *testing.T) {
	for _, test := range []struct {
		family  string
		skin    fluidui.Skin
		height  float64 // buttons and inputs
		switchW float64
		spring  bool
	}{
		{"borealis", borealis.Skin(), 32, 34, false},
		{"australis", australisSkin(t), 36, 32, true},
	} {
		t.Run(test.family, func(t *testing.T) {
			f := newFixture()
			view, err := load(t, strings.Replace(validView, `"family": "borealis"`, `"family": "`+test.family+`"`, 1), f.bindings)
			if err != nil {
				t.Fatal(err)
			}
			native, err := view.mount()
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(view.dispose)
			if native.UI.Skin() != test.skin {
				t.Fatalf("skin = %T", native.UI.Skin())
			}
			native.UI.UseSkinMotion()
			if got := native.UI.Motion.Selection.Spring != nil; got != test.spring {
				t.Fatalf("selection spring = %v", got)
			}
			renderer, err := testrender.New(480, 400, 1, native.Theme)
			if err != nil {
				t.Fatal(err)
			}
			defer renderer.Close()
			native.UI.MeasureWidget = renderer.MeasureWidget
			if err := native.Layout(480, 400); err != nil {
				t.Fatal(err)
			}
			if err := native.UI.Layout(fluidui.Rect{W: 480, H: 400}); err != nil {
				t.Fatal(err)
			}
			for _, node := range []string{"save", "name"} {
				if got := view.control(node).Bounds.H; got != test.height {
					t.Errorf("%s height = %v, want %v", node, got, test.height)
				}
			}
			if got := view.control("alerts").Bounds.W; got != test.switchW {
				t.Errorf("switch width = %v, want %v", got, test.switchW)
			}
		})
	}
}

func TestAComponentPropertyBindsToAControlsEnabledState(t *testing.T) {
	files := fstest.MapFS{
		"a.view.json": {Data: []byte(`{"version": 1, "name": "T", "windows": [{"id": "main", "name": "M", "title": "T", "width": 300, "height": 200,
		  "root": {"id": "page", "type": "page", "children": [
		    {"id": "plain", "type": "save-button"},
		    {"id": "bound", "type": "save-button", "bindings": {"enabled": {"source": "form.ready", "mode": "oneWay"}}}]}}]}`)},
		"components/save-button.component.json": {Data: []byte(`{"version": 1, "props": [{"name": "enabled"}],
		  "root": {"id": "go", "type": "button", "props": {"label": "Save", "enabled": "{enabled}"}}}`)},
	}
	ready := fluidui.NewProperty(false)
	bindings := NewBindings()
	Bind(bindings, "form.ready", ready)
	view, err := LoadView(files, "a.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	native.Update()
	if !view.control("bound").Disabled {
		t.Fatal("the binding did not reach the button")
	}
	ready.Set(true)
	native.Update()
	if view.control("bound").Disabled || view.control("plain").Disabled {
		t.Fatal("the button stayed disabled")
	}
}
