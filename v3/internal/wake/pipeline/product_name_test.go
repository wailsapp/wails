package pipeline

import (
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/wake/manifest"
)

func TestProductNameSurvivesLdflagsQuoting(t *testing.T) {
	for name, want := range map[string][]string{
		"":              nil,
		"FluidUI Trial": {"-X", "'" + productNameSymbol + "=FluidUI Trial'"},
		"Lea's Notes":   {"-X", `"` + productNameSymbol + `=Lea's Notes"`},
		`Lea's "Best"`:  nil,
	} {
		if got := productNameFlags(name); !slices.Equal(got, want) {
			t.Errorf("%q: %v", name, got)
		}
	}
}

// Finder shows a macOS application by its file's name, so a native project's follows the
// product. A web project and the development build keep the binary's.
func TestABundleIsNamedForTheProduct(t *testing.T) {
	capability := targetCapability{RunnableSuffix: ".app"}
	native := manifest.Config{Project: manifest.Project{Native: true, BinaryName: "custapp", ProductName: "Cust Demo", Version: "1.0"}, Build: manifest.Build{OutputDirectory: "bin"}}
	if got := runnableOutput(native, "darwin", "arm64", capability, false); got != "bin/Cust Demo.app" {
		t.Errorf("app: %s", got)
	}
	if got := packageOutput(native, "darwin", "arm64", "dmg", false); got != "bin/Cust Demo.dmg" {
		t.Errorf("dmg: %s", got)
	}
	web := native
	web.Project.Native = false
	if got := runnableOutput(web, "darwin", "arm64", capability, false); got != "bin/custapp.app" {
		t.Errorf("web app: %s", got)
	}
	unsafe := native
	unsafe.Project.ProductName = "Cust/Demo"
	if got := unsafe.Project.BundleName(); got != "custapp" {
		t.Errorf("a name that cannot be a file's: %s", got)
	}
	windows := targetCapability{RunnableSuffix: ".exe"}
	if got := runnableOutput(native, "windows", "arm64", windows, false); got != "bin/custapp.exe" {
		t.Errorf("windows: %s", got)
	}
}

// A bundle Package left under the product's name is where --skip-build finds the binary.
func TestPrebuiltFindsTheBinaryInABundleNamedForTheProduct(t *testing.T) {
	config := testConfig(t)
	config.Project.Native, config.Project.Kind, config.Project.ProductName = true, "gui", "Cust Demo"
	plan, err := PlanBuildForHost(config, Request{Verb: "package", TargetOS: "darwin", TargetArch: "arm64", Formats: []string{"dmg"}, SkipBuild: true}, NewHostCapabilities("darwin", "arm64", nil, nil))
	if err != nil {
		t.Fatal(err)
	}
	want := "bin/Cust Demo.app/Contents/MacOS/" + config.Project.BinaryName
	for _, node := range plan.Nodes {
		if spec, ok := node.Spec.(PrebuiltSpec); ok {
			if spec.Source != want {
				t.Fatalf("looked in %s", spec.Source)
			}
			return
		}
	}
	t.Fatal("nothing was imported")
}

// The iOS Simulator's application is published beside the macOS one, not over it, for
// native and web projects alike.
func TestTheIOSAppKeepsOutOfTheMacOSApps(t *testing.T) {
	if got := publishedRunnable("bin/custapp.app", "ios"); got != "bin/custapp-ios.app" {
		t.Errorf("ios: %s", got)
	}
	if got := publishedRunnable("bin/custapp.app", "darwin"); got != "bin/custapp.app" {
		t.Errorf("darwin: %s", got)
	}
}
