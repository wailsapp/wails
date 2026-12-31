package automation

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"time"
)

type asset struct {
	resource Resource
	path     string
}

func (s *Session) capturePNG(r *request, img *image.RGBA) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		r.complete(Reply{}, err)
		return
	}
	path := filepath.Join(s.directory, rand.Text()+".png")
	if err := os.WriteFile(path, buf.Bytes(), 0600); err != nil {
		r.complete(Reply{}, err)
		return
	}
	resource := s.addAsset(path, "image/png")
	r.complete(Reply{PNG: buf.Bytes(), Resource: &resource, Data: map[string]any{"path": path, "width": img.Bounds().Dx(), "height": img.Bounds().Dy()}}, nil)
}

func (s *Session) addAsset(path, mime string) Resource {
	r := Resource{URI: "fluidui://captures/" + filepath.Base(path), Name: filepath.Base(path), MIMEType: mime}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.assets[r.URI] = asset{r, path}
	s.assetOrder = append(s.assetOrder, r.URI)
	if len(s.assetOrder) > 8 {
		old := s.assetOrder[0]
		s.assetOrder = s.assetOrder[1:]
		os.Remove(s.assets[old].path)
		delete(s.assets, old)
	}
	return r
}

// ReadResource returns only completed captures made by this session. It never
// resolves a client URI as a filesystem path. The most recent eight are retained.
func (s *Session) ReadResource(ctx context.Context, uri string) (Resource, error) {
	if err := ctx.Err(); err != nil {
		return Resource{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.assets[uri]
	if !ok {
		return Resource{}, fmt.Errorf("capture not found")
	}
	data, err := os.ReadFile(a.path)
	r := a.resource
	r.Data = data
	return r, err
}

type videoJob struct {
	fps            int
	started, until time.Time
	nextSlot       int // UI goroutine only
	frameCount     int // published by closing frames
	captureError   error
	path           string
	frames         chan videoFrame
	done           chan struct{}
	result         response // published by closing done
}

type videoFrame struct {
	pixels *image.RGBA
	slot   int
}

// slot anchors cadence to the recording start, so a late draw never shifts all
// subsequent deadlines. Integer arithmetic also handles rates such as 30 fps.
func (v *videoJob) slot(now time.Time) int {
	return int(max(0, now.Sub(v.started)) * time.Duration(v.fps) / time.Second)
}

func (s *Session) startVideo(raw json.RawMessage) (Reply, error) {
	var args struct {
		FPS        int `json:"fps"`
		MaxSeconds int `json:"max_seconds"`
	}
	if err := decode(raw, &args); err != nil {
		return Reply{}, err
	}
	if s.video != nil {
		return Reply{}, fmt.Errorf("a video is already recording")
	}
	if s.lastVideo != nil {
		select {
		case <-s.lastVideo.done:
		default:
			return Reply{}, fmt.Errorf("the previous video is still finalising")
		}
	}
	if args.FPS == 0 {
		args.FPS = 10
	}
	if args.MaxSeconds == 0 {
		args.MaxSeconds = 10
	}
	if args.FPS < 1 || args.FPS > 30 || args.MaxSeconds < 1 || args.MaxSeconds > 60 {
		return Reply{}, fmt.Errorf("fps must be 1–30 and max_seconds 1–60")
	}
	now := time.Now()
	v := &videoJob{fps: args.FPS, started: now, until: now.Add(time.Duration(args.MaxSeconds) * time.Second), path: filepath.Join(s.directory, rand.Text()+".avi"), frames: make(chan videoFrame, 2), done: make(chan struct{})}
	s.video = v
	s.lastVideo = v
	s.workers.Add(1)
	go func() { defer s.workers.Done(); s.encodeVideo(v) }()
	return Reply{Data: map[string]any{"recording": true, "fps": v.fps, "max_seconds": args.MaxSeconds}}, nil
}

func (s *Session) encodeVideo(v *videoJob) {
	defer close(v.done)
	var recorder *Recording
	var width, height int
	captured := 0
	var err error
	for frame := range v.frames {
		if err != nil {
			continue
		}
		if recorder == nil {
			width, height = frame.pixels.Bounds().Dx(), frame.pixels.Bounds().Dy()
			recorder, err = NewRecording(v.path, width, height, v.fps)
		}
		if err == nil {
			err = encodeVideoFrame(recorder, frame, width, height)
			captured++
		}
	}
	if err == nil {
		err = v.captureError
	}
	if recorder == nil {
		if err == nil {
			err = fmt.Errorf("no video frames captured")
		}
		v.result.err = err
		return
	}
	if err == nil {
		err = repeatVideoThrough(recorder, v.frameCount)
	}
	if closeErr := recorder.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(v.path)
		v.result.err = err
		return
	}
	resource := s.addAsset(v.path, "video/x-msvideo")
	frames := recorder.Frames()
	v.result.reply = Reply{Resource: &resource, Data: map[string]any{"path": v.path, "frames": frames, "fps": v.fps,
		"captured_frames": captured, "dropped_frames": frames - captured, "repeated_frames": frames - captured,
		"duration_seconds": float64(frames) / float64(v.fps), "mime_type": resource.MIMEType}}
}

func encodeVideoFrame(recorder *Recording, frame videoFrame, width, height int) error {
	// If the first draw arrived late, use its pixels for the missing prefix.
	// After that, missing slots hold the preceding frame until fresh pixels arrive.
	if recorder.Frames() == 0 {
		if err := recorder.WriteFrame(normalizeVideoFrame(frame.pixels, width, height)); err != nil {
			return err
		}
		return repeatVideoThrough(recorder, frame.slot+1)
	}
	if err := repeatVideoThrough(recorder, frame.slot); err != nil {
		return err
	}
	return recorder.WriteFrame(normalizeVideoFrame(frame.pixels, width, height))
}

func repeatVideoThrough(recorder *Recording, frames int) error {
	for recorder.Frames() < frames {
		if err := recorder.repeatFrame(); err != nil {
			return err
		}
	}
	return nil
}

func (s *Session) finishVideo() {
	s.finishVideoAt(time.Now())
}

func (s *Session) finishVideoAt(now time.Time) {
	if s.video == nil {
		return
	}
	v := s.video
	if now.After(v.until) {
		now = v.until
	}
	elapsed := max(0, now.Sub(v.started))
	v.frameCount = max(v.nextSlot, int((elapsed*time.Duration(v.fps)+time.Second-1)/time.Second))
	close(v.frames)
	s.video = nil
}

func (s *Session) failVideo(err error) {
	if s.video == nil {
		return
	}
	s.video.captureError = err
	s.finishVideo()
}

func (s *Session) stopVideo(r *request) {
	if s.lastVideo == nil {
		r.complete(Reply{}, fmt.Errorf("no recording has been started"))
		return
	}
	s.finishVideo()
	v := s.lastVideo
	s.workers.Add(1)
	go func() {
		defer s.workers.Done()
		select {
		case <-v.done:
			r.complete(v.result.reply, v.result.err)
		case <-r.ctx.Done():
			r.complete(Reply{}, r.ctx.Err())
		}
	}()
}
