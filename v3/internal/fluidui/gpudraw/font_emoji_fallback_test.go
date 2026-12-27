package gpudraw

import (
	"bytes"
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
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
		"missing.ttf":                               true, // loading it reports the error
	} {
		location := fontscan.Location{File: path}
		if got := f.mayHaveColor(location); got != want {
			t.Errorf("%s: %v, want %v", path, got, want)
		}
		file := FontFile{Path: path}
		f.color[file] = !want // the second lookup must return what is remembered
		if got := f.mayHaveColor(location); got == want {
			t.Errorf("%s: read again instead of remembered", path)
		}
		f.color[file] = want
	}
	if len(f.color) != 6 {
		t.Errorf("remembered %d fonts, want 6", len(f.color))
	}
}

// A font that cannot be read must be reported, not taken for one without colour.
func TestEmojiReportsUnreadableFont(t *testing.T) {
	data, err := os.ReadFile("../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	f := fallbackTestCache(t).fallback
	clear(f.files)
	f.system = fontscan.NewFontMap(log.New(io.Discard, "", 0))
	dir := t.TempDir()
	mono, broken := filepath.Join(dir, "mono.ttf"), filepath.Join(dir, "broken.ttf")
	if err := errors.Join(os.WriteFile(mono, data, 0o600), os.WriteFile(broken, []byte("not a font"), 0o600)); err != nil {
		t.Fatal(err)
	}
	runes := fontscan.RuneSet{}
	runes.Add('™')
	for _, path := range []string{mono, broken} {
		f.footprints = append(f.footprints, fontscan.Footprint{Location: fontscan.Location{File: path}, Runes: runes, Aspect: font.Aspect{Weight: 400}})
	}
	source := f.chooseSystem([]rune("™\ufe0f"), "", 400, true)
	if source == nil || source != f.files[FontFile{Path: mono}] {
		t.Fatal("the readable font must still be used")
	}
	if f.err == nil || !strings.Contains(f.err.Error(), "broken.ttf") {
		t.Fatalf("the broken font is not reported: %v", f.err)
	}
}

// A coloured glyph must win over an earlier font without colour, whichever bitmap tables hold it.
func TestEmojiPrefersColorBitmaps(t *testing.T) {
	mono, err := os.ReadFile("../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	color, err := os.ReadFile("../gpu/text/testdata/chromacheck-cbdt.ttf")
	if err != nil {
		t.Fatal(err)
	}
	// Move its only character from U+E903 to "™", which Inter has too.
	segment := []byte("\xe9\x03\xff\xff\x00\x00\xe9\x03\xff\xff\x16\xfe")
	if bytes.Count(color, segment) != 1 {
		t.Fatal("the test font has another character map")
	}
	color = bytes.Replace(color, segment, []byte("\x21\x22\xff\xff\x00\x00\x21\x22\xff\xff\xde\xdf"), 1)
	for _, tables := range [][2]string{{"CBLC", "CBDT"}, {"EBLC", "EBDT"}, {"bloc", "bdat"}} {
		t.Run(tables[1], func(t *testing.T) {
			renamed := bytes.Replace(color, []byte("CBLC"), []byte(tables[0]), 1)
			renamed = bytes.Replace(renamed, []byte("CBDT"), []byte(tables[1]), 1)
			f := fallbackTestCache(t).fallback
			clear(f.files)
			f.system = fontscan.NewFontMap(log.New(io.Discard, "", 0))
			dir := t.TempDir()
			runes := fontscan.RuneSet{}
			runes.Add('™')
			for _, file := range []struct {
				name string
				data []byte
			}{{"mono.ttf", mono}, {"color.ttf", renamed}} {
				path := filepath.Join(dir, file.name)
				if err := os.WriteFile(path, file.data, 0o600); err != nil {
					t.Fatal(err)
				}
				f.footprints = append(f.footprints, fontscan.Footprint{Location: fontscan.Location{File: path}, Runes: runes, Aspect: font.Aspect{Weight: 400}})
			}
			source := f.chooseSystem([]rune("™\ufe0f"), "", 400, true)
			if source == nil || source != f.files[FontFile{Path: filepath.Join(dir, "color.ttf")}] {
				t.Fatal("the coloured glyph was not chosen")
			}
		})
	}
}
