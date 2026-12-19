package commands

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCLIUpdateChannel(t *testing.T) {
	for _, tc := range []struct {
		current string
		options UpdateOptions
		want    string
	}{
		{"v3.0.0", UpdateOptions{}, "stable"},
		{"v3.0.0+build-nightly", UpdateOptions{}, "stable"},
		{"v3.0.1-beta.2", UpdateOptions{}, "nightly"},
		{"v3.1.0-rc.1", UpdateOptions{}, "nightly"},
		{"v3.0.0-dev", UpdateOptions{}, "nightly"},
		{"v3.1.0-0.20261001000000-abcd", UpdateOptions{}, "nightly"},
		{"v3.0.0", UpdateOptions{Nightly: true}, "nightly"},
		{"v3.1.0-beta.1", UpdateOptions{Stable: true}, "stable"},
		{"(devel)", UpdateOptions{Stable: true}, "stable"},
		{"v3.0.0", UpdateOptions{Stable: true, Nightly: true}, ""},
		{"invalid", UpdateOptions{}, ""},
	} {
		t.Run(tc.current+"/"+tc.want, func(t *testing.T) {
			got, err := cliUpdateChannel(&tc.options, tc.current)
			if got != tc.want || (err != nil) != (tc.want == "") {
				t.Errorf("channel=%q, error=%v; want %q", got, err, tc.want)
			}
		})
	}
}

func TestCLIReplacementBackup(t *testing.T) {
	for _, name := range []string{"success", "rollback"} {
		missing := name == "rollback"
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			target, staged := filepath.Join(dir, "cli"), filepath.Join(dir, "replacement")
			if err := os.WriteFile(target, []byte("original"), 0755); err != nil {
				t.Fatal(err)
			}
			if !missing {
				if err := os.WriteFile(staged, []byte("updated"), 0755); err != nil {
					t.Fatal(err)
				}
			}
			err := replaceCLIWithBackup(target, staged)
			if (err != nil) != missing {
				t.Fatalf("replace error=%v, missing=%t", err, missing)
			}
			want := "updated"
			if missing {
				want = "original"
			}
			if data, err := os.ReadFile(target); err != nil || string(data) != want {
				t.Fatalf("replacement=%q, error=%v; want %q", data, err, want)
			}
			if _, err := os.Stat(target + ".wails-update-old"); !os.IsNotExist(err) {
				t.Fatalf("backup left behind: %v", err)
			}
		})
	}
}
