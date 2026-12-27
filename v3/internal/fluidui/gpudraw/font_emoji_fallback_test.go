package gpudraw

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/fontscan"
)

// Many installed fonts have "™" and none has it in colour. Looking for a coloured one
// must not load them all.
func TestEmojiWithoutColorLoadsOneFont(t *testing.T) {
	data, err := os.ReadFile("../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	cluster := []rune("™\ufe0f")
	if !emojiCluster(cluster) {
		t.Fatal("the cluster must ask for emoji presentation")
	}
	f := fallbackTestCache(t).fallback
	clear(f.files)
	f.system = fontscan.NewFontMap(log.New(io.Discard, "", 0))
	for _, name := range []string{"a.ttf", "b.ttf", "c.ttf", "d.ttf"} {
		path := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		runes := fontscan.RuneSet{}
		runes.Add('™')
		f.footprints = append(f.footprints, fontscan.Footprint{Location: fontscan.Location{File: path}, Runes: runes, Aspect: font.Aspect{Weight: 400}})
	}
	source := f.chooseSystem(cluster, "", 400, true)
	if source == nil {
		t.Fatal("a font without colour must still be used")
	}
	if len(f.files) != 1 {
		t.Fatalf("loaded %d fonts, want 1", len(f.files))
	}
}

func TestMayHaveColor(t *testing.T) {
	f := fallbackTestCache(t).fallback
	for path, want := range map[string]bool{
		"../gpu/text/testdata/chromacheck-cbdt.ttf": true,
		"../gpu/text/testdata/chromacheck-colr.ttf": true,
		"../gpu/text/testdata/chromacheck-sbix.ttf": true,
		"../gpu/text/testdata/chromacheck-svg.ttf":  true,
		"../assets/Inter.ttf":                       false,
		"missing.ttf":                               false,
	} {
		for range 2 { // read, then remembered
			if got := f.mayHaveColor(fontscan.Location{File: path}); got != want {
				t.Errorf("%s: %v, want %v", path, got, want)
			}
		}
	}
	if len(f.color) != 6 {
		t.Errorf("remembered %d fonts, want 6", len(f.color))
	}
}
