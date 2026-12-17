//go:build darwin && !ios

package media

import (
	"errors"
	"fmt"
	"image"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego/objc"
)

const bgraFormat = 0x42475241

// avPlayer delegates demux, decoding, audio and playback time to AVFoundation.
// Polling avoids callbacks retaining Go objects after Close. Native operations
// are serialised; no new C bridge, helper process or AVPlayerLayer is involved.
type avPlayer struct {
	mu                   sync.Mutex
	api                  *videoAPI
	player, item, output objc.ID
	pixels               *image.RGBA
	sequence             uint64
	volume               float64
	rate                 float64
	muted, playing       bool
	presentationReady    bool
	closed               bool
}

// NewPlayer creates an empty AVFoundation player. Playback uses native codecs;
// whether a particular stream is hardware decoded is chosen by the OS. Frames
// currently cross to the GPU through an explicit RGBA copy/upload.
func NewPlayer() (Player, error) {
	api, err := loadVideoAPI()
	if err != nil {
		return nil, fmt.Errorf("native video: %w", err)
	}
	return &avPlayer{api: api, volume: 1, rate: 1}, nil
}

func (p *avPlayer) Load(source string) error {
	uri, err := sourceURL(source)
	if err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return ErrClosed
	}
	defer pool()()
	nativeURL := class("NSURL").Send(selector("URLWithString:"), nsString(uri))
	asset := class("AVURLAsset").Send(selector("URLAssetWithURL:options:"), nativeURL, objc.ID(0))
	keys := class("NSMutableArray").Send(selector("array"))
	keys.Send(selector("addObject:"), nsString("duration"))
	keys.Send(selector("addObject:"), nsString("tracks"))
	item := class("AVPlayerItem").Send(selector("alloc")).Send(selector("initWithAsset:automaticallyLoadedAssetKeys:"), asset, keys)
	if item == 0 {
		return errors.New("could not create video item")
	}
	player := class("AVPlayer").Send(selector("alloc")).Send(selector("initWithPlayerItem:"), item)
	if player == 0 {
		item.Send(selector("release"))
		return errors.New("could not create native video player")
	}
	p.releaseSource()
	p.player, p.item = player, item
	p.rate = 1
	player.Send(selector("setVolume:"), float32(p.volume))
	player.Send(selector("setMuted:"), p.muted)
	return nil
}

func (p *avPlayer) control(action func() error) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return ErrClosed
	}
	if p.player == 0 {
		return ErrNoSource
	}
	defer pool()()
	return action()
}

func (p *avPlayer) Play() error {
	return p.control(func() error {
		if p.state().Status == Ended {
			p.player.Send(selector("seekToTime:"), nativeTime(0))
		}
		p.player.Send(selector("setRate:"), float32(p.rate))
		p.playing = true
		return nil
	})
}

func (p *avPlayer) Pause() error {
	return p.control(func() error {
		p.player.Send(selector("pause"))
		p.playing = false
		return nil
	})
}

func (p *avPlayer) Seek(position time.Duration) error {
	if position < 0 {
		return errors.New("video position must be nonnegative")
	}
	return p.control(func() error {
		if duration := p.state().Duration; duration > 0 {
			position = min(position, duration)
		}
		p.player.Send(selector("seekToTime:toleranceBefore:toleranceAfter:"), nativeTime(position), nativeTime(0), nativeTime(0))
		return nil
	})
}

func (p *avPlayer) SetVolume(volume float64) error {
	if !validVolume(volume) {
		return errors.New("video volume must be between 0 and 1")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return ErrClosed
	}
	defer pool()()
	p.volume = volume
	if p.player != 0 {
		p.player.Send(selector("setVolume:"), float32(volume))
	}
	return nil
}

func (p *avPlayer) SetMuted(muted bool) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return ErrClosed
	}
	defer pool()()
	p.muted = muted
	if p.player != 0 {
		p.player.Send(selector("setMuted:"), muted)
	}
	return nil
}

func (p *avPlayer) State() State {
	p.mu.Lock()
	defer p.mu.Unlock()
	defer pool()()
	return p.state()
}

