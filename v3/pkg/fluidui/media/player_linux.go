//go:build linux

package media

import (
	"errors"
	"fmt"
	"image"
	"sync"
	"time"
	"unsafe"
)

// gstPlayer delegates decoding, audio and timing to GStreamer. Its appsink is
// clock-synchronised and bounded to one waiting frame; it never owns a window.
type gstPlayer struct {
	mu                       sync.Mutex
	api                      *gstAPI
	pipeline, sink, bus      uintptr
	state                    State
	spare                    *image.RGBA
	pixels                   *image.RGBA
	sequence                 uint64
	rate                     float64
	playing, preroll, closed bool
}

func NewPlayer() (Player, error) {
	api, err := loadGStreamer()
	if err != nil {
		return nil, err
	}
	return &gstPlayer{api: api, rate: 1, state: State{Status: Empty, Volume: 1}}, nil
}

func (p *gstPlayer) Load(source string) error {
	uri, err := sourceURL(source)
	if err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return ErrClosed
	}
	a := p.api
	pipeline, sink := a.make("playbin", 0), a.make("appsink", 0)
	if pipeline == 0 || sink == 0 {
		if pipeline != 0 {
			a.unref(pipeline)
		}
		if sink != 0 {
			a.unref(sink)
		}
		return errors.New("GStreamer playbin/appsink plugins are unavailable")
	}
	a.refSink(pipeline)
	a.refSink(sink)
	a.property(pipeline, "uri", 64, func(v *gstValue) { a.valueString(v, uri) })
	a.property(pipeline, "video-sink", 80, func(v *gstValue) { a.valueObject(v, sink) }) // G_TYPE_OBJECT
	caps := a.capsFromString("video/x-raw,format=RGBA,pixel-aspect-ratio=1/1")
	a.setCaps(sink, caps)
	a.capsUnref(caps)
	a.maxBuffers(sink, 1)
	a.drop(sink, 1)
	a.waitEOS(sink, 0)
	a.property(sink, "sync", 20, func(v *gstValue) { a.valueBool(v, 1) })
	p.release()
	p.pipeline, p.sink, p.bus = pipeline, sink, a.bus(pipeline)
	p.pixels, p.spare = nil, nil
	p.playing = false
	p.rate = 1
	p.preroll = true
	p.state = State{Status: Loading, Volume: p.state.Volume, Muted: p.state.Muted}
	p.volume()
	return p.changeState(3) // PAUSED loads and prerolls the first picture without autoplay.
}

