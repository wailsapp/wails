package commands

import (
	"archive/tar"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/wake/cache"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
)

func TestLinuxPackageRuntimeDependencies(t *testing.T) {
	for _, test := range []struct {
		name, kind, companion string
		dependencies, want    []string
	}{
		{name: "CLI", kind: "cli"},
		{name: "server", kind: "server"},
		{name: "GUI", kind: "gui", want: []string{"libgtk-4-1", "libwebkitgtk-6.0-4"}},
		{name: "GUI companion", kind: "cli", companion: "gui", want: []string{"libgtk-4-1", "libwebkitgtk-6.0-4"}},
		{name: "explicit headless", kind: "cli", dependencies: []string{"custom-runtime"}, want: []string{"custom-runtime"}},
		{name: "explicit GUI", kind: "gui", dependencies: []string{"custom-runtime"}, want: []string{"custom-runtime"}},
		{name: "explicit empty GUI", kind: "gui", dependencies: []string{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			handler, spec := linuxPackageFixture(t)
			spec.Project.Kind = test.kind
			if test.companion != "" {
				spec.Companions[0].Kind = test.companion
			}
			spec.Config.Dependencies = test.dependencies
			if _, err := handler.packageLinux(t.Context(), spec); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(handler.root, spec.Output))
			if err != nil {
				t.Fatal(err)
			}
			controlArchive := tar.NewReader(bytes.NewReader(debTarMember(t, data, "control.tar.gz")))
			var control string
			for {
				entry, err := controlArchive.Next()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				if strings.TrimPrefix(entry.Name, "./") == "control" {
					contents, err := io.ReadAll(controlArchive)
					if err != nil {
						t.Fatal(err)
					}
					control = string(contents)
					break
				}
			}
			if control == "" {
				t.Fatal("missing DEB control file")
			}
			var got []string
			for _, line := range strings.Split(control, "\n") {
				if value, ok := strings.CutPrefix(line, "Depends: "); ok && value != "" {
					got = strings.Split(value, ", ")
				}
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("dependencies=%v want=%v\n%s", got, test.want, control)
			}
		})
	}
}

func TestLinuxPackageDependencyOverridesAreFormatScoped(t *testing.T) {
	for _, format := range []string{"rpm", "archlinux"} {
		for _, test := range []struct {
			name, kind   string
			dependencies []string
			defaults     bool
		}{
			{name: "headless defaults", kind: "cli"},
			{name: "GUI defaults", kind: "gui", defaults: true},
			{name: "explicit GUI", kind: "gui", dependencies: []string{"declared"}},
			{name: "explicit empty GUI", kind: "gui", dependencies: []string{}},
		} {
			t.Run(format+" "+test.name, func(t *testing.T) {
				selected := map[string]any{"depends": []string{"stock-GTK"}, "custom_setting": "kept"}
				other := map[string]any{"depends": []string{"other-format"}}
				config := map[string]any{"depends": []string{"base-GTK"}, "overrides": map[string]any{format: selected, "other": other}}
				spec := pipeline.PackageSpec{Format: format, Project: manifest.Project{Kind: test.kind}, Config: manifest.PackageFormat{Dependencies: test.dependencies}}
				setLinuxPackageDependencies(config, spec, true)
				if test.defaults {
					if !reflect.DeepEqual(selected["depends"], []string{"stock-GTK"}) {
						t.Fatal("changed GUI defaults")
					}
				} else {
					if _, exists := selected["depends"]; exists {
						t.Fatal("selected stock override masks dependency decision")
					}
					if !reflect.DeepEqual(config["depends"], append([]string{}, test.dependencies...)) {
						t.Fatalf("lost explicit dependency policy: %v", config)
					}
				}
				if selected["custom_setting"] != "kept" || !reflect.DeepEqual(other["depends"], []string{"other-format"}) {
					t.Fatal("changed unrelated configuration")
				}
			})
		}
	}
}

