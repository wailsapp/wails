package main

import (
	"context"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestVideoOptions(t *testing.T) {
	for _, options := range []options{{}, {source: "fixture.mp4", frames: -1}} {
		if err := run(options); err == nil {
			t.Fatal("invalid options accepted")
		}
	}
}

// Native services and a real graphics context are required. The same executable
// used interactively exercises the AVPlayer, then captures its actual GPU frame.
func TestLiveVideoPlayback(t *testing.T) {
	binary, source := os.Getenv("FLUIDUI_VIDEO_LIVE"), os.Getenv("FLUIDUI_VIDEO_SOURCE")
	if binary == "" || source == "" {
		t.Skip("set FLUIDUI_VIDEO_LIVE and FLUIDUI_VIDEO_SOURCE for native video checks")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, binary, "--source", source, "--mute", "--exercise")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("native playback: %v\n%s", err, output)
	}
	if !strings.Contains(string(output), "verified native playback") {
		t.Fatalf("native playback did not finish: %s", output)
	}
	t.Log(strings.TrimSpace(string(output)))
	path := filepath.Join(t.TempDir(), "video.png")
	command = exec.CommandContext(ctx, binary, "--source", source, "--mute", "--scale", "2", "--output", path)
	output, err = command.CombinedOutput()
	if err != nil {
		t.Fatalf("GPU capture: %v\n%s", err, output)
	}
	if !strings.Contains(string(output), "decoded ") {
		t.Fatal("capture did not observe a decoded frame")
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	pixels, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	if pixels.Bounds().Dx() != 2080 || pixels.Bounds().Dy() != 1440 {
		t.Fatalf("unexpected native capture size: %v", pixels.Bounds())
	}
}
