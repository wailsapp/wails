package application

import "testing"

func TestEmbeddedOriginPolicy(t *testing.T) {
	cases := []struct{ url, want string }{{"https://EXAMPLE.com:443/a", "https://example.com"}, {"http://[::1]:80/a", "http://[::1]"}, {"https://[::1]:8443", "https://[::1]:8443"}, {"https://example.com.evil/", "https://example.com.evil"}}
	for _, tc := range cases {
		got, err := embeddedWebOrigin(tc.url)
		if err != nil || got != tc.want {
			t.Fatalf("%q got %q,%v", tc.url, got, err)
		}
	}
	for _, url := range []string{"file:///tmp/secret", "javascript:alert(1)", "data:text/html,test", "https://user:password@example.com/", "about:blank", "https:///missing"} {
		if _, err := embeddedWebOrigin(url); err == nil {
			t.Fatalf("accepted %q", url)
		}
	}
	v := EmbeddedWebView{primaryOrigin: "https://example.com", origins: map[string]bool{"https://other.test": true}}
	for _, url := range []string{"https://example.com/path", "https://EXAMPLE.com:443/a", "https://other.test/path", "about:blank#state"} {
		if !v.allowNavigation(url) {
			t.Fatalf("rejected %q", url)
		}
	}
	for _, url := range []string{"http://example.com/", "https://example.com.evil/", "https://example.com:444/", "file:///etc/passwd", "about:blank?file:///etc/passwd", "https://user@example.com/"} {
		if v.allowNavigation(url) {
			t.Fatalf("allowed %q", url)
		}
	}
}