func TestLinuxPackageCustomTemplateRemainsOpaque(t *testing.T) {
	handler, spec := linuxPackageFixture(t)
	source := []byte("# user-owned\ndepends: [custom]\ncontents: []\n")
	if err := os.WriteFile(filepath.Join(handler.root, "custom.yaml"), source, 0600); err != nil {
		t.Fatal(err)
	}
	spec.Config.Template = "custom.yaml"
	path, err := handler.prepareLinuxPackageConfig(t.Context(), spec)
	if err != nil {
		t.Fatal(err)
	}
	copied, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(copied, source) {
		t.Fatalf("template changed: %v", err)
	}
}

func TestLinuxDependencyOptOutHasDistinctCacheIdentity(t *testing.T) {
	spec := pipeline.PackageSpec{Format: "deb", Config: manifest.PackageFormat{Dependencies: nil}}
	inherited, err := cache.ActionKey(string(pipeline.PackageArtifact), spec, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	spec.Config.Dependencies = []string{}
	optedOut, err := cache.ActionKey(string(pipeline.PackageArtifact), spec, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if inherited == optedOut {
		t.Fatal("explicit empty dependencies reused the GUI-default package cache key")
	}
}

func TestFluidUILinuxPackageGTKFloor(t *testing.T) {
	t.Run("deb control requires libgtk-4-1 >= 4.12", func(t *testing.T) {
		handler, spec := linuxPackageFixture(t)
		spec.Project.Kind = "gui"
		spec.Project.Native = true
		if err := os.WriteFile(filepath.Join(handler.root, spec.Binary), fakeLinuxProgram("github.com/wailsapp/wails/v3/pkg/fluidui.(*UI).Frame"), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := handler.packageLinux(t.Context(), spec); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(handler.root, spec.Output))
		if err != nil {
			t.Fatal(err)
		}
		controlArchive := tar.NewReader(bytes.NewReader(debTarMember(t, data, "control.tar.gz")))
		var control string
		for {
			entry, err := controlArchive.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			if strings.TrimPrefix(entry.Name, "./") == "control" {
				contents, err := io.ReadAll(controlArchive)
				if err != nil {
					t.Fatal(err)
				}
				control = string(contents)
				break
			}
		}
		var got []string
		for _, line := range strings.Split(control, "\n") {
			if value, ok := strings.CutPrefix(line, "Depends: "); ok && value != "" {
				got = strings.Split(value, ", ")
			}
		}
		want := []string{"libgtk-4-1 (>= 4.12)"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("dependencies=%v want=%v\n%s", got, want, control)
		}
	})

	t.Run("rpm and archlinux overrides pin gtk4 4.12", func(t *testing.T) {
		rpm := map[string]any{"depends": []any{"gtk4", "webkitgtk6.0"}}
		arch := map[string]any{"depends": []any{"gtk4", "webkitgtk-6.0"}}
		config := map[string]any{
			"depends":   []any{"libgtk-4-1", "libwebkitgtk-6.0-4"},
			"overrides": map[string]any{"rpm": rpm, "archlinux": arch},
		}
		spec := pipeline.PackageSpec{Format: "rpm", Project: manifest.Project{Kind: "gui", Native: true}}
		setLinuxPackageDependencies(config, spec, true)
		if !reflect.DeepEqual(config["depends"], []any{"libgtk-4-1 (>= 4.12)", "libwebkitgtk-6.0-4"}) {
			t.Fatalf("deb depends=%v", config["depends"])
		}
		if !reflect.DeepEqual(rpm["depends"], []any{"gtk4 >= 4.12", "webkitgtk6.0"}) {
			t.Fatalf("rpm depends=%v", rpm["depends"])
		}
		if !reflect.DeepEqual(arch["depends"], []any{"gtk4>=4.12", "webkitgtk-6.0"}) {
			t.Fatalf("arch depends=%v", arch["depends"])
		}
	})
}
