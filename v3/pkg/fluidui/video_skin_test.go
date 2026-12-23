package fluidui

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui/media"
)

type skinPlayer struct {
	testVideoPlayer
	rate                 float64
	seeks, plays, pauses int
}

func (p *skinPlayer) PlaybackRate() float64              { return p.rate }
func (p *skinPlayer) SetPlaybackRate(rate float64) error { p.rate = rate; return nil }
func (p *skinPlayer) Seek(d time.Duration) error         { p.seeks++; return p.testVideoPlayer.Seek(d) }
func (p *skinPlayer) Play() error                        { p.plays++; return p.testVideoPlayer.Play() }
func (p *skinPlayer) Pause() error                       { p.pauses++; return p.testVideoPlayer.Pause() }
func floatingFixture(t *testing.T) (*Video, *skinPlayer, *UI) {
	t.Helper()
	p := &skinPlayer{testVideoPlayer: testVideoPlayer{state: media.State{Status: media.Paused, Duration: 2 * time.Minute, Volume: .5}}, rate: 1}
	v, err := NewVideo(p, VideoOptions{Skin: VideoSkinFloating, Title: "Test video", Controls: VideoDefaultControls, TextTracks: []VideoTextTrack{{Label: "English", Cues: []media.Cue{{Start: time.Second, End: 3 * time.Second, Text: "Hello"}}}}, Chapters: []media.Cue{{Start: 0, End: time.Minute, Text: "Opening"}, {Start: time.Minute, End: 2 * time.Minute, Text: "Next"}}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { v.Close() })
	u := NewUI()
	if err := v.Mount(u, &Widget{ID: "movie", Flex: &FlexStyle{Grow: 1}}); err != nil {
		t.Fatal(err)
	}
	if err := u.Layout(Rect{W: 1040, H: 600}); err != nil {
		t.Fatal(err)
	}
	v.Update()
	return v, p, u
}
func TestVideoFloatingLayoutAndAccessibility(t *testing.T) {
	v, _, u := floatingFixture(t)
	picture, _ := u.Bounds("movie:picture")
	bar, _ := u.Bounds("movie:controls")
	if !picture.Contains(bar.X, bar.Y) || !picture.Contains(bar.X+bar.W, bar.Y+bar.H) {
		t.Fatalf("controls not over video: picture=%v bar=%v", picture, bar)
	}
	if v.controls["settings"] == nil || v.controls["captions"] == nil || v.controls["large"].Hidden {
		t.Fatal("initial controls missing")
	}
	for _, w := range v.controls {
		if w.Kind == ButtonKind || w.Kind == SliderKind || w.Kind == DropdownKind {
			if w.Accessibility == nil || w.Accessibility.Label == nil || *w.Accessibility.Label == "" {
				t.Fatalf("unlabelled control %s", w.ID)
			}
		}
	}
	for _, width := range []float64{375, 640, 1040} {
		if err := u.Layout(Rect{W: width, H: 400}); err != nil {
			t.Fatal(err)
		}
		bar, _ := u.Bounds("movie:controls")
		for name, w := range v.controls {
			if name == "bar" || name == "large" || w.Hidden {
				continue
			}
			b, _ := u.Bounds(w.ID)
			if b.X < bar.X || b.X+b.W > bar.X+bar.W+.1 {
				t.Fatalf("%s escaped %gpx controls: %v %v", name, width, b, bar)
			}
		}
	}
}
func TestVideoFloatingKeyboardAndVisibility(t *testing.T) {
	v, p, u := floatingFixture(t)
	if err := u.Focus("movie:play"); err != nil {
		t.Fatal(err)
	}
	u.KeyDown(KeySpace, false)
	if p.plays != 1 {
		t.Fatal("button Space played more than once", p.plays)
	}
	u.AnimationTime = 10
	v.Update()
	if v.controls["bar"].Hidden {
		t.Fatal("focused controls were hidden")
	}
	u.Blur()
	u.PointerMove(-10, -10)
	u.AnimationTime = 20
	v.Update()
	if !v.controls["bar"].Hidden {
		t.Fatal("idle playback did not hide controls")
	}
	u.PointerMove(200, 100)
	v.Update()
	if v.controls["bar"].Hidden {
		t.Fatal("pointer did not reveal controls")
	}
	u.PointerDown(200, 100)
	u.PointerUp(200, 100)
	u.KeyDown(KeyK, false)
	if p.state.Status != media.Playing {
		t.Fatal("focused video keyboard toggle failed")
	}
	u.KeyDown(KeyL, false)
	if p.state.Position != 10*time.Second {
		t.Fatal("seek shortcut", p.state.Position)
	}
	u.KeyDown(KeyM, false)
	if !p.state.Muted {
		t.Fatal("mute shortcut")
	}
	u.KeyDown(KeyC, false)
	p.state.Position = 2 * time.Second
	v.Update()
	if v.captionText != "Hello" {
		t.Fatal("caption not selected", v.captionText)
	}
	p.state.Position = 3 * time.Second
	v.Update()
	if v.captionText != "" {
		t.Fatal("cue end was not exclusive")
	}
	v.chooseSetting("rate:1.5")
	if p.rate != 1.5 {
		t.Fatal("rate selection not delivered")
	}
	v.chooseSetting("chapter:1")
	if p.state.Position != time.Minute {
		t.Fatal("chapter selection not delivered")
	}
	v.chooseSetting("track:-1")
	if v.captionTrack != -1 {
		t.Fatal("captions off ignored")
	}
}
func TestVideoFloatingScrubCommitsOnceAndCancelPreservesPlayback(t *testing.T) {
	v, p, u := floatingFixture(t)
	p.state.Status = media.Playing
	v.Update()
	b, _ := u.Bounds("movie:timeline")
	u.PointerDown(b.X+b.W*.2, b.Y+b.H/2)
	for _, f := range []float64{.3, .5, .7} {
		u.PointerMove(b.X+b.W*f, b.Y+b.H/2)
		v.Update()
	}
	if p.seeks != 0 || p.state.Status != media.Paused {
		t.Fatal("scrub should pause and defer seek", p.seeks, p.state.Status)
	}
	u.PointerUp(b.X+b.W*.8, b.Y+b.H/2)
	if p.seeks != 1 || p.state.Status != media.Playing || p.state.Position < 90*time.Second {
		t.Fatal("scrub did not commit and resume", p.seeks, p.state)
	}
	position := p.state.Position
	u.PointerDown(b.X+b.W*.2, b.Y+b.H/2)
	u.PointerMove(b.X+b.W*.4, b.Y+b.H/2)
	u.CancelPointer()
	if p.seeks != 1 || p.state.Position != position || p.state.Status != media.Playing || v.scrubbing {
		t.Fatal("cancel changed position or left player paused")
	}
}
func TestVideoFloatingOmitsUnsupportedFeatures(t *testing.T) {
	p := &testVideoPlayer{state: media.State{Status: media.Paused, Volume: 1}}
	v, err := NewVideo(p, VideoOptions{Skin: VideoSkinFloating, Controls: VideoDefaultControls | VideoFullscreen})
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	v.Widgets("v", "")
	for _, name := range []string{"settings", "captions", "chapters", "fullscreen", "pip"} {
		if v.controls[name] != nil {
			t.Fatal("inert feature exposed", name)
		}
	}
}

func TestVideoFloatingSettingsKeyboardAndSliderRouting(t *testing.T) {
	v, p, u := floatingFixture(t)
	if err := u.Focus("movie:settings"); err != nil {
		t.Fatal(err)
	}
	u.KeyDown(KeyEnter, false)
	u.KeyDown(KeyRight, false)
	u.KeyDown(KeyEnd, false)
	u.KeyDown(KeyEnter, false)
	if p.rate != 2 || u.selectMenu != nil {
		t.Fatal("keyboard speed selection failed", p.rate)
	}
	if err := u.Focus("movie:volume"); err != nil {
		t.Fatal(err)
	}
	u.KeyDown(KeyRight, false)
	if p.seeks != 0 || p.state.Volume <= .5 {
		t.Fatal("video hotkey stole slider arrow", p.state)
	}
	p.state.Duration = 0
	v.Update()
	if !v.controls["timeline"].Disabled || !v.controls["chapters"].Disabled {
		t.Fatal("unknown duration exposed seek controls")
	}
}

func TestVideoFloatingSourceChangeAndCloseCancelScrub(t *testing.T) {
	v, p, u := floatingFixture(t)
	p.state.Status = media.Playing
	v.Update()
	b, _ := u.Bounds("movie:timeline")
	u.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	if err := v.Load("replacement"); err != nil {
		t.Fatal(err)
	}
	u.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	if p.plays != 0 || p.seeks != 0 || v.scrubbing {
		t.Fatal("old scrub changed replacement source")
	}
	p.state.Status = media.Playing
	v.Update()
	u.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	if err := v.Close(); err != nil {
		t.Fatal(err)
	}
	u.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	if p.plays != 0 || p.seeks != 0 || v.scrubbing {
		t.Fatal("old scrub restarted closed player")
	}
}

func TestVideoFloatingPictureOnlyDoesNotControlPlayback(t *testing.T) {
	p := &testVideoPlayer{state: media.State{Status: media.Paused}}
	v, err := NewVideo(p, VideoOptions{Skin: VideoSkinFloating})
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	u := NewUI()
	if err := v.Mount(u, &Widget{ID: "picture-only", Flex: &FlexStyle{Grow: 1}}); err != nil {
		t.Fatal(err)
	}
	if err := u.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	u.PointerDown(200, 100)
	u.PointerUp(200, 100)
	u.KeyDown(KeyK, false)
	if p.state.Status != media.Paused || len(v.controls) != 0 {
		t.Fatal("picture-only mode accepted playback input")
	}
}
