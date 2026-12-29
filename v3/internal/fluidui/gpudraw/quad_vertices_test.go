package gpudraw

import (
	"math"
	"math/rand/v2"
	"reflect"
	"testing"
	"unsafe"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
)

func TestQuadVertexLayout(t *testing.T) {
	typ := reflect.TypeFor[gpu.Vertex]()
	names := []string{"DstX", "DstY", "SrcX", "SrcY", "ColorR", "ColorG", "ColorB", "ColorA", "Custom0", "Custom1", "Custom2", "Custom3"}
	if typ.Size() != 48 || typ.NumField() != len(names) {
		t.Fatal("quad assembly needs updated vertex layout")
	}
	for i, name := range names {
		field := typ.Field(i)
		if field.Name != name || field.Offset != uintptr(i*4) || field.Type.Kind() != reflect.Float32 {
			t.Fatalf("unexpected vertex field: %+v", field)
		}
	}
}

func TestQuadVerticesMatchGo(t *testing.T) {
	random := rand.New(rand.NewPCG(3, 7))
	special := []float64{0, math.Copysign(0, -1), math.Inf(1), math.Inf(-1), math.NaN(), math.SmallestNonzeroFloat64, math.MaxFloat64, math.SmallestNonzeroFloat32, math.MaxFloat32, 1.0000000596046448}
	for trial := 0; trial < 10000; trial++ {
		var destination, source [4][2]float64
		var rgba [4]float32
		var custom [4]float64
		for i := range destination {
			for j := range destination[i] {
				destination[i][j] = math.Float64frombits(random.Uint64())
				source[i][j] = math.Float64frombits(random.Uint64())
				if trial < len(special) {
					destination[i][j], source[i][j] = special[trial], special[(trial+i)%len(special)]
				}
			}
			custom[i] = math.Float64frombits(random.Uint64())
			rgba[i] = math.Float32frombits(random.Uint32())
		}
		var want [4]gpu.Vertex
		var guarded [6]gpu.Vertex
		for i := range guarded {
			guarded[i] = gpu.Vertex{DstX: 123, Custom3: 456}
		}
		before, after := guarded[0], guarded[5]
		writeQuadVerticesGo(&want, &destination, &source, &rgba, &custom)
		got := (*[4]gpu.Vertex)(guarded[1:5])
		writeQuadVertices(got, &destination, &source, &rgba, &custom)
		// Compare bits: signed zero, NaN payloads and infinities must survive exactly.
		gotBits, wantBits := (*[48]uint32)(unsafe.Pointer(got)), (*[48]uint32)(unsafe.Pointer(&want))
		if *gotBits != *wantBits {
			t.Fatalf("trial %d: packed vertices differ from Go", trial)
		}
		if guarded[0] != before || guarded[5] != after {
			t.Fatal("kernel wrote outside its four vertices")
		}
	}
}

func TestFilteredQuadVerticesMatchGo(t *testing.T) {
	random := rand.New(rand.NewPCG(23, 107))
	special := []float64{0, math.Copysign(0, -1), math.Inf(1), math.Inf(-1), math.NaN(), math.SmallestNonzeroFloat64, math.MaxFloat64, math.SmallestNonzeroFloat32, math.MaxFloat32, 1.0000000596046448}
	for trial := range 10000 {
		var destination, source [4][2]float64
		var rgba [4]float32
		origin := [2]float64{math.Float64frombits(random.Uint64()), math.Float64frombits(random.Uint64())}
		for i := range destination {
			for j := range destination[i] {
				destination[i][j] = math.Float64frombits(random.Uint64())
				source[i][j] = math.Float64frombits(random.Uint64())
				if trial < len(special) {
					destination[i][j], source[i][j] = special[trial], special[(trial+i)%len(special)]
				}
			}
			rgba[i] = math.Float32frombits(random.Uint32())
		}
		var want [4]gpu.Vertex
		var guarded [6]gpu.Vertex
		guarded[0], guarded[5] = gpu.Vertex{DstX: 123, Custom3: 456}, gpu.Vertex{DstX: 789, Custom3: 321}
		before, after := guarded[0], guarded[5]
		writeFilteredQuadVerticesGo(&want, &destination, &source, &rgba, &origin)
		got := (*[4]gpu.Vertex)(guarded[1:5])
		writeFilteredQuadVertices(got, &destination, &source, &rgba, &origin)
		if *(*[48]uint32)(unsafe.Pointer(got)) != *(*[48]uint32)(unsafe.Pointer(&want)) {
			t.Fatalf("trial%d: filtered vertices differ from Go", trial)
		}
		if guarded[0] != before || guarded[5] != after {
			t.Fatal("filtered writer escaped its four vertices")
		}
	}
}

