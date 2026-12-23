package commands

import (
	"bytes"
	"context"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"text/template"

	"github.com/atterpac/refresh/engine"
	"github.com/atterpac/refresh/process"
	"github.com/wailsapp/task/v3"
	"github.com/wailsapp/task/v3/taskfile/ast"
	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
	"gopkg.in/yaml.v3"
)

func TestBuildAssetsNativeDevelopment(t *testing.T) {
	for _, native := range []bool{false, true} {
		t.Run(strconv.FormatBool(native), func(t *testing.T) {
			dir := t.TempDir()
			if err := GenerateBuildAssets(&BuildAssetsOptions{Dir: dir, Name: "workbench", Native: native, Silent: true}); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(dir, "config.yml"))
			if err != nil {
				t.Fatal(err)
			}
			var config struct {
				Native bool          `yaml:"native"`
				Dev    engine.Config `yaml:"dev_mode"`
			}
			if err = yaml.Unmarshal(data, &config); err != nil {
				t.Fatal(err)
			}
			if config.Native != native {
				t.Fatalf("native flag = %v", config.Native)
			}
			want := []process.Execute{{Cmd: "wails3 build DEV=true", Type: process.Blocking}}
			if native {
				want[0].Cmd = "wails3 task prepare"
			}
			if !native {
				want = append(want, process.Execute{Cmd: "wails3 task common:dev:frontend", Type: process.Background})
			}
			want = append(want, process.Execute{Cmd: "wails3 task run", Type: process.Primary, ExitPolicy: process.ExitPolicyShutdown})
			if !reflect.DeepEqual(config.Dev.ExecStruct, want) {
				t.Fatalf("development startup sequence:\ngot  %+v\nwant %+v", config.Dev.ExecStruct, want)
			}
		})
	}
}

