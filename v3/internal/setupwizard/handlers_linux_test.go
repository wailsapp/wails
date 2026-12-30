//go:build linux

package setupwizard

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestInstallHandlerGolden(t *testing.T) {
	bin, _ := hermetic(t)
	log := filepath.Join(t.TempDir(), "argv")
	record := fmt.Sprintf(`printf '%%s\n' "${0##*/} $*" >> '%s'`, log)
	for _, name := range []string{"sudo", "pkexec", "doas", "apt", "brew"} {
		stub(t, bin, name, record+"\necho ran")
	}
	stub(t, bin, "dnf", record+"\necho broke >&2; exit 4")
	// Nothing below may run unless every executable resolves to a stub.
	for _, name := range []string{"sudo", "pkexec", "doas", "apt", "dnf", "brew"} {
		if got, err := exec.LookPath(name); err != nil || got != filepath.Join(bin, name) {
			t.Fatalf("%s resolves to %q %v", name, got, err)
		}
	}
	var out strings.Builder
	for _, body := range []string{
		`{"command":"sudo apt install libgtk-4-dev"}`,
		`{"command":"pkexec apt install gcc"}`,
		`{"command":"doas apt install gcc"}`,
		`{"command":"brew install --cask x"}`,
		`{"command":"dnf install -y gtk4-devel"}`,
		`{"command":"zypper in gcc"}`,
		`{"command":"apt remove gcc"}`,
		`{"command":""}`,
		`{"command":"apt install x","extra":1}`,
		`{`,
		`{"command":"` + strings.Repeat("x", 5000) + `"}`,
	} {
		shown := body
		if len(shown) > 100 {
			shown = shown[:100]
		}
		fmt.Fprintf(&out, "> %s\n%s", shown, describe(t, call(t, New(), "POST", "/api/dependencies/install", body), bin))
	}
	fmt.Fprintf(&out, "> GET\n%s", describe(t, call(t, New(), "GET", "/api/dependencies/install", "")))
	fmt.Fprintf(&out, "executed:\n%s", read(t, log))
	golden(t, "install", out.String())
}

func TestInstallShapeGolden(t *testing.T) {
	var out strings.Builder
	for _, command := range []string{
		"apt install a", "apt install -y a", "apt-get install -y a", "apt-get install a b", "apk add a", "apk install a",
		"dnf install -y a", "yum install a", "rpm-ostree install a", "rpm-ostree install -y a",
		"pacman -S a", "pacman -S --noconfirm a", "pacman -R a", "pacman -S --noconfirm", "zypper in a", "zypper install a",
		"eopkg it a", "nix-env -iA a", "nix-env -e a", "xbps-install -Sy a", "xbps-install a", "emerge a", "emerge --unmerge a",
		"brew install a", "brew install --cask a", "brew install --cask", "brew uninstall a", "port install a", "snap install a",
		"flatpak install a", "winget install a", "choco install a", "scoop install a", "sdkmanager --install a;1", "sdkmanager a",
		"xcodebuild -downloadPlatform iOS", "xcodebuild -downloadPlatform tvOS", "xcode-select --install", "xcode-select -r",
		"sudo brew install a", "sudo apt", "sudo sudo apt install a", "apt", "rm -rf x",
	} {
		safe, elevated, args, ok := getSafeCommand(strings.Fields(command))
		fmt.Fprintf(&out, "%-40s %t %q %q %q\n", command, ok, safe, elevated, args)
	}
	golden(t, "install-shapes", out.String())
}

func TestOriginCheck(t *testing.T) {
	for _, c := range []struct {
		own, origin string
		want        bool
	}{
		{"", "", true}, {"", "http://x", false}, {"http://127.0.0.1:1", "http://localhost:1", true},
		{"http://127.0.0.1:1", "http://127.0.0.1:1", true}, {"http://127.0.0.1:1", "http://127.0.0.1:2", false},
	} {
		w := New()
		w.origin = c.own
		request, _ := http.NewRequest("POST", "/", nil)
		request.Header.Set("Origin", c.origin)
		if got := w.isWizardOrigin(request); got != c.want {
			t.Errorf("%+v = %t", c, got)
		}
	}
}

