// Command nativeperf measures the same retained workspace through real OS windows.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

type probeOptions struct {
	output, cpu, allocs, runtimeTrace       string
	idleProfile, demand, workloads, gallery bool
	resizes, dockGroups                     int
	dock                                    bool
	externalDrag                            time.Duration
}

func main() {
	var options probeOptions
	flag.StringVar(&options.output, "output", "", "write JSON results")
	flag.StringVar(&options.cpu, "cpu", "", "write CPU profile for resizing")
	flag.StringVar(&options.runtimeTrace, "runtime-trace", os.Getenv("FLUIDUI_RUNTIME_TRACE"), "write bounded measurement runtime trace and CLOCK_MONOTONIC anchors (Linux)")
	flag.StringVar(&options.allocs, "allocs", "", "write cumulative allocation profile immediately after resizing")
	flag.BoolVar(&options.idleProfile, "profile-idle", false, "profile post-resize idle instead of resizing")
	flag.BoolVar(&options.demand, "demand", false, "declare the instrumentation Update callback has no application timer")
	flag.BoolVar(&options.workloads, "workloads", false, "measure acknowledged scroll, editing, docking and interrupted morph frames")
	flag.BoolVar(&options.dock, "dock", false, "measure pointer-driven panel drags, float moves and zoom, with one sample a frame")
	flag.IntVar(&options.dockGroups, "dock-groups", 0, "extra tab groups for the -dock layout")
	flag.BoolVar(&options.gallery, "gallery", false, "measure the full gallery instead of the workspace")
	flag.IntVar(&options.resizes, "resizes", 120, "number of acknowledged native window resizes")
	flag.DurationVar(&options.externalDrag, "external-drag", 0, "observe externally driven resizing for this duration (1s..1m)")
	flag.Parse()
	if options.externalDrag != 0 && (options.externalDrag < time.Second || options.externalDrag > time.Minute) {
		log.Fatal("external-drag must be zero or in 1s..1m")
	}
	if options.externalDrag == 0 && (options.resizes < 1 || options.resizes > 1000) {
		log.Fatal("resizes must be in 1..1000")
	}
	p := &nativeProbe{options: options, ready: make(chan struct{}), jobs: make(chan func(), 1)}
	app := application.New(application.Options{Name: "FluidUI native workload", Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true}})
	var err error
	p.window, err = window.NewWindow(app, window.WindowOptions{Window: application.WebviewWindowOptions{Title: "FluidUI native workload", Width: 1100, Height: 760}, NewView: p.newView, OnError: func(err error) { log.Fatal(err) }})
	if err != nil {
		log.Fatal(err)
	}
	p.nativeSize = p.window.Native.Size
	go func() {
		<-p.ready
		result := p.run()
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			log.Fatal(err)
		}
		if options.output != "" {
			if err := os.WriteFile(options.output, append(data, '\n'), 0600); err != nil {
				log.Fatal(err)
			}
		}
		fmt.Printf("NATIVEPERF %s\n", data)
		app.Quit()
	}()
	go func() { time.Sleep(2 * time.Minute); log.Fatal("native workload timed out") }()
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
