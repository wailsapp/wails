package vector

import (
	"image"
	"testing"
)

// The size of a stencil image follows the stencil alone: the same shape gets the same image size
// whatever has been drawn, which is what keeps its rasterization the same.
func TestStencilSizeFollowsTheStencil(t *testing.T) {
	for _, s := range []image.Point{{}, {1, 1}, {15, 17}, {48, 1872}, {1000, 90}, {4093, 4093}} {
		got := stencilSize(s, 4093)
		if got != stencilSize(s, 4093) {
			t.Errorf("stencilSize(%v) is not stable", s)
		}
		if got.X < min(s.X, 4093) || got.Y < min(s.Y, 4093) {
			t.Errorf("stencilSize(%v) = %v does not hold the stencil", s, got)
		}
		if got.X > 4093 || got.Y > 4093 {
			t.Errorf("stencilSize(%v) = %v exceeds the largest image", s, got)
		}
	}
	// Close shapes share an image; far ones do not.
	if stencilSize(image.Pt(100, 100), 4093) != stencilSize(image.Pt(101, 99), 4093) {
		t.Error("shapes of about one size should share an image size")
	}
	if stencilSize(image.Pt(100, 100), 4093) == stencilSize(image.Pt(400, 100), 4093) {
		t.Error("shapes of different sizes should not share an image size")
	}
}

// A batch that needs an image past the pool's limit frees the images it does not hold, and only those.
func TestStencilPoolEvictsIdleImagesOnly(t *testing.T) {
	small, large := image.Pt(16, 16), image.Pt(32, 32)
	pool := stencilPool{limit: 3 * small.X * small.Y}

	pool.beginBatch()
	for range 3 {
		pool.take(small, small)
	}

	// Holds one small image and needs a large one: the two small ones it does not hold are freed.
	pool.beginBatch()
	held := pool.take(small, small)
	pool.take(large, large)
	if got := len(pool.images[small]); got != 1 || pool.images[small][0] != held {
		t.Errorf("only the held small image should be left: %d small images", got)
	}
	if got, want := pool.pixels, small.X*small.Y+large.X*large.Y; got != want {
		t.Errorf("pool holds %d pixels, want %d", got, want)
	}
}

// With every image of a size held and one more wanted, nothing is idle to free: the pool goes past its
// limit for the batch (and does not free an image the batch holds).
func TestStencilPoolGrowsPastItsLimitForOneBatch(t *testing.T) {
	small := image.Pt(16, 16)
	pool := stencilPool{limit: 2 * small.X * small.Y}

	pool.beginBatch()
	pool.take(small, small)
	pool.take(small, small)

	pool.beginBatch()
	imgs := []any{pool.take(small, small), pool.take(small, small), pool.take(small, small)}
	if got := len(pool.images[small]); got != 3 {
		t.Fatalf("a batch holding three small images: the pool has %d", got)
	}
	for i, img := range pool.images[small] {
		if img != imgs[i] {
			t.Errorf("image %d is not the one the batch took", i)
		}
	}

	// The next batch holds nothing yet, and the pool is past its limit: all of it is freed.
	pool.beginBatch()
	if len(pool.images) != 0 || pool.pixels != 0 {
		t.Errorf("a pool past its limit should be freed when a batch begins: %d sizes, %d pixels", len(pool.images), pool.pixels)
	}
}
