package commands

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/appimage"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
	"gopkg.in/yaml.v3"
)

// A web project's packages always need WebKitGTK. A native project's need it when one of
// its GUI programs opens a web window, may make a web view, or cannot be shown not to.
func TestPackageNeedsWebKit(t *testing.T) {
	fluidUI := linuxProgram{fluidUI: true}
	linked := linuxProgram{fluidUI: true, libraries: []string{"libgtk-4.so.1", "libwebkitgtk-6.0.so.4", "libc.so.6"}}
	linkedGTK3 := linuxProgram{fluidUI: true, libraries: []string{"libwebkit2gtk-4.1.so.0"}}
	widget := linuxProgram{fluidUI: true, systemWebView: true}
	unknown := linuxProgram{}
	for _, test := range []struct {
		name            string
		native          bool
		kind, companion string
		app, helper     linuxProgram
		webWindows      []string
		want            webKitNeed
	}{
		{name: "web project", kind: "gui", app: fluidUI, want: webKitNeed{Why: "The application shows web pages"}},
		{name: "web project's CLI", kind: "cli", app: unknown},
		{name: "native", native: true, kind: "gui", app: fluidUI},
		{name: "native, other libraries", native: true, kind: "gui", app: linuxProgram{fluidUI: true, libraries: []string{"libgtk-4.so.1", "libc.so.6"}}},
		{name: "native, linked with WebKitGTK", native: true, kind: "gui", app: linked, want: webKitNeed{Why: "app is linked with WebKitGTK"}},
		{name: "native, linked with WebKit2GTK", native: true, kind: "gui", app: linkedGTK3, want: webKitNeed{Why: "app is linked with WebKitGTK"}},
		{name: "native, web view widget", native: true, kind: "gui", app: widget, want: webKitNeed{Why: "app has a system web view"}},
		{name: "native, packed or obfuscated", native: true, kind: "gui", app: unknown, want: webKitNeed{Why: "app does not say what windows it opens", Guess: true}},
		{name: "native, packed, and linked with WebKitGTK", native: true, kind: "gui", companion: "gui", app: unknown, helper: linked, want: webKitNeed{Why: "helper is linked with WebKitGTK"}},
		{name: "native, web window", native: true, kind: "gui", app: fluidUI, webWindows: []string{"web.go:7 opens a web window"}, want: webKitNeed{Why: "web.go:7 opens a web window"}},
		{name: "native, web windows", native: true, kind: "gui", app: unknown, webWindows: []string{"web.go:7 opens a web window", "a", "b"}, want: webKitNeed{Why: "web.go:7 opens a web window (and 2 more)"}},
		{name: "native, native companion", native: true, kind: "gui", companion: "gui", app: fluidUI, helper: fluidUI},
		{name: "native, web companion", native: true, kind: "gui", companion: "gui", app: fluidUI, helper: unknown, want: webKitNeed{Why: "helper does not say what windows it opens", Guess: true}},
		{name: "native, CLI companion", native: true, kind: "gui", companion: "cli", app: fluidUI, helper: unknown},
		{name: "native CLI", native: true, kind: "cli", app: unknown},
		{name: "native CLI, web companion", native: true, kind: "cli", companion: "gui", app: unknown, helper: unknown, want: webKitNeed{Why: "helper does not say what windows it opens", Guess: true}},
	} {
		t.Run(test.name, func(t *testing.T) {
			spec := pipeline.PackageSpec{Binary: "app", Project: manifest.Project{Native: test.native, Kind: test.kind}}
			if test.companion != "" {
				spec.Companions = []pipeline.NamedBinary{{Name: "helper", Path: "helper", Kind: test.companion}}
			}
			programs := map[string]linuxProgram{"app": test.app, "helper": test.helper}
			if got := packageNeedsWebKit(spec, test.webWindows, func(path string) linuxProgram { return programs[path] }); got != test.want {
				t.Fatalf("needs WebKitGTK: %+v, want %+v", got, test.want)
			}
		})
	}
}

