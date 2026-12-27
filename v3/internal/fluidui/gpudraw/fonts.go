package gpudraw

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"slices"
	"sync"
	"unicode"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"
	ot "github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/fontscan"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/harfbuzz"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/language"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Options configures GPU text fonts. New enables installed system fonts;
// NewWithOptions leaves them disabled unless SystemFonts is explicitly true.
type Options struct {
	// FontFile selects the primary face when FontData is empty. When both are
	// empty, the bundled Inter font is used.
	FontFile string
	// FontData supplies the primary face from embedded bytes. When non-empty it
	// takes precedence over FontFile, so applications can ship a self-contained
	// font without resolving a path at runtime.
	FontData []byte
	// MonoFontData and MonoBoldFontData replace the bundled monospace faces, the
	// regular and the one for weights of 600 and over. Bold alone is not used; a
	// regular with no bold serves both.
	MonoFontData, MonoBoldFontData []byte
	Hinting                        FontHinting
	// Smoothing chooses how heavily text is drawn: fluidui.FontSmoothingAntialiased,
	// the default, or fluidui.FontSmoothingMacOS.
	Smoothing fluidui.FontSmoothing
	// FallbackFonts are tried in order after the primary face.
	FallbackFonts []FontFile
	// FallbackFontData are tried in order after FallbackFonts, before system
	// fonts. Embedded faces are local to this backend, independent of FontCache.
	FallbackFontData []FontData
	SystemFonts      bool
	// FontCacheDir optionally sets the process's first system-font scan cache
	// directory. Later backends reuse that index, even with a different path.
	FontCacheDir string
	// FontCache optionally shares immutable fallback tables across backends.
	// It uses weak references; nil keeps this backend's fonts independent.
	FontCache *FontCache
}

// FontFile selects a font file or a zero-based face in a TTF/OTF collection.
type FontFile struct {
	Path  string
	Index int
}

// FontData selects a font or a zero-based face in an embedded TTF/OTF collection.
// Bytes must remain immutable for the lifetime of the backend.
type FontData struct {
	Bytes []byte
	Index int
}

type clusterFontKey struct {
	text    string
	primary *text.GoTextFaceSource
	weight  int
}

type fontFallback struct {
	hinted     *hintedFonts
	explicit   []*text.GoTextFaceSource
	system     *fontscan.FontMap
	footprints []fontscan.Footprint
	discover   func() // sets system and footprints, until it has run
	files      map[FontFile]*text.GoTextFaceSource
	color      map[FontFile]bool // see mayHaveColor
	chosen     map[clusterFontKey]*text.GoTextFaceSource
	err        error
	cache      *FontCache
}

func newFontCacheWithOptions(options Options) (*fontCache, error) {
	f, err := newFontCacheWithData(options.FontFile, options.FontData)
	if err != nil {
		return nil, err
	}
	if len(options.MonoFontData) > 0 {
		mono, err := text.NewGoTextFaceSource(bytes.NewReader(options.MonoFontData))
		if err != nil {
			f.close()
			return nil, fmt.Errorf("parse monospace font: %w", err)
		}
		f.mono, f.monoBold = mono, mono
		if len(options.MonoBoldFontData) > 0 {
			if bold, err := text.NewGoTextFaceSource(bytes.NewReader(options.MonoBoldFontData)); err == nil {
				f.monoBold = bold
			}
		}
	}
	f.fallback = &fontFallback{files: make(map[FontFile]*text.GoTextFaceSource), cache: options.FontCache, chosen: make(map[clusterFontKey]*text.GoTextFaceSource)}
	if err := f.configureHinting(options); err != nil {
		f.close()
		return nil, err
	}
	for _, file := range options.FallbackFonts {
		source, err := f.fallback.load(file)
		if err != nil {
			f.close()
			return nil, fmt.Errorf("fallback font %q: %w", file.Path, err)
		}
		f.fallback.explicit = append(f.fallback.explicit, source)
	}
	for i, data := range options.FallbackFontData {
		source, err := text.NewGoTextFaceSourceAt(bytes.NewReader(data.Bytes), data.Index)
		if err == nil && f.hinted != nil {
			err = f.hinted.add(source, data.Bytes, data.Index)
		}
		if err != nil {
			f.close()
			return nil, fmt.Errorf("embedded fallback font %d (face %d): %w", i, data.Index, err)
		}
		f.fallback.explicit = append(f.fallback.explicit, source)
	}
	if options.SystemFonts {
		dir := prepareSystemFonts(options.FontCacheDir)
		fallback := f.fallback
		fallback.discover = func() { fallback.discoverSystem(dir) }
	}
	return f, nil
}

