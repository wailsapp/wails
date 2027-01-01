package graphicscommand

import "testing"

func TestUniformStorageIdleRelease(t *testing.T) {
	var b uint32sBuffer
	frame := func(allocations, words int) {
		for range allocations {
			b.alloc(words)
		}
		b.reset()
	}

	// One block short of the release, then a frame that overflows 32,768
	// words and leaves a single block in the new storage.
	frame(1, 1<<15)
	for range lightFrameLimit - 1 {
		frame(1, 46)
	}
	frame((1<<15)/46+1, 46)
	if got, want := cap(b.buf), 1<<16; got != want {
		t.Fatalf("capacity after a frame that grew the buffer = %d, want %d", got, want)
	}

	for range lightFrameLimit {
		frame(1, 46)
	}
	if got := cap(b.buf); got != 0 {
		t.Errorf("capacity after %d light frames = %d, want 0", lightFrameLimit, got)
	}
}
