package application

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// webOnlyOptions are the fields of WebviewWindowOptions that mean nothing without a
// web page. Everything else has to be in FluidUIWindowOptions, so a new field fails
// TestFluidUIWindowOptionsMatchWebviewWindowOptions until someone decides which it is.
var webOnlyOptions = []string{
	"NativeContent", "URL", "HTML", "JS", "CSS", "AllowSimpleEventEmit", "Zoom", "ZoomControlEnabled",
	"Permissions", "OpenInspectorOnStartup", "DevToolsEnabled", "DefaultContextMenuDisabled",
}

// gpuOnlyOptions are the fields a web window has no use for. SizeToContent is here
// because a web page cannot be measured before it has loaded.
var gpuOnlyOptions = []string{"Content", "SizeToContent"}

func TestFluidUIWindowOptionsMatchWebviewWindowOptions(t *testing.T) {
	web := reflect.TypeFor[WebviewWindowOptions]()
	gpu := reflect.TypeFor[FluidUIWindowOptions]()
	for field := range web.Fields() {
		if !field.IsExported() {
			continue
		}
		same, found := gpu.FieldByName(field.Name)
		if slices.Contains(webOnlyOptions, field.Name) {
			if found {
				t.Errorf("%s is web-only and should not be in FluidUIWindowOptions", field.Name)
			}
			continue
		}
		if !found {
			t.Errorf("FluidUIWindowOptions has no %s: add it, or list it as web-only", field.Name)
		} else if same.Type != field.Type {
			t.Errorf("%s is %s here and %s on a web window", field.Name, same.Type, field.Type)
		}
	}
	for field := range gpu.Fields() {
		if _, found := web.FieldByName(field.Name); !found && !slices.Contains(gpuOnlyOptions, field.Name) {
			t.Errorf("FluidUIWindowOptions.%s has no web counterpart", field.Name)
		}
	}
}

// TestEveryGPUWindowOptionReachesTheWindow sets every field, so a field added to the
// struct and forgotten in the copy fails.
func TestEveryGPUWindowOptionReachesTheWindow(t *testing.T) {
	var options FluidUIWindowOptions
	value := reflect.ValueOf(&options).Elem()
	for i := range value.NumField() {
		field := value.Field(i)
		if field.Type().Name() == "Content" {
			continue
		}
		switch field.Kind() {
		case reflect.Ptr:
			field.Set(reflect.New(field.Type().Elem()))
		case reflect.Map:
			field.Set(reflect.MakeMap(field.Type()))
		case reflect.Struct:
			field.Set(reflect.ValueOf(nonZero(t, field.Type())))
		case reflect.String:
			field.SetString("set")
		case reflect.Bool:
			field.SetBool(true)
		default:
			field.SetInt(7)
		}
	}
	web := reflect.ValueOf(options.webviewOptions())
	for i := range value.NumField() {
		name := value.Type().Field(i).Name
		if slices.Contains(gpuOnlyOptions, name) {
			continue
		}
		if !reflect.DeepEqual(web.FieldByName(name).Interface(), value.Field(i).Interface()) {
			t.Errorf("%s did not reach the window", name)
		}
	}
}

// nonZero is a struct of the given type with one field set, which is enough to tell
// it from an empty one.
func nonZero(t *testing.T, kind reflect.Type) any {
	t.Helper()
	result := reflect.New(kind).Elem()
	for i := range result.NumField() {
		field := result.Field(i)
		if !field.CanSet() {
			continue
		}
		switch field.Kind() {
		case reflect.Bool:
			field.SetBool(true)
		case reflect.String:
			field.SetString("set")
		case reflect.Int, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint32:
			if field.CanInt() {
				field.SetInt(7)
			} else {
				field.SetUint(7)
			}
		default:
			continue
		}
		return result.Interface()
	}
	t.Fatalf("nothing to set in %s", kind)
	return nil
}

// fakeContent stands where a toolkit does.
type fakeContent struct {
	err    error
	none   bool
	events chan *CustomEvent
}

