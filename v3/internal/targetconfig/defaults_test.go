package targetconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/defaults"
	"github.com/wailsapp/wails/v3/internal/deploytargets"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
)

func load(t *testing.T, packages string) manifest.Config {
	t.Helper()
	root := t.TempDir()
	body := "version: 3\nproject:\n  name: notes\n  product_name: Notes\n  identifier: com.example.notes\n  version: 1.0.0\n" + packages
	if err := os.WriteFile(filepath.Join(root, "main.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, manifest.Filename), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := manifest.Load(root, "")
	if err != nil {
		t.Fatal(err)
	}
	return loaded.Config
}

func TestEveryDefaultHasSomewhereToGoAndEverySetterAField(t *testing.T) {
	seen := map[string]bool{}
	for _, field := range deploytargets.AllFields() {
		if seen[field.ID] {
			t.Errorf("%s is listed twice", field.ID)
		}
		seen[field.ID] = true
		if len(field.Global) > 0 && !field.Signing && setters[field.ID] == nil {
			t.Errorf("%s can be saved as a default, which nothing applies", field.ID)
		}
	}
	for id := range setters {
		field, known := deploytargets.Find(id)
		if !known || len(field.Global) == 0 {
			t.Errorf("%s is not a default that can be saved", id)
		}
	}
}

func TestADefaultFillsWhatTheProjectLeavesOut(t *testing.T) {
	global := defaults.GlobalDefaults{Author: defaults.AuthorDefaults{Company: "Analytical"}, Targets: defaults.TargetDefaults{
		"nsis":     {"install_scope": "user", "language": "Welsh", "shortcuts": "none", "compression": "lzma", "defines": map[string]any{"CHANNEL": "beta"}},
		"linux":    {"maintainer": "Ada <ada@example.com>"},
		"deb":      {"dependencies": []any{"libgtk-3-0"}},
		"dmg":      {"window_width": 640},
		"appimage": {"checksum": true, "categories": []any{"Office"}},
	}}
	config, err := Apply(load(t, ""), global, "/config/defaults.yaml")
	if err != nil {
		t.Fatal(err)
	}
	installer := config.Package.Windows.NSIS
	if installer.InstallScope != "user" || installer.Language != "Welsh" || installer.Shortcuts != "none" || installer.Compression != "lzma" || installer.Defines["CHANNEL"] != "beta" {
		t.Fatalf("installer is %+v", installer)
	}
	linux := config.Package.Linux
	if linux.Deb.Maintainer != "Ada <ada@example.com>" || linux.RPM.Maintainer != linux.Deb.Maintainer || linux.ArchLinux.Maintainer != linux.Deb.Maintainer || len(linux.Deb.Dependencies) != 1 || !linux.AppImage.Checksum {
		t.Fatalf("linux is %+v", linux)
	}
	if config.Package.Darwin.DMG.WindowWidth != 640 || config.Project.CompanyName != "Analytical" {
		t.Fatalf("config is %+v %+v", config.Package.Darwin.DMG, config.Project)
	}
	if origin := config.Origins[`packages["nsis"].language`]; origin.Kind != manifest.OriginGlobal || origin.Range.Filename != "/config/defaults.yaml" {
		t.Fatalf("origin is %+v", origin)
	}
}

func TestAProjectValueWinsEvenWhenItIsEmptyOrFalse(t *testing.T) {
	config := load(t, `project_extra: 0
`[:0]+`packages:
  nsis:
    language: French
  appimage:
    checksum: false
  deb:
    dependencies: []
    maintainer: Bob
  dmg:
    window_width: 900
`)
	global := defaults.GlobalDefaults{Targets: defaults.TargetDefaults{
		"nsis":     {"language": "Welsh", "install_scope": "user"},
		"appimage": {"checksum": true},
		"deb":      {"dependencies": []any{"libgtk-3-0"}},
		"linux":    {"maintainer": "Ada"},
		"dmg":      {"window_width": 640},
	}}
	applied, err := Apply(config, global, "/config/defaults.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if applied.Package.Windows.NSIS.Language != "French" || applied.Package.Windows.NSIS.InstallScope != "user" {
		t.Fatalf("installer is %+v", applied.Package.Windows.NSIS)
	}
	if applied.Package.Linux.AppImage.Checksum {
		t.Fatal("the project said no checksum")
	}
	deb := applied.Package.Linux.Deb
	if deb.Dependencies == nil || len(deb.Dependencies) != 0 || deb.Maintainer != "Bob" {
		t.Fatalf("deb is %+v", deb)
	}
	if applied.Package.Linux.RPM.Maintainer != "Ada" {
		t.Fatalf("rpm is %+v", applied.Package.Linux.RPM)
	}
	if applied.Package.Darwin.DMG.WindowWidth != 900 {
		t.Fatalf("dmg is %+v", applied.Package.Darwin.DMG)
	}
	if config.Package.Windows.NSIS.InstallScope != "" {
		t.Fatal("what was loaded changed")
	}
	if _, global := config.Origins[`packages["nsis"].install_scope`]; global {
		t.Fatal("the loaded origins changed")
	}
}

func TestAProjectPlatformValueAndCompanyWinToo(t *testing.T) {
	config := load(t, "darwin:\n  minimum_version: \"13.0\"\n")
	config.Project.CompanyName = ""
	global := defaults.GlobalDefaults{Author: defaults.AuthorDefaults{Company: "Analytical"}, Targets: defaults.TargetDefaults{"darwin": {"minimum_version": "11.0"}, "android": {"minimum_sdk": 26}}}
	applied, err := Apply(config, global, "/config/defaults.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if applied.Targets.Darwin.MinimumVersion != "13.0" || applied.Targets.Android.MinimumSDK != 26 || applied.Project.CompanyName != "Analytical" {
		t.Fatalf("applied %+v", applied.Targets.Darwin)
	}
	withCompany := load(t, "")
	withCompany.Project.CompanyName = "Mine"
	withCompany.Origins["project.company"] = manifest.Origin{Kind: manifest.OriginManifest}
	applied, err = Apply(withCompany, global, "/config/defaults.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if applied.Project.CompanyName != "Mine" {
		t.Fatalf("company is %q", applied.Project.CompanyName)
	}
}

func TestAProjectWithNoDefaultsIsLeftAlone(t *testing.T) {
	config := load(t, "")
	applied, err := Apply(config, defaults.Default(), "/config/defaults.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if applied.Package.Windows.NSIS.Language != "" || applied.Project.CompanyName != "" {
		t.Fatalf("applied %+v", applied.Package.Windows.NSIS)
	}
}

func TestAPathInTheDefaultsIsTrustedAndFull(t *testing.T) {
	// A full path starts at a drive on Windows, so build these from the platform's own root.
	root, err := filepath.Abs("/")
	if err != nil {
		t.Fatal(err)
	}
	eula, back := filepath.Join(root, "legal", "eula.txt"), filepath.Join(root, "brand", "back.png")
	global := defaults.GlobalDefaults{Targets: defaults.TargetDefaults{"nsis": {"license": eula}, "dmg": {"background": back}}}
	applied, err := Apply(load(t, ""), global, "/config/defaults.yaml")
	if err != nil {
		t.Fatal(err)
	}
	format, err := manifest.ResolvePackageFormat(applied.Package, "windows", "nsis")
	if err != nil {
		t.Fatal(err)
	}
	if format.License != eula || len(format.GlobalPaths) != 1 {
		t.Fatalf("format is %+v", format)
	}
	format, err = manifest.ResolvePackageFormat(applied.Package, "darwin", "dmg")
	if err != nil {
		t.Fatal(err)
	}
	if format.Background != back || len(format.GlobalPaths) != 1 {
		t.Fatalf("format is %+v", format)
	}
	global.Targets["nsis"]["license"] = "eula.txt"
	if _, err := Apply(load(t, ""), global, "/config/defaults.yaml"); err == nil {
		t.Fatal("took a relative path, which would mean a different file in each project")
	}
}

func TestABrokenDefaultsFileDoesNotStopABuild(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path, err := defaults.GetDefaultsPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("targets: [\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	config := load(t, "")
	applied, err := ApplyDefaults(config)
	if err != nil {
		t.Fatal(err)
	}
	if applied.Package.Windows.NSIS.Language != config.Package.Windows.NSIS.Language {
		t.Fatalf("applied %+v", applied.Package.Windows.NSIS)
	}
}

func TestABadValueInTheDefaultsIsNamed(t *testing.T) {
	global := defaults.GlobalDefaults{Targets: defaults.TargetDefaults{"dmg": {"window_width": "wide"}}}
	_, err := Apply(load(t, ""), global, "/config/defaults.yaml")
	if err == nil || !strings.Contains(err.Error(), "targets.dmg.window_width") || !strings.Contains(err.Error(), "/config/defaults.yaml") {
		t.Fatalf("error is %v", err)
	}
}
