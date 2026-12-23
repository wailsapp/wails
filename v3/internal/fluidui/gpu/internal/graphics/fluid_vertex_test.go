package graphics_test

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphics"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/legacyshader"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/shaderir/glsl"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/shaderir/hlsl"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/shaderir/msl"
)

const vertexProbe = `//kage:unit pixels
package main
var Time float
func Vertex(dst, src vec2, color, custom vec4) (vec2, vec2, vec4, vec4) {
 return dst + vec2(sin(Time)*custom.x, custom.y), src, color, custom
}
func Fragment(dst vec4, src vec2, color, custom vec4) vec4 {
 return color
}
`

func TestFluidUIVertexHookCrossBackendCompilation(t *testing.T) {
	stock, err := graphics.CompileShader([]byte(vertexProbe))
	if err != nil {
		t.Fatal(err)
	}
	custom, err := graphics.CompileShader([]byte("//fluidui:vertex\n" + vertexProbe))
	if err != nil {
		t.Fatal(err)
	}
	if stock.SourceID == custom.SourceID {
		t.Fatal("vertex hook reused the stock shader cache key")
	}
	for _, version := range []glsl.GLSLVersion{glsl.GLSLVersionDefault, glsl.GLSLVersionES300} {
		vs, fs := glsl.Compile(custom, version)
		stockVS, _ := glsl.Compile(stock, version)
		if vs == stockVS || len(fs) == 0 || !strings.Contains(vs, "sin(") {
			t.Fatal("GLSL lost programmable vertex work")
		}
	}
	vs, fs, _, _ := hlsl.Compile(custom)
	stockVS, _, _, _ := hlsl.Compile(stock)
	if vs == stockVS || len(fs) == 0 || !strings.Contains(vs, "sin(") {
		t.Fatal("HLSL lost programmable vertex work")
	}
	if source := msl.Compile(custom); source == msl.Compile(stock) || !strings.Contains(source, "sin(") {
		t.Fatal("MSL lost programmable vertex work")
	}
}

func TestFluidUIVertexHookRejectsInvalidDeclarations(t *testing.T) {
	for _, source := range []string{
		"//fluidui:vertex typo\n" + vertexProbe,
		"//fluidui:vertex\n//fluidui:vertex\n" + vertexProbe,
		"//fluidui:vertex\n" + strings.Replace(vertexProbe, "func Vertex(", "func NotVertex(", 1),
		"//fluidui:vertex\n" + strings.Replace(vertexProbe, "//kage:unit pixels", "//kage:unit texels", 1),
	} {
		if _, _, err := legacyshader.CompileShader([]byte(source)); err == nil {
			t.Fatal("invalid vertex hook compiled")
		}
	}
}

func TestFluidUIVertexHookRejectsUnsupportedStageOperations(t *testing.T) {
	for _, expression := range []string{"dfdx(Time)", "dfdy(Time)", "fwidth(Time)", "imageSrc0At(src).x"} {
		source := "//fluidui:vertex\n" + strings.Replace(vertexProbe, "sin(Time)*custom.x", expression, 1)
		if _, err := graphics.CompileShader([]byte(source)); err == nil {
			t.Fatalf("vertex accepted %s", expression)
		}
	}
}

func TestFluidUIStockVertexFingerprint(t *testing.T) {
	program, err := graphics.CompileShader([]byte(vertexProbe))
	if err != nil {
		t.Fatal(err)
	}
	// Captured from unmodified v2.10.4 via Go overlay, including its exact bridge.
	if got := program.SourceID.String(); got != "ghvk42krocvvsaxjs7a6mtzeiu" {
		t.Fatalf("stock shader source changed: %s", got)
	}
}