func TestNativeDevDoesNotReserveFrontendPort(t *testing.T) {
	keepDevEnvironment(t)
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	port := listener.Addr().(*net.TCPAddr).Port
	configPath := filepath.Join(t.TempDir(), "config.yml")
	if err = os.WriteFile(configPath, []byte("native: true\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(wailsVitePort, strconv.Itoa(port))
	t.Setenv("FRONTEND_DEVSERVER_URL", "")
	if err = prepareDevEnvironment(&DevOptions{Config: configPath, VitePort: port}); err != nil {
		t.Fatalf("native dev must not bind a frontend port: %v", err)
	}
	if url := os.Getenv("FRONTEND_DEVSERVER_URL"); url != "" {
		t.Fatalf("native dev unexpectedly configured a frontend server: %q", url)
	}
	if err = os.WriteFile(configPath, []byte("version: '3'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = prepareDevEnvironment(&DevOptions{Config: configPath, VitePort: port}); err == nil {
		t.Fatal("web dev must still detect an occupied frontend port")
	}
}

func TestNativeBuildAssetsHaveNoFrontendSteps(t *testing.T) {
	dir := t.TempDir()
	if err := GenerateBuildAssets(&BuildAssetsOptions{Dir: dir, Name: "workbench", Native: true, Silent: true}); err != nil {
		t.Fatal(err)
	}
	taskfile, err := os.ReadFile(filepath.Join(dir, "Taskfile.yml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, web := range []string{"npm", "dir: frontend", "generate bindings", "ios:"} {
		if strings.Contains(string(taskfile), web) {
			t.Errorf("native Taskfile mentions %q", web)
		}
	}
	var common struct {
		Tasks map[string]any `yaml:"tasks"`
	}
	if err = yaml.Unmarshal(taskfile, &common); err != nil {
		t.Fatal(err)
	}
	// The per-OS Taskfiles are shared with web projects, so each task they call must exist.
	for _, name := range []string{"go:mod:tidy", "build:frontend", "generate:icons", "update:build-assets", "setup:docker"} {
		if _, ok := common.Tasks[name]; !ok {
			t.Errorf("native Taskfile has no %s task", name)
		}
	}
}

func TestWebBuildAssetsKeepFrontendSteps(t *testing.T) {
	dir := t.TempDir()
	if err := GenerateBuildAssets(&BuildAssetsOptions{Dir: dir, Name: "workbench", Silent: true}); err != nil {
		t.Fatal(err)
	}
	if common, err := os.ReadFile(filepath.Join(dir, "Taskfile.yml")); err != nil {
		t.Fatal(err)
	} else if !strings.Contains(strings.ReplaceAll(string(common), "\r\n", "\n"), "wails3 generate icons -input appicon.png -macfilename darwin/icons.icns -windowsfilename windows/icon.ico -iconcomposerinput appicon.icon -macassetdir darwin -linuxoutputdir linux/icons -linuxsizes 16,32,48,64,128,256,512\n") {
		t.Fatalf("a web project's icons changed:\n%s", common)
	}
	taskfile, err := os.ReadFile(filepath.Join(dir, "Taskfile.yml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"install:frontend:deps:", "generate:bindings:", "dev:frontend:", "build:server:", "ios:run:device:"} {
		if !strings.Contains(strings.ReplaceAll(string(taskfile), "\r\n", "\n"), "  "+name+"\n") {
			t.Errorf("web Taskfile lost %s", name)
		}
	}
	config, err := os.ReadFile(filepath.Join(dir, "config.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(config), `productName: "My Product"`) {
		t.Error("web config.yml changed")
	}
}

// A native config.yml drives packaging, so it must hold what the assets were made from.
func TestNativeConfigRoundTripsThroughUpdate(t *testing.T) {
	dir := t.TempDir()
	options := &BuildAssetsOptions{Dir: dir, Name: "workbench", Native: true, Silent: true, ProductName: `A "quoted" name`, ProductVersion: "1.2.3", ProductIdentifier: "dev.example.workbench", ProductCompany: "Acme", ProductCopyright: "© 2026, Acme", ProductDescription: "A bench", ProductComments: "Comments"}
	if err := GenerateBuildAssets(options); err != nil {
		t.Fatal(err)
	}
	info := filepath.Join(dir, "darwin", "Info.plist")
	before, err := os.ReadFile(info)
	if err != nil {
		t.Fatal(err)
	}
	// These are the flag defaults, which the config replaces.
	update := &UpdateBuildAssetsOptions{Dir: dir, Name: "workbench", BinaryName: "workbench", Config: filepath.Join(dir, "config.yml"), Silent: true, ProductName: defaultProductName, ProductVersion: "0.1.0", ProductCopyright: "\u00a9 now, My Company", ProductComments: "This is a comment"}
	if err = UpdateBuildAssets(update); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(info)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"quoted", "1.2.3", "dev.example.workbench", "2026, Acme"} {
		if !bytes.Contains(before, []byte(want)) || !bytes.Contains(after, []byte(want)) {
			t.Errorf("Info.plist lost %q:\nbefore %s\nafter %s", want, before, after)
		}
	}
}

func TestNativeInitNamesTheProduct(t *testing.T) {
	for _, tt := range []struct {
		native  bool
		product string
		want    string
	}{
		{native: true, product: defaultProductName, want: "workbench"},
		{native: true, product: "Work Bench", want: "Work Bench"},
		{native: false, product: defaultProductName, want: defaultProductName},
	} {
		dir := t.TempDir()
		options := &flags.Init{ProjectName: "workbench", ProjectDir: dir, ProductName: tt.product}
		if err := initialiseTemplateBuildManifest(options, tt.native); err != nil {
			t.Fatal(err)
		}
		if tt.native {
			loaded, err := manifest.Load(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			if loaded.Config.Project.ProductName != tt.want {
				t.Errorf("product=%q: %q", tt.product, loaded.Config.Project.ProductName)
			}
			continue
		}
		info, err := os.ReadFile(filepath.Join(dir, "build", "windows", "info.json"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(info), `"ProductName": "`+tt.want+`"`) {
			t.Errorf("native=%v product=%q:\n%s", tt.native, tt.product, info)
		}
	}
}

// A new native project is a Wake project, with or without the experiment's variable.
func TestNativeInitMakesAWakeProject(t *testing.T) {
	for _, experiment := range []bool{false, true} {
		dir := t.TempDir()
		if experiment {
			t.Setenv(features.WakeEnv, "1")
		}
		options := &flags.Init{ProjectName: "workbench", ProjectDir: dir, ProductName: defaultProductName}
		if err := initialiseTemplateBuildManifest(options, true); err != nil {
			t.Fatal(err)
		}
		loaded, err := manifest.Load(dir, "")
		if err != nil {
			t.Fatal(err)
		}
		config := loaded.Config
		if !config.Project.Native || !config.Frontend.Disabled {
			t.Errorf("native=%v frontend disabled=%v", config.Project.Native, config.Frontend.Disabled)
		}
		if config.Project.Icon != manifest.NativeIcon || config.Package.Darwin.DMG.Background != manifest.NativeBackground {
			t.Errorf("icon %q, background %q", config.Project.Icon, config.Package.Darwin.DMG.Background)
		}
		for _, picture := range []string{manifest.NativeIcon, manifest.NativeBackground} {
			if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(picture))); err != nil {
				t.Errorf("the manifest names a picture the project lacks: %v", err)
			}
		}
		if !slices.Equal(config.Package.Darwin.Formats, []string{"dmg"}) || !slices.Equal(config.Package.Windows.Formats, []string{"nsis"}) || !slices.Equal(config.Package.Linux.Formats, []string{"deb", "rpm", "archlinux", "appimage"}) {
			t.Errorf("formats: %+v", config.Package)
		}
		for _, stale := range []string{"Taskfile.yml", "build/Taskfile.yml", "build/config.yml"} {
			if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(stale))); err == nil {
				t.Errorf("a Wake project has no %s: Wake would ignore it", stale)
			}
		}
	}
}

// legacyViewsTaskfile is the Taskfile that native projects were made with, before they
// were Wake projects. Those projects still run it, so it still has to work.
var legacyViewsTaskfile = filepath.Join("..", "fluidui", "constructor", "testdata", "legacy-views-Taskfile.tmpl.yml")

// dryRunPackage prints what `wails3 package` runs for a generated fluid-views project.
func dryRunPackage(t *testing.T, goos, hasMakensis string, edit func(string) string) string {
	t.Helper()
	return dryRunTask(t, "package", goos, hasMakensis, edit)
}

func dryRunTask(t *testing.T, name, goos, hasMakensis string, edit func(string) string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the wails3 stand-in is a shell script")
	}
	// Dynamic variables call wails3, so give them one that answers `tool has`.
	tools := t.TempDir()
	stand := "#!/bin/sh\nif [ \"$2\" = package-formats ]; then printf %s \"$FAKE_WAILS3_FORMATS\"; else printf %s \"$FAKE_WAILS3_HAS\"; fi\n"
	if err := os.WriteFile(filepath.Join(tools, "wails3"), []byte(stand), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, set := os.LookupEnv("FAKE_WAILS3_FORMATS"); !set {
		t.Setenv("FAKE_WAILS3_FORMATS", strings.Join(packageFormats, " "))
	}
	t.Setenv("PATH", tools+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_WAILS3_HAS", hasMakensis)

	dir := t.TempDir()
	if err := GenerateBuildAssets(&BuildAssetsOptions{Dir: filepath.Join(dir, "build"), Name: "hello", Native: true, Silent: true}); err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(legacyViewsTaskfile)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := template.New("Taskfile").Parse(string(source))
	if err != nil {
		t.Fatal(err)
	}
	var rendered strings.Builder
	if err = parsed.Execute(&rendered, map[string]string{"BinaryName": "hello"}); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "Taskfile.yml"), []byte(edit(rendered.String())), 0o644); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	executor := task.Executor{Dir: dir, Dry: true, DisableVersionCheck: true, Stdin: strings.NewReader(""), Stdout: &output, Stderr: &output}
	if err = executor.Setup(); err != nil {
		t.Fatal(err)
	}
	call := &ast.Call{Task: name, Vars: &ast.Vars{}}
	// purego keeps the host out of it: every target builds natively, with no Docker check.
	// That is a build without cgo, whatever CGO_ENABLED the test run has.
	for name, value := range map[string]string{"GOOS": goos, "ARCH": "amd64", "EXTRA_TAGS": "purego", "CGO_ENABLED": "0"} {
		call.Vars.Set(name, ast.Var{Value: value})
		executor.Taskfile.Vars.Set(name, ast.Var{Value: value})
	}
	if err = executor.RunTask(context.Background(), call); err != nil {
		t.Fatalf("%v\n%s", err, output.String())
	}
	return output.String()
}

// The README says Package writes the file Build does. On Windows that takes the same
// task, for the icon, the manifest and no console. Web projects have their own Taskfile.
func TestFluidUIViewsBuildIsWhatPackagingBuilds(t *testing.T) {
	unchanged := func(taskfile string) string { return taskfile }
	windows := dryRunTask(t, "build", "windows", "false", unchanged)
	for _, want := range []string{"wails3 generate syso", "-H windowsgui", "-tags production", `-o "bin/hello.exe"`, "-windowsfilename windows/icon.ico"} {
		if !strings.Contains(windows, want) {
			t.Errorf("the Windows build is missing %q:\n%s", want, windows)
		}
	}
	if strings.Contains(windows, "darwin/icons.icns") {
		t.Errorf("building for Windows writes the Mac's icons:\n%s", windows)
	}
	macOS := dryRunTask(t, "build", "darwin", "false", unchanged)
	if want := `go build -tags production,purego -trimpath -buildvcs=false -ldflags="-w -s" -o bin/hello`; !strings.Contains(macOS, want) {
		t.Errorf("the macOS build is missing %q:\n%s", want, macOS)
	}
	if strings.Contains(macOS, "generate syso") {
		t.Errorf("the macOS build makes Windows resources:\n%s", macOS)
	}
	if plan := dryRunTask(t, "package", "darwin", "false", unchanged); strings.Contains(plan, "windows/icon.ico\n") || !strings.Contains(plan, "-macfilename darwin/icons.icns") {
		t.Errorf("packaging for macOS should write its own icons only:\n%s", plan)
	}
}

// dryRunTask passes EXTRA_TAGS=purego, so these are tags reaching go build.
func TestFluidUIViewsPassBuildTags(t *testing.T) {
	unchanged := func(taskfile string) string { return taskfile }
	build := dryRunTask(t, "build", "darwin", "false", unchanged)
	if want := "go build -tags production,purego "; !strings.Contains(build, want) {
		t.Errorf("the build is missing %q:\n%s", want, build)
	}
	prepare := dryRunTask(t, "prepare", "darwin", "false", unchanged)
	if want := "go build -tags purego -o bin/hello-dev"; !strings.Contains(prepare, want) {
		t.Errorf("the development build is missing %q:\n%s", want, prepare)
	}
	source, err := os.ReadFile(legacyViewsTaskfile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), "linux:create:appimage ARCH={{.ARCH | default ARCH}}{{if .EXTRA_TAGS}} EXTRA_TAGS={{.EXTRA_TAGS}}{{end}}") {
		t.Error("the AppImage step starts a new wails3, which would build without the tags")
	}
}

func TestFluidUIViewsRunClearsWhatARebuildMovedAside(t *testing.T) {
	source, err := os.ReadFile(legacyViewsTaskfile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), "-dev.exe~") {
		t.Fatal("go build leaves x-dev.exe~ beside a running program on Windows, and run should clear it")
	}
}

