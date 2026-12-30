package gpudraw

import (
	"encoding/json"
	"math"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type baselineInput struct {
	Font              string
	Size, Height, Top float64
}

type baselineFixture struct {
	baselineInput
	Baseline float64
}

func browserBaselines(t *testing.T) []baselineFixture {
	t.Helper()
	data, err := os.ReadFile("../../../pkg/fluidui/testdata/text-baselines-browser.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct{ States []baselineFixture }
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile("../../../pkg/fluidui/testdata/text-baselines.json")
	if err != nil {
		t.Fatal(err)
	}
	var inputs []baselineInput
	if err := json.Unmarshal(data, &inputs); err != nil {
		t.Fatal(err)
	}
	if len(inputs) == 0 || len(inputs) != len(fixture.States) {
		t.Fatal("browser baseline fixture coverage differs from inputs")
	}
	for i, state := range fixture.States {
		if state.baselineInput != inputs[i] {
			t.Fatalf("browser baseline fixture %d is stale", i)
		}
	}
	return fixture.States
}

func TestTextBaselinesMatchBrowserLineBoxes(t *testing.T) {
	states := browserBaselines(t)
	sources := make(map[string]*text.GoTextFaceSource)
	for name, file := range map[string]string{"Inter": "../assets/Inter.ttf", "Arabic": "../../../pkg/fluidui/testdata/fonts/NotoSansArabic.ttf", "Japanese": "../gpu/text/testdata/MPLUS1p-Regular.ttf"} {
		f, err := os.Open(file)
		if err != nil {
			t.Fatal(err)
		}
		source, err := text.NewGoTextFaceSource(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		sources[name] = source
	}
	for _, state := range states {
		for _, scale := range []float64{1, 1.25, 2} {
			face := &text.GoTextFace{Source: sources[state.Font], Size: state.Size * scale}
			face.SetVariation(text.Tag(0x77676874), 400)
			face.SetVariation(text.Tag(0x6f70737a), float32(state.Size))
			metrics := face.Metrics()
			_, y := textOrigin(fluidui.Rect{Y: state.Top, H: state.Height}, 0, metrics.HAscent, metrics.HDescent, scale, false)
			got := math.Round(y*scale) + math.Floor(metrics.HAscent)
			want := math.Round(math.Round(state.Baseline) * scale)
			if got != want {
				t.Errorf("%s %gpx in %gpx at y=%g scale=%g: baseline=%g, browser=%g (logical %g)", state.Font, state.Size, state.Height, state.Top, scale, got, want, state.Baseline)
			}
		}
	}
}
