package fluidui

import (
	"testing"
)

func TestInvalidSurface(t *testing.T) {
	if _, err := newTestRenderer(0, 100, 1, NeutralLight()); err == nil {
		t.Fatal("accepted zero width")
	}
}
