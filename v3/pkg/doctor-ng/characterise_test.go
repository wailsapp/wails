//go:build linux

package doctorng

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

const aptStub = `case "$3" in
build-essential) echo "build-essential/stable 12.9 amd64 [installed]";;
libgtk-4-dev) echo "libgtk-4-dev/stable 4.8 amd64";;
pkg-config) echo "pkg-config/stable 1.8 amd64 [installed]";;
esac`

func dep(name string, status Status, required bool) *Dependency {
	return &Dependency{Name: name, Status: status, Required: required, InstallCommand: "get " + name}
}

func TestReportJSONGolden(t *testing.T) {
	report := NewReport()
	if report.Timestamp.IsZero() || report.Dependencies == nil || report.Diagnostics == nil {
		t.Fatalf("NewReport = %+v", report)
	}
	report.Timestamp = time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	report.System = SystemInfo{
		OS:             OSInfo{Name: "n", Version: "v", ID: "i", Branding: "b", Platform: "p", Arch: "a"},
		Hardware:       HardwareInfo{CPUs: []CPUInfo{{Model: "c", Cores: 4}}, GPUs: []GPUInfo{{Name: "g", Vendor: "v", Driver: "d"}}, Memory: "1GB"},
		PlatformExtras: map[string]string{"k": "v"},
	}
	report.Build = BuildInfo{WailsVersion: "w", GoVersion: "g", BuildMode: "exe", Compiler: "gc", CGOEnabled: true}
	for i, status := range []Status{StatusUnknown, StatusOK, StatusWarning, StatusError, StatusMissing, Status(99)} {
		report.Dependencies = append(report.Dependencies, &Dependency{Name: fmt.Sprint(i), Status: status})
	}
	for _, s := range []DiagnosticSeverity{SeverityInfo, SeverityWarning, SeverityError} {
		report.Diagnostics = append(report.Diagnostics, DiagnosticResult{Name: s.String(), Severity: s, Fix: &Fix{Description: "d", Command: "c", RequiresSudo: true, ManualSteps: []string{"m"}}})
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "report-json", string(data)+"\n")
	if got := DiagnosticSeverity(9).String(); got != "unknown" {
		t.Errorf("severity = %q", got)
	}
}

func TestDependencyListGolden(t *testing.T) {
	list := DependencyList{
		dep("ok", StatusOK, true), dep("missing", StatusMissing, true), dep("warn", StatusWarning, true),
		dep("optional", StatusMissing, false), {Name: "nocmd", Status: StatusMissing, Required: true, Category: "gtk"},
	}
	names := func(l DependencyList) string {
		var n []string
		for _, d := range l {
			n = append(n, d.Name)
		}
		return strings.Join(n, ",")
	}
	categories := map[string]string{}
	for k, v := range list.ByCategory() {
		categories[k] = names(v)
	}
	golden(t, "dependency-list", fmt.Sprintf("required=%s\noptional=%s\nall=%t empty=%t\ncategories=%v\ncommands=%q\nrequired commands=%q\n",
		names(list.RequiredMissing()), names(list.OptionalMissing()), list.AllInstalled(), DependencyList{list[0], list[3]}.AllInstalled(),
		categories, list.InstallCommands(false), list.InstallCommands(true)))
}

func TestSummaryGolden(t *testing.T) {
	var out strings.Builder
	for _, c := range []struct{ missing, errors, warnings int }{
		{0, 0, 0}, {0, 0, 2}, {1, 0, 0}, {2, 0, 0}, {0, 1, 0}, {0, 3, 1}, {1, 1, 0}, {9, 9, 0}, {10, 11, 0},
	} {
		d := New()
		for i := 0; i < c.missing; i++ {
			d.report.Dependencies = append(d.report.Dependencies, dep("d", StatusMissing, true))
		}
		for i := 0; i < c.errors; i++ {
			d.report.Diagnostics = append(d.report.Diagnostics, DiagnosticResult{Severity: SeverityError})
		}
		for i := 0; i < c.warnings; i++ {
			d.report.Diagnostics = append(d.report.Diagnostics, DiagnosticResult{Severity: SeverityWarning})
		}
		d.generateSummary()
		fmt.Fprintf(&out, "%d/%d/%d ready=%t %q\n", c.missing, c.errors, c.warnings, d.report.Ready, d.report.Summary)
	}
	golden(t, "summary", out.String())
}

