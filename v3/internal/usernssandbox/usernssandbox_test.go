package usernssandbox

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// The probe runs while an app starts: a bwrap that hangs, with a child that
// keeps its output open, must not hold the app up or count as a failure.
func TestProbeIsBounded(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell script")
	}
	old := probeTimeout
	probeTimeout = 300 * time.Millisecond
	t.Cleanup(func() { probeTimeout = old })
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bwrap"), []byte("#!/bin/sh\n/bin/sleep 20 &\nwait\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv(DisableEnvVar, "")
	start := time.Now()
	res := Check(Env{}, true)
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("the probe took %v", took)
	}
	if res.Status != Unknown || !res.ProbeTimedOut {
		t.Errorf("result = %+v, want an unknown one", res)
	}
}

// Every setting that the advice names weakens the host.
func TestAdviceNamesSettingsOnlyWhenConfirmed(t *testing.T) {
	const crash = "will crash"
	if a := (Result{Status: Blocked}).Advice(); !strings.Contains(a, crash) || !strings.Contains(a, "apparmor_parser") {
		t.Errorf("blocked: %q", a)
	}
	for _, r := range []Result{{Status: Unknown}, {Status: Unknown, ProbeTimedOut: true},
		{Status: Unknown, Reasons: []string{"user.max_user_namespaces=0"}}} {
		a := r.Advice()
		if a == "" {
			t.Errorf("%+v has no advice", r)
		}
		for _, text := range []string{crash, "apparmor", "sysctl", "user.max_user_namespaces", DisableEnvVar} {
			if strings.Contains(a, text) {
				t.Errorf("%+v: the advice has %q: %q", r, text, a)
			}
		}
		if r.Message() == "" {
			t.Errorf("%+v has no message", r)
		}
	}
	if a := (Result{}).Advice(); a != "" {
		t.Errorf("nothing wrong, but advises %q", a)
	}
}

func fakeEnv(files map[string]string, env map[string]string, bwrap bool, runErr error, out string, ran *int) Env {
	return Env{
		ReadFile: func(p string) ([]byte, error) {
			if v, ok := files[p]; ok {
				return []byte(v), nil
			}
			return nil, os.ErrNotExist
		},
		Getenv: func(k string) string { return env[k] },
		LookPath: func(string) (string, error) {
			if bwrap {
				return "/usr/bin/bwrap", nil
			}
			return "", errors.New("not found")
		},
		Run: func(string, ...string) ([]byte, error) {
			if ran != nil {
				*ran++
			}
			return []byte(out), runErr
		},
	}
}

func TestCheck(t *testing.T) {
	restricted := map[string]string{procRestrictUserns: "1\n"}
	tests := []struct {
		name    string
		files   map[string]string
		env     map[string]string
		bwrap   bool
		runErr  error
		probe   bool
		want    Status
		wantRun int
		disable bool
	}{
		{"no restrictions skips probe", map[string]string{procRestrictUserns: "0"}, nil, true, nil, false, OK, 0, false},
		{"missing sysctls skips probe", nil, nil, true, errors.New("x"), false, OK, 0, false},
		{"restricted and bwrap fails", restricted, nil, true, errors.New("exit 1"), false, Blocked, 1, false},
		{"restricted but bwrap works (profile allows)", restricted, nil, true, nil, false, OK, 1, false},
		{"restricted and no bwrap", restricted, nil, false, nil, false, Unknown, 0, false},
		{"restricted and bwrap times out", restricted, nil, true, context.DeadlineExceeded, false, Unknown, 1, false},
		{"userns_clone off", map[string]string{procUsernsClone: "0"}, nil, true, errors.New("x"), false, Blocked, 1, false},
		{"max_user_namespaces zero", map[string]string{procMaxUserNS: "0"}, nil, true, errors.New("x"), false, Blocked, 1, false},
		{"doctor probes even when unrestricted", nil, nil, true, errors.New("x"), true, Blocked, 1, false},
		{"doctor, no bwrap, no restrictions", nil, nil, false, nil, true, OK, 0, false},
		{"sandbox disabled by env", restricted, map[string]string{DisableEnvVar: "1"}, true, errors.New("x"), true, OK, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ran := 0
			res := Check(fakeEnv(tt.files, tt.env, tt.bwrap, tt.runErr, "bwrap: setting up uid map: Permission denied", &ran), tt.probe)
			if res.Status != tt.want {
				t.Fatalf("status = %v, want %v", res.Status, tt.want)
			}
			if ran != tt.wantRun {
				t.Fatalf("probe ran %d times, want %d", ran, tt.wantRun)
			}
			if res.SandboxDisabled != tt.disable {
				t.Fatalf("SandboxDisabled = %v", res.SandboxDisabled)
			}
		})
	}
}

