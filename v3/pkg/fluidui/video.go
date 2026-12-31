package fluidui

import (
	"errors"
	"fmt"
	"image/color"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"github.com/wailsapp/wails/v3/pkg/fluidui/media"
)

type VideoControls uint8

const (
	VideoPlayPause VideoControls = 1 << iota
	VideoTimeline
	VideoTime
	VideoMute
	VideoVolume
	VideoFullscreen
	VideoDefaultControls = VideoPlayPause | VideoTimeline | VideoTime | VideoMute | VideoVolume
)

type VideoSkin uint8

const (
	VideoSkinClassic VideoSkin = iota
	VideoSkinFloating
)

type VideoTextTrack struct {
	Label, Language string
	Cues            []media.Cue
}

type VideoOptions struct {
	Poster              *Bitmap
	ReducedTransparency bool
	Skin                VideoSkin
	Title               string
	TextTracks          []VideoTextTrack
	Chapters            []media.Cue
	// FullscreenActive allows the control to reflect host/OS fullscreen changes.
	FullscreenActive func() bool
	// PictureInPicture is offered only when the host implements it.
	PictureInPicture func()

	// Controls is a bitmask; zero intentionally shows the picture only.
	Controls VideoControls
	Fit      ImageFit
	Radius   float64
	// Fullscreen belongs to the host application; nil disables that control.
	Fullscreen func()
	OnError    func(error)
}

// Video composes ordinary widgets around a swappable native player. All methods
// run on the UI/render goroutine. NewVideo transfers player ownership only on
// success; Close releases both player and presenter. Call Update every UI tick
// and use its return value to invalidate an on-demand renderer.
type Video struct {
	player                     media.Player
	options                    VideoOptions
	state                      media.State
	frame                      media.Frame
	renderer                   *Renderer
	presenter                  VideoPresenter
	controls                   map[string]*Widget
	rootID                     string
	err                        error
	failures                   [3]error
	closed                     bool
	ui                         *UI
	lastActivity               float64
	lastPointerX, lastPointerY float64
	skinVisible                bool
	captionTrack               int
	captionText                string
	captionWrap                typographyWrapCache
	remaining                  bool
	scrubbing                  bool
	scrubValue                 float64
	resumeAfterScrub           bool
}

type videoErrorSource uint8

const (
	videoPlaybackError videoErrorSource = iota
	videoPresentationError
	videoCommandError
)

func NewVideo(player media.Player, options VideoOptions) (*Video, error) {
	if player == nil || !finite(options.Radius) || options.Radius < 0 {
		return nil, fmt.Errorf("video requires a player and a finite nonnegative radius")
	}
	if options.Skin > VideoSkinFloating {
		return nil, fmt.Errorf("unknown video skin %d", options.Skin)
	}
	if options.Fit == "" {
		options.Fit = ImageContain
	}
	if _, _, err := bitmapRects(Rect{W: 1, H: 1}, 1, 1, options.Fit); err != nil {
		return nil, err
	}
	return &Video{player: player, options: options, state: player.State(), captionTrack: -1, skinVisible: true}, nil
}

func (v *Video) State() media.State { return v.state }
func (v *Video) Err() error         { return v.err }

// Load replaces the source and clears the retained picture. Playback starts
// paused; callers can explicitly Play through the controls or the player.
func (v *Video) Load(source string) error {
	if v.closed {
		return media.ErrClosed
	}
	if err := v.player.Load(source); err != nil {
		return err
	}
	v.frame, v.err = media.Frame{}, nil
	v.failures = [3]error{}
	v.cancelScrub()
	v.captionText = ""
	v.showSkin()
	v.state = v.player.State()
	v.syncControls()
	return nil
}

func (v *Video) Update() bool {
	if v.closed {
		return false
	}
	state := v.player.State()
	// Timeline changes invalidate independently of decoded pictures (for example,
	// audio-only media or a held video frame). Ten updates per second stay smooth
	// without repainting a paused player.
	changed := state.Status != v.state.Status || state.Position/(100*time.Millisecond) != v.state.Position/(100*time.Millisecond) || state.Duration != v.state.Duration || state.Volume != v.state.Volume || state.Muted != v.state.Muted
	v.state = state
	err := state.Err
	if err == nil && state.Status != media.Empty && state.Status != media.Loading {
		var fresh bool
		fresh, err = v.updateFrame()
		changed = fresh || changed
	}
	changed = v.setError(videoPlaybackError, err) || changed
	v.syncControls()
	return v.updateSkin() || changed
}

