//go:build linux

package setupwizard

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// hermetic gives one test its own empty PATH, HOME, XDG and temp directories.
func hermetic(t *testing.T) (bin, home string) {
	t.Helper()
	bin, home = newPath(t), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("TMPDIR", t.TempDir())
	return bin, home
}

// call sends one request through the real route table.
func call(t *testing.T, w *Wizard, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	w.setupRoutes(mux)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(method, path, strings.NewReader(body)))
	return response
}

// describe renders a response with host specific directories removed.
func describe(t *testing.T, r *httptest.ResponseRecorder, scrub ...string) string {
	t.Helper()
	body := strings.TrimSpace(r.Body.String())
	var pretty bytes.Buffer
	if json.Indent(&pretty, []byte(body), "", "  ") == nil {
		body = pretty.String()
	}
	for i, dir := range scrub {
		body = strings.ReplaceAll(body, dir, fmt.Sprintf("$DIR%d", i))
	}
	return fmt.Sprintf("%d %s\n%s\n", r.Code, strings.Split(r.Header().Get("Content-Type"), ";")[0], body)
}

func asJSON(t *testing.T, v any) string {
	t.Helper()
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return string(data) + "\n"
}

func decode(t *testing.T, r io.Reader) map[string]any {
	t.Helper()
	var v map[string]any
	if err := json.NewDecoder(r).Decode(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// breakDefaults leaves an unparsable defaults.yaml behind.
func breakDefaults(t *testing.T) {
	t.Helper()
	write(t, filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "wails", "defaults.yaml"), ":\n\t- [")
}

// blockDefaults makes saving the defaults fail while loading still succeeds.
func blockDefaults(t *testing.T) {
	t.Helper()
	if os.Getuid() == 0 {
		t.Skip("permissions are not enforced for root")
	}
	dir := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "wails")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0o755) })
}

// dockerStub behaves like a docker CLI with a running daemon and built image.
const dockerStub = `case "$*" in
--version) echo "Docker version 27.0.1, build abc";;
info) echo ok;;
"image inspect "*) echo '[{}]';;
"images "*) echo "1.2GB";;
*"org.opencontainers.image.version"*) echo "v9";;
*"io.wails.sdk.version"*) echo "14.5";;
"pull "*) echo "latest: Pulling from x"; echo done;;
*) exit 1;;
esac`
