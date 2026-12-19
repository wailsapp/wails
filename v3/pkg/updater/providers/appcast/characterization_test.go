package appcast

import (
	"bytes"
	"context"
	"errors"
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
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/garbage":
			_, _ = io.WriteString(w, "<rss")
		case "/bare":
			_, _ = io.WriteString(w, `<rss xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle"><channel><item><title>bare</title><sparkle:version>2.0.0</sparkle:version></item></channel></rss>`)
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
	assert.Equal(t, "appcast", provider(server.URL).Name())

	_, err := provider(server.URL).Check(ctx, updater.CheckRequest{})
	assert.EqualError(t, err, "appcast: CurrentVersion is required")
	request := updater.CheckRequest{CurrentVersion: "1.0.0", Platform: "linux"}
	_, err = provider(server.URL+"/garbage").Check(ctx, request)
	assert.ErrorContains(t, err, "appcast: parse: ")
	_, err = provider(server.URL+"/none").Check(ctx, request)
	assert.NoError(t, err, "an absent feed means up to date")
	_, err = provider(server.URL+"/bare").Check(ctx, request)
	assert.EqualError(t, err, `appcast: matched item "bare" has no <enclosure>`)
	_, err = provider("http://127.0.0.1:1").Check(ctx, request)
	assert.Error(t, err)
	_, err = provider("://bad").Check(ctx, request)
	assert.Error(t, err)

	release := func(url string) *updater.Release {
		return &updater.Release{Metadata: map[string]any{"appcast.enclosure.url": url}}
	}
	p := provider(server.URL)
	assert.EqualError(t, p.Download(ctx, nil, io.Discard, nil), "appcast: release missing metadata")
	assert.EqualError(t, p.Download(ctx, &updater.Release{Metadata: map[string]any{}}, io.Discard, nil), "appcast: release metadata missing enclosure URL")
	assert.Error(t, p.Download(ctx, release("://bad"), io.Discard, nil))
	assert.ErrorContains(t, p.Download(ctx, release("http://127.0.0.1:1"), io.Discard, nil), "appcast: download: ")
	assert.EqualError(t, p.Download(ctx, release(server.URL+"/none"), io.Discard, nil), "appcast: download: HTTP 404")
	assert.ErrorIs(t, p.Download(ctx, release(server.URL+"/ok"), failingWriter{}, nil), io.ErrClosedPipe)
	assert.ErrorIs(t, p.Download(ctx, release(server.URL+"/short"), io.Discard, nil), io.ErrUnexpectedEOF)

	var out bytes.Buffer
	var progress []int64
	require.NoError(t, p.Download(ctx, release(server.URL+"/ok"), &out, func(written, total int64) { progress = append(progress, written, total) }))
	assert.Equal(t, "abc", out.String())
	assert.Equal(t, []int64{3, 3}, progress)
}

func TestItemAndURLHelpers(t *testing.T) {
	assert.Equal(t, "1.2", (&item{SparkleVersion: "V1.2"}).shortVersion())
	assert.True(t, (&item{PubDate: "not a date"}).published().IsZero())
	assert.Equal(t, "a.zip", filenameFromURL("https://h/p/a.zip?q=1#f"))
	assert.Equal(t, "plain", filenameFromURL("plain"))
	assert.Empty(t, decodeB64(""))
	assert.Nil(t, decodeB64("!!"))
	assert.Equal(t, []byte("hi"), decodeB64("aGk="))
}

func TestRedirectPolicy(t *testing.T) {
	policy := func(prev func(*http.Request, []*http.Request) error) func(*http.Request, []*http.Request) error {
		return wrapStripAuthOnRedirect(&http.Client{CheckRedirect: prev}).CheckRedirect
	}
	request := func(url string) *http.Request {
		r := httptest.NewRequest(http.MethodGet, url, nil)
		r.Header.Set("Authorization", "secret")
		return r
	}
	via := []*http.Request{request("http://a.example/x")}
	same, other := request("http://A.EXAMPLE/y"), request("http://b.example/y")
	require.NoError(t, policy(nil)(same, via))
	require.NoError(t, policy(nil)(other, via))
	assert.Equal(t, "secret", same.Header.Get("Authorization"))
	assert.Empty(t, other.Header.Get("Authorization"))
	// Leaving https for http drops the header, on that hop and on later ones.
	secure := []*http.Request{request("https://a.example/x")}
	for _, chain := range [][]*http.Request{
		secure,
		append(secure, request("http://a.example/y")),
		append(via, request("https://a.example/y")),
	} {
		plain := request("http://a.example/z")
		require.NoError(t, policy(nil)(plain, chain))
		assert.Empty(t, plain.Header.Get("Authorization"))
	}
	ten := make([]*http.Request, 10)
	for i := range ten {
		ten[i] = via[0]
	}
	assert.EqualError(t, policy(nil)(same, ten), "stopped after 10 redirects")
	delegated := errors.New("delegated")
	assert.ErrorIs(t, policy(func(*http.Request, []*http.Request) error { return delegated })(same, ten), delegated)
}