// findSystem reads the index of the system's fonts, the first time that text needs a
// font other than the application's own. It is several megabytes, and much of what
// interfaces show is in the fonts they came with.
func (f *fontFallback) findSystem() {
	if discover := f.discover; discover != nil {
		f.discover = nil
		discover()
	}
}

func (f *fontFallback) discoverSystem(dir string) {
	logger := log.New(io.Discard, "", 0)
	var loader func(fontscan.Location) (*font.Font, error)
	if f.cache != nil {
		loader = f.cache.systemFont
	}
	fm := fontscan.NewFontMapWithFontLoader(logger, loader)
	if err := fm.UseSystemFonts(dir); err != nil {
		f.err = fmt.Errorf("discover system fonts: %w", err)
		return
	}
	footprints, err := fontscan.SystemFonts(logger, dir)
	if err != nil {
		f.err = fmt.Errorf("read system font index: %w", err)
	} else if len(footprints) == 0 {
		f.err = errors.New("system font index is empty")
	} else {
		f.system, f.footprints = fm, footprints
	}
}

// Select the process-wide directory before any worker or later window can
// start discovery. A warm index still waits for first use. Only one worker
// prepares a missing index, even when several windows open together.
var systemFontIndex struct {
	once sync.Once
	dir  string
}

func prepareSystemFonts(dir string) string {
	systemFontIndex.once.Do(func() {
		systemFontIndex.dir = dir
		if !fontscan.HasSystemFontIndex(dir) {
			go func() { _, _ = fontscan.SystemFonts(log.New(io.Discard, "", 0), dir) }()
		}
	})
	return systemFontIndex.dir
}

// FontFallbackError reports nonfatal system-font discovery/loading errors and
// malformed optional morx data in accepted system fonts. A morx warning does
// not discard the source; primary and explicit font behaviour stays unchanged.
func (b *Backend) FontFallbackError() error {
	if b.text == nil || b.text.fallback == nil {
		return nil
	}
	b.text.fallback.findSystem()
	return b.text.fallback.err
}

func (f *fontFallback) load(file FontFile) (*text.GoTextFaceSource, error) {
	if source, ok := f.files[file]; ok {
		return source, nil
	}
	source, err := f.loadSource(file)
	if err != nil {
		return nil, err
	}
	if err := f.registerHinting(source, file); err != nil {
		return nil, err
	}

	f.files[file] = source
	return source, nil
}

func (f *fontFallback) registerHinting(source *text.GoTextFaceSource, file FontFile) error {
	if f.hinted == nil {
		return nil
	}
	data, err := os.ReadFile(file.Path)
	if err != nil {
		return err
	}
	return f.hinted.add(source, data, file.Index)
}

func (f *fontFallback) loadSource(file FontFile) (*text.GoTextFaceSource, error) {
	if f.cache != nil {
		parsed, err := f.cache.load(file, 0)
		if err != nil {
			return nil, err
		}
		return text.NewGoTextFaceSourceFromFont(parsed)
	}
	resource, err := openFontFile(file.Path)
	if err != nil {
		return nil, err
	}
	return loadFontSource(resource, file.Index)
}

// Preserve ReaderAt and Seek so Ebitengine reads individual tables instead of
// copying the complete font file. Parsed tables own their data after loading.
type fontFileResource interface {
	io.Reader
	io.ReaderAt
	io.Seeker
	io.Closer
}

func loadFontSource(resource fontFileResource, index int) (source *text.GoTextFaceSource, err error) {
	defer func() {
		err = errors.Join(err, resource.Close())
		if err != nil {
			source = nil
		}
	}()
	return text.NewGoTextFaceSourceAt(resource, index)
}

func (f *fontFallback) systemSource(location fontscan.Location) *text.GoTextFaceSource {
	file := FontFile{Path: location.File, Index: int(location.Index)}
	source, err := f.load(file)
	if err != nil {
		f.err = errors.Join(f.err, fmt.Errorf("system fallback font %q: %w", location.File, err))
		f.files[file] = nil // Do not retry a broken file during each layout.
		return nil
	}
	return source
}

// mayHaveColor reports whether a font has tables for coloured glyphs. It reads only the
// table directory, so asking is far cheaper than loading the font. A font that cannot be
// read may have colour: loading it then reports the error.
func (f *fontFallback) mayHaveColor(location fontscan.Location) bool {
	file := FontFile{Path: location.File, Index: int(location.Index)}
	if color, ok := f.color[file]; ok {
		return color
	}
	if f.color == nil {
		f.color = make(map[FontFile]bool)
	}
	color := true
	if resource, err := openFontFile(file.Path); err == nil {
		loaders, err := ot.NewLoaders(resource)
		if err == nil && file.Index < len(loaders) {
			color = slices.ContainsFunc(colorTables, loaders[file.Index].HasTable)
		}
		_ = resource.Close()
	}
	f.color[file] = color
	return color
}

