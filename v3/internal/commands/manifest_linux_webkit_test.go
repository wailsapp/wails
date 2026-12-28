package commands

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/wake/manifest"
	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
	"gopkg.in/yaml.v3"
)

// A web project's packages always need WebKitGTK. A native project's need it when one of
// its GUI programs may make a web view, or cannot be shown not to.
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
		want            bool
	}{
		{name: "web project", kind: "gui", app: fluidUI, want: true},
		{name: "web project's CLI", kind: "cli", app: unknown},
		{name: "native", native: true, kind: "gui", app: fluidUI},
		{name: "native, other libraries", native: true, kind: "gui", app: linuxProgram{fluidUI: true, libraries: []string{"libgtk-4.so.1", "libc.so.6"}}},
		{name: "native, linked with WebKitGTK", native: true, kind: "gui", app: linked, want: true},
		{name: "native, linked with WebKit2GTK", native: true, kind: "gui", app: linkedGTK3, want: true},
		{name: "native, web view widget", native: true, kind: "gui", app: widget, want: true},
		{name: "native, packed or obfuscated", native: true, kind: "gui", app: unknown, want: true},
		{name: "native, native companion", native: true, kind: "gui", companion: "gui", app: fluidUI, helper: fluidUI},
		{name: "native, web companion", native: true, kind: "gui", companion: "gui", app: fluidUI, helper: unknown, want: true},
		{name: "native, CLI companion", native: true, kind: "gui", companion: "cli", app: fluidUI, helper: unknown},
		{name: "native CLI", native: true, kind: "cli", app: unknown},
		{name: "native CLI, web companion", native: true, kind: "cli", companion: "gui", app: unknown, helper: unknown, want: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			spec := pipeline.PackageSpec{Binary: "app", Project: manifest.Project{Native: test.native, Kind: test.kind}}
			if test.companion != "" {
				spec.Companions = []pipeline.NamedBinary{{Name: "helper", Path: "helper", Kind: test.companion}}
			}
			programs := map[string]linuxProgram{"app": test.app, "helper": test.helper}
			if got := packageNeedsWebKit(spec, func(path string) linuxProgram { return programs[path] }); got != test.want {
				t.Fatalf("needs WebKitGTK: %t, want %t", got, test.want)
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
	if got := readLinuxProgram(filepath.Join(t.TempDir(), "absent")); !got.needsWebKit() {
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
		dependencies []string
		want         []any
	}{
		{name: "deb", format: "deb", functions: []string{draws}, want: []any{"libgtk-4-1 (>= 4.12)"}},
		{name: "rpm", format: "rpm", functions: []string{draws}, want: []any{"gtk4 >= 4.12"}},
		{name: "Arch", format: "archlinux", functions: []string{draws}, want: []any{"gtk4>=4.12"}},
		{name: "deb, web view widget", format: "deb", functions: []string{draws, widget}, want: []any{"libgtk-4-1 (>= 4.12)", "libwebkitgtk-6.0-4"}},
		{name: "rpm, web view widget", format: "rpm", functions: []string{draws, widget}, want: []any{"gtk4 >= 4.12", "webkitgtk6.0"}},
		{name: "Arch, web view widget", format: "archlinux", functions: []string{draws, widget}, want: []any{"gtk4>=4.12", "webkitgtk-6.0"}},
		{name: "declared", format: "deb", functions: []string{draws}, dependencies: []string{"libgtk-4-1", "libwebkitgtk-6.0-4"}, want: []any{"libgtk-4-1", "libwebkitgtk-6.0-4"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			handler, spec := linuxPackageFixture(t)
			spec.Format, spec.Project.Kind, spec.Project.Native = test.format, "gui", true
			spec.Config.Dependencies = test.dependencies
			if err := os.WriteFile(filepath.Join(handler.root, spec.Binary), fakeLinuxProgram(test.functions...), 0o755); err != nil {
				t.Fatal(err)
			}
			path, err := handler.prepareLinuxPackageConfig(spec)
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
		deb, rpm    []string
		gtk, webKit bool
	}{
		{name: "native", native: true, kind: "gui", functions: []string{draws}, gtk: true},
		{name: "native, web view widget", native: true, kind: "gui", functions: []string{draws, widget}, gtk: true, webKit: true},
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
			if err := os.WriteFile(filepath.Join(handler.root, spec.Binary), fakeLinuxProgram(test.functions...), 0o755); err != nil {
				t.Fatal(err)
			}
			options, err := handler.appImageOptions(spec)
			if err != nil {
				t.Fatal(err)
			}
			if options.GTK != test.gtk || options.WebKit != test.webKit {
				t.Fatalf("GTK=%t WebKit=%t, want %t and %t", options.GTK, options.WebKit, test.gtk, test.webKit)
			}
		})
	}
}
