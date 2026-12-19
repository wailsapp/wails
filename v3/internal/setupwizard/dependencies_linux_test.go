//go:build linux

package setupwizard

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func goStub(version, toolchain, modcache string) string {
	return fmt.Sprintf(`case "$*" in
version) echo "%s";;
"env GOTOOLCHAIN") echo "%s";;
"env GOMODCACHE") echo "%s";;
esac`, version, toolchain, modcache)
}

func TestCheckGoGolden(t *testing.T) {
	var out strings.Builder
	cache := t.TempDir()
	for _, name := range []string{"other", "toolchain@v0.0.1-noversion", "toolchain@v0.0.1-gox", "toolchain@v0.0.1-go1.20.0.linux-amd64", "toolchain@v0.0.1-go1.26rc1.2.linux-amd64"} {
		if err := os.MkdirAll(filepath.Join(cache, "golang.org", name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	short := t.TempDir()
	if err := os.MkdirAll(filepath.Join(short, "golang.org", "toolchain@v0.0.1-go1.25"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, body string }{
		{"missing", ""},
		{"current", goStub("go version go1.26.1 linux/amd64", "auto", "")},
		{"beta", goStub("go version go1.27beta1 linux/amd64", "auto", "")},
		{"unparsable", goStub("go version devel linux/amd64", "auto", "")},
		{"bad minor", goStub("go version go1.x linux/amd64", "auto", "")},
		{"short output", goStub("go", "auto", "")},
		{"old, toolchain off", goStub("go version go1.22.0 linux/amd64", "off", cache)},
		{"old, pinned toolchain", goStub("go version go1.22.0 linux/amd64", "go1.25.3+auto", cache)},
		{"old, old pin, cached toolchain", goStub("go version go1.22.0 linux/amd64", "go1.22.0+path", cache)},
		{"old, cached without patch", goStub("go version go1.22.0 linux/amd64", "auto", short)},
		{"old, empty modcache setting", goStub("go version go1.22.0 linux/amd64", "auto", "")},
		{"old, unreadable modcache", goStub("go version go1.22.0 linux/amd64", "auto", filepath.Join(cache, "nope"))},
	} {
		bin, _ := hermetic(t)
		if c.body != "" {
			stub(t, bin, "go", c.body)
		}
		fmt.Fprintf(&out, "[%s]\n%s", c.name, asJSON(t, checkGo()))
	}
	golden(t, "check-go", out.String())
}

func TestIsGoMinVersion(t *testing.T) {
	for ver, want := range map[string]bool{"1.25": true, "1.25rc1": true, "1.24.9": false, "2.0": true, "1": false, "x.1": false, "1.x": false} {
		if got := isGoMinVersion(ver, 1, 25); got != want {
			t.Errorf("isGoMinVersion(%q) = %t", ver, got)
		}
	}
}

func TestCheckNpmAndDockerGolden(t *testing.T) {
	var out strings.Builder
	for _, c := range []struct{ name, npm, docker string }{
		{"missing", "", ""},
		{"old npm, daemon down", "echo 6.0.0", `case "$1" in --version) echo "Docker version 1.0, build x";; *) exit 1;; esac`},
		{"current, image built", "echo 10.0.0", dockerStub},
		{"image absent", "echo 7", `case "$1" in --version) echo "Docker version 1.0";; info) ;; image) echo '[]';; esac`},
	} {
		bin, _ := hermetic(t)
		if c.npm != "" {
			stub(t, bin, "npm", c.npm)
			stub(t, bin, "docker", c.docker)
		}
		fmt.Fprintf(&out, "[%s]\n%s%s%s", c.name, asJSON(t, checkNpm()), asJSON(t, checkDocker()), asJSON(t, New().checkDocker()))
	}
	golden(t, "check-npm-docker", out.String())
}

func TestCheckAllDependenciesGolden(t *testing.T) {
	bin, _ := hermetic(t)
	stub(t, bin, "apt", `case "$3" in
build-essential) echo "build-essential/stable 12.9 amd64 [installed]";;
pkg-config) echo "pkg-config/stable 1.8 amd64 [installed]";;
libgtk-4-dev) echo "libgtk-4-dev/stable 4.8 amd64";;
esac`)
	stub(t, bin, "gcc", `echo "gcc (Debian 12.2.0-14) 12.2.0"; echo more`)
	// A binary named like a dependency counts as installed.
	stub(t, bin, "gtk4", "exit 0")
	stub(t, bin, "go", goStub("go version go1.26.0 linux/amd64", "auto", ""))
	w := New()
	golden(t, "check-all", describe(t, call(t, w, "GET", "/api/dependencies/check", "")))
	if len(w.state.Dependencies) == 0 {
		t.Error("dependencies were not stored in the state")
	}
}

func TestMobileDependenciesGolden(t *testing.T) {
	var out strings.Builder
	run := func(name string, setup func(t *testing.T, bin, home string)) {
		t.Run(name, func(t *testing.T) {
			bin, home := hermetic(t)
			setup(t, bin, home)
			response := call(t, New(), "GET", "/api/dependencies/mobile?ios=true&android=true", "")
			fmt.Fprintf(&out, "[%s]\n%s", name, describe(t, response, home))
		})
	}
	javaStub := func(version string) string { return fmt.Sprintf(`echo 'openjdk version "%s" 2023' >&2`, version) }
	run("java home, sdk not exported, no avd", func(t *testing.T, bin, home string) {
		jdk := filepath.Join(home, "jdk")
		stub(t, filepath.Join(jdk, "bin"), "java", javaStub("21.0.1"))
		t.Setenv("JAVA_HOME", jdk)
		sdk := filepath.Join(home, "Android", "Sdk")
		if err := os.MkdirAll(filepath.Join(sdk, "platform-tools"), 0o755); err != nil {
			t.Fatal(err)
		}
		stub(t, filepath.Join(sdk, "emulator"), "emulator", "")
	})
	run("java home in shell config, everything ready", func(t *testing.T, bin, home string) {
		jdk := filepath.Join(home, "jdk")
		stub(t, filepath.Join(jdk, "bin"), "java", javaStub("17.0.9"))
		t.Setenv("JAVA_HOME", jdk)
		write(t, filepath.Join(home, ".bashrc"), "export JAVA_HOME=x\nexport ANDROID_HOME=y\n")
		sdk := filepath.Join(home, "Android", "Sdk")
		for _, dir := range []string{"cmdline-tools", "ndk/26"} {
			if err := os.MkdirAll(filepath.Join(sdk, dir), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		stub(t, filepath.Join(sdk, "emulator"), "emulator", "echo pixel")
	})
	run("old java on PATH, sdkmanager", func(t *testing.T, bin, home string) {
		stub(t, bin, "java", javaStub("11.0.2"))
		stub(t, bin, "apt-get", "")
		stub(t, bin, "sdkmanager", "")
		t.Setenv("ANDROID_HOME", filepath.Join(home, "none"))
	})
	golden(t, "mobile", out.String())
}

func TestJDKMissing(t *testing.T) {
	for tool, want := range map[string]string{
		"apt-get": "sudo apt-get install -y openjdk-21-jdk",
		"dnf":     "sudo dnf install -y java-21-openjdk-devel",
		"pacman":  "sudo pacman -S --noconfirm jdk-openjdk",
		"none":    "",
	} {
		bin, _ := hermetic(t)
		stub(t, bin, tool, "")
		if got := jdkInstallCommand(); got != want {
			t.Errorf("%s: %q", tool, got)
		}
		if findJDKHome() != "" {
			continue // the host has a system JDK under a globbed location
		}
		got := checkJDK()
		if got.Status != "not_installed" || got.InstallCommand != want {
			t.Errorf("%s: %+v", tool, got)
		}
		if want != "" && !isCommandAllowed(strings.Fields(want)) {
			t.Errorf("wizard would refuse to run %q", want)
		}
	}
}

func TestSmallHelpers(t *testing.T) {
	for in, want := range map[string]int{"21.0.1": 21, "1.8": 1, "x": 0, "": 0} {
		if got := leadingInt(in); got != want {
			t.Errorf("leadingInt(%q) = %d", in, got)
		}
	}
	dir := t.TempDir()
	if dirExists("") || !dirExists(dir) || fileExists(dir) || hasSubdir(filepath.Join(dir, "no")) || hasSubdir(dir) {
		t.Error("file helpers changed")
	}
	if osLabel() != "Linux" {
		t.Errorf("osLabel = %s", osLabel())
	}
	hermetic(t)
	t.Setenv("ANDROID_HOME", "  ")
	t.Setenv("ANDROID_SDK_ROOT", "/sdk-root")
	if androidSDKRoot() != "/sdk-root" {
		t.Errorf("sdk root = %q", androidSDKRoot())
	}
}
