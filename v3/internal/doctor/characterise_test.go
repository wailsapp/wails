//go:build linux

package doctor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/pterm/pterm"
	"github.com/wailsapp/wails/v3/internal/defaults"
	"github.com/wailsapp/wails/v3/internal/usernssandbox"
)

func dumpMap(m map[string]string, scrub string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		v := m[k]
		if scrub != "" {
			v = strings.ReplaceAll(v, scrub, "$TMP")
		}
		fmt.Fprintf(&b, "  %s = %q\n", k, v)
	}
	return b.String()
}

func TestCommonDependenciesGolden(t *testing.T) {
	const docker = `case "$1" in
--version) echo "Docker version 27.0.1, build abc";;
info) %s;;
image) %s;;
esac`
	var out strings.Builder
	for _, c := range []struct {
		name  string
		setup func(t *testing.T, bin, root string)
	}{
		{"nothing installed", func(t *testing.T, bin, root string) {}},
		{"old npm, docker daemon down", func(t *testing.T, bin, root string) {
			stub(t, bin, "npm", "echo 6.14.0")
			stub(t, bin, "docker", fmt.Sprintf(docker, "exit 1", "exit 0"))
		}},
		{"new npm, no cross image", func(t *testing.T, bin, root string) {
			stub(t, bin, "npm", "echo 10.1.0")
			stub(t, bin, "docker", fmt.Sprintf(docker, "exit 0", "exit 1"))
		}},
		{"cross image ready", func(t *testing.T, bin, root string) {
			stub(t, bin, "docker", fmt.Sprintf(docker, "exit 0", `echo '[{}]'`))
		}},
		{"android sdk empty, adb on PATH", func(t *testing.T, bin, root string) {
			t.Setenv("ANDROID_HOME", filepath.Join(root, "sdk"))
			stub(t, bin, "adb", "exit 0")
			stub(t, bin, "java", `echo 'openjdk version "21.0.1"' >&2; echo more >&2`)
		}},
		{"android full", func(t *testing.T, bin, root string) {
			sdk := filepath.Join(root, "sdk")
			t.Setenv("ANDROID_SDK_ROOT", sdk)
			stub(t, filepath.Join(sdk, "platform-tools"), "adb", "exit 0")
			for _, v := range []string{"25.1.0", "26.3.0"} {
				if err := os.MkdirAll(filepath.Join(sdk, "ndk", v), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			jdk := filepath.Join(root, "jdk")
			t.Setenv("JAVA_HOME", jdk)
			stub(t, filepath.Join(jdk, "bin"), "java", `echo 'openjdk 17'`)
		}},
		{"ndk home, broken java home, conventional sdk", func(t *testing.T, bin, root string) {
			t.Setenv("HOME", root)
			if err := os.MkdirAll(filepath.Join(root, "Android", "Sdk"), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("ANDROID_NDK_HOME", filepath.Join(root, "myndk"))
			t.Setenv("JAVA_HOME", filepath.Join(root, "nojdk"))
		}},
		{"windows-style LOCALAPPDATA sdk", func(t *testing.T, bin, root string) {
			t.Setenv("LOCALAPPDATA", filepath.Join(root, "local"))
			if err := os.MkdirAll(filepath.Join(root, "local", "Android", "Sdk"), 0o755); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			bin, root := newPath(t), t.TempDir()
			t.Setenv("HOME", root)
			c.setup(t, bin, root)
			result, ok := map[string]string{}, true
			checkCommonDependencies(result, &ok, false)
			fmt.Fprintf(&out, "[%s] ok=%t\n%s", c.name, ok, dumpMap(result, root))
		})
	}
	golden(t, "common-dependencies", out.String())
}

const aptStub = `case "$3" in
build-essential) echo "build-essential/stable 12.9 amd64 [installed]";;
libgtk-4-dev) echo "libgtk-4-dev/stable 4.8 amd64";;
pkg-config) echo "pkg-config/stable 1.8 amd64 [installed]";;
esac`

// sandbox makes the WebKit sandbox check answer res on every machine.
func sandbox(t *testing.T, res usernssandbox.Result) {
	t.Helper()
	old := webKitSandbox
	webKitSandbox = func() usernssandbox.Result { return res }
	t.Cleanup(func() { webKitSandbox = old })
}

func TestWebKitSandboxInReport(t *testing.T) {
	const key = "WebKit sandbox (bwrap)"
	for _, c := range []struct {
		name string
		res  usernssandbox.Result
		ok   bool
		want string
	}{
		{"fine", usernssandbox.Result{}, true, ""},
		{"blocked", usernssandbox.Result{Status: usernssandbox.Blocked, ProbeOutput: "Permission denied"}, false, "user namespaces blocked: "},
		{"unknown", usernssandbox.Result{Status: usernssandbox.Unknown, Reasons: []string{"a limit"}}, true, "[Warning] "},
		{"disabled", usernssandbox.Result{SandboxDisabled: true}, true, "[Warning] " + usernssandbox.DisableEnvVar},
	} {
		t.Run(c.name, func(t *testing.T) {
			sandbox(t, c.res)
			result, ok := map[string]string{}, true
			checkWebKitSandbox(result, &ok)
			got, said := result[key]
			if ok != c.ok || said != (c.want != "") || !strings.HasPrefix(got, c.want) {
				t.Errorf("ok=%t %q", ok, got)
			}
		})
	}
}

func TestPlatformDependenciesGolden(t *testing.T) {
	sandbox(t, usernssandbox.Result{})
	bin := newPath(t)
	stub(t, bin, "apt", aptStub)
	result, ok := map[string]string{}, true
	checkPlatformDependencies(result, &ok, false)
	golden(t, "platform-dependencies", fmt.Sprintf("ok=%t\n%s", ok, dumpMap(result, "")))
}

// A modern npm does not hide that required system packages are missing.
func TestModernNpmKeepsMissingDependencies(t *testing.T) {
	sandbox(t, usernssandbox.Result{})
	bin := newPath(t)
	stub(t, bin, "apt", aptStub)
	stub(t, bin, "npm", "echo 10.0.0")
	result, ok := map[string]string{}, true
	checkPlatformDependencies(result, &ok, false)
	if !strings.HasPrefix(result["gtk4"], "not installed.") {
		t.Fatalf("gtk4 = %q", result["gtk4"])
	}
	if ok {
		t.Error("a missing dependency is reported as ready")
	}
}

// aptAllButNpm is an apt that has every package but npm.
const aptAllButNpm = `case "$3" in
npm) ;;
*) echo "$3/stable 1.0 amd64 [installed]";;
esac`

// npm that runs counts, wherever it came from: here the package manager does not
// have it, as with nvm, Volta, Homebrew or a Node.js download (#6779).
func TestNpmOnPathCountsWithoutThePackage(t *testing.T) {
	sandbox(t, usernssandbox.Result{})
	bin := newPath(t)
	stub(t, bin, "apt", aptAllButNpm)
	stub(t, bin, "npm", "echo 10.0.0")
	result, ok := map[string]string{}, true
	checkPlatformDependencies(result, &ok, false)
	if !ok {
		t.Errorf("not ready:\n%s", dumpMap(result, ""))
	}
	if result["npm"] != "10.0.0" {
		t.Errorf("npm = %q", result["npm"])
	}
}

// Without npm, its row still says why the system is not ready, and how to fix it.
func TestMissingNpmKeepsTheInstallCommand(t *testing.T) {
	sandbox(t, usernssandbox.Result{})
	bin := newPath(t)
	stub(t, bin, "apt", aptAllButNpm)
	result, ok := map[string]string{}, true
	checkPlatformDependencies(result, &ok, false)
	if ok {
		t.Error("ready without npm")
	}
	if want := "not installed. Install with: sudo apt install npm"; result["npm"] != want {
		t.Errorf("npm = %q, want %q", result["npm"], want)
	}
}

func TestPlatformDependenciesWithoutPackageManagerPanics(t *testing.T) {
	newPath(t)
	defer func() {
		if recover() == nil {
			t.Error("expected the nil package manager panic")
		}
	}()
	ok := true
	checkPlatformDependencies(map[string]string{}, &ok, false)
}

func TestLinuxInfo(t *testing.T) {
	t.Setenv("XDG_SESSION_TYPE", "")
	t.Setenv("XDG_CURRENT_DESKTOP", "")
	info, ok := getInfo()
	if !ok || info["XDG_SESSION_TYPE"] != "unset" || info["Desktop Environment"] != "unset" || info["NVIDIA Driver"] == "" {
		t.Errorf("getInfo = %v %t", info, ok)
	}
	t.Setenv("XDG_SESSION_TYPE", "wayland")
	t.Setenv("XDG_CURRENT_DESKTOP", "KDE")
	if getSessionType() != "wayland" || getDesktopEnvironment() != "KDE" {
		t.Error("environment values not reported")
	}
}

func TestDiagnostics(t *testing.T) {
	if got := RunDiagnostics(); len(got) != 0 {
		t.Errorf("diagnostics = %+v", got)
	}
	syso := platformDiagnostics["darwin"][0]
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	if ok, msg := syso.Run(); !ok || msg != "" {
		t.Errorf("clean dir: %t %q", ok, msg)
	}
	for _, name := range []string{"a.syso", "b.syso"} {
		if err := os.WriteFile(name, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ok, msg := syso.Run()
	t.Chdir(wd)
	golden(t, "syso", fmt.Sprintf("%t %s\n%s %s\n", ok, msg, syso.Name, syso.HelpURL))

	saved := platformDiagnostics
	t.Cleanup(func() { platformDiagnostics = saved })
	fail := func(name string) []DiagnosticTest {
		return []DiagnosticTest{{Name: name, HelpURL: "/h", Run: func() (bool, string) { return false, name + " failed" }}}
	}
	platformDiagnostics = map[string][]DiagnosticTest{"all": fail("all"), "linux": fail("linux")}
	want := "[{all all failed /h} {linux linux failed /h}]"
	if got := fmt.Sprint(RunDiagnostics()); got != want {
		t.Errorf("diagnostics = %s, want %s", got, want)
	}
}

func TestSigningGolden(t *testing.T) {
	var out strings.Builder
	config := func(edit func(*defaults.GlobalDefaults)) defaults.GlobalDefaults {
		d := defaults.Default()
		edit(&d)
		return d
	}
	for _, c := range []struct {
		name string
		gpg  string
		cfg  defaults.GlobalDefaults
	}{
		{"empty, no gpg", "", defaults.Default()},
		{"gpg keyring", `echo "sec   rsa4096/ABCDEF0123456789 2024-01-01 [SC]"`, defaults.Default()},
		{"gpg without key id", `echo "sec nothing"; echo "uid x"`, defaults.Default()},
		{"identity, profile, file cert, key path", "", config(func(d *defaults.GlobalDefaults) {
			d.Signing.Darwin.Identity = "Developer ID Application: A Very Long Company Name Indeed (TEAM123456)"
			d.Signing.Darwin.TeamID = "TEAM123456"
			d.Signing.Darwin.KeychainProfile = "p"
			d.Signing.Windows.CertificatePath = "/c.pfx"
			d.Signing.Windows.TimestampServer = "http://ts.invalid"
			d.Signing.Linux.GPGKeyPath = "/k.asc"
			d.Signing.Linux.GPGKeyID = "KEY1"
		})},
		{"api key, thumbprint", "", config(func(d *defaults.GlobalDefaults) {
			d.Signing.Darwin.APIKeyID = "api"
			d.Signing.Windows.Thumbprint = "ff"
		})},
		{"cloud", "", config(func(d *defaults.GlobalDefaults) { d.Signing.Windows.CloudProvider = "azure" })},
	} {
		bin := newPath(t)
		if c.gpg != "" {
			stub(t, bin, "gpg", c.gpg)
		}
		status := SigningStatus{Darwin: checkDarwinSigning(c.cfg), Windows: checkWindowsSigning(c.cfg), Linux: checkLinuxSigning(c.cfg)}
		data, err := json.Marshal(status)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&out, "[%s]\n  %s\n%s", c.name, data, dumpMap(formatSigningStatus(status), ""))
	}
	status := SigningStatus{Windows: WindowsSigningStatus{HasCertificate: true, CertificateType: "store", HasSignTool: true}}
	fmt.Fprintf(&out, "[signtool]\n%s", dumpMap(formatSigningStatus(status), ""))
	if getMacOSSigningIdentities() != nil {
		t.Error("identities off darwin")
	}
	golden(t, "signing", out.String())
}

func capture(t *testing.T, stream **os.File, f func()) string {
	t.Helper()
	file, err := os.Create(filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatal(err)
	}
	old := *stream
	*stream = file
	defer func() { *stream = old }()
	f()
	if _, err := file.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestCheckSigningWarnsOnBadConfig(t *testing.T) {
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	newPath(t)
	if err := os.MkdirAll(filepath.Join(config, "wails"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(config, "wails", "defaults.yaml"), []byte(":\n\t- ["), 0o644); err != nil {
		t.Fatal(err)
	}
	var status SigningStatus
	warning := capture(t, &os.Stderr, func() { status = CheckSigning() })
	if !strings.HasPrefix(warning, "Warning: could not load global defaults:") || status.Windows.HasCertificate {
		t.Errorf("warning = %q status = %+v", warning, status)
	}
}

var ansiPattern = regexp.MustCompile("\x1b\\[[0-9;]*m")

func renderPlain(t *testing.T, report *DoctorReport) string {
	t.Helper()
	var buf bytes.Buffer
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.Ascii)
	pterm.DisableColor()
	pterm.SetDefaultOutput(&buf)
	info, success, warning := pterm.Info, pterm.Success, pterm.Warning
	pterm.Info, pterm.Success, pterm.Warning = *info.WithWriter(&buf), *success.WithWriter(&buf), *warning.WithWriter(&buf)
	defer func() {
		pterm.Info, pterm.Success, pterm.Warning = info, success, warning
		lipgloss.SetColorProfile(profile)
		pterm.EnableColor()
		pterm.SetDefaultOutput(os.Stdout)
	}()
	if err := renderReport(report); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(ansiPattern.ReplaceAllString(buf.String(), ""), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}
	return strings.ReplaceAll(strings.Join(lines, "\n"), "\x1b", `\e`)
}

func TestRenderReportGolden(t *testing.T) {
	golden(t, "render-empty", renderPlain(t, &DoctorReport{Ready: true}))
	golden(t, "render-full", renderPlain(t, &DoctorReport{
		System: SystemReport{
			Name: "TestOS", Version: "1", ID: "test", Branding: "One", Platform: "linux", Architecture: "amd64",
			CPU: "cpu", GPU: "gpu (vendor)", Memory: "8GB", Extras: map[string]string{"b": "2", "a": "1"},
		},
		Build:        BuildReport{WailsVersion: "v0", GoVersion: "go0", Settings: map[string]string{"z": "1", "y": "2"}},
		Dependencies: map[string]string{"npm": "10", "docker": "*optional", "gcc": "not installed."},
		Signing:      SigningStatus{Linux: LinuxSigningStatus{HasGPGKey: true, GPGKeyID: "K"}},
		Diagnostics: []DiagnosticResult{
			{TestName: "relative", ErrorMsg: "bad", HelpURL: "/help"},
			{TestName: "absolute", ErrorMsg: "worse", HelpURL: "https://example.invalid/x"},
		},
	}))
}

func TestRunJSONOutput(t *testing.T) {
	sandbox(t, usernssandbox.Result{})
	bin := newPath(t)
	stub(t, bin, "apt", aptStub)
	var runErr error
	out := capture(t, &os.Stdout, func() { runErr = Run(true) })
	if runErr != nil {
		t.Fatal(runErr)
	}
	var report DoctorReport
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	keys := make([]string, 0, len(report.Dependencies))
	for k := range report.Dependencies {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	want := "*Android SDK,docker,gcc,gtk3 (legacy),gtk4,npm,pkg-config,webkit2gtk (legacy),webkitgtk-6.0"
	if got := strings.Join(keys, ","); got != want {
		t.Errorf("dependencies = %s", got)
	}
	if report.Ready || report.System.Platform != "linux" || report.Build.GoVersion == "" || report.Build.WailsVersion == "" {
		t.Errorf("report = %+v", report)
	}
	system, err := CollectSystemInfo()
	if err != nil || system.Platform != "linux" || system.Extras["NVIDIA Driver"] == "" {
		t.Errorf("CollectSystemInfo = %+v %v", system, err)
	}
}
