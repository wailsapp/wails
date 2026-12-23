package demosurface

import (
	"image"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestSurfaceReusesResizeAndReplacesDensity(t *testing.T) {
	s := &Surface{Theme: fluidui.NeutralLight(), Options: gpudraw.Options{FontFile: "../../assets/Manrope.ttf"}}
	r, err := s.Resize(321, 241, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	r.Font = "Manrope"
	if err := r.SetTheme(fluidui.NeutralDark()); err != nil {
		t.Fatal(err)
	}
	if resized, err := s.Resize(322, 242, 1); err != nil || resized != r {
		t.Fatalf("ordinary resize replaced caches: %v", err)
	}
	oldBackend := s.Backend
	next, err := s.Resize(321, 241, 1.25)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	if next == r || s.Backend == oldBackend || next.Font != "Manrope" || next.Theme != r.Theme {
		t.Fatal("density replacement lost font/theme or retained the old target")
	}
	if got := s.Backend.Image().Bounds().Size(); got != image.Pt(402, 302) {
		t.Fatalf("fractional target=%v, want 402x302", got)
	}
	// Allocation rejection must not publish or close either active resource.
	active := s.Backend
	if _, err := s.Resize(100000, 100000, 2); err == nil {
		t.Fatal("oversized target accepted")
	}
	if s.Renderer != next || s.Backend != active || active.Image().Bounds().Empty() || oldBackend.Image().Bounds().Empty() {
		t.Fatal("failed allocation changed ownership")
	}
}
