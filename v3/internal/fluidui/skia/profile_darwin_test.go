//go:build darwin

package skia

import (
	"bytes"
	"image/color"
	"os"
	"strings"
	"testing"
)

const profileFont = "../../assets/Inter.ttf"

func paintProfileText(t *testing.T, s *Surface) []byte {
	t.Helper()
	if err := s.FontReady(profileFont); err != nil {
		t.Fatal(err)
	}
	s.Clear(0xffffffff)
	s.Text(Box{X: 5, Y: 0, W: 170, H: 40}, "Inter", profileFont, "TypeScript", 14, 400, 0xff000000, false)
	return s.Image().Pix
}

func TestMacOSProfileUsesGrayscaleVariableFont(t *testing.T) {
	s := profileTestSurface(t, 180, 40, ChromiumMacOS)
	pixels := paintProfileText(t, s)
	ink := 0
	for i := 0; i < len(pixels); i += 4 {
		if pixels[i] != pixels[i+1] || pixels[i+1] != pixels[i+2] {
			t.Fatal("macOS profile produced coloured text fringes")
		}
		if pixels[i] < 255 {
			ink++
		}
	}
	if ink == 0 {
		t.Fatal("macOS profile produced no glyphs")
	}
	regular, _ := s.MeasureText("Inter", profileFont, "Account", 14, 400)
	bold, _ := s.MeasureText("Inter", profileFont, "Account", 14, 600)
	if regular <= 0 || bold <= regular {
		t.Fatalf("CoreText variable weight axes were lost: regular=%g bold=%g", regular, bold)
	}
}

func TestMacOSProfileKeepsLinuxSurfaceAndCachesIndependent(t *testing.T) {
	linux := profileTestSurface(t, 180, 40, ChromiumLinux)
	want := paintProfileText(t, linux)
	mac := profileTestSurface(t, 180, 40, ChromiumMacOS)
	if bytes.Equal(want, paintProfileText(t, mac)) {
		t.Fatal("Linux and macOS profiles unexpectedly share raster behaviour")
	}
	mac.Close()
	if !bytes.Equal(want, paintProfileText(t, linux)) {
		t.Fatal("using and closing the macOS profile changed Linux rendering")
	}
}

func TestMacOSProfileSurvivesSiblingAndPreservesPixelChannels(t *testing.T) {
	s := profileTestSurface(t, 180, 40, ChromiumMacOS)
	layer, err := s.NewSibling(180, 40)
	if err != nil {
		t.Fatal(err)
	}
	defer layer.Close()
	if layer.Profile() != ChromiumMacOS || !bytes.Equal(paintProfileText(t, s), paintProfileText(t, layer)) {
		t.Fatal("sibling changed the selected font or raster profile")
	}
	s.Clear(0xffe70843)
	if got := s.Image().RGBAAt(0, 0); got != (color.RGBA{231, 8, 67, 255}) {
		t.Fatalf("macOS surface swapped pixel channels: %v", got)
	}
}

func TestMacOSProfileRejectsLegacyBridge(t *testing.T) {
	const library = "../../native/skia/libskia.so"
	if _, err := os.Stat(library); os.IsNotExist(err) {
		t.Skip("legacy bridge is optional")
	}
	s, err := NewWithProfile(library, 16, 16, ChromiumMacOS)
	if s != nil {
		s.Close()
		t.Fatal("unsupported profile silently used the legacy bridge")
	}
	if err == nil || !strings.Contains(err.Error(), "chromium-macos requires") {
		t.Fatalf("missing actionable unsupported-profile error: %v", err)
	}
}
