//go:build linux

package setupwizard

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/wake/manifest"
	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
)

var previewDir = regexp.MustCompile(`wails-init-preview-\d+`)

func requirementLines(list []DependencyStatus) string {
	var b strings.Builder
	for _, d := range list {
		fmt.Fprintf(&b, "  %s installed=%t %s | %s\n", d.Name, d.Installed, d.Status, d.Message)
	}
	return b.String()
}

func TestToolRequirementsGolden(t *testing.T) {
	_, home := hermetic(t)
	write(t, filepath.Join(home, "out", "app"), "x")
	spec := func(kind pipeline.NodeKind, label string, s pipeline.NodeSpec) pipeline.Node {
		return pipeline.Node{Kind: kind, Label: label, Spec: s}
	}
	compile := func(os_, arch string, edit func(*pipeline.CompileSpec)) pipeline.Node {
		s := pipeline.CompileSpec{TargetOS: os_, TargetArch: arch, CGOEnabled: "1"}
		if edit != nil {
			edit(&s)
		}
		return spec("", "compile "+os_+"/"+arch, s)
	}
	var out strings.Builder
	for _, c := range []struct {
		name, hostOS string
		available    string
		nodes        []pipeline.Node
	}{
		{"frontend and bindings", "linux", "go npm", []pipeline.Node{
			spec("", "install", pipeline.InstallSpec{Manager: "npm"}),
			spec("", "install custom", pipeline.InstallSpec{Manager: "npm", Arguments: []string{"yarn"}}),
			spec("", "frontend", pipeline.FrontendSpec{Manager: "npm"}),
			spec("", "frontend custom", pipeline.FrontendSpec{Arguments: []string{"pnpm"}}),
			spec("", "frontend none", pipeline.FrontendSpec{}),
			spec("", "bindings", pipeline.BindingsSpec{}),
		}},
		{"native linux", "linux", "go clang upx pkg-config", []pipeline.Node{
			compile("linux", "amd64", func(s *pipeline.CompileSpec) { s.UPXLevel = 1; s.Obfuscated = true }),
		}},
		{"native with CC, console", "linux", "go mycc", []pipeline.Node{
			compile("linux", "amd64", func(s *pipeline.CompileSpec) {
				s.Console = true
				s.Environment = map[string]string{"CC": "mycc -x"}
			}),
		}},
		{"windows host", "windows", "go gcc", []pipeline.Node{compile("windows", "amd64", nil)}},
		{"darwin host", "darwin", "go", []pipeline.Node{compile("darwin", "amd64", nil)}},
		{"container via podman", "linux", "go podman", []pipeline.Node{compile("darwin", "arm64", nil)}},
		{"container needed, nothing present", "linux", "", []pipeline.Node{compile("darwin", "arm64", nil)}},
		{"zig", "linux", "", []pipeline.Node{compile("linux", "arm64", func(s *pipeline.CompileSpec) { s.Toolchain = "zig" })}},
		{"unknown toolchain", "linux", "go", []pipeline.Node{compile("linux", "amd64", func(s *pipeline.CompileSpec) { s.Toolchain = "bogus" })}},
		{"android", "linux", "go docker", []pipeline.Node{compile("android", "arm64", nil)}},
		{"packaging", "linux", "nfpm", []pipeline.Node{
			spec(pipeline.AssembleApplication, "assemble ios", pipeline.PackageSpec{TargetOS: "ios"}),
			spec(pipeline.PackageArtifact, "package appimage", pipeline.PackageSpec{TargetOS: "linux", Format: "appimage"}),
			spec(pipeline.PackageArtifact, "package nsis", pipeline.PackageSpec{TargetOS: "windows", Format: "nsis"}),
			spec(pipeline.PackageArtifact, "package unknown", pipeline.PackageSpec{Format: "nope"}),
			spec("", "sign deb", pipeline.SignSpec{TargetOS: "linux", Format: "deb"}),
		}},
		{"prebuilt", "linux", "", []pipeline.Node{
			spec("", "present", pipeline.PrebuiltSpec{Source: "out/app"}),
			spec("", "absent", pipeline.PrebuiltSpec{Source: "out/none"}),
		}},
	} {
		plan := pipeline.Plan{Nodes: map[pipeline.NodeKey]pipeline.Node{}}
		for i, node := range c.nodes {
			plan.Nodes[pipeline.NodeKey(fmt.Sprintf("%02d", i))] = node
		}
		lookPath := func(name string) (string, error) {
			for _, tool := range strings.Fields(c.available) {
				if tool == name {
					return "/fake/" + name, nil
				}
			}
			return "", os.ErrNotExist
		}
		list, warnings := wakeToolRequirements(plan, home, c.hostOS, "amd64", lookPath)
		fmt.Fprintf(&out, "[%s]\n%s", c.name, requirementLines(list))
		for _, w := range warnings {
			fmt.Fprintf(&out, "  warning: %s\n", w)
		}
	}
	golden(t, "tool-requirements", out.String())
}

