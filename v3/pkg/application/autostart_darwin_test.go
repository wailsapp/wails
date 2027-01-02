//go:build darwin && !ios && !server

package application

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newDarwinAutostartForTest builds an impl rooted at a temp HOME with a known
// Options.Name. The returned impl always uses the LaunchAgent fallback path
// (running under `go test` we're not in a .app bundle, so SMAppService is
// skipped).
func newDarwinAutostartForTest(t *testing.T, name string) *darwinAutostart {
	t.Helper()
	t.Setenv("HOME", t.TempDir())

	app := &App{options: Options{Name: name}}
	return &darwinAutostart{app: app}
}

func TestDarwinAutostartRoundTrip(t *testing.T) {
	a := newDarwinAutostartForTest(t, "Test App")

	st, err := a.status()
	if err != nil {
		t.Fatalf("status before enable: %v", err)
	}
	if st.Enabled {
		t.Fatalf("expected disabled before enable, got %+v", st)
	}

	if err := a.enable(AutostartOptions{}); err != nil {
		t.Fatalf("enable: %v", err)
	}

	st, err = a.status()
	if err != nil {
		t.Fatalf("status after enable: %v", err)
	}
	if !st.Enabled {
		t.Fatalf("expected enabled, got %+v", st)
	}
	if st.Strategy != AutostartStrategyLaunchAgent {
		t.Errorf("strategy=%q want %q", st.Strategy, AutostartStrategyLaunchAgent)
	}
	if !strings.HasSuffix(st.Path, ".plist") {
		t.Errorf("path should end in .plist: %q", st.Path)
	}

	data, err := os.ReadFile(st.Path)
	if err != nil {
		t.Fatalf("read plist: %v", err)
	}
	body := string(data)
	for _, want := range []string{
		"<key>Label</key>",
		"<key>ProgramArguments</key>",
		"<key>RunAtLoad</key>",
		"<true/>",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("plist missing %q\n---\n%s", want, body)
		}
	}

	if err := a.disable(); err != nil {
		t.Fatalf("disable: %v", err)
	}

	st, err = a.status()
	if err != nil {
		t.Fatalf("status after disable: %v", err)
	}
	if st.Enabled {
		t.Fatalf("expected disabled after disable, got %+v", st)
	}
}

func TestDarwinAutostartCustomIdentifier(t *testing.T) {
	a := newDarwinAutostartForTest(t, "Test App")
	if err := a.enable(AutostartOptions{Identifier: "com.example.foo", Arguments: []string{"--hidden"}}); err != nil {
		t.Fatalf("enable: %v", err)
	}
	st, _ := a.status()
	if !st.Enabled {
		t.Fatal("expected enabled")
	}
	if base := filepath.Base(st.Path); base != "com.example.foo.plist" {
		t.Errorf("plist filename=%q want com.example.foo.plist", base)
	}
	data, _ := os.ReadFile(st.Path)
	body := string(data)
	if !strings.Contains(body, "<string>com.example.foo</string>") {
		t.Errorf("plist missing Label com.example.foo:\n%s", body)
	}
	if !strings.Contains(body, "<string>--hidden</string>") {
		t.Errorf("plist missing --hidden argument:\n%s", body)
	}
}

func TestDarwinAutostartIdentifierValidation(t *testing.T) {
	a := newDarwinAutostartForTest(t, "Test App")
	err := a.enable(AutostartOptions{Identifier: "bad/identifier"})
	if err == nil {
		t.Error("expected error for invalid identifier")
	}
}

func TestDarwinAutostartDisableNoOp(t *testing.T) {
	a := newDarwinAutostartForTest(t, "Test App")
	if err := a.disable(); err != nil {
		t.Errorf("disable when not enabled should be nil, got %v", err)
	}
}

func TestPlistFirstProgramArg(t *testing.T) {
	body, err := launchAgentPlist("com.example.foo", "/path/to/exe", []string{"--flag"})
	if err != nil {
		t.Fatal(err)
	}
	if got := plistFirstProgramArg(body); got != "/path/to/exe" {
		t.Errorf("plistFirstProgramArg = %q, want /path/to/exe", got)
	}
	// Malformed input must return empty, not panic.
	if got := plistFirstProgramArg([]byte("not a plist")); got != "" {
		t.Errorf("malformed plist returned %q", got)
	}
}

