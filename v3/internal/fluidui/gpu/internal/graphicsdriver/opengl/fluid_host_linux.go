//go:build linux && !android

package opengl

import (
	stdcontext "context"
	"runtime/trace"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/color"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver/opengl/gl"
)

// NewHostedGraphics uses an existing context. The toolkit owns presentation;
// its framebuffer is not the EGL/GLX window's swapchain backbuffer.
func NewHostedGraphics(useES bool) (*Graphics, error) {
	ctx, err := gl.NewHostedContext(useES)
	if err != nil {
		return nil, err
	}
	g := newGraphics(ctx, color.ColorSpaceSRGB)
	g.context.hosted = true
	g.SetPresenter(hostedPresenter{})
	return g, nil
}

type hostedPresenter struct{}

func (hostedPresenter) MakeContextCurrent() error { return nil }
func (hostedPresenter) SwapInterval(int) error    { return nil }
func (hostedPresenter) SwapBuffers() error        { return nil }

// BeginHostedFrame invalidates state that GTK may have changed between renders,
// preserving textures, shaders and vertex buffers owned by Ebitengine.
func (g *Graphics) BeginHostedFrame(framebuffer uint32) error {
	if trace.IsEnabled() {
		defer trace.StartRegion(stdcontext.Background(), "fluidui.bind-frame").End()
	}
	c := &g.context
	c.screenFramebuffer = framebufferNative(framebuffer)
	c.ctx.BindFramebuffer(gl.FRAMEBUFFER, framebuffer)
	for _, image := range g.images {
		if image.screen && image.framebuffer != nil {
			image.framebuffer.native = c.screenFramebuffer
		}
	}
	c.lastFramebuffer = invalidFramebuffer
	c.lastViewportWidth, c.lastViewportHeight, c.lastViewportOriginY = 0, 0, 0
	c.lastRenderbuffer = renderbufferNative(^uint32(0))
	c.lastTexture = 0
	c.ctx.ActiveTexture(gl.TEXTURE0)
	c.ctx.BindTexture(gl.TEXTURE_2D, 0)
	c.ctx.Enable(gl.BLEND)
	c.ctx.Enable(gl.SCISSOR_TEST)
	c.ctx.Disable(0x0B71) // GL_DEPTH_TEST
	c.ctx.Disable(0x0B44) // GL_CULL_FACE
	c.ctx.Disable(0x0B90) // GL_STENCIL_TEST
	c.ctx.ColorMask(true, true, true, true)
	c.lastBlend = graphicsdriver.Blend{}
	c.blend(graphicsdriver.BlendSourceOver)
	g.state.lastProgram = 0
	g.state.lastActiveTexture = 0
	g.state.resetLastUniforms()
	c.ctx.UseProgram(0)
	if g.state.vertexArray != 0 {
		c.ctx.BindVertexArray(g.state.vertexArray)
		c.ctx.BindBuffer(gl.ARRAY_BUFFER, uint32(g.state.arrayBuffer))
		c.ctx.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, uint32(g.state.elementArrayBuffer))
	}
	return nil
}
