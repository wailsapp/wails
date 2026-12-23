package gpudraw

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
)

// TestFontStartupProfile isolates fontscan's process-global first discovery.
// Opt in with FLUIDUI_FONT_STARTUP_PROFILE=1; run the compiled test from gpudraw.
// FLUIDUI_FONT_STARTUP_REPORT optionally saves the eight measured results.
// FLUIDUI_FONT_STARTUP_HEAP_DIR writes <workload>.heap to an existing directory
// after the timed phases and memory sample, while the font cache is still live.
// Empty versus prepopulated discovery indexes do not imply cold versus warm
// physical disk caches. GC and ps sampling occur only after all timed phases.
func TestFontStartupProfile(t *testing.T) {
	if os.Getenv("FLUIDUI_FONT_STARTUP_PROFILE") != "1" {
		t.Skip("set FLUIDUI_FONT_STARTUP_PROFILE=1 for fresh-process startup measurements")
	}
	if runtime.GOOS != "darwin" {
		t.Skip("external RSS measurements use macOS /usr/bin/time -l")
	}
	if workload := os.Getenv("FLUIDUI_FONT_STARTUP_WORKLOAD"); workload != "" {
		result := measureFontStartup(t, workload)
		data, err := json.Marshal(result)
		if err != nil {
			t.Fatal(err)
		}
		// Share the existing memory-record and time -l parsing contract.
		fmt.Printf("FONT_MEMORY_RESULT:%s\n", data)
		if result.FallbackError != "" {
			t.Error(result.FallbackError)
		}
		return
	}
	runFontStartupProcesses(t)
}

type fontStartupShape struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Glyphs int     `json:"glyphs"`
}

type fontStartupResult struct {
	fontMemoryResult
	Index            string           `json:"index"`
	IndexBytesBefore int64            `json:"index_bytes_before"`
	IndexBytesAfter  int64            `json:"index_bytes_after"`
	Constructor      time.Duration    `json:"constructor_ns"`
	FirstShape       time.Duration    `json:"first_shape_ns"`
	SecondShape      time.Duration    `json:"second_shape_ns"`
	Shape            fontStartupShape `json:"shape"`
	SelectedFiles    int              `json:"selected_file_count"`
	FallbackError    string           `json:"fallback_error"`
}