func TestSigningTools(t *testing.T) {
	var out strings.Builder
	for _, s := range []pipeline.SignSpec{
		{TargetOS: "darwin", Format: "dmg", Config: manifest.SigningPlatform{Notarize: true}},
		{TargetOS: "darwin", BundleSigned: true, Config: manifest.SigningPlatform{Identity: "-"}},
		{TargetOS: "darwin", Config: manifest.SigningPlatform{Certificate: "c", Notarize: true, NotarizationKey: "k"}},
		{TargetOS: "windows"}, {TargetOS: "windows", Config: manifest.SigningPlatform{Certificate: "c"}},
		{TargetOS: "ios"}, {TargetOS: "android", Format: "apk"}, {TargetOS: "android", Format: "aab"},
		{TargetOS: "linux", Format: "deb"}, {TargetOS: "linux", Format: "rpm"}, {TargetOS: "linux", Format: "archlinux"},
		{TargetOS: "linux", Format: "deb", Config: manifest.SigningPlatform{Certificate: "key.asc"}}, {TargetOS: "plan9"},
	} {
		fmt.Fprintf(&out, "%s %s cert=%q -> %q\n", s.TargetOS, s.Format, s.Config.Certificate, wakeSigningTools(s))
	}
	golden(t, "signing-tools", out.String())
	var signing manifest.Signing
	signing.Windows.Credential, signing.Darwin.Credential, signing.Linux.Credential, signing.IOS.Credential, signing.Android.Credential = "w", "d", "l", "i", "a"
	if got := fmt.Sprint(wakeCredentialNames(signing)); got != "[w d l i a]" {
		t.Errorf("names = %s", got)
	}
	var platforms []string
	for _, p := range []string{"windows", "darwin", "linux", "ios", "android"} {
		platforms = append(platforms, wakeSigningPlatform(signing, p).Credential)
	}
	if got := strings.Join(platforms, ""); got != "wdlia" {
		t.Errorf("platforms = %s", got)
	}
}

