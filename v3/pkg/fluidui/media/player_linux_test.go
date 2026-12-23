//go:build linux

package media

import (
	"bytes"
	"os"
	"testing"
	"time"
)

func TestGStreamerPlayback(t *testing.T) {
	source := os.Getenv("FLUIDUI_VIDEO_SOURCE")
	if source == "" {
		t.Skip("set FLUIDUI_VIDEO_SOURCE to a local video fixture")
	}
	player, err := Open(source)
	if err != nil {
		t.Fatal(err)
	}
	defer player.Close()
	if err := player.SetMuted(true); err != nil {
		t.Fatal(err)
	}
	frame := waitVideoFrame(t, player)
	if frame.Pixels.Rect.Dx() != 320 || frame.Pixels.Rect.Dy() != 180 {
		t.Fatal(frame.Pixels.Rect)
	}
	first := bytes.Clone(frame.Pixels.Pix)
	if err := player.Play(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for player.State().Position < 200*time.Millisecond && time.Now().Before(deadline) {
		player.Frame()
		time.Sleep(10 * time.Millisecond)
	}
	if player.State().Position < 200*time.Millisecond {
		t.Fatal("playback clock did not advance")
	}
	if err := player.Pause(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(30 * time.Millisecond)
	player.Frame()
	paused := player.State()
	time.Sleep(80 * time.Millisecond)
	if player.State().Position-paused.Position > 20*time.Millisecond {
		t.Fatal("pause did not hold time")
	}
	if err := player.Seek(time.Second); err != nil {
		t.Fatal(err)
	}
	sought := waitVideoFrame(t, player)
	if bytes.Equal(first, sought.Pixels.Pix) {
		t.Fatal("seek retained the first picture")
	}
	if err := player.SetVolume(.25); err != nil {
		t.Fatal(err)
	}
	if s := player.State(); s.Volume != .25 || !s.Muted {
		t.Fatal(s)
	}
	if err := player.Play(); err != nil {
		t.Fatal(err)
	}
	deadline = time.Now().Add(4 * time.Second)
	for player.State().Status != Ended && time.Now().Before(deadline) {
		player.Frame()
		time.Sleep(10 * time.Millisecond)
	}
	if player.State().Status != Ended {
		t.Fatal("did not reach end", player.State())
	}
	if err := player.Play(); err != nil {
		t.Fatal(err)
	}
	waitVideoFrame(t, player)
	if err := player.Close(); err != nil {
		t.Fatal(err)
	}
	if err := player.Play(); err != ErrClosed {
		t.Fatal("closed player accepted play", err)
	}
}
func waitVideoFrame(t *testing.T, p Player) Frame {
	t.Helper()
	end := time.Now().Add(5 * time.Second)
	for time.Now().Before(end) {
		f, fresh, err := p.Frame()
		if err != nil {
			t.Fatal(err)
		}
		if fresh {
			return f
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("timed out waiting for decoded frame", p.State())
	return Frame{}
}

func TestGStreamerSourceReplacementAndFailure(t *testing.T) {
	source := os.Getenv("FLUIDUI_VIDEO_SOURCE")
	if source == "" {
		t.Skip("set FLUIDUI_VIDEO_SOURCE to a local video fixture")
	}
	p, err := Open(source)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	first := waitVideoFrame(t, p)
	if err := p.Load(source); err != nil {
		t.Fatal(err)
	}
	next := waitVideoFrame(t, p)
	if next.Sequence <= first.Sequence {
		t.Fatal("source replacement reused a sequence")
	}
	bad := t.TempDir() + "/invalid.mp4"
	if err := os.WriteFile(bad, []byte("this is not video"), 0600); err != nil {
		t.Fatal(err)
	}
	err = p.Load(bad)
	deadline := time.Now().Add(5 * time.Second)
	for err == nil && time.Now().Before(deadline) {
		_, _, err = p.Frame()
		time.Sleep(10 * time.Millisecond)
	}
	if err == nil || p.State().Status != Failed {
		t.Fatalf("invalid source did not fail: %v %+v", err, p.State())
	}
	if err := p.Load(source); err != nil {
		t.Fatal(err)
	}
	waitVideoFrame(t, p)
	if p.State().Err != nil {
		t.Fatal("valid replacement did not recover")
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestGStreamerPlaybackRate(t *testing.T) {
	source := os.Getenv("FLUIDUI_VIDEO_SOURCE")
	if source == "" {
		t.Skip("set FLUIDUI_VIDEO_SOURCE")
	}
	player, err := Open(source)
	if err != nil {
		t.Fatal(err)
	}
	defer player.Close()
	player.SetMuted(true)
	waitVideoFrame(t, player)
	rate := player.(RateController)
	for _, invalid := range []float64{0, -1, 5} {
		if err := rate.SetPlaybackRate(invalid); err == nil {
			t.Fatal("invalid rate accepted", invalid)
		}
	}
	if err := rate.SetPlaybackRate(2); err != nil {
		t.Fatal(err)
	}
	waitVideoFrame(t, player)
	if player.State().Status != Paused || rate.PlaybackRate() != 2 {
		t.Fatal("rate change lost pause state")
	}
	if err := player.Play(); err != nil {
		t.Fatal(err)
	}
	waitVideoFrame(t, player)
	start := player.State().Position
	time.Sleep(240 * time.Millisecond)
	player.Frame()
	delta := player.State().Position - start
	if delta < 350*time.Millisecond || delta > 750*time.Millisecond {
		t.Fatal("2x rate not reflected by clock", delta)
	}
	if err := player.Pause(); err != nil {
		t.Fatal(err)
	}
	if err := player.Seek(time.Second); err != nil {
		t.Fatal(err)
	}
	waitVideoFrame(t, player)
	if rate.PlaybackRate() != 2 {
		t.Fatal("seek lost playback rate")
	}
}