func runFontStartupProcesses(t *testing.T) {
	t.Helper()
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// A separate process prepares this index; none of its samples is included.
	warmDirectory := t.TempDir()
	fontStartupProcess(t, binary, "latin", "prime", warmDirectory)
	var results []fontStartupResult
	for _, workload := range []string{"latin", "cjk", "arabic", "emoji"} {
		empty := fontStartupProcess(t, binary, workload, "empty", t.TempDir())
		warm := fontStartupProcess(t, binary, workload, "prepopulated", warmDirectory)
		if empty.Shape != warm.Shape || !slices.Equal(empty.Files, warm.Files) {
			t.Fatalf("%s changed selected fonts or shape between empty/prepopulated indexes", workload)
		}
		results = append(results, empty, warm)
	}
	if path := os.Getenv("FLUIDUI_FONT_STARTUP_REPORT"); path != "" {
		data, err := json.MarshalIndent(results, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func fontStartupProcess(t *testing.T, binary, workload, index, directory string) fontStartupResult {
	t.Helper()
	command := exec.Command("/usr/bin/time", "-l", binary, "-test.run=^TestFontStartupProfile$", "-test.v")
	command.Env = append(os.Environ(), "FLUIDUI_FONT_STARTUP_WORKLOAD="+workload,
		"FLUIDUI_FONT_STARTUP_INDEX="+index, "FLUIDUI_FONT_STARTUP_CACHE_DIR="+directory)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("%s/%s: %v\n%s", workload, index, err, output)
	}
	memory := parseFontMemoryResult(t, output)
	var result fontStartupResult
	for line := range strings.SplitSeq(string(output), "\n") {
		if data, ok := strings.CutPrefix(line, "FONT_MEMORY_RESULT:"); ok {
			if err := json.Unmarshal([]byte(data), &result); err != nil {
				t.Fatal(err)
			}
		}
	}
	result.fontMemoryResult = memory
	t.Logf("%s/%s: constructor=%s first=%s second=%s peakRSS=%d bytes\n%s",
		workload, index, result.Constructor, result.FirstShape, result.SecondShape, result.PeakRSSBytes, output)
	return result
}

func measureFontStartup(t *testing.T, workload string) fontStartupResult {
	t.Helper()
	directory := os.Getenv("FLUIDUI_FONT_STARTUP_CACHE_DIR")
	if directory == "" {
		t.Fatal("startup child requires an isolated FLUIDUI_FONT_STARTUP_CACHE_DIR")
	}
	label := fontStartupLabel(t, workload)
	result := fontStartupResult{Index: os.Getenv("FLUIDUI_FONT_STARTUP_INDEX")}
	result.IndexBytesBefore = fontStartupIndexBytes(t, directory)
	if result.Index == "prepopulated" && result.IndexBytesBefore == 0 {
		t.Fatal("prepopulated discovery index is missing")
	}
	if result.Index == "empty" && result.IndexBytesBefore != 0 {
		t.Fatal("empty discovery directory already has an index")
	}
	// Reuse memory/file reporting only after timing. Do not call the memory
	// harness constructor, which deliberately performs GC and ps sampling.
	r := &fontMemoryRecorder{result: fontMemoryResult{Scenario: workload, GoVersion: runtime.Version()}}
	runtime.ReadMemStats(&r.initial)
	r.started = time.Now()
	started := time.Now()
	f, err := newFontCacheWithOptions(Options{SystemFonts: true, FontCacheDir: directory})
	result.Constructor = time.Since(started)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(f.close)
	started = time.Now()
	result.Shape = shapeFontStartup(f, label)
	result.FirstShape = time.Since(started)
	started = time.Now()
	second := shapeFontStartup(f, label)
	result.SecondShape = time.Since(started)
	if result.Shape != second || second.Width <= 0 || second.Glyphs == 0 {
		t.Fatalf("first/repeated shape differs or is empty: %+v / %+v", result.Shape, second)
	}
	if f.fallback.err != nil {
		result.FallbackError = f.fallback.err.Error()
	} else {
		validateFontStartupCoverage(t, f, workload, label)
	}
	r.sample(t, "startup-complete")
	r.sources(t, f)
	result.fontMemoryResult = r.result
	result.SelectedFiles = len(r.result.Files)
	result.IndexBytesAfter = fontStartupIndexBytes(t, directory)
	if directory := os.Getenv("FLUIDUI_FONT_STARTUP_HEAP_DIR"); directory != "" {
		r.writeHeap(t, directory)
	}
	runtime.KeepAlive(f)
	return result
}

func validateFontStartupCoverage(t *testing.T, f *fontCache, workload, label string) {
	t.Helper()
	if workload == "latin" {
		if supported, _ := sourceSupports(f.source, []rune(label)); !supported {
			t.Fatal("primary font does not support the Latin workload")
		}
		return
	}
	if len(f.fallback.files) == 0 || len(f.fallback.chosen) == 0 {
		t.Fatal("non-Latin workload did not select any fallback font")
	}
	for cluster, source := range f.fallback.chosen {
		if supported, _ := sourceSupports(source, []rune(cluster.text)); !supported {
			t.Fatalf("selected font does not support cluster %q", cluster.text)
		}
	}
}

func shapeFontStartup(f *fontCache, label string) fontStartupShape {
	face := f.textFace(20, 20, 400)
	width, height := text.Measure(label, face, 24)
	glyphs := text.AppendLazyGlyphs(nil, label, face, nil)
	return fontStartupShape{Width: width, Height: height, Glyphs: len(glyphs)}
}

func fontStartupLabel(t *testing.T, workload string) string {
	t.Helper()
	switch workload {
	case "latin":
		return "AV Wails Settings · café"
	case "cjk":
		return "日本語 か\u3099 カタカナ 漢字"
	case "arabic":
		return "مرحبا بالعالم"
	case "emoji":
		return "👩🏽‍💻 🇦🇺 1️⃣ ❤️ ⌚ ☕"
	default:
		t.Fatalf("unknown startup workload %q", workload)
		return ""
	}
}

func fontStartupIndexBytes(t *testing.T, directory string) int64 {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(directory, "font_index_*.cache"))
	if err != nil {
		t.Fatal(err)
	}
	var size int64
	for _, file := range files {
		info, err := os.Stat(file)
		if err != nil {
			t.Fatal(err)
		}
		size += info.Size()
	}
	return size
}
