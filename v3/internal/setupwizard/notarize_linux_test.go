//go:build linux

package setupwizard

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNotarizeScriptGolden(t *testing.T) {
	golden(t, "notarize-script", notarizeScript(notarizeArgs("my profile", "a@b.c", "TEAM"), "/tmp/dir with space/status"))
}

func TestNotarizeHandlersOffDarwinGolden(t *testing.T) {
	var out strings.Builder
	for _, c := range [][2]string{
		{"GET", "/api/signing/notarize/validate?profile=p"}, {"GET", "/api/signing/notarize/create"},
		{"POST", "/api/signing/notarize/create"}, {"GET", "/api/signing/notarize/status"},
		{"GET", "/api/signing/notarize/cancel"}, {"POST", "/api/signing/notarize/cancel"},
	} {
		fmt.Fprintf(&out, "> %s %s\n%s", c[0], c[1], describe(t, call(t, New(), c[0], c[1], "")))
	}
	golden(t, "notarize-handlers", out.String())
}

func startJob(t *testing.T) (string, *notarizeJob) {
	t.Helper()
	bin, _ := hermetic(t)
	stub(t, bin, "open", "exit 0")
	if got, err := exec.LookPath("open"); err != nil || got != filepath.Join(bin, "open") {
		t.Fatalf("open resolves to %q %v", got, err)
	}
	job, err := startNotarizeJob("profile", "a@b.c", "TEAM")
	if err != nil {
		t.Fatal(err)
	}
	return bin, job
}

// The generated script is run with a fake xcrun, then the watcher reads it.
func TestNotarizeJobLifecycle(t *testing.T) {
	for _, code := range []string{"0", "3"} {
		bin, job := startJob(t)
		stub(t, bin, "xcrun", "exit "+code)
		stub(t, bin, "mv", `exec /bin/mv "$@"`)
		if out, err := exec.Command("/bin/sh", job.scriptPath()).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
		w := New()
		w.notarizeJob = job
		w.watchNotarizeJob(job)
		state, message := job.snapshot()
		config, err := LoadGlobalDefaults()
		if err != nil {
			t.Fatal(err)
		}
		status := call(t, w, "GET", "/api/signing/notarize/status", "").Body.String()
		if !strings.Contains(status, `"state":"`+state+`"`) {
			t.Errorf("status = %s", status)
		}
		if code == "0" {
			if state != notarizeStateSucceeded || config.Signing.Darwin.KeychainProfile != "profile" || config.Signing.Darwin.TeamID != "TEAM" {
				t.Errorf("%s %s %+v", state, message, config.Signing.Darwin)
			}
		} else if state != notarizeStateFailed || message != "notarytool exited with status 3. Check the terminal window for details." || config.Signing.Darwin.KeychainProfile != "" {
			t.Errorf("%s %q", state, message)
		}
		if _, err := os.Stat(job.dir); !os.IsNotExist(err) {
			t.Error("working directory left behind")
		}
	}
}

func TestNotarizeCancelShutdownAndErrors(t *testing.T) {
	_, job := startJob(t)
	w := New()
	w.notarizeJob = job
	call(t, w, "POST", "/api/signing/notarize/cancel", "")
	w.completeNotarizeJob(job) // a cancelled job records nothing
	if state, message := job.snapshot(); state != notarizeStateFailed || message != "Cancelled" || job.finish(notarizeStateSucceeded, "") {
		t.Errorf("%s %s", state, message)
	}
	job.abandon()

	_, job = startJob(t)
	close(w.shutdown)
	w.watchNotarizeJob(job)
	if _, message := job.snapshot(); !strings.HasPrefix(message, "The setup wizard was closed") {
		t.Errorf("message = %q", message)
	}

	for _, c := range []struct {
		prepare func(*testing.T)
		want    string
	}{{breakDefaults, "Profile created but failed to load defaults: "}, {blockDefaults, "Profile created but failed to save defaults: "}} {
		t.Run(c.want, func(t *testing.T) {
			_, job := startJob(t)
			c.prepare(t)
			New().completeNotarizeJob(job)
			if _, message := job.snapshot(); !strings.HasPrefix(message, c.want) {
				t.Errorf("message = %q", message)
			}
			job.abandon()
		})
	}

	bin, home := hermetic(t)
	for body, want := range map[string]string{"echo refused; exit 1": "could not open a terminal window: refused", "exit 1": "could not open a terminal window: exit status 1"} {
		stub(t, bin, "open", body)
		if _, err := startNotarizeJob("p", "a", "t"); err == nil || err.Error() != want {
			t.Errorf("err = %v", err)
		}
	}
	t.Setenv("TMPDIR", filepath.Join(home, "missing"))
	if _, err := startNotarizeJob("p", "a", "t"); err == nil || !strings.HasPrefix(err.Error(), "could not create a working directory") {
		t.Errorf("err = %v", err)
	}
}
