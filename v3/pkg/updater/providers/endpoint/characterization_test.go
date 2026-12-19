package endpoint

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/updater"
)

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestFailurePaths(t *testing.T) {
	manifests := map[string]string{
		"/garbage":   "{",
		"/new":       `{"schemaVersion":99,"version":"2.0.0"}`,
		"/noversion": `{}`,
		"/nourl":     `{"version":"2.0.0","artifacts":[{}]}`,
		"/badurl":    `{"version":"2.0.0","artifacts":[{"url":"ftp://h/x"}]}`,
		"/noasset":   `{"version":"2.0.0"}`,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if body, ok := manifests[r.URL.Path]; ok {
			_, _ = io.WriteString(w, body)
			return
		}
		switch r.URL.Path {
		case "/500":
			w.WriteHeader(500)
		case "/204":
			w.WriteHeader(204)
		case "/short":
			w.Header().Set("Content-Length", "10")
			_, _ = io.WriteString(w, "abc")
		case "/ok":
			_, _ = io.WriteString(w, "abc")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	ctx := context.Background()
	provider := func(url string) *Provider {
		p, err := New(Config{URL: url})
		require.NoError(t, err)
		return p
	}
	assert.Equal(t, "endpoint", provider(server.URL).Name())
	_, err := provider(server.URL).Check(ctx, updater.CheckRequest{})
	assert.EqualError(t, err, "endpoint: CurrentVersion is required")

	request := updater.CheckRequest{CurrentVersion: "1.0.0", Platform: "linux", Arch: "amd64"}
	for path, message := range map[string]string{
		"/garbage":   "endpoint: decode manifest: ",
		"/new":       "endpoint: manifest schemaVersion 99 is newer than supported version ",
		"/noversion": "endpoint: manifest missing version",
		"/nourl":     "endpoint: artifact for linux/amd64 has no url",
		"/badurl":    `endpoint: artifact url: unsupported scheme "ftp"`,
		"/noasset":   "endpoint: manifest 2.0.0 has no artifact for linux/amd64",
		"/500":       "endpoint: manifest request failed: HTTP 500",
	} {
		_, err := provider(server.URL+path).Check(ctx, request)
		assert.ErrorContains(t, err, message, path)
	}
	for _, path := range []string{"/204", "/absent"} {
		release, err := provider(server.URL+path).Check(ctx, request)
		assert.NoError(t, err)
		assert.Nil(t, release)
	}
	_, err = provider("http://127.0.0.1:1/m").Check(ctx, request)
	assert.ErrorContains(t, err, "endpoint: fetch manifest: ")

	p := provider(server.URL)
	release := func(url string) *updater.Release {
		return &updater.Release{Metadata: map[string]any{"endpoint.artifact.url": url}}
	}
	assert.EqualError(t, p.Download(ctx, nil, io.Discard, nil), "endpoint: release missing metadata")
	assert.EqualError(t, p.Download(ctx, &updater.Release{Metadata: map[string]any{}}, io.Discard, nil), "endpoint: release metadata missing artifact URL")
	assert.Error(t, p.Download(ctx, release("://bad"), io.Discard, nil))
	assert.ErrorContains(t, p.Download(ctx, release("http://127.0.0.1:1"), io.Discard, nil), "endpoint: download: ")
	assert.EqualError(t, p.Download(ctx, release(server.URL+"/absent"), io.Discard, nil), "endpoint: download: HTTP 404")
	assert.ErrorIs(t, p.Download(ctx, release(server.URL+"/ok"), failingWriter{}, nil), io.ErrClosedPipe)
	assert.ErrorIs(t, p.Download(ctx, release(server.URL+"/short"), io.Discard, nil), io.ErrUnexpectedEOF)
}

func TestMatchingAndDecodingHelpers(t *testing.T) {
	for _, tc := range []struct {
		published, want string
		match           bool
	}{
		{"LINUX", "linux", true}, {"osx", "darwin", true}, {"mac", "darwin", true}, {"macos", "darwin", true},
		{"win32", "windows", true}, {"win", "windows", true}, {"win64", "windows", true}, {"win", "linux", false},
	} {
		assert.Equal(t, tc.match, platformMatches(tc.published, tc.want), "%+v", tc)
	}
	for _, tc := range []struct {
		published, want string
		match           bool
	}{
		{"x64", "amd64", true}, {"x86_64", "amd64", true}, {"aarch64", "arm64", true}, {"i386", "386", true},
		{"x86", "386", true}, {"ia32", "386", true}, {"x64", "arm64", false}, {"mips", "riscv64", false},
	} {
		assert.Equal(t, tc.match, archMatches(tc.published, tc.want), "%+v", tc)
	}
	_, err := buildVerification(&manifestArtifact{Digest: "!!"})
	assert.EqualError(t, err, "artifact digest is not valid base64")
	_, err = buildVerification(&manifestArtifact{Signature: "aGk"})
	assert.EqualError(t, err, "artifact has a signature but no signatureAlgo")
	_, err = buildVerification(&manifestArtifact{Signature: "!!", SignatureAlgo: "ED25519"})
	assert.EqualError(t, err, "artifact signature is not valid base64")
	v, err := buildVerification(&manifestArtifact{Signature: "aGk=", SignatureAlgo: "ED25519", Digest: "aGk", DigestAlgo: "SHA256"})
	require.NoError(t, err)
	assert.Equal(t, &updater.Verification{DigestAlgo: "sha256", Digest: []byte("hi"), SignatureAlgo: "ed25519", Signature: []byte("hi")}, v)

	_, err = resolveURL("://", "x")
	assert.Error(t, err)
	_, err = resolveURL("http://h/", "://")
	assert.Error(t, err)
	assert.False(t, headersAllowedFor("://", "http://h"))
	assert.False(t, headersAllowedFor("http://h", "://"))
	assert.False(t, headersAllowedFor("https://h", "http://h"))
	assert.True(t, headersAllowedFor("http://h", "https://H"))
	assert.Equal(t, "plain", filenameFromURL("plain"))
	assert.Equal(t, "", filetypeFromFilename("noext"))
	assert.True(t, (&manifest{PublishedAt: "nonsense"}).published().IsZero())
}
