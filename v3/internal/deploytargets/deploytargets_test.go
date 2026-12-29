package deploytargets

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/wailsapp/wails/v3/internal/defaults"
)

// fakeHost is a computer with these tools on it. outputs answers commands, by the
// command line, and a command with no answer fails.
func fakeHost(system string, tools []string, outputs map[string]string) Host {
	return Host{
		OS: system,
		LookPath: func(name string) (string, error) {
			for _, tool := range tools {
				if tool == name {
					return "/fake/" + name, nil
				}
			}
			return "", errors.New("not found")
		},
		Output: func(name string, args ...string) (string, error) {
			line := strings.TrimPrefix(name, "/fake/") + " " + strings.Join(args, " ")
			if output, ok := outputs[strings.TrimSpace(line)]; ok {
				return output, nil
			}
			return "", errors.New("failed")
		},
		Getenv:     func(string) string { return "" },
		IsDir:      func(string) bool { return false },
		Glob:       func(string) ([]string, error) { return nil, nil },
		NSISFolder: func() string { return "" },
	}
}

func check(host Host) Report {
	report := Report{}
	var lock sync.Mutex
	Check(host, func(status Status) {
		lock.Lock()
		defer lock.Unlock()
		report[status.ID] = status
	})
	return report
}

func TestEveryToolIsAnsweredForSoNothingWaits(t *testing.T) {
	for _, system := range []string{"darwin", "windows", "linux"} {
		report := check(fakeHost(system, nil, nil))
		for _, tool := range Tools() {
			if _, known := report[tool.ID]; !known {
				t.Errorf("%s on %s was never reported", tool.ID, system)
			}
		}
	}
}

func TestEveryToolSaysHowToGetItWhereItApplies(t *testing.T) {
	for _, tool := range Tools() {
		if tool.ID == hostMac || tool.ID == hostLinux {
			continue
		}
		for _, system := range []string{"darwin", "windows", "linux"} {
			if tool.Applies(system) && len(tool.Install[system]) == 0 {
				t.Errorf("%s has no way to install it on %s", tool.ID, system)
			}
		}
	}
}

func TestToolsAreFoundWithTheirVersions(t *testing.T) {
	report := check(fakeHost("darwin", []string{"go", "makensis", "codesign", "zig"}, map[string]string{
		"go version":        "go version go1.26 darwin/arm64",
		"makensis -VERSION": "v3.13",
		"xcode-select -p":   "/Library/Developer/CommandLineTools",
		"zig version":       "0.14.0",
	}))
	for id, want := range map[string]string{toolGo: "go version go1.26 darwin/arm64", toolNSIS: "v3.13", toolXcodeCLI: "/Library/Developer/CommandLineTools", toolZig: "0.14.0"} {
		if status := report[id]; !status.Found || status.Detail != want {
			t.Errorf("%s is %+v, want %q", id, status, want)
		}
	}
	if !report.Lacks(toolDocker) || !report.Lacks(toolJava) || !report.Lacks(toolXcode) || !report.Lacks(hostLinux) {
		t.Fatalf("report is %+v", report)
	}
}

func TestNSISIsFoundOffPath(t *testing.T) {
	host := fakeHost("windows", nil, nil)
	host.NSISFolder = func() string { return `C:\Program Files (x86)\NSIS` }
	if status := check(host)[toolNSIS]; !status.Found || status.Detail == "" {
		t.Fatalf("status is %+v", status)
	}
}

func TestDockerThatIsNotRunningIsNoUse(t *testing.T) {
	report := check(fakeHost("darwin", []string{"docker"}, nil))
	if !report.Lacks(toolDocker) || !strings.Contains(report[toolDocker].Detail, "not running") || !report.Lacks(toolCross) {
		t.Fatalf("report is %+v", report)
	}
}

func TestTheCrossImageIsLookedForInTheRuntimeThatRuns(t *testing.T) {
	report := check(fakeHost("linux", []string{"podman"}, map[string]string{
		"podman version --format {{.Server.Version}}": "5.0",
		"podman image inspect wails-cross":            "[]",
	}))
	if report.Lacks(toolDocker) || report.Lacks(toolCross) || report[toolCross].Detail != "wails-cross" {
		t.Fatalf("report is %+v", report)
	}
}

