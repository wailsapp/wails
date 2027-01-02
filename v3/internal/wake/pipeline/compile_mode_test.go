package pipeline

import (
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/wake/manifest"
)

func TestPureGoDesktopHostTargetMatrix(t *testing.T) {
	targets := []Target{{OS: "linux", Arch: "amd64"}, {OS: "linux", Arch: "arm64"}, {OS: "darwin", Arch: "amd64"}, {OS: "darwin", Arch: "arm64"}, {OS: "windows", Arch: "amd64"}, {OS: "windows", Arch: "arm64"}}
	for _, host := range targets {
		for _, target := range targets {
			t.Run(host.OS+"-"+host.Arch+"/"+target.OS+"-"+target.Arch, func(t *testing.T) {
				config := testConfig(t)
				config.Frontend.Disabled = true
				capabilities := NewHostCapabilities(host.OS, host.Arch, []string{"go"}, nil)
				plan, err := PlanBuildForHost(config, Request{Verb: "build", CGOEnabled: "0", SkipBindings: true, TargetOS: target.OS, TargetArch: target.Arch}, capabilities)
				if err != nil {
					t.Fatal(err)
				}
				spec := plan.Nodes[NodeKey("target:"+target.OS+"/"+target.Arch+":compile")].Spec.(CompileSpec)
				if spec.Toolchain != "native" || spec.CGOEnabled != "0" {
					t.Fatalf("unexpected compiler: %+v", spec)
				}
				if target.OS != "windows" && !slices.Contains(spec.Tags, "purego") {
					t.Fatalf("missing backend tag: %v", spec.Tags)
				}
			})
		}
	}
}

func TestCompileModeUsesExecutableEnvironment(t *testing.T) {
	config := testConfig(t)
	config.Build.Environment = map[string]string{"CGO_ENABLED": "0"}
	config.Binaries = []manifest.Binary{{Name: "helper", Package: "./cmd/helper", Kind: "cli", Environment: map[string]string{"CGO_ENABLED": "1", "CC": "custom-cross-cc"}}}
	for _, development := range []bool{false, true} {
		plan, err := PlanBuild(config, Request{Verb: "build", TargetOS: "darwin", TargetArch: "arm64", Development: development, CGOEnabled: "1"})
		if err != nil {
			t.Fatal(err)
		}
		for _, node := range plan.Nodes {
			if node.Kind != CompileApplication {
				continue
			}
			spec := node.Spec.(CompileSpec)
			want := "0"
			if spec.Package == "./cmd/helper" {
				want = "1"
			}
			if spec.CGOEnabled != want {
				t.Fatalf("development=%t package=%s: CGO_ENABLED=%s, want %s", development, spec.Package, spec.CGOEnabled, want)
			}
		}
	}
}

func TestExplicitWindowsCGoNeedsCrossCompiler(t *testing.T) {
	config := testConfig(t)
	request := Request{Verb: "build", TargetOS: "windows", TargetArch: "arm64", CGOEnabled: "1"}
	plan, err := PlanBuildForHost(config, request, testHost("linux", "amd64", "zig"))
	if err != nil {
		t.Fatal(err)
	}
	if spec := plan.Nodes["target:windows/arm64:compile"].Spec.(CompileSpec); spec.Toolchain != "zig" || spec.CGOEnabled != "1" {
		t.Fatalf("unexpected CGo toolchain: %+v", spec)
	}
	if _, err := PlanBuildForHost(config, request, NewHostCapabilities("linux", "amd64", []string{"go", "npm", "cc"}, nil)); err == nil {
		t.Fatal("CGo cross build accepted without a cross compiler")
	}
}

func TestCompileModeRejectsInvalidValues(t *testing.T) {
	for _, mode := range []string{"true", "2", " 0"} {
		if _, err := PlanBuild(testConfig(t), Request{Verb: "build", TargetOS: "linux", TargetArch: "amd64", CGOEnabled: mode}); err == nil {
			t.Fatalf("accepted CGO_ENABLED=%q", mode)
		}
	}
}