func TestFluidUIViewsPackagePlans(t *testing.T) {
	unchanged := func(taskfile string) string { return taskfile }
	linuxAppImageStep := "No AppImage, as those can only be built on Linux."
	if runtime.GOOS == "linux" {
		linuxAppImageStep = "wails3 task linux:create:appimage ARCH=amd64"
	}
	// A disk image is made only on a Mac: create:dmg runs on darwin alone, whatever
	// GOOS the plan is for.
	macDiskImage := []string{"Packaged bin/hello.dmg"}
	if runtime.GOOS == "darwin" {
		macDiskImage = append(macDiskImage, "--format dmg")
	}
	for _, tt := range []struct {
		name        string
		goos        string
		hasMakensis string
		want        []string
		reject      []string
	}{
		{name: "macOS", goos: "darwin", hasMakensis: "false", want: append([]string{"wails3 update build-assets", "wails3 edit sync", "-tags production", "cp build/darwin/Info.plist", "Packaged bin/hello.app", "build/darwin/icons.icns"}, macDiskImage...)},
		{name: "Windows installer", goos: "windows", hasMakensis: "true", want: []string{"wails3 generate syso", "-tags production", "makensis -DWAILS_SKIP_WEBVIEW2", "Packaged the installer"}, reject: []string{"generate webview2bootstrapper"}},
		{name: "Windows without NSIS", goos: "windows", hasMakensis: "false", want: []string{"wails3 generate syso", "-tags production", "makensis not found", "winget install NSIS.NSIS"}, reject: []string{"makensis -D"}},
		{name: "Linux", goos: "linux", hasMakensis: "false", want: []string{"-tags production", "-format deb", "-format rpm", "-format archlinux", linuxAppImageStep}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			output := dryRunPackage(t, tt.goos, tt.hasMakensis, unchanged)
			for _, want := range tt.want {
				if !strings.Contains(output, want) {
					t.Errorf("plan is missing %q:\n%s", want, output)
				}
			}
			for _, reject := range append(tt.reject, "npm", "generate bindings") {
				if strings.Contains(output, reject) {
					t.Errorf("plan contains %q:\n%s", reject, output)
				}
			}
		})
	}
}

