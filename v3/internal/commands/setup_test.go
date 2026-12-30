package commands

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeCheckout is a toolkit checkout with the files the checks look for.
func fakeCheckout(t *testing.T, native bool) string {
	t.Helper()
	root := t.TempDir()
	write := func(path string) {
		full := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("module x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("v3/go.mod")
	if native {
		write("v3/internal/fluidui/gpu/doc.go")
	}
	return root
}

func nativeEnv(checkout string) (nativeSetupEnvironment, *[]string) {
	var ran []string
	return nativeSetupEnvironment{
		checkout: checkout, goos: "linux", enabled: true,
		look:  func(string) (string, error) { return "/usr/bin/go", nil },
		tools: func() bool { return true },
		run: func(directory string, environment []string, arguments ...string) error {
			ran = append(append([]string{directory}, environment...), arguments...)
			return nil
		},
	}, &ran
}

func TestSetupRunsTheNativeWizardFromTheCheckout(t *testing.T) {
	checkout := fakeCheckout(t, true)
	env, ran := nativeEnv(checkout)
	if err := runNativeSetup(env); err != nil {
		t.Fatal(err)
	}
	if len(*ran) != 4 || (*ran)[0] != filepath.Join(checkout, "v3") || (*ran)[1] != "GOWORK=off" ||
		!strings.HasPrefix((*ran)[2], "WAILS_SETUP_SHOWN=") || (*ran)[3] != setupPackage {
		t.Fatalf("ran %v", *ran)
	}
}

// A wails3 installed from a release has no checkout: the window is built from the
// release's module, and the browser is the fallback when that can't be fetched.
func TestSetupBuildsTheNativeWizardFromARelease(t *testing.T) {
	release := t.TempDir()
	env, ran := nativeEnv("")
	env.released = func() (string, error) { return release, nil }
	if err := runNativeSetup(env); err != nil {
		t.Fatal(err)
	}
	if len(*ran) == 0 || (*ran)[0] != release {
		t.Fatalf("ran %v", *ran)
	}
	env, _ = nativeEnv("")
	env.released = func() (string, error) { return "", errors.New("offline") }
	var noToolkit errNoToolkit
	if err := runNativeSetup(env); !errors.As(err, &noToolkit) {
		t.Fatalf("a release that can't be fetched should fall back to the browser: %v", err)
	}
}

func TestSetupFallsBackWhenTheWindowCannotBeBuilt(t *testing.T) {
	complete := fakeCheckout(t, true)
	cases := map[string]func(*nativeSetupEnvironment){
		"switched off":    func(e *nativeSetupEnvironment) { e.enabled = false },
		"no checkout":     func(e *nativeSetupEnvironment) { e.checkout = "" },
		"incomplete copy": func(e *nativeSetupEnvironment) { e.checkout = fakeCheckout(t, false) },
		"no Go": func(e *nativeSetupEnvironment) {
			e.look = func(string) (string, error) { return "", errors.New("missing") }
		},
		"no Mac compiler": func(e *nativeSetupEnvironment) { e.goos, e.tools = "darwin", func() bool { return false } },
		"window will not open": func(e *nativeSetupEnvironment) {
			e.run = func(string, []string, ...string) error { return errors.New("exit status 1") }
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			env, _ := nativeEnv(complete)
			change(&env)
			if err := runNativeSetup(env); err == nil {
				t.Fatal("the native wizard was taken to have run")
			}
		})
	}
}

func TestAWindowThatFailsAfterShowingIsReportedNotReplaced(t *testing.T) {
	env, _ := nativeEnv(fakeCheckout(t, true))
	env.run = func(_ string, environment []string, _ ...string) error {
		for _, e := range environment {
			if path, ok := strings.CutPrefix(e, "WAILS_SETUP_SHOWN="); ok {
				if err := os.WriteFile(path, nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
		}
		return errors.New("exit status 1")
	}
	var failed errWindowFailed
	if err := runNativeSetup(env); !errors.As(err, &failed) {
		t.Fatalf("got %v, want the window's own failure", err)
	}
}

func TestSetupWithoutAToolkitFallsBackQuietly(t *testing.T) {
	for name, change := range map[string]func(*nativeSetupEnvironment){
		"installed from a release": func(e *nativeSetupEnvironment) { e.checkout = "" },
		"switched off":             func(e *nativeSetupEnvironment) { e.enabled = false },
	} {
		t.Run(name, func(t *testing.T) {
			env, _ := nativeEnv(fakeCheckout(t, true))
			change(&env)
			var expected errNoToolkit
			if err := runNativeSetup(env); !errors.As(err, &expected) {
				t.Fatalf("got %v, want the quiet fallback", err)
			}
		})
	}
}
