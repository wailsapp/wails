package stage

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestNativeCarouselWorkStaysWithItsTest checks that a native carousel
// test that draws without reading pixels does not leave its GPU work for the
// next test that does. Unfixed, the readback below ran the carousels'
// queued frames and took seconds; with the work run at each carousel's own
// teardown it takes milliseconds.
func TestNativeCarouselWorkStaysWithItsTest(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for the native GPU queue check")
	}
	var sizing []carouselSizingNativeCase
	var paths []carouselMotionNativeCase
	readCarouselSizingNativeJSON(t, "../../../pkg/fluidui/testdata/carousel-sizing.json", &sizing)
	readCarouselSizingNativeJSON(t, "../../../pkg/fluidui/testdata/carousel-motion.json", &paths)
	byCase := make(map[string]carouselSizingNativeCase)
	for _, tc := range sizing {
		byCase[tc.Name] = tc
	}
	if len(paths) < 4 {
		t.Fatalf("expected at least 4 carousel motion paths, got %d", len(paths))
	}
	// Four animated navigation paths at 2x queue a few seconds of software
	// rendering: enough to fail the bound by 10x when it is left queued.
	for _, path := range paths[:4] {
		name := path.Case
		if name == "" {
			name = path.Name
		}
		tc, ok := byCase[name]
		if !ok {
			t.Fatalf("unknown sizing case %q", name)
		}
		t.Run(path.Name, func(t *testing.T) {
			f := newCarouselSizingNativeFixture(t, fluidui.NeutralDark(), 2, tc.Vertical)
			f.configure(t, tc)
			f.owner.Carousel.ReducedMotion = false
			f.resize(t, tc.Width, tc.Height)
			for frame := 0; frame <= path.Frames; frame++ {
				for _, action := range path.Actions {
					if action.Frame == frame {
						carouselMotionNativeNavigate(t, f.game.UI, action)
					}
				}
				if frame > 0 {
					carouselMotionNativeStep(t, f, frame)
				} else {
					f.game.Invalidate()
					f.game.Draw(nil)
				}
			}
		})
	}
	start := time.Now()
	flushNativeGPU()
	elapsed := time.Since(start)
	if elapsed > 250*time.Millisecond {
		t.Fatalf("the first readback after the carousel tests took %v: it ran GPU work they left queued", elapsed)
	}
	t.Logf("first readback after the carousel tests: %v", elapsed)
}

// TestNativeFixtureTeardownRunsItsGPUWork guards the teardown of the
// fixture every native carousel and scale test is built on. It must close the
// Game (which owns the retained frame texture, leaked when only the renderer
// was closed) and then run the test's queued GPU work.
func TestNativeFixtureTeardownRunsItsGPUWork(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "scale_resize_native_test.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var calls []string
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "newScaleNativeTestGame" {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || nativeCallName(call.Fun) != "t.Cleanup" || len(call.Args) != 1 {
				return true
			}
			if lit, ok := call.Args[0].(*ast.FuncLit); ok {
				for _, stmt := range lit.Body.List {
					if expr, ok := stmt.(*ast.ExprStmt); ok {
						if inner, ok := expr.X.(*ast.CallExpr); ok {
							calls = append(calls, nativeCallName(inner.Fun))
						}
					}
				}
			}
			return false
		})
	}
	if len(calls) != 2 || calls[0] != "g.Close" || calls[1] != "flushNativeGPU" {
		t.Fatalf("newScaleNativeTestGame cleanup calls %v, want [g.Close flushNativeGPU]", calls)
	}
}

func nativeCallName(fun ast.Expr) string {
	switch f := fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		if x, ok := f.X.(*ast.Ident); ok {
			return x.Name + "." + f.Sel.Name
		}
	}
	return ""
}