func TestStateAndReportBugGolden(t *testing.T) {
	hermetic(t)
	w := New()
	w.state.System = SystemInfo{OS: "os", Arch: "arch", WailsVersion: "w", GoVersion: "g", HomeDir: "/h"}
	w.state.StartTime = time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	var out strings.Builder
	out.WriteString(describe(t, call(t, w, "GET", "/api/state", "")))
	out.WriteString(describe(t, call(t, w, "GET", "/api/report-bug", "")))
	out.WriteString(describe(t, call(t, w, "GET", "/api/report-bug?step=docker", "")))
	golden(t, "state-report-bug", out.String())
}

func TestCompleteAndClose(t *testing.T) {
	for _, building := range []bool{false, true} {
		for _, path := range []string{"/api/complete", "/api/close"} {
			w := New()
			if building {
				w.dockerStatus.PullStatus = "pulling"
			}
			body := decode(t, call(t, w, "POST", path, "").Body)
			if body["dockerBuilding"] != building {
				t.Errorf("%s: %v", path, body)
			}
			if path == "/api/close" {
				if _, ok := body["message"]; ok != building || body["status"] != "closing" {
					t.Errorf("close: %v", body)
				}
				<-w.shutdown
			} else {
				if body["status"] != "complete" || body["duration"] == "" {
					t.Errorf("complete: %v", body)
				}
				<-w.done
			}
		}
	}
}

func TestRoutesGolden(t *testing.T) {
	var out strings.Builder
	for _, path := range []string{"/api/nope", "/", "/some/spa/route", "/favicon.ico", "/wails-logo.png", "/digital_wales_master.webp", "/assets/apple-sdk-license.pdf", "/api/init", "/api/wake/setup", "/api/signing/notarize/status"} {
		r := call(t, New(), "GET", path, "")
		fmt.Fprintf(&out, "%s %d %s\n", path, r.Code, r.Header().Get("Content-Type"))
	}
	golden(t, "routes", out.String())
	for path, want := range map[string]string{"a.mjs": "text/javascript; charset=utf-8", "a.json": "application/json", "a.png": "image/png", "a.ico": "image/x-icon", "a.woff2": "font/woff2", "a.woff": "font/woff"} {
		if got := staticContentType(path); got != want {
			t.Errorf("%s = %q", path, got)
		}
	}
}

func TestDefaultsHandlersGolden(t *testing.T) {
	_, home := hermetic(t)
	var out strings.Builder
	w := New()
	step := func(method, path, body string) {
		fmt.Fprintf(&out, "> %s %s %s\n%s", method, path, body, describe(t, call(t, w, method, path, body), home))
	}
	step("GET", "/api/defaults", "")
	stub(t, os.Getenv("PATH"), "git", `echo "Git Person"`)
	step("GET", "/api/defaults", "")
	step("POST", "/api/defaults", `{"author":{"company":"Acme"}}`)
	step("POST", "/api/signing", `{"darwin":{"identity":"me"},"linux":{"gpgKeyID":"K"}}`)
	step("GET", "/api/signing", "")
	// Posting part of the defaults keeps the rest.
	step("POST", "/api/defaults", `{"author":{"name":"N"}}`)
	step("GET", "/api/defaults", "")
	step("POST", "/api/defaults", "{")
	step("POST", "/api/signing", "{")
	step("PUT", "/api/defaults", "")
	step("PUT", "/api/signing", "")
	breakDefaults(t)
	codes := []int{
		call(t, w, "GET", "/api/defaults", "").Code, call(t, w, "POST", "/api/defaults", "{}").Code,
		call(t, w, "GET", "/api/signing", "").Code, call(t, w, "POST", "/api/signing", "{}").Code,
	}
	fmt.Fprintf(&out, "broken config: %v\n", codes)
	if !strings.Contains(call(t, w, "GET", "/api/signing/status", "").Body.String(), `"configError"`) {
		t.Error("status does not report the broken config")
	}
	golden(t, "defaults", out.String())
}

