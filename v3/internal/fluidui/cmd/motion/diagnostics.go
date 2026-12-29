package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
)

const diagnosticSampleLimit = 600

// motionWorkload records the effective startup settings, before scripted or
// interactive input can change the study, viewport or playback controls.
type motionWorkload struct {
	Shape       string  `json:"shape"`
	Particles   int     `json:"particles"`
	Trails      bool    `json:"trails"`
	Grid        bool    `json:"grid"`
	StartTime   float64 `json:"start_time_seconds"`
	Playing     bool    `json:"playing"`
	Dark        bool    `json:"dark"`
	Width       int     `json:"logical_width"`
	Height      int     `json:"logical_height"`
	Scale       float64 `json:"render_scale"`
	UpdateLimit int     `json:"update_limit"`
	Exercise    bool    `json:"exercise"`
}

type motionFrameSample struct {
	Draw                int     `json:"draw"`
	Update              int     `json:"update"`
	RendererGeneration  int     `json:"renderer_generation"`
	Repainted           bool    `json:"repainted"`
	CPUSubmissionMS     float64 `json:"cpu_submission_ms"`
	DrawCalls           uint64  `json:"backend_draw_submissions"`
	Primitives          uint64  `json:"backend_primitives"`
	TextureUploads      uint64  `json:"bitmap_and_glyph_texture_uploads"`
	TextureUploadPixels uint64  `json:"uploaded_bitmap_and_glyph_pixels"`
}

type motionDiagnostics struct {
	Device        gpudevice.Info      `json:"device"`
	Initialized   bool                `json:"initialized"`
	Readbacks     int                 `json:"readbacks"`
	Renderer      string              `json:"renderer"`
	DriverRequest string              `json:"driver_request"`
	TimingScope   string              `json:"timing_scope"`
	CounterScope  string              `json:"counter_scope"`
	Workload      motionWorkload      `json:"initial_workload"`
	SampleLimit   int                 `json:"sample_limit"`
	OmittedFrames int                 `json:"omitted_frames"`
	ElapsedMS     float64             `json:"elapsed_ms"`
	P50MS         float64             `json:"cpu_submission_p50_ms"`
	P95MS         float64             `json:"cpu_submission_p95_ms"`
	MaxMS         float64             `json:"cpu_submission_max_ms"`
	Exercise      []string            `json:"completed_exercise_steps,omitempty"`
	Frames        []motionFrameSample `json:"frames"`
	started       time.Time
	last          gpudraw.Stats
	generation    int
}

func newMotionDiagnostics(driver string, workload motionWorkload) *motionDiagnostics {
	return &motionDiagnostics{
		Renderer:      "GPU widget and particle pipeline",
		DriverRequest: driver,
		TimingScope:   "CPU command generation/submission only; excludes asynchronous GPU execution, swap, and input-to-display latency",
		CounterScope:  "Backend command submissions and known bitmap/glyph uploads; these are not GPU driver counters",
		Workload:      workload,
		SampleLimit:   diagnosticSampleLimit,
		started:       time.Now(),
	}
}

func (d *motionDiagnostics) record(frame stage.FrameMetrics, stats gpudraw.Stats, generation int) {
	if len(d.Frames) == d.SampleLimit {
		d.OmittedFrames++
		return
	}
	if d.generation != generation {
		d.last = gpudraw.Stats{}
		d.generation = generation
	}
	d.Frames = append(d.Frames, motionFrameSample{
		Draw: frame.Draw, Update: frame.Update, RendererGeneration: generation, Repainted: frame.Repainted,
		CPUSubmissionMS:     float64(frame.CPUSubmissionTime) / float64(time.Millisecond),
		DrawCalls:           stats.DrawCalls - d.last.DrawCalls,
		Primitives:          stats.Primitives - d.last.Primitives,
		TextureUploads:      stats.TextureUploads - d.last.TextureUploads,
		TextureUploadPixels: stats.TextureUploadPixels - d.last.TextureUploadPixels,
	})
	d.last = stats
}

func (d *motionDiagnostics) write(path string) error {
	d.ElapsedMS = float64(time.Since(d.started)) / float64(time.Millisecond)
	var durations []float64
	for _, frame := range d.Frames {
		durations = append(durations, frame.CPUSubmissionMS)
	}
	if len(durations) > 0 {
		slices.Sort(durations)
		d.P50MS = durations[int(math.Ceil(float64(len(durations))*.50))-1]
		d.P95MS = durations[int(math.Ceil(float64(len(durations))*.95))-1]
		d.MaxMS = durations[len(durations)-1]
	}
	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	if err := os.WriteFile(path, append(data, '\n'), 0644); err != nil {
		return fmt.Errorf("write GPU diagnostics: %w", err)
	}
	return nil
}