// fakeLinuxProgram is an ELF file with no sections, followed by function names as a Go
// program's function table holds them.
func fakeLinuxProgram(functions ...string) []byte {
	data := make([]byte, 64)
	copy(data, "\x7fELF\x02\x01\x01")
	binary.LittleEndian.PutUint16(data[16:], 2)    // executable
	binary.LittleEndian.PutUint16(data[18:], 0x3e) // x86-64
	binary.LittleEndian.PutUint32(data[20:], 1)
	binary.LittleEndian.PutUint16(data[52:], 64)
	binary.LittleEndian.PutUint16(data[54:], 56)
	binary.LittleEndian.PutUint16(data[58:], 64)
	return append(data, "\x00"+strings.Join(functions, "\x00")+"\x00"...)
}

const fluidUIPackage = "github.com/wailsapp/wails/v3/pkg/fluidui"

func TestReadLinuxProgram(t *testing.T) {
	draws := fluidUIPackage + ".(*UI).Frame"
	for name, test := range map[string]struct {
		data []byte
		want linuxProgram
	}{
		"FluidUI":           {fakeLinuxProgram("main.main", draws), linuxProgram{fluidUI: true}},
		"web view widget":   {fakeLinuxProgram(draws, fluidUIPackage+".NewSystemWebView"), linuxProgram{fluidUI: true, systemWebView: true}},
		"a longer name":     {fakeLinuxProgram(draws, fluidUIPackage+".NewSystemWebViewport"), linuxProgram{fluidUI: true}},
		"another package":   {fakeLinuxProgram(draws, "example.com/fluidui.NewSystemWebView"), linuxProgram{fluidUI: true}},
		"web project":       {fakeLinuxProgram("main.main"), linuxProgram{}},
		"not a program":     {[]byte("#!/bin/sh\n# " + draws + "\n"), linuxProgram{}},
		"nothing in it yet": {nil, linuxProgram{}},
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "app")
			if err := os.WriteFile(path, test.data, 0o755); err != nil {
				t.Fatal(err)
			}
			if got := readLinuxProgram(path); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("got %+v, want %+v", got, test.want)
			}
		})
	}
	if got := readLinuxProgram(filepath.Join(t.TempDir(), "absent")).needsWebKit(); !got.needed() || !got.Guess {
		t.Fatal("a program that cannot be read was taken not to need WebKitGTK")
	}
}

