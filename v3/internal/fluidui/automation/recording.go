package automation

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"sync"
)

const (
	recordingHeaderSize = 224
	recordingMaxBytes   = 512 << 20
	recordingMaxFrames  = 18000
	recordingMaxJPEG    = 32 << 20
)

// Recording writes a fixed-rate, silent MJPEG AVI video using only Go's standard
// library. Frames are encoded one at a time; the video is never held in memory.
// Close must succeed before the file is offered to a viewer. Methods are safe to
// call concurrently, although the caller must not mutate an image during encoding.
type Recording struct {
	mu                 sync.Mutex
	file               *os.File
	width, height, fps int
	index              []recordingFrame
	end                int64
	maxFrame           uint32
	buffer             bytes.Buffer
	closed             bool
	err                error
}

type recordingFrame struct {
	offset, size uint32
}

// NewRecording creates a new file without overwriting an existing path. It accepts
// 1–60 frames per second, dimensions up to 8192, and at most 16 million pixels.
// Recordings are bounded to 512 MiB and 18,000 frames, including index overhead.
// AVI/MJPEG is portable and needs neither a native bridge nor an installed encoder.
func NewRecording(path string, width, height, fps int) (*Recording, error) {
	if width < 1 || height < 1 || width > 8192 || height > 8192 || int64(width)*int64(height) > 16_000_000 {
		return nil, errors.New("recording dimensions must be positive, at most 8192 per side and 16 million pixels")
	}
	if fps < 1 || fps > 60 {
		return nil, errors.New("recording frame rate must be between 1 and 60")
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, err
	}
	r := &Recording{file: f, width: width, height: height, fps: fps, end: recordingHeaderSize}
	if _, err := f.Write(r.header(0, recordingHeaderSize)); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return nil, err
	}
	return r, nil
}

// WriteFrame appends one frame. Its bounds may start anywhere, but its dimensions
// must match the video. Rejected dimensions or limits leave prior frames usable.
// Each accepted frame lasts exactly 1/fps seconds, so callers control pacing.
func (r *Recording) WriteFrame(frame image.Image) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return errors.New("recording is closed")
	}
	if r.err != nil {
		return r.err
	}
	if frame == nil || frame.Bounds().Dx() != r.width || frame.Bounds().Dy() != r.height {
		return fmt.Errorf("recording frame must be %dx%d", r.width, r.height)
	}
	if len(r.index) >= recordingMaxFrames {
		return errors.New("recording reached the 18000 frame limit")
	}
	r.buffer.Reset()
	r.buffer.WriteString("00dc\x00\x00\x00\x00")
	if err := jpeg.Encode(recordingJPEGWriter{&r.buffer}, frame, &jpeg.Options{Quality: 90}); err != nil {
		return fmt.Errorf("encode recording frame: %w", err)
	}
	size := uint32(r.buffer.Len() - 8)
	binary.LittleEndian.PutUint32(r.buffer.Bytes()[4:8], size)
	if size&1 != 0 {
		r.buffer.WriteByte(0) // RIFF chunks are padded to an even byte boundary.
	}
	return r.appendFrame(size)
}

// repeatFrame fills a missing capture slot with the last encoded JPEG. This
// preserves video timing without re-encoding unchanged pixels on the CPU.
func (r *Recording) repeatFrame() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed || len(r.index) == 0 {
		return errors.New("recording has no active frame to repeat")
	}
	return r.appendFrame(r.index[len(r.index)-1].size)
}

func (r *Recording) appendFrame(size uint32) error {
	if r.err != nil {
		return r.err
	}
	if len(r.index) >= recordingMaxFrames {
		return errors.New("recording reached the 18000 frame limit")
	}
	next := r.end + int64(r.buffer.Len())
	if next+8+int64(len(r.index)+1)*16 > recordingMaxBytes {
		return errors.New("recording reached the 512 MiB file limit")
	}
	if _, err := r.file.Write(r.buffer.Bytes()); err != nil {
		r.err = err
		return err
	}
	// idx1 offsets are relative to the movi FOURCC, before the first frame.
	r.index = append(r.index, recordingFrame{offset: uint32(r.end - (recordingHeaderSize - 4)), size: size})
	r.end = next
	r.maxFrame = max(r.maxFrame, size)
	return nil
}

