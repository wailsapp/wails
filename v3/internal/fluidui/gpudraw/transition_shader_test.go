package gpudraw

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const testTransitionSource = `func Transition(uv vec2, progress float, params vec4, clr vec4) vec4 {
 return clr * smoothstep(uv.x-0.05,uv.x+0.05,progress)
}`

func TestTransitionShaderCompileAndCache(t *testing.T) {
	b := &Backend{shared: &resources{}}
	program, err := b.transitionProgram(&fluidui.TransitionShader{Source: testTransitionSource})
	if err != nil {
		t.Fatal(err)
	}
	defer program.Dispose()
	again, err := b.transitionProgram(&fluidui.TransitionShader{Source: testTransitionSource, Parameters: [4]float32{1, 2, 3, 4}})
	if err != nil || again != program {
		t.Fatal("source cache missed", err)
	}
	if err = b.ValidateTransitionShader(&fluidui.TransitionShader{Source: "func Transition() float { return missing }"}); err == nil {
		t.Fatal("invalid shader compiled")
	}
	if len(b.shared.transitions) != 1 {
		t.Fatal("failed compilation entered cache")
	}
	standard, err := gpu.NewShader([]byte(compositionShader))
	if err != nil {
		t.Fatal(err)
	}
	standard.Dispose()
}

func TestTransitionCompositionHashesEveryAnimatedValue(t *testing.T) {
	rec := &Recording{}
	hash := func(c fluidui.Composition) uint64 { return rec.hash(&Entry{Op: OpCompose, x: c}, [2]float64{}) }
	a := fluidui.Composition{Opacity: 1, Shader: &fluidui.TransitionShaderEffect{Effect: fluidui.TransitionCustom, Progress: .2, Shader: &fluidui.TransitionShader{Source: testTransitionSource}}}
	b := a
	b.Shader = &fluidui.TransitionShaderEffect{Effect: fluidui.TransitionCustom, Progress: .3, Shader: &fluidui.TransitionShader{Source: testTransitionSource}}
	if hash(a) == hash(b) {
		t.Fatal("shader progress omitted from retained hash")
	}
	b.Shader.Progress = .2
	b.Shader.Shader.Parameters[0] = 1
	if hash(a) == hash(b) {
		t.Fatal("shader parameter omitted from retained hash")
	}
	b.Shader.Shader.Parameters[0] = 0
	b.Shader.Shader.Source += "\n"
	if hash(a) == hash(b) {
		t.Fatal("shader source omitted from retained hash")
	}
	a = fluidui.Composition{Opacity: 1, Filter: fluidui.Filter{}.WithBlur(2)}
	b = a
	b.Filter = b.Filter.WithBlur(4)
	if hash(a) == hash(b) {
		t.Fatal("filter omitted from retained hash")
	}
}
