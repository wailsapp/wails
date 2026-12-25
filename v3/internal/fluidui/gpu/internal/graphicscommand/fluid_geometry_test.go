package graphicscommand

import (
	"image"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphics"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/shaderir"
)

func TestMergedGeometrySurvivesQueueGrowth(t *testing.T) {
	var q commandQueue
	dst := &Image{screen: true, width: 32, height: 32}
	shader := &Shader{ir: &shaderir.Program{VertexFunc: shaderir.VertexFunc{Block: &shaderir.Block{}}, FragmentFunc: shaderir.FragmentFunc{Block: &shaderir.Block{}}}}
	var srcs [graphics.ShaderSrcImageCount]*Image
	var regions [graphics.ShaderSrcImageCount]image.Rectangle
	vertices := make([]float32, 3*graphics.VertexFloatCount)
	for i := range 1024 {
		vertices[0] = float32(i)
		q.EnqueueDrawTrianglesCommand(dst, srcs, vertices, []uint32{0, 1, 2}, graphicsdriver.BlendCopy, image.Rect(0, 0, 32, 32), regions, shader, nil)
	}
	if len(q.commands) != 1 {
		t.Fatalf("got %d commands for a single batch", len(q.commands))
	}
	if cap(q.uint32sBuffer.buf) > roundUpPower2(2*graphics.PreservedUniformDwordCount) {
		t.Fatalf("merged uniforms consumed %d words", cap(q.uint32sBuffer.buf))
	}
	draw := q.commands[0].(*drawTrianglesCommand)
	if draw.vertexFloats != 1024*len(vertices) || draw.numIndices() != 3072 {
		t.Fatal("merged draw lost geometry")
	}
	for i := range 1024 {
		start := uint32(i * 3)
		if q.vertices[i*len(vertices)] != float32(i) || !slices.Equal(q.indices[i*3:i*3+3], []uint32{start, start + 1, start + 2}) {
			t.Fatalf("incorrect triangle %d after growth", i)
		}
	}
	q.drawTrianglesCommandPool.put(draw)
	pooled := q.drawTrianglesCommandPool.get()
	if pooled.dst != nil || pooled.shader != nil || pooled.uniforms != nil || len(pooled.dstRegions) != 0 || cap(pooled.dstRegions) == 0 {
		t.Fatal("pool should keep only reusable region storage")
	}
}

func TestQueueReleasesOneOffGeometry(t *testing.T) {
	var q commandQueue
	large := func() {
		q.vertices = appendGeometry(q.vertices, make([]float32, 1<<19))
		q.indices = appendGeometry(q.indices, make([]uint32, 1<<16))
		q.resetGeometry()
	}
	large()
	if q.vertices != nil || q.indices != nil {
		t.Fatal("initial spike retained")
	}
	large()
	if cap(q.vertices) == 0 || cap(q.indices) == 0 {
		t.Fatal("recurring geometry lost its storage")
	}
	q.resetGeometry()
	if cap(q.vertices) == 0 {
		t.Fatal("a single empty frame discarded recurring geometry")
	}
	for range 5 {
		q.resetGeometry()
	}
	if q.vertices != nil || q.indices != nil {
		t.Fatal("queue retained a previous large workload")
	}
	q.vertices = make([]float32, 64)
	q.resetGeometry()
	if cap(q.vertices) != 64 || len(q.vertices) != 0 {
		t.Fatal("lost small reusable storage")
	}
}

func TestMediumGeometryReleasedAfterSustainedDrop(t *testing.T) {
	var q commandQueue
	q.vertices = make([]float32, 128<<10)
	q.resetGeometry()
	for range 30 {
		q.resetGeometry()
		q.vertices = q.vertices[:64<<10]
		q.resetGeometry()
	}
	for range lightFrameLimit {
		q.vertices = q.vertices[:128]
		q.resetGeometry()
	}
	if q.vertices != nil {
		t.Fatal("retained the previous view's geometry")
	}
}

func TestUniformBufferReleasesAfterSustainedDrop(t *testing.T) {
	var b uint32sBuffer
	b.alloc(64 << 10)
	b.reset()
	for range 2 {
		for range lightFrameLimit - 1 {
			b.alloc(128)
			b.reset()
		}
		if cap(b.buf) != 64<<10 {
			t.Fatal("brief lull discarded reusable uniforms")
		}
		b.alloc(32 << 10)
		b.reset()
	}
	for range lightFrameLimit {
		b.alloc(128)
		b.reset()
	}
	if b.buf != nil {
		t.Fatal("held large uniforms after a sustained drop")
	}
	b.alloc(128)
	for range 2 * lightFrameLimit {
		b.reset()
	}
	if cap(b.buf) != 128 {
		t.Fatal("discarded small reusable storage")
	}
}
