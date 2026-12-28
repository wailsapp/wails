package main

import (
	"log"
	"os"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Wall-clock timestamps align the application callbacks with the independent
// native protocol trace. Draw durations remain Go's monotonic measurements.
type externalResizeEvent struct {
	Kind          string `json:"kind"`
	AtNS          int64  `json:"at_ns"`
	Width, Height int
	Repainted     bool
	DrawNS        int64
}
type externalResizeReport struct {
	StartNS, EndNS int64
	Events         []externalResizeEvent
}

func (p *nativeProbe) observeExternalResize() *externalResizeReport {
	var result *externalResizeReport
	var readyErr error
	application.InvokeSync(func() {
		result = &externalResizeReport{StartNS: time.Now().UnixNano()}
		p.external = result
		readyErr = writeExternalResizeReady(os.Stdout, os.Getpid(), os.Getenv("FLUIDUI_PERF_RUN_NONCE"), result.StartNS)
	})
	if readyErr != nil {
		log.Fatalf("write external observation readiness: %v", readyErr)
	}
	time.Sleep(p.options.externalDrag)
	application.InvokeSync(func() {
		result.EndNS = time.Now().UnixNano()
		p.external = nil
	})
	return result
}
