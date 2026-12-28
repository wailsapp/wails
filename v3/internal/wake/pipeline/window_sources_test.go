package pipeline

import (
	"reflect"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/wake/manifest"
)

// Each Linux package knows how those of its programs that can open a window are compiled:
// just as the build compiles them, also when that was done before.
func TestLinuxPackagesKnowTheirSources(t *testing.T) {
	config := performanceConfig(t)
	config.Frontend.Disabled = true
	config.Build.Go.Tags = []string{"custom"}
	config.Binaries = []manifest.Binary{
		{Name: "helper", Package: "cmd/helper", Kind: "gui", Tags: []string{"extra"}},
		{Name: "tool", Package: "cmd/tool", Kind: "cli"},
	}
	for _, test := range []struct {
		name, targetOS, format, cgo string
		skipBuild, native           bool
		want                        []string
	}{
		{name: "deb", targetOS: "linux", format: "deb", want: []string{config.Project.Package, "cmd/helper"}},
		{name: "AppImage", targetOS: "linux", format: "appimage", want: []string{config.Project.Package, "cmd/helper"}},
		{name: "without cgo", targetOS: "linux", format: "rpm", cgo: "0", want: []string{config.Project.Package, "cmd/helper"}},
		{name: "built before", targetOS: "linux", format: "deb", cgo: "0", skipBuild: true, want: []string{config.Project.Package, "cmd/helper"}},
		{name: "native", targetOS: "linux", format: "deb", native: true, want: []string{config.Project.Package, "cmd/helper"}},
		{name: "native without cgo", targetOS: "linux", format: "deb", cgo: "0", native: true, want: []string{config.Project.Package, "cmd/helper"}},
		{name: "Windows", targetOS: "windows", format: "nsis"},
	} {
		t.Run(test.name, func(t *testing.T) {
			config.Project.Native = test.native
			plan, err := PlanBuild(config, Request{Verb: "package", TargetOS: test.targetOS, TargetArch: "arm64", CGOEnabled: test.cgo, Formats: []string{test.format}, SkipBuild: test.skipBuild})
			if err != nil {
				t.Fatal(err)
			}
			compiled, packaged := map[string]CompileSpec{}, false
			for _, node := range plan.Nodes {
				if spec, ok := node.Spec.(CompileSpec); ok {
					compiled[spec.Package] = spec
				}
			}
			for _, node := range plan.Nodes {
				spec, ok := node.Spec.(PackageSpec)
				if !ok || spec.Format != test.format {
					continue
				}
				packaged = true
				var got []string
				for _, source := range spec.Sources {
					got = append(got, source.Package)
					if !test.skipBuild && !reflect.DeepEqual(source, compiled[source.Package]) {
						t.Errorf("source is %+v, but compiled is %+v", source, compiled[source.Package])
					}
					if source.TargetOS != "linux" || source.TargetArch != "arm64" || !slices.Contains(source.Tags, "custom") ||
						slices.Contains(source.Tags, "extra") != (source.Package == "cmd/helper") ||
						slices.Contains(source.Tags, "fluidui") != (test.native && test.cgo != "0") ||
						slices.Contains(source.Tags, "purego") != (test.cgo == "0") {
						t.Errorf("%s is compiled for %s/%s with %v", source.Package, source.TargetOS, source.TargetArch, source.Tags)
					}
				}
				if !slices.Equal(got, test.want) {
					t.Errorf("sources are %q, want %q", got, test.want)
				}
			}
			if !packaged {
				t.Fatal("no package in the plan")
			}
		})
	}
}
