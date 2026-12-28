package gpudraw

import (
	"fmt"
	"sync"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
)

type shaderFactories struct {
	shape, texture func() *gpu.Shader
}

// Only the two shaders used by every window are kept. Optional effects
// and application shaders still compile on demand.
var windowShaders = sync.OnceValues(func() (shaderFactories, error) {
	shape, err := gpu.NewShaderFactory([]byte(shapeShader))
	if err != nil {
		return shaderFactories{}, fmt.Errorf("GPU shape shader: %w", err)
	}
	texture, err := gpu.NewShaderFactory([]byte(mixedTextureShader))
	if err != nil {
		return shaderFactories{}, fmt.Errorf("GPU texture shader: %w", err)
	}
	return shaderFactories{shape, texture}, nil
})

var prepareShaders sync.Once

// PrepareWindowShaders overlaps CPU compilation with native window creation.
// NewWithOptions waits for the result and reports any error to the caller.
func PrepareWindowShaders() {
	prepareShaders.Do(func() { go windowShaders() })
}
