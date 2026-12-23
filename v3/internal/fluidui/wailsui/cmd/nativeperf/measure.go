package main

import (
	"math"
	"runtime"
	"slices"
	"sync/atomic"
	"time"
)

type phase struct {
	Name                                        string `json:"name"`
	Samples                                     int    `json:"samples"`
	WallMS, CPUMS, AllocMB, P50MS, P95MS, MaxMS float64
	MeanMS                                      float64
	Dropped                                     int
	DrawP50MS, DrawP95MS, DrawMaxMS             float64
	Repaints                                    int
	Updates                                     uint64 `json:"updates"`
}
type report struct {
	Version                int
	OS, Arch               string
	Width, Height, Resizes int
	Scenario               string
	Demand, Workloads      bool
	Phases                 []phase
	External               *externalResizeReport `json:",omitempty"`
}
type resizeGeometry struct {
	nativeWidth, nativeHeight   int
	contentWidth, contentHeight int
}

type resizeRequest struct {
	target         resizeGeometry
	start          time.Time
	done           chan frameResult
	width, height  int
	layoutReceived bool
}

func measure(name string, updates *atomic.Uint64, run func() []time.Duration) phase {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start, cpu, count := time.Now(), processCPU(), updates.Load()
	samples := run()
	wall := time.Since(start)
	used := processCPU() - cpu
	runtime.ReadMemStats(&after)
	slices.Sort(samples)
	p := phase{Name: name, Samples: len(samples), WallMS: float64(wall) / 1e6, CPUMS: float64(used) / 1e6, AllocMB: float64(after.TotalAlloc-before.TotalAlloc) / (1024 * 1024), Updates: updates.Load() - count}
	if len(samples) > 0 {
		p.P50MS = float64(samples[len(samples)/2]) / 1e6
		p.P95MS = float64(samples[min(len(samples)-1, len(samples)*95/100)]) / 1e6
		p.MaxMS = float64(samples[len(samples)-1]) / 1e6
		var total time.Duration
		for _, sample := range samples {
			total += sample
			if float64(sample) > 1.5*float64(samples[len(samples)/2]) {
				p.Dropped += int(math.Round(float64(sample)/float64(samples[len(samples)/2]))) - 1
			}
		}
		p.MeanMS = float64(total) / float64(len(samples)) / 1e6
	}
	return p
}

func (p *phase) noteDraws(draws []time.Duration, repaints int) {
	p.Repaints = repaints
	if len(draws) == 0 {
		return
	}
	slices.Sort(draws)
	p.DrawP50MS = float64(draws[len(draws)/2]) / 1e6
	p.DrawP95MS = float64(draws[min(len(draws)-1, len(draws)*95/100)]) / 1e6
	p.DrawMaxMS = float64(draws[len(draws)-1]) / 1e6
}
