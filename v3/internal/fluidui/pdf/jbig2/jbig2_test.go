package jbig2

import (
	"bytes"
	"os"
	"testing"
)

func TestDecodeEmbeddedSymbolRegion(t *testing.T) {
	data, err := os.ReadFile("../testdata/jbig2-symbol.jb2")
	if err != nil {
		t.Skipf("fixture unavailable: %v", err)
	}
	dec, err := NewDecoderEmbedded(bytes.NewReader(data), nil)
	if err != nil {
		t.Fatal(err)
	}
	img, err := dec.Decode()
	if err != nil {
		t.Fatal(err)
	}
	if got := img.Bounds(); got.Dx() != 399 || got.Dy() != 400 {
		t.Fatalf("bounds = %v", got)
	}
	dark := 0
	for y := 0; y < img.Bounds().Dy(); y += 4 {
		for x := 0; x < img.Bounds().Dx(); x += 4 {
			r, _, _, _ := img.At(x, y).RGBA()
			if r < 0x8000 {
				dark++
			}
		}
	}
	if dark == 0 {
		t.Fatal("decoded page has no dark pixels")
	}
}
