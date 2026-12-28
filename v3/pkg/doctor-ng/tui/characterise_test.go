//go:build linux

package tui

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	doctorng "github.com/wailsapp/wails/v3/pkg/doctor-ng"
)

func plain(t *testing.T) {
	t.Helper()
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.Ascii)
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })
}

func trimmed(s string) string {
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}
	return strings.Join(lines, "\n") + "\n"
}

func key(m Model, k string) (Model, tea.Cmd) {
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
	return next.(Model), cmd
}

func fullReport() *doctorng.Report {
	return &doctorng.Report{
		System: doctorng.SystemInfo{
			OS:             doctorng.OSInfo{Name: "TestOS", Version: "1", Platform: "linux", Arch: "amd64"},
			Hardware:       doctorng.HardwareInfo{CPUs: []doctorng.CPUInfo{{Model: "cpu"}}, GPUs: []doctorng.GPUInfo{{Name: "gpu", Vendor: "vendor"}}, Memory: "8GB"},
			PlatformExtras: map[string]string{"b": "2", "a long key": "1"},
		},
		Build: doctorng.BuildInfo{WailsVersion: "v0", GoVersion: "go0", CGOEnabled: true},
		Dependencies: doctorng.DependencyList{
			{Name: "gcc", Version: "12", Status: doctorng.StatusOK, Required: true},
			{Name: "gtk4", Status: doctorng.StatusMissing, Required: true, InstallCommand: "install gtk4"},
			{Name: "warn", Status: doctorng.StatusWarning},
			{Name: "err", Status: doctorng.StatusError},
			{Name: "unknown", Status: doctorng.StatusUnknown},
		},
		Diagnostics: []doctorng.DiagnosticResult{
			{Name: "E", Message: "error", Severity: doctorng.SeverityError, Fix: &doctorng.Fix{Command: "fix it"}},
			{Name: "W", Message: "warning", Severity: doctorng.SeverityWarning},
			{Name: "I", Message: "info", Severity: doctorng.SeverityInfo},
		},
		Summary: "System has issues",
	}
}

func TestViewGolden(t *testing.T) {
	plain(t)
	m := Model{state: stateReport, report: fullReport()}
	golden(t, "view-issues", trimmed(m.View()))
	golden(t, "clipboard", m.generateClipboardText())
	m, _ = key(m, "?")
	golden(t, "view-help", trimmed(m.View()))
	m.showHelp, m.copiedNotice = false, true
	m.report = &doctorng.Report{Ready: true, Summary: "ready"}
	golden(t, "view-ready", trimmed(m.View()))
	golden(t, "clipboard-empty", m.generateClipboardText())
}

func TestEdgeViews(t *testing.T) {
	plain(t)
	if got := (Model{state: stateReport, err: errors.New("boom")}).View(); got != "Error: boom" {
		t.Errorf("error view = %q", got)
	}
	if got := (Model{state: stateReport}).View(); got != "" {
		t.Errorf("nil report view = %q", got)
	}
	if got := (Model{state: state(9)}).View(); got != "" {
		t.Errorf("unknown state = %q", got)
	}
	if got := (Model{}).generateClipboardText(); got != "" {
		t.Errorf("clipboard = %q", got)
	}
	got := []string{statusIcon(true), statusIcon(false), statusIconTri("error"), statusIconTri("?")}
	if fmt.Sprint(got) != "[✓ ✗ ✗ ?]" {
		t.Errorf("icons = %q", got)
	}
}

func TestInstallCommands(t *testing.T) {
	// The commands are only inspected, never run.
	if got := createInstallCmd(doctorng.DependencyList{{}}).Args; fmt.Sprintf("%q", got) != `["echo" "Nothing to install"]` {
		t.Errorf("args = %q", got)
	}
	got := createInstallCmd(doctorng.DependencyList{{InstallCommand: "a"}, {}, {InstallCommand: "b"}}).Args
	if fmt.Sprintf("%q", got) != `["sh" "-c" "a && b"]` {
		t.Errorf("args = %q", got)
	}
}

func TestInstallKey(t *testing.T) {
	m := Model{state: stateReport, report: fullReport()}
	if _, cmd := key(m, "i"); cmd == nil {
		t.Error("expected an exec command for missing dependencies")
	}
	m.report = &doctorng.Report{}
	if _, cmd := key(m, "i"); cmd != nil {
		t.Error("nothing is missing")
	}
	if _, cmd := key(Model{}, "i"); cmd != nil {
		t.Error("install while loading")
	}
	if next, cmd := key(Model{}, "r"); cmd != nil || next.scanGeneration != 0 {
		t.Error("refresh while loading")
	}
	if _, cmd := key(m, "q"); cmd == nil {
		t.Error("q did not quit")
	}
	if _, cmd := m.Update(struct{}{}); cmd != nil {
		t.Error("unknown message produced a command")
	}
}

func TestCopyFailureLeavesNoNotice(t *testing.T) {
	newPath(t)
	t.Setenv("WAYLAND_DISPLAY", "test")
	m, _ := key(Model{state: stateReport, report: &doctorng.Report{}}, "c")
	if m.copiedNotice {
		t.Error("notice without a clipboard tool")
	}
}

func TestRunNonInteractive(t *testing.T) {
	plain(t)
	stub(t, newPath(t), "apt", "exit 0")
	if msg, ok := runDoctor().(reportReadyMsg); !ok || msg.err != nil || len(msg.report.Dependencies) == 0 {
		t.Fatalf("runDoctor = %#v", msg)
	}
	file, err := os.Create(filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = file
	err = RunNonInteractive()
	os.Stdout = stdout
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	out, _ := io.ReadAll(file)
	for _, want := range []string{"Wails Doctor", "Build Environment", "Dependencies", "gtk4", "Press c to copy"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

// Without a controlling terminal both interactive entry points fail cleanly.
// They are skipped where a terminal exists, which they would take over.
func TestRunWithoutTTY(t *testing.T) {
	if tty, err := os.Open("/dev/tty"); err == nil {
		tty.Close()
		t.Skip("a controlling terminal is available")
	}
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	stdin := os.Stdin
	os.Stdin = null
	defer func() { os.Stdin = stdin }()
	for _, run := range []func() error{Run, RunSimple} {
		if err := run(); err == nil || !strings.HasPrefix(err.Error(), "error running TUI: ") {
			t.Errorf("err = %v", err)
		}
	}
}
