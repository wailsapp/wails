package directx

import (
	"crypto/sha256"
	"embed"
	"fmt"
	"unsafe"
)

//go:generate go test -run ^TestWindowShaderBytecode -write-shaders

//go:embed shaders
var windowShaders embed.FS

const shaderFlags = uint32(_D3DCOMPILE_OPTIMIZATION_LEVEL3)

// Match the actual HLSL including the generated bridge and compiler options.
// Effects, custom shaders and changed sources use the system compiler as usual.
func shaderPath(source, entry, profile string) string {
	return fmt.Sprintf("shaders/%s-%s-%x-%x.dxbc", profile, entry, shaderFlags, sha256.Sum256([]byte(source)))
}

func shaderBlob(source, entry, profile string) (*_ID3DBlob, error) {
	code, err := windowShaders.ReadFile(shaderPath(source, entry, profile))
	if err == nil && procD3DCreateBlob != nil && procD3DCreateBlob.Find() == nil {
		b, err := _D3DCreateBlob(uint(len(code)))
		if err != nil {
			return nil, err
		}
		copy(unsafe.Slice((*byte)(b.GetBufferPointer()), len(code)), code)
		return b, nil
	}
	return _D3DCompile([]byte(source), "shader", nil, nil, entry, profile, shaderFlags, 0)
}