// The packages of a native project ask for GTK 4 alone, whichever format reads the list,
// and one with a web view widget still asks for WebKitGTK.
func TestNativeLinuxPackageDependencies(t *testing.T) {
	draws, widget := fluidUIPackage+".(*UI).Frame", fluidUIPackage+".NewSystemWebView"
	for _, test := range []struct {
		name, format string
		functions    []string
		webWindow    bool
		dependencies []string
		want         []any
	}{
		{name: "deb", format: "deb", functions: []string{draws}, want: []any{"libgtk-4-1 (>= 4.12)"}},
		{name: "rpm", format: "rpm", functions: []string{draws}, want: []any{"gtk4 >= 4.12"}},
		{name: "Arch", format: "archlinux", functions: []string{draws}, want: []any{"gtk4>=4.12"}},
		{name: "deb, web view widget", format: "deb", functions: []string{draws, widget}, want: []any{"libgtk-4-1 (>= 4.12)", "libwebkitgtk-6.0-4"}},
		{name: "rpm, web view widget", format: "rpm", functions: []string{draws, widget}, want: []any{"gtk4 >= 4.12", "webkitgtk6.0"}},
		{name: "Arch, web view widget", format: "archlinux", functions: []string{draws, widget}, want: []any{"gtk4>=4.12", "webkitgtk-6.0"}},
		{name: "deb, web window", format: "deb", functions: []string{draws}, webWindow: true, want: []any{"libgtk-4-1 (>= 4.12)", "libwebkitgtk-6.0-4"}},
		{name: "rpm, web window", format: "rpm", functions: []string{draws}, webWindow: true, want: []any{"gtk4 >= 4.12", "webkitgtk6.0"}},
		{name: "Arch, web window", format: "archlinux", functions: []string{draws}, webWindow: true, want: []any{"gtk4>=4.12", "webkitgtk-6.0"}},
		{name: "declared without WebKitGTK", format: "deb", functions: []string{draws}, webWindow: true, dependencies: []string{"libgtk-4-1"}, want: []any{"libgtk-4-1"}},
		{name: "declared", format: "deb", functions: []string{draws}, dependencies: []string{"libgtk-4-1", "libwebkitgtk-6.0-4"}, want: []any{"libgtk-4-1", "libwebkitgtk-6.0-4"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			handler, spec := linuxPackageFixture(t)
			spec.Format, spec.Project.Kind, spec.Project.Native = test.format, "gui", true
			spec.Config.Dependencies = test.dependencies
			if test.webWindow {
				withSource(handler, &spec, []string{"web.go:7 opens a web window"}, errors.New("a plugin is missing"))
			}
			if err := os.WriteFile(filepath.Join(handler.root, spec.Binary), fakeLinuxProgram(test.functions...), 0o755); err != nil {
				t.Fatal(err)
			}
			path, err := handler.prepareLinuxPackageConfig(t.Context(), spec)
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var config map[string]any
			if err := yaml.Unmarshal(data, &config); err != nil {
				t.Fatal(err)
			}
			got := config["depends"]
			if overrides, ok := config["overrides"].(map[string]any); ok {
				if selected, ok := overrides[test.format].(map[string]any); ok && selected["depends"] != nil {
					got = selected["depends"]
				}
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("depends on %v, want %v", got, test.want)
			}
		})
	}
}

// An AppImage of a native project brings GTK, and WebKitGTK only for a web view or when
// another package of the project names it.
func TestNativeAppImageProfile(t *testing.T) {
	draws, widget := fluidUIPackage+".(*UI).Frame", fluidUIPackage+".NewSystemWebView"
	for _, test := range []struct {
		name        string
		native      bool
		kind        string
		functions   []string
		webWindow   bool
		deb, rpm    []string
		gtk, webKit bool
	}{
		{name: "native", native: true, kind: "gui", functions: []string{draws}, gtk: true},
		{name: "native, web view widget", native: true, kind: "gui", functions: []string{draws, widget}, gtk: true, webKit: true},
		{name: "native, web window", native: true, kind: "gui", functions: []string{draws}, webWindow: true, gtk: true, webKit: true},
		{name: "web project", kind: "gui", functions: []string{"main.main"}, gtk: true, webKit: true},
		{name: "CLI", kind: "cli", functions: []string{"main.main"}},
		{name: "native, packages name GTK", native: true, kind: "gui", functions: []string{draws}, deb: []string{"libgtk-4-1"}, rpm: []string{"gtk4"}, gtk: true},
		{name: "native, deb names WebKitGTK", native: true, kind: "gui", functions: []string{draws}, deb: []string{"libgtk-4-1", "libwebkitgtk-6.0-4"}, gtk: true, webKit: true},
		{name: "native, rpm names WebKitGTK", native: true, kind: "gui", functions: []string{draws}, rpm: []string{"gtk4", "webkitgtk6.0"}, gtk: true, webKit: true},
		{name: "CLI, deb names WebKitGTK", native: true, kind: "cli", functions: []string{"main.main"}, deb: []string{"libwebkitgtk-6.0-4"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			handler, spec := linuxPackageFixture(t)
			handler.config.Package.Linux.Deb.Dependencies, handler.config.Package.Linux.RPM.Dependencies = test.deb, test.rpm
			spec.Format, spec.Project.Kind, spec.Project.Native = "appimage", test.kind, test.native
			if test.webWindow {
				withSource(handler, &spec, []string{"web.go:7 opens a web window"}, errors.New("a plugin is missing"))
			}
			if err := os.WriteFile(filepath.Join(handler.root, spec.Binary), fakeLinuxProgram(test.functions...), 0o755); err != nil {
				t.Fatal(err)
			}
			options, err := handler.appImageOptions(t.Context(), spec)
			if err != nil {
				t.Fatal(err)
			}
			if options.GTK != test.gtk || options.WebKit != test.webKit {
				t.Fatalf("GTK=%t WebKit=%t, want %t and %t", options.GTK, options.WebKit, test.gtk, test.webKit)
			}
		})
	}
}

