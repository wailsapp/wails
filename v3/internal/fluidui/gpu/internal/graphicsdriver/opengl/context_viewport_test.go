package opengl

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver/opengl/gl"
)

// Embedding the interface makes any unexpected graphics call fail. These tests
// record state changes only; they never initialize a context or query a display.
type viewportRecorder struct {
	gl.Context
	viewports [][4]int32
	bindings  []uint32
}

func (r *viewportRecorder) BindFramebuffer(_, framebuffer uint32) {
	r.bindings = append(r.bindings, framebuffer)
}

func (r *viewportRecorder) Viewport(x, y, width, height int32) {
	r.viewports = append(r.viewports, [4]int32{x, y, width, height})
}

func TestScreenViewportAfterMatchingOffscreen(t *testing.T) {
	r := &viewportRecorder{}
	c := context{ctx: r, screenFramebuffer: 0, lastFramebuffer: 7, lastViewportWidth: 1024, lastViewportHeight: 1024}
	screen := &framebuffer{native: 0, viewportWidth: 1024, viewportHeight: 1024}
	for _, origin := range []int{76, 0, -32, 76} {
		before := len(r.viewports)
		c.setViewportWithOrigin(screen, origin)
		if len(r.viewports) != before+1 || r.viewports[before] != [4]int32{0, int32(origin), 1024, 1024} {
			t.Fatalf("origin %d: viewport calls=%v", origin, r.viewports)
		}
		if c.screenOriginY != origin || c.lastViewportWidth != 0 || c.lastViewportHeight != 0 {
			t.Fatalf("screen origin/cache inconsistent: origin=%d cache=%dx%d", c.screenOriginY, c.lastViewportWidth, c.lastViewportHeight)
		}
	}
}

func TestOffscreenViewportCacheIncludesOrigin(t *testing.T) {
	r := &viewportRecorder{}
	c := context{ctx: r, screenFramebuffer: 0, lastFramebuffer: 7, lastViewportWidth: 1024, lastViewportHeight: 1024, lastViewportOriginY: 76}
	offscreen := &framebuffer{native: 7, viewportWidth: 1024, viewportHeight: 1024}
	c.setViewportWithOrigin(offscreen, 0)
	if len(r.viewports) != 1 || r.viewports[0] != [4]int32{0, 0, 1024, 1024} {
		t.Fatalf("did not restore offscreen origin: %v", r.viewports)
	}
	c.setViewportWithOrigin(offscreen, 0)
	if len(r.viewports) != 1 {
		t.Fatal("unchanged offscreen viewport was not cached")
	}
}
