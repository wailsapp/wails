package commands

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/wake/manifest"
	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
)

// Each file opens the web windows it is said to, on these lines, and nothing that only
// looks like one counts.
func TestWebWindowsInAFile(t *testing.T) {
	const (
		app     = `import "github.com/wailsapp/wails/v3/pkg/application"` + "\n"
		update  = `import "github.com/wailsapp/wails/v3/pkg/updater"` + "\n"
		window  = " opens a web window"
		updater = " uses the updater's own window, a web page"
	)
	for _, test := range []struct {
		name, source string
		want         []string
	}{
		{"options", app + `func f(a *application.App) { a.Window.NewWithOptions(application.WebviewWindowOptions{URL: "/"}) }`, []string{"web.go:3" + window}},
		{"options in a variable", app + "func f(a *application.App) {\n\toptions := application.WebviewWindowOptions{}\n\ta.Window.NewWithOptions(options)\n}", []string{"web.go:5" + window}},
		{"no options", `func f() { app.Window.New() }`, []string{"web.go:2" + window}},
		{"the running application", app + `func f() { application.Get().Window.New() }`, []string{"web.go:3" + window}},
		{"over several lines", `func f() { app.
	Window.
	New().
	Show() }`, []string{"web.go:4" + window}},
		{"for a tray", app + `func f() { tray.AttachWindow(app.Window.NewWithOptions(application.WebviewWindowOptions{Hidden: true})) }`, []string{"web.go:3" + window}},
		{"a manager by another name", app + `func f(windows *application.WindowManager) { windows.NewWithOptions(application.WebviewWindowOptions{}) }`, []string{"web.go:3" + window}},
		{"the package's function", app + `func f() { application.NewWindow(options) }`, []string{"web.go:3" + window}},
		{"the package by another name", `import wails "github.com/wailsapp/wails/v3/pkg/application"` + "\n" + `func f() { wails.NewWindow(wails.WebviewWindowOptions{}) }`, []string{"web.go:3" + window}},
		{"two", `func f() { app.Window.New(); app.Window.New() }`, []string{"web.go:2" + window, "web.go:2" + window}},

		{"a native window", app + `func f() { app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{}) }`, nil},
		{"a window with native content", app + `func f() { app.Window.NewWithOptions(application.WebviewWindowOptions{NativeContent: &application.NativeContentOptions{}}) }`, nil},
		{"a window with native content, or none", app + `func f() { app.Window.NewWithOptions(application.WebviewWindowOptions{NativeContent: content}) }`, []string{"web.go:3" + window}},
		{"options in a variable, whatever they are", app + `func f() {
	options := application.WebviewWindowOptions{NativeContent: &application.NativeContentOptions{}}
	if web {
		options = application.WebviewWindowOptions{URL: "/"}
	}
	app.Window.NewWithOptions(options)
}`, []string{"web.go:8" + window}},
		{"a window with no native content", app + `func f() { app.Window.NewWithOptions(application.WebviewWindowOptions{NativeContent: nil}) }`, []string{"web.go:3" + window}},
		{"other things that are new", app + `func f() { app.Menu.New(); app.SystemTray.New(); dock.NewWithOptions(dock.BadgeOptions{}); window.NewWindow(app, options) }`, nil},
		{"a window that only macOS has", app + `func f() { app.Window.NewNotchWindow(application.NotchWindowOptions{WindowOptions: application.WebviewWindowOptions{}}) }`, nil},
		{"another package's function", `import "example.com/application"` + "\n" + `func f() { application.NewWindow(options) }`, nil},
		{"words", `// app.Window.New()` + "\n" + `const s = "app.Window.New()"`, nil},

		{"updater", update + `func f() { app.Updater.Init(updater.Config{CurrentVersion: "1"}); app.Updater.CheckAndInstall(ctx) }`, []string{"web.go:3" + updater}},
		{"updater, by the clock", update + `func f() { app.Updater.Init(updater.Config{CheckInterval: day}) }`, []string{"web.go:3" + updater}},
		{"updater, no window named", update + `func f() { app.Updater.Init(updater.Config{Window: nil, CheckInterval: day}) }`, []string{"web.go:3" + updater}},
		{"updater, its window changed", update + `func f() { app.Updater.Init(updater.Config{Window: &updater.BuiltinWindow{CSS: css}, CheckInterval: day}) }`, []string{"web.go:3" + updater}},
		{"updater, never by the clock", update + `func f() { app.Updater.Init(updater.Config{CheckInterval: 0}) }`, nil},
		{"updater that is only asked", update + `func f() { app.Updater.Init(updater.Config{}); app.Updater.Check(ctx); app.Updater.DownloadAndInstall(ctx) }`, nil},
		{"updater without a window", update + `func f() { app.Updater.Init(updater.Config{Window: updater.WindowNone, CheckInterval: day}) }`, nil},
		{"updater with the application's window", update + `func f() { app.Updater.Init(updater.Config{Window: updater.BYOWindow(mine), CheckInterval: day}) }`, nil},
		{"updater without a window, in a variable", update + "func f() {\n\tvar name, c = \"app\", &updater.Config{Window: updater.WindowNone, CheckInterval: day}\n\tapp.Updater.Init(*c)\n}", nil},
		{"updater, no window that is set later", update + "func f() {\n\tc := updater.Config{CheckInterval: day}\n\tc.Window = updater.WindowNone\n\tapp.Updater.Init(c)\n}", []string{"web.go:4" + updater}},
		{"updater, no window that is taken back", update + "func f() {\n\tc := updater.Config{Window: updater.WindowNone, CheckInterval: day}\n\tif shown {\n\t\tc.Window = nil\n\t}\n\tapp.Updater.Init(c)\n}", []string{"web.go:6" + updater}},
		{"updater, no window that a function takes back", update + "var c = updater.Config{Window: updater.WindowNone, CheckInterval: day}\n\nfunc f() { c.Window, err = chosen() }", []string{"web.go:5" + updater}},
		{"updater, no window, and the window of something else", update + "func f() {\n\tc := updater.Config{Window: updater.WindowNone, CheckInterval: day}\n\tstudio.Window = window\n\tapp.Updater.Init(c)\n}", nil},
		{"updater, no window for one of two", update + "func f() {\n\tapp.Updater.Init(updater.Config{Window: updater.WindowNone, CheckInterval: day})\n\tother.Updater.Init(updater.Config{})\n}", []string{"web.go:5" + updater}},
		{"updater, its window in a variable", update + "func f() {\n\tapp.Updater.Init(updater.Config{Window: window, CheckInterval: day})\n}", []string{"web.go:4" + updater}},
		{"updater, its window changed in a variable", update + "func f() {\n\twindow := &updater.BuiltinWindow{CSS: css}\n\tapp.Updater.Init(updater.Config{Window: window, CheckInterval: day})\n}", []string{"web.go:5" + updater}},
		{"updater, its window changed for one without", update + "func f() {\n\tc := without()\n\tc.Window = &updater.BuiltinWindow{CSS: css}\n\tapp.Updater.Init(c)\n}\n\nfunc without() updater.Config { return updater.Config{Window: updater.WindowNone, CheckInterval: day} }", []string{"web.go:5" + updater}},
		{"updater, declared alone", update + "func f() {\n\tvar a, b updater.Config\n\ta.CheckInterval, a.Window = day, updater.WindowNone\n\tapp.Updater.Init(b)\n}", []string{"web.go:4" + updater}},
		{"updater, allocated", update + "func f() {\n\tvar c = new(updater.Config)\n\tc.CheckInterval = day\n\tapp.Updater.Init(*c)\n}", []string{"web.go:4" + updater}},
		{"updater, set up out of sight", update + "type settings struct{ updates updater.Config }\n\nfunc f(s settings) {\n\tapp.Updater.Init(s.updates)\n\tapp.Updater.CheckAndInstall(ctx)\n}", []string{"web.go:7" + updater}},
		{"updater, by the clock that is set later", update + "func f() {\n\tc := updater.Config{}\n\tif often {\n\t\tc.CheckInterval = hour\n\t}\n\tapp.Updater.Init(c)\n}", []string{"web.go:4" + updater}},
		{"updater, by the clock that a call sets", update + "func f() {\n\tc := updater.Config{}\n\tc.CheckInterval, err = time.ParseDuration(often)\n\tapp.Updater.Init(c)\n}", []string{"web.go:4" + updater}},
		{"updater, by the clock that is stopped later", update + "func f() {\n\tc := updater.Config{}\n\tc.CheckInterval = 0\n\tapp.Updater.Init(c)\n}", nil},
		{"updater, only a comment says no window", update + `func f() { app.Updater.Init(updater.Config{CheckInterval: day}) } // not updater.WindowNone`, []string{"web.go:3" + updater}},
		{"something else that installs", `func f() { tool.CheckAndInstall(ctx); c.CheckInterval = day }`, nil},
		{"another configuration", `import "example.com/updater"` + "\n" + `func f() { updater.Start(updater.Config{CheckInterval: day}) }`, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			search := webWindowSearch{root: root}
			if err := search.read(listedPackage{ImportPath: "example.com/app", Dir: root}, "web.go", []byte("package main\n"+test.source)); err != nil {
				t.Fatal(err)
			}
			if got := search.webWindows(); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}

// Where FluidUI is part of the program, it draws the updater's window. One with HTML or
// CSS of its own stays a web page. In a package that speaks of that window, whatever gets
// HTML or CSS counts, and in another one what is called as it is.
func TestUpdaterWindowsWithFluidUI(t *testing.T) {
	const page = " makes the updater's window a web page with HTML or CSS"
	for _, test := range []struct {
		name, source      string
		beside, elsewhere string // in another file of the package, and in another package
		want              []string
	}{
		{name: "as it comes", source: `updater.Config{CheckInterval: day}`, beside: "e.CSS = css"},
		{name: "another size", source: `updater.Config{Window: &updater.BuiltinWindow{Options: small}, CheckInterval: day}`, elsewhere: "e.CSS = css"},
		{name: "CSS", source: `updater.Config{Window: &updater.BuiltinWindow{CSS: css}, CheckInterval: day}`, want: []string{"web.go:4" + page}},
		{name: "HTML", source: `updater.Config{Window: &updater.BuiltinWindow{HTML: html}, CheckInterval: day}`, want: []string{"web.go:4" + page}},
		{name: "neither", source: "updater.Config{Window: &updater.BuiltinWindow{HTML: \"\", CSS: ``}, CheckInterval: day}"},
		{name: "never opened", source: `updater.Config{Window: &updater.BuiltinWindow{CSS: css}}`},
		{name: "CSS set later", source: "updater.Config{CheckInterval: day}\n\twindow := &updater.BuiltinWindow{}\n\twindow.CSS = css\n\tc.Window = window", want: []string{"web.go:6" + page}},
		{name: "no CSS set later", source: "updater.Config{CheckInterval: day}\n\twindow := &updater.BuiltinWindow{}\n\twindow.CSS = \"\"\n\tc.Window = window"},
		{name: "CSS set in another file", source: "updater.Config{CheckInterval: day}\n\tupdates := &updater.BuiltinWindow{}", beside: "alias := updates; alias.CSS = css", want: []string{"beside.go:2" + page}},
		{name: "CSS set in another package", source: "updater.Config{CheckInterval: day}\n\tapp.Updates = &updater.BuiltinWindow{}", elsewhere: "e.CSS, app.Updates.CSS = css, css", want: []string{"elsewhere/elsewhere.go:2" + page}},
		{name: "CSS set for a parameter", source: "updater.Config{CheckInterval: day}\n}\n\nfunc change(updates *updater.BuiltinWindow) {\n\tupdates.CSS = css", want: []string{"web.go:8" + page}},
		{name: "CSS of something that has the same name in another package", source: "updater.Config{CheckInterval: day}\n\tupdates := &updater.BuiltinWindow{}", elsewhere: "updates.CSS = css"},
		{name: "CSS of one in a map", source: "updater.Config{CheckInterval: day}\n\twindows := map[string]*updater.BuiltinWindow{\"updates\": {CSS: css}, \"plain\": {}}\n\tc.Window = windows[\"updates\"]", want: []string{"web.go:5" + page}},
		{name: "CSS set for one in a map in another package", source: "updater.Config{CheckInterval: day}\n}\n\ntype settings struct{ Windows map[string]*updater.BuiltinWindow }\n\nfunc change() {", elsewhere: "settings.Windows[\"updates\"].CSS, settings.Themes[\"dark\"].CSS = css, css", want: []string{"elsewhere/elsewhere.go:2" + page}},
		{name: "CSS set for one that a function returns", source: "updater.Config{CheckInterval: day}\n}\n\nfunc (r *registry) All() map[string]*updater.BuiltinWindow {", elsewhere: "r.All()[\"updates\"].CSS, r.Themes()[\"dark\"].CSS = css, css", want: []string{"elsewhere/elsewhere.go:2" + page}},
		{name: "CSS set under another name", source: "updater.Config{CheckInterval: day}\n}\n\ntype settings struct{ Windows map[string]*updater.BuiltinWindow }\n\nfunc change() {", elsewhere: "window, ok := settings.Windows[\"updates\"]; window.CSS = css; theme := settings.Themes[\"dark\"]; theme.CSS = css", want: []string{"elsewhere/elsewhere.go:2" + page}},
		{name: "CSS set for what a function returned", source: "updater.Config{CheckInterval: day}\n}\n\nfunc (r *registry) Updates() (*updater.BuiltinWindow, error) {", elsewhere: "var window, err = r.Updates(); window.CSS = css; theme := r.Theme(); theme.CSS = css", want: []string{"elsewhere/elsewhere.go:2" + page}},
		{name: "CSS set for what else a function returned", source: "updater.Config{CheckInterval: day}\n}\n\nfunc (r *registry) Both() (*updater.BuiltinWindow, *Theme) {", elsewhere: "_, theme := r.Both(); theme.CSS = css; var window, other = r.Both(); other.CSS = css"},
		{name: "CSS set for each", source: "updater.Config{CheckInterval: day}\n}\n\ntype settings struct{ Windows map[string]*updater.BuiltinWindow }\n\nfunc change() {", elsewhere: "for _, window := range settings.Windows { window.CSS = css }; for _, theme := range settings.Themes { theme.CSS = css }", want: []string{"elsewhere/elsewhere.go:2" + page}},
		{name: "CSS set under a third name", source: "updater.Config{CheckInterval: day}\n\tapp.Updates = &updater.BuiltinWindow{}", elsewhere: "window := &app.Updates; shown := (*window); shown.CSS = css", want: []string{"elsewhere/elsewhere.go:2" + page}},
		{name: "CSS of a field that has the name of the configured one", source: "updater.Config{Window: &updater.BuiltinWindow{Options: small}, CheckInterval: day}", elsewhere: "theme := settings.Window; theme.CSS = css"},
		{name: "CSS set for one of a named type", source: "updater.Config{CheckInterval: day}\n}\n\ntype themed map[string]*updater.BuiltinWindow\n\ntype settings struct{ Windows themed }\n\nfunc change() {", elsewhere: "settings.Windows[\"updates\"].CSS = css", want: []string{"elsewhere/elsewhere.go:2" + page}},
		{name: "HTML of one in a list", source: "updater.Config{CheckInterval: day}\n\twindows := []updater.BuiltinWindow{{}, {HTML: html}}\n\tc.Window = &windows[1]", want: []string{"web.go:5" + page}},
		{name: "CSS of something else", source: "updater.Config{Window: updater.WindowNone, CheckInterval: day}\n\tstyle.CSS = css\n\tthemes := map[string]*Theme{\"dark\": {CSS: css}}"},
		{name: "a web window beside it", source: "updater.Config{CheckInterval: day}\n\tapp.Window.New()", want: []string{"web.go:5 opens a web window"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			search := webWindowSearch{root: root, fluidUI: true}
			for _, file := range []struct{ folder, name, source string }{
				{"", "web.go", "package main\nimport \"github.com/wailsapp/wails/v3/pkg/updater\"\nfunc f() {\n\tc := " + test.source + "\n\tapp.Updater.Init(c)\n}\n"},
				{"", "beside.go", "package main\nfunc g(e *Element) { " + test.beside + " }\n"},
				{"elsewhere", "elsewhere.go", "package elsewhere\nfunc g(e *Element) { " + test.elsewhere + " }\n"},
			} {
				from := listedPackage{ImportPath: path.Join("example.com/app", file.folder), Dir: filepath.Join(root, file.folder)}
				if err := search.read(from, file.name, []byte(file.source)); err != nil {
					t.Fatal(err)
				}
			}
			if got := search.webWindows(); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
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
		"no such package": {spec: pipeline.CompileSpec{Package: "cmd/absent"}},
		"broken go.mod":   {files: map[string]string{"go.mod": "module\n"}},
		"broken file":     {files: map[string]string{"web.go": "package main\n\nimport \"github.com/wailsapp/wails/v3/pkg/application\"\n\nfunc web( {}\n"}},
		"no Go":           {path: t.TempDir()},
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
	// What the module cache lacks is not fetched. The project's own files are read all the same,
	// and Wails itself is not needed. Without another module a window may have been missed.
	var asked atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		http.NotFound(w, r)
	}))
	defer proxy.Close()
	t.Setenv("GOPROXY", proxy.URL)
	t.Setenv("GOMODCACHE", t.TempDir())
	const wails, sum = "github.com/wailsapp/wails/v3 v3.0.0", " h1:47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU=\n"
	root := webWindowProject(t, map[string]string{
		"go.mod": "module example.com/app\n\ngo 1.25\n\nrequire " + wails + "\n",
		"go.sum": wails + sum + wails + "/go.mod" + sum,
		"web.go": opensWebWindow,
	})
	got, err = findWebWindows(t.Context(), root, spec, nil)
	if want := []string{"web.go:5 opens a web window"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q and %v, want %q", got, err, want)
	}
	if err := os.WriteFile(filepath.Join(root, "help.go"), []byte("package main\n\nimport _ \"example.com/plugin/help\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = findWebWindows(t.Context(), root, spec, nil)
	if want := []string{"web.go:5 opens a web window"}; err == nil || !strings.Contains(err.Error(), "example.com/plugin/help") || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q and %v, want %q and an error about the plugin", got, err, want)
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