// withSource gives a package a program whose source has these web windows.
func withSource(handler *manifestHandler, spec *pipeline.PackageSpec, webWindows []string, err error, tags ...string) {
	spec.Sources = []pipeline.CompileSpec{{Output: spec.Binary, Tags: tags}}
	handler.sources.Store(spec.Binary, func() ([]string, error) { return webWindows, err })
}

// A developer hears why the packages of a native project have WebKitGTK, and which of any
// project need it and do not ask for it. There is nothing to say about the others.
func TestWebKitNotices(t *testing.T) {
	draws := fluidUIPackage + ".(*UI).Frame"
	window := []string{"web.go:7 opens a web window"}
	unread := errors.New("go list: no Go here\nand more")
	const (
		why       = "web.go:7 opens a web window"
		guess     = "example does not say what windows it opens, so these packages ask for WebKitGTK or bring it: deb."
		notSearch = "wails3 could not look through all of the source for web windows (go list: no Go here). If the application opens one on Linux, name WebKitGTK in the dependencies of its packages."
	)
	missing := func(why, name, format string) string {
		return why + ". That needs WebKitGTK, which the " + format + " package does not ask for: add " + name + " to packages." + format + ".dependencies in wails.yaml."
	}
	missingFrom := func(why, name, format string) string {
		return why + ". That needs WebKitGTK, which the " + format + " package does not ask for: add " + name + " to its dependencies in build/package.yaml."
	}
	for _, test := range []struct {
		name       string
		web        bool
		formats    []string
		functions  []string
		webWindows []string
		err        error
		tags       []string
		own        []string // the dependencies the project lists
		template   string   // or its own description of the package
		have, lack []string
	}{
		{name: "native", formats: []string{"deb", "rpm", "archlinux", "void", "appimage"}, functions: []string{draws}},
		{name: "native with a list", formats: []string{"deb", "void"}, functions: []string{draws}, own: []string{"libgtk-4-1"}},
		{name: "web window", formats: []string{"rpm", "deb", "deb", "appimage"}, functions: []string{draws}, webWindows: window, have: []string{why + ", so these packages ask for WebKitGTK or bring it: appimage, deb, rpm."}},
		{name: "web window, deb", formats: []string{"deb"}, functions: []string{draws}, webWindows: window, own: []string{"libgtk-4-1"}, lack: []string{missing(why, "libwebkitgtk-6.0-4", "deb")}},
		{name: "web window, both architectures", formats: []string{"rpm", "rpm"}, functions: []string{draws}, webWindows: window, own: []string{}, lack: []string{missing(why, "webkitgtk6.0", "rpm")}},
		{name: "web window, Arch and Void", formats: []string{"archlinux", "void"}, functions: []string{draws}, webWindows: window, own: []string{"gtk4"}, lack: []string{missing(why, "webkitgtk-6.0", "archlinux"), missing(why, "libwebkitgtk60", "void")}},
		{name: "web window, Void without a list", formats: []string{"void"}, functions: []string{draws}, webWindows: window, lack: []string{missing(why, "libwebkitgtk60", "void")}},
		{name: "web window and named", formats: []string{"deb", "void"}, functions: []string{draws}, webWindows: window, own: []string{"libgtk-4-1", "WebKitGTK | libwebkitgtk-6.0-4"}},
		{name: "web window, WebKitGTK for GTK 3 named", formats: []string{"deb"}, functions: []string{draws}, webWindows: window, own: []string{"libwebkit2gtk-4.1-0"}, lack: []string{missing(why, "libwebkitgtk-6.0-4", "deb")}},
		{name: "web window, own template", formats: []string{"deb"}, functions: []string{draws}, webWindows: window, template: "depends: [libgtk-4-1]", lack: []string{missingFrom(why, "libwebkitgtk-6.0-4", "deb")}},
		{name: "web window, own template names it", formats: []string{"rpm"}, functions: []string{draws}, webWindows: window, template: "depends: [gtk4, webkitgtk6.0]"},
		{name: "web window, own template names it in a comment", formats: []string{"deb"}, functions: []string{draws}, webWindows: window, template: "depends: [libgtk-4-1] # not libwebkitgtk-6.0-4", lack: []string{missingFrom(why, "libwebkitgtk-6.0-4", "deb")}},
		{name: "web window, own template names it for another format", formats: []string{"deb", "rpm"}, functions: []string{draws}, webWindows: window, template: "depends: [libgtk-4-1]\noverrides: {rpm: {depends: [gtk4, webkitgtk6.0]}}", lack: []string{missingFrom(why, "libwebkitgtk-6.0-4", "deb")}},
		{name: "web window, own template recommends it", formats: []string{"deb", "rpm", "archlinux"}, functions: []string{draws}, webWindows: window, template: "recommends: [libwebkitgtk-6.0-4]", lack: []string{missingFrom(why, "webkitgtk-6.0", "archlinux")}},
		{name: "own template", formats: []string{"archlinux"}, functions: []string{draws}, template: "depends: [gtk4]"},
		{name: "packed", formats: []string{"deb"}, functions: []string{"main.main"}, have: []string{guess}},
		{name: "packed, with a list", formats: []string{"deb"}, functions: []string{"main.main"}, own: []string{"libgtk-4-1"}},
		{name: "source not read", formats: []string{"deb", "appimage"}, functions: []string{draws}, err: unread, lack: []string{notSearch}},
		{name: "source not all read, web window", formats: []string{"deb", "appimage"}, functions: []string{draws}, webWindows: window, err: unread, have: []string{why + ", so these packages ask for WebKitGTK or bring it: appimage, deb."}},
		{name: "source not read, but named", formats: []string{"deb"}, functions: []string{draws}, err: unread, own: []string{"libwebkitgtk-6.0-4"}},
		{name: "source not read, but packed", formats: []string{"deb"}, functions: []string{"main.main"}, err: unread, have: []string{guess}},
		{name: "web project", web: true, formats: []string{"deb", "rpm", "archlinux", "appimage"}, functions: []string{"main.main"}},
		{name: "web project with a list", web: true, formats: []string{"deb"}, functions: []string{"main.main"}, own: []string{"curl"}, lack: []string{missing("The application shows web pages", "libwebkitgtk-6.0-4", "deb")}},
		{name: "web project with a list for GTK 3", web: true, formats: []string{"rpm"}, functions: []string{"main.main"}, tags: []string{"gtk3"}, own: []string{"webkit2gtk4.1"}},
		{name: "web project with a list, GTK 3", web: true, formats: []string{"deb"}, functions: []string{"main.main"}, tags: []string{"gtk3"}, own: []string{"libgtk-3-0"}, lack: []string{missing("The application shows web pages", "libwebkit2gtk-4.1-0", "deb")}},
	} {
		t.Run(test.name, func(t *testing.T) {
			handler, spec := linuxPackageFixture(t)
			spec.Project.Kind, spec.Project.Native, spec.Companions = "gui", !test.web, nil
			spec.Config.Dependencies = test.own
			withSource(handler, &spec, test.webWindows, test.err, test.tags...)
			if test.template != "" {
				spec.Config.Template = "build/package.yaml"
				if err := os.MkdirAll(filepath.Join(handler.root, "build"), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(handler.root, "build", "package.yaml"), []byte(test.template), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(filepath.Join(handler.root, spec.Binary), fakeLinuxProgram(test.functions...), 0o755); err != nil {
				t.Fatal(err)
			}
			packages := make([]pipeline.PackageSpec, len(test.formats))
			for i, format := range test.formats {
				packages[i] = spec
				packages[i].Format = format
			}
			have, lack := handler.webKitNotices(t.Context(), packages...)
			if !slices.Equal(have, test.have) || !slices.Equal(lack, test.lack) {
				t.Fatalf("got %q and %q,\nwant %q and %q", have, lack, test.have, test.lack)
			}
		})
	}
	// A program without a window needs no web view, whatever its packages list.
	handler, spec := linuxPackageFixture(t)
	spec.Config.Dependencies = []string{"curl"}
	withSource(handler, &spec, window, nil)
	if have, lack := handler.webKitNotices(t.Context(), spec); len(have)+len(lack) != 0 {
		t.Fatalf("a CLI's packages got %q and %q", have, lack)
	}
	// A hook is told about a package for Linux, and about nothing else.
	spec.Project.Kind, spec.Project.Native, spec.Companions = "gui", false, nil
	for _, test := range []struct {
		kind pipeline.NodeKind
		os   string
		want string
	}{
		{pipeline.PackageArtifact, "linux", missing("The application shows web pages", webKitPackages[spec.Format][0], spec.Format)},
		{pipeline.PackageArtifact, "darwin", ""},
		{pipeline.AssembleApplication, "linux", ""},
		{pipeline.CompileApplication, "", ""},
	} {
		node := pipeline.Node{Kind: test.kind}
		if test.os != "" {
			spec.TargetOS = test.os
			node.Spec = spec
		}
		if got := handler.Remark(t.Context(), node); got != test.want {
			t.Fatalf("a hook is told %q of %s for %s, want %q", got, test.kind, test.os, test.want)
		}
	}
}

// A package is made again when more is known of its windows, though the programs are the
// same: their source could not be read the last time.
func TestLinuxPackageIdentityFollowsWebWindows(t *testing.T) {
	previous := manifestAppImageIdentity
	t.Cleanup(func() { manifestAppImageIdentity = previous })
	manifestAppImageIdentity = func(options appimage.Options, _ context.Context) (string, error) {
		return fmt.Sprint(options.WebKit), nil
	}
	handler, spec := linuxPackageFixture(t)
	spec.Project.Kind, spec.Companions = "gui", nil
	if err := os.WriteFile(filepath.Join(handler.root, spec.Binary), fakeLinuxProgram(fluidUIPackage+".(*UI).Frame"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, format := range []string{"deb", "rpm", "archlinux", "void", "appimage"} {
		spec.Format = format
		identity := func(native bool, webWindows []string, unread error) string {
			spec.Project.Native = native
			withSource(handler, &spec, webWindows, unread)
			identity, err := handler.Identity(t.Context(), pipeline.Node{Kind: pipeline.PackageArtifact, Spec: spec})
			if err != nil {
				t.Fatal(err)
			}
			return identity
		}
		window := []string{"web.go:7 opens a web window"}
		without, with := identity(true, nil, errors.New("no Go")), identity(true, window, nil)
		if without == with {
			t.Errorf("%s: a web window does not change the identity", format)
		}
		if again := identity(true, append(window, "web.go:9 opens a web window"), nil); again != with {
			t.Errorf("%s: a second web window changes the identity", format)
		}
		if again := identity(true, window, errors.New("a plugin is missing")); again != with {
			t.Errorf("%s: a source that could not all be read loses the web window", format)
		}
		if identity(false, nil, nil) != identity(false, window, nil) {
			t.Errorf("%s: the source of a web project changes the identity", format)
		}
	}
}