func TestDefaultsSaveFailure(t *testing.T) {
	hermetic(t)
	blockDefaults(t)
	for _, path := range []string{"/api/defaults", "/api/signing"} {
		if got := call(t, New(), "POST", path, "{}"); got.Code != 500 {
			t.Errorf("%s: %d %s", path, got.Code, got.Body.String())
		}
	}
}

const gpgStub = `case "$*" in
*--with-colons*) echo "sec:u:4096:1:ABCDEF0123456789:1:::u:::sc:"; echo "uid:u::::1::H::Old <a@b.c>:"; echo "sec:u:4096:1:0123456789ABCDEF:1:::u:::sc:"; echo "uid:u::::1::H::New <a@b.c>:";;
*--gen-key*) echo "$*" >> "$HOME/gpg.log"; while read -r line; do echo "$line"; done < "$5" > "$HOME/params";;
*--export-secret-keys*) echo "$*" >> "$HOME/gpg.log"; echo PRIVATE;;
*--export*) echo PUBLIC;;
esac`

func TestSigningStatusGolden(t *testing.T) {
	bin, home := hermetic(t)
	var out strings.Builder
	status := func(name string) {
		fmt.Fprintf(&out, "[%s]\n%s", name, describe(t, call(t, New(), "GET", "/api/signing/status", ""), home))
	}
	status("no tools")
	stub(t, bin, "gpg2", gpgStub)
	stub(t, bin, "openssl", "")
	status("keyring")
	config := GlobalDefaults{}
	config.Signing.Darwin.Identity = "me"
	config.Signing.Darwin.APIKeyID = "api"
	config.Signing.Windows.Thumbprint = "ff"
	config.Signing.Linux.GPGKeyID = "CONFIGURED"
	if err := SaveGlobalDefaults(config); err != nil {
		t.Fatal(err)
	}
	status("configured")
	config.Signing.Windows.Thumbprint = ""
	config.Signing.Windows.CloudProvider = "azure"
	config.Signing.Windows.TimestampServer = "http://ts.invalid"
	if err := SaveGlobalDefaults(config); err != nil {
		t.Fatal(err)
	}
	status("cloud")
	golden(t, "signing-status", out.String())
	stub(t, bin, "gpg2", "exit 1")
	if listGPGSecretKeys() != nil || getMacOSSigningIdentities() != nil {
		t.Error("expected no keys or identities")
	}
}

func TestGPGCreateAndExportGolden(t *testing.T) {
	bin, home := hermetic(t)
	var out strings.Builder
	step := func(method, path, body string) {
		fmt.Fprintf(&out, "> %s %s %s\n%s", method, path, body, describe(t, call(t, New(), method, path, body), home))
	}
	step("POST", "/api/signing/gpg/create", "{}")
	step("POST", "/api/signing/gpg/export", "{}")
	stub(t, bin, "gpg", gpgStub)
	step("GET", "/api/signing/gpg/create", "")
	step("GET", "/api/signing/gpg/export", "")
	step("POST", "/api/signing/gpg/create", "{")
	step("POST", "/api/signing/gpg/create", `{"name":"a","email":"nope"}`)
	step("POST", "/api/signing/gpg/export", "{")
	step("POST", "/api/signing/gpg/export", "{}")
	step("POST", "/api/signing/gpg/export", `{"keyID":"../evil"}`)
	step("POST", "/api/signing/gpg/create", `{"name":"N","email":"a@b.c","passphrase":"\nse\ncret\n"}`)
	out.WriteString("params:\n" + read(t, filepath.Join(home, "params")))
	step("POST", "/api/signing/gpg/create", `{"name":"N","email":"a@b.c"}`)
	out.WriteString("params:\n" + read(t, filepath.Join(home, "params")))
	step("POST", "/api/signing/gpg/export", `{}`)
	step("POST", "/api/signing/gpg/export", `{"keyID":"ABCDEF0123456789","passphrase":"p"}`)
	argv := read(t, filepath.Join(home, "gpg.log"))
	for _, line := range strings.Split(argv, "\n") {
		if strings.Contains(line, "--gen-key") {
			line = line[:strings.LastIndex(line, " ")] + " PARAMFILE"
		}
		out.WriteString(line + "\n")
	}
	golden(t, "gpg", out.String())
	for _, name := range []string{"0123456789ABCDEF.asc", "0123456789ABCDEF.pub.asc"} {
		if _, err := os.Stat(filepath.Join(home, ".wails", "signing", name)); err != nil {
			t.Error(err)
		}
	}
}

