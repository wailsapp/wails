package gpudraw

import (
	"math/rand"
	"testing"
)

// comparePicturesByteByByte is VerifyFrame's comparison as it was before it skipped
// alike rows: every byte looked at. comparePictures must give the same answer.
func comparePicturesByteByByte(before, after []byte, width int) (x, y, n, steps int) {
	x, y = -1, -1
	for i := range before {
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
	return x, y, n, steps
}

func TestComparePicturesMatchesEveryByte(t *testing.T) {
	const width, height = 517, 203 // not a multiple of the chunk, so the last chunk is short
	rng := rand.New(rand.NewSource(324))
	base := make([]byte, 4*width*height)
	rng.Read(base)
	for _, tc := range []struct {
		name  string
		edits map[int]int // byte index → change
	}{
		{"alike", nil},
		{"one step", map[int]int{9000: 1}},
		{"one difference", map[int]int{4*width*100 + 4*17 + 2: 40}},
		{"first and last byte", map[int]int{0: 9, 4*width*height - 1: -9}},
		{"chunk edges", map[int]int{compareChunk - 1: 3, compareChunk: -1, 2*compareChunk + 1: 200}},
		{"steps and differences", map[int]int{5: 1, 6: -1, 70000: 2, 300000: -77, 400001: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			after := append([]byte(nil), base...)
			for i, d := range tc.edits {
				after[i] = byte(int(after[i]) + d)
			}
			wx, wy, wn, ws := comparePicturesByteByByte(base, after, width)
			x, y, n, s := comparePictures(base, after, width)
			if x != wx || y != wy || n != wn || s != ws {
				t.Fatalf("comparePictures = (%d,%d) n=%d steps=%d, want (%d,%d) n=%d steps=%d", x, y, n, s, wx, wy, wn, ws)
			}
		})
	}
}

func TestVerifyBuffersAreKeptBetweenFrames(t *testing.T) {
	var b Backend
	before, after := b.verifyBuffers(64)
	if len(before) != 64 || len(after) != 64 || &before[0] == &after[0] {
		t.Fatalf("buffers %d/%d, shared %v", len(before), len(after), &before[0] == &after[0])
	}
	again, _ := b.verifyBuffers(64)
	if &again[0] != &before[0] {
		t.Fatal("a second check of the same size allocated new buffers")
	}
	if bigger, _ := b.verifyBuffers(128); len(bigger) != 128 {
		t.Fatalf("a resized frame got %d bytes, want 128", len(bigger))
	}
}
