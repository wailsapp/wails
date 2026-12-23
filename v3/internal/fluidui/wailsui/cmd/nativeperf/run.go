package main

import (
	"log"
	"os"
	"runtime"
	"runtime/pprof"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func (p *nativeProbe) run() report {
	time.Sleep(750 * time.Millisecond)
	result := report{Version: 4, OS: runtime.GOOS, Arch: runtime.GOARCH, Width: 1100, Height: 760, Resizes: p.options.resizes, Scenario: "workspace", Demand: p.options.demand, Workloads: p.options.workloads}
	if p.options.gallery {
		result.Scenario = "gallery"
	}
	if p.options.externalDrag > 0 {
		result.Resizes = 0
		result.Phases = append(result.Phases, p.profiled("external_drag", true, func() []time.Duration {
			result.External = p.observeExternalResize()
			return nil
		}))
		return result
	}
	if p.options.dock {
		result.Resizes = 0
		var phases []phase
		p.profiled("dock", true, func() []time.Duration {
			phases = p.interactions.dockRun(&p.updates)
			return nil
		})
		result.Phases = phases
		return result
	}
	result.Phases = append(result.Phases, measure("idle", &p.updates, idleInterval))
	resized := p.profiled("resize", !p.options.idleProfile, p.resize)
	resized.noteDraws(p.resizeDraws, len(p.resizeDraws))
	result.Phases = append(result.Phases, resized)
	if p.options.allocs != "" {
		p.writeAllocations()
	}
	result.Phases = append(result.Phases, p.profiled("post_resize_idle", p.options.idleProfile, idleInterval))
	if p.options.demand {
		result.Phases = append(result.Phases, measure("posted_update", &p.updates, p.postedUpdates), measure("deadline", &p.updates, p.deadlines))
	}
	if p.options.workloads {
		result.Phases = append(result.Phases, p.interactions.run(&p.updates)...)
	}
	return result
}

func idleInterval() []time.Duration { time.Sleep(2 * time.Second); return nil }

func (p *nativeProbe) profiled(name string, enabled bool, action func() []time.Duration) phase {
	if enabled && p.options.runtimeTrace != "" {
		stop, err := startRuntimeTrace(p.options.runtimeTrace)
		if err != nil {
			log.Fatal(err)
		}
		defer func() {
			if err := stop(); err != nil {
				log.Fatal(err)
			}
		}()
	}

	if enabled && p.options.cpu != "" {
		file, err := os.Create(p.options.cpu)
		if err != nil {
			log.Fatal(err)
		}
		if err := pprof.StartCPUProfile(file); err != nil {
			log.Fatal(err)
		}
		defer func() {
			pprof.StopCPUProfile()
			if err := file.Close(); err != nil {
				log.Fatal(err)
			}
		}()
	}
	return measure(name, &p.updates, action)
}

func (p *nativeProbe) resize() []time.Duration {
	p.resizeDraws = nil
	var samples []time.Duration
	for i := range p.options.resizes {
		done := make(chan frameResult, 1)
		start := time.Now()
		application.InvokeSync(func() {
			width, height := 960+(i*17)%340, 640+(i*11)%220
			target, err := p.resizeTarget(width, height)
			if err != nil {
				log.Fatal(err)
			}
			p.pending = &resizeRequest{start: start, done: done, target: target}
			p.window.Native.SetSize(width, height)
			if os.Getenv("FLUIDUI_TRACE_PROBE") != "" {
				log.Printf("PROBE_RESIZE sample=%d requested=%dx%d %s", i, 960+(i*17)%340, 640+(i*11)%220, p.resizeState())
			}
		})
		select {
		case result := <-done:
			samples = append(samples, result.elapsed)
			p.resizeDraws = append(p.resizeDraws, result.draw)
		case <-time.After(3 * time.Second):
			log.Fatalf("native resize acknowledgement timed out: sample=%d requested=%dx%d %s", i, 960+(i*17)%340, 640+(i*11)%220, p.resizeTimeoutState())
		}
	}
	return samples
}

func (p *nativeProbe) postedUpdates() []time.Duration {
	var samples []time.Duration
	for range 20 {
		done := make(chan time.Duration, 1)
		start := time.Now()
		p.jobs <- func() { done <- time.Since(start) }
		p.view.Invalidate()
		select {
		case d := <-done:
			samples = append(samples, d)
		case <-time.After(time.Second):
			log.Fatal("posted UI update did not wake")
		}
	}
	return samples
}

func (p *nativeProbe) deadlines() []time.Duration {
	var samples []time.Duration
	for range 3 {
		done := make(chan time.Duration, 1)
		p.jobs <- func() {
			p.deadlineStarted = time.Now()
			p.deadline = p.deadlineStarted.Add(200 * time.Millisecond)
			p.deadlineDone = done
		}
		p.view.Invalidate()
		select {
		case d := <-done:
			if d < 200*time.Millisecond || d > time.Second {
				log.Fatalf("invalid application deadline %s", d)
			}
			samples = append(samples, d)
		case <-time.After(2 * time.Second):
			log.Fatal("application deadline did not wake")
		}
	}
	return samples
}

// Allocation profiles include startup and warmup. Collection happens outside
// measured phases so GC and file I/O do not inflate resize latency.
func (p *nativeProbe) writeAllocations() {
	runtime.GC()
	file, err := os.Create(p.options.allocs)
	if err != nil {
		log.Fatal(err)
	}
	if err := pprof.Lookup("allocs").WriteTo(file, 0); err != nil {
		_ = file.Close()
		log.Fatal(err)
	}
	if err := file.Close(); err != nil {
		log.Fatal(err)
	}
}
