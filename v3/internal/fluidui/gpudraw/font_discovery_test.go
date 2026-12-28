package gpudraw

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
)

func TestFontDiscoveryFailurePersistsAcrossBackends(t *testing.T) {
	if os.Getenv("FLUIDUI_SYSTEM_FONT_TESTS") != "1" {
		t.Skip("set FLUIDUI_SYSTEM_FONT_TESTS=1 to verify installed font discovery")
	}
	const child = "FLUIDUI_FONT_DISCOVERY_FAILURE_CHILD"
	if os.Getenv(child) == "1" {
		assertFontDiscoveryFailurePersists(t)
		return
	}
	// Discovery is process-global. A child isolates this failure from other
	// opt-in system-font tests without resetting dependency globals.
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, binary, "-test.run=^TestFontDiscoveryFailurePersistsAcrossBackends$", "-test.v")
	command.Env = append(os.Environ(), child+"=1")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("fresh-process discovery regression: %v\n%s", err, output)
	}
	t.Logf("%s", output)
}

func assertFontDiscoveryFailurePersists(t *testing.T) {
	t.Helper()
	blocked := filepath.Join(t.TempDir(), "regular-file")
	if err := os.WriteFile(blocked, []byte("not a directory"), 0o600); err != nil {
		t.Fatal(err)
	}
	valid := t.TempDir()
	options := fallbackTestOptions()
	options.FallbackFonts = options.FallbackFonts[:1] // deterministic Arabic fixture
	options.SystemFonts = true
	var first error
	for _, directory := range []string{filepath.Join(blocked, "child"), valid} {
		options.FontCacheDir = directory
		f, err := newFontCacheWithOptions(options)
		if err != nil {
			t.Fatalf("optional discovery prevented font construction: %v", err)
		}
		t.Cleanup(f.close)
		diagnostic := (&Backend{text: f}).FontFallbackError()
		if first == nil {
			if diagnostic == nil || !strings.Contains(diagnostic.Error(), "updating cache") || !strings.Contains(diagnostic.Error(), blocked) {
				t.Fatalf("first call did not reach the intended cache-write failure: %v", diagnostic)
			}
			first = diagnostic
		} else if diagnostic == nil || diagnostic.Error() != first.Error() || !errors.Is(diagnostic, errors.Unwrap(first)) {
			t.Errorf("second backend lost the first discovery cause: got %v, want %v", diagnostic, first)
		}
		assertExplicitFontsAfterDiscoveryFailure(t, f)
		if got := (&Backend{text: f}).FontFallbackError(); got != diagnostic {
			t.Errorf("shaping changed the discovery diagnostic: %v", got)
		}
	}
	entries, err := os.ReadDir(valid)
	if err != nil || len(entries) != 0 {
		t.Fatalf("later cache directory was touched by a discovery retry: entries=%v error=%v", entries, err)
	}
}

func assertExplicitFontsAfterDiscoveryFailure(t *testing.T, f *fontCache) {
	t.Helper()
	face := f.textFace(20, 20, 400)
	const latin = "Wails in motion"
	compareGlyphLayout(t, text.AppendLazyGlyphs(nil, latin, face, nil),
		text.AppendLazyGlyphs(nil, latin, f.face(20, 20, 400), nil))
	const arabic = "مرحبا"
	if got := f.fallback.resolve([]rune(arabic), f.source, "", 400); got != f.fallback.explicit[0] {
		t.Fatal("failed system discovery displaced the explicit Arabic font")
	}
	glyphs := text.AppendLazyGlyphs(nil, arabic, face, nil)
	if width, _ := text.Measure(arabic, face, 26); width <= 0 || len(glyphs) == 0 {
		t.Fatal("explicit Arabic fallback did not shape after discovery failure")
	}
	for _, glyph := range glyphs {
		if glyph.GID == 0 {
			t.Fatal("explicit Arabic fallback produced a missing glyph")
		}
	}
	if len(f.seen) != 0 {
		t.Fatal("discovery regression allocated GPU glyph textures")
	}
}
