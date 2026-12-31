package fluidui

import "fmt"

// TransitionShaderCompiler is supplied by a GPU renderer. Compilation validates
// custom source before changing a live component; successful programs are cached.
type TransitionShaderCompiler interface{ ValidateTransitionShader(*TransitionShader) error }

func (r *Renderer) ValidateTransitionShader(shader *TransitionShader) error {
	if compiler, ok := r.gpu.(TransitionShaderCompiler); ok {
		return compiler.ValidateTransitionShader(shader)
	}
	return fmt.Errorf("renderer does not support custom transition shaders")
}
