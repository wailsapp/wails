package gpudraw

import (
	"encoding/binary"
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/fontscan"
)

// Reuse Inter's optional hint-program directory slot. GPU text does not use
// that program; all original font tables and the repository asset stay intact.
func fontDiagnosticPath(t *testing.T, kind string) string {
	t.Helper()
	if kind == "absent" {
		return "../assets/Inter.ttf"
	}
	data, err := os.ReadFile("../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	payload := fontDiagnosticMorx(kind)
	for i := 0; i < int(binary.BigEndian.Uint16(data[4:])); i++ {
		record := data[12+i*16 : 28+i*16]
		if string(record[:4]) != "prep" {
			continue
		}
		copy(record, "morx")
		binary.BigEndian.PutUint32(record[4:], 0) // Parser fixtures do not validate checksums.
		binary.BigEndian.PutUint32(record[8:], uint32(len(data)))
		binary.BigEndian.PutUint32(record[12:], uint32(len(payload)))
		path := filepath.Join(t.TempDir(), kind+".ttf")
		if err := os.WriteFile(path, append(data, payload...), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	t.Fatal("Inter fixture has no optional hint-program slot")
	return ""
}

func fontDiagnosticMorx(kind string) []byte {
	// A complete feature-only chain has no substitutions. The malformed chain
	// declares a feature that cannot fit; both chain headers physically exist.
	valid, broken := make([]byte, 28), make([]byte, 16)
	binary.BigEndian.PutUint32(valid[4:], uint32(len(valid)))
	binary.BigEndian.PutUint32(valid[8:], 1)
	binary.BigEndian.PutUint16(valid[18:], 1)
	binary.BigEndian.PutUint32(broken[4:], uint32(len(broken)))
	binary.BigEndian.PutUint32(broken[8:], 1)
	header := make([]byte, 8)
	binary.BigEndian.PutUint16(header, 2)
	binary.BigEndian.PutUint32(header[4:], 1)
	switch kind {
	case "valid":
		return append(header, valid...)
	case "malformed":
		return append(header, broken...)
	case "partial":
		binary.BigEndian.PutUint32(header[4:], 2)
		return append(append(header, valid...), broken...)
	default:
		panic("unknown morx fixture kind: " + kind)
	}
}

func TestFontDiagnosticAcceptedSystemSource(t *testing.T) {
	for _, kind := range []string{"absent", "valid", "malformed", "partial"} {
		t.Run(kind, func(t *testing.T) {
			path := fontDiagnosticPath(t, kind)
			fallback, candidate := fontSharedFixture(t, path)
			backend := &Backend{text: &fontCache{fallback: fallback}}
			source := fallback.choose([]rune("AV"), "", 400, false)
			if source == nil {
				t.Fatal("nonfatal optional table rejected a usable system font")
			}
			wantError := kind == "malformed" || kind == "partial"
			diagnostic := backend.FontFallbackError()
			if (diagnostic != nil) != wantError {
				t.Fatalf("diagnostic=%v, want warning=%v", diagnostic, wantError)
			}
			if wantError && (!strings.Contains(diagnostic.Error(), "morx") || !strings.Contains(diagnostic.Error(), strconv.Quote(path))) {
				t.Fatalf("diagnostic lost its table or source: %v", diagnostic)
			}
			wantChains := 0
			if kind == "valid" || kind == "partial" {
				wantChains = 1
			}
			if len(candidate.Font.Morx) != wantChains {
				t.Fatalf("parsed prefix has %d chains, want %d", len(candidate.Font.Morx), wantChains)
			}
			for range 3 {
				if again := fallback.choose([]rune("AV"), "", 400, false); again != source || backend.FontFallbackError() != diagnostic {
					t.Fatal("repeated selection changed source or accumulated diagnostics")
				}
			}
		})
	}
}

func TestFontDiagnosticRejectedCandidatesStaySilent(t *testing.T) {
	path := fontDiagnosticPath(t, "malformed")
	fallback, candidate := fontSharedFixture(t, path)
	source := fallback.systemSource(fontscan.Location{File: path})
	if source == nil || fallback.err != nil {
		t.Fatal("merely loading an optional table reported or rejected its diagnostic")
	}
	// The FontMap's footprint still proposes A, but the loaded source cannot
	// render it. Its table warning must not describe the finally selected font.
	face := source.UnsafeInternal().(*font.Face)
	face.Font.Cmap = overriddenFontCmap{Cmap: face.Font.Cmap, character: 'A', glyph: 0}
	if selected := fallback.choose([]rune("A"), "", 400, false); selected != nil || fallback.err != nil {
		t.Fatal("an unsupported system candidate produced a selected-font diagnostic")
	}
	if selected := fallback.choose([]rune("B"), "", 400, false); selected != source || fallback.err == nil {
		t.Fatal("later accepting the cached usable source did not expose its diagnostic")
	}
	if candidate.Font == face.Font {
		t.Fatal("test must exercise the already-loaded file-source cache")
	}
}

func TestFontDiagnosticPreservesEarlierErrors(t *testing.T) {
	for _, earlier := range []string{"discovery", "load"} {
		t.Run(earlier, func(t *testing.T) {
			fallback, _ := fontSharedFixture(t, fontDiagnosticPath(t, "malformed"))
			if earlier == "discovery" {
				fallback.err = errors.New("earlier discovery failure")
			} else {
				fallback.systemSource(fontscan.Location{File: filepath.Join(t.TempDir(), "missing.ttf")})
			}
			first := fallback.err
			if first == nil || fallback.choose([]rune("AV"), "", 400, false) == nil {
				t.Fatal("test did not retain an earlier error and a usable source")
			}
			if fallback.err != first {
				t.Fatal("optional morx warning replaced or joined the earlier error")
			}
		})
	}
}

func TestFontDiagnosticPrimaryAndExplicitRemainSilent(t *testing.T) {
	path := fontDiagnosticPath(t, "malformed")
	for _, role := range []string{"primary", "explicit"} {
		t.Run(role, func(t *testing.T) {
			options := Options{FontFile: path}
			if role == "explicit" {
				options = Options{FallbackFonts: []FontFile{{Path: path}}}
			}
			f, err := newFontCacheWithOptions(options)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(f.close)
			source := f.source
			if role == "explicit" {
				source = f.fallback.choose([]rune("AV"), "", 400, false)
			}
			if source == nil || source.UnsafeInternal().(*font.Face).Font.MorxError() == nil {
				t.Fatal("fixture did not load a usable font with an optional table warning")
			}
			backend := &Backend{text: f}
			assertFontDiagnosticTextUsable(t, backend)
			if backend.FontFallbackError() != nil {
				t.Fatal("system diagnostics changed primary or explicit-font policy")
			}
		})
	}
}

func TestFontDiagnosticSharedCacheKeepsCauseAndIndependentFaces(t *testing.T) {
	path := fontDiagnosticPath(t, "partial")
	loads := 0
	pool := &FontCache{loader: func(file FontFile) (*font.Font, error) {
		loads++
		return loadFontTables(file)
	}}
	var backends []*Backend
	var faces []*font.Face
	var diagnostics []error
	for range 2 {
		backend, source := fontDiagnosticBackend(t, path, pool)
		assertFontDiagnosticTextUsable(t, backend)
		face := source.UnsafeInternal().(*font.Face)
		diagnostic := backend.FontFallbackError()
		if diagnostic == nil || !errors.Is(diagnostic, face.Font.MorxError()) {
			t.Fatalf("backend lost its immutable parsed-font cause: %v", diagnostic)
		}
		backends, faces, diagnostics = append(backends, backend), append(faces, face), append(diagnostics, diagnostic)
	}
	if faces[0] == faces[1] || faces[0].Font != faces[1].Font || loads != 1 {
		t.Fatalf("shared tables/mutable faces were not isolated: loads=%d", loads)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	for i, backend := range backends {
		for range 3 {
			assertFontDiagnosticTextUsable(t, backend)
			if backend.FontFallbackError() != diagnostics[i] {
				t.Fatal("repeated shaping accumulated or replaced a diagnostic")
			}
		}
	}
	if loads != 1 {
		t.Fatal("repeated shaping reparsed cached tables")
	}
}

func fontDiagnosticBackend(t *testing.T, path string, pool *FontCache) (*Backend, *text.GoTextFaceSource) {
	t.Helper()
	f, err := newFontCache("../assets/Inter.ttf") // its own tables, as they are changed below
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(f.close)
	primary := f.source.UnsafeInternal().(*font.Face)
	primary.Font.Cmap = overriddenFontCmap{Cmap: primary.Font.Cmap, character: 'A', glyph: 0}
	f.fallback = fontSharedFallback(fontscan.NewFontMap(log.New(io.Discard, "", 0)))
	f.fallback.cache = pool
	location := fontscan.Location{File: path}
	source := f.fallback.systemSource(location)
	if source == nil || f.fallback.err != nil {
		t.Fatal("loading a candidate diagnosed it before selection")
	}
	parsed := source.UnsafeInternal().(*font.Face).Font
	f.fallback.system.AddFace(font.NewFace(parsed), location, parsed.Describe())
	return &Backend{text: f}, source
}

func assertFontDiagnosticTextUsable(t *testing.T, backend *Backend) {
	t.Helper()
	for _, label := range []string{"AV", "Wails"} {
		if width, height := backend.Measure(label, 14.5, 400); width <= 0 || height <= 0 {
			t.Fatal("optional table diagnostic made text unmeasurable")
		}
		for _, glyph := range text.AppendLazyGlyphs(nil, label, backend.text.textFace(14.5, 14.5, 400), nil) {
			if glyph.GID == 0 {
				t.Fatal("optional table diagnostic discarded a usable source")
			}
		}
	}
}