func TestAndroidAndLinuxSDKRequirements(t *testing.T) {
	bin, home := hermetic(t)
	var out strings.Builder
	out.WriteString(requirementLines(wakeAndroidSDKRequirements()))
	if err := os.MkdirAll(filepath.Join(home, "sdk", "ndk", "26"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ANDROID_SDK_ROOT", filepath.Join(home, "sdk"))
	out.WriteString(requirementLines(wakeAndroidSDKRequirements()))
	stub(t, bin, "pkg-config", `case "$2" in gtk4) exit 0;; *) exit 1;; esac`)
	node := func(tags ...string) pipeline.Node {
		return pipeline.Node{Spec: pipeline.CompileSpec{TargetOS: "linux", TargetArch: "amd64", CGOEnabled: "1", Tags: tags}}
	}
	for _, n := range []pipeline.Node{node(), node("gtk3"), {Spec: pipeline.CompileSpec{TargetOS: "windows"}}} {
		plan := pipeline.Plan{Nodes: map[pipeline.NodeKey]pipeline.Node{"a": n, "b": n}}
		got := wakeLinuxSDKRequirements(t.Context(), plan)
		out.WriteString("---\n" + requirementLines(got))
	}
	golden(t, "sdk-requirements", out.String())
	loads := pipeline.Plan{Nodes: map[pipeline.NodeKey]pipeline.Node{"a": node("fluidui")}}
	if got := wakeLinuxSDKRequirements(t.Context(), loads); len(got) != 0 {
		t.Errorf("a program that loads GTK needs %v to be compiled", got)
	}
}

func TestWakeRequirementsHandlerGolden(t *testing.T) {
	_, home := hermetic(t)
	t.Setenv("WAILS_EXP_USE_WAKE", "")
	data := InitData{ProjectName: "probe", TemplateName: "vanilla", ProductName: "Probe", ProductIdentifier: "org.example.probe", ProductVersion: "1.0.0", BaseDir: home}
	var out strings.Builder
	for _, c := range []struct {
		name string
		edit func(*WakeSetupConfig)
	}{
		{"windows purego", func(*WakeSetupConfig) {}},
		{"prebuilt linux", func(c *WakeSetupConfig) {
			c.Backend, c.Prebuilt, c.Targets = "cgo", true, []WakeSetupTarget{{OS: "linux", Arch: "amd64", Formats: []string{"deb"}}}
		}},
		{"signed linux", func(c *WakeSetupConfig) {
			c.Backend, c.Sign, c.Targets = "cgo", true, []WakeSetupTarget{{OS: "linux", Arch: "amd64", Formats: []string{"rpm"}}}
		}},
		{"invalid", func(c *WakeSetupConfig) { c.Backend = "x" }},
	} {
		config := WakeSetupConfig{ApplicationType: "gui", Backend: "purego", ExperimentalPureGo: true, Targets: []WakeSetupTarget{{OS: "windows", Arch: "amd64", Formats: []string{"msix"}}}, Project: initProjectState(data)}
		c.edit(&config)
		response := call(t, NewInitWizard(data), "POST", "/api/wake/setup/requirements", asJSON(t, config))
		body := previewDir.ReplaceAllString(describe(t, response, home, os.Getenv("TMPDIR")), "wails-init-preview-N")
		fmt.Fprintf(&out, "[%s]\n%s", c.name, body)
	}
	response := call(t, NewInitWizard(data), "GET", "/api/wake/setup/requirements", "")
	out.WriteString(describe(t, response))
	response = call(t, NewInitWizard(data), "POST", "/api/wake/setup/requirements", "{} {}")
	out.WriteString(describe(t, response))
	golden(t, "wake-requirements", out.String())
}

func TestPrepareWakeSetupErrorsGolden(t *testing.T) {
	data := InitData{ProjectName: "probe", ProductName: "Probe", ProductIdentifier: "id", ProductVersion: "1"}
	var out strings.Builder
	for _, c := range []struct {
		name string
		edit func(*WakeSetupConfig)
	}{
		{"backend", func(c *WakeSetupConfig) { c.Backend = "" }},
		{"purego opt in", func(c *WakeSetupConfig) { c.Backend = "purego" }},
		{"no targets", func(c *WakeSetupConfig) { c.Targets = nil }},
		{"no project", func(c *WakeSetupConfig) { c.Project = nil }},
		{"incomplete project", func(c *WakeSetupConfig) { c.Project = &ProjectConfigState{} }},
		{"target", func(c *WakeSetupConfig) { c.Targets[0].OS = "plan9" }},
		{"mobile prebuilt", func(c *WakeSetupConfig) { c.Targets[0].OS, c.Prebuilt = "android", true }},
		{"format", func(c *WakeSetupConfig) { c.Targets[0].Formats = []string{"msix"} }},
		{"linux signing without package", func(c *WakeSetupConfig) { c.Sign = true }},
		{"linux signing appimage", func(c *WakeSetupConfig) { c.Sign, c.Targets[0].Formats = true, []string{"appimage"} }},
	} {
		config := WakeSetupConfig{ApplicationType: "gui", Backend: "cgo", Targets: []WakeSetupTarget{{OS: "linux", Arch: "amd64"}}, Project: initProjectState(data)}
		c.edit(&config)
		_, _, _, _, err := prepareWakeSetupAt(config, t.TempDir(), nil)
		fmt.Fprintf(&out, "%s: %v\n", c.name, err)
	}
	golden(t, "wake-setup-errors", out.String())
}

func TestProjectStateGolden(t *testing.T) {
	var out strings.Builder
	for _, c := range []struct {
		state    ProjectConfigState
		existing manifest.Project
	}{
		{ProjectConfigState{}, manifest.Project{}},
		{ProjectConfigState{Info: ProjectMetadataState{ProductName: "My App!", ProductIdentifier: "i", Version: "1"}}, manifest.Project{}},
		{ProjectConfigState{Info: ProjectMetadataState{ProjectName: "a b", ProductName: "p", ProductIdentifier: "i", Version: "1"}, Bindings: &BindingState{Interfaces: true}}, manifest.Project{Name: "old"}},
		{ProjectConfigState{Info: ProjectMetadataState{ProductName: "p", ProductIdentifier: "i", Version: "1"}, Bindings: &BindingState{TypeScript: true, Interfaces: true}}, manifest.Project{Name: "old"}},
	} {
		got, err := c.state.ManifestState(c.existing)
		fmt.Fprintf(&out, "%q ts=%t interfaces=%t err=%v\n", got.Project.Name, got.TypeScript, got.Interfaces, err)
	}
	project := manifest.Project{Name: "n", CompanyName: "c", ProductName: "p", Identifier: "i", Description: "d", Copyright: "r", Comments: "m", Version: "v"}
	var config manifest.Config
	config.Project = project
	config.Frontend.Bindings.TypeScript = true
	out.WriteString(asJSON(t, projectConfigStateFromConfig(config)))
	golden(t, "project-state", out.String())
}

func TestInitHandlerAndApplyErrors(t *testing.T) {
	_, home := hermetic(t)
	if got := call(t, New(), "GET", "/api/init/create", ""); got.Code != 405 {
		t.Errorf("GET = %d", got.Code)
	}
	if got := call(t, New(), "POST", "/api/init/create", "{}"); !strings.Contains(got.Body.String(), "not in init mode") {
		t.Errorf("setup mode = %s", got.Body.String())
	}
	w := NewInitWizard(InitData{Templates: []InitTemplate{{Name: "known"}}})
	for body, want := range map[string]int{`{`: 400, `{} {}`: 400, `{"templateName":"x"}`: 400, `{"templateName":"known"}`: 200} {
		if got := call(t, w, "POST", "/api/init/create", body); got.Code != want {
			t.Errorf("%s = %d %s", body, got.Code, got.Body.String())
		}
	}
	w.origin = "http://127.0.0.1:1"
	if initProjectState(InitData{TemplateName: "x-js"}).Bindings.TypeScript || initProjectState(InitData{TemplateName: "x", Templates: []InitTemplate{{Name: "x"}}}).Bindings.TypeScript {
		t.Error("typescript detection changed")
	}

	t.Setenv("WAILS_EXP_USE_WAKE", "")
	data := InitData{ProjectName: "probe", BaseDir: home}
	w = NewInitWizard(data)
	if got := call(t, w, "POST", "/api/init/create", `{"projectName":"probe"}`); got.Code != 400 {
		t.Errorf("missing wake = %d", got.Code)
	}
	for name, c := range map[string]struct {
		w      *Wizard
		config WakeSetupConfig
	}{
		"Wake choices are available only during project creation": {New(), WakeSetupConfig{}},
		"project metadata is required":                            {w, WakeSetupConfig{}},
	} {
		if _, _, _, _, err := c.w.prepareInitWake(c.config); err == nil || err.Error() != name {
			t.Errorf("err = %v, want %s", err, name)
		}
	}
	good := WakeSetupConfig{ApplicationType: "gui"}
	if err := ApplyWakeInit(filepath.Join(home, "none"), good); err == nil || !strings.HasPrefix(err.Error(), "load newly created project") {
		t.Errorf("err = %v", err)
	}
	if err := ApplyWakeInit(home, WakeSetupConfig{}); err == nil || err.Error() != "new project templates require a GUI source build" {
		t.Errorf("err = %v", err)
	}
	root := filepath.Join(home, "probe")
	if err := os.MkdirAll(filepath.Join(root, "child"), 0o755); err != nil {
		t.Fatal(err)
	}
	state, err := initProjectState(InitData{ProjectName: "probe", ProductName: "p", ProductIdentifier: "i", ProductVersion: "1"}).ManifestState(manifest.Project{})
	if err != nil {
		t.Fatal(err)
	}
	if err := manifest.WriteInitial(root, state); err != nil {
		t.Fatal(err)
	}
	if err := ApplyWakeInit(filepath.Join(root, "child"), good); err == nil {
		t.Error("expected a manifest owned by a parent to be rejected")
	} else {
		t.Log(err)
	}
	if err := ApplyWakeInit(root, good); err == nil || err.Error() != "backend must be cgo or purego" {
		t.Errorf("err = %v", err)
	}
	os.Unsetenv("WAILS_EXP_USE_WAKE")
	if err := ApplyWakeInit(root, good); err == nil {
		t.Error("expected flag error")
	}
}
