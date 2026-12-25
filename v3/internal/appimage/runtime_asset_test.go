package appimage

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestRuntimeAssetOverridesValidateTarget(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "runtime")
	if err := os.WriteFile(file, minimalELF("amd64", true), 0755); err != nil {
		t.Fatal(err)
	}
	options := Options{Root: root, RuntimePath: "runtime", Arch: "amd64"}
	got, err := options.PrepareRuntime(t.Context())
	if err != nil || got != file {
		t.Fatalf("runtime=%s err=%v", got, err)
	}
	for _, arch := range []string{"arm64", "unknown"} {
		options.Arch = arch
		if _, err := options.PrepareRuntime(t.Context()); err == nil {
			t.Fatalf("accepted %s runtime", arch)
		}
	}
}

func TestRuntimeDownloadRejectsUnpinnedBytes(t *testing.T) {
	options := Options{Root: t.TempDir(), Arch: "amd64", Client: &http.Client{Transport: launcherDownloadTransport(func(request *http.Request) (*http.Response, error) {
		if request.Header.Get("Accept") != "application/octet-stream" {
			t.Errorf("unexpected runtime request: %s, %v", request.URL, request.Header)
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader("untrusted bytes"))}, nil
	})}}
	if _, err := options.PrepareRuntime(context.Background()); err == nil || !strings.Contains(err.Error(), "SHA256") {
		t.Fatalf("unexpected error: %v", err)
	}
	cache := filepath.Join(options.Root, ".wake/appimage-tools/amd64/runtime-"+runtimeAssets["amd64"].sha256)
	if _, err := os.Stat(cache); !os.IsNotExist(err) {
		t.Fatalf("invalid runtime retained: %v", err)
	}
}

func pinTestRuntime(t *testing.T, contents []byte) {
	t.Helper()
	original := runtimeAssets["amd64"]
	t.Cleanup(func() { runtimeAssets["amd64"] = original })
	pinned := original
	pinned.sha256 = fmt.Sprintf("%x", sha256.Sum256(contents))
	runtimeAssets["amd64"] = pinned
}

func runtimeClient(t *testing.T, handler http.HandlerFunc) *http.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	target, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Client{Transport: launcherDownloadTransport(func(request *http.Request) (*http.Response, error) {
		redirected := request.Clone(request.Context())
		redirected.URL.Scheme = target.Scheme
		redirected.URL.Host = target.Host
		redirected.Host = request.URL.Host
		return server.Client().Transport.RoundTrip(redirected)
	})}
}

func TestRuntimeDownloadDoesNotNeedTheRateLimitedAPI(t *testing.T) {
	contents := minimalELF("amd64", true)
	pinTestRuntime(t, contents)
	client := runtimeClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Host == "github.com" && r.URL.Path == "/AppImage/type2-runtime/releases/download/continuous/runtime-x86_64" {
			_, _ = w.Write(contents)
			return
		}
		http.Error(w, "API rate limit exceeded", http.StatusForbidden)
	})
	options := Options{Root: t.TempDir(), Arch: "amd64", Client: client}
	filename, err := options.PrepareRuntime(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filename)
	if err != nil || string(data) != string(contents) {
		t.Fatalf("runtime=%q err=%v", data, err)
	}
}

func TestRuntimeDownloadFollowsReleaseRedirect(t *testing.T) {
	contents := minimalELF("amd64", true)
	pinTestRuntime(t, contents)
	client := runtimeClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Host + r.URL.Path {
		case "github.com/AppImage/type2-runtime/releases/download/continuous/runtime-x86_64":
			http.Redirect(w, r, "https://release-assets.githubusercontent.com/runtime-x86_64", http.StatusFound)
		case "release-assets.githubusercontent.com/runtime-x86_64":
			_, _ = w.Write(contents)
		default:
			http.Error(w, "API rate limit exceeded", http.StatusForbidden)
		}
	})
	options := Options{Root: t.TempDir(), Arch: "amd64", Client: client}
	filename, err := options.PrepareRuntime(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filename)
	if err != nil || string(data) != string(contents) {
		t.Fatalf("runtime=%q err=%v", data, err)
	}
}

func TestRuntimeDownloadFallsBackToPinnedAssetID(t *testing.T) {
	for name, release := range map[string]http.HandlerFunc{
		"release asset replaced": func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("newer runtime")) },
		"release asset missing":  http.NotFound,
	} {
		t.Run(name, func(t *testing.T) {
			contents := minimalELF("amd64", true)
			pinTestRuntime(t, contents)
			client := runtimeClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Host == "api.github.com" && r.URL.Path == "/repos/AppImage/type2-runtime/releases/assets/657374641" {
					_, _ = w.Write(contents)
					return
				}
				release(w, r)
			})
			options := Options{Root: t.TempDir(), Arch: "amd64", Client: client}
			filename, err := options.PrepareRuntime(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filename)
			if err != nil || string(data) != string(contents) {
				t.Fatalf("runtime=%q err=%v", data, err)
			}
		})
	}
}

func TestRuntimeRefreshKeepsCacheWhenNoSourceHasPinnedBytes(t *testing.T) {
	contents := minimalELF("amd64", true)
	pinTestRuntime(t, contents)
	var replaced atomic.Bool
	client := runtimeClient(t, func(w http.ResponseWriter, r *http.Request) {
		if !replaced.Load() {
			_, _ = w.Write(contents)
			return
		}
		if r.Host == "github.com" {
			_, _ = w.Write([]byte("newer runtime"))
			return
		}
		http.Error(w, "API rate limit exceeded", http.StatusForbidden)
	})
	options := Options{Root: t.TempDir(), Arch: "amd64", Client: client}
	filename, err := options.PrepareRuntime(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	replaced.Store(true)
	options.ForceTools = true
	_, err = options.PrepareRuntime(t.Context())
	if err == nil || !strings.Contains(err.Error(), "SHA256") || !strings.Contains(err.Error(), "403 Forbidden") {
		t.Fatalf("unexpected error: %v", err)
	}
	data, err := os.ReadFile(filename)
	if err != nil || string(data) != string(contents) {
		t.Fatalf("cached runtime lost: %q, %v", data, err)
	}
}

func TestRuntimeCacheSurvivesCancelledVerification(t *testing.T) {
	contents := minimalELF("amd64", true)
	pinTestRuntime(t, contents)
	client := runtimeClient(t, func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(contents) })
	options := Options{Root: t.TempDir(), Arch: "amd64", Client: client}
	filename, err := options.PrepareRuntime(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	ctx := &cancelledAfterFirstCheck{Context: t.Context()}
	if _, err = options.PrepareRuntime(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("unexpected error: %v", err)
	}
	if data, err := os.ReadFile(filename); err != nil || string(data) != string(contents) {
		t.Fatalf("cached runtime lost: %q, %v", data, err)
	}
}

type cancelledAfterFirstCheck struct {
	context.Context
	checks int
}

func (ctx *cancelledAfterFirstCheck) Err() error {
	ctx.checks++
	if ctx.checks > 1 {
		return context.Canceled
	}
	return nil
}
