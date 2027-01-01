package fluidui

import (
	"errors"
	"image"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"github.com/wailsapp/wails/v3/pkg/fluidui/media"
)

type testVideoPlayer struct {
	state          media.State
	frame          media.Frame
	fresh          bool
	err            error
	closed, frames int
}

func (p *testVideoPlayer) Load(string) error          { p.state.Status = media.Loading; return p.err }
func (p *testVideoPlayer) Play() error                { p.state.Status = media.Playing; return p.err }
func (p *testVideoPlayer) Pause() error               { p.state.Status = media.Paused; return p.err }
func (p *testVideoPlayer) Seek(d time.Duration) error { p.state.Position = d; return p.err }
func (p *testVideoPlayer) SetVolume(v float64) error  { p.state.Volume = v; return p.err }
func (p *testVideoPlayer) SetMuted(m bool) error      { p.state.Muted = m; return p.err }
func (p *testVideoPlayer) State() media.State         { return p.state }
func (p *testVideoPlayer) Close() error               { p.closed++; return p.err }
func (p *testVideoPlayer) Frame() (media.Frame, bool, error) {
	p.frames++
	fresh := p.fresh
	p.fresh = false
	return p.frame, fresh, p.err
}

func videoFixture(t *testing.T, controls VideoControls) (*Video, *testVideoPlayer, *UI) {
	t.Helper()
	p := &testVideoPlayer{state: media.State{Status: media.Paused, Duration: time.Minute, Volume: 1}, frame: media.Frame{Pixels: image.NewRGBA(image.Rect(0, 0, 16, 9)), Sequence: 1}, fresh: true}
	v, err := NewVideo(p, VideoOptions{Controls: controls})
	if err != nil {
		t.Fatal(err)
	}
	u := NewUI()
	widgets := v.Widgets("video", "")
	widgets[0].Flex.Width, widgets[0].Flex.Height = Px(600), Px(400)
	if err := u.AddWidgets(widgets...); err != nil {
		t.Fatal(err)
	}
	if err := v.Bind(u); err != nil {
		t.Fatal(err)
	}
	return v, p, u
}

func TestVideoControlsUseMountedCopiesAndDispatchCommands(t *testing.T) {
	v, player, u := videoFixture(t, VideoDefaultControls)
	defer v.Close()
	if !v.Update() {
		t.Fatal("new frame did not invalidate")
	}
	u.byID["video:play"].OnEvent(Event{Type: Click})
	if player.state.Status != media.Playing || u.byID["video:play"].Icons.Leading != lucide.Pause {
		t.Fatal("mounted play control stayed stale")
	}
	u.byID["video:timeline"].OnEvent(Event{Type: Change, Value: .5})
	u.byID["video:volume"].OnEvent(Event{Type: Change, Value: .25})
	u.byID["video:mute"].OnEvent(Event{Type: Click})
	v.Update()
	if player.state.Position != 30*time.Second || player.state.Volume != .25 || !player.state.Muted {
		t.Fatalf("commands did not reach player: %+v", player.state)
	}
	if got := u.byID["video:time"].Text; got != "0:30 / 1:00" {
		t.Fatalf("mounted time stayed stale: %q", got)
	}
	if u.byID["video:timeline"].Value != .5 {
		t.Fatal("mounted timeline stayed stale")
	}
	u.byID["video:play"].OnEvent(Event{Type: Click})
	if player.state.Status != media.Paused {
		t.Fatal("pause not sent")
	}
}

func TestVideoControlConfigurationAndBinding(t *testing.T) {
	v, _, u := videoFixture(t, VideoPlayPause|VideoTime)
	defer v.Close()
	if u.byID["video:volume"] != nil || u.byID["video:timeline"] != nil {
		t.Fatal("disabled controls were mounted")
	}
	if err := v.Bind(NewUI()); err == nil {
		t.Fatal("missing controls accepted")
	}
	if v.controls["play"] != u.byID["video:play"] {
		t.Fatal("failed binding changed live controls")
	}
	picture, _, ui := videoFixture(t, 0)
	defer picture.Close()
	if len(ui.widgets) != 2 {
		t.Fatalf("picture-only video mounted %d widgets", len(ui.widgets))
	}
}

