package github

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
	var base string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		release := `{"tag_name":"v2.0.0","assets":[{"name":"app-linux-amd64.tar.gz","url":"` + base + `/ok"},{"name":"SUMS","url":"` + base + `/missing"}]}`
		switch r.URL.Path {
		case "/repos/o/good/releases/latest":
			_, _ = io.WriteString(w, release)
		case "/repos/o/garbage/releases/latest":
			_, _ = io.WriteString(w, "{")
		case "/repos/o/garbage/releases":
			_, _ = io.WriteString(w, "{")
		case "/repos/o/empty/releases":
			_, _ = io.WriteString(w, "[]")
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
	base = server.URL
	ctx := context.Background()
	provider := func(cfg Config) *Provider {
		if cfg.BaseURL == "" {
			cfg.BaseURL = base
		}
		p, err := New(cfg)
		require.NoError(t, err)
		return p
	}
	request := updater.CheckRequest{CurrentVersion: "1.0.0", Platform: "linux", Arch: "amd64"}
	assert.Equal(t, "github", provider(Config{Repository: "o/good"}).Name())
	withoutBase, err := New(Config{Repository: "o/r"})
	require.NoError(t, err)
	assert.Equal(t, "https://api.github.com", withoutBase.base)

	_, err = provider(Config{Repository: "o/garbage"}).Check(ctx, request)
	assert.ErrorContains(t, err, "github: decode release: ")
	_, err = provider(Config{Repository: "o/garbage", Prerelease: true}).Check(ctx, request)
	assert.ErrorContains(t, err, "github: decode releases list: ")
	release, err := provider(Config{Repository: "o/empty", Prerelease: true}).Check(ctx, request)
	assert.NoError(t, err)
	assert.Nil(t, release)
	_, err = provider(Config{Repository: "o/good", BaseURL: "http://127.0.0.1:1"}).Check(ctx, request)
	assert.ErrorContains(t, err, "github: api request: ")
	_, err = provider(Config{Repository: "o/good", BaseURL: "://"}).Check(ctx, request)
	assert.Error(t, err)
	_, err = provider(Config{Repository: "o/good", ChecksumAsset: "SUMS"}).Check(ctx, request)
	assert.EqualError(t, err, "github: load checksum sidecar: checksum sidecar HTTP 404")
	release, err = provider(Config{Repository: "o/good", ChecksumAsset: "other"}).Check(ctx, request)
	require.NoError(t, err)
	assert.Nil(t, release.Verification, "a sidecar that is not published is not an error")

	p := provider(Config{Repository: "o/good"})
	asset := func(url string) *updater.Release {
		return &updater.Release{Metadata: map[string]any{"github.asset.url": url}}
	}
	assert.EqualError(t, p.Download(ctx, nil, io.Discard, nil), "github: release missing metadata (was it produced by this provider?)")
	assert.EqualError(t, p.Download(ctx, &updater.Release{Metadata: map[string]any{}}, io.Discard, nil), "github: release metadata missing asset URL")
	assert.Error(t, p.Download(ctx, asset("://bad"), io.Discard, nil))
	assert.ErrorContains(t, p.Download(ctx, asset("http://127.0.0.1:1"), io.Discard, nil), "github: download: ")
	assert.EqualError(t, p.Download(ctx, asset(base+"/absent"), io.Discard, nil), "github: download: HTTP 404")
	assert.ErrorIs(t, p.Download(ctx, asset(base+"/ok"), failingWriter{}, nil), io.ErrClosedPipe)
	assert.ErrorIs(t, p.Download(ctx, asset(base+"/short"), io.Discard, nil), io.ErrUnexpectedEOF)
}

func TestChecksumAndAssetHelpers(t *testing.T) {
	digest := "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	got, err := parseChecksumLine("\n# comment\nshort\nzz other\n"+digest+"  *app\n", "app")
	require.NoError(t, err)
	assert.Len(t, got, 32)
	got, err = parseChecksumLine(digest+" other\n", "app")
	assert.NoError(t, err)
	assert.Nil(t, got)
	_, err = parseChecksumLine("zz app\n", "app")
	assert.ErrorContains(t, err, "malformed digest for app: ")
	assert.Equal(t, "stable", channelFor(&apiRelease{}))
	assert.Equal(t, "prerelease", channelFor(&apiRelease{Prerelease: true}))
	assert.Equal(t, "", ftypeOf("noext"))
}

func TestAssetRedirectsDropAuthorizationAcrossHosts(t *testing.T) {
	var seen []string
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, "other:"+r.Header.Get("Authorization"))
	}))
	defer other.Close()
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, "origin:"+r.Header.Get("Authorization"))
		switch r.URL.Path {
		case "/away":
			http.Redirect(w, r, other.URL, http.StatusFound)
		case "/loop":
			http.Redirect(w, r, "/loop", http.StatusFound)
		}
	}))
	defer origin.Close()
	get := func(p *Provider, path string) error {
		req, err := http.NewRequest(http.MethodGet, origin.URL+path, nil)
		require.NoError(t, err)
		req.Header.Set("Authorization", "secret")
		resp, err := p.followAndStrip(req)
		if err == nil {
			_ = resp.Body.Close()
		}
		return err
	}
	p, err := New(Config{Repository: "o/r"})
	require.NoError(t, err)
	require.NoError(t, get(p, "/away"))
	assert.Equal(t, []string{"origin:secret", "other:"}, seen)
	assert.ErrorContains(t, get(p, "/loop"), "stopped after 10 redirects")

	p, err = New(Config{Repository: "o/r", HTTPClient: &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}})
	require.NoError(t, err)
	seen = nil
	require.NoError(t, get(p, "/away"))
	assert.Equal(t, []string{"origin:secret"}, seen, "the caller's policy is preserved")
}
