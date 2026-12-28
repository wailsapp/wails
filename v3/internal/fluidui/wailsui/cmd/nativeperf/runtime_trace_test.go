//go:build linux

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime/trace"
	"testing"
)

func TestRuntimeTraceMeasurementProducesClockAnchors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "measurement.trace")
	stop, err := startRuntimeTrace(path)
	if err != nil {
		t.Fatal(err)
	}
	trace.Log(context.Background(), "fluidui.frame", `{"width":960,"height":640,"repainted":true,"draw_ns":10}`)
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil || !bytes.HasPrefix(raw, []byte("go 1.")) {
		t.Fatalf("runtime trace unreadable: %v", err)
	}
	raw, err = os.ReadFile(path + ".clock.json")
	if err != nil {
		t.Fatal(err)
	}
	var clock struct {
		Clock   string               `json:"clock"`
		Anchors []runtimeClockAnchor `json:"anchors"`
	}
	if err = json.Unmarshal(raw, &clock); err != nil {
		t.Fatal(err)
	}
	if clock.Clock != "CLOCK_MONOTONIC" || len(clock.Anchors) != 2 {
		t.Fatalf("clock anchors: %+v", clock)
	}
	before, after := clock.Anchors[0], clock.Anchors[1]
	if before.ID != "start" || after.ID != "end" || before.BeforeNS <= 0 || before.AfterNS < before.BeforeNS || after.BeforeNS < before.AfterNS || after.AfterNS < after.BeforeNS {
		t.Fatalf("invalid monotonic anchor bounds: %+v", clock.Anchors)
	}
	if trace.IsEnabled() {
		t.Fatal("measurement trace remained enabled")
	}
}

func TestRuntimeTraceStartFailurePreservesExistingTrace(t *testing.T) {
	var existing bytes.Buffer
	if err := trace.Start(&existing); err != nil {
		t.Fatal(err)
	}
	defer trace.Stop()
	if _, err := startRuntimeTrace(filepath.Join(t.TempDir(), "second.trace")); err == nil {
		t.Fatal("accepted concurrent runtime trace")
	}
	if !trace.IsEnabled() {
		t.Fatal("failed measurement stopped another trace")
	}
}
