package fluidui

import (
	"crypto/sha256"
	"fmt"
	"image/color"
	"math"
	"testing"
)

func TestMotionLogoCanonicalWhiteTextArtwork(t *testing.T) {
	// This is the original white-text Wails SVG, copied without modifications.
	const sourceHash = "c842e396fb8ddab8443aaf821409e78b312805e79e989e8a4cbb272b13d2acf2"
	if got := fmt.Sprintf("%x", sha256.Sum256([]byte(motionLogoSVG))); got != sourceHash {
		t.Fatalf("canonical white-text SVG changed: %s", got)
	}
	if len(motionLogoPoints) != 16384*7 {
		t.Fatalf("expected 16384 complete point records, got %d bytes", len(motionLogoPoints))
	}
	const sampleHash = "993bfb001cdc2a216ae2ba734eabb626a8d6b655037e4fe56b2fd1fb09776ee1"
	if got := fmt.Sprintf("%x", sha256.Sum256(motionLogoPoints)); got != sampleHash {
		t.Fatalf("SVG interior sample data changed: %s", got)
	}
	// Increasing the available density must not move existing particles.
	const originalPrefixHash = "47980de3eba76d3c8f5b3d21b53e3f25a4fa99dcc6e88bb44fd0b81413cce6bd"
	if got := fmt.Sprintf("%x", sha256.Sum256(motionLogoPoints[:4096*7])); got != originalPrefixHash {
		t.Fatalf("original 4096 sample prefix changed: %s", got)
	}
}

func TestMotionLogoFilledColorCoverage(t *testing.T) {
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	// Source-space x bounds for W, A, I, L and S; their y bounds are 255–296.
	letters := [5][2]float64{{87, 131}, {154, 186}, {217, 235}, {270, 291}, {322, 350}}
	var letterPoints [5]int
	redShades := make(map[color.NRGBA]bool)
	quadrants := [4]int{}
	for index := range 16384 {
		p := motionLogoPoint(index, 16384)
		if math.IsNaN(p.x) || math.IsNaN(p.y) || math.Abs(p.x) > 1 || math.Abs(p.y) > 327.0/413 || p.color.A != 255 {
			t.Fatalf("invalid source sample %d: %+v", index, p)
		}
		x, y := (p.x+1)*413/2, (327-p.y*413)/2
		if p.color == white {
			if index < 600 && y >= 255 && y <= 296 {
				for letter, bounds := range letters {
					if x >= bounds[0] && x <= bounds[1] {
						letterPoints[letter]++
					}
				}
			}
			continue
		}
		if p.color.R < 107 || p.color.R > 227 || p.color.G > 50 || p.color.B < 13 || p.color.B > 50 {
			t.Fatalf("sample %d lost the source's red gradient: %+v", index, p.color)
		}
		redShades[p.color] = true
		quadrant := 0
		if p.x > 0 {
			quadrant++
		}
		if p.y > 0 {
			quadrant += 2
		}
		quadrants[quadrant]++
	}
	for letter, points := range letterPoints {
		if points < 5 {
			t.Errorf("600-point thumbnail loses white letter %c: %d points", "WAILS"[letter], points)
		}
	}
	if len(redShades) < 100 {
		t.Errorf("red gradient flattened to %d shades", len(redShades))
	}
	for quadrant, points := range quadrants {
		if points < 50 {
			t.Errorf("logo quadrant %d has inadequate filled coverage: %d points", quadrant, points)
		}
	}
}

func TestMotionLogoDensityPreservesExistingParticles(t *testing.T) {
	for _, count := range []int{64, 600, 1800, 4096, 12000, 16384} {
		for index := range count {
			if got, want := motionLogoPoint(index, count), motionLogoPoint(index, 16384); got != want {
				t.Fatalf("particle %d moved or changed colour at density %d", index, count)
			}
		}
	}
	for _, count := range []int{-1, 0, 100000} {
		for _, index := range []int{-10000, 0, 10000} {
			p := motionLogoPoint(index, count)
			if math.IsNaN(p.x) || math.IsNaN(p.y) || p.color.A != 255 {
				t.Fatalf("unbounded request produced invalid sample: %+v", p)
			}
		}
	}
}