func (c fakeContent) NewWindow(app *App, options WebviewWindowOptions) (*WebviewWindow, error) {
	if c.err != nil || c.none {
		return nil, c.err
	}
	options.NativeContent = &NativeContentOptions{Event: func(event *CustomEvent) { c.events <- event }}
	return app.Window.NewWithOptions(options), nil
}

func newGPUTestApp(t *testing.T, options Options) *App {
	t.Helper()
	previous := globalApplication
	globalApplication = nil
	t.Cleanup(func() { globalApplication = previous })
	return New(options)
}

func TestAGPUWindowIsAWailsWindow(t *testing.T) {
	app := newGPUTestApp(t, Options{Name: "GPU"})
	var created []Window
	app.Window.OnCreate(func(window Window) { created = append(created, window) })
	window := app.Window.NewFluidUIWindow(FluidUIWindowOptions{Name: "main", Title: "Main", Content: fakeContent{}})
	var _ Window = window
	found, ok := app.Window.GetByName("main")
	if !ok || found != Window(window) {
		t.Fatal("GetByName gave another window:", found, ok)
	}
	if byID, ok := app.Window.GetByID(window.ID()); !ok || byID != Window(window) {
		t.Fatal("GetByID gave another window:", byID, ok)
	}
	if all := app.Window.GetAll(); len(all) != 1 || all[0] != Window(window) {
		t.Fatal("GetAll:", all)
	}
	if len(created) != 1 || created[0] != Window(window) {
		t.Fatal("OnCreate:", created)
	}
	// NewWindow fills these in for a web window, and so it does here.
	if window.Width() != 0 || window.options.Width != 800 || window.options.Height != 600 {
		t.Fatal("the default size is a web window's:", window.options.Width, window.options.Height)
	}
}

func TestWebAndGPUWindowsSitSideBySide(t *testing.T) {
	app := newGPUTestApp(t, Options{Name: "Mixed"})
	events := make(chan *CustomEvent, 1)
	web := app.Window.NewWithOptions(WebviewWindowOptions{Name: "web", HTML: "<p>web</p>"})
	gpu := app.Window.NewFluidUIWindow(FluidUIWindowOptions{Name: "gpu", Content: fakeContent{events: events}})
	if len(app.Window.GetAll()) != 2 {
		t.Fatal("both windows should be registered:", app.Window.GetAll())
	}
	if len(app.pendingRun) != 2 {
		t.Fatal("both windows should open with the application:", app.pendingRun)
	}
	if web.options.NativeContent != nil || gpu.options.NativeContent == nil {
		t.Fatal("each window should keep its own kind of content")
	}
	for _, window := range app.Window.GetAll() {
		window.DispatchWailsEvent(&CustomEvent{Name: "hello"})
	}
	if event := <-events; event.Name != "hello" {
		t.Fatal(event)
	}
	if len(events) != 0 {
		t.Fatal("the event reached the GPU window twice")
	}
}

// noWebview panics on any platform call at all.
type noWebview struct{ webviewWindowImpl }

func TestWebOnlyCallsOnAGPUWindowAreSafeAndSaySo(t *testing.T) {
	var warnings []string
	app := newGPUTestApp(t, Options{Name: "GPU", WarningHandler: func(warning string) { warnings = append(warnings, warning) }})
	window := app.Window.NewFluidUIWindow(FluidUIWindowOptions{Name: "main", Content: fakeContent{}})
	window.impl = noWebview{}
	calls := map[string]func(){
		"ExecJS":       func() { window.ExecJS("1") },
		"SetURL":       func() { window.SetURL("https://wails.io") },
		"SetHTML":      func() { window.SetHTML("<p>") },
		"Reload":       window.Reload,
		"ForceReload":  window.ForceReload,
		"OpenDevTools": window.OpenDevTools,
		"SetZoom":      func() { window.SetZoom(2) },
		"ZoomIn":       window.ZoomIn,
		"ZoomOut":      window.ZoomOut,
		"ZoomReset":    func() { window.ZoomReset() },
	}
	for name, call := range calls {
		warnings = nil
		call()
		if len(warnings) != 1 || !strings.Contains(warnings[0], name) {
			t.Errorf("%s said %q", name, warnings)
		}
	}
	if zoom := window.GetZoom(); zoom != 1 {
		t.Errorf("zoom %v", zoom)
	}
	if err := window.Print(); !errors.Is(err, ErrNoWebContent) {
		t.Errorf("Print: %v", err)
	}
}

