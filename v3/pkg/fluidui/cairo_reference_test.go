//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package fluidui

import "testing"

// cairoTestRenderer draws with Cairo at a scale of 1, on a cleared light page.
func cairoTestRenderer(t *testing.T, width, height int) *Renderer {
	t.Helper()
	r, err := NewRenderer(width, height, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	r.Clear()
	return r
}