func TestPureGoMultiTargetPlanSharesCompilerFreeBindings(t *testing.T) {
	plan, err := PlanBuild(testConfig(t), Request{Verb: "build", CGOEnabled: "0", Targets: []Target{{OS: "linux", Arch: "arm64"}, {OS: "windows", Arch: "amd64"}, {OS: "darwin", Arch: "universal"}}})
	if err != nil {
		t.Fatal(err)
	}
	spec := plan.Nodes["frontend:bindings"].Spec.(BindingsSpec)
	if spec.CGOEnabled != "0" || !slices.Contains(spec.Tags, "purego") {
		t.Fatalf("bindings require a host C compiler: %+v", spec)
	}
}

func TestExplicitCrossCompilerIsUsedWithoutContainers(t *testing.T) {
	config := testConfig(t)
	request := Request{Verb: "build", TargetOS: "darwin", TargetArch: "arm64", CGOEnabled: "1", CC: "custom-apple-clang"}
	plan, err := PlanBuildForHost(config, request, NewHostCapabilities("linux", "amd64", []string{"go", "npm"}, nil))
	if err != nil {
		t.Fatal(err)
	}
	spec := plan.Nodes["target:darwin/arm64:compile"].Spec.(CompileSpec)
	if spec.Toolchain != "native" || spec.Environment["CC"] != request.CC {
		t.Fatalf("explicit cross compiler was ignored: %+v", spec)
	}
}

func TestWindowsCGoUsesZigWhenDefaultCompilerIsUnavailable(t *testing.T) {
	request := Request{Verb: "build", TargetOS: "windows", TargetArch: "amd64", CGOEnabled: "1"}
	host := NewHostCapabilities("windows", "amd64", []string{"go", "npm", "zig"}, nil)
	plan, err := PlanBuildForHost(testConfig(t), request, host)
	if err != nil {
		t.Fatal(err)
	}
	if spec := plan.Nodes["target:windows/amd64:compile"].Spec.(CompileSpec); spec.Toolchain != "zig" {
		t.Fatalf("missing GCC should select available Zig: %+v", spec)
	}
}

