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

// A native project built for Linux takes the Go-only backend wherever it is built, so
// that it needs no C compiler and no container. Told CGO_ENABLED, it is as it was.
func TestNativeLinuxNeedsNoC(t *testing.T) {
	for _, test := range []struct {
		name                 string
		host                 string
		native, noC          bool
		cgo, declared        string
		wantMode, wantChain  string
		wantPurego, wantFail bool
	}{
		{name: "from a Mac", host: "darwin", native: true, wantMode: "0", wantChain: "native", wantPurego: true},
		{name: "from Windows", host: "windows", native: true, wantMode: "0", wantChain: "native", wantPurego: true},
		{name: "on Linux", host: "linux", native: true, wantMode: "0", wantChain: "native", wantPurego: true},
		{name: "on Linux with no C compiler", host: "linux", native: true, noC: true, wantMode: "0", wantChain: "native", wantPurego: true},
		{name: "a webview project on Linux", host: "linux", native: false, wantMode: "1", wantChain: "native"},
		{name: "on Linux told to use cgo", host: "linux", native: true, cgo: "1", wantMode: "1", wantChain: "native"},
		{name: "on Linux, the project says cgo", host: "linux", native: true, declared: "1", wantMode: "1", wantChain: "native"},
		{name: "a webview project from a Mac", host: "darwin", native: false, wantFail: true},
		{name: "told to use cgo", host: "darwin", native: true, cgo: "1", wantFail: true},
		{name: "the project says cgo", host: "darwin", native: true, declared: "1", wantFail: true},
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
					t.Fatal("a cgo build for Linux from another system was planned with no container")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			spec := plan.Nodes[NodeKey("target:linux/amd64:compile")].Spec.(CompileSpec)
			if spec.CGOEnabled != test.wantMode || spec.Toolchain != test.wantChain || slices.Contains(spec.Tags, "purego") != test.wantPurego {
				t.Fatalf("compiler: CGO_ENABLED=%s toolchain=%s tags=%v", spec.CGOEnabled, spec.Toolchain, spec.Tags)
			}
		})
	}
}

// A native project built for macOS takes the Go-only backend too, on a Mac and from
// Linux or Windows, so it needs no Xcode, SDK or container. A phone still needs C, and
// a webview project or one told CGO_ENABLED is as it was.
func TestNativeMacNeedsNoC(t *testing.T) {
	for _, test := range []struct {
		name               string
		host               string
		native             bool
		cgo, declared      string
		wantMode           string
		wantPurego, noPlan bool
	}{
		{name: "on a Mac", host: "darwin", native: true, wantMode: "0", wantPurego: true},
		{name: "from Linux", host: "linux", native: true, wantMode: "0", wantPurego: true},
		{name: "from Windows", host: "windows", native: true, wantMode: "0", wantPurego: true},
		{name: "a webview project on a Mac", host: "darwin", native: false, wantMode: "1"},
		{name: "on a Mac told to use cgo", host: "darwin", native: true, cgo: "1", wantMode: "1"},
		{name: "on a Mac, the project says cgo", host: "darwin", native: true, declared: "1", wantMode: "1"},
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

// A phone needs C whatever the project draws with.
func TestANativeProjectStillBuildsPhonesWithC(t *testing.T) {
	spec := CompileSpec{TargetOS: "ios"}
	if nativeWithoutC(spec, Request{}, true) {
		t.Fatal("iOS was given the Go-only backend")
	}
	spec.TargetOS = "android"
	if nativeWithoutC(spec, Request{}, true) {
		t.Fatal("Android was given the Go-only backend")
	}
}
