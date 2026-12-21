// Package media separates native playback from UI and GPU presentation.
package media

import (
	"errors"
	"fmt"
	"image"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

var (
	ErrUnsupported = errors.New("native video playback is unavailable on this platform")
	ErrClosed      = errors.New("video player is closed")
	ErrNoSource    = errors.New("video player has no source")
)

type Status string

const (
	Empty     Status = "empty"
	Loading   Status = "loading"
	Paused    Status = "paused"
	Playing   Status = "playing"
	Buffering Status = "buffering"
	Ended     Status = "ended"
	Failed    Status = "failed"
	Closed    Status = "closed"
)

// State is a point-in-time playback snapshot. Duration is zero while unknown,
// including live streams. Err is non-nil for a native load/decode failure.
type State struct {
	Status             Status
	Position, Duration time.Duration
	Volume             float64
	Muted              bool
	Width, Height      int
	Err                error
}

// Frame contains packed, premultiplied RGBA pixels in top-left row order.
// Pixels are borrowed until the next successful changed Frame, Load, or Close
// call on the source. Unchanged/error results preserve the previous pixels.
// Sequence increases for each new frame, including after source replacement.
// A presenter must upload/copy pixels synchronously; it must not retain them.
type Frame struct {
	Pixels   *image.RGBA
	Sequence uint64
	Time     time.Duration
}

// Validate rejects malformed frames before a presenter reaches native/GPU APIs.
func (f Frame) Validate() error {
	if f.Pixels == nil {
		return errors.New("video frame has no pixels")
	}
	w, h := f.Pixels.Rect.Dx(), f.Pixels.Rect.Dy()
	if w <= 0 || h <= 0 || w > 8192 || h > 8192 || int64(w)*int64(h) > 8192*4320 {
		return fmt.Errorf("invalid video frame dimensions %dx%d", w, h)
	}
	if f.Pixels.Rect.Min != (image.Point{}) || f.Pixels.Stride != w*4 || len(f.Pixels.Pix) != w*h*4 {
		return errors.New("video frame requires tightly packed RGBA pixels with zero origin")
	}
	return nil
}

// FrameSource has one consumer. Frame returns changed=false when the retained
// image is still current. Serialize Frame with uploading that borrowed image.
type FrameSource interface {
	Frame() (frame Frame, changed bool, err error)
}

// Player supplies native audio/video timing and controls. It owns no window.
// Load supports a local path or file/http/https URL. A YouTube address plays
// through yt-dlp, which must be on PATH: Load waits while it finds the video's
// stream, a few seconds, so call it off the UI goroutine where that matters.
// Implementations may reject unavailable codecs through State.Err after
// asynchronous loading.
type Player interface {
	FrameSource
	Load(source string) error
	Play() error
	Pause() error
	Seek(position time.Duration) error
	SetVolume(volume float64) error
	SetMuted(muted bool) error
	State() State
	Close() error
}

// Open creates the platform player and starts loading without autoplay.
// The caller owns a successful result and must Close it. Failed loads are cleaned up.
func Open(source string) (Player, error) {
	p, err := NewPlayer()
	if err != nil {
		return nil, err
	}
	if err := p.Load(source); err != nil {
		p.Close()
		return nil, err
	}
	return p, nil
}

func sourceURL(source string) (string, error) {
	if strings.TrimSpace(source) == "" || strings.ContainsRune(source, 0) {
		return "", errors.New("video source must be a nonempty path or URL")
	}
	u, err := url.Parse(source)
	if err != nil {
		return "", fmt.Errorf("video source: %w", err)
	}
	if u.Scheme == "http" || u.Scheme == "https" {
		if u.Host == "" {
			return "", errors.New("video URL requires a host")
		}
		if isYouTube(u) {
			return resolveYouTube(u.String())
		}
		return u.String(), nil
	}
	path := source
	if u.Scheme == "file" {
		if u.Host != "" && u.Host != "localhost" {
			return "", errors.New("video file URL must be local")
		}
		path = filepath.FromSlash(u.Path)
		if runtime.GOOS == "windows" && strings.HasPrefix(u.Path, "/") && hasDriveLetter(u.Path[1:]) {
			// file:///C:/clip.mp4 carries its drive after the slash.
			path = filepath.FromSlash(u.Path[1:])
		}
	} else if u.Scheme != "" && !(runtime.GOOS == "windows" && hasDriveLetter(source)) {
		// On Windows "C:\clip.mp4" parses as a URL with scheme "c", but is a path.
		return "", fmt.Errorf("unsupported video URL scheme %q", u.Scheme)
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("video source: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("video source must be a regular file")
	}
	return fileURL(filepath.ToSlash(path)), nil
}

// fileURL turns a slash-separated absolute path into a file URL. A path with a
// drive letter ("C:/clip.mp4") gets the slash that URLs put before it.
func fileURL(slashPath string) string {
	if !strings.HasPrefix(slashPath, "/") {
		slashPath = "/" + slashPath
	}
	return (&url.URL{Scheme: "file", Path: slashPath}).String()
}

// hasDriveLetter reports whether s starts with a Windows drive such as "C:".
func hasDriveLetter(s string) bool {
	return len(s) >= 2 && s[1] == ':' && (s[0] >= 'a' && s[0] <= 'z' || s[0] >= 'A' && s[0] <= 'Z')
}

func validVolume(volume float64) bool {
	return !math.IsNaN(volume) && !math.IsInf(volume, 0) && volume >= 0 && volume <= 1
}