var quadBenchmarkResult [4]gpu.Vertex

func BenchmarkQuadVertices(b *testing.B) {
	destination := [4][2]float64{{10.25, 20.5}, {100.75, 20.5}, {10.25, 90.5}, {100.75, 90.5}}
	source := [4][2]float64{{-45, -35}, {45, -35}, {-45, 35}, {45, 35}}
	rgba := [4]float32{.2, .3, .4, .5}
	custom := [4]float64{45, 35, 4, 0}
	for _, kernel := range []struct {
		name  string
		write func(*[4]gpu.Vertex, *[4][2]float64, *[4][2]float64, *[4]float32, *[4]float64)
	}{{"selected", writeQuadVertices}, {"go", writeQuadVerticesGo}} {
		b.Run(kernel.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				kernel.write(&quadBenchmarkResult, &destination, &source, &rgba, &custom)
			}
		})
	}
}

func TestQuadVerticesUnalignedBuffers(t *testing.T) {
	for offset := 0; offset < 2; offset++ {
		coordinates := make([]float64, 8+offset)
		customValues := make([]float64, 4+offset)
		colors := make([]float32, 4+offset)
		// Vertex only requires 4-byte alignment. Exercise both ordinary and shifted
		// buffers so vector loads/stores cannot rely on 16-byte alignment.
		output := make([]float32, 48+offset)
		for i := range coordinates {
			coordinates[i] = float64(i) + .25
		}
		for i := range customValues {
			customValues[i] = float64(i) + .5
		}
		for i := range colors {
			colors[i] = float32(i) / 4
		}
		dst := (*[4][2]float64)(unsafe.Pointer(&coordinates[offset]))
		custom := (*[4]float64)(customValues[offset:])
		rgba := (*[4]float32)(colors[offset:])
		out := (*[4]gpu.Vertex)(unsafe.Pointer(&output[offset]))
		var want [4]gpu.Vertex
		writeQuadVertices(out, dst, dst, rgba, custom)
		writeQuadVerticesGo(&want, dst, dst, rgba, custom)
		if *out != want {
			t.Fatal("unaligned buffers differ")
		}
		origin := (*[2]float64)(customValues[offset:])
		writeFilteredQuadVertices(out, dst, dst, rgba, origin)
		writeFilteredQuadVerticesGo(&want, dst, dst, rgba, origin)
		if *out != want {
			t.Fatal("unaligned filtered buffers differ")
		}
	}
}

func BenchmarkFilteredQuadVertices(b *testing.B) {
	destination := [4][2]float64{{10.25, 20.5}, {30.75, 20.5}, {10.25, 45.5}, {30.75, 45.5}}
	source := [4][2]float64{{173.375, 63.25}, {188.5, 63.25}, {173.375, 82.375}, {188.5, 82.375}}
	origin := [2]float64{173, 63}
	rgba := [4]float32{.2, .3, .4, .5}
	for _, kernel := range []struct {
		name  string
		write func(*[4]gpu.Vertex, *[4][2]float64, *[4][2]float64, *[4]float32, *[2]float64)
	}{{"selected", writeFilteredQuadVertices}, {"go", writeFilteredQuadVerticesGo}} {
		b.Run(kernel.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				kernel.write(&quadBenchmarkResult, &destination, &source, &rgba, &origin)
			}
		})
	}
}