func (p *avPlayer) state() State {
	s := State{Status: Empty, Volume: p.volume, Muted: p.muted}
	if p.closed {
		s.Status = Closed
		return s
	}
	if p.player == 0 {
		return s
	}
	s.Volume = float64(objc.Send[float32](p.player, selector("volume")))
	s.Muted = objc.Send[bool](p.player, selector("isMuted"))
	if p.pixels != nil {
		s.Width, s.Height = p.pixels.Rect.Dx(), p.pixels.Rect.Dy()
	}
	s.Position = objc.Send[cmTime](p.player, selector("currentTime")).duration()
	s.Duration = objc.Send[cmTime](p.item, selector("duration")).duration()
	switch objc.Send[int64](p.item, selector("status")) {
	case 0:
		s.Status = Loading
	case 2:
		s.Status, s.Err = Failed, nativeError(p.item)
	default:
		s.Status = Paused
		if p.playing {
			s.Status = Playing
			if objc.Send[int64](p.player, selector("timeControlStatus")) == 1 {
				s.Status = Buffering
			}
		}
		if s.Duration > 0 && s.Position >= s.Duration-time.Millisecond*10 && objc.Send[float32](p.player, selector("rate")) == 0 {
			s.Status = Ended
		}
	}
	return s
}

func (p *avPlayer) Frame() (Frame, bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return Frame{}, false, ErrClosed
	}
	if p.player == 0 {
		return Frame{}, false, ErrNoSource
	}
	defer pool()()
	state := p.state()
	if err := state.Err; err != nil {
		return Frame{}, false, err
	}
	if state.Status == Loading {
		return Frame{}, false, nil
	}
	if err := p.preparePresentation(); err != nil {
		return Frame{}, false, err
	}
	host := p.api.clockTime(p.api.hostClock())
	t := objc.Send[cmTime](p.output, selector("itemTimeForHostTime:"), float64(host.Value)/float64(host.Timescale))
	if !objc.Send[bool](p.output, selector("hasNewPixelBufferForItemTime:"), t) {
		return Frame{}, false, nil
	}
	var displayTime cmTime
	buffer := objc.Send[uintptr](p.output, selector("copyPixelBufferForItemTime:itemTimeForDisplay:"), t, &displayTime)
	if buffer == 0 {
		return Frame{}, false, nil
	}
	defer p.api.release(buffer)
	if err := p.copyPixels(buffer); err != nil {
		return Frame{}, false, err
	}
	p.sequence++
	return Frame{Pixels: p.pixels, Sequence: p.sequence, Time: displayTime.duration()}, true, nil
}

func (p *avPlayer) copyPixels(buffer uintptr) error {
	w, h, stride := int(p.api.width(buffer)), int(p.api.height(buffer)), int(p.api.stride(buffer))
	if p.api.format(buffer) != bgraFormat || w <= 0 || h <= 0 || w > 8192 || h > 8192 || int64(w)*int64(h) > 8192*4320 || stride < w*4 || stride > 1<<20 {
		return errors.New("native video returned an unsupported pixel buffer")
	}
	if status := p.api.lock(buffer, 1); status != 0 {
		return fmt.Errorf("lock video pixels: %d", status)
	}
	defer p.api.unlock(buffer, 1)
	address := p.api.base(buffer)
	if address == nil {
		return errors.New("native video returned no pixel storage")
	}
	if p.pixels == nil || p.pixels.Rect.Dx() != w || p.pixels.Rect.Dy() != h {
		p.pixels = image.NewRGBA(image.Rect(0, 0, w, h))
	}
	copyBGRA(p.pixels.Pix, unsafe.Slice((*byte)(address), stride*h), w, h, stride)
	return nil
}

func (p *avPlayer) releaseSource() {
	if p.player != 0 {
		p.player.Send(selector("pause"))
		if p.output != 0 {
			p.item.Send(selector("removeOutput:"), p.output)
		}
		p.player.Send(selector("replaceCurrentItemWithPlayerItem:"), objc.ID(0))
		p.player.Send(selector("release"))
		p.output.Send(selector("release"))
		p.item.Send(selector("release"))
	}
	p.player, p.item, p.output = 0, 0, 0
	p.pixels, p.playing = nil, false
	p.presentationReady = false
}

func (p *avPlayer) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.closed {
		defer pool()()
		p.releaseSource()
		p.closed = true
	}
	return nil
}

func (p *avPlayer) PlaybackRate() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.rate
}
func (p *avPlayer) SetPlaybackRate(rate float64) error {
	if !validRate(rate) {
		return errors.New("playback rate must be between 0.25 and 4")
	}
	return p.control(func() error {
		p.rate = rate
		if p.playing {
			p.player.Send(selector("setRate:"), float32(rate))
		}
		return nil
	})
}