func TestAndroidIsFoundThroughTheEnvironment(t *testing.T) {
	host := fakeHost("linux", nil, nil)
	host.Getenv = func(name string) string {
		if name == "ANDROID_HOME" {
			return "/sdk"
		}
		return ""
	}
	host.IsDir = func(path string) bool { return strings.HasPrefix(path, "/sdk") }
	host.Glob = func(string) ([]string, error) { return []string{"/sdk/ndk/27"}, nil }
	report := check(host)
	if report.Lacks(toolSDK) || report[toolNDK].Detail != "/sdk/ndk/27" {
		t.Fatalf("report is %+v", report)
	}
}

func TestAndroidsPlatformIsLookedForInTheSDK(t *testing.T) {
	host := fakeHost("linux", nil, nil)
	host.Getenv = func(name string) string {
		if name == "ANDROID_HOME" {
			return "/sdk"
		}
		return ""
	}
	host.IsDir = func(path string) bool { return path == "/sdk" }
	if report := check(host); report.Lacks(toolSDK) || !report.Lacks(toolPlatform) {
		t.Fatalf("report is %+v", report)
	}
	host.IsDir = func(path string) bool { return strings.HasPrefix(filepath.ToSlash(path), "/sdk") }
	if report := check(host); report.Lacks(toolPlatform) || report[toolPlatform].Detail != androidPlatform {
		t.Fatalf("report is %+v", report)
	}
}

// A Mac with no Java still has a java, which says so and fails.
func TestAJavaThatCannotRunIsNotJava(t *testing.T) {
	if report := check(fakeHost("darwin", []string{"java"}, nil)); !report.Lacks(toolJava) {
		t.Fatalf("report is %+v", report)
	}
	host := fakeHost("darwin", []string{"java"}, nil)
	host.Output = func(name string, _ ...string) (string, error) {
		if strings.HasSuffix(name, "java") {
			return "", nil // it answers on stderr
		}
		return "", errors.New("failed")
	}
	if report := check(host); report.Lacks(toolJava) || report[toolJava].Detail != "/fake/java" {
		t.Fatalf("report is %+v", report)
	}
}

func TestOnlyAnIdentityThatCanSignForAPhoneCounts(t *testing.T) {
	listing := func(names ...string) map[string]string {
		var lines []string
		for i, name := range names {
			lines = append(lines, fmt.Sprintf("  %d) 0123456789ABCDEF \"%s\"", i+1, name))
		}
		return map[string]string{"security find-identity -v -p codesigning": strings.Join(lines, "\n")}
	}
	if report := check(fakeHost("darwin", nil, listing("Developer ID Application: Ada (ABC)"))); !report.Lacks(toolIdentity) {
		t.Fatalf("report is %+v", report)
	}
	report := check(fakeHost("darwin", nil, listing("Developer ID Application: Ada (ABC)", "Apple Development: Ada (ABC)")))
	if report.Lacks(toolIdentity) || report[toolIdentity].Detail != "Apple Development: Ada (ABC)" {
		t.Fatalf("report is %+v", report)
	}
	if report := check(fakeHost("linux", nil, nil)); report.Lacks(toolIdentity) {
		t.Fatal("waiting on something that means nothing on Linux")
	}
}

// What cannot be automated has to be said, and an Android project has to be able to find
// its way to every piece.
func TestWhatAPhoneNeedsIsExplained(t *testing.T) {
	identity, _ := FindTool(toolIdentity)
	if len(identity.Install["darwin"]) == 0 || !strings.Contains(identity.Install["darwin"][0].Label, "Apple Developer account") {
		t.Fatalf("%+v", identity)
	}
	platform, _ := FindTool(toolPlatform)
	if !strings.Contains(platform.Install["darwin"][0].Command, androidPlatform) {
		t.Fatalf("%+v", platform)
	}
	if !strings.Contains(platform.Install["darwin"][1].Command, "--licenses") {
		t.Fatalf("%+v", platform)
	}
}

func TestNothingIsHeldAgainstATargetUntilItIsKnown(t *testing.T) {
	if missing := Needs(Report{}, "darwin", "nsis", Project{}); len(missing) != 0 {
		t.Fatalf("missing %+v before looking", missing)
	}
}