// Frames returns the number of successfully written frames.
func (r *Recording) Frames() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.index)
}

// Close finalizes the seek index and headers, then closes the file. It is
// idempotent and reports any earlier file write failure. Empty recordings return
// an error because they do not contain a playable video.
func (r *Recording) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return r.err
	}
	r.closed = true
	if r.err == nil {
		r.err = r.finalize()
	}
	r.err = errors.Join(r.err, r.file.Close())
	r.buffer = bytes.Buffer{}
	return r.err
}

func (r *Recording) finalize() error {
	if len(r.index) == 0 {
		return errors.New("recording has no frames")
	}
	index := make([]byte, 8+16*len(r.index))
	copy(index, "idx1")
	binary.LittleEndian.PutUint32(index[4:], uint32(len(index)-8))
	for i, frame := range r.index {
		entry := index[8+16*i : 8+16*(i+1)]
		copy(entry, "00dc")
		binary.LittleEndian.PutUint32(entry[4:], 0x10) // AVIIF_KEYFRAME
		binary.LittleEndian.PutUint32(entry[8:], frame.offset)
		binary.LittleEndian.PutUint32(entry[12:], frame.size)
	}
	if _, err := r.file.Write(index); err != nil {
		return err
	}
	moviBytes := uint32(r.end - recordingHeaderSize)
	_, err := r.file.WriteAt(r.header(moviBytes, r.end+int64(len(index))), 0)
	return err
}

// header follows the AVI 1.0 RIFF layout, containing a single MJPG video stream.
// https://learn.microsoft.com/en-us/windows/win32/directshow/avi-riff-file-reference
func (r *Recording) header(moviBytes uint32, fileBytes int64) []byte {
	b := make([]byte, 0, recordingHeaderSize)
	fourcc := func(s string) { b = append(b, s...) }
	words := func(values ...uint32) {
		for _, value := range values {
			b = binary.LittleEndian.AppendUint32(b, value)
		}
	}
	fourcc("RIFF")
	words(uint32(fileBytes - 8))
	fourcc("AVI LIST")
	words(192)
	fourcc("hdrlavih")
	words(56, uint32((1_000_000+r.fps/2)/r.fps), r.maxFrame*uint32(r.fps), 0, 0x10,
		uint32(len(r.index)), 0, 1, r.maxFrame, uint32(r.width), uint32(r.height), 0, 0, 0, 0)
	fourcc("LIST")
	words(116)
	fourcc("strlstrh")
	words(56)
	fourcc("vidsMJPG")
	words(0, 0, 0, 1, uint32(r.fps), 0, uint32(len(r.index)), r.maxFrame, 0xffffffff, 0)
	// rcFrame contains four signed 16-bit coordinates, packed in two DWORDs.
	words(0, uint32(r.width)|uint32(r.height)<<16)
	fourcc("strf")
	words(40, 40, uint32(r.width), uint32(r.height), 1|24<<16)
	fourcc("MJPG")
	words(uint32(r.width*r.height*3), 0, 0, 0, 0)
	fourcc("LIST")
	words(4 + moviBytes)
	fourcc("movi")
	return b
}

// Bound the compressed buffer as well as the final output file.
type recordingJPEGWriter struct{ buffer *bytes.Buffer }

func (w recordingJPEGWriter) Write(p []byte) (int, error) {
	if len(p) > recordingMaxJPEG-(w.buffer.Len()-8) {
		return 0, errors.New("encoded recording frame exceeds 32 MiB")
	}
	return w.buffer.Write(p)
}
