package gpudraw

import "bytes"

// verifyBuffers returns VerifyFrame's two read-back buffers of n bytes, kept on the backend
// between frames: allocating two frames of pixels every check, 12 MB each at 2x,
// spent more time zeroing memory than the GPU spent drawing. ReadPixels fills every byte, so a
// reused buffer needs no clearing.
func (b *Backend) verifyBuffers(n int) (before, after []byte) {
	if len(b.verifyBefore) != n {
		b.verifyBefore, b.verifyAfter = make([]byte, n), make([]byte, n)
	}
	return b.verifyBefore, b.verifyAfter
}

// compareChunk is how many bytes comparePictures compares at once before looking at single
// bytes: a whole frame alike, the usual case, is a handful of memory compares.
const compareChunk = 4096

// comparePictures reports, for two pictures of width pixels, the bytes that differ by more than
// a step of a channel (and the pixel of the first), and how many differ by exactly one step.
// Chunks alike in both are skipped whole; the counts are those of comparing every byte.
func comparePictures(before, after []byte, width int) (x, y, n, steps int) {
	x, y = -1, -1
	for start := 0; start < len(before); start += compareChunk {
		end := min(start+compareChunk, len(before))
		if bytes.Equal(before[start:end], after[start:end]) {
			continue
		}
		for i := start; i < end; i++ {
			switch d := int(before[i]) - int(after[i]); {
			case d == 0:
			case d == 1 || d == -1:
				steps++
			default:
				if n == 0 {
					x, y = (i/4)%width, (i/4)/width
				}
				n++
			}
		}
	}
	return x, y, n, steps
}
