package gpudraw

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
)

func TestMixedTextureShaderCompiles(t *testing.T) {
	shader, err := gpu.NewShader([]byte(mixedTextureShader))
	if err != nil {
		t.Fatal(err)
	}
	shader.Dispose()
}