func (v *Video) updateFrame() (bool, error) {
	frame, fresh, err := v.player.Frame()
	if err != nil || !fresh {
		return false, err
	}
	if err := frame.Validate(); err != nil {
		return false, err
	}
	v.frame = frame
	return true, nil
}

func (v *Video) report(err error) bool {
	return v.setError(videoCommandError, err)
}

func (v *Video) setError(source videoErrorSource, err error) bool {
	previous := v.failures[source]
	if previous == nil && err == nil || previous != nil && err != nil && previous.Error() == err.Error() {
		return false
	}
	v.failures[source] = err
	v.err = errors.Join(v.failures[:]...)
	if err != nil && v.options.OnError != nil {
		v.options.OnError(err)
	}
	return true
}

func (v *Video) Paint(r *Renderer, bounds Rect) {
	r.Fill(bounds, v.options.Radius, color.NRGBA{R: 15, G: 17, B: 21, A: 255})
	if v.closed || !validRenderBounds(bounds) {
		return
	}
	if v.frame.Pixels != nil {
		v.paintFrame(r, bounds)
	} else if v.options.Poster != nil {
		v.setError(videoPresentationError, r.DrawBitmap(bounds, v.options.Poster, v.options.Fit, v.options.Radius))
	}
	v.paintSkinOverlay(r, bounds)
	if v.frame.Pixels == nil || v.err != nil {
		label := "Choose a video"
		if v.state.Status == media.Loading || v.state.Status == media.Buffering {
			label = "Loading video…"
		}
		if v.err != nil {
			label = v.err.Error()
		}
		r.Text(bounds.Inset(16), label, 14, 400, color.NRGBA{R: 228, G: 230, B: 234, A: 255}, false)
	}
}

func (v *Video) paintFrame(r *Renderer, bounds Rect) {
	if v.renderer != r {
		if v.presenter != nil {
			v.setError(videoPresentationError, v.presenter.Close())
		}
		v.renderer, v.presenter = r, nil
	}
	if v.presenter == nil {
		presenter, err := r.NewVideoPresenter()
		if err != nil {
			v.setError(videoPresentationError, err)
			return
		}
		v.presenter = presenter
	}
	v.setError(videoPresentationError, r.DrawVideoFrame(bounds, v.presenter, v.frame, v.options.Fit, v.options.Radius))
}

func (v *Video) Close() error {
	if v.closed {
		return nil
	}
	v.closed = true
	v.cancelScrub()
	var err error
	if v.presenter != nil {
		err = v.presenter.Close()
	}
	err = errors.Join(err, v.player.Close())
	v.presenter, v.renderer, v.frame = nil, nil, media.Frame{}
	v.state.Status = media.Closed
	v.syncControls()
	return err
}

func (v *Video) togglePlayback() {
	state := v.player.State()
	if state.Status == media.Playing || state.Status == media.Buffering {
		v.report(v.player.Pause())
	} else {
		v.report(v.player.Play())
	}
	v.state = v.player.State()
	v.syncControls()
}

func (v *Video) syncControls() {
	for name, w := range v.controls {
		switch name {
		case "play":
			w.Icons.Leading, w.Tooltip = lucide.Play, "Play video"
			if v.state.Status == media.Playing || v.state.Status == media.Buffering {
				w.Icons.Leading, w.Tooltip = lucide.Pause, "Pause video"
			}
			w.Disabled = v.state.Status == media.Empty || v.state.Status == media.Failed || v.closed
		case "timeline":
			w.Disabled = v.state.Duration <= 0 || v.closed
			w.Value = 0
			if v.state.Duration > 0 {
				w.Value = min(1, float64(v.state.Position)/float64(v.state.Duration))
				if v.scrubbing {
					w.Value = v.scrubValue
				}
			}
		case "time":
			w.Text = videoTime(v.state.Position) + " / " + videoTime(v.state.Duration)
		case "volume":
			w.Value, w.Disabled = v.state.Volume, v.closed
		case "mute":
			w.Icons.Leading, w.Tooltip = lucide.Volume2, "Mute video"
			if v.state.Muted {
				w.Icons.Leading, w.Tooltip = lucide.VolumeX, "Unmute video"
			}
			w.Disabled = v.closed
		case "fullscreen":
			w.Disabled = v.closed || v.options.Fullscreen == nil
		}
		if w.Accessibility != nil && w.Kind == ButtonKind {
			label := w.Tooltip
			w.Accessibility.Label = &label
		}
	}
	if v.options.Skin == VideoSkinFloating {
		v.syncSkinControls()
	}
}

func videoTime(d time.Duration) string {
	seconds := int64(max(0, d) / time.Second)
	if seconds >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
	}
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}
