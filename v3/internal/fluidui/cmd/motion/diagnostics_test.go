package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestMotionExerciseUsesRealUIState(t *testing.T) {
	d, err := gallery.NewMotionDemo(fluidui.NeutralDark())
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetShape("wails"); err != nil {
		t.Fatal(err)
	}
	e := newMotionExercise(1360, 880)
	for i := 0; i < exerciseFrames; i++ {
		if err := d.Layout(fluidui.Rect{W: float64(e.width), H: float64(e.height)}); err != nil {
			t.Fatal(err)
		}
		d.Advance(float64(i) / 60)
		if err := e.step(d); err != nil {
			t.Fatalf("update %d: %v", i+1, err)
		}
	}
	if len(e.completed) != 5 || d.Playing || d.Theme.Dark || d.Field.Shape != "wails" || d.Field.Count != 12000 {
		t.Fatalf("exercise state mismatch: completed=%v playing=%v dark=%v shape=%s count=%d", e.completed, d.Playing, d.Theme.Dark, d.Field.Shape, d.Field.Count)
	}
}

func TestDiagnosticsCountersSurviveRendererReplacementAndStayBounded(t *testing.T) {
	workload := motionWorkload{
		Shape: "wails", Particles: 16384, Trails: false, Grid: true,
		StartTime: 3, Playing: true, Dark: true,
		Width: 1360, Height: 880, Scale: 2, UpdateLimit: 1800,
	}
	d := newMotionDiagnostics("test driver", workload)
	d.SampleLimit = 3
	d.record(stage.FrameMetrics{Draw: 1, CPUSubmissionTime: time.Millisecond}, gpudraw.Stats{DrawCalls: 10, Primitives: 100, TextureUploads: 4, TextureUploadPixels: 400}, 1)
	d.record(stage.FrameMetrics{Draw: 2, CPUSubmissionTime: 3 * time.Millisecond}, gpudraw.Stats{DrawCalls: 12, Primitives: 120, TextureUploads: 4, TextureUploadPixels: 400}, 1)
	d.record(stage.FrameMetrics{Draw: 3, CPUSubmissionTime: 2 * time.Millisecond}, gpudraw.Stats{DrawCalls: 5, Primitives: 50, TextureUploads: 1, TextureUploadPixels: 100}, 2)
	d.record(stage.FrameMetrics{Draw: 4}, gpudraw.Stats{}, 2)
	if len(d.Frames) != 3 || d.OmittedFrames != 1 || d.Frames[1].DrawCalls != 2 || d.Frames[1].TextureUploads != 0 || d.Frames[2].DrawCalls != 5 {
		t.Fatalf("bad bounded counter samples: %+v", d)
	}
	path := filepath.Join(t.TempDir(), "metrics.json")
	if err := d.write(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var report motionDiagnostics
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	if report.P50MS != 2 || report.P95MS != 3 || report.MaxMS != 3 || report.TimingScope == "" {
		t.Fatalf("incorrect CPU timing report: %+v", report)
	}
	if report.Workload != workload {
		t.Fatalf("effective workload changed in diagnostics: got %+v, want %+v", report.Workload, workload)
	}
}

func TestMotionWorkloadPreservesStudyDefaults(t *testing.T) {
	for _, shape := range []string{"helix", "orbit", "wave", "wails"} {
		t.Run(shape, func(t *testing.T) {
			demo, err := gallery.NewMotionDemo(fluidui.NeutralDark())
			if err != nil {
				t.Fatal(err)
			}
			if err := configureMotionWorkload(demo, shape, 0, true); err != nil {
				t.Fatal(err)
			}
			want := 1800
			if shape == "wails" {
				want = 12000
			}
			if demo.Field.Shape != shape || demo.Field.Count != want || !demo.Field.Trails || !demo.Field.Grid {
				t.Fatalf("default workload changed: %+v", demo.Field)
			}
		})
	}
}

func TestMotionWorkloadValidatesRendererLimits(t *testing.T) {
	for _, tc := range []struct {
		shape     string
		particles int
		valid     bool
	}{
		{"helix", -1, false}, {"helix", 63, false}, {"helix", 64, true}, {"helix", 4096, true}, {"helix", 4097, false},
		{"orbit", 4097, false}, {"wave", 4097, false},
		{"wails", 63, false}, {"wails", 64, true}, {"wails", 16384, true}, {"wails", 16385, false},
		{"unknown", 0, false},
	} {
		demo, err := gallery.NewMotionDemo(fluidui.NeutralDark())
		if err != nil {
			t.Fatal(err)
		}
		err = configureMotionWorkload(demo, tc.shape, tc.particles, false)
		if (err == nil) != tc.valid {
			t.Fatalf("shape=%q particles=%d: got %v, valid=%v", tc.shape, tc.particles, err, tc.valid)
		}
		if tc.valid && (demo.Field.Count != tc.particles || demo.Field.Trails) {
			t.Fatalf("explicit workload was changed: %+v", demo.Field)
		}
	}
}

func TestCaptureRequiresBoundedGPUReadback(t *testing.T) {
	for _, c := range []struct {
		frames, update, width, height int
	}{
		{0, 1, 1360, 880}, {601, 1, 1360, 880},
		{2, 3, 1360, 880}, {2, 1, 1361, 880}, {2, 1, 1360, 881},
	} {
		if err := validateCapture(c.frames, c.update, c.width, c.height); err == nil {
			t.Fatalf("unsafe capture configuration accepted: %+v", c)
		}
	}
	if err := validateCapture(120, 15, 1360, 880); err != nil {
		t.Fatal(err)
	}
}