func TestAWebWindowIsNotTouchedByTheGuards(t *testing.T) {
	var warnings []string
	app := newGPUTestApp(t, Options{Name: "Web", WarningHandler: func(warning string) { warnings = append(warnings, warning) }})
	window := app.Window.NewWithOptions(WebviewWindowOptions{Name: "web"})
	window.SetHTML("<p>")
	window.SetZoom(2)
	window.ExecJS("1")
	if len(warnings) != 0 || window.options.HTML != "<p>" || window.options.Zoom != 2 {
		t.Fatal(warnings, window.options.HTML, window.options.Zoom)
	}
	if err := app.gpuWindowFailure; err != nil {
		t.Fatal(err)
	}
}

func TestAGPUWindowThatCannotOpenStopsRun(t *testing.T) {
	refused := errors.New("no GPU here")
	for name, test := range map[string]struct {
		content Content
		says    string
	}{
		"no content": {nil, "needs Content"},
		"refused":    {fakeContent{err: refused}, "no GPU here"},
		"no window":  {fakeContent{none: true}, "opened no window"},
	} {
		t.Run(name, func(t *testing.T) {
			app := newGPUTestApp(t, Options{Name: "GPU"})
			window := app.Window.NewFluidUIWindow(FluidUIWindowOptions{Name: "main", Title: "Notes", Content: test.content})
			if window == nil {
				t.Fatal("a window that cannot open is still something to call")
			}
			window.Run()
			window.SetTitle("still safe")
			window.Close()
			if window.impl != nil {
				t.Fatal("it came up as an empty webview")
			}
			if _, ok := app.Window.GetByName("main"); ok {
				t.Fatal("a window that never opened is listed")
			}
			err := app.Run()
			if err == nil || !strings.Contains(err.Error(), test.says) || !strings.Contains(err.Error(), `"Notes"`) {
				t.Fatalf("Run: %v", err)
			}
			if test.content != nil && name == "refused" && !errors.Is(err, refused) {
				t.Fatalf("the reason should stay in the chain: %v", err)
			}
		})
	}
}

func TestAGPUWindowThatFailsOnceRunningHasSomewhereToGo(t *testing.T) {
	var heard []error
	app := newGPUTestApp(t, Options{Name: "GPU", ErrorHandler: func(err error) { heard = append(heard, err) }})
	app.starting = true
	app.Window.NewFluidUIWindow(FluidUIWindowOptions{Title: "Late", Content: fakeContent{err: errors.New("too late")}})
	if len(heard) != 1 || !strings.Contains(heard[0].Error(), "too late") {
		t.Fatal(heard)
	}
	if app.gpuWindowFailure != nil {
		t.Fatal("Run has been and gone, so nothing can collect this")
	}
}

// wrapping is content of 840 pixels of text on 20 pixel lines, the way text answers.
func wrapping(width, height int) (int, int) {
	if width == 0 {
		return 840, 20
	}
	return width, 20 * (840/width + min(1, 840%width))
}

// fitOptions is what a window holds once NewWindow has given it the default size.
func fitOptions(options FluidUIWindowOptions) WebviewWindowOptions {
	options.SizeToContent = true
	web := options.webviewOptions()
	web.Width, web.Height = 800, 600
	return web
}

