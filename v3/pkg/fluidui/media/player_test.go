package media

import (
	"image"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestVideoSourceValidation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "local clip.mp4")
	if err := os.WriteFile(path, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	uri, err := sourceURL(path)
	if err != nil {
		t.Fatal(err)
	}
	want := (&url.URL{Scheme: "file", Path: path}).String()
	if uri != want {
		t.Fatalf("escaped local URL = %q, want %q", uri, want)
	}
	for _, source := range []string{want, "https://example.com/a.mp4?q=a%20b", "http://localhost/video"} {
		if _, err := sourceURL(source); err != nil {
			t.Fatalf("valid source %q: %v", source, err)
		}
	}
	for _, source := range []string{"", "\x00", "https:///video", "ftp://example.com/a", "file://remote/clip.mp4", filepath.Dir(path), path + "missing"} {
		if _, err := sourceURL(source); err == nil {
			t.Fatalf("accepted invalid source %q", source)
		}
	}
}

func TestFrameValidationRejectsUnsafeLayouts(t *testing.T) {
	valid := Frame{Pixels: image.NewRGBA(image.Rect(0, 0, 3, 2))}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, pixels := range []*image.RGBA{
		nil,
		image.NewRGBA(image.Rect(2, 2, 4, 4)),
		{Rect: image.Rect(0, 0, 3, 2), Stride: 16, Pix: make([]byte, 32)},
		{Rect: image.Rect(0, 0, 3, 2), Stride: 12, Pix: make([]byte, 23)},
		{Rect: image.Rect(0, 0, 16384, 2)},
	} {
		if err := (Frame{Pixels: pixels}).Validate(); err == nil {
			t.Fatalf("accepted invalid frame %+v", pixels)
		}
	}
}

func TestCopyBGRAReordersChannelsAndIgnoresPadding(t *testing.T) {
	source := []byte{1, 2, 3, 255, 4, 5, 6, 128, 99, 99, 99, 99, 7, 8, 9, 10, 11, 12, 13, 14, 88, 88, 88, 88}
	dst := make([]byte, 16)
	copyBGRA(dst, source, 2, 2, 12)
	want := []byte{3, 2, 1, 255, 6, 5, 4, 128, 9, 8, 7, 10, 13, 12, 11, 14}
	if !reflect.DeepEqual(dst, want) {
		t.Fatalf("RGBA=%v", dst)
	}
}

func TestVolumeValidation(t *testing.T) {
	for _, volume := range []float64{0, .25, 1} {
		if !validVolume(volume) {
			t.Fatalf("rejected %v", volume)
		}
	}
	for _, volume := range []float64{-1, 1.1, math.NaN(), math.Inf(1)} {
		if validVolume(volume) {
			t.Fatalf("accepted %v", volume)
		}
	}
}

func TestPremultiplyVideoRGBA(t *testing.T) {
	pixels := []byte{200, 100, 50, 128, 255, 200, 100, 0, 80, 90, 100, 255}
	premultiplyVideoRGBA(pixels)
	want := []byte{100, 50, 25, 128, 0, 0, 0, 0, 80, 90, 100, 255}
	for i, v := range want {
		if pixels[i] != v {
			t.Fatalf("channel %d: got %d want %d", i, pixels[i], v)
		}
	}
}
