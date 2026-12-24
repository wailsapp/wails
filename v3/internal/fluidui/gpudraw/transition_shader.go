package gpudraw

import (
	"fmt"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Shader programs are shared by layer backends and released with their renderer.
// The bounded cache also makes repeated source editing safe for long sessions.
func (b *Backend) transitionProgram(shader *fluidui.TransitionShader) (*gpu.Shader, error) {
	if shader == nil || shader.Source == "" || len(shader.Source) > 65536 {
		return nil, fmt.Errorf("custom transition needs shader source (maximum 64 KiB)")
	}
	if b.closed {
		return nil, fmt.Errorf("renderer is closed")
	}
	if program := b.shared.transitions[shader.Source]; program != nil {
		return program, nil
	}
	program, err := gpu.NewShader([]byte(compositionShaderBody + "\n" + shader.Source))
	if err != nil {
		return nil, fmt.Errorf("transition shader: %w", err)
	}
	if b.shared.transitions == nil {
		b.shared.transitions = make(map[string]*gpu.Shader)
	}
	if len(b.shared.transitions) >= 32 {
		for source, old := range b.shared.transitions {
			old.Dispose()
			delete(b.shared.transitions, source)
			break
		}
	}
	b.shared.transitions[shader.Source] = program
	return program, nil
}

func (b *Backend) ValidateTransitionShader(shader *fluidui.TransitionShader) error {
	_, err := b.transitionProgram(shader)
	return err
}

func (b *Backend) transitionUniforms(u map[string]any, effect *fluidui.TransitionShaderEffect) (*gpu.Shader, error) {
	u["TransitionMode"] = float32(0)
	u["TransitionProgress"] = float32(1)
	u["TransitionAmount"] = float32(0)
	u["TransitionSoftness"] = float32(.025)
	u["TransitionParams"] = []float32{0, 0, 0, 0}
	if effect == nil || effect.Effect != fluidui.TransitionCustom {
		if err := loadShader(&b.shared.composition, compositionShader); err != nil {
			return nil, fmt.Errorf("GPU composition shader: %w", err)
		}
	}
	program := b.shared.composition
	if effect == nil {
		return program, nil
	}
	u["TransitionProgress"] = float32(effect.Progress)
	u["TransitionAmount"] = float32(effect.Amount * b.scale)
	u["TransitionSoftness"] = float32(effect.Softness)
	switch effect.Effect {
	case fluidui.TransitionDissolve:
		u["TransitionMode"] = float32(1)
	case fluidui.TransitionPixelate:
		u["TransitionMode"] = float32(2)
	case fluidui.TransitionRipple:
		u["TransitionMode"] = float32(3)
	case fluidui.TransitionCustom:
		var err error
		program, err = b.transitionProgram(effect.Shader)
		if err != nil {
			return nil, err
		}
		u["TransitionParams"] = append([]float32(nil), effect.Shader.Parameters[:]...)
	}
	return program, nil
}