func TestSizeToContentIsOffByDefault(t *testing.T) {
	width, height := FluidUIWindowOptions{}.webviewOptions().SizesToContent()
	if width || height {
		t.Fatal("a window that did not ask must not change")
	}
}

func TestAFixedWidthWrapsAndTheHeightFollows(t *testing.T) {
	options := FluidUIWindowOptions{Width: 420, SizeToContent: true}.webviewOptions()
	if width, height := options.SizesToContent(); width || !height {
		t.Fatal("a Width stays, and only the height is free", width, height)
	}
	options.Height = 600
	if width, height := options.FitContent(Rect{}, wrapping); width != 420 || height != 40 {
		t.Fatalf("%v by %v", width, height)
	}
}

func TestAFixedHeightLeavesTheWidthFree(t *testing.T) {
	options := FluidUIWindowOptions{Height: 300, SizeToContent: true}.webviewOptions()
	options.Width = 800
	if width, height := options.FitContent(Rect{}, wrapping); width != 840 || height != 300 {
		t.Fatalf("%v by %v", width, height)
	}
}

func TestBothSidesFixedLeavesNothingToCalculate(t *testing.T) {
	options := FluidUIWindowOptions{Width: 500, Height: 400, SizeToContent: true}.webviewOptions()
	if width, height := options.SizesToContent(); width || height {
		t.Fatal("nothing is free")
	}
	if width, height := options.FitContent(Rect{}, func(int, int) (int, int) { t.Fatal("measured for nothing"); return 0, 0 }); width != 500 || height != 400 {
		t.Fatalf("%v by %v", width, height)
	}
}

func TestLimitsClampTheResultAndTheHeightFollowsTheClampedWidth(t *testing.T) {
	options := fitOptions(FluidUIWindowOptions{MaxWidth: 300, MinHeight: 100, MaxHeight: 180})
	if width, height := options.FitContent(Rect{}, wrapping); width != 300 || height != 100 {
		t.Fatalf("840 wide clamps to 300, where it is 60 high, and 100 is the least: %v by %v", width, height)
	}
	options = fitOptions(FluidUIWindowOptions{MinWidth: 1000})
	if width, height := options.FitContent(Rect{}, wrapping); width != 1000 || height != 20 {
		t.Fatalf("%v by %v", width, height)
	}
	options = fitOptions(FluidUIWindowOptions{MaxWidth: 40, MaxHeight: 160})
	if width, height := options.FitContent(Rect{}, wrapping); width != 40 || height != 160 {
		t.Fatalf("%v by %v", width, height)
	}
}

func TestContentFitsTheWorkArea(t *testing.T) {
	options := fitOptions(FluidUIWindowOptions{MinWidth: 700})
	width, height := options.FitContent(Rect{Width: 420, Height: 30}, wrapping)
	if width != 420 || height != 30 {
		t.Fatalf("the screen comes before a minimum: %v by %v", width, height)
	}
}

func TestASideWithNoNaturalSizeKeepsTheDefault(t *testing.T) {
	options := fitOptions(FluidUIWindowOptions{})
	nothing := func(int, int) (int, int) { return 0, 0 }
	if width, height := options.FitContent(Rect{}, nothing); width != 800 || height != 600 {
		t.Fatalf("%v by %v", width, height)
	}
	onlyWidth := func(int, int) (int, int) { return 320, 0 }
	if width, height := options.FitContent(Rect{}, onlyWidth); width != 320 || height != 600 {
		t.Fatalf("%v by %v", width, height)
	}
}

// fakeSizer is a platform window that remembers what it was given.
type fakeSizer struct {
	webviewWindowImpl
	gotWidth, gotHeight, gotMin int
	centered                    bool
}

func (f *fakeSizer) contentChrome() (int, int)        { return 2, 30 }
func (f *fakeSizer) setContentSize(width, height int) { f.gotWidth, f.gotHeight = width, height }
func (f *fakeSizer) setMinSize(width, _ int)          { f.gotMin = width }
func (f *fakeSizer) center()                          { f.centered = true }
func (f *fakeSizer) getScreen() (*Screen, error) {
	return &Screen{WorkArea: Rect{Width: 1000, Height: 500}}, nil
}

