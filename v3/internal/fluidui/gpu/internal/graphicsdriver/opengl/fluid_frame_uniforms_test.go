// Maintained by fluidui's Ebitengine preparation script.
package opengl

import (
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphics"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver/opengl/gl"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/shaderir"
)

type frameUniformContext struct {
	gl.Context
	uploads []float32
}

func (*frameUniformContext) Flush()                                  {}
func (*frameUniformContext) GetUniformLocation(uint32, string) int32 { return 1 }
func (c *frameUniformContext) Uniform1fv(_ int32, value []float32) {
	c.uploads = append(c.uploads, value[0])
}

func TestFrameUniformCacheRetiresAtNonPresentedCompletion(t *testing.T) {
	ctx := &frameUniformContext{}
	g := &Graphics{}
	g.context.ctx = ctx
	g.context.locationCache = newLocationCache()
	g.state.lastProgram = 1
	values := []uint32{0}
	for frame := range 4 {
		// Model reuse of a completed command queue's uniform backing array.
		values[0] = math.Float32bits(float32(frame + 1))
		drawFrameUniform(t, g, values)
		if len(ctx.uploads) != frame+1 || ctx.uploads[frame] != float32(frame+1) {
			t.Fatalf("frame %d reused aliased cache instead of uploading: %v", frame, ctx.uploads)
		}
		if err := g.End(graphicsdriver.FlushModeIntermediate); err != nil {
			t.Fatal(err)
		}
		drawFrameUniform(t, g, values)
		if len(ctx.uploads) != frame+1 {
			t.Fatal("intermediate flush discarded still-valid uniform cache")
		}
		if err := g.End(graphicsdriver.FlushModeEndFrame); err != nil {
			t.Fatal(err)
		}
	}
	if len(g.state.lastUniforms) != 0 {
		t.Fatal("completed frame retained aliases to reusable queue memory")
	}
}

func drawFrameUniform(t *testing.T, g *Graphics, values []uint32) {
	t.Helper()
	uniforms := []uniformVariable{{name: "U0", value: values, typ: shaderir.Type{Main: shaderir.Float}}}
	if err := g.useProgram(1, uniforms, [graphics.ShaderSrcImageCount]textureVariable{}); err != nil {
		t.Fatal(err)
	}
}
