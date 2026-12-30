package glyphmask

import (
	"bytes"
	"errors"
	"image"
	"math"
	"os"
	"runtime"
	"sync"
	"testing"
	"unsafe"

	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"
)

func testFace(t *testing.T) (*Face, uint32) {
	t.Helper()
	if _, err := loadAPI(); errors.Is(err, ErrUnavailable) {
		t.Skipf("optional FreeType library unavailable: %v", err)
	}
	data, err := os.ReadFile("../../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := font.ParseTTF(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	gid, ok := parsed.NominalGlyph('S')
	if !ok {
		t.Fatal("fixture is missing S")
	}
	face, err := Open(data, 0)
	if err != nil {
		t.Fatal(err)
	}
	// FreeType retains a private pinned copy, not the caller's mutable bytes.
	clear(data)
	runtime.GC()
	t.Cleanup(face.Close)
	return face, uint32(gid)
}

func TestMaskOwnsDataAndSupportsSizesAndPhases(t *testing.T) {
	face, gid := testFace(t)
	for _, size := range []float64{11, 14, 17.5, 28, 40} {
		var first *image.Alpha
		for phase := uint8(0); phase < 4; phase++ {
			mask, err := face.Rasterize(gid, size, []Variation{{0x77676874, 500}, {0x6f70737a, 14}}, phase)
			if err != nil {
				t.Fatal(err)
			}
			if mask == nil || mask.Rect.Empty() || mask.Rect.Min.Y >= 0 {
				t.Fatalf("missing baseline-relative mask: %v", mask)
			}
			if phase == 0 {
				first = mask
			} else if mask.Rect == first.Rect && bytes.Equal(mask.Pix, first.Pix) {
				t.Fatal("quarter-pixel phase was lost")
			}
		}
	}
}

func TestMaskVariableWeightCanBeRestored(t *testing.T) {
	face, gid := testFace(t)
	light, err := face.Rasterize(gid, 14, []Variation{{0x77676874, 300}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	bold, err := face.Rasterize(gid, 14, []Variation{{0x77676874, 800}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(light.Pix, bold.Pix) {
		t.Fatal("variable weight was ignored")
	}
	again, err := face.Rasterize(gid, 14, []Variation{{0x77676874, 300}}, 0)
	if err != nil || again.Rect != light.Rect || !bytes.Equal(again.Pix, light.Pix) {
		t.Fatal("restoring variation did not restore coverage")
	}
}

func TestMaskValidationAndClose(t *testing.T) {
	face, gid := testFace(t)
	for _, size := range []float64{-1, 0, math.NaN(), math.Inf(1), 4097} {
		if _, err := face.Rasterize(gid, size, nil, 0); err == nil {
			t.Fatalf("accepted invalid size %g", size)
		}
	}
	if _, err := face.Rasterize(gid, 14, nil, 4); err == nil {
		t.Fatal("accepted invalid phase")
	}
	if _, err := face.Rasterize(math.MaxUint32, 14, nil, 0); err == nil {
		t.Fatal("accepted invalid glyph")
	}
	if _, err := face.Rasterize(gid, 14, []Variation{{0x77676874, float32(math.NaN())}}, 0); err == nil {
		t.Fatal("accepted invalid variation")
	}
	face.Close()
	face.Close()
	if _, err := face.Rasterize(gid, 14, nil, 0); err == nil {
		t.Fatal("used a closed face")
	}
	if _, err := Open(nil, 0); err == nil {
		t.Fatal("accepted empty font")
	}
	if _, err := Open([]byte("invalid font"), 0); err == nil {
		t.Fatal("accepted malformed font")
	}
}

func TestMaskConcurrentFaceUse(t *testing.T) {
	face, gid := testFace(t)
	var wg sync.WaitGroup
	for phase := uint8(0); phase < 4; phase++ {
		wg.Go(func() {
			for i := 0; i < 20; i++ {
				if _, err := face.Rasterize(gid, float64(12+i), nil, phase); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
}

func TestCopyMaskHandlesSignedStrideAndOwnedCoverage(t *testing.T) {
	pixels := []byte{1, 2, 0, 3, 4, 0}
	for _, pitch := range []int32{3, -3} {
		buffer := unsafe.Pointer(&pixels[0])
		want := []byte{1, 2, 3, 4}
		if pitch < 0 {
			buffer = unsafe.Pointer(&pixels[3])
			want = []byte{3, 4, 1, 2}
		}
		mask, err := copyMask(bitmap{rows: 2, width: 2, pitch: pitch, buffer: buffer, mode: 2, grays: 256}, -2, -4)
		if err != nil {
			t.Fatal(err)
		}
		if mask.Rect != image.Rect(-2, -4, 0, -2) || !bytes.Equal(mask.Pix, want) {
			t.Fatalf("wrong signed-stride copy: %+v", mask)
		}
		mask.Pix[0] = 99
		if pixels[0] != 1 || pixels[3] != 3 {
			t.Fatal("mask aliases native memory")
		}
	}
	if _, err := copyMask(bitmap{rows: 2, width: 2, pitch: 1, buffer: unsafe.Pointer(&pixels[0]), mode: 2, grays: 256}, 0, 0); err == nil {
		t.Fatal("accepted undersized stride")
	}
}