func TestRunningFromAppBundle(t *testing.T) {
	// `go test` runs from a tempdir-built binary, not an .app bundle.
	if runningFromAppBundle() {
		t.Skip("test binary surprisingly looks like it's inside a .app — skipping")
	}
}

// stubSMAppService forces the SMAppService strategy and records register and
// unregister calls instead of touching the real login item.
func stubSMAppService(t *testing.T, sandboxed bool) (registered, unregistered *int) {
	t.Helper()
	registered, unregistered = new(int), new(int)
	origStrategy, origSandboxed := detectAutostartStrategy, appSandboxed
	origRegister, origUnregister := smAppServiceRegisterFn, smAppServiceUnregisterFn
	detectAutostartStrategy = func() AutostartStrategy { return AutostartStrategySMAppService }
	appSandboxed = func() bool { return sandboxed }
	smAppServiceRegisterFn = func() error { *registered++; return nil }
	smAppServiceUnregisterFn = func() error { *unregistered++; return nil }
	t.Cleanup(func() {
		detectAutostartStrategy, appSandboxed = origStrategy, origSandboxed
		smAppServiceRegisterFn, smAppServiceUnregisterFn = origRegister, origUnregister
	})
	return registered, unregistered
}

func TestLaunchAgentPlistSetsLaunchedAtLoginEnv(t *testing.T) {
	body, err := launchAgentPlist("com.example.foo", "/path/to/exe", nil)
	if err != nil {
		t.Fatal(err)
	}
	want := "<key>EnvironmentVariables</key><dict><key>" + launchedAtLoginEnv + "</key><string>1</string></dict>"
	if !strings.Contains(strings.Join(strings.Fields(string(body)), ""), want) {
		t.Errorf("plist missing %s=1:\n%s", launchedAtLoginEnv, body)
	}
}

func TestDarwinAutostartArgumentsUseLaunchAgent(t *testing.T) {
	a := newDarwinAutostartForTest(t, "Test App")
	registered, unregistered := stubSMAppService(t, false)

	if err := a.enable(AutostartOptions{Identifier: "com.example.foo", Arguments: []string{"--hidden"}}); err != nil {
		t.Fatalf("enable: %v", err)
	}
	if *registered != 0 {
		t.Errorf("SMAppService registered %d times, want 0", *registered)
	}
	if *unregistered != 1 {
		t.Errorf("SMAppService unregistered %d times, want 1", *unregistered)
	}
	path := filepath.Join(launchAgentsDirForTest(), "com.example.foo.plist")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read plist: %v", err)
	}
	if !strings.Contains(string(data), "<string>--hidden</string>") {
		t.Errorf("plist missing --hidden argument:\n%s", data)
	}
}

func TestDarwinAutostartNoArgumentsUseSMAppService(t *testing.T) {
	a := newDarwinAutostartForTest(t, "Test App")
	registered, unregistered := stubSMAppService(t, false)

	if err := a.enable(AutostartOptions{}); err != nil {
		t.Fatalf("enable: %v", err)
	}
	if *registered != 1 || *unregistered != 0 {
		t.Errorf("register=%d unregister=%d, want 1 and 0", *registered, *unregistered)
	}
}

func TestDarwinAutostartSandboxedIgnoresArguments(t *testing.T) {
	a := newDarwinAutostartForTest(t, "Test App")
	var warnings []string
	a.app.options.WarningHandler = func(msg string) { warnings = append(warnings, msg) }
	registered, unregistered := stubSMAppService(t, true)

	if err := a.enable(AutostartOptions{Identifier: "com.example.foo", Arguments: []string{"--hidden"}}); err != nil {
		t.Fatalf("enable: %v", err)
	}
	if *registered != 1 || *unregistered != 0 {
		t.Errorf("register=%d unregister=%d, want 1 and 0", *registered, *unregistered)
	}
	if len(warnings) != 1 {
		t.Errorf("warnings=%q, want one", warnings)
	}
	path := filepath.Join(launchAgentsDirForTest(), "com.example.foo.plist")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("sandboxed enable wrote a LaunchAgent: %v", err)
	}
}

