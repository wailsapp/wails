package fluidui

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"slices"
	"testing"
)

// drawChartLabels draws a 400×300 chart of labels on a recording GPU and
// returns the texts it drew and the renderer, for chartXLabelStride.
func drawChartLabels(t *testing.T, kind ChartType, labels []string) ([]string, *Renderer, ChartOptions) {
	t.Helper()
	g := &chartRecordingGPU{recordingGPU: recordingGPU{width: 400, height: 300, scale: 1, opacity: 1}}
	r, err := NewGPURenderer(uihost.Key{}, 400, 300, 1, NeutralLight(), g)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	values := make([]float64, len(labels))
	for i := range values {
		values[i] = float64(10 + i*3)
	}
	c := ChartOptions{Type: kind, Labels: labels, Series: []ChartSeries{{Key: "s0", Label: "Revenue", Values: values}}, HideLegend: true}
	ui := NewUI()
	if err := ui.Add(&Widget{ID: "chart", Kind: ChartKind, Bounds: Rect{0, 0, 400, 300}, Chart: &c}); err != nil {
		t.Fatal(err)
	}
	ui.Draw(r)
	return g.labels, r, c
}

// Every x-axis label is drawn when they all fit (six months in a
// 400px chart showed only Jul, Sep and Nov).
func TestChartDrawsEveryXLabelThatFits(t *testing.T) {
	months := []string{"Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	for _, kind := range []ChartType{ChartBar, ChartLine, ChartArea} {
		t.Run(string(kind), func(t *testing.T) {
			drawn, _, _ := drawChartLabels(t, kind, months)
			for _, month := range months {
				if !slices.Contains(drawn, month) {
					t.Fatalf("%s: x label %q not drawn; drew %v", kind, month, drawn)
				}
			}
		})
	}
}

// With more labels than fit, they thin out evenly, as few as needed, and
// the drawn ones never overlap.
func TestChartThinsXLabelsOnlyWhenTheyWouldOverlap(t *testing.T) {
	for _, name := range []string{"W%02d", "Week %02d"} {
		labels := make([]string, 24)
		for i := range labels {
			labels[i] = fmt.Sprintf(name, i+1)
		}
		for _, kind := range []ChartType{ChartBar, ChartLine} {
			t.Run(fmt.Sprintf("%s/%s", kind, name), func(t *testing.T) {
				drawn, r, c := drawChartLabels(t, kind, labels)
				plot := chartLayoutFor(Rect{0, 0, 400, 300}, &c).plot
				stride, box := r.chartXLabelStride(&c, plot)
				widest := 0.
				for _, label := range labels {
					w, _ := r.Measure(label, 11, 400)
					widest = max(widest, w)
				}
				if box < widest+chartLabelGap {
					t.Fatalf("labels %.1f apart overlap: widest is %.1f", box, widest)
				}
				if slot := box / float64(stride); stride > 1 && slot*float64(stride-1) >= widest+chartLabelGap {
					t.Fatalf("stride %d thins more than needed: %d would fit", stride, stride-1)
				}
				count := 0
				for i, label := range labels {
					shown := slices.Contains(drawn, label)
					if shown != (i%stride == 0) {
						t.Fatalf("label %d %q drawn=%v with stride %d", i, label, shown, stride)
					}
					if shown {
						count++
					}
				}
				if count < 2 || count == len(labels) {
					t.Fatalf("drew %d of 24 labels with stride %d", count, stride)
				}
			})
		}
	}
}

// The top tick's label sits below the title, not on it (a line
// chart's top tick label touched "Check-ins per week").
func TestChartTopTickLabelClearsTheTitle(t *testing.T) {
	for _, kind := range []ChartType{ChartLine, ChartBar, ChartArea} {
		c := ChartOptions{Type: kind, Title: "Check-ins per week", Labels: []string{"a", "b"}, Series: []ChartSeries{{Key: "s", Values: []float64{3, 4}}}}
		b := Rect{0, 0, 400, 300}
		plot := chartLayoutFor(b, &c).plot
		titleBottom := b.Y + 16 + 22
		labelTop := plot.Y - 9
		if labelTop < titleBottom+2 {
			t.Fatalf("%s: the top tick label starts at %.0f, inside the title ending at %.0f", kind, labelTop, titleBottom)
		}
		c.Title = ""
		if untitled := chartLayoutFor(b, &c).plot; untitled.Y != b.Y+16 {
			t.Fatalf("%s: an untitled chart's plot moved to %.0f", kind, untitled.Y)
		}
	}
}
