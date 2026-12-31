package clipboard

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestDesktopSelection(t *testing.T) {
	for _, tc := range []struct {
		name, platform string
		wayland, x11   bool
		installed      []string
		read, write    string
	}{
		{"wayland", "linux", true, true, []string{"wl-copy", "wl-paste", "xclip"}, "wl-paste", "wl-copy"},
		{"x11", "linux", false, true, []string{"xclip"}, "xclip", "xclip"},
		{"fallback", "linux", true, true, []string{"wl-copy", "xsel"}, "xsel", "xsel"},
		{"headless", "linux", false, false, []string{"xclip", "wl-copy", "wl-paste"}, "", ""},
		{"mac", "darwin", false, false, []string{"pbcopy", "pbpaste"}, "pbpaste", "pbcopy"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := choose(tc.platform, tc.wayland, tc.x11, func(s string) (string, error) {
				for _, name := range tc.installed {
					if name == s {
						return "/usr/bin/" + s, nil
					}
				}
				return "", exec.ErrNotFound
			})
			if c.read.name != tc.read || c.write.name != tc.write {
				t.Fatalf("%+v", c)
			}
		})
	}
}

func TestClipboardExactTextAndFailure(t *testing.T) {
	c := choose("linux", true, true, func(s string) (string, error) { return s, nil })
	value := "two lines\n雪🙂\n"
	c.run = func(cmd command, input string, read bool) (string, error) {
		if read {
			if input != "" || cmd.name != "wl-paste" || !reflect.DeepEqual(cmd.args, []string{"--no-newline", "--type", "text"}) {
				t.Fatalf("read command: %+v", cmd)
			}
			return value, nil
		}
		if input != value || cmd.name != "wl-copy" {
			t.Fatalf("write value changed")
		}
		return "", nil
	}
	if err := c.WriteText(value); err != nil {
		t.Fatal(err)
	}
	if got, err := c.ReadText(); got != value || err != nil {
		t.Fatalf("%q %v", got, err)
	}
	failed := errors.New("clipboard owner disappeared")
	c.run = func(command, string, bool) (string, error) { return "", failed }
	if !errors.Is(c.WriteText(value), failed) {
		t.Fatal("write error lost")
	}
	if _, err := c.ReadText(); !errors.Is(err, failed) {
		t.Fatal("read error lost")
	}
	if _, err := (*Clipboard)(nil).ReadText(); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
}

// The helper forks a short-lived owner, as xclip/wl-copy do. It never invokes a
// system clipboard command or reads or writes the user's clipboard.
func TestClipboardDetachedOwnerDoesNotKeepCommandPipesOpen(t *testing.T) {
	t.Setenv("AUSTRALIS_CLIPBOARD_PROCESS_HELPER", "1")
	finished := filepath.Join(t.TempDir(), "owner-finished")
	_, err := runCommand(command{os.Args[0], []string{"-test.run=^TestClipboardProcessHelper$", "--", "launcher", finished}}, "text", false)
	deadline := time.Now().Add(2 * time.Second)
	for {
		if _, statErr := os.Stat(finished); statErr == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("test-owned clipboard helper did not finish")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("completed launcher returned an error while its owner was alive: %v", err)
	}
}

func TestMacClipboardUsesUTF8OutsideTerminal(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS clipboard commands use the process locale")
	}
	t.Setenv("AUSTRALIS_CLIPBOARD_PROCESS_HELPER", "1")
	t.Setenv("LANG", "C")
	t.Setenv("LC_ALL", "C")
	got, err := runCommand(command{os.Args[0], []string{"-test.run=^TestClipboardProcessHelper$", "--", "locale", "unused"}}, "", true)
	if err != nil || got != "en_US.UTF-8" {
		t.Fatalf("clipboard child locale = %q, error %v", got, err)
	}
}

func TestClipboardProcessHelper(t *testing.T) {
	if os.Getenv("AUSTRALIS_CLIPBOARD_PROCESS_HELPER") != "1" {
		return
	}
	index := slices.Index(os.Args, "--")
	if index < 0 || len(os.Args) != index+3 {
		os.Exit(2)
	}
	mode, finished := os.Args[index+1], os.Args[index+2]
	if mode == "locale" {
		_, _ = os.Stdout.WriteString(os.Getenv("LC_ALL"))
		os.Exit(0)
	}
	if mode == "owner" {
		time.Sleep(250 * time.Millisecond)
		if err := os.WriteFile(finished, []byte("finished"), 0600); err != nil {
			os.Exit(3)
		}
		os.Exit(0)
	}
	owner := exec.Command(os.Args[0], "-test.run=^TestClipboardProcessHelper$", "--", "owner", finished)
	owner.Stdout, owner.Stderr = os.Stdout, os.Stderr
	if err := owner.Start(); err != nil {
		os.Exit(4)
	}
	os.Exit(0)
}