func TestGPGFailures(t *testing.T) {
	bin, home := hermetic(t)
	stub(t, bin, "gpg", `echo "gpg: error: nope" >&2; exit 2`)
	for path, body := range map[string]string{
		"/api/signing/gpg/create": `{"name":"N","email":"a@b.c"}`,
		"/api/signing/gpg/export": `{"keyID":"ABCDEF0123456789"}`,
	} {
		got := decode(t, call(t, New(), "POST", path, body).Body)
		if got["success"] != false || got["error"] == "" {
			t.Errorf("%s: %v", path, got)
		}
		if path == "/api/signing/gpg/export" && got["needsPassphrase"] != true {
			t.Errorf("export: %v", got)
		}
	}
	stub(t, bin, "gpg", gpgStub)
	blockDefaults(t)
	for path, body := range map[string]string{
		"/api/signing/gpg/create": `{"name":"N","email":"a@b.c"}`,
		"/api/signing/gpg/export": `{"keyID":"ABCDEF0123456789"}`,
	} {
		got := decode(t, call(t, New(), "POST", path, body).Body)
		if !strings.Contains(fmt.Sprint(got["error"]), "failed to save config") {
			t.Errorf("%s: %v (%s)", path, got, home)
		}
	}
	t.Setenv("TMPDIR", filepath.Join(home, "missing"))
	got := decode(t, call(t, New(), "POST", "/api/signing/gpg/create", `{"name":"N","email":"a@b.c"}`).Body)
	if !strings.HasPrefix(fmt.Sprint(got["error"]), "Failed to create temp dir") {
		t.Errorf("tmp: %v", got)
	}
}

const opensslStub = `echo "$1 pass=$WAILS_PFX_PASS" >> "$HOME/openssl.log"
echo "$*" >> "$HOME/openssl.argv"
while [ $# -gt 0 ]; do [ "$1" = "-out" ] && echo data > "$2"; shift; done`

func TestWindowsCertGolden(t *testing.T) {
	bin, home := hermetic(t)
	var out strings.Builder
	step := func(method, body string) {
		fmt.Fprintf(&out, "> %s %s\n%s", method, body, describe(t, call(t, New(), method, "/api/signing/windows/create-cert", body), home))
	}
	step("POST", "{}")
	stub(t, bin, "openssl", opensslStub)
	step("GET", "")
	step("POST", "{")
	step("POST", `{"commonName":" /=\n "}`)
	step("POST", `{"commonName":"Me"}`)
	step("POST", `{"commonName":"Me/O=Evil","password":"hunter2"}`)
	argv := read(t, filepath.Join(home, "openssl.argv"))
	if strings.Contains(argv, "hunter2") || !strings.Contains(argv, "/CN=MeOEvil ") {
		t.Errorf("argv = %s", argv)
	}
	out.WriteString(read(t, filepath.Join(home, "openssl.log")))
	config, err := LoadGlobalDefaults()
	if err != nil || config.Signing.Windows.CertificatePath != filepath.Join(home, ".wails", "signing", "wails-codesign-selfsigned.pfx") {
		t.Errorf("config = %+v %v", config.Signing.Windows, err)
	}
	stub(t, bin, "openssl", `echo "noise"; echo "req: failed badly"; echo tail; exit 1`)
	step("POST", `{"commonName":"Me","password":"p"}`)
	stub(t, bin, "openssl", `[ "$1" = pkcs12 ] && { echo last line; exit 1; }; exit 0`)
	step("POST", `{"commonName":"Me","password":"p"}`)
	stub(t, bin, "openssl", opensslStub)
	blockDefaults(t)
	step("POST", `{"commonName":"Me","password":"p"}`)
	t.Setenv("TMPDIR", filepath.Join(home, "missing"))
	got := decode(t, call(t, New(), "POST", "/api/signing/windows/create-cert", `{"commonName":"Me","password":"p"}`).Body)
	if !strings.HasPrefix(fmt.Sprint(got["error"]), "Failed to create temp dir") {
		t.Errorf("tmp: %v", got)
	}
	blocked := filepath.Join(home, "file")
	write(t, blocked, "")
	t.Setenv("HOME", blocked)
	got = decode(t, call(t, New(), "POST", "/api/signing/windows/create-cert", `{"commonName":"Me","password":"p"}`).Body)
	if !strings.HasPrefix(fmt.Sprint(got["error"]), "cannot create signing directory") {
		t.Errorf("home: %v", got)
	}
	t.Setenv("HOME", "")
	if _, err := signingOutputDir(); err == nil {
		t.Error("expected an error without HOME")
	}
	golden(t, "windows-cert", out.String())
}

