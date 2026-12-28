// Command live measures matched FluidUI workloads on a verified hardware device.
// Run each mode in its own process so GPU/font caches start independently.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"slices"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	"github.com/wailsapp/wails/v3/internal/fluidui/bench/updates"
	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/demosurface"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

type benchmarkGame struct {
	*stage.Stage
	work                     *updates.Workload
	backend                  *gpudraw.Backend
	policy                   *gpudevice.Policy
	device                   gpudevice.Info
	warmup, frames, progress int
	pending                  bool
	baseline                 stage.RetainedStats
	updateTimes              []time.Duration
	deadline                 time.Time
}

func (g *benchmarkGame) Update() error {
	if !g.device.Verified {
		var err error
		g.device, err = g.policy.Verify()
		if err != nil {
			return err
		}
	}
	if time.Now().After(g.deadline) {
		return fmt.Errorf("live benchmark exceeded two minutes")
	}
	if g.progress == g.warmup+g.frames {
		return gpu.Termination
	}
	if !g.pending {
		start := time.Now()
		g.work.Step(g.progress, false)
		elapsed := time.Since(start)
		if g.progress >= g.warmup {
			g.updateTimes = append(g.updateTimes, elapsed)
		}
		g.pending = true
	}
	return g.Stage.Update()
}

func (g *benchmarkGame) observed(metrics stage.FrameMetrics) {
	if !g.pending || !metrics.Repainted {
		return
	}
	g.pending = false
	g.progress++
	if g.progress == g.warmup {
		g.baseline = g.RetainedStats()
		g.ResetFrameStats()
		g.backend.ResetStats()
	}
}

func run() error {
	mode := flag.String("mode", "imperative", "imperative or reactive")
	warmup := flag.Int("warmup", 60, "warmup repaint count, excluded from measurements")
	frames := flag.Int("frames", 180, "measured repaint count")
	verify := flag.Bool("verify", false, "compare retained frames with full redraws (adds readback; do not use for timing)")
	flag.Parse()
	if flag.NArg() != 0 || *frames < 1 || *frames > 10000 || *warmup < 1 || *warmup > 10000 {
		return fmt.Errorf("frames and warmup must be between 1 and 10000")
	}
	policy, err := gpudevice.Configure(false)
	if err != nil {
		return err
	}
	w, err := updates.New(*mode)
	if err != nil {
		return err
	}
	defer w.Close()
	surface := &demosurface.Surface{Theme: borealis.Dark(), Options: gpudraw.Options{FontData: assets.Manrope}}
	r, err := surface.Resize(updates.Width, updates.Height, 1)
	if err != nil {
		return err
	}
	r.Font = "Manrope"
	w.UI.MeasureWidget = r.MeasureWidget
	g := &benchmarkGame{
		Stage: &stage.Stage{UI: w.UI, Renderer: r, Width: updates.Width, Height: updates.Height, OnDemand: true, RenderScale: 1, VerifyPartial: *verify,
			GPUFrame: func() *gpu.Image { return surface.Backend.Image() }},
		work: w, backend: surface.Backend, policy: policy, warmup: *warmup, frames: *frames, deadline: time.Now().Add(2 * time.Minute),
	}
	defer g.Close()
	w.Invalidate = g.Invalidate
	g.FrameObserver = g.observed
	if err := w.Layout(); err != nil {
		return err
	}
	gpu.SetWindowSize(updates.Width, updates.Height)
	gpu.SetWindowTitle("FluidUI benchmark · " + *mode)
	gpu.SetRunnableOnUnfocused(true)
	gpu.SetVsyncEnabled(true)
	gpu.SetTPS(60)
	if err := gpu.RunGameWithOptions(g, &gpu.RunGameOptions{GraphicsLibrary: policy.GraphicsLibrary(), InitUnfocused: true}); err != nil {
		return err
	}
	if g.progress != *warmup+*frames || len(g.updateTimes) != *frames {
		return fmt.Errorf("benchmark stopped before all measured frames completed")
	}
	checksum, err := w.Checksum()
	if err != nil {
		return err
	}
	retained := g.RetainedStats()
	if retained.Differed != 0 {
		return fmt.Errorf("retained rendering differed from whole frames: %+v", retained)
	}
	if !g.device.Verified || surface.Backend.Stats().DrawCalls == 0 {
		return fmt.Errorf("no verified hardware drawing")
	}
	slices.Sort(g.updateTimes)
	return json.NewEncoder(os.Stdout).Encode(struct {
		Mode         string           `json:"mode"`
		GoVersion    string           `json:"go_version"`
		Device       gpudevice.Info   `json:"device"`
		Warmup       int              `json:"warmup_repaints"`
		Measured     int              `json:"measured_repaints"`
		Verification bool             `json:"verification_enabled"`
		Checksum     uint64           `json:"state_checksum"`
		UpdateP50    time.Duration    `json:"update_cpu_p50_ns"`
		UpdateP95    time.Duration    `json:"update_cpu_p95_ns"`
		Frames       stage.FrameStats `json:"frame_stats"`
		Submissions  gpudraw.Stats    `json:"backend_submissions"`
		Whole        int              `json:"retained_whole"`
		Partial      int              `json:"retained_partial"`
		Unchanged    int              `json:"retained_unchanged"`
		Verified     int              `json:"verified_repaints"`
	}{*mode, runtime.Version(), g.device, *warmup, *frames, *verify, checksum,
		g.updateTimes[len(g.updateTimes)/2], g.updateTimes[min(len(g.updateTimes)-1, len(g.updateTimes)*95/100)],
		g.FrameStats(), surface.Backend.Stats(), retained.Whole - g.baseline.Whole, retained.Partial - g.baseline.Partial,
		retained.Unchanged - g.baseline.Unchanged, retained.Verified - g.baseline.Verified})
}
