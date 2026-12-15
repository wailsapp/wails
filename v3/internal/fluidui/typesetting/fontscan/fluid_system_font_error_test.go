// Copyright 2026 The fluidui Authors
// SPDX-License-Identifier: Apache-2.0

package fontscan

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestFluidUISystemFontInitializationError(t *testing.T) {
	const child = "FLUIDUI_FONTSCAN_ERROR_CHILD"
	if os.Getenv(child) == "1" {
		fluidUICheckSystemFontInitializationError(t)
		return
	}
	if os.Getenv("FLUIDUI_SYSTEM_FONT_TESTS") != "1" {
		t.Skip("set FLUIDUI_SYSTEM_FONT_TESTS=1 to verify installed-font discovery failure")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestFluidUISystemFontInitializationError$", "-test.count=1", "-test.v")
	cmd.Env = append(os.Environ(), child+"=1")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("isolated system-font failure check: %v\n%s", err, output)
	} else {
		t.Logf("%s", output)
	}
}

type fluidUIFontScanCounter struct{ scans atomic.Int32 }

func (l *fluidUIFontScanCounter) Printf(format string, _ ...interface{}) {
	if format == "using system font dirs %q" {
		l.scans.Add(1)
	}
}

func fluidUICheckSystemFontInitializationError(t *testing.T) {
	t.Helper()
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, []byte("not a directory"), 0600); err != nil {
		t.Fatal(err)
	}
	badDirectory, goodDirectory := filepath.Join(blocker, "index"), t.TempDir()
	logger := new(fluidUIFontScanCounter)
	first := NewFontMap(logger).UseSystemFonts(badDirectory)
	if first == nil || !strings.Contains(first.Error(), "updating cache") || !strings.Contains(first.Error(), blocker) {
		t.Fatalf("expected blocked-cache-path discovery error, got %v", first)
	}
	for i := 0; i < 2; i++ {
		if err := fluidUICheckSystemFontFailureAPIs(logger, goodDirectory, first); err != nil {
			t.Fatal(err)
		}
	}
	results := make(chan error, 8)
	for i := 0; i < cap(results); i++ {
		go func() { results <- fluidUICheckSystemFontFailureAPIs(logger, goodDirectory, first) }()
	}
	for i := 0; i < cap(results); i++ {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(goodDirectory)
	if err != nil || len(entries) != 0 || logger.scans.Load() != 1 {
		t.Fatalf("failed initialization retried: entries=%d scans=%d err=%v", len(entries), logger.scans.Load(), err)
	}
}

func fluidUICheckSystemFontFailureAPIs(logger Logger, directory string, first error) error {
	fm := NewFontMap(logger)
	if err := fm.UseSystemFonts(directory); err != first {
		return fmt.Errorf("UseSystemFonts lost original discovery error: got %v, want %v", err, first)
	}
	if len(fm.database) != 0 {
		return fmt.Errorf("failed initialization populated a font map")
	}
	fonts, err := SystemFonts(logger, directory)
	if err != first || len(fonts) != 0 {
		return fmt.Errorf("SystemFonts lost original failure or returned fonts: count=%d err=%v", len(fonts), err)
	}
	return nil
}
