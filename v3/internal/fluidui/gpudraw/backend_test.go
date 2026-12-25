package gpudraw

import (
	"image/color"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Shader construction parses and validates Kage without opening a window or
// issuing GPU work. This catches invalid shader code in the ordinary Go suite.
func TestShadersCompile(t *testing.T) {
	for name, source := range map[string]string{
		"shapes": shapeShader, "textures": textureShader, "mixed": mixedTextureShader, "surface": surfaceShader,
		"composition": compositionShader, "motion": motionShader,
		"glass downsample": glassDownsampleShader, "glass blur": glassBlurShader, "glass material": glassMaterialShader,
	} {
		t.Run(name, func(t *testing.T) {
			shader, err := gpu.NewShader([]byte(source))
			if err != nil {
				t.Fatal(err)
			}
			shader.Dispose()
		})
	}
}

func TestMaximumWindowFitsRetinaTargetAndLayers(t *testing.T) {
	const width, height = 4096 * 2, 2160 * 2
	b, err := New(width, height, 2, "../assets/Inter.ttf")
	if err != nil {
		t.Fatalf("maximum 2x window rejected: %v", err)
	}
	defer b.Close()
	layer, err := b.NewLayer(width, height)
	if err != nil {
		t.Fatalf("full-window compositing layer rejected: %v", err)
	}
	defer layer.Close()
	if _, err := New(width, height+1, 2, "../assets/Inter.ttf"); err == nil {
		t.Fatal("oversized target accepted")
	}
	if _, err := b.NewLayer(width, height+1); err == nil {
		t.Fatal("oversized compositing layer accepted")
	}
}

func TestDenseParticleFlagFitsOneGeometryBatch(t *testing.T) {
	b := &Backend{scale: 2, shared: &resources{}}
	for i := 0; i < 12000; i++ {
		b.Fill(fluidui.Rect{X: float64(i % 120), Y: float64(i / 120), W: 2, H: 2}, 1, color.NRGBA{R: 255, A: 128})
	}
	if b.shared.stats.Primitives != 12000 || b.shared.stats.DrawCalls != 0 || len(b.vertices) != 48000 || len(b.indices) != 72000 {
		t.Fatalf("particle submission unexpectedly split: stats=%+v vertices=%d indices=%d", b.Stats(), len(b.vertices), len(b.indices))
	}
	for _, index := range b.indices {
		if int(index) >= len(b.vertices) {
			t.Fatalf("index %d out of bounds", index)
		}
	}
	last := b.vertices[len(b.vertices)-1]
	if last.ColorR != last.ColorA || last.ColorA != float32(128)/255 {
		t.Fatal("particle colour is not premultiplied")
	}
}

func TestConcavePolygonTriangulationPreservesArea(t *testing.T) {
	for _, points := range [][][2]float64{
		{{0, 0}, {5, 0}, {5, 2}, {2, 2}, {2, 5}, {0, 5}},
		{{0, 5}, {2, 5}, {2, 2}, {5, 2}, {5, 0}, {0, 0}},
	} {
		triangles := triangulate(points)
		if len(triangles) != (len(points)-2)*3 {
			t.Fatalf("incomplete triangulation: %v", triangles)
		}
		area := 0.0
		for i := 0; i < len(triangles); i += 3 {
			area += math.Abs(cross(points[triangles[i]], points[triangles[i+1]], points[triangles[i+2]])) / 2
		}
		if area != 16 {
			t.Fatalf("concave cutout was filled: area %g", area)
		}
	}
}

func TestRibbonPolygonsStayInOneAntialiasedBatch(t *testing.T) {
	b := &Backend{scale: 1, shared: &resources{}}
	for i := 0; i < 1800; i++ {
		x := float64(i)
		b.Polygon([][2]float64{{x, 0}, {x + 4, 1}, {x + 3, 4}, {x, 3}}, color.NRGBA{R: 100, G: 180, B: 255, A: 50})
	}
	if b.Stats().DrawCalls != 0 || b.Stats().Primitives != 1800 {
		t.Fatalf("ribbon broke the GPU geometry batch: %+v", b.Stats())
	}
	for i := 0; i < len(b.vertices); i += 2 {
		if b.vertices[i].ColorA == 0 || b.vertices[i+1].ColorA != 0 {
			t.Fatal("polygon edge lacks its transparent antialias fringe")
		}
	}
}

func TestTranslucentLineJointHasOneCoveragePrimitive(t *testing.T) {
	for _, points := range [][][2]float64{
		{{0, 10}, {10, 10}, {20, 10}},
		{{0, 10}, {10, 10}, {10, 20}},
		{{0, 10}, {10, 10}, {0, 10}},
	} {
		b := &Backend{scale: 2, shared: &resources{}}
		b.Line(points, 4, color.NRGBA{R: 255, A: 128})
		if b.Stats().Primitives != 1 || len(b.vertices) != 4 || len(b.indices) != 6 {
			t.Fatalf("joint would blend multiple coverage primitives: %+v", b.Stats())
		}
		for _, vertex := range b.vertices {
			// Negative alpha is only a shader mode tag. The shader restores
			// its sign once, and evaluates the union before source-over blend.
			if vertex.ColorA != -float32(128)/255 || vertex.ColorR != float32(128)/255 || vertex.Custom3 != 4 {
				t.Fatalf("invalid union parameters or premultiplication: %+v", vertex)
			}
		}
	}
}

func TestLineRepeatedAndCollinearVertices(t *testing.T) {
	for _, points := range [][][2]float64{
		{{0, 0}, {0, 0}, {10, 0}},
		{{0, 0}, {10, 0}, {10, 0}},
		{{0, 0}, {10, 0}, {20, 0}, {30, 0}},
		{{0, 0}, {20, 0}, {-10, 0}, {10, 0}},
	} {
		b := &Backend{scale: 1, shared: &resources{}}
		b.Line(points, 4, color.NRGBA{R: 255, A: 128})
		if b.Stats().Primitives != 1 || len(b.vertices) != 4 {
			t.Fatalf("straight stroke was split or lost: %+v", b.Stats())
		}
		for _, v := range b.vertices {
			if !finite(float64(v.DstX)) || !finite(float64(v.DstY)) || v.ColorA <= 0 {
				t.Fatalf("degenerate points generated invalid segment: %+v", v)
			}
		}
	}
	b := &Backend{scale: 1, shared: &resources{}}
	b.Line([][2]float64{{1, 1}, {1, 1}, {1, 1}}, 4, color.NRGBA{A: 128})
	if len(b.vertices) != 0 {
		t.Fatal("zero-length path generated invalid geometry")
	}
}

func TestTrailJointsRemainBatched(t *testing.T) {
	b := &Backend{scale: 1, shared: &resources{}}
	for i := 0; i < 360; i++ {
		x := float64(i)
		b.Line([][2]float64{{x, 0}, {x + 1, 2}, {x + 3, 3}}, 2, color.NRGBA{R: 100, A: 50})
	}
	if b.Stats().Primitives != 360 || b.Stats().DrawCalls != 0 || len(b.vertices) != 1440 {
		t.Fatalf("trail union broke shape batching: %+v", b.Stats())
	}
}

func TestClipUniformsUsePhysicalCoordinatesAndOutsideSense(t *testing.T) {
	b := &Backend{clips: []clip{{box: fluidui.Rect{X: 10, Y: 20, W: 100, H: 60}, radius: 8}, {box: fluidui.Rect{X: 18, Y: 28, W: 84, H: 44}, radius: 4, outside: true}}}
	u := b.clipUniforms()
	if u["ClipCount"] != 2 {
		t.Fatal("nested clips lost")
	}
	boxes := u["ClipBoxes"].([]float32)
	params := u["ClipParams"].([]float32)
	if boxes[0] != 60 || boxes[1] != 50 || boxes[2] != 50 || boxes[3] != 30 || params[0] != 8 || params[1] != 0 || params[2] != 4 || params[3] != 1 {
		t.Fatalf("incorrect clip geometry: %v %v", boxes[:8], params[:4])
	}
}

func TestBatchClipUniformsResetBetweenDraws(t *testing.T) {
	b := &Backend{scale: 2}
	b.origin.X = 12
	b.clips = []clip{{outside: true, radius: 4, projectiveInverse: fluidui.ProjectiveMatrix{1, 2, 3, 4, 5, 6, 7, 8, 9}}, {radius: 5}}
	var batch clipUniformBuffer
	first := batch.fill(b)
	if first["ClipCount"] != 2 || first["ClipRowsW"].([]float32)[0] != 3.5 {
		t.Fatal("projective clip missing")
	}
	b.clips = []clip{{radius: 3}}
	b.origin.X = 0
	second := batch.fill(b)
	if second["ClipCount"] != 1 || second["TargetOrigin"].([]float32)[0] != 0 {
		t.Fatal("old clip count or origin")
	}
	for name, want := range b.clipUniforms() {
		if name == "ClipCount" {
			continue
		}
		for i, v := range want.([]float32) {
			if got := second[name].([]float32)[i]; got != v {
				t.Fatalf("%s[%d] = %v, want %v", name, i, got, v)
			}
		}
	}
	if allocs := testing.AllocsPerRun(100, func() { batch.fill(b) }); allocs != 0 {
		t.Fatalf("repeated batch clip setup allocated %v times", allocs)
	}
}

func TestTriangulateKeepsVerticesOnEarBoundary(t *testing.T) {
	// Vertex 3 is exactly on the diagonal of the first candidate ear.
	// Removing vertex 0 first would leave a degenerate triangle.
	points := [][2]float64{{0, 0}, {4, 0}, {4, 4}, {2, 2}, {0, 4}}
	indices := triangulate(points)
	if len(indices) != 9 {
		t.Fatalf("incomplete triangulation: %v", indices)
	}
	for i := 0; i < len(indices); i += 3 {
		if cross(points[indices[i]], points[indices[i+1]], points[indices[i+2]]) <= 0 {
			t.Fatalf("degenerate or reversed triangle: %v", indices[i:i+3])
		}
	}
}