func TestMessage(t *testing.T) {
	res := Check(fakeEnv(map[string]string{procRestrictUserns: "1"}, nil, true, errors.New("x"), "bwrap: setting up uid map: Permission denied", nil), false)
	m := res.Message()
	for _, s := range []string{"uid map", "apparmor_restrict_unprivileged_userns"} {
		if !strings.Contains(m, s) {
			t.Errorf("message %q missing %q", m, s)
		}
	}
	if (Result{}).Message() != "" {
		t.Error("OK result should have empty message")
	}
}

// Advice names the limit that was found: an AppArmor profile does not help
// when the kernel allows no user namespaces.
func TestAdviceFitsTheRestriction(t *testing.T) {
	const denied = "bwrap: No permissions to create new namespace"
	for _, c := range []struct {
		name, path, value string
		want, not         string
	}{
		{"apparmor", procRestrictUserns, "1", "apparmor_parser", "administrator must"},
		{"clone", procUsernsClone, "0", "unprivileged_userns_clone to 1", "apparmor_parser"},
		{"max", procMaxUserNS, "0", "max_user_namespaces to more than 0", "apparmor_parser"},
	} {
		res := Check(fakeEnv(map[string]string{c.path: c.value}, nil, true, errors.New("exit 1"), denied, nil), false)
		if a := res.Advice(); res.Status != Blocked || !strings.Contains(a, c.want) || strings.Contains(a, c.not) {
			t.Errorf("%s: status %v, advice %q", c.name, res.Status, a)
		}
	}
}

func TestOtherProbeFailureIsNotBlocked(t *testing.T) {
	res := Check(fakeEnv(nil, nil, true, errors.New("exit 1"), "bwrap: execvp true: No such file or directory", nil), true)
	if res.Status != Unknown || !strings.Contains(res.Message(), "execvp") {
		t.Errorf("result = %+v, message %q", res, res.Message())
	}
}

// bwrap is installed here, but says nothing: it cannot start, or a signal ends
// it. That is not "fine", and not "not installed".
func TestSilentProbeFailureIsReported(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell script")
	}
	for name, script := range map[string]string{
		"cannot start": "#!/no/such/interpreter\n",
		"killed":       "#!/bin/sh\nkill -TERM $$\n",
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "bwrap"), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir)
			t.Setenv(DisableEnvVar, "")
			res := Check(Env{}, true)
			if m := res.Message(); res.Status != Unknown || res.ProbeOutput == "" || !strings.Contains(m, "bwrap failed") {
				t.Errorf("result = %+v, message %q", res, m)
			}
		})
	}
}

// Only output that proves a limit on user namespaces counts as blocked.
func TestBlockedNeedsProof(t *testing.T) {
	const failed = "bwrap: Creating new namespace failed: "
	none := map[string]string{procMaxUserNS: "0"}
	for _, c := range []struct {
		out   string
		files map[string]string
		want  Status
	}{
		{failed + "Resource temporarily unavailable", nil, Unknown},
		{failed + "Cannot allocate memory", none, Unknown},
		{failed + "No space left on device", nil, Unknown},
		{failed + "No space left on device", none, Blocked},
		{failed + "nesting depth or /proc/sys/user/max_*_namespaces exceeded (ENOSPC)", nil, Unknown},
		{failed + "nesting depth or /proc/sys/user/max_*_namespaces exceeded (ENOSPC)", none, Blocked},
		{failed + "Operation not permitted", nil, Blocked},
		{"bwrap: setting up uid map: Invalid argument", nil, Unknown},
		{"bwrap: setting up uid map: No space left on device", none, Unknown},
		{"bwrap: No permissions to creating new namespace, likely because the kernel does not allow non-privileged user namespaces.", nil, Blocked},
		{"bwrap: setting up uid map: Permission denied", nil, Blocked},
	} {
		if res := Check(fakeEnv(c.files, nil, true, errors.New("exit 1"), c.out, nil), true); res.Status != c.want {
			t.Errorf("%q, %v: status %v, want %v", c.out, c.files, res.Status, c.want)
		}
	}
}