func (p *gstPlayer) release() {
	if p.pipeline != 0 {
		p.api.setState(p.pipeline, 1)
		p.api.unref(p.pipeline)
		p.api.unref(p.bus)
		p.api.unref(p.sink)
	}
	p.pipeline, p.bus, p.sink = 0, 0, 0
}
func (p *gstPlayer) ready() error {
	if p.closed {
		return ErrClosed
	}
	if p.pipeline == 0 {
		return ErrNoSource
	}
	return nil
}
func (p *gstPlayer) changeState(state int32) error {
	if p.api.setState(p.pipeline, state) == 0 {
		p.state.Err = p.api.failure(p.bus)
		if p.state.Err == nil {
			p.state.Err = errors.New("GStreamer state change failed")
		}
		p.state.Status = Failed
		return p.state.Err
	}
	return nil
}
func (p *gstPlayer) Play() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.ready(); err != nil {
		return err
	}
	if p.state.Status == Ended {
		if p.seekAt(0, p.rate) == 0 {
			return errors.New("video cannot restart")
		}
		p.preroll = true
	}
	if err := p.changeState(4); err != nil {
		return err
	}
	p.playing = true
	return nil
}
func (p *gstPlayer) Pause() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.ready(); err != nil {
		return err
	}
	if err := p.changeState(3); err != nil {
		return err
	}
	p.playing = false
	return nil
}
func (p *gstPlayer) Seek(position time.Duration) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.ready(); err != nil {
		return err
	}
	if position < 0 {
		return errors.New("video position must be nonnegative")
	}
	if p.state.Duration > 0 {
		position = min(position, p.state.Duration)
	}
	// TIME, FLUSH|ACCURATE. GStreamer flushes queued frames before prerolling.
	if p.seekAt(position, p.rate) == 0 {
		return errors.New("video source is not seekable yet")
	}
	p.state.Position = position
	p.state.Status = Buffering
	p.preroll = true
	return nil
}
func (p *gstPlayer) volume() {
	if p.pipeline == 0 {
		return
	}
	a := p.api
	a.property(p.pipeline, "volume", 60, func(v *gstValue) { a.valueDouble(v, p.state.Volume) })
	a.property(p.pipeline, "mute", 20, func(v *gstValue) {
		var b int32
		if p.state.Muted {
			b = 1
		}
		a.valueBool(v, b)
	})
}
func (p *gstPlayer) SetVolume(volume float64) error {
	if !validVolume(volume) {
		return errors.New("video volume must be between 0 and 1")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return ErrClosed
	}
	p.state.Volume = volume
	p.volume()
	return nil
}
func (p *gstPlayer) SetMuted(muted bool) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return ErrClosed
	}
	p.state.Muted = muted
	p.volume()
	return nil
}
func (p *gstPlayer) State() State {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.poll()
	return p.state
}
func (p *gstPlayer) poll() {
	if p.pipeline == 0 || p.closed {
		return
	}
	a := p.api
	if err := a.failure(p.bus); err != nil {
		p.state.Err = err
		p.state.Status = Failed
	}
	if p.state.Err != nil {
		return
	}
	var current, pending int32
	result := a.getState(p.pipeline, &current, &pending, 0)
	var position, duration int64
	if a.queryPosition(p.pipeline, 3, &position) != 0 && position >= 0 {
		p.state.Position = time.Duration(position)
	}
	if a.queryDuration(p.pipeline, 3, &duration) != 0 && duration > 0 {
		p.state.Duration = time.Duration(duration)
	}
	switch {
	case result == 2:
		p.state.Status = Buffering
	case current < 3:
		p.state.Status = Loading
	case a.eos(p.sink) != 0:
		p.state.Status = Ended
	case p.playing:
		p.state.Status = Playing
	default:
		p.state.Status = Paused
	}
}
func (p *gstPlayer) Frame() (Frame, bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.ready(); err != nil {
		return Frame{}, false, err
	}
	p.poll()
	if p.state.Err != nil {
		return Frame{}, false, p.state.Err
	}
	a := p.api
	var sample uintptr
	if p.playing {
		sample = a.pull(p.sink, 0)
	} else if p.preroll {
		sample = a.preroll(p.sink, 0)
	}
	if sample == 0 {
		return Frame{}, false, nil
	}
	defer a.sampleUnref(sample)
	p.preroll = false
	caps := a.sampleCaps(sample)
	buffer := a.sampleBuffer(sample)
	if caps == 0 || buffer == 0 {
		return Frame{}, false, errors.New("video sample lacks caps or pixels")
	}
	structure := a.structure(caps, 0)
	var w, h int32
	if a.getInt(structure, "width", &w) == 0 || a.getInt(structure, "height", &h) == 0 || w <= 0 || h <= 0 || w > 8192 || h > 8192 || int64(w)*int64(h) > 8192*4320 {
		return Frame{}, false, fmt.Errorf("invalid video dimensions %dx%d", w, h)
	}
	size := int(w) * int(h) * 4
	if a.bufferSize(buffer) != uintptr(size) {
		return Frame{}, false, errors.New("video buffer is not packed RGBA")
	}
	// Two buffers preserve the previous borrowed picture if extracting fails.
	pixels := p.spare
	if pixels == nil || pixels.Rect.Dx() != int(w) || pixels.Rect.Dy() != int(h) {
		pixels = image.NewRGBA(image.Rect(0, 0, int(w), int(h)))
	}
	if a.extract(buffer, 0, unsafe.Pointer(&pixels.Pix[0]), uintptr(size)) != uintptr(size) {
		return Frame{}, false, errors.New("could not copy decoded video frame")
	}
	premultiplyVideoRGBA(pixels.Pix)
	p.spare, p.pixels = p.pixels, pixels
	p.sequence++
	p.state.Width, p.state.Height = int(w), int(h)
	return Frame{Pixels: pixels, Sequence: p.sequence, Time: p.state.Position}, true, nil
}
func (p *gstPlayer) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil
	}
	p.release()
	p.closed = true
	p.pixels, p.spare = nil, nil
	p.state.Status = Closed
	return nil
}

func (p *gstPlayer) seekAt(position time.Duration, rate float64) int32 {
	// TIME, FLUSH|ACCURATE, SET start and no stop position.
	return p.api.seekRate(p.pipeline, rate, 3, 3, 1, int64(position), 0, -1)
}
func (p *gstPlayer) PlaybackRate() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.rate
}
func (p *gstPlayer) SetPlaybackRate(rate float64) error {
	if !validRate(rate) {
		return errors.New("playback rate must be between 0.25 and 4")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.ready(); err != nil {
		return err
	}
	p.poll()
	if p.seekAt(p.state.Position, rate) == 0 {
		return errors.New("video source cannot change playback rate yet")
	}
	p.rate = rate
	p.preroll = true
	p.state.Status = Buffering
	return nil
}
