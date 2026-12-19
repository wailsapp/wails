//go:build !windows

package commands

import (
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func fakeCLIInstaller(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	logPath := filepath.Join(dir, "install.log")
	script := `#!/bin/sh
printf '%s\n' "$*" "$GOOS/$GOARCH" "$GOWORK" > "$WAILS_SELF_UPDATE_LOG"
if [ "$WAILS_SELF_UPDATE_FAIL" = "1" ]; then
  echo simulated build failure >&2
  exit 7
fi
printf '#!/bin/sh\necho updated-cli\n' > "$GOBIN/wails3"
`
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("WAILS_SELF_UPDATE_LOG", logPath)
	t.Setenv("WAILS_SELF_UPDATE_FAIL", "")
	t.Setenv("GOBIN", filepath.Join(dir, "unused-bin"))
	t.Setenv("GOOS", "invalid")
	t.Setenv("GOARCH", "invalid")
	return logPath
}

func TestCLIUpdateSelection(t *testing.T) {
	for _, tc := range []struct {
		name, current, want string
		options             UpdateOptions
	}{
		{"stable", "v3.0.0", "v3.0.1", UpdateOptions{}},
		{"nightly", "v3.1.0-nightly.20261201", "v3.1.0-nightly.20261202", UpdateOptions{}},
		{"switch_stable", "v3.1.0-nightly.20261201", "v3.0.1", UpdateOptions{Stable: true}},
		{"switch_nightly", "v3.0.1", "v3.1.0-nightly.20261202", UpdateOptions{Nightly: true}},
		{"same_version", "v3.0.1", "", UpdateOptions{}},
		{"no_downgrade", "v3.0.2", "", UpdateOptions{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			logPath := fakeCLIInstaller(t)
			previous := http.DefaultClient
			t.Cleanup(func() { http.DefaultClient = previous })
			http.DefaultClient = &http.Client{Transport: updateDiscoveryTransport(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`[{"name":"v3.0.1"},{"name":"v3.1.0-nightly.20261202"}]`)), Header: make(http.Header)}, nil
			})}
			target := filepath.Join(t.TempDir(), "custom-cli")
			if err := os.WriteFile(target, []byte("original"), 0751); err != nil {
				t.Fatal(err)
			}
			if err := updateCLIInPlace(&tc.options, tc.current, target); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(logPath)
			if tc.want == "" {
				if !os.IsNotExist(err) {
					t.Fatalf("up-to-date check invoked installer: %q, %v", data, err)
				}
				return
			}
			want := "install github.com/wailsapp/wails/v3/cmd/wails3@" + tc.want + "\n" + runtime.GOOS + "/" + runtime.GOARCH + "\noff\n"
			if err != nil || string(data) != want {
				t.Errorf("installer=%q, error=%v; want %q", data, err, want)
			}
			if output, err := exec.Command(target).CombinedOutput(); err != nil || string(output) != "updated-cli\n" {
				t.Errorf("replacement output=%q, error=%v", output, err)
			}
		})
	}
}

func TestCLIUpdateSymlinkAndFailure(t *testing.T) {
	for _, fail := range []bool{false, true} {
		name := "success"
		if fail {
			name = "failure"
		}
		t.Run(name, func(t *testing.T) {
			fakeCLIInstaller(t)
			if fail {
				t.Setenv("WAILS_SELF_UPDATE_FAIL", "1")
			}
			dir := t.TempDir()
			target, link := filepath.Join(dir, "real-cli"), filepath.Join(dir, "wails3")
			if err := os.WriteFile(target, []byte("original"), 0751); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("real-cli", link); err != nil {
				t.Fatal(err)
			}
			err := installCLIInPlace(link, "v3.0.1")
			if (err != nil) != fail {
				t.Fatalf("install error=%v, failure=%t", err, fail)
			}
			data, err := os.ReadFile(target)
			if err != nil {
				t.Fatal(err)
			}
			if fail && string(data) != "original" {
				t.Fatal("failed build modified original CLI")
			}
			info, err := os.Stat(target)
			if err != nil || info.Mode().Perm() != 0751 {
				t.Fatalf("permissions changed: %v, %v", info, err)
			}
			if dest, err := os.Readlink(link); err != nil || dest != "real-cli" {
				t.Fatalf("symlink changed: %q, %v", dest, err)
			}
			entries, err := os.ReadDir(dir)
			if err != nil || len(entries) != 2 {
				t.Fatalf("staging files left behind: %v, %v", entries, err)
			}
		})
	}
}

func TestCLIUpdateUnavailableChannel(t *testing.T) {
	for _, tc := range []struct {
		name, tags string
		options    UpdateOptions
	}{
		{"stable", `[{"name":"v3.1.0-nightly.20261202"}]`, UpdateOptions{Stable: true}},
		{"nightly", `[{"name":"v3.0.1"}]`, UpdateOptions{Nightly: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			logPath := fakeCLIInstaller(t)
			previous := http.DefaultClient
			t.Cleanup(func() { http.DefaultClient = previous })
			http.DefaultClient = &http.Client{Transport: updateDiscoveryTransport(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(tc.tags)), Header: make(http.Header)}, nil
			})}
			target := filepath.Join(t.TempDir(), "cli")
			if err := os.WriteFile(target, []byte("original"), 0755); err != nil {
				t.Fatal(err)
			}
			if err := updateCLIInPlace(&tc.options, "v3.0.0", target); err == nil {
				t.Fatal("unavailable channel succeeded")
			}
			if _, err := os.Stat(logPath); !os.IsNotExist(err) {
				t.Fatalf("unavailable channel invoked installer: %v", err)
			}
			if data, err := os.ReadFile(target); err != nil || string(data) != "original" {
				t.Fatalf("original changed: %q, %v", data, err)
			}
		})
	}
}

func TestRunningCLIUpdate(t *testing.T) {
	if os.Getenv("WAILS_SELF_UPDATE_HELPER") == "1" {
		path, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		if err := installCLIInPlace(path, "v3.0.1"); err != nil {
			t.Fatal(err)
		}
		return
	}
	fakeCLIInstaller(t)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "running-cli")
	if err := os.WriteFile(target, data, 0755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(target, "-test.run=^TestRunningCLIUpdate$")
	cmd.Env = append(os.Environ(), "WAILS_SELF_UPDATE_HELPER=1")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("running update: %v\n%s", err, output)
	}
	if output, err := exec.Command(target).CombinedOutput(); err != nil || string(output) != "updated-cli\n" {
		t.Fatalf("updated executable: %v, %q", err, output)
	}
}