// A native project built for Linux uses cgo, as a webview project does: on Linux it
// needs a C compiler, and from another system a container. CGO_ENABLED=0 chooses the
// Go-only backend, which needs neither. Either way it is not linked with GTK and
// WebKitGTK: the fluidui tag has it load them, and only a webview project needs both.
func TestNativeLinuxBuildsWithCGoByDefault(t *testing.T) {
	for _, test := range []struct {
		name                string
		host                string
		native, noC         bool
		cgo, declared       string
		wantMode, wantChain string
		wantBackend         string
		wantFail            bool
	}{
		{name: "from a Mac", host: "darwin", native: true, wantFail: true},
		{name: "from Windows", host: "windows", native: true, wantFail: true},
		{name: "on Linux", host: "linux", native: true, wantMode: "1", wantChain: "native", wantBackend: "fluidui"},
		{name: "on Linux, the project says cgo", host: "linux", native: true, declared: "1", wantMode: "1", wantChain: "native", wantBackend: "fluidui"},
		{name: "on Linux with no C compiler", host: "linux", native: true, noC: true, wantFail: true},
		{name: "a webview project on Linux", host: "linux", native: false, wantMode: "1", wantChain: "native"},
		{name: "on Linux told not to use cgo", host: "linux", native: true, cgo: "0", wantMode: "0", wantChain: "native", wantBackend: "purego"},
		{name: "on Linux with no C compiler, told not to use cgo", host: "linux", native: true, noC: true, cgo: "0", wantMode: "0", wantChain: "native", wantBackend: "purego"},
		{name: "from a Mac, the project says no cgo", host: "darwin", native: true, declared: "0", wantMode: "0", wantChain: "native", wantBackend: "purego"},
		{name: "a webview project from a Mac", host: "darwin", native: false, wantFail: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			config := testConfig(t)
			config.Frontend.Disabled = true
			config.Project.Native = test.native
			if test.declared != "" {
				config.Build.Environment = map[string]string{"CGO_ENABLED": test.declared}
			}
			tools := []string{"go", "gcc"}
			if test.noC {
				tools = []string{"go"}
			}
			host := NewHostCapabilities(test.host, "amd64", tools, nil)
			plan, err := PlanBuildForHost(config, Request{Verb: "build", CGOEnabled: test.cgo, SkipBindings: true, TargetOS: "linux", TargetArch: "amd64"}, host)
			if test.wantFail {
				if err == nil {
					t.Fatal("a cgo build was planned without what it needs")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			spec := plan.Nodes[NodeKey("target:linux/amd64:compile")].Spec.(CompileSpec)
			if spec.CGOEnabled != test.wantMode || spec.Toolchain != test.wantChain || backendTag(spec.Tags) != test.wantBackend {
				t.Fatalf("compiler: CGO_ENABLED=%s toolchain=%s tags=%v", spec.CGOEnabled, spec.Toolchain, spec.Tags)
			}
		})
	}
}

// backendTag is the tag that chooses a window host, "" for the one linked with C.
func backendTag(tags []string) string {
	chosen := ""
	for _, tag := range tags {
		if tag == "purego" || tag == "fluidui" {
			chosen += tag
		}
	}
	return chosen
}

// The command line programs a native project ships beside it draw no windows, and a Mac
// has what the cgo host links.
func TestOnlyNativeLinuxWindowsLoadGTK(t *testing.T) {
	for _, target := range []string{"linux", "darwin", "windows"} {
		config := testConfig(t)
		config.Frontend.Disabled = true
		config.Project.Native = true
		config.Binaries = []manifest.Binary{{Name: "helper", Package: "./cmd/helper", Kind: "cli"}, {Name: "panel", Package: "./cmd/panel", Kind: "gui"}}
		host := NewHostCapabilities(target, "amd64", []string{"go", "gcc", "clang", "xcrun"}, nil)
		plan, err := PlanBuildForHost(config, Request{Verb: "build", SkipBindings: true, TargetOS: target, TargetArch: "amd64"}, host)
		if err != nil {
			t.Fatal(err)
		}
		for _, node := range plan.Nodes {
			if spec, ok := node.Spec.(CompileSpec); ok && node.Kind == CompileApplication {
				want := ""
				if target == "linux" && !spec.Console {
					want = "fluidui"
				}
				if got := backendTag(spec.Tags); got != want {
					t.Errorf("%s %s: backend tag %q, want %q", target, spec.Package, got, want)
				}
			}
		}
	}
}

// A native project builds with cgo by default, as a webview project does, so a Mac build
// from Linux or Windows needs a container. CGO_ENABLED=0, from the command or the project,
// chooses the Go-only backend.
func TestNativeProjectsBuildWithCGoByDefault(t *testing.T) {
	for _, test := range []struct {
		name               string
		host               string
		native             bool
		cgo, declared      string
		wantMode           string
		wantPurego, noPlan bool
	}{
		{name: "on a Mac", host: "darwin", native: true, wantMode: "1"},
		{name: "from Linux", host: "linux", native: true, noPlan: true},
		{name: "a webview project on a Mac", host: "darwin", native: false, wantMode: "1"},
		{name: "on a Mac told not to use cgo", host: "darwin", native: true, cgo: "0", wantMode: "0", wantPurego: true},
		{name: "on a Mac, the project says no cgo", host: "darwin", native: true, declared: "0", wantMode: "0", wantPurego: true},
		{name: "from Linux told not to use cgo", host: "linux", native: true, cgo: "0", wantMode: "0", wantPurego: true},
		{name: "a webview project from Linux", host: "linux", native: false, noPlan: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			config := testConfig(t)
			config.Frontend.Disabled = true
			config.Project.Native = test.native
			if test.declared != "" {
				config.Build.Environment = map[string]string{"CGO_ENABLED": test.declared}
			}
			host := NewHostCapabilities(test.host, "arm64", []string{"go", "gcc", "clang", "xcrun"}, nil)
			plan, err := PlanBuildForHost(config, Request{Verb: "build", CGOEnabled: test.cgo, SkipBindings: true, TargetOS: "darwin", TargetArch: "arm64"}, host)
			if test.noPlan {
				if err == nil {
					t.Fatal("a cgo build for macOS from Linux was planned with no container")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			spec := plan.Nodes[NodeKey("target:darwin/arm64:compile")].Spec.(CompileSpec)
			if spec.CGOEnabled != test.wantMode || slices.Contains(spec.Tags, "purego") != test.wantPurego {
				t.Fatalf("compiler: CGO_ENABLED=%s toolchain=%s tags=%v", spec.CGOEnabled, spec.Toolchain, spec.Tags)
			}
			if test.wantMode == "0" && spec.Toolchain != "native" {
				t.Fatalf("a Go-only build took the %s toolchain", spec.Toolchain)
			}
		})
	}
}
