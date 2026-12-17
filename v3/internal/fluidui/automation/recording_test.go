package automation

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func writeTestRecording(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "capture.avi")
	r, err := NewRecording(path, 32, 24, 10)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Close() })
	for _, c := range []color.RGBA{{R: 255, A: 255}, {G: 255, A: 255}, {B: 255, A: 255}} {
		// An image whose origin is not (0, 0) remains a valid input.
		frame := image.NewRGBA(image.Rect(5, 7, 37, 31))
		draw.Draw(frame, frame.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
		if err := r.WriteFrame(frame); err != nil {
			t.Fatal(err)
		}
	}
	if r.Frames() != 3 {
		t.Fatalf("wrote %d frames, want 3", r.Frames())
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatalf("second close: %v", err)
	}
	if err := r.WriteFrame(image.NewRGBA(image.Rect(0, 0, 32, 24))); err == nil {
		t.Fatal("write after close succeeded")
	}
	return path
}

func TestRecordingAVI(t *testing.T) {
	path := writeTestRecording(t)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data[:4]) != "RIFF" || string(data[8:12]) != "AVI " || int(binary.LittleEndian.Uint32(data[4:8])) != len(data)-8 {
		t.Fatal("invalid RIFF header or file size")
	}
	for offset, want := range map[int]uint32{32: 100000, 48: 3, 56: 1, 64: 32, 68: 24, 128: 1, 132: 10, 140: 3} {
		if got := binary.LittleEndian.Uint32(data[offset:]); got != want {
			t.Errorf("AVI header offset %d = %d, want %d", offset, got, want)
		}
	}
	movi := bytes.Index(data, []byte("movi"))
	if movi < 4 {
		t.Fatal("missing movi list")
	}
	indexOffset := movi + int(binary.LittleEndian.Uint32(data[movi-4:]))
	if string(data[indexOffset:indexOffset+4]) != "idx1" {
		t.Fatal("missing seek index")
	}
	if got := binary.LittleEndian.Uint32(data[indexOffset+4:]); got != 3*16 {
		t.Fatalf("index size = %d, want 48", got)
	}
	for i := range 3 {
		entry := data[indexOffset+8+16*i : indexOffset+8+16*(i+1)]
		checkRecordingFrame(t, data, entry, movi, i)
	}
}

func checkRecordingFrame(t *testing.T, data, entry []byte, movi, i int) {
	t.Helper()
	if string(entry[:4]) != "00dc" || binary.LittleEndian.Uint32(entry[4:]) != 0x10 {
		t.Fatalf("invalid index entry %d", i)
	}
	offset := movi + int(binary.LittleEndian.Uint32(entry[8:]))
	size := int(binary.LittleEndian.Uint32(entry[12:]))
	if string(data[offset:offset+4]) != "00dc" || int(binary.LittleEndian.Uint32(data[offset+4:])) != size {
		t.Fatalf("index entry %d points outside its frame", i)
	}
	frame, err := jpeg.Decode(bytes.NewReader(data[offset+8 : offset+8+size]))
	if err != nil {
		t.Fatal(err)
	}
	if frame.Bounds().Dx() != 32 || frame.Bounds().Dy() != 24 {
		t.Fatalf("frame %d has wrong dimensions: %v", i, frame.Bounds())
	}
	r, g, b, _ := frame.At(16, 12).RGBA()
	channels := []uint32{r, g, b}
	if channels[i] < 60000 || channels[(i+1)%3] > 5000 || channels[(i+2)%3] > 5000 {
		t.Fatalf("frame %d has wrong colour: %v", i, channels)
	}
}

func TestRecordingRejectsInvalidInput(t *testing.T) {
	for _, args := range [][3]int{{0, 1, 30}, {1, -1, 30}, {8193, 1, 30}, {5000, 5000, 30}, {1, 1, 0}, {1, 1, 61}} {
		path := filepath.Join(t.TempDir(), "invalid.avi")
		if r, err := NewRecording(path, args[0], args[1], args[2]); err == nil {
			_ = r.Close()
			t.Errorf("accepted dimensions/fps %v", args)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("invalid arguments created a file: %v", args)
		}
	}
	path := filepath.Join(t.TempDir(), "existing.avi")
	if err := os.WriteFile(path, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if r, err := NewRecording(path, 32, 24, 10); err == nil {
		_ = r.Close()
		t.Fatal("overwrote an existing path")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "keep" {
		t.Fatal("existing file was changed")
	}
}

func TestRecordingDimensionMismatchDoesNotSpoilVideo(t *testing.T) {
	path := filepath.Join(t.TempDir(), "capture.avi")
	r, err := NewRecording(path, 32, 24, 10)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Close() })
	if err := r.WriteFrame(nil); err == nil {
		t.Fatal("accepted a nil image")
	}
	if err := r.WriteFrame(image.NewRGBA(image.Rect(0, 0, 31, 24))); err == nil {
		t.Fatal("accepted a mismatched frame")
	}
	if r.Frames() != 0 {
		t.Fatal("rejected frame counted")
	}
	if err := r.WriteFrame(image.NewRGBA(image.Rect(0, 0, 32, 24))); err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRecordingEmpty(t *testing.T) {
	r, err := NewRecording(filepath.Join(t.TempDir(), "empty.avi"), 32, 24, 10)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err == nil {
		t.Fatal("empty recording should not report a playable result")
	}
}

func TestRecordingFFmpeg(t *testing.T) {
	probe, err := exec.LookPath("ffprobe")
	if err != nil {
		t.Skip("ffprobe not installed")
	}
	path := writeTestRecording(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, probe, "-v", "error", "-count_frames", "-show_entries",
		"stream=codec_name,width,height,avg_frame_rate,nb_read_frames", "-of", "json", path).CombinedOutput()
	if err != nil {
		t.Fatalf("ffprobe: %v\n%s", err, output)
	}
	var result struct {
		Streams []struct {
			Codec  string `json:"codec_name"`
			Width  int    `json:"width"`
			Height int    `json:"height"`
			Rate   string `json:"avg_frame_rate"`
			Frames string `json:"nb_read_frames"`
		} `json:"streams"`
	}
	if err := json.Unmarshal(output, &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Streams) != 1 {
		t.Fatalf("expected one stream: %s", output)
	}
	s := result.Streams[0]
	if s.Codec != "mjpeg" || s.Width != 32 || s.Height != 24 || s.Rate != "10/1" || s.Frames != "3" {
		t.Fatalf("incorrect video properties: %s", output)
	}
	decoder, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Log("ffprobe verified video; ffmpeg not installed for pixel decoding")
		return
	}
	pixels, err := exec.CommandContext(ctx, decoder, "-v", "error", "-i", path, "-f", "rawvideo", "-pix_fmt", "rgb24", "-").Output()
	if err != nil {
		t.Fatalf("ffmpeg decode: %v", err)
	}
	if len(pixels) != 32*24*3*3 {
		t.Fatalf("decoded %d bytes, want 6912", len(pixels))
	}
	for i := range 3 {
		pixel := pixels[i*32*24*3 : i*32*24*3+3]
		if pixel[i] < 240 || pixel[(i+1)%3] > 15 || pixel[(i+2)%3] > 15 {
			t.Fatalf("decoded frame %d has wrong colour: %v", i, pixel)
		}
	}
}