func TestInitSystemInfo(t *testing.T) {
	bin, home := hermetic(t)
	stub(t, bin, "git", `case "$2" in user.name) echo Name;; user.email) echo e@x;; esac`)
	w := New()
	w.initSystemInfo()
	s := w.state.System
	if s.OS != "linux" || s.HomeDir != home || s.GitName != "Name" || s.GitEmail != "e@x" || s.Details == nil || s.GoVersion == "" {
		t.Errorf("system = %+v", s)
	}
	data, _ := json.Marshal(s)
	var keys map[string]any
	if err := json.Unmarshal(data, &keys); err != nil {
		t.Fatal(err)
	}
	var names []string
	for k := range keys {
		names = append(names, k)
	}
	sort.Strings(names)
	if got := strings.Join(names, ","); !strings.HasPrefix(got, "arch,details,gitEmail,gitName,goVersion,homeDir,os,osName,") {
		t.Errorf("keys = %s", got)
	}
}

// Run opens the "browser" (a stub that records the URL) and blocks until closed.
func TestRunAndRunInit(t *testing.T) {
	for _, mode := range []string{"run", "init", "no browser"} {
		bin, home := hermetic(t)
		urlFile := filepath.Join(home, "url")
		if mode != "no browser" {
			stub(t, bin, "xdg-open", fmt.Sprintf(`echo "$1" > '%s'`, urlFile))
			if got, err := exec.LookPath("xdg-open"); err != nil || got != filepath.Join(bin, "xdg-open") {
				t.Fatalf("xdg-open resolves to %q %v", got, err)
			}
		}
		w := New()
		if mode == "init" {
			w = NewInitWizard(InitData{ProjectName: "p", BaseDir: home})
		}
		reader, writer, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		stdout := os.Stdout
		os.Stdout = writer
		type result struct {
			data *InitData
			err  error
		}
		finished := make(chan result, 1)
		go func() {
			data, err := w.RunInit()
			finished <- result{data, err}
		}()
		var printed strings.Builder
		buf := make([]byte, 512)
		for !strings.Contains(printed.String(), "\n") || (mode == "no browser" && !strings.Contains(printed.String(), "Please open")) {
			n, err := reader.Read(buf)
			if err != nil {
				break
			}
			printed.Write(buf[:n])
		}
		url := strings.Fields(strings.TrimPrefix(printed.String(), "Setup wizard running at "))[0]
		if mode != "no browser" {
			waitFor(t, func() bool { data, _ := os.ReadFile(urlFile); return strings.TrimSpace(string(data)) == url })
		}
		path, body := "/api/close", ""
		if mode == "init" {
			path, body = "/api/init/create", `{"projectName":"chosen"}`
		}
		response, err := http.Post(url+path, "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		got := <-finished
		os.Stdout = stdout
		writer.Close()
		rest, _ := io.ReadAll(reader)
		reader.Close()
		printed.Write(rest)
		if got.err != nil || (got.data != nil) != (mode == "init") {
			t.Errorf("%s: %+v %v", mode, got.data, got.err)
		}
		want := "Setup wizard closed."
		if mode == "init" {
			want = "Setup completed successfully!"
			if got.data != nil && (got.data.ProjectName != "chosen" || got.data.BaseDir != home) {
				t.Errorf("result = %+v", got.data)
			}
		}
		if !strings.Contains(printed.String(), want) {
			t.Errorf("%s printed %q", mode, printed.String())
		}
	}
}
