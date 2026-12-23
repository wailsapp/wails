package jpx

import (
	"bytes"
	"image"
	"os"
	"testing"
)

func decodeFixture(t *testing.T, name string) image.Image {
	t.Helper()
	data, err := os.ReadFile("../testdata/" + name)
	if err != nil {
		t.Skipf("fixture unavailable: %v", err)
	}
	img, err := Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func TestDecodeLossyCodestream(t *testing.T) {
	img := decodeFixture(t, "jpx-lossy.j2k")
	if got := img.Bounds(); got.Dx() != 64 || got.Dy() != 48 {
		t.Fatalf("bounds = %v", got)
	}
	rgba, ok := img.(*image.RGBA)
	if !ok {
		t.Fatalf("decoded image type = %T", img)
	}
	// The lossy fixture is a smooth RGB gradient. Allow codec rounding while
	// still checking that all three components were reconstructed.
	left := rgba.RGBAAt(2, 2)
	right := rgba.RGBAAt(61, 45)
	if left.R > 80 || left.B < 150 {
		t.Fatalf("top-left pixel = %v", left)
	}
	if right.R < 150 || right.B > 120 {
		t.Fatalf("bottom-right pixel = %v", right)
	}
}

func TestDecodeOddJP2(t *testing.T) {
	img := decodeFixture(t, "jpx-odd-lossless.jp2")
	if got := img.Bounds(); got.Dx() != 17 || got.Dy() != 13 {
		t.Fatalf("bounds = %v", got)
	}
	rgba := img.(*image.RGBA)
	top := rgba.RGBAAt(8, 0)
	bottom := rgba.RGBAAt(8, 12)
	if top.R < 200 || top.B > 40 {
		t.Fatalf("top pixel = %v, want red", top)
	}
	if bottom.B < 200 || bottom.R > 40 {
		t.Fatalf("bottom pixel = %v, want blue", bottom)
	}
}

func TestDecodeGrayscaleCodestream(t *testing.T) {
	img := decodeFixture(t, "jpx-gray-lossy.j2k")
	if got := img.Bounds(); got.Dx() != 31 || got.Dy() != 19 {
		t.Fatalf("bounds = %v", got)
	}
	rgba := img.(*image.RGBA)
	seen := map[uint8]bool{}
	for y := 0; y < 19; y++ {
		for x := 0; x < 31; x++ {
			c := rgba.RGBAAt(x, y)
			if c.R != c.G || c.G != c.B {
				t.Fatalf("grayscale pixel at %d,%d = %v", x, y, c)
			}
			seen[c.R] = true
		}
	}
	if len(seen) < 4 {
		t.Fatalf("grayscale fixture has only %d distinct levels", len(seen))
	}
}

func TestDecodeTiledJP2(t *testing.T) {
	img := decodeFixture(t, "jpx-tiled.jp2")
	if got := img.Bounds(); got.Dx() != 64 || got.Dy() != 48 {
		t.Fatalf("bounds = %v", got)
	}
	rgba := img.(*image.RGBA)
	top := rgba.RGBAAt(1, 1)
	bottom := rgba.RGBAAt(62, 46)
	if top.R < 200 || top.B > 40 {
		t.Fatalf("top pixel = %v, want red", top)
	}
	if bottom.B < 200 || bottom.R > 40 {
		t.Fatalf("bottom pixel = %v, want blue", bottom)
	}
}
