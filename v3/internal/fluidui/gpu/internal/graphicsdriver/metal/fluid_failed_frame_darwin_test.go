// Maintained by fluidui's Ebitengine preparation script.
//go:build darwin

package metal

import (
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/cocoa"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver/metal/mtl"
)

type failedFrameStatus struct{ status mtl.CommandBufferStatus }

func (b *failedFrameStatus) Status() mtl.CommandBufferStatus { return b.status }

func TestFailedFrameDrainStatuses(t *testing.T) {
	for _, test := range []struct {
		name   string
		status mtl.CommandBufferStatus
		want   string
	}{
		{"completed", mtl.CommandBufferStatusCompleted, ""},
		{"error-is-terminal", mtl.CommandBufferStatusError, ""},
		{"uncommitted", mtl.CommandBufferStatusNotEnqueued, "status 0"},
		{"enqueued-not-submitted", mtl.CommandBufferStatusEnqueued, "status 1"},
		{"committed-timeout", mtl.CommandBufferStatusCommitted, "timed out"},
		{"scheduled-timeout", mtl.CommandBufferStatusScheduled, "timed out"},
		{"unknown", mtl.CommandBufferStatus(255), "status 255"},
	} {
		t.Run(test.name, func(t *testing.T) {
			start := time.Unix(0, 0)
			now := start
			buffer := &failedFrameStatus{test.status}
			err := waitForFailedFrameBuffers([]failedFrameBuffer{buffer}, func() time.Time { return now }, func(d time.Duration) { now = now.Add(d) })
			if test.want == "" && err != nil || test.want != "" && (err == nil || !strings.Contains(err.Error(), test.want)) {
				t.Fatalf("drain error = %v, want %q", err, test.want)
			}
			elapsed := now.Sub(start)
			if elapsed > failedFrameDrainTimeout || test.want == "timed out" && elapsed != failedFrameDrainTimeout {
				t.Fatalf("wait did not respect deadline: %s", elapsed)
			}
		})
	}
}

func TestFailedFrameDrainWaitsForEveryBuffer(t *testing.T) {
	first := &failedFrameStatus{mtl.CommandBufferStatusCompleted}
	second := &failedFrameStatus{mtl.CommandBufferStatusCommitted}
	third := &failedFrameStatus{mtl.CommandBufferStatusScheduled}
	now := time.Unix(0, 0)
	waits := 0
	err := waitForFailedFrameBuffers([]failedFrameBuffer{first, second, third}, func() time.Time { return now }, func(d time.Duration) {
		waits++
		now = now.Add(d)
		second.status = mtl.CommandBufferStatusError
		if waits == 3 {
			third.status = mtl.CommandBufferStatusCompleted
		}
	})
	if err != nil || waits != 3 {
		t.Fatalf("drain = %v after %d waits; did not wait for every buffer", err, waits)
	}
}

func TestFailedFrameDrainEmptyIsIdempotent(t *testing.T) {
	var g Graphics
	for range 2 {
		if err := g.DrainFailedFrame(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFailedFrameDrainNative(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for offscreen Metal validation")
	}
	g, cb, texture := failedFrameNativeFixture(t)
	if err := g.DrainFailedFrame(); err == nil {
		t.Fatal("drain accepted an uncommitted active buffer")
	}
	if cb.Status() != mtl.CommandBufferStatusNotEnqueued || len(g.frameToCB) != 1 || len(g.buffers) != 1 {
		t.Fatal("refused drain submitted or released native frame resources")
	}
	g.cb = mtl.CommandBuffer{}
	if err := g.DrainFailedFrame(); err == nil {
		t.Fatal("drain accepted a retained render encoder")
	}
	g.flushRenderCommandEncoderIfNeeded()
	blit := cb.BlitCommandEncoder()
	blit.SynchronizeTexture(texture, 0, 0)
	blit.EndEncoding()
	cb.Commit()
	if err := g.DrainFailedFrame(); err != nil {
		t.Fatal(err)
	}
	if len(g.frameToCB) != 0 || len(g.buffers) != 0 || len(g.unusedBuffers) != 0 || len(g.tmpTextures) != 0 || g.vb != (mtl.Buffer{}) {
		t.Fatal("completed drain retained frame storage")
	}
	assertFailedFrameNativeRed(t, texture)
	if err := g.DrainFailedFrame(); err != nil {
		t.Fatal(err)
	}
}

func assertFailedFrameNativeRed(t *testing.T, texture mtl.Texture) {
	t.Helper()
	pixels := make([]byte, 4*4*4)
	if err := texture.GetBytes(pixels, 4*4, mtl.Region{Size: mtl.Size{Width: 4, Height: 4, Depth: 1}}, 0); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(pixels); i += 4 {
		if pixels[i] != 255 || pixels[i+1] != 0 || pixels[i+2] != 0 || pixels[i+3] != 255 {
			t.Fatalf("offscreen clear pixel %d = %v", i/4, pixels[i:i+4])
		}
	}
}

func failedFrameNativeFixture(t *testing.T) (*Graphics, mtl.CommandBuffer, mtl.Texture) {
	t.Helper()
	if systemDefaultDeviceErr != nil {
		t.Fatal(systemDefaultDeviceErr)
	}
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	pool := cocoa.NSAutoreleasePool_new()
	t.Cleanup(pool.Release)
	cq := systemDefaultDevice.NewCommandQueue()
	t.Cleanup(cq.Release)
	descriptor := mtl.TextureDescriptor{TextureType: mtl.TextureType2D, PixelFormat: mtl.PixelFormatRGBA8UNorm, Width: 4, Height: 4, StorageMode: storageMode, Usage: mtl.TextureUsageRenderTarget}
	texture := systemDefaultDevice.NewTextureWithDescriptor(descriptor)
	t.Cleanup(texture.Release)
	cb := cq.CommandBuffer()
	cb.Retain() // Test ownership makes cleanup independent of drain success.
	t.Cleanup(cb.Release)
	cb.Retain() // The graphics driver's tracked ownership.
	buffer := systemDefaultDevice.NewBufferWithLength(16, resourceStorageMode)
	unused := systemDefaultDevice.NewBufferWithLength(16, resourceStorageMode)
	g := &Graphics{cb: cb, tmpTextures: []mtl.Texture{systemDefaultDevice.NewTextureWithDescriptor(descriptor)}, frameToCB: map[int64][]mtl.CommandBuffer{0: {cb}}, buffers: map[int64][]mtl.Buffer{0: {buffer}}, unusedBuffers: map[mtl.Buffer]struct{}{unused: {}}, vb: buffer}
	t.Cleanup(func() {
		g.flushRenderCommandEncoderIfNeeded()
		if status := cb.Status(); status == mtl.CommandBufferStatusCommitted || status == mtl.CommandBufferStatusScheduled {
			cb.WaitUntilCompleted()
		}
		g.releaseFailedFrameStorage()
	})
	var pass mtl.RenderPassDescriptor
	pass.ColorAttachments[0].Texture = texture
	pass.ColorAttachments[0].LoadAction = mtl.LoadActionClear
	pass.ColorAttachments[0].StoreAction = mtl.StoreActionStore
	pass.ColorAttachments[0].ClearColor = mtl.ClearColor{Red: 1, Alpha: 1}
	g.rce = cb.RenderCommandEncoderWithDescriptor(pass)
	return g, cb, texture
}
