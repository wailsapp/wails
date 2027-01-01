package github

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type redirectTransport func(*http.Request) (*http.Response, error)

func (f redirectTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRedirectDropsAuthOnSchemeDowngrade(t *testing.T) {
	next := map[string]string{
		"https://a.example/1": "http://a.example/2",
		"http://a.example/2":  "http://a.example/3",
	}
	var sent []string
	p := &Provider{client: &http.Client{Transport: redirectTransport(func(r *http.Request) (*http.Response, error) {
		sent = append(sent, r.URL.String()+" "+r.Header.Get("Authorization"))
		res := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("")), Request: r}
		if location, ok := next[r.URL.String()]; ok {
			res.StatusCode = http.StatusFound
			res.Header.Set("Location", location)
		}
		return res, nil
	})}}
	req, err := http.NewRequest(http.MethodGet, "https://a.example/1", nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "secret")

	res, err := p.followAndStrip(req)
	require.NoError(t, err)
	require.NoError(t, res.Body.Close())
	assert.Equal(t, []string{
		"https://a.example/1 secret",
		"http://a.example/2 ",
		"http://a.example/3 ",
	}, sent)
}
