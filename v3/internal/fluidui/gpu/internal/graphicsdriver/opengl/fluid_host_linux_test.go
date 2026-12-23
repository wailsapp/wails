//go:build linux && !android

package opengl

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver/opengl/gl"
	"testing"
)

// Unexpected calls (including resource deletion, swapchain queries and new
// allocations) panic through the embedded interface.
type hostedRecorder struct {
	gl.Context
	framebuffer uint32
	vertexArray uint32
	buffers     map[uint32]uint32
	viewports   [][4]int32
}

func (r *hostedRecorder) BindFramebuffer(_ uint32, f uint32)               { r.framebuffer = f }
func (r *hostedRecorder) ActiveTexture(uint32)                             {}
func (r *hostedRecorder) BindTexture(uint32, uint32)                       {}
func (r *hostedRecorder) Enable(uint32)                                    {}
func (r *hostedRecorder) Disable(uint32)                                   {}
func (r *hostedRecorder) ColorMask(bool, bool, bool, bool)                 {}
func (r *hostedRecorder) BlendFuncSeparate(uint32, uint32, uint32, uint32) {}
func (r *hostedRecorder) BlendEquationSeparate(uint32, uint32)             {}
func (r *hostedRecorder) UseProgram(uint32)                                {}
func (r *hostedRecorder) BindVertexArray(v uint32)                         { r.vertexArray = v }
func (r *hostedRecorder) BindBuffer(target, b uint32)                      { r.buffers[target] = b }
func (r *hostedRecorder) Viewport(x, y, w, h int32) {
	r.viewports = append(r.viewports, [4]int32{x, y, w, h})
}

func TestHostedFramebufferReplacementPreservesRendererResources(t *testing.T) {
	recorder := &hostedRecorder{buffers: make(map[uint32]uint32)}
	g := &Graphics{context: context{ctx: recorder, hosted: true}, state: openGLState{
		vertexArray: 7, arrayBuffer: 11, elementArrayBuffer: 12, arrayBufferSizeInBytes: 4096,
		lastProgram: 43, lastUniforms: map[program]*programUniforms{43: {values: map[string][]uint32{"U0": {1, 2, 3}}}},
	}}
	screen := &Image{screen: true, framebuffer: &framebuffer{native: 3, viewportWidth: 640, viewportHeight: 480}}
	offscreen := &Image{texture: 17, framebuffer: &framebuffer{native: 5, viewportWidth: 640, viewportHeight: 480}}
	g.images = map[graphicsdriver.ImageID]*Image{1: screen, 2: offscreen}
	// Equal dimensions do not imply equal FBOs; GTK can replace one every frame.
	for _, target := range []uint32{19, 23, 19} {
		if err := g.BeginHostedFrame(target); err != nil {
			t.Fatal(err)
		}
		if screen.framebuffer.native != framebufferNative(target) || recorder.framebuffer != target {
			t.Fatalf("screen retained stale FBO: %+v", screen.framebuffer)
		}
		if offscreen.framebuffer.native != 5 || offscreen.texture != 17 {
			t.Fatal("offscreen ownership changed")
		}
		if g.state.vertexArray != 7 || g.state.arrayBuffer != 11 || g.state.arrayBufferSizeInBytes != 4096 {
			t.Fatal("host invalidation recreated geometry buffers")
		}
		if recorder.vertexArray != 7 || recorder.buffers[gl.ARRAY_BUFFER] != 11 || recorder.buffers[gl.ELEMENT_ARRAY_BUFFER] != 12 {
			t.Fatal("host bindings not restored")
		}
		if g.state.lastProgram != 0 || len(g.state.lastUniforms) != 0 || g.context.lastFramebuffer != invalidFramebuffer {
			t.Fatal("stale cached driver state")
		}
		g.context.setViewport(screen.framebuffer)
		if got := recorder.viewports[len(recorder.viewports)-1]; got != [4]int32{0, 0, 640, 480} {
			t.Fatalf("host viewport offset by native swapchain: %v", got)
		}
	}
}

func TestHostedFirstFrameDoesNotBindElementsWithoutVAO(t *testing.T) {
	recorder := &hostedRecorder{buffers: make(map[uint32]uint32)}
	g := &Graphics{context: context{ctx: recorder, hosted: true}}
	if err := g.BeginHostedFrame(5); err != nil {
		t.Fatal(err)
	}
	if len(recorder.buffers) != 0 {
		t.Fatal("element binding on VAO zero is invalid in desktop core GL")
	}
}