// The renderer also draws PNG glyphs from EBDT and bdat in colour. These tables can hold
// only black and white bitmaps too; such fonts are loaded and then turned down.
var colorTables = []ot.Tag{
	ot.MustNewTag("COLR"), ot.MustNewTag("CBDT"), ot.MustNewTag("EBDT"), ot.MustNewTag("bdat"),
	ot.MustNewTag("sbix"), ot.MustNewTag("SVG "),
}

func (f *fontFallback) sourceForSystemFace(face *font.Face) *text.GoTextFaceSource {
	if face == nil || face.Font == nil {
		return nil
	}
	location := f.system.FontLocation(face.Font)
	if location.File == "" {
		return nil // Unknown fonts must not alias the same empty cache key.
	}
	file := FontFile{Path: location.File, Index: int(location.Index)}
	if source, ok := f.files[file]; ok {
		return source
	}
	// Font tables are immutable; the constructor allocates a fresh mutable
	// Face and source caches, isolating variations and bitmap sizing.
	source, err := text.NewGoTextFaceSourceFromFont(face.Font)
	if err == nil {
		err = f.registerHinting(source, file)
	}
	if err != nil {
		f.err = errors.Join(f.err, fmt.Errorf("system fallback font %q: %w", location.File, err))
		f.files[file] = nil
		return nil
	}
	f.files[file] = source
	return source
}

func ignoredFontRune(ch rune) bool {
	// Match the shaper's hidden characters, including soft hyphens and word
	// joiners. Hangul fillers remain visible spacing glyphs and need coverage.
	return unicode.IsControl(ch) || harfbuzz.IsDefaultIgnorable(ch) || unicode.Is(unicode.Variation_Selector, ch)
}

func clusterCovered(cluster []rune, covers func(rune) bool) bool {
	for _, ch := range cluster {
		if !ignoredFontRune(ch) && !covers(ch) {
			return false
		}
	}
	return true
}

func sourceCovers(source *text.GoTextFaceSource, cluster []rune) bool {
	face := source.UnsafeInternal().(*font.Face)
	return clusterCovered(cluster, func(ch rune) bool {
		gid, ok := face.NominalGlyph(ch)
		return ok && gid != 0
	})
}

func sourceSupports(source *text.GoTextFaceSource, cluster []rune) (bool, bool) {
	if !sourceCovers(source, cluster) {
		return false, false
	}
	if !slices.ContainsFunc(cluster, func(ch rune) bool { return !ignoredFontRune(ch) && !unicode.IsSpace(ch) }) {
		return true, false // Covered spaces and hidden formatting need no ink.
	}
	face := &text.GoTextFace{Source: source, Size: 16}
	glyphs := text.AppendLazyGlyphs(nil, string(cluster), face, nil)
	space, hasSpace := source.UnsafeInternal().(*font.Face).NominalGlyph(' ')
	colored := false
	for _, glyph := range glyphs {
		if glyph.GID == 0 {
			return false, false
		}
		if hasSpace && glyph.GID == uint32(space) {
			continue
		}
		supported, color := source.GlyphSupport(glyph.GID)
		if !supported {
			return false, false
		}
		colored = colored || color
	}
	return true, colored
}

func emojiCluster(cluster []rune) bool {
	if slices.Contains(cluster, '\ufe0e') {
		return false
	}
	for i, ch := range cluster {
		if unicode.Is(fontEmojiPresentation, ch) {
			return true
		}
		if unicode.Is(fontEmoji, ch) && i+1 < len(cluster) && (cluster[i+1] == '\ufe0f' || cluster[i+1] == '\u20e3') {
			return true
		}
	}
	return false
}

func (f *fontFallback) resolve(cluster []rune, primary *text.GoTextFaceSource, family fluidui.FontFamily, weight int) *text.GoTextFaceSource {
	key := clusterFontKey{text: string(cluster), primary: primary, weight: weight}
	if source, ok := f.chosen[key]; ok {
		return source
	}
	preferEmoji := emojiCluster(cluster)
	source := primary
	if supported, _ := sourceSupports(primary, cluster); !supported || preferEmoji {
		source = f.choose(cluster, family, weight, preferEmoji)
	}
	if source == nil {
		source = primary
	}
	if len(f.chosen) >= 4096 {
		clear(f.chosen)
	}
	f.chosen[key] = source
	return source
}