func TestDarwinAutostartDroppingArgumentsRemovesLaunchAgent(t *testing.T) {
	a := newDarwinAutostartForTest(t, "Test App")
	registered, _ := stubSMAppService(t, false)

	if err := a.enable(AutostartOptions{Arguments: []string{"--hidden"}}); err != nil {
		t.Fatalf("enable with Arguments: %v", err)
	}
	if _, ok, _ := a.findLaunchAgent(); !ok {
		t.Fatal("expected a LaunchAgent after enabling with Arguments")
	}
	if err := a.enable(AutostartOptions{}); err != nil {
		t.Fatalf("enable without Arguments: %v", err)
	}
	if *registered != 1 {
		t.Errorf("SMAppService registered %d times, want 1", *registered)
	}
	if path, ok, _ := a.findLaunchAgent(); ok {
		t.Errorf("LaunchAgent %s left behind after switching to SMAppService", path)
	}
}

func TestDarwinAutostartIdentifierChangeLeavesOneLaunchAgent(t *testing.T) {
	a := newDarwinAutostartForTest(t, "Test App")
	stubSMAppService(t, false)

	for _, id := range []string{"com.example.a", "com.example.b"} {
		if err := a.enable(AutostartOptions{Identifier: id, Arguments: []string{"--hidden"}}); err != nil {
			t.Fatalf("enable %s: %v", id, err)
		}
	}
	paths, err := a.registeredLaunchAgents()
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 1 || filepath.Base(paths[0]) != "com.example.b.plist" {
		t.Fatalf("LaunchAgents = %q, want only com.example.b.plist", paths)
	}
	if err := a.disable(); err != nil {
		t.Fatalf("disable: %v", err)
	}
	if paths, _ := a.registeredLaunchAgents(); len(paths) != 0 {
		t.Errorf("LaunchAgents left after disable: %q", paths)
	}
}

func TestDarwinAutostartCleanupFailureRollsBackSMAppService(t *testing.T) {
	skipIfRoot(t)
	a := newDarwinAutostartForTest(t, "Test App")
	registered, unregistered := stubSMAppService(t, false)

	if err := a.enable(AutostartOptions{Arguments: []string{"--hidden"}}); err != nil {
		t.Fatalf("enable with Arguments: %v", err)
	}
	dir := launchAgentsDirForTest()
	if err := os.Chmod(dir, 0555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0755) })

	if err := a.enable(AutostartOptions{}); err == nil {
		t.Fatal("enable returned nil while the LaunchAgent could not be removed")
	}
	if *registered != 1 || *unregistered != 2 {
		t.Errorf("register=%d unregister=%d, want 1 and 2", *registered, *unregistered)
	}
	if _, ok, _ := a.findLaunchAgent(); !ok {
		t.Error("expected the original LaunchAgent to remain")
	}
}

func TestDarwinAutostartArgumentsCleanupFailureStillUnregistersSMAppService(t *testing.T) {
	skipIfRoot(t)
	a := newDarwinAutostartForTest(t, "Test App")
	_, unregistered := stubSMAppService(t, false)

	dir := launchAgentsDirForTest()
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	// Writable but not listable: the plist is written, the cleanup scan fails.
	if err := os.Chmod(dir, 0300); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0755) })

	if err := a.enable(AutostartOptions{Identifier: "com.example.a", Arguments: []string{"--hidden"}}); err == nil {
		t.Fatal("enable returned nil while the LaunchAgents dir could not be read")
	}
	if *unregistered != 1 {
		t.Errorf("unregister=%d, want 1 so SMAppService doesn't also launch the app", *unregistered)
	}
	if _, err := os.Stat(filepath.Join(dir, "com.example.a.plist")); err != nil {
		t.Errorf("expected the new LaunchAgent to stay: %v", err)
	}
}

func launchAgentsDirForTest() string {
	return filepath.Join(os.Getenv("HOME"), "Library", "LaunchAgents")
}

// skipIfRoot skips tests that rely on directory permissions, which root ignores.
func skipIfRoot(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("directory permissions don't apply to root")
	}
}

func TestDarwinAutostartArgumentsRollbackWhenUnregisterAndCleanupFail(t *testing.T) {
	skipIfRoot(t)
	a := newDarwinAutostartForTest(t, "Test App")
	stubSMAppService(t, false)
	smAppServiceUnregisterFn = func() error { return errors.New("unregister failed") }

	dir := launchAgentsDirForTest()
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0300); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0755) })

	if err := a.enable(AutostartOptions{Identifier: "com.example.a", Arguments: []string{"--hidden"}}); err == nil {
		t.Fatal("enable returned nil although SMAppService could not be unregistered")
	}
	if _, err := os.Stat(filepath.Join(dir, "com.example.a.plist")); !os.IsNotExist(err) {
		t.Errorf("new LaunchAgent should be rolled back while SMAppService stays registered, stat err=%v", err)
	}
}

