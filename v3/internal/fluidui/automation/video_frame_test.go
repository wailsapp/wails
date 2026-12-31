package automation

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/draw"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestNormalizeVideoFrame(t *testing.T) {
	for _, test := range []struct {
		name string
		in   image.Rectangle
		fit  image.Rectangle
	}{
		{"same size", image.Rect(5, 7, 69, 55), image.Rect(0, 0, 64, 48)},
		{"wide", image.Rect(0, 0, 128, 32), image.Rect(0, 16, 64, 32)},
		{"tall", image.Rect(3, 5, 19, 101), image.Rect(28, 0, 36, 48)},
		{"same aspect", image.Rect(0, 0, 128, 96), image.Rect(0, 0, 64, 48)},
	} {
		t.Run(test.name, func(t *testing.T) {
			frame := image.NewRGBA(test.in)
			draw.Draw(frame, frame.Bounds(), image.NewUniform(color.RGBA{R: 255, A: 255}), image.Point{}, draw.Src)
			got := normalizeVideoFrame(frame, 64, 48)
			if got.Bounds().Size() != image.Pt(64, 48) {
				t.Fatalf("unexpected output bounds %v", got.Bounds())
			}
			if test.name == "same size" && got != frame {
				t.Fatal("same-sized frame should pass through without a copy")
			}
			for y := range 48 {
				for x := range 64 {
					want := color.RGBA{A: 255}
					if image.Pt(x, y).In(test.fit) {
						want.R = 255
					}
					c := color.RGBAModel.Convert(got.At(x+got.Bounds().Min.X, y+got.Bounds().Min.Y))
					if c != want {
						t.Fatalf("pixel (%d,%d) = %v, want %v", x, y, c, want)
					}
				}
			}
		})
	}
}

func TestRecordingResizedFramesDecode(t *testing.T) {
	decoder, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not installed")
	}
	path := filepath.Join(t.TempDir(), "resized.avi")
	r, err := NewRecording(path, 64, 48, 10)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Close() })
	for _, size := range []image.Point{{X: 64, Y: 48}, {X: 128, Y: 32}, {X: 16, Y: 96}} {
		frame := image.NewRGBA(image.Rectangle{Max: size})
		draw.Draw(frame, frame.Bounds(), image.NewUniform(color.RGBA{R: 255, A: 255}), image.Point{}, draw.Src)
		if err := r.WriteFrame(normalizeVideoFrame(frame, 64, 48)); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, decoder, "-v", "error", "-i", path, "-f", "rawvideo", "-pix_fmt", "rgb24", "-")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	pixels, err := cmd.Output()
	if err != nil {
		t.Fatalf("ffmpeg decode: %v\n%s", err, stderr.String())
	}
	if len(pixels) != 64*48*3*3 {
		t.Fatalf("decoded %d bytes, want 27648", len(pixels))
	}
	for i := range 3 {
		center := pixels[(i*64*48+24*64+32)*3:][:3]
		if center[0] < 240 || center[1] > 15 || center[2] > 15 {
			t.Fatalf("frame %d lost content after resize: %v", i, center)
		}
		if i != 0 {
			corner := pixels[i*64*48*3:][:3]
			if corner[0] > 15 || corner[1] > 15 || corner[2] > 15 {
				t.Fatalf("frame %d lost letterboxing: %v", i, corner)
			}
		}
	}
}
