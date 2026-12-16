package endpoint

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