func TestCategories(t *testing.T) {
	var out strings.Builder
	for _, name := range []string{"gtk4", "gtk3 (legacy)", "libgtk-3", "webkitgtk-6.0", "webkit2gtk (legacy)", "libwebkit", "gcc", "pkg-config", "npm", "docker", "upx"} {
		fmt.Fprintf(&out, "%s: %s\n", name, categorizeLinuxDep(name))
	}
	golden(t, "categories", out.String())
}

func TestDiagnosticsGolden(t *testing.T) {
	d := New()
	d.report.Dependencies = DependencyList{dep("a", StatusMissing, true), {Name: "b", Status: StatusMissing, Required: true}, dep("c", StatusMissing, true), dep("opt", StatusMissing, false)}
	d.runDiagnostics()
	data, err := json.MarshalIndent(d.report.Diagnostics, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "diagnostics", string(data)+"\n")
}

func TestRunWithFakeAptGolden(t *testing.T) {
	bin := newPath(t)
	stub(t, bin, "apt", aptStub)
	stub(t, bin, "npm", "echo 10.0.0")
	t.Setenv("XDG_SESSION_TYPE", "x11")
	t.Setenv("XDG_CURRENT_DESKTOP", "")
	report, err := New().Run()
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for _, d := range report.Dependencies {
		fmt.Fprintf(&out, "%s|%s|%q|%s|required=%t|%s|%q\n", d.Name, d.PackageName, d.Version, d.Status, d.Required, d.Category, d.InstallCommand)
	}
	fmt.Fprintf(&out, "ready=%t %s\n", report.Ready, report.Summary)
	golden(t, "run", out.String())
	extras := report.System.PlatformExtras
	if extras["XDG_SESSION_TYPE"] != "x11" || extras["Desktop Environment"] != "unset" || extras["NVIDIA Driver"] == "" {
		t.Errorf("extras = %v", extras)
	}
	// Host dependent values are only checked for shape.
	hw := report.System.Hardware
	if report.System.OS.Platform != "linux" || len(hw.CPUs) == 0 || len(hw.GPUs) == 0 || hw.Memory == "" || report.Build.GoVersion == "" || report.Build.WailsVersion == "" {
		t.Errorf("system = %+v build = %+v", report.System, report.Build)
	}
}

// npm is decided by running it: npm on PATH counts though apt does not have it, as
// with nvm, Volta, Homebrew or a Node.js download, and without it npm is missing (#6779).
func TestNpmIsDecidedByRunningIt(t *testing.T) {
	for _, c := range []struct {
		name    string
		onPath  bool
		status  Status
		version string
	}{
		{"on PATH, not from apt", true, StatusOK, "10.0.0"},
		{"not on PATH", false, StatusMissing, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			bin := newPath(t)
			stub(t, bin, "apt", aptStub)
			if c.onPath {
				stub(t, bin, "npm", "echo 10.0.0")
			}
			report, err := New().Run()
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range report.Dependencies {
				if d.Name == "npm" {
					if d.Status != c.status || d.Version != c.version || d.InstallCommand != "sudo apt install npm" {
						t.Errorf("npm = %s %q, install %q", d.Status, d.Version, d.InstallCommand)
					}
					return
				}
			}
			t.Error("npm is not in the report")
		})
	}
}

func TestRunWithoutPackageManager(t *testing.T) {
	newPath(t)
	report, err := New().Run()
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Dependencies) != 0 || !report.Ready {
		t.Errorf("report = %+v", report)
	}
}

// collectMacGPU only shells out, so it can be exercised with a fake sh.
func TestCollectMacGPU(t *testing.T) {
	for _, c := range []struct{ name, body, want string }{
		{"both", `case "$2" in ioreg*) echo '"gpu-core-count" = 10';; *) echo "  Metal Support: Metal 3";; esac`, "10 cores, Metal Support: Metal 3"},
		{"neither", "exit 1", "Apple GPU"},
	} {
		stub(t, newPath(t), "sh", c.body)
		if got := collectMacGPU(); len(got) != 1 || got[0].Name != c.want {
			t.Errorf("%s: %+v", c.name, got)
		}
	}
}
