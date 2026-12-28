package directx

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/builtinshader"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/legacyshader"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/shaderir/hlsl"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw/windowshader"
)

var writeShaders = flag.Bool("write-shaders", false, "regenerate the DXBC used by plain windows")

func TestWindowShaderBytecode(t *testing.T) {
	wanted := make(map[string]bool)
	for _, src := range [][]byte{
		builtinshader.ShaderSource(builtinshader.FilterNearest, builtinshader.AddressUnsafe),
		builtinshader.ShaderSource(builtinshader.FilterLinear, builtinshader.AddressUnsafe),
		[]byte(builtinshader.ClearShaderSource),
		[]byte(windowshader.Shape),
		[]byte(windowshader.MixedTexture),
	} {
		ir, _, err := legacyshader.CompileShader(src)
		if err != nil {
			t.Fatal(err)
		}
		vs, ps, _, _ := hlsl.Compile(ir)
		for _, stage := range []struct{ source, entry, profile string }{
			{vs, VertexShaderEntryPoint, VertexShaderProfile},
			{ps, PixelShaderEntryPoint, PixelShaderProfile},
		} {
			path := shaderPath(stage.source, stage.entry, stage.profile)
			if wanted[path] {
				continue
			}
			wanted[path] = true
			if *writeShaders {
				blob, err := _D3DCompile([]byte(stage.source), "shader", nil, nil, stage.entry, stage.profile, shaderFlags, 0)
				if err != nil {
					t.Fatal(err)
				}
				data := unsafe.Slice((*byte)(blob.GetBufferPointer()), blob.GetBufferSize())
				err = os.WriteFile(path, data, 0644)
				blob.Release()
				if err != nil {
					t.Fatal(err)
				}
				continue
			}
			code, err := windowShaders.ReadFile(path)
			if err != nil || len(code) < 4 || string(code[:4]) != "DXBC" {
				t.Errorf("missing or invalid %s, run go generate on Windows", path)
			}
		}
	}
	files, err := filepath.Glob("shaders/*.dxbc")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if !wanted[filepath.ToSlash(f)] {
			if *writeShaders {
				if err := os.Remove(f); err != nil {
					t.Fatal(err)
				}
			} else {
				t.Errorf("stale bytecode: %s", f)
			}
		}
	}
}

func TestCustomShaderFallback(t *testing.T) {
	if !isD3DCompilerDLLAvailable() {
		t.Skip("requires D3DCompiler")
	}
	const source = "float4 PSMain() : SV_Target { return float4(0.25, 0.5, 0.75, 1); }"
	b, err := shaderBlob(source, PixelShaderEntryPoint, PixelShaderProfile)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Release()
	if b.GetBufferSize() == 0 {
		t.Fatal("empty pixel shader")
	}
}
