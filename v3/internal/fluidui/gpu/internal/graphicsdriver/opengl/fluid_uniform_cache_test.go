package opengl

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphics"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver/opengl/gl"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/shaderir"
)

// Unexpected calls panic through the embedded interface.
type uniformRecorder struct {
	gl.Context
	uploads, samplers int
}

func (r *uniformRecorder) UseProgram(uint32)                       {}
func (r *uniformRecorder) ActiveTexture(uint32)                    {}
func (r *uniformRecorder) BindTexture(uint32, uint32)              {}
func (r *uniformRecorder) GetUniformLocation(uint32, string) int32 { return 1 }
func (r *uniformRecorder) Uniform2fv(int32, []float32)             { r.uploads++ }
func (r *uniformRecorder) Uniform1i(int32, int32)                  { r.samplers++ }
func (r *uniformRecorder) DeleteProgram(uint32)                    {}

func TestUniformsSurviveProgramSwitches(t *testing.T) {
	r := &uniformRecorder{}
	g := &Graphics{context: context{ctx: r, locationCache: newLocationCache()}}
	vec2 := shaderir.Type{Main: shaderir.Vec2}
	var textures [graphics.ShaderSrcImageCount]textureVariable
	textures[0] = textureVariable{valid: true, native: 9}
	use := func(p program, v ...uint32) {
		t.Helper()
		if err := g.useProgram(p, []uniformVariable{{name: "U0", value: v, typ: vec2}}, textures); err != nil {
			t.Fatal(err)
		}
	}
	use(1, 1, 2)
	use(2, 3, 4)
	if r.uploads != 2 || r.samplers != 2 {
		t.Fatalf("first use of each program: %d uploads, %d samplers", r.uploads, r.samplers)
	}
	use(1, 1, 2)
	use(2, 3, 4)
	if r.uploads != 2 || r.samplers != 2 {
		t.Fatalf("returning to a program re-sent values it holds: %d uploads, %d samplers", r.uploads, r.samplers)
	}
	use(1, 5, 6)
	if r.uploads != 3 {
		t.Fatal("a changed value was not sent")
	}
	g.deleteProgram(2)
	use(2, 3, 4)
	if r.uploads != 4 || r.samplers != 3 {
		t.Fatal("a deleted program's name kept the old program's values")
	}
	g.state.resetLastUniforms()
	use(1, 5, 6)
	if r.uploads != 5 || r.samplers != 4 {
		t.Fatal("reset kept cached values")
	}
}

func TestCompletedFramesReuseEmptyUniformStorage(t *testing.T) {
	var state openGLState
	value := []uint32{7}
	frame := func() {
		u := state.uniformsOf(1)
		if u.values == nil {
			u.values = make([][]uint32, 12)
		}
		if u.values[11] != nil || u.samplers[0] != -1 {
			t.Fatal("uniform data leaked across frames")
		}
		u.values[11], u.samplers[0] = value, 1
		state.resetLastUniforms()
	}
	if n := testing.AllocsPerRun(100, frame); n != 0 {
		t.Fatalf("repeated frame allocated %g times to cache uniforms", n)
	}
}
