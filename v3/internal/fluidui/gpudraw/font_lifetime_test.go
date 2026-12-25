package gpudraw

import (
	"context"
	"errors"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/glyphmask"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/fontscan"
)

func TestFontCacheClearAfterAtomicReplacement(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("mapped files may be locked on Windows")
	}
	path := filepath.Join(t.TempDir(), "face.ttf")
	var cache FontCache
	stamp := time.Unix(1700000000, 0)
	// Keep size and timestamp identical across the two different files.
	regular, bold := assets.IoskeleyMonoTermRegular, assets.IoskeleyMonoTermSemiBold
	for i, data := range [][]byte{regular, bold} {
		tmp := path + ".new"
		padded := make([]byte, max(len(regular), len(bold)))
		copy(padded, data)
		if err := os.WriteFile(tmp, padded, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(tmp, stamp, stamp); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(tmp, path); err != nil {
			t.Fatal(err)
		}
		cache.Clear()
		f, err := cache.load(FontFile{Path: path}, 0)
		if err != nil {
			t.Fatal(err)
		}
		if got, want := int(f.Describe().Aspect.Weight), 400+200*i; got != want {
			t.Fatalf("after Clear got weight %d, want %d", got, want)
		}
	}
}

// Keep the process-wide font index and the Go pin finalizer isolated from other tests.
func runFontLifetimeChild(t *testing.T, mode, dir string) {
	t.Helper()
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "-test.run=^"+t.Name()+"$", "-test.v")
	cmd.Env = append(os.Environ(), "FLUIDUI_FONT_LIFETIME_CHILD="+mode, "FLUIDUI_FONT_LIFETIME_DIR="+dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%s", mode, err, out)
	}
}

func TestFirstWindowKeepsPrepopulatedFontCacheDir(t *testing.T) {
	if os.Getenv("FLUIDUI_SYSTEM_FONT_TESTS") != "1" {
		t.Skip("requires installed system fonts")
	}
	dir := os.Getenv("FLUIDUI_FONT_LIFETIME_DIR")
	switch os.Getenv("FLUIDUI_FONT_LIFETIME_CHILD") {
	case "populate":
		if _, err := fontscan.SystemFonts(log.New(io.Discard, "", 0), dir); err != nil {
			t.Fatal(err)
		}
		return
	case "discover":
	default:
		dir = t.TempDir()
		runFontLifetimeChild(t, "populate", dir)
		runFontLifetimeChild(t, "discover", dir)
		return
	}
	blocked := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocked, nil, 0600); err != nil {
		t.Fatal(err)
	}
	open := func(path string) *Backend {
		f, err := newFontCacheWithOptions(Options{SystemFonts: true, FontCacheDir: path})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(f.close)
		return &Backend{text: f}
	}
	first, second := open(dir), open(blocked)
	for _, b := range []*Backend{second, first} {
		if err := b.FontFallbackError(); err != nil {
			t.Errorf("second window overrode the first cache directory: %v", err)
		}
	}
}

func TestHintingSingleCustomMonoClosesAllFaces(t *testing.T) {
	if os.Getenv("FLUIDUI_FONT_LIFETIME_CHILD") != "hinting" {
		runFontLifetimeChild(t, "hinting", "")
		return
	}
	f, err := newFontCacheWithOptions(Options{Hinting: HintingLight, MonoFontData: assets.Manrope})
	if errors.Is(err, glyphmask.ErrUnavailable) {
		t.Skipf("optional hinting unavailable: %v", err)
	}
	if err != nil {
		t.Fatal(err)
	}
	if f.mono != f.monoBold || f.hinted.sources[f.mono] == nil || len(f.hinted.sources) != 2 {
		t.Error("a single supplied mono font should own exactly one hinted face")
	}
	f.close()
	// A leaked runtime.Pinner panics when its finalizer runs.
	for range 3 {
		runtime.GC()
		time.Sleep(15 * time.Millisecond)
	}
}