// Constructor's Pipeline panel knows the template's tasks by name, and a step that no
// longer matches would sit waiting while its work was done.
func TestPipelineStepsAreTasksThePackagePlanRuns(t *testing.T) {
	for _, goos := range []string{"darwin", "windows", "linux"} {
		t.Run(goos, func(t *testing.T) {
			output := dryRunPackage(t, goos, "true", func(taskfile string) string { return taskfile })
			var ran []string
			for _, line := range strings.Split(output, "\n") {
				if name, ok := strings.CutPrefix(line, "task: ["); ok {
					if name, _, ok := strings.Cut(name, "]"); ok {
						ran = append(ran, name)
					}
				}
			}
			for step, tasks := range constructor.PackagePipelineTasks(goos, packageFormats) {
				found := slices.ContainsFunc(tasks, func(task string) bool {
					return slices.ContainsFunc(ran, func(name string) bool { return name == task || strings.HasSuffix(name, ":"+task) })
				})
				// An AppImage is only made on Linux, and only outside a dry run's wrapper.
				// Signing and a disk image are only made on a Mac, whatever the plan is for.
				onlyOnAMac := goos == "darwin" && runtime.GOOS != "darwin" && (step == "sign" || step == "dmg")
				if !found && step != "appimage" && !onlyOnAMac {
					t.Errorf("step %s matches nothing in %v", step, ran)
				}
			}
		})
	}
}

