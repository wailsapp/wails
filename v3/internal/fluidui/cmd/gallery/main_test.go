package main

import (
	"math"
	"testing"
)

func TestGalleryRequiresSoftwareForGPUExport(t *testing.T) {
	if err := validateGalleryOptions("capture.png", 1, 0, false); err == nil {
		t.Fatal("hardware framebuffer readback accepted")
	}
	if err := validateGalleryOptions("capture.png", 1, 0, true); err != nil {
		t.Fatal(err)
	}
	if err := validateGalleryOptions("", 1, 0, false); err != nil {
		t.Fatal(err)
	}
}

func TestGallerySoftwareRequiresBoundedTest(t *testing.T) {
	for _, frames := range []int{0, 601} {
		if err := validateGalleryOptions("", 1, frames, true); err == nil {
			t.Fatalf("unbounded software test accepted: %d", frames)
		}
	}
	if err := validateGalleryOptions("", 1, 120, true); err != nil {
		t.Fatal(err)
	}
}

func TestGalleryRejectsInvalidDimensions(t *testing.T) {
	for _, scale := range []float64{0, -1, .1, 3, math.NaN(), math.Inf(1)} {
		if err := validateGalleryOptions("", scale, 1, false); err == nil {
			t.Fatalf("invalid scale accepted: %v", scale)
		}
	}
}
