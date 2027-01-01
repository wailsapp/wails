package gpudraw

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"
)

// This opt-in measurement runs every workload in a fresh process. It measures
// CPU font parsing/shaping, not glyph texture uploads or physical GPU memory.
// Build with go test -c ./gpudraw, then run from gpudraw with
// FLUIDUI_FONT_MEMORY_PROFILE=1. FLUIDUI_FONT_MEMORY_REPORT optionally saves JSON.
// FLUIDUI_FONT_MEMORY_HEAP_DIR writes each scenario's loaded heap to an existing
// directory. Use a separate profiling run: writing profiles affects allocation
// totals and later samples, although the loaded snapshot precedes that work.
// FLUIDUI_FONT_MEMORY_SHARED=1 shares an optional pool between caches and keeps
// that pool alive through the final-close sample to detect idle retention.
// Select system-replacement-lazy-gc with FLUIDUI_FONT_MEMORY_SCENARIO to close
// each old owner before first shaping the replacement, with forced GC between.
// FLUIDUI_FONT_MEMORY_RETAIN=1 holds a lease across that gap; it requires sharing.
func TestFontMemoryProfile(t *testing.T) {
	if os.Getenv("FLUIDUI_FONT_MEMORY_PROFILE") != "1" {
		t.Skip("set FLUIDUI_FONT_MEMORY_PROFILE=1 for fresh-process memory measurements")
	}
	if runtime.GOOS != "darwin" {
		t.Skip("external RSS measurements use macOS /usr/bin/time -l")
	}
	if name := os.Getenv("FLUIDUI_FONT_MEMORY_SCENARIO"); name != "" {
		result := runFontMemoryScenario(t, name)
		data, err := json.Marshal(result)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Printf("FONT_MEMORY_RESULT:%s\n", data)
		return
	}
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	var results []fontMemoryResult
	for _, name := range []string{"latin", "explicit", "system", "system-two", "system-three", "system-replacement", "system-layers"} {
		command := exec.Command("/usr/bin/time", "-l", binary, "-test.run=^TestFontMemoryProfile$", "-test.v")
		command.Env = append(os.Environ(), "FLUIDUI_FONT_MEMORY_SCENARIO="+name)
		output, err := command.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", name, err, output)
		}
		result := parseFontMemoryResult(t, output)
		results = append(results, result)
		t.Logf("%s: peak RSS %d bytes; %s", name, result.PeakRSSBytes, output)
	}
	if path := os.Getenv("FLUIDUI_FONT_MEMORY_REPORT"); path != "" {
		data, err := json.MarshalIndent(results, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

type fontMemorySample struct {
	Phase          string           `json:"phase"`
	Elapsed        time.Duration    `json:"elapsed_ns"`
	HeapAlloc      uint64           `json:"heap_alloc_bytes"`
	HeapInuse      uint64           `json:"heap_inuse_bytes"`
	HeapSys        uint64           `json:"heap_sys_bytes"`
	HeapReleased   uint64           `json:"heap_released_bytes"`
	HeapObjects    uint64           `json:"heap_objects"`
	TotalAlloc     uint64           `json:"total_alloc_bytes"`
	Mallocs        uint64           `json:"mallocs"`
	Collections    uint32           `json:"collections"`
	SteadyRSSBytes uint64           `json:"steady_rss_bytes"`
	FontLoads      []fontMemoryLoad `json:"font_loads,omitempty"`
}

type fontMemoryLoad struct {
	Path  string `json:"path"`
	Index int    `json:"index"`
	Count int    `json:"count"`
}

type fontMemoryFile struct {
	Path  string `json:"path"`
	Index int    `json:"index"`
	Bytes int64  `json:"file_bytes"`
}

type fontMemoryResult struct {
	Scenario     string             `json:"scenario"`
	Shared       bool               `json:"shared"`
	Retained     bool               `json:"retained"`
	GoVersion    string             `json:"go_version"`
	PeakRSSBytes uint64             `json:"peak_rss_bytes"`
	Samples      []fontMemorySample `json:"samples"`
	Files        []fontMemoryFile   `json:"loaded_fonts"`
	IndexedFaces int                `json:"indexed_faces"`
}

type fontMemoryRecorder struct {
	started time.Time
	initial runtime.MemStats
	result  fontMemoryResult
	loads   map[FontFile]int
}

func newFontMemoryRecorder(t *testing.T, name string) *fontMemoryRecorder {
	t.Helper()
	runtime.GC()
	r := &fontMemoryRecorder{started: time.Now(), result: fontMemoryResult{Scenario: name, GoVersion: runtime.Version()}}
	runtime.ReadMemStats(&r.initial)
	r.sample(t, "initial")
	return r
}

func (r *fontMemoryRecorder) sample(t *testing.T, phase string) {
	t.Helper()
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	sample := fontMemorySample{
		Phase: phase, Elapsed: time.Since(r.started), HeapAlloc: stats.HeapAlloc,
		HeapInuse: stats.HeapInuse, HeapSys: stats.HeapSys, HeapReleased: stats.HeapReleased,
		HeapObjects: stats.HeapObjects, TotalAlloc: stats.TotalAlloc - r.initial.TotalAlloc,
		Mallocs: stats.Mallocs - r.initial.Mallocs, Collections: stats.NumGC - r.initial.NumGC,
	}
	output, err := exec.Command("/bin/ps", "-o", "rss=", "-p", strconv.Itoa(os.Getpid())).Output()
	if err != nil {
		t.Fatalf("read steady RSS: %v", err)
	}
	rss, err := strconv.ParseUint(strings.TrimSpace(string(output)), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	sample.SteadyRSSBytes = rss * 1024 // ps reports KiB; time -l reports bytes.
	for file, count := range r.loads {
		sample.FontLoads = append(sample.FontLoads, fontMemoryLoad{Path: file.Path, Index: file.Index, Count: count})
	}
	slices.SortFunc(sample.FontLoads, func(a, b fontMemoryLoad) int {
		if order := strings.Compare(a.Path, b.Path); order != 0 {
			return order
		}
		return a.Index - b.Index
	})
	r.result.Samples = append(r.result.Samples, sample)
	if directory := os.Getenv("FLUIDUI_FONT_MEMORY_HEAP_DIR"); phase == "loaded" && directory != "" {
		r.writeHeap(t, directory)
	}
}

func (r *fontMemoryRecorder) writeHeap(t *testing.T, directory string) {
	t.Helper()
	file, err := os.Create(filepath.Join(directory, r.result.Scenario+".heap"))
	if err != nil {
		t.Fatal(err)
	}
	writeError := pprof.WriteHeapProfile(file)
	closeError := file.Close()
	if writeError != nil || closeError != nil {
		t.Fatalf("write heap profile: write=%v close=%v", writeError, closeError)
	}
}

func (r *fontMemoryRecorder) sources(t *testing.T, f *fontCache) {
	t.Helper()
	if f.fallback == nil {
		return
	}
	r.result.IndexedFaces = len(f.fallback.footprints)
	for file, source := range f.fallback.files {
		if source == nil {
			continue
		}
		info, err := os.Stat(file.Path)
		if err != nil {
			t.Fatal(err)
		}
		r.result.Files = append(r.result.Files, fontMemoryFile{Path: file.Path, Index: file.Index, Bytes: info.Size()})
	}
	slices.SortFunc(r.result.Files, func(a, b fontMemoryFile) int {
		if order := strings.Compare(a.Path, b.Path); order != 0 {
			return order
		}
		return a.Index - b.Index
	})
}

func fontMemoryOptions(t *testing.T, name string, r *fontMemoryRecorder) Options {
	t.Helper()
	options := Options{}
	if name == "explicit" {
		options = fallbackTestOptions()
	} else if strings.HasPrefix(name, "system") {
		options = Options{SystemFonts: true, FontCacheDir: t.TempDir()}
	}
	if os.Getenv("FLUIDUI_FONT_MEMORY_SHARED") == "1" {
		options.FontCache = &FontCache{}
		r.result.Shared = true
		if name == "system-replacement-lazy-gc" {
			r.loads = make(map[FontFile]int)
			options.FontCache.loader = func(file FontFile) (*font.Font, error) {
				r.loads[file]++
				return loadFontTables(file)
			}
		}
	}
	if os.Getenv("FLUIDUI_FONT_MEMORY_RETAIN") == "1" {
		if options.FontCache == nil {
			t.Fatal("FLUIDUI_FONT_MEMORY_RETAIN=1 requires FLUIDUI_FONT_MEMORY_SHARED=1")
		}
		r.result.Retained = name == "system-replacement-lazy-gc"
	}
	return options
}

func runFontMemoryScenario(t *testing.T, name string) fontMemoryResult {
	t.Helper()
	r := newFontMemoryRecorder(t, name)
	options := fontMemoryOptions(t, name, r)
	if name == "system-replacement-lazy-gc" {
		measureFontMemoryLazyReplacement(t, r, options)
		runtime.KeepAlive(options.FontCache)
		return r.result
	}
	if name == "system-layers" {
		measureFontMemoryLayers(t, r, options)
		runtime.KeepAlive(options.FontCache)
		return r.result
	}
	count := 1
	switch name {
	case "latin", "explicit", "system", "system-replacement":
	case "system-two":
		count = 2
	case "system-three":
		count = 3
	default:
		t.Fatalf("unknown memory scenario %q", name)
	}
	var caches []*fontCache
	for i := 0; i < count; i++ {
		caches = append(caches, fontMemoryCache(t, options))
	}
	r.sample(t, "loaded")
	r.sources(t, caches[0])
	if name == "system-replacement" {
		for i := 1; i <= 3; i++ {
			next := fontMemoryCache(t, options)
			r.sample(t, fmt.Sprintf("replacement-%d-overlap", i))
			caches[0].close()
			caches[0] = next
			r.sample(t, fmt.Sprintf("replacement-%d-closed", i))
		}
	}
	runtime.KeepAlive(caches)
	for _, f := range caches {
		f.close()
	}
	r.sample(t, "closed")
	runtime.KeepAlive(caches)
	runtime.KeepAlive(options.FontCache)
	return r.result
}

// Like Game.flushResize, create the new lazy owner before closing the old one.
// Force GC between old-owner release and first layout to exercise weak expiry;
// this is a lifetime stress case, not ordinary frame timing.
func measureFontMemoryLazyReplacement(t *testing.T, r *fontMemoryRecorder, options Options) {
	t.Helper()
	current := fontMemoryCache(t, options)
	r.sample(t, "loaded")
	r.sources(t, current)
	for i := 1; i <= 3; i++ {
		next, err := newFontCacheWithOptions(options)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(next.close)
		var release func()
		if r.result.Retained {
			release = options.FontCache.Retain()
			t.Cleanup(release) // Also release when shaping fails; release is idempotent.
		}
		current.close()
		current = next
		r.sample(t, fmt.Sprintf("replacement-%d-old-closed", i))
		shapeFontMemoryWorkload(t, current, options)
		if release != nil {
			release()
		}
		r.sample(t, fmt.Sprintf("replacement-%d-shaped", i))
	}
	current.close()
	r.sample(t, "closed")
	runtime.KeepAlive(current)
}

func fontMemoryCache(t *testing.T, options Options) *fontCache {
	t.Helper()
	f, err := newFontCacheWithOptions(options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(f.close)
	shapeFontMemoryWorkload(t, f, options)
	return f
}

func shapeFontMemoryWorkload(t *testing.T, f *fontCache, options Options) {
	t.Helper()
	labels := []string{"AV Wails Settings", "é 123"}
	if len(options.FallbackFonts) > 0 || options.SystemFonts {
		labels = append(labels, "AV مرحبا AV", "AV 日本語 AV", "AV が AV")
	}
	if options.SystemFonts {
		labels = append(labels, "क्ष", "👩🏽‍💻", "🇦🇺", "1️⃣", "❤️", "⌚", "☕")
	}
	for _, size := range []float64{14.5, 20} {
		face := f.textFace(size, size, 400)
		for _, label := range labels {
			width, _ := text.Measure(label, face, size+4)
			glyphs := text.AppendLazyGlyphs(nil, label, face, nil)
			if width <= 0 || len(glyphs) == 0 {
				t.Fatalf("no shaped text for %q", label)
			}
		}
	}
	if f.fallback != nil && f.fallback.err != nil {
		t.Fatal(f.fallback.err)
	}
	if len(f.seen) != 0 {
		t.Fatal("measurement unexpectedly allocated glyph textures")
	}
}

func measureFontMemoryLayers(t *testing.T, r *fontMemoryRecorder, options Options) {
	t.Helper()
	backend, err := NewWithOptions(160, 80, 1.25, options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(backend.Close)
	var layers []*Backend
	for range 2 {
		layer, err := backend.NewLayer(80, 40)
		if err != nil {
			t.Fatal(err)
		}
		b := layer.(*Backend)
		t.Cleanup(b.Close)
		if b.text != backend.text {
			t.Fatal("layer does not share font cache")
		}
		layers = append(layers, b)
	}
	shapeFontMemoryWorkload(t, backend.text, options)
	r.sample(t, "loaded")
	r.sources(t, backend.text)
	backend.Close()
	r.sample(t, "parent-closed")
	shapeFontMemoryWorkload(t, layers[0].text, options)
	layers[0].Close()
	r.sample(t, "first-layer-closed")
	layers[1].Close()
	r.sample(t, "closed")
	runtime.KeepAlive(layers)
}

func parseFontMemoryResult(t *testing.T, output []byte) fontMemoryResult {
	t.Helper()
	var result fontMemoryResult
	for line := range strings.SplitSeq(string(output), "\n") {
		if data, ok := strings.CutPrefix(line, "FONT_MEMORY_RESULT:"); ok {
			if err := json.Unmarshal([]byte(data), &result); err != nil {
				t.Fatal(err)
			}
		}
		if strings.HasSuffix(line, "maximum resident set size") {
			value := strings.Fields(line)[0]
			rss, err := strconv.ParseUint(value, 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			result.PeakRSSBytes = rss
		}
	}
	if result.Scenario == "" || result.PeakRSSBytes == 0 {
		t.Fatalf("missing measurement result or peak RSS: %s", output)
	}
	return result
}
