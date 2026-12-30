package commands

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/wake/manifest"
	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
)

// thisWails is the packages of Wails that a program can use, and what they import.
var thisWails = sync.OnceValues(func() (*webWindowSearch, error) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		return nil, err
	}
	packages, err := listPackages(context.Background(), root, pipeline.CompileSpec{Package: "pkg/application", TargetOS: "linux", TargetArch: "amd64", CGOEnabled: "0"}, nil)
	if err != nil {
		return nil, err
	}
	search := newWebWindowSearch(root)
	search.parse(packages)
	for _, listed := range packages {
		_ = search.check(listed)
	}
	if len(search.wails) != len(windowNames[applicationPackage])+len(windowNames[updaterPackage]) || search.config == nil {
		return nil, fmt.Errorf("of %v, Wails has %v", windowNames, search.wails)
	}
	return search, nil
})

// searchProgram checks a program that is written for this Wails. It is the package app, in web.go
// and beside.go, and the package elsewhere, which uses app. Each file declares what its source
// says, from line 2 on, and gets the imports it needs.
func searchProgram(t *testing.T, web, beside, elsewhere string) *webWindowSearch {
	t.Helper()
	wails, err := thisWails()
	if err != nil {
		t.Fatal(err)
	}
	search := *wails
	search.root, search.packages = t.TempDir(), maps.Clone(wails.packages)
	parse := func(name, source string) *ast.File {
		header := "package " + strings.TrimSuffix(path.Base(path.Dir("app/"+name)), "/")
		for _, from := range []string{"context", "time", applicationPackage, updaterPackage, "example.com/app"} {
			if used := path.Base(from) + "."; strings.Contains(source, used) && (used != "app." || strings.Contains(name, "/")) {
				header += "; import " + strconv.Quote(from)
			}
		}
		file, err := parser.ParseFile(search.files, filepath.Join(search.root, filepath.FromSlash(name)), header+"\n"+source, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		return file
	}
	const given = `
var (
	app             *application.App
	ctx             context.Context
	day             time.Duration
	css, html       string
	own             updater.WindowHandle
	small           updater.WindowOptions
	often           bool
)

type Look struct{ CSS, HTML string }`
	for _, listed := range []*listedPackage{
		{ImportPath: "example.com/app", read: true, files: []*ast.File{parse("given.go", given), parse("web.go", web), parse("beside.go", beside)}},
		{ImportPath: "example.com/app/elsewhere", read: true, files: []*ast.File{parse("elsewhere/elsewhere.go", elsewhere)}},
	} {
		if err := search.check(listed); err != nil {
			t.Fatal(err)
		}
	}
	return &search
}

// Each program opens the web windows it is said to, on these lines, and nothing that only
// looks like one counts.
func TestWebWindowsOfAProgram(t *testing.T) {
	const (
		window  = " opens a web window"
		updater = " uses the updater's own window, a web page"
	)
	for _, test := range []struct {
		name, source string
		want         []string
	}{
		{"options", `func f() { app.Window.NewWithOptions(application.WebviewWindowOptions{URL: "/"}) }`, []string{"web.go:2" + window}},
		{"options in a variable", "func f() {\n\toptions := application.WebviewWindowOptions{}\n\tapp.Window.NewWithOptions(options)\n}", []string{"web.go:4" + window}},
		{"no options", `func f() { app.Window.New() }`, []string{"web.go:2" + window}},
		{"the running application", `func f() { application.Get().Window.New() }`, []string{"web.go:2" + window}},
		{"over several lines", "func f() { app.\n\tWindow.\n\tNew().\n\tShow() }", []string{"web.go:4" + window}},
		{"for a tray", `func f(tray *application.SystemTray) { tray.AttachWindow(app.Window.NewWithOptions(application.WebviewWindowOptions{Hidden: true})) }`, []string{"web.go:2" + window}},
		{"a manager by another name", `func f(windows *application.WindowManager) { windows.New() }`, []string{"web.go:2" + window}},
		{"a manager inside something else", "type studio struct{ *application.WindowManager }\n\nfunc f(s studio) { s.New() }", []string{"web.go:4" + window}},
		{"a manager behind an interface", "type windows interface{ New() *application.WebviewWindow }\n\nfunc f(w windows) { w.New() }", []string{"web.go:4" + window}},
		{"a manager of some type", "func f[W interface{ New() *application.WebviewWindow }](w W) { w.New() }", []string{"web.go:2" + window}},
		{"later", "func f() { defer show(app.Window.New) }\n\nfunc show(open func() *application.WebviewWindow) { open() }", []string{"web.go:2" + window}},
		{"the package's function", `func f(options application.WebviewWindowOptions) { application.NewWindow(options) }`, []string{"web.go:2" + window}},
		{"the package by another name", `import wails "github.com/wailsapp/wails/v3/pkg/application"` + "\n" + `func f() { wails.NewWindow(wails.WebviewWindowOptions{}) }`, []string{"web.go:3" + window}},
		{"the package without a name", `import . "github.com/wailsapp/wails/v3/pkg/application"` + "\n" + `func f() { NewWindow(WebviewWindowOptions{}) }`, []string{"web.go:3" + window}},
		{"two", `func f() { app.Window.New(); app.Window.New() }`, []string{"web.go:2" + window, "web.go:2" + window}},

		{"a native window", `func f() { app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{}) }`, nil},
		{"a window with native content", `func f() { app.Window.NewWithOptions(application.WebviewWindowOptions{NativeContent: &application.NativeContentOptions{}}) }`, nil},
		{"a window with native content that has a web window", "func f() {\n\tapp.Window.NewWithOptions(application.WebviewWindowOptions{\n\t\tNativeContent: &application.NativeContentOptions{},\n\t\tName: app.Window.New().Name(),\n\t})\n}", []string{"web.go:5" + window}},
		{"a window with native content, or none", `func f(content *application.NativeContentOptions) { app.Window.NewWithOptions(application.WebviewWindowOptions{NativeContent: content}) }`, []string{"web.go:2" + window}},
		{"a window with no native content", `func f() { app.Window.NewWithOptions(application.WebviewWindowOptions{NativeContent: nil}) }`, []string{"web.go:2" + window}},
		{"options in a variable, whatever they are", `func f() {
	options := application.WebviewWindowOptions{NativeContent: &application.NativeContentOptions{}}
	if often {
		options = application.WebviewWindowOptions{URL: "/"}
	}
	app.Window.NewWithOptions(options)
}`, []string{"web.go:7" + window}},
		{"other things that are new", `func f() { app.Menu.New(); app.SystemTray.New() }`, nil},
		{"other things that are new, behind an interface", "type menus interface{ New() *application.Menu }\n\nfunc f(m menus) { m.New() }", nil},
		{"a window that only macOS has", `func f() { app.Window.NewNotchWindow(application.NotchWindowOptions{WindowOptions: application.WebviewWindowOptions{}}) }`, nil},
		{"the application's own function", "type studio struct{ Window studios }\n\ntype studios struct{}\n\nfunc (studios) New() {}\n\nfunc NewWindow() { studio{}.Window.New() }\n\nfunc f() { NewWindow() }", nil},
		{"words", `// app.Window.New()` + "\n" + `const s = "app.Window.New()"`, nil},

		{"updater", `func f() { app.Updater.Init(updater.Config{CurrentVersion: "1"}); app.Updater.CheckAndInstall(ctx) }`, []string{"web.go:2" + updater}},
		{"updater, by the clock", `func f() { app.Updater.Init(updater.Config{CheckInterval: day}) }`, []string{"web.go:2" + updater}},
		{"updater, in a list", `var all = []*updater.Config{{CheckInterval: day}}`, []string{"web.go:2" + updater}},
		{"updater, of the application's own type", "type (\n\tupdates updater.Config\n\tsame    = updates\n)\n\nfunc f() { app.Updater.Init(updater.Config(same{CheckInterval: day})) }", []string{"web.go:7" + updater}},
		{"updater, no window named", `func f() { app.Updater.Init(updater.Config{Window: nil, CheckInterval: day}) }`, []string{"web.go:2" + updater}},
		{"updater, its window changed", `func f() { app.Updater.Init(updater.Config{Window: &updater.BuiltinWindow{CSS: css}, CheckInterval: day}) }`, []string{"web.go:2" + updater}},
		{"updater, never by the clock", "const never = 0\n\nfunc f() { app.Updater.Init(updater.Config{CheckInterval: 0}); app.Updater.Init(updater.Config{CheckInterval: never * time.Hour}) }", nil},
		{"updater that is only asked", `func f() { app.Updater.Init(updater.Config{}); app.Updater.Check(ctx); app.Updater.DownloadAndInstall(ctx) }`, nil},
		{"updater without a window", `func f() { app.Updater.Init(updater.Config{Window: updater.WindowNone, CheckInterval: day}) }`, nil},
		{"updater with the application's window", `func f() { app.Updater.Init(updater.Config{Window: updater.BYOWindow(own), CheckInterval: day}) }`, nil},
		{"updater without a window, in a variable", "func f() {\n\tvar name, c = \"app\", &updater.Config{Window: (updater.WindowNone), CheckInterval: day}\n\tc.CurrentVersion = name\n\tapp.Updater.Init(*c)\n}", nil},
		{"updater, no window that is set later", "func f() {\n\tc := updater.Config{CheckInterval: day}\n\tc.Window = updater.WindowNone\n\tapp.Updater.Init(c)\n}", []string{"web.go:3" + updater}},
		{"updater, no window that is taken back", "func f() {\n\tc := updater.Config{Window: updater.WindowNone, CheckInterval: day}\n\tif often {\n\t\tc.Window = nil\n\t}\n\tapp.Updater.Init(c)\n}", []string{"web.go:5" + updater}},
		{"updater, no window that a function takes back", "var c = updater.Config{Window: updater.WindowNone, CheckInterval: day}\n\nfunc f() (err error) { c.Window, err = chosen(); return }\n\nfunc chosen() (updater.WindowOption, error) { return nil, nil }", []string{"web.go:4" + updater}},
		{"updater, no window that can be taken back anywhere", "func f(change func(*updater.WindowOption)) {\n\tc := updater.Config{Window: updater.WindowNone, CheckInterval: day}\n\tchange(&c.Window)\n}", []string{"web.go:4" + updater}},
		{"updater, no window, and the window of something else", "type studio struct{ Window string }\n\nfunc f(s studio) {\n\tapp.Updater.Init(updater.Config{Window: updater.WindowNone, CheckInterval: day})\n\ts.Window = css\n}", nil},
		{"updater, no window for one of two", "func f(other *application.App) {\n\tapp.Updater.Init(updater.Config{Window: updater.WindowNone, CheckInterval: day})\n\tother.Updater.Init(updater.Config{})\n}", []string{"web.go:4" + updater}},
		{"updater, its window in a variable", "func f(window updater.WindowOption) {\n\tapp.Updater.Init(updater.Config{Window: window, CheckInterval: day})\n}", []string{"web.go:3" + updater}},
		{"updater, its window changed in a variable", "func f() {\n\twindow := &updater.BuiltinWindow{CSS: css}\n\tapp.Updater.Init(updater.Config{Window: window, CheckInterval: day})\n}", []string{"web.go:4" + updater}},
		{"updater, its window changed for one without", "func f() {\n\tc := without()\n\tc.Window = &updater.BuiltinWindow{CSS: css}\n\tapp.Updater.Init(c)\n}\n\nfunc without() updater.Config { return updater.Config{Window: updater.WindowNone, CheckInterval: day} }", []string{"web.go:4" + updater}},
		{"updater, declared alone", "func f() {\n\tvar a, b updater.Config\n\ta.CheckInterval, a.Window = day, updater.WindowNone\n\tapp.Updater.Init(b)\n}", []string{"web.go:3" + updater}},
		{"updater, allocated", "func f() {\n\tvar c = new(updater.Config)\n\tc.CheckInterval = day\n\tapp.Updater.Init(*c)\n}", []string{"web.go:3" + updater}},
		{"updater, set up out of sight", "type settings struct{ updates updater.Config }\n\nfunc f(s settings) {\n\tapp.Updater.Init(s.updates)\n\tapp.Updater.CheckAndInstall(ctx)\n}", []string{"web.go:6" + updater}},
		{"updater, asked later", "func f() { go do(app.Updater.CheckAndInstall) }\n\nfunc do(install func(context.Context) error) { install(ctx) }", []string{"web.go:2" + updater}},
		{"updater behind an interface", "type installer interface{ CheckAndInstall(context.Context) error }\n\nfunc f(i installer) { i.CheckAndInstall(ctx) }", []string{"web.go:4" + updater}},
		{"updater, by the clock that is set later", "func f() {\n\tc := updater.Config{}\n\tif often {\n\t\tc.CheckInterval = time.Hour\n\t}\n\tapp.Updater.Init(c)\n}", []string{"web.go:3" + updater}},
		{"updater, by the clock that a call sets", "func f() (err error) {\n\tc := updater.Config{}\n\tc.CheckInterval, err = time.ParseDuration(css)\n\tapp.Updater.Init(c)\n\treturn\n}", []string{"web.go:3" + updater}},
		{"updater, by the clock that is stopped later", "func f() {\n\tc := updater.Config{}\n\tc.CheckInterval = 0\n\tapp.Updater.Init(c)\n}", nil},
		{"updater, only a comment says no window", `func f() { app.Updater.Init(updater.Config{CheckInterval: day}) } // not updater.WindowNone`, []string{"web.go:2" + updater}},
		{"something else that installs", "type tool struct{ CheckInterval time.Duration }\n\nfunc (tool) CheckAndInstall() {}\n\nfunc f(t tool) { t.CheckAndInstall(); t.CheckInterval = day }", nil},
		{"another configuration", "type Config struct {\n\tCheckInterval time.Duration\n\tWindow        updater.WindowOption\n}\n\nvar c = Config{CheckInterval: day}", nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := searchProgram(t, test.source, "", "").webWindows(); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}

// Where FluidUI is part of the program, it draws the updater's window. One with HTML or
// CSS of its own stays a web page, however the source comes by it.
func TestUpdaterWindowsWithFluidUI(t *testing.T) {
	const page = " makes the updater's window a web page with HTML or CSS"
	here, there := func(line int) []string { return []string{fmt.Sprint("web.go:", line, page)} }, []string{"elsewhere/elsewhere.go:2" + page}
	for _, test := range []struct {
		name, web         string // web.go, after an updater that asks by the clock
		beside, elsewhere string // other files, the second one of another package
		want              []string
	}{
		{name: "as it comes", beside: "func g(t *Look) { t.CSS = css }"},
		{name: "another size", web: `var w = updater.BuiltinWindow{Options: small}`, elsewhere: `func g(t *app.Look) { t.CSS = "a" }`},
		{name: "CSS", web: `var w = updater.BuiltinWindow{CSS: css}`, want: here(3)},
		{name: "HTML", web: `var w = &updater.BuiltinWindow{HTML: html}`, want: here(3)},
		{name: "both", web: `var w = &updater.BuiltinWindow{HTML: html, CSS: css}`, want: here(3)},
		{name: "neither", web: "const none = \"\"\n\nvar w = updater.BuiltinWindow{HTML: none, CSS: ``}"},
		{name: "without the names of the fields", web: "var w, plain = updater.BuiltinWindow{html, \"\", small}, updater.BuiltinWindow{\"\", \"\", small}", want: here(3)},
		{name: "in the configuration", web: `func h() { app.Updater.Init(updater.Config{Window: &updater.BuiltinWindow{CSS: css}}) }`, want: here(3)},
		{name: "set later", web: "func h() {\n\tw := &updater.BuiltinWindow{}\n\tw.CSS = css\n}", want: here(5)},
		{name: "added to", web: "func h(w *updater.BuiltinWindow) { w.CSS += css }", want: here(3)},
		{name: "none set later", web: "func h(w *updater.BuiltinWindow) { w.CSS = \"\" }"},
		{name: "read", web: "func h(w *updater.BuiltinWindow) { css = w.CSS }"},
		{name: "set where a pointer points", web: "func h(w *updater.BuiltinWindow) { to := &w.CSS; *to = css }", want: here(3)},
		{name: "set by a call", web: "func h(w *updater.BuiltinWindow) (err error) { w.CSS, err = style(); return }\n\nfunc style() (string, error) { return css, nil }", want: here(3)},
		{name: "set by a loop", web: "func h(w *updater.BuiltinWindow, all []string) { for _, w.CSS = range all {} }", want: here(3)},
		{name: "in another file", web: "var updates = &updater.BuiltinWindow{}", beside: "func g() { same := updates; same.CSS = css }", want: []string{"beside.go:2" + page}},
		{name: "in another package", web: "var Updates = &updater.BuiltinWindow{}\n\nvar Dark Look", elsewhere: `func g() { app.Updates.CSS, app.Dark.CSS = "a", "b" }`, want: there},
		{name: "of a field with the same name", web: "type Settings struct{ Window *Look }", elsewhere: `func g(s app.Settings) { s.Window.CSS = "a" }`},
		{name: "of one in a map", web: `var windows = map[string]*updater.BuiltinWindow{"updates": {CSS: css}, "plain": {}}`, want: here(3)},
		{name: "of one in a list", web: `var windows = []updater.BuiltinWindow{{}, {HTML: html}}`, want: here(3)},
		{name: "of one in the map of another package", web: "type windows map[string]*updater.BuiltinWindow\n\ntype Settings struct {\n\tWindows windows\n\tThemes  map[string]*Look\n}", elsewhere: `func g(s app.Settings) { s.Windows["a"].CSS, s.Themes["a"].CSS = "a", "b" }`, want: there},
		{name: "of each in the map of another package", web: "type Settings struct{ Windows map[string]*updater.BuiltinWindow }", elsewhere: `func g(s app.Settings) { for _, w := range s.Windows { w.CSS = "a" } }`, want: there},
		{name: "of what a function of another package returns", web: "type Settings struct{}\n\nfunc (Settings) Make() (*Look, *updater.BuiltinWindow) { return nil, nil }", elsewhere: `func g(s app.Settings) { _, w := s.Make(); w.CSS = "a" }`, want: there},
		{name: "of what else that function returns", web: "type Settings struct{}\n\nfunc (Settings) Make() (*Look, *updater.BuiltinWindow) { return nil, nil }", elsewhere: `func g(s app.Settings) { theme, _ := s.Make(); theme.CSS = "a" }`},
		{name: "of a type of the application's own", web: "type (\n\tWindow = updater.BuiltinWindow\n\tother  Window\n)\n\nvar a, b = &Window{CSS: css}, other{HTML: html}", want: append(here(8), here(8)...)},
		{name: "of a window inside something else", web: "type themed struct {\n\tupdater.BuiltinWindow\n\tname string\n}\n\nfunc h(t *themed) { t.CSS = css }", want: here(8)},
		{name: "of what an interface has", web: "func h(all []updater.WindowOption) {\n\tif w, ok := all[0].(*updater.BuiltinWindow); ok {\n\t\tw.CSS = css\n\t}\n}", want: here(5)},
		{name: "of a generic type", web: "type box[T any] struct{ in T }\n\nfunc h(b box[*updater.BuiltinWindow], t box[*Look]) { b.in.CSS, t.in.CSS = css, css }", want: here(5)},
		{name: "of another type beside the window", web: "var w updater.BuiltinWindow\n\nvar themes = map[string]*Look{\"dark\": {CSS: css}}\n\nfunc h(t Look) { t.HTML = html }"},
		{name: "a web window beside it", web: "func h() { app.Window.New() }", want: []string{"web.go:3 opens a web window"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			search := searchProgram(t, "var c = updater.Config{CheckInterval: day}\n"+test.web, test.beside, test.elsewhere)
			search.fluidUI = true
			if got := search.webWindows(); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
	// What never opens needs no page.
	search := searchProgram(t, `var c = updater.Config{Window: &updater.BuiltinWindow{CSS: css}}`, "", "")
	if search.fluidUI = true; search.webWindows() != nil {
		t.Fatalf("got %q for an updater that opens no window", search.webWindows())
	}
}

// webWindowProject is a native project, with small stand-ins for Wails and for a module
// that opens a window of its own.
func webWindowProject(t testing.TB, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	all := map[string]string{
		"go.mod":                                "module example.com/app\n\ngo 1.25\n\nrequire (\n\texample.com/plugin v1.0.0\n\tgithub.com/wailsapp/wails/v3 v3.0.0\n)\n\nreplace example.com/plugin => ./modules/plugin\n\nreplace github.com/wailsapp/wails/v3 => ./modules/wails\n",
		"main.go":                               "package main\n\nimport _ \"github.com/wailsapp/wails/v3/pkg/application\"\n\nfunc main() {}\n",
		"modules/plugin/go.mod":                 "module example.com/plugin\n\ngo 1.25\n\nrequire github.com/wailsapp/wails/v3 v3.0.0\n",
		"modules/plugin/help/help.go":           "package help\n\nimport \"github.com/wailsapp/wails/v3/pkg/application\"\n\nfunc Open(app *application.App) { app.Window.New() }\n",
		"modules/wails/go.mod":                  "module github.com/wailsapp/wails/v3\n\ngo 1.25\n",
		"modules/wails/pkg/application/app.go":  "package application\n\nimport _ \"github.com/wailsapp/wails/v3/pkg/updater\"\n\ntype App struct{ Window *WindowManager }\n\ntype WindowManager struct{}\n\nfunc (*WindowManager) New() {}\n\nfunc open(app *App) { app.Window.New() }\n",
		"modules/wails/pkg/updater/updater.go":  "package updater\n\ntype Config struct{ CheckInterval int }\n",
		"modules/wails/internal/tool/tool.go":   "package tool\n",
		"modules/wails/pkg/fluidui/window/w.go": "package window\n\nimport _ \"github.com/wailsapp/wails/v3/pkg/application\"\n",
		"modules/wails/examples/demo/main.go":   "package main\n\nimport \"github.com/wailsapp/wails/v3/pkg/application\"\n\nfunc main() { new(application.App).Window.New() }\n",
		"modules/wails/examples/demo/unused.go": "//go:build ignore\n\npackage main\n",
	}
	for name, data := range files {
		all[name] = data
	}
	for name, data := range all {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

const opensWebWindow = "package main\n\nimport \"github.com/wailsapp/wails/v3/pkg/application\"\n\nfunc web(app *application.App) { app.Window.New() }\n"

// What counts is what is compiled into the Linux program: its own files for Linux and with
// its tags, and the packages it imports, but not those of Wails.
func TestFindWebWindows(t *testing.T) {
	const updates = "package main\n\nimport \"github.com/wailsapp/wails/v3/pkg/updater\"\n\nvar updates = updater.Config{CheckInterval: 1}\n"
	const draws = "package main\n\nimport _ \"github.com/wailsapp/wails/v3/pkg/fluidui/window\"\n"
	updatePage := []string{"updates.go:5 uses the updater's own window, a web page"}
	helper := "package main\n\nimport (\n\t\"example.com/plugin/help\"\n\t\"github.com/wailsapp/wails/v3/pkg/application\"\n)\n\nfunc main() { help.Open(new(application.App)) }\n"
	for _, test := range []struct {
		name    string
		files   map[string]string
		program pipeline.CompileSpec
		want    []string
	}{
		{name: "native windows alone"},
		{name: "a web window", files: map[string]string{"web.go": opensWebWindow}, want: []string{"web.go:5 opens a web window"}},
		{name: "on another system", files: map[string]string{"web_darwin.go": opensWebWindow, "web_windows.go": opensWebWindow}},
		{name: "on Linux", files: map[string]string{"web_linux.go": opensWebWindow}, want: []string{"web_linux.go:5 opens a web window"}},
		{name: "in a test", files: map[string]string{"web_test.go": opensWebWindow}},
		{name: "without its tag", files: map[string]string{"web.go": "//go:build web\n\n" + opensWebWindow}},
		{name: "with its tag", files: map[string]string{"web.go": "//go:build web\n\n" + opensWebWindow}, program: pipeline.CompileSpec{Tags: []string{"production", "web"}}, want: []string{"web.go:7 opens a web window"}},
		{name: "with cgo", files: map[string]string{"web.go": strings.Replace(opensWebWindow, "import", "import \"C\"\n\nimport", 1)}, program: pipeline.CompileSpec{CGOEnabled: "1"}, want: []string{"web.go:7 opens a web window"}},
		{name: "with types from C", files: map[string]string{
			"web.go":   opensWebWindow,
			"point.go": "package main\n\n// struct point { int x; };\nimport \"C\"\n\ntype point C.struct_point\n\nfunc (p *point) at() C.int { return p.x }\n",
		}, program: pipeline.CompileSpec{CGOEnabled: "1"}, want: []string{"web.go:5 opens a web window"}},
		{name: "with cgo, for a program without it", files: map[string]string{"web.go": "//go:build cgo\n\n" + opensWebWindow}, program: pipeline.CompileSpec{CGOEnabled: "0"}},
		{name: "without cgo", files: map[string]string{"web.go": "//go:build !cgo\n\n" + opensWebWindow}, program: pipeline.CompileSpec{CGOEnabled: "0"}, want: []string{"web.go:7 opens a web window"}},
		{name: "in a package of the project", files: map[string]string{
			"web/web.go": strings.Replace(opensWebWindow, "package main", "package web", 1),
			"main.go":    "package main\n\nimport _ \"example.com/app/web\"\n\nfunc main() {}\n",
		}, want: []string{"web/web.go:5 opens a web window"}},
		{name: "in a package nothing imports", files: map[string]string{"web/web.go": strings.Replace(opensWebWindow, "package main", "package web", 1)}},
		{name: "in another program of the project", files: map[string]string{"cmd/helper/main.go": helper}},
		{name: "in another module", files: map[string]string{"cmd/helper/main.go": helper}, program: pipeline.CompileSpec{Package: "cmd/helper"}, want: []string{"modules/plugin/help/help.go:5 opens a web window"}},
		{name: "the updater's window", files: map[string]string{"updates.go": updates}, want: updatePage},
		{name: "the updater's window, which FluidUI draws", files: map[string]string{"updates.go": updates, "window.go": draws}},
		{name: "the updater's window with GTK 3, which FluidUI does not support", files: map[string]string{"updates.go": updates, "window.go": draws}, program: pipeline.CompileSpec{Tags: []string{"gtk3"}}, want: updatePage},
		{name: "an example of Wails", program: pipeline.CompileSpec{Package: "github.com/wailsapp/wails/v3/examples/demo"}, want: []string{"modules/wails/examples/demo/main.go:5 opens a web window"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			root := webWindowProject(t, test.files)
			test.program.TargetOS, test.program.TargetArch = "linux", "arm64"
			if name, inWails := strings.CutPrefix(test.program.Package, "github.com/wailsapp/wails/v3/"); inWails {
				root, test.program.Package = filepath.Join(root, "modules", "wails"), name
				for i, place := range test.want {
					test.want[i] = strings.TrimPrefix(place, "modules/wails/")
				}
			}
			got, err := findWebWindows(t.Context(), root, test.program, nil)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}

// A source that cannot be read is an error, and never a reason to download anything.
func TestFindWebWindowsWithoutSource(t *testing.T) {
	spec := pipeline.CompileSpec{TargetOS: "linux", TargetArch: "amd64"}
	for name, test := range map[string]struct {
		files map[string]string
		spec  pipeline.CompileSpec
		path  string
	}{
		"no such package":   {spec: pipeline.CompileSpec{Package: "cmd/absent"}},
		"broken go.mod":     {files: map[string]string{"go.mod": "module\n"}},
		"broken file":       {files: map[string]string{"web.go": "package main\n\nimport \"github.com/wailsapp/wails/v3/pkg/application\"\n\nfunc web( {}\n"}},
		"what is not there": {files: map[string]string{"web.go": "package main\n\nvar web = absent()\n"}},
		"no Go":             {path: t.TempDir()},
	} {
		t.Run(name, func(t *testing.T) {
			if test.path != "" {
				t.Setenv("PATH", test.path)
			}
			test.spec.TargetOS, test.spec.TargetArch = spec.TargetOS, spec.TargetArch
			if got, err := findWebWindows(t.Context(), webWindowProject(t, test.files), test.spec, nil); err == nil {
				t.Fatalf("found %q and no error", got)
			}
		})
	}
	// The other files are read all the same.
	broken := "package main\n\nimport \"github.com/wailsapp/wails/v3/pkg/application\"\n\nfunc web( {}\n"
	got, err := findWebWindows(t.Context(), webWindowProject(t, map[string]string{"a.go": broken, "b.go": opensWebWindow, "c.go": broken}), spec, nil)
	if want := []string{"b.go:5 opens a web window"}; err == nil || !strings.Contains(err.Error(), "a.go:5") || !strings.Contains(err.Error(), "c.go:5") || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q and %v, want %q and an error about each broken file", got, err, want)
	}
	unfit := "package main\n\nvar a = absent()\n"
	got, err = findWebWindows(t.Context(), webWindowProject(t, map[string]string{"a.go": unfit, "b.go": opensWebWindow}), spec, nil)
	if want := []string{"b.go:5 opens a web window"}; err == nil || !strings.Contains(err.Error(), "a.go:3") || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q and %v, want %q and an error about what is not there", got, err, want)
	}
	// What the module cache lacks is not fetched. Without it a window may have been missed.
	var asked atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		http.NotFound(w, r)
	}))
	defer proxy.Close()
	t.Setenv("GOPROXY", proxy.URL)
	t.Setenv("GOMODCACHE", t.TempDir())
	const wails, sum = "github.com/wailsapp/wails/v3 v3.0.0", " h1:47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU=\n"
	got, err = findWebWindows(t.Context(), webWindowProject(t, map[string]string{
		"go.mod":  "module example.com/app\n\ngo 1.25\n\nrequire " + wails + "\n\nreplace github.com/wailsapp/wails/v3 => ./modules/wails\n",
		"web.go":  opensWebWindow,
		"help.go": "package main\n\nimport _ \"example.com/plugin/help\"\n",
	}), spec, nil)
	if want := []string{"web.go:5 opens a web window"}; err == nil || !strings.Contains(err.Error(), "example.com/plugin/help") || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q and %v, want %q and an error about the plugin", got, err, want)
	}
	got, err = findWebWindows(t.Context(), webWindowProject(t, map[string]string{
		"go.mod": "module example.com/app\n\ngo 1.25\n\nrequire " + wails + "\n",
		"go.sum": wails + sum + wails + "/go.mod" + sum,
		"web.go": opensWebWindow,
	}), spec, nil)
	if err == nil || !strings.Contains(firstLine(err.Error()), applicationPackage) || got != nil {
		t.Fatalf("got %q and %v, want an error about Wails", got, err)
	}
	if n := asked.Load(); n != 0 {
		t.Fatalf("asked the module proxy %d times", n)
	}
}

// The steps of all packages ask for the same source at once, and read it once.
func TestWebWindowsAreReadOnce(t *testing.T) {
	root := webWindowProject(t, map[string]string{"web.go": opensWebWindow})
	handler := &manifestHandler{root: root, config: manifest.Config{}}
	spec := pipeline.PackageSpec{Sources: []pipeline.CompileSpec{{TargetOS: "linux", TargetArch: "amd64", Output: "bin/app"}}}
	want := []string{"web.go:5 opens a web window"}
	if got, err := handler.webWindows(t.Context(), spec); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q and %v, want %q", got, err, want)
	}
	if err := os.Remove(filepath.Join(root, "web.go")); err != nil {
		t.Fatal(err)
	}
	if got, err := handler.webWindows(t.Context(), spec); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("the second time got %q and %v, want %q", got, err, want)
	}
}

// A canceled build waits for no `go list`, and makes nothing of a source it did not read.
func TestWebWindowsOfACanceledBuild(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	handler, spec := linuxPackageFixture(t)
	handler.root = webWindowProject(t, nil)
	bin := t.TempDir()
	slow := "#!/bin/sh\ntouch '" + filepath.Join(bin, "started") + "'\nexec sleep 60\n"
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(slow), 0o755); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		cancel()
	} else {
		t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		go func() {
			for ctx.Err() == nil {
				if _, err := os.Stat(filepath.Join(bin, "started")); err == nil {
					cancel()
				}
				time.Sleep(time.Millisecond)
			}
		}()
	}
	spec.Project.Kind, spec.Project.Native = "gui", true
	spec.Sources = []pipeline.CompileSpec{{TargetOS: "linux", TargetArch: "amd64", Output: "bin/app"}}
	started := time.Now()
	identity, err := handler.Identity(ctx, pipeline.Node{Kind: pipeline.PackageArtifact, Spec: spec})
	if !errors.Is(err, context.Canceled) || time.Since(started) > 30*time.Second {
		t.Fatalf("got %q and %v after %v, want the build's cancellation", identity, err, time.Since(started))
	}
}
