package fluidui

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"slices"
	"strconv"
	"testing"
)

// The value axis is labelled at round numbers. Before, it showed
// a count's ticks at 0.25, 0.5 and 0.75 and a pipeline's at $1.88 and $5.63.
func TestChartTicksAreRoundNumbers(t *testing.T) {
	cases := []struct {
		name   string
		values []float64
		want   []float64
	}{
		{"a count of one", []float64{1, 0, 1}, []float64{0, 1}},
		{"small counts", []float64{3, 1, 2}, []float64{0, 1, 2, 3}},
		{"counts up to seven", []float64{7, 2}, []float64{0, 2, 4, 6, 8}},
		{"money up to 7.5", []float64{1.5, 7.5, 4.5}, []float64{0, 2, 4, 6, 8}},
		{"money up to 48,290", []float64{31000, 48290, 35000}, []float64{0, 20000, 40000, 60000}},
		{"fractions under one", []float64{0.12, 0.9}, []float64{0, 0.25, 0.5, 0.75, 1}},
		{"signed", []float64{40, -20}, []float64{-20, 0, 20, 40}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := ChartOptions{Type: ChartBar, Labels: make([]string, len(tc.values)), Series: []ChartSeries{{Key: "s", Values: tc.values}}}
			lo, hi := chartDomain(&c)
			got := chartTicks(&c, lo, hi)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("ticks %v, want %v (domain [%g, %g])", got, tc.want, lo, hi)
			}
			if lo != tc.want[0] || hi != tc.want[len(tc.want)-1] {
				t.Fatalf("domain [%g, %g] doesn't run from the first tick to the last: %v", lo, hi, got)
			}
		})
	}
}

// Whole-number data never gets a fractional tick, however its range falls.
func TestChartTicksOfCountsAreWholeNumbers(t *testing.T) {
	for top := 1; top <= 400; top++ {
		c := ChartOptions{Type: ChartLine, Labels: []string{"a", "b"}, Series: []ChartSeries{{Key: "s", Values: []float64{0, float64(top)}}}}
		lo, hi := chartDomain(&c)
		ticks := chartTicks(&c, lo, hi)
		if len(ticks) < 2 || len(ticks) > 2*chartTickTarget+1 {
			t.Fatalf("top %d: %d ticks %v", top, len(ticks), ticks)
		}
		for _, tick := range ticks {
			if tick != float64(int(tick)) {
				t.Fatalf("top %d: fractional tick %g in %v", top, tick, ticks)
			}
		}
		if hi < float64(top) {
			t.Fatalf("top %d: domain ends at %g, below the data", top, hi)
		}
	}
}

// Every tick is a round step from the last, for any range of real values.
func TestChartTickStepsAreRound(t *testing.T) {
	round := func(step float64) bool {
		for scale := 1e-6; scale <= 1e9; scale *= 10 {
			for _, m := range chartNiceSteps {
				if d := step / (m * scale); d > 0.999999 && d < 1.000001 {
					return true
				}
			}
		}
		return false
	}
	for _, top := range []float64{0.07, 0.3, 1.1, 7.5, 9.99, 13.2, 99.5, 165, 1204.5, 22.5, 48290, 1e6 + 3} {
		c := ChartOptions{Type: ChartArea, Labels: []string{"a", "b"}, Series: []ChartSeries{{Key: "s", Values: []float64{0.5, top}}}}
		lo, hi := chartDomain(&c)
		ticks := chartTicks(&c, lo, hi)
		for i := 1; i < len(ticks); i++ {
			if step := ticks[i] - ticks[i-1]; !round(step) {
				t.Fatalf("top %g: step %g between %v is not round", top, step, ticks)
			}
		}
	}
}

// Min and Max keep their bounds and the four equal steps they had.
func TestChartTicksKeepExplicitBounds(t *testing.T) {
	low, high := 10., 30.
	c := ChartOptions{Type: ChartBar, Labels: []string{"a"}, Series: []ChartSeries{{Key: "s", Values: []float64{17}}}, Min: &low, Max: &high}
	lo, hi := chartDomain(&c)
	if got := chartTicks(&c, lo, hi); lo != 10 || hi != 30 || !slices.Equal(got, []float64{10, 15, 20, 25, 30}) {
		t.Fatalf("explicit bounds [%g, %g] ticks %v", lo, hi, got)
	}
}

// The axis draws a label for each tick, formatted by ValueFormat.
func TestChartAxisLabelsTheRoundTicks(t *testing.T) {
	g := &chartRecordingGPU{recordingGPU: recordingGPU{width: 400, height: 300, scale: 1, opacity: 1}}
	r, err := NewGPURenderer(uihost.Key{}, 400, 300, 1, NeutralLight(), g)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	c := ChartOptions{Type: ChartBar, Labels: []string{"Lead", "Proposal", "Won"}, Series: []ChartSeries{{Key: "value", Values: []float64{3, 7.5, 1.5}}}, HideLegend: true,
		ValueFormat: func(v float64) string { return "$" + strconv.FormatFloat(v, 'f', 2, 64) }}
	ui := NewUI()
	if err := ui.Add(&Widget{ID: "chart", Kind: ChartKind, Bounds: Rect{0, 0, 400, 300}, Chart: &c}); err != nil {
		t.Fatal(err)
	}
	ui.Draw(r)
	for _, want := range []string{"$0.00", "$2.00", "$4.00", "$6.00", "$8.00"} {
		if !slices.Contains(g.labels, want) {
			t.Fatalf("axis label %q not drawn; drew %v", want, g.labels)
		}
	}
	for _, odd := range []string{"$1.88", "$5.63", "$3.75"} {
		if slices.Contains(g.labels, odd) {
			t.Fatalf("odd tick %q drawn: %v", odd, g.labels)
		}
	}
}