type testVideoPresenter struct {
	presented, closed   int
	pixels              []byte
	source, destination Rect
	err                 error
	closeErr            error
}

func (p *testVideoPresenter) Present(f media.Frame, source, destination Rect) error {
	p.presented++
	p.pixels = append(p.pixels[:0], f.Pixels.Pix...)
	p.source, p.destination = source, destination
	return p.err
}
func (p *testVideoPresenter) Close() error { p.closed++; return p.closeErr }

type testVideoGPU struct {
	*recordingGPU
	presenters []*testVideoPresenter
}

func (b *testVideoGPU) NewVideoPresenter() (VideoPresenter, error) {
	p := &testVideoPresenter{}
	b.presenters = append(b.presenters, p)
	return p, nil
}

func TestVideoFrameLifetimeRendererReplacementAndCleanup(t *testing.T) {
	v, player, _ := videoFixture(t, 0)
	backend := &testVideoGPU{recordingGPU: &recordingGPU{scale: 1}}
	r, _ := newGPURenderer(160, 160, 1, NeutralDark(), backend)
	v.Update()
	v.Paint(r, Rect{W: 160, H: 160})
	presenter := backend.presenters[0]
	if presenter.destination != (Rect{Y: 35, W: 160, H: 90}) {
		t.Fatalf("contain fit: %+v", presenter.destination)
	}
	player.frame.Pixels.Pix[0] = 42
	player.frame.Sequence++
	player.fresh = true
	v.Update()
	v.Paint(r, Rect{W: 160, H: 160})
	if presenter.pixels[0] != 42 || len(backend.presenters) != 1 || backend.bitmaps != 0 {
		t.Fatal("dynamic frame did not reuse presenter without bitmap caching")
	}
	other := &testVideoGPU{recordingGPU: &recordingGPU{scale: 1}}
	r2, _ := newGPURenderer(160, 160, 1, NeutralDark(), other)
	v.Paint(r2, Rect{W: 160, H: 160})
	if presenter.closed != 1 || len(other.presenters) != 1 {
		t.Fatal("renderer replacement leaked presenter")
	}
	if err := v.Close(); err != nil {
		t.Fatal(err)
	}
	v.Close()
	if player.closed != 1 || other.presenters[0].closed != 1 {
		t.Fatal("close is not exactly once")
	}
	if v.Update() {
		t.Fatal("closed player still updates")
	}
	r.Close()
	r2.Close()
}

func TestVideoErrorsDoNotFallBackToImmutableBitmaps(t *testing.T) {
	v, player, _ := videoFixture(t, 0)
	defer v.Close()
	r, backend := gpuRoutingRenderer(t, 160, 90, 1, NeutralDark())
	v.Update()
	v.Paint(r, Rect{W: 160, H: 90})
	if !errors.Is(v.Err(), ErrVideoPresentationUnsupported) || backend.bitmaps != 0 {
		t.Fatal("unsupported video silently became cached bitmap")
	}
	v.setError(videoPresentationError, nil)
	player.err = errors.New("decoder failed")
	calls := 0
	v.options.OnError = func(error) { calls++ }
	if !v.Update() {
		t.Fatal("error did not invalidate")
	}
	v.Update()
	if calls != 1 {
		t.Fatalf("same failure emitted %d times", calls)
	}
	player.err = nil
	if err := v.Load("new"); err != nil {
		t.Fatal(err)
	}
	if v.frame.Pixels != nil || v.Err() != nil {
		t.Fatal("source replacement kept old pixels/error")
	}
}

func TestVideoMalformedFrameDoesNotReplaceLastPicture(t *testing.T) {
	v, player, _ := videoFixture(t, 0)
	defer v.Close()
	v.Update()
	last := v.frame.Pixels
	player.frame.Pixels = nil
	player.fresh = true
	if !v.Update() || v.Err() == nil || v.frame.Pixels != last {
		t.Fatal("malformed frame replaced valid retained picture")
	}
}