func TestDarwinAutostartUnregisterFailureKeepsOlderLaunchAgent(t *testing.T) {
	a := newDarwinAutostartForTest(t, "Test App")
	stubSMAppService(t, false)
	if err := a.enable(AutostartOptions{Identifier: "com.example.a", Arguments: []string{"--old"}}); err != nil {
		t.Fatal(err)
	}
	smAppServiceUnregisterFn = func() error { return errors.New("unregister failed") }

	if err := a.enable(AutostartOptions{Identifier: "com.example.b", Arguments: []string{"--new"}}); err == nil {
		t.Fatal("enable returned nil although SMAppService could not be unregistered")
	}
	dir := launchAgentsDirForTest()
	if _, err := os.Stat(filepath.Join(dir, "com.example.a.plist")); err != nil {
		t.Errorf("older LaunchAgent should survive a failed enable: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "com.example.b.plist")); !os.IsNotExist(err) {
		t.Errorf("new LaunchAgent should be rolled back, stat err=%v", err)
	}
}

func TestDarwinAutostartUnregisterFailureRestoresSameLabelLaunchAgent(t *testing.T) {
	a := newDarwinAutostartForTest(t, "Test App")
	stubSMAppService(t, false)
	if err := a.enable(AutostartOptions{Identifier: "com.example.a", Arguments: []string{"--old"}}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(launchAgentsDirForTest(), "com.example.a.plist")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	smAppServiceUnregisterFn = func() error { return errors.New("unregister failed") }

	if err := a.enable(AutostartOptions{Identifier: "com.example.a", Arguments: []string{"--new"}}); err == nil {
		t.Fatal("enable returned nil although SMAppService could not be unregistered")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("previous LaunchAgent should be restored: %v", err)
	}
	if string(after) != string(before) {
		t.Errorf("LaunchAgent not restored:\n%s", after)
	}
}

func TestDarwinAutostartEnableKeepsUnrelatedLaunchAgents(t *testing.T) {
	a := newDarwinAutostartForTest(t, "Test App")
	exe, err := resolvedExecutable()
	if err != nil {
		t.Fatal(err)
	}
	dir := launchAgentsDirForTest()
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	// An app's own job for the same binary, e.g. an updater; no autostart marker.
	helper := filepath.Join(dir, "com.example.updater.plist")
	body := `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>Label</key><string>com.example.updater</string>
<key>ProgramArguments</key><array><string>` + xmlEscape(exe) + `</string><string>--update</string></array>
<key>StartInterval</key><integer>3600</integer>
</dict></plist>
`
	if err := os.WriteFile(helper, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}

	if err := a.enable(AutostartOptions{Identifier: "com.example.a"}); err != nil {
		t.Fatal(err)
	}
	if err := a.enable(AutostartOptions{Identifier: "com.example.b"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(helper); err != nil {
		t.Errorf("Enable removed an unrelated LaunchAgent: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "com.example.a.plist")); !os.IsNotExist(err) {
		t.Errorf("the earlier autostart plist should be removed, stat err=%v", err)
	}
	if err := a.disable(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(helper); err != nil {
		t.Errorf("Disable removed an unrelated LaunchAgent: %v", err)
	}
	if st, err := a.status(); err != nil || st.Enabled {
		t.Errorf("status = %+v, %v; the helper plist shouldn't count as autostart", st, err)
	}
}

func TestDarwinAutostartFindsOlderCustomIdentifierLaunchAgent(t *testing.T) {
	a := newDarwinAutostartForTest(t, "Test App")
	exe, err := resolvedExecutable()
	if err != nil {
		t.Fatal(err)
	}
	dir := launchAgentsDirForTest()
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	// What an older Wails wrote for a custom Identifier: RunAtLoad, no marker.
	body, err := launchAgentPlist("com.example.custom", exe, nil)
	if err != nil {
		t.Fatal(err)
	}
	body = []byte(strings.Replace(string(body), launchedAtLoginEnv, "OTHER_ENV", 1))
	old := filepath.Join(dir, "com.example.custom.plist")
	if err := os.WriteFile(old, body, 0644); err != nil {
		t.Fatal(err)
	}

	st, err := a.status()
	if err != nil || !st.Enabled || st.Path != old {
		t.Fatalf("status = %+v, %v; want the older plist", st, err)
	}
	if err := a.disable(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Errorf("Disable should remove the older plist, stat err=%v", err)
	}
}
