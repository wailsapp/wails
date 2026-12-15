//go:build linux || darwin || windows

package skia

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestUnknownProfileIsRejectedBeforeLoadingLibrary(t *testing.T) {
	s, err := NewWithProfile("missing-library", 16, 16, "unknown")
	if s != nil || err == nil || !strings.Contains(err.Error(), "unknown Skia profile") {
		t.Fatalf("unknown profile did not report its validation error: surface=%v error=%v", s, err)
	}
}

func TestUnavailablePlatformProfileIsRejectedBeforeLoadingLibrary(t *testing.T) {
	profile := ChromiumWindows
	if runtime.GOOS == "windows" {
		profile = ChromiumLinux
	}
	s, err := NewWithProfile("missing-library", 16, 16, profile)
	if s != nil || err == nil || !strings.Contains(err.Error(), string(profile)+" requires") {
		t.Fatalf("unavailable profile did not report its platform requirement: surface=%v error=%v", s, err)
	}
}

func TestPinnedNativePixelsAndClose(t *testing.T) {
	library, err := filepath.Abs(filepath.Join("../../native/skia/chromium", LibraryName))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(library); os.IsNotExist(err) {
		t.Skip("build the local Skia library with scripts/build-fontations.py")
	} else if err != nil {
		t.Fatal(err)
	}
	s, err := New(library, 32, 32)
	if err != nil {
		t.Fatal(err)
	}
	s.Clear(0xffffffff)
	s.RoundedRect(4, 4, 24, 24, 4, 0xff171717)
	img := s.Image()
	s.Close()
	s.Close()
	if p := img.RGBAAt(16, 16); p.R != 23 || p.G != 23 || p.B != 23 || p.A != 255 {
		t.Fatalf("Skia fill: %v", p)
	}
	if p := img.RGBAAt(0, 0); p.R != 255 || p.A != 255 {
		t.Fatalf("Skia clear: %v", p)
	}
}

func TestShapedTextProducesPixels(t *testing.T) {
	library, _ := filepath.Abs(filepath.Join("../../native/skia/chromium", LibraryName))
	if _, err := os.Stat(library); os.IsNotExist(err) {
		t.Skip("local Skia library unavailable")
	}
	s, err := New(library, 200, 40)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	file, _ := filepath.Abs("../../assets/Inter.ttf")
	if err = s.FontReady(file); err != nil {
		t.Fatal(err)
	}
	w, h := s.MeasureText("Inter", file, "Hello", 14, 500)
	if w <= 0 || h <= 0 {
		t.Fatalf("invalid shaped text measurement: %g x %g", w, h)
	}
	s.Clear(0xffffffff)
	s.Text(Box{X: 0, Y: 0, W: 200, H: 40}, "Inter", file, "Hello", 14, 500, 0xff000000, false)
	changed := 0
	for _, v := range s.Image().Pix {
		if v != 255 {
			changed++
		}
	}
	if changed == 0 {
		t.Fatal("shaped text produced no pixels")
	}
}