func (f *fontFallback) choose(cluster []rune, family fluidui.FontFamily, weight int, emoji bool) *text.GoTextFaceSource {
	for _, source := range f.explicit {
		if supported, _ := sourceSupports(source, cluster); supported {
			return source
		}
	}
	f.findSystem()
	if f.system == nil {
		return nil
	}
	source := f.chooseSystem(cluster, family, weight, emoji)
	f.recordSystemDiagnostic(source)
	return source
}

func (f *fontFallback) recordSystemDiagnostic(source *text.GoTextFaceSource) {
	if source == nil || f.err != nil {
		return
	}
	diagnostic := source.UnsafeInternal().(*font.Face).Font.MorxError()
	if diagnostic == nil {
		return
	}
	for file, loaded := range f.files {
		if loaded == source {
			f.err = fmt.Errorf("system fallback font %q (index %d): %w", file.Path, file.Index, diagnostic)
			return
		}
	}
	f.err = fmt.Errorf("system fallback font: %w", diagnostic)
}

func (f *fontFallback) chooseSystem(cluster []rune, family fluidui.FontFamily, weight int, emoji bool) *text.GoTextFaceSource {
	monochrome, colored := f.preferredSystemSource(cluster, family, weight, emoji)
	if monochrome != nil && (!emoji || colored) {
		return monochrome
	}
	for _, fp := range f.matchingSystemFonts(cluster, weight) {
		if monochrome != nil && !f.mayHaveColor(fp.Location) {
			continue // Hundreds of fonts can have "™"; loaded ones are kept.
		}
		source := f.systemSource(fp.Location)
		if source == nil {
			continue
		}
		supported, colored := sourceSupports(source, cluster)
		if !supported {
			continue
		}
		if !emoji || colored {
			return source
		}
		if monochrome == nil {
			monochrome = source
		}
	}
	return monochrome
}

func (f *fontFallback) preferredSystemSource(cluster []rune, family fluidui.FontFamily, weight int, emoji bool) (*text.GoTextFaceSource, bool) {
	families := []string{"sans-serif"}
	if family == fluidui.MonospaceFont {
		families[0] = "monospace"
	}
	if emoji {
		families = append([]string{"emoji"}, families...)
	}
	f.system.SetQuery(fontscan.Query{Families: families, Aspect: font.Aspect{Style: font.StyleNormal, Weight: font.Weight(weight), Stretch: font.StretchNormal}})
	var monochrome *text.GoTextFaceSource
	for _, ch := range cluster {
		if ignoredFontRune(ch) {
			continue
		}
		f.system.SetScript(language.LookupScript(ch))
		face := f.system.ResolveFace(ch)
		if face == nil {
			continue
		}
		source := f.sourceForSystemFace(face)
		if source == nil {
			continue
		}
		supported, colored := sourceSupports(source, cluster)
		if !supported {
			continue
		}
		if !emoji || colored {
			return source, colored
		}
		monochrome = source
	}
	return monochrome, false
}

func (f *fontFallback) matchingSystemFonts(cluster []rune, weight int) []fontscan.Footprint {
	// A preferred font can lack a combining mark. Filter the compact index
	// by whole-cluster coverage before loading any additional font files.
	candidates := make([]fontscan.Footprint, 0)
	for _, fp := range f.footprints {
		if clusterCovered(cluster, fp.Runes.Contains) {
			candidates = append(candidates, fp)
		}
	}
	slices.SortStableFunc(candidates, func(a, b fontscan.Footprint) int {
		return cmp.Compare(math.Abs(float64(a.Aspect.Weight)-float64(weight)), math.Abs(float64(b.Aspect.Weight)-float64(weight)))
	})
	return candidates
}

func (f *fontCache) textFace(size, opticalSize float64, weight int) text.Face {
	primary := f.face(size, opticalSize, weight)
	if f.fallback == nil {
		return primary
	}
	key := fontKey{size: size, opticalSize: opticalSize, weight: weight, family: f.family, direction: f.direction, source: primary.Source}
	if face := f.fallbackFaces[key]; face != nil {
		return face
	}
	face, err := text.NewFallbackFace(primary, func(cluster []rune) *text.GoTextFace {
		source := f.fallback.resolve(cluster, primary.Source, key.family, weight)
		if source == primary.Source {
			return primary
		}
		return f.faceForSource(source, key)
	})
	if err != nil {
		panic(err)
	} // Primary faces are always horizontal and valid.
	f.fallbackFaces[key] = face
	return face
}