func TestVideoMountBindsAndPreservesExistingTreeOnFailure(t *testing.T) {
	v, player, u := videoFixture(t, VideoDefaultControls)
	defer v.Close()
	previous := v.controls["play"]
	count := len(u.widgets)
	root := &Widget{ID: "video", Flex: &FlexStyle{Width: Px(800)}}
	if err := v.Mount(u, root); err == nil || len(u.widgets) != count || v.controls["play"] != previous {
		t.Fatal("duplicate mount changed existing tree or binding")
	}
	other := NewUI()
	if err := v.Mount(other, root); err != nil {
		t.Fatal(err)
	}
	if root.Kind != "" || root.Flex.Direction != Row {
		t.Fatal("mount mutated supplied definition")
	}
	player.state.Position = 2 * time.Second
	v.Update()
	if other.byID["video:time"].Text != "0:02 / 1:00" || other.byID["video"].Flex.Direction != Column {
		t.Fatal("mount did not bind live controls in a column")
	}
}

func TestVideoTimelineAdvancesWithoutNewFrameAndClosesControls(t *testing.T) {
	v, player, u := videoFixture(t, VideoDefaultControls|VideoFullscreen)
	v.Update()
	player.state.Position = 150 * time.Millisecond
	if !v.Update() || u.byID["video:timeline"].Value <= 0 {
		t.Fatal("timeline did not invalidate without a new frame")
	}
	if v.Update() {
		t.Fatal("unchanged video unnecessarily invalidated")
	}
	if err := v.Close(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"play", "timeline", "mute", "volume", "fullscreen"} {
		if !u.byID["video:"+name].Disabled {
			t.Errorf("closed control %s remains enabled", name)
		}
	}
	if err := v.Mount(NewUI(), &Widget{ID: "closed"}); !errors.Is(err, media.ErrClosed) {
		t.Fatal("closed video mounted")
	}
}

func TestVideoPlaybackAndPresentationErrorsRecoverIndependently(t *testing.T) {
	v, player, _ := videoFixture(t, 0)
	defer v.Close()
	v.Update()
	r, _ := gpuRoutingRenderer(t, 160, 90, 1, NeutralDark())
	v.Paint(r, Rect{W: 160, H: 90})
	player.err = errors.New("temporary decoder failure")
	v.Update()
	player.err = nil
	if !v.Update() || !errors.Is(v.Err(), ErrVideoPresentationUnsupported) {
		t.Fatal("decode recovery incorrectly cleared presentation failure")
	}
	backend := &testVideoGPU{recordingGPU: &recordingGPU{scale: 1}}
	supported, err := newGPURenderer(160, 90, 1, NeutralDark(), backend)
	if err != nil {
		t.Fatal(err)
	}
	defer supported.Close()
	v.Paint(supported, Rect{W: 160, H: 90})
	if v.Err() != nil {
		t.Fatalf("supported renderer did not recover: %v", v.Err())
	}
}

func TestVideoCloseReleasesEveryResourceAfterFailure(t *testing.T) {
	v, player, _ := videoFixture(t, 0)
	playerFailure, presenterFailure := errors.New("player close failed"), errors.New("presenter close failed")
	player.err = playerFailure
	presenter := &testVideoPresenter{closeErr: presenterFailure}
	v.presenter = presenter
	if err := v.Close(); !errors.Is(err, playerFailure) || !errors.Is(err, presenterFailure) {
		t.Fatalf("close lost a resource failure: %v", err)
	}
	if player.closed != 1 || presenter.closed != 1 || v.presenter != nil {
		t.Fatal("close failure leaked another resource")
	}
	if err := v.Close(); err != nil || player.closed != 1 || presenter.closed != 1 {
		t.Fatal("second close repeated failed native cleanup")
	}
}
