package gpudraw

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
)

func TestTextAdvancesMatchBrowser(t *testing.T) {
	data, err := os.ReadFile("../../../pkg/fluidui/testdata/font-advances-browser.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		FontSHA256 string
		States     []struct {
			Text        string
			Size, Width float64
			Weight      int
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	font, err := os.ReadFile("../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	if fixture.FontSHA256 != fmt.Sprintf("%x", sha256.Sum256(font)) || len(fixture.States) != 80 {
		t.Fatal("browser advance fixtures are stale or incomplete")
	}
	cache := testFontCache(t)
	for i, state := range fixture.States {
		for _, scale := range []float64{1, 1.25, 2} {
			t.Run(fmt.Sprintf("%d/%gx", i, scale), func(t *testing.T) {
				face := cache.face(state.Size*scale, state.Size, state.Weight)
				width, _ := text.Measure(state.Text, face, 0)
				t.Logf("native=%g browser=%g delta=%g", width/scale, state.Width, width/scale-state.Width)
				// Chromium's inline box rounds up to 1/64 logical pixels;
				// the native cumulative pen rounds to 1/64 device pixels.
				bound := 1./64 + .5/(64*scale)
				if math.Abs(width/scale-state.Width) > bound {
					t.Fatalf("%gpx weight %d: native=%g browser=%g bound=%g", state.Size, state.Weight, width/scale, state.Width, bound)
				}
				glyphs := text.AppendLazyGlyphs(nil, state.Text, face, nil)
				last := glyphs[len(glyphs)-1]
				if last.OriginX+last.AdvanceX != width {
					t.Fatal("rendered glyph positions disagree with measurement")
				}
			})
		}
	}
}
