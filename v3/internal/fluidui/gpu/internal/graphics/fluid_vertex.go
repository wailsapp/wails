package graphics

import (
	"bytes"
	"fmt"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/shaderir"
)

// ParseFluidUIVertexDirective gates this experiment's internal vertex hook. It is
// deliberately opt-in; ordinary Kage programs retain Ebitengine's stock vertex
// function and source hash. Only pixel-unit shaders support the hook.
func ParseFluidUIVertexDirective(src []byte) (bool, error) {
	var enabled bool
	for line := range bytes.Lines(src) {
		line = bytes.TrimSpace(line)
		if !bytes.HasPrefix(line, []byte("//fluidui:vertex")) {
			continue
		}
		if string(line) != "//fluidui:vertex" || enabled {
			return false, fmt.Errorf("graphics: expected one //fluidui:vertex directive")
		}
		enabled = true
	}
	return enabled, nil
}

// The experimental hook supports arithmetic and uniforms. Texture resources
// are currently bound only to fragment stages on Metal and DirectX; derivatives,
// facing and discard likewise have no vertex-stage meaning.
func validateFluidUIVertex(program *shaderir.Program) error {
	blocks := []*shaderir.Block{program.VertexFunc.Block}
	for _, function := range program.ReachableFuncsFromBlock(program.VertexFunc.Block) {
		blocks = append(blocks, function.Block)
	}
	for _, block := range blocks {
		if !vertexBlockSupported(block) {
			return fmt.Errorf("graphics: //fluidui:vertex supports arithmetic and uniforms only; textures and fragment-only builtins are unavailable")
		}
	}
	return nil
}

func vertexBlockSupported(block *shaderir.Block) bool {
	for _, statement := range block.Stmts {
		if statement.Type == shaderir.Discard {
			return false
		}
		for _, expression := range statement.Exprs {
			if !vertexExpressionSupported(expression) {
				return false
			}
		}
		for _, child := range statement.Blocks {
			if !vertexBlockSupported(child) {
				return false
			}
		}
	}
	return true
}

func vertexExpressionSupported(expression shaderir.Expr) bool {
	if expression.Type == shaderir.BuiltinFuncExpr {
		switch expression.BuiltinFunc {
		case shaderir.TexelAt, shaderir.Dfdx, shaderir.Dfdy, shaderir.Fwidth, shaderir.FrontFacing, shaderir.DiscardF:
			return false
		}
	}
	for _, child := range expression.Exprs {
		if !vertexExpressionSupported(child) {
			return false
		}
	}
	return true
}
