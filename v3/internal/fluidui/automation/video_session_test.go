package automation

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func stagedVideo(t *testing.T, fps, capacity int) (*Session, *videoJob) {
	t.Helper()
	s, _ := testSession(t)
	start := time.Unix(1000, 0)
	v := &videoJob{fps: fps, started: start, until: start.Add(time.Second),
		path: filepath.Join(s.directory, "timing.avi"), frames: make(chan videoFrame, capacity), done: make(chan struct{})}
	s.video, s.lastVideo = v, v
	return s, v
}

func videoPixels(c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 32, 24))
	draw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
	return img
}

func videoResult(t *testing.T, s *Session, v *videoJob) map[string]any {
	t.Helper()
	// Staged jobs do not start their worker until all packets are queued. This
	// deterministically exercises a full channel without relying on CPU speed.
	s.encodeVideo(v)
	if v.result.err != nil {
		t.Fatal(v.result.err)
	}
	return v.result.reply.Data.(map[string]any)
}

func TestVideoCadenceUsesStartDeadline(t *testing.T) {
	for _, fps := range []int{10, 30} {
		s, v := stagedVideo(t, fps, 2)
		pixels := videoPixels(color.RGBA{R: 255, A: 255})
		s.Capture(pixels, v.started.Add(2*time.Millisecond))
		deadline := (time.Second + time.Duration(fps) - 1) / time.Duration(fps)
		if s.NeedsFrame(v.started.Add(deadline - 1)) {
			t.Fatalf("%d fps captured before anchored deadline", fps)
		}
		if !s.NeedsFrame(v.started.Add(deadline)) {
			t.Fatalf("%d fps drifted after late initial draw", fps)
		}
		s.finishVideoAt(v.started.Add(deadline))
		videoResult(t, s, v)
	}
}

func TestVideoFillsMissedSlotsAndDuration(t *testing.T) {
	s, v := stagedVideo(t, 10, 3)
	s.Capture(videoPixels(color.RGBA{R: 255, A: 255}), v.started.Add(210*time.Millisecond))
	s.Capture(videoPixels(color.RGBA{B: 255, A: 255}), v.started.Add(510*time.Millisecond))
	if s.NeedsFrame(v.until.Add(5 * time.Second)) {
		t.Fatal("automatic stop still requested a frame")
	}
	meta := videoResult(t, s, v)
	if meta["frames"] != 10 || meta["captured_frames"] != 2 || meta["dropped_frames"] != 8 || meta["repeated_frames"] != 8 || meta["duration_seconds"] != float64(1) {
		t.Fatalf("incorrect duration/gap accounting: %v", meta)
	}
	assertVideoColors(t, v.path, []int{0, 0, 0, 0, 0, 2, 2, 2, 2, 2})
}

func TestVideoQueueDropsKeepElapsedDuration(t *testing.T) {
	s, v := stagedVideo(t, 10, 2)
	pixels := videoPixels(color.RGBA{R: 255, A: 255})
	for i := range 4 {
		s.Capture(pixels, v.started.Add(time.Duration(i)*100*time.Millisecond))
	}
	if len(v.frames) != 2 {
		t.Fatal("capture exceeded bounded frame queue")
	}
	s.finishVideoAt(v.started.Add(350 * time.Millisecond))
	meta := videoResult(t, s, v)
	if meta["frames"] != 4 || meta["captured_frames"] != 2 || meta["dropped_frames"] != 2 || meta["duration_seconds"] != .4 {
		t.Fatalf("queue drops accelerated playback: %v", meta)
	}
	assertVideoColors(t, v.path, []int{0, 0, 0, 0})
}

func TestVideoCannotStartUntilFinalized(t *testing.T) {
	s, v := stagedVideo(t, 10, 2)
	s.Capture(videoPixels(color.RGBA{R: 255, A: 255}), v.started)
	s.finishVideoAt(v.started.Add(time.Millisecond))
	if _, err := s.startVideo(nil); err == nil {
		t.Fatal("started concurrent encoder while previous video was finalizing")
	}
	videoResult(t, s, v)
	if _, err := s.startVideo(nil); err != nil {
		t.Fatalf("finalized video prevented a new recording: %v", err)
	}
}

func TestVideoPreservesFileCreationError(t *testing.T) {
	s, v := stagedVideo(t, 10, 2)
	if err := os.WriteFile(v.path, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	s.Capture(videoPixels(color.RGBA{R: 255, A: 255}), v.started)
	s.finishVideoAt(v.started.Add(time.Millisecond))
	s.encodeVideo(v)
	if !errors.Is(v.result.err, os.ErrExist) {
		t.Fatalf("original file creation error lost: %v", v.result.err)
	}
	data, err := os.ReadFile(v.path)
	if err != nil || string(data) != "existing" {
		t.Fatal("failed recording changed existing path")
	}
}

func TestVideoCaptureFailureDiscardsPartialArtifact(t *testing.T) {
	s, v := stagedVideo(t, 10, 2)
	s.Capture(videoPixels(color.RGBA{R: 255, A: 255}), v.started)
	want := errors.New("capture exceeds pixel limit")
	s.failVideo(want)
	s.encodeVideo(v)
	if !errors.Is(v.result.err, want) || v.result.reply.Resource != nil {
		t.Fatalf("failed capture became a resource: %+v", v.result)
	}
	if _, err := os.Stat(v.path); !os.IsNotExist(err) {
		t.Fatalf("failed capture left partial video: %v", err)
	}
}

func TestVideoStopWaitsOffUpdateGoroutine(t *testing.T) {
	s, v := stagedVideo(t, 10, 2)
	s.Capture(videoPixels(color.RGBA{R: 255, A: 255}), v.started)
	r := &request{ctx: context.Background(), result: make(chan response, 1)}
	s.stopVideo(r)
	select {
	case <-r.result:
		t.Fatal("stop returned before encoder finalized")
	default:
	}
	videoResult(t, s, v)
	awaitReply(t, r)
}

func assertVideoColors(t *testing.T, path string, channels []int) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if int(binary.LittleEndian.Uint32(data[48:])) != len(channels) {
		t.Fatal("AVI header frame count does not match elapsed duration")
	}
	offset := recordingHeaderSize
	for i, channel := range channels {
		size := int(binary.LittleEndian.Uint32(data[offset+4:]))
		frame, err := jpeg.Decode(bytes.NewReader(data[offset+8 : offset+8+size]))
		if err != nil {
			t.Fatalf("decode frame %d: %v", i, err)
		}
		r, g, b, _ := frame.At(16, 12).RGBA()
		colors := []uint32{r, g, b}
		if colors[channel] < 60000 || colors[(channel+1)%3] > 5000 || colors[(channel+2)%3] > 5000 {
			t.Fatalf("frame %d has wrong repeated content: %v", i, colors)
		}
		offset += 8 + size + size%2
	}
}