func TestWhatEachFormatNeeds(t *testing.T) {
	tools := func(host, format string, project Project) string {
		var ids []string
		for _, missing := range Needs(check(fakeHost(host, nil, nil)), host, format, project) {
			if missing.Tool != toolGo {
				ids = append(ids, missing.Tool)
			}
		}
		return strings.Join(ids, " ")
	}
	for _, tc := range []struct {
		host, format, want string
		project            Project
	}{
		{"darwin", "dmg", "", Project{}},
		{"darwin", "nsis", "", Project{}},
		{"linux", "nsis", "", Project{Native: true}},
		{"darwin", "nsis", "nsis", Project{NSIS: true}},
		{"darwin", "msix", "", Project{}},
		{"darwin", "deb", "docker", Project{}},
		{"linux", "deb", "", Project{}},
		{"linux", "dmg", "docker", Project{}},
		{"linux", "appimage", "", Project{}},
		{"darwin", "appimage", "docker linux", Project{}},
		{"darwin", "appimage", "docker", Project{RuntimeRoot: true}},
		{"darwin", "ipa", "xcode", Project{}},
		{"linux", "ipa", "mac", Project{}},
		{"linux", "ipa", "mac", Project{Native: true}},
		{"linux", "dmg", "docker", Project{Native: true}},
		{"windows", "dmg", "mac", Project{Native: true}},
		{"windows", "dmg", "mac", Project{}},
		{"darwin", "deb", "docker", Project{Native: true}},
		{"windows", "aab", "java android-sdk android-ndk", Project{}},
	} {
		if got := tools(tc.host, tc.format, tc.project); got != tc.want {
			t.Errorf("%s on %s needs %q, want %q", tc.format, tc.host, got, tc.want)
		}
	}
}

func TestLayersGoProjectThenDefaultsThenBuiltIn(t *testing.T) {
	field, _ := Find("nsis.language")
	none := defaults.GlobalDefaults{}
	mine := defaults.GlobalDefaults{Targets: defaults.TargetDefaults{"nsis": {"language": "Welsh"}}}
	if got := Resolve(field, "", false, none); got.Value != "English" || got.Source != FromBuiltIn {
		t.Fatalf("built in: %+v", got)
	}
	if got := Resolve(field, "", false, mine); got.Value != "Welsh" || got.Source != FromDefaults {
		t.Fatalf("defaults: %+v", got)
	}
	if got := Resolve(field, "French", true, mine); got.Value != "French" || got.Source != FromProject || got.Global != "Welsh" {
		t.Fatalf("project: %+v", got)
	}
	if got := Resolve(field, "", true, mine); got.Value != "" || got.Source != FromProject {
		t.Fatalf("set to nothing: %+v", got)
	}
}

func TestSigningIsReadFromWhereTheWizardKeepsIt(t *testing.T) {
	field, _ := Find("darwin.identity")
	global := defaults.GlobalDefaults{Signing: defaults.SigningDefaults{Darwin: defaults.DarwinSigningDefaults{Identity: "Developer ID Application: Ada"}}}
	if got := Resolve(field, "", false, global); got.Source != FromDefaults || got.Value != "Developer ID Application: Ada" {
		t.Fatalf("got %+v", got)
	}
}

func TestValuesGoBetweenFormsAndFiles(t *testing.T) {
	if value, err := ValueOf(Number, " 640 "); err != nil || value != 640 {
		t.Fatalf("number: %v %v", value, err)
	}
	if _, err := ValueOf(Number, "wide"); err == nil {
		t.Fatal("took a word for a number")
	}
	if value, _ := ValueOf(List, "a, b,,c "); len(value.([]string)) != 3 {
		t.Fatalf("list: %v", value)
	}
	if value, err := ValueOf(Pairs, "A=1\n\nB = two=2\n"); err != nil || value.(map[string]string)["B"] != "two=2" {
		t.Fatalf("pairs: %v %v", value, err)
	}
	if _, err := ValueOf(Pairs, "nothing here"); err == nil {
		t.Fatal("took a line without a name")
	}
	if got := TextOf(Pairs, map[string]any{"B": 2, "A": "1"}); got != "A=1\nB=2" {
		t.Fatalf("text: %q", got)
	}
	if got := TextOf(List, []any{"a", "b"}); got != "a, b" {
		t.Fatalf("text: %q", got)
	}
}

func TestNoSecretHasAField(t *testing.T) {
	for _, field := range AllFields() {
		for _, word := range []string{"password", "secret", "passphrase", "token"} {
			if strings.Contains(strings.ToLower(strings.Join(field.Global, ".")), word) || strings.Contains(strings.ToLower(field.ID), word) {
				t.Errorf("%s looks like a secret", field.ID)
			}
		}
	}
}