// What build/config.yml leaves out is not made, and what it is made from still is.
func TestPackageMakesOnlyTheChosenFormats(t *testing.T) {
	for _, tt := range []struct {
		name, goos, formats string
		want, reject        []string
	}{
		{name: "macOS without a disk image", goos: "darwin", formats: "deb", want: []string{"Packaged bin/hello.app"}, reject: []string{"--format dmg"}},
		{name: "Windows without an installer", goos: "windows", formats: "dmg", want: []string{"-tags production", "Packaged bin/hello.exe"}, reject: []string{"makensis"}},
		{name: "Linux with some", goos: "linux", formats: "rpm appimage", want: []string{"-format rpm"}, reject: []string{"-format deb", "-format archlinux"}},
		{name: "Linux with none", goos: "linux", formats: "", want: []string{"-tags production", "Packaged hello in bin"}, reject: []string{"-format ", "AppImage"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("FAKE_WAILS3_FORMATS", tt.formats)
			output := dryRunPackage(t, tt.goos, "true", func(taskfile string) string { return taskfile })
			for _, want := range tt.want {
				if !strings.Contains(output, want) {
					t.Errorf("plan is missing %q:\n%s", want, output)
				}
			}
			for _, reject := range tt.reject {
				if strings.Contains(output, reject) {
					t.Errorf("plan contains %q:\n%s", reject, output)
				}
			}
		})
	}
}

func TestPackageFormatsReadsTheConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yml")
	if got, err := chosenPackageFormats(path); err != nil || !slices.Equal(got, packageFormats) {
		t.Fatalf("without a file: %v, %v", got, err)
	}
	for text, want := range map[string][]string{
		"info:\n  version: 1\n":                     packageFormats,
		"package:\n  formats: \"dmg rpm\" # note\n": {"dmg", "rpm"},
		"package:\n  formats: \"\"\n":               {},
	} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if got, err := chosenPackageFormats(path); err != nil || !slices.Equal(got, want) {
			t.Errorf("%q: %v, %v", text, got, err)
		}
	}
	if err := os.WriteFile(path, []byte("package:\n  formats: \"msi\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := chosenPackageFormats(path); err == nil || !strings.Contains(err.Error(), `"msi"`) {
		t.Fatalf("an unknown format was accepted: %v", err)
	}
}

// One picture is the icon everywhere, so nothing in a new project can overrule it.
func TestNativeProjectsHaveNoStockMacIcon(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "build")
	if err := GenerateBuildAssets(&BuildAssetsOptions{Dir: dir, Name: "hello", Native: true, Silent: true}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"appicon.icon", filepath.Join("darwin", "Assets.car")} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("%s is there: %v", name, err)
		}
	}
	plist, err := os.ReadFile(filepath.Join(dir, "darwin", "Info.plist"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(plist), "CFBundleIconName") {
		t.Error("Info.plist names an icon in an Assets.car that does not exist")
	}
}

func TestIconsComeFromThePictureWithoutAnIconFile(t *testing.T) {
	dir := t.TempDir()
	source, err := os.ReadFile(filepath.Join("build_assets", "appicon.png"))
	if err != nil {
		t.Fatal(err)
	}
	input, icns := filepath.Join(dir, "appicon.png"), filepath.Join(dir, "icons.icns")
	if err := os.WriteFile(input, source, 0o644); err != nil {
		t.Fatal(err)
	}
	// A FluidUI project: a web project keeps upstream's need for the .icon file.
	t.Chdir(dir)
	if err := os.MkdirAll("build", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(defaultProjectConfig, []byte("native: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err = GenerateIcons(&IconsOptions{Input: input, MacFilename: icns, IconComposerInput: filepath.Join(dir, "appicon.icon"), MacAssetDir: dir, Sizes: "16"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(icns); err != nil {
		t.Fatal(err)
	}
}

// The Windows Taskfile is shared with web projects, which do not set WEBVIEW2.
func TestWindowsInstallerKeepsWebView2ByDefault(t *testing.T) {
	output := dryRunPackage(t, "windows", "true", func(taskfile string) string {
		lines := strings.Split(taskfile, "\n")
		kept := lines[:0]
		for _, line := range lines {
			if !strings.HasPrefix(line, "  WEBVIEW2:") {
				kept = append(kept, line)
			}
		}
		return strings.Join(kept, "\n")
	})
	if !strings.Contains(output, "generate webview2bootstrapper") || strings.Contains(output, "WAILS_SKIP_WEBVIEW2") {
		t.Fatalf("WebView2 was left out:\n%s", output)
	}
}