func TestAWindowGetsItsSizeBeforeItIsShown(t *testing.T) {
	var sized [2]int
	options := fitOptions(FluidUIWindowOptions{MinWidth: 2000})
	options.NativeContent = &NativeContentOptions{ContentSize: func(width, height int) (int, int) { return 1500, 900 }, Sized: func(w, h int) { sized = [2]int{w, h} }}
	window := &WebviewWindow{options: options}
	platform := &fakeSizer{}
	window.impl = platform
	window.sizeToContent()
	if platform.gotWidth != 998 || platform.gotHeight != 470 {
		t.Fatalf("the frame goes round the content, and all of it fits: %v by %v", platform.gotWidth, platform.gotHeight)
	}
	if window.options.Width != 998 || window.options.Height != 470 || sized != [2]int{998, 470} {
		t.Fatal(window.options.Width, window.options.Height, sized)
	}
	if platform.gotMin != 998 || !platform.centered {
		t.Fatal("a minimum past the screen must follow, and the window is placed at its new size", platform.gotMin, platform.centered)
	}
}

func TestAWindowThatDidNotAskIsLeftAlone(t *testing.T) {
	window := &WebviewWindow{options: WebviewWindowOptions{NativeContent: &NativeContentOptions{ContentSize: func(int, int) (int, int) { t.Fatal("measured"); return 0, 0 }}}}
	window.impl = &fakeSizer{}
	window.sizeToContent()
	kept := fitOptions(FluidUIWindowOptions{})
	kept.NativeContent = &NativeContentOptions{} // an earlier run's size outranks it
	window = &WebviewWindow{options: kept}
	platform := &fakeSizer{}
	window.impl = platform
	window.sizeToContent()
	if platform.gotWidth != 0 {
		t.Fatal(platform.gotWidth)
	}
}

// Every option of every platform has to be decided on, so that one cannot arrive on
// GPU windows as a copy that quietly does nothing.
func TestEveryPlatformOptionIsDecidedOn(t *testing.T) {
	seen := map[string]bool{}
	var walk func(prefix string, kind reflect.Type)
	walk = func(prefix string, kind reflect.Type) {
		for field := range kind.Fields() {
			path := prefix + "." + field.Name
			if field.Type == reflect.TypeFor[MacTitleBar]() {
				walk(path, field.Type)
				continue
			}
			seen[path] = true
			if _, decided := gpuPlatformOptions[path]; !decided {
				t.Errorf("%s: say in gpuPlatformOptions what it does on a GPU window", path)
			}
		}
	}
	walk("Mac", reflect.TypeFor[MacWindow]())
	walk("Windows", reflect.TypeFor[WindowsWindow]())
	walk("Linux", reflect.TypeFor[LinuxWindow]())
	for path := range gpuPlatformOptions {
		if !seen[path] {
			t.Errorf("%s is no longer an option", path)
		}
	}
}

func TestAnOptionThatDoesNothingSaysSo(t *testing.T) {
	var warnings []string
	app := newGPUTestApp(t, Options{Name: "GPU", WarningHandler: func(warning string) { warnings = append(warnings, warning) }})
	app.Window.NewFluidUIWindow(FluidUIWindowOptions{Title: "Quiet", Content: fakeContent{}, Mac: MacWindow{DisableShadow: true}})
	if len(warnings) != 0 {
		t.Fatal(warnings)
	}
	app.Window.NewFluidUIWindow(FluidUIWindowOptions{Title: "Noisy", Content: fakeContent{}, Windows: WindowsWindow{GeneralAutofillEnabled: true}})
	if len(warnings) != 1 || !strings.Contains(warnings[0], "GeneralAutofillEnabled") || !strings.Contains(warnings[0], "WebView2") {
		t.Fatal(warnings)
	}
}
