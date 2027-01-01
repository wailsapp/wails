package keygen

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/updater"
)

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestFailurePaths(t *testing.T) {
	var query url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		switch {
		case strings.HasSuffix(path, "/1.0.0/upgrade"):
			query = r.URL.Query()
			w.WriteHeader(204)
		case strings.HasSuffix(path, "/garbage/upgrade"):
			_, _ = io.WriteString(w, "{")
		case strings.HasSuffix(path, "/nodata/upgrade"):
			_, _ = io.WriteString(w, "{}")
		case strings.HasSuffix(path, "/teapot/upgrade"):
			w.WriteHeader(418)
			_, _ = io.WriteString(w, `{"errors":[{"title":"T","detail":"D","code":"C"}]}`)
		case strings.HasSuffix(path, "/noartifact/upgrade"):
			_, _ = io.WriteString(w, `{"data":{"id":"r1","attributes":{"version":"2"}}}`)
		case strings.HasSuffix(path, "/listfails/upgrade"):
			_, _ = io.WriteString(w, `{"data":{"id":"bad","attributes":{"version":"2"}}}`)
		case strings.HasSuffix(path, "/releases/r1/artifacts"):
			_, _ = io.WriteString(w, `{"data":[]}`)
		case strings.HasSuffix(path, "/releases/bad/artifacts"):
			_, _ = io.WriteString(w, `{`)
		case strings.HasSuffix(path, "/artifacts/short"):
			w.Header().Set("Content-Length", "10")
			_, _ = io.WriteString(w, "abc")
		case strings.HasSuffix(path, "/artifacts/ok"):
			_, _ = io.WriteString(w, "abc")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	ctx := context.Background()
	p, err := New(Config{Account: "acct", BaseURL: server.URL, Product: "p", Package: "k", Channel: "beta"})
	require.NoError(t, err)
	assert.Equal(t, "keygen.sh", p.Name())
	defaults, err := New(Config{Account: "acct"})
	require.NoError(t, err)
	assert.Equal(t, "https://api.keygen.sh", defaults.base)

	check := func(version string) (*updater.Release, error) {
		return p.Check(ctx, updater.CheckRequest{CurrentVersion: version, Platform: "linux", Arch: "amd64"})
	}
	_, err = check("")
	assert.EqualError(t, err, "keygen: CurrentVersion is required")
	release, err := check("1.0.0")
	assert.NoError(t, err)
	assert.Nil(t, release)
	assert.Equal(t, url.Values{"product": {"p"}, "package": {"k"}, "channel": {"beta"}}, query)
	release, err = check("nodata")
	assert.NoError(t, err)
	assert.Nil(t, release)
	_, err = check("garbage")
	assert.ErrorContains(t, err, "keygen: decode upgrade: ")
	_, err = check("teapot")
	assert.EqualError(t, err, "keygen: 418 T: D (C)")
	_, err = check("noartifact")
	assert.EqualError(t, err, "keygen: release 2 has no artifact for linux/amd64")
	_, err = check("listfails")
	assert.ErrorContains(t, err, "keygen: decode artifacts: ")

	artifact := func(id string) *updater.Release {
		return &updater.Release{Metadata: map[string]any{"keygen.artifact.id": id}}
	}
	assert.EqualError(t, p.Download(ctx, nil, io.Discard, nil), "keygen: nil release")
	assert.EqualError(t, p.Download(ctx, &updater.Release{}, io.Discard, nil), "keygen: release missing artifact id and filename")
	assert.Error(t, p.Download(ctx, artifact("absent"), io.Discard, nil))
	assert.ErrorIs(t, p.Download(ctx, artifact("ok"), failingWriter{}, nil), io.ErrClosedPipe)
	assert.ErrorIs(t, p.Download(ctx, artifact("short"), io.Discard, nil), io.ErrUnexpectedEOF)

	dead, err := New(Config{Account: "a", BaseURL: "http://127.0.0.1:1"})
	require.NoError(t, err)
	_, err = dead.Check(ctx, updater.CheckRequest{CurrentVersion: "1"})
	assert.Error(t, err)
	assert.Error(t, dead.Download(ctx, artifact("x"), io.Discard, nil))
}

func TestHelpers(t *testing.T) {
	assert.EqualError(t, &APIError{StatusCode: 500, Title: "T"}, "keygen: 500 T")
	assert.Nil(t, buildVerification("", ""))
	assert.Nil(t, decodeKeygenB64("!!"))
	for _, tc := range []struct {
		published, want string
		match           bool
	}{
		{"x64", "amd64", true}, {"x86_64", "amd64", true}, {"i386", "386", true}, {"x86", "386", true},
		{"ia32", "386", true}, {"x", "riscv64", false},
	} {
		assert.Equal(t, tc.match, archMatches(tc.published, tc.want), "%+v", tc)
	}
}
