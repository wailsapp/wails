//go:build linux

package pulse

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/wailsapp/wails/v3/internal/report"
)

var millis = regexp.MustCompile(` *((?:\\e\[[0-9;]*m)*)\d+ms\b`)

// visible makes escape sequences readable and keeps CR distinct from CRLF.
func visible(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\x1b", `\e`)
	return strings.ReplaceAll(s, "\r", `\r`)
}

func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", "golden", name+".golden")
	got = strings.ReplaceAll(got, "\r\n", "\n")
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if w := strings.ReplaceAll(string(want), "\r\n", "\n"); w != got {
		t.Errorf("%s differs\n--- want\n%s\n--- got\n%s", path, w, got)
	}
}

func fixedCwd(t *testing.T) {
	t.Helper()
	saved := osGetwd
	osGetwd = func() (string, error) { return "/work", nil }
	t.Cleanup(func() { osGetwd = saved })
}

// testReporter builds a reporter with an 80 column terminal. Animated
// reporters have no ticker unless BuildStart starts one.
func testReporter(level report.Verbosity, profile Profile, animate bool) (*Reporter, *bytes.Buffer) {
	var buf bytes.Buffer
	return &Reporter{w: &buf, level: level, animate: animate, s: newStyler(profile), region: newLiveRegion(&buf)}, &buf
}

func stopTicker(r *Reporter) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stopTickerLocked()
}

// age backdates a running step so that durations derived from the clock print
// stably (minute formats have one second of slack).
func age(r *Reporter, id StepID, d time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if s := r.findSlotLocked(id); s != nil {
		s.startedAt = time.Now().Add(-d)
	}
	if a := r.findLocked(id); a != nil {
		a.startedAt = time.Now().Add(-d)
	}
}

func lifecycle(r *Reporter, ok bool) {
	r.BuildStart("build", "linux/amd64", 5)
	stopTicker(r)
	a := r.StepStart("linux:common:go:mod:tidy", "")
	r.StepInfo(a, "  tidying  ")
	r.StepCommand(a, "go mod tidy")
	r.StepOutput(a, "output line\n")
	r.Debug(report.DebugLine{Category: "dag", Subject: "s", Arrow: "t", Fields: []report.DebugField{{Key: "k", Val: "v"}}})
	for _, cat := range []string{"dep", "var", "execution"} {
		r.Debug(report.DebugLine{Category: cat, Subject: "s"})
	}
	r.StepEnd(a, report.StatusOK, 1500*time.Millisecond)
	b := r.ParallelStepStart("build:frontend", "Build frontend")
	c := r.ParallelStepStart("test:unit", "")
	r.ParallelStepInfo(c, "running")
	r.ParallelStepEnd(c, report.StatusCached, time.Second)
	d := r.StepStart("package:deb", "")
	r.StepEnd(d, report.StatusSkipped, time.Second)
	r.StepEnd(b, report.StatusOK, 12*time.Second)
	e := r.StepStart("sign", "Sign it")
	age(r, e, 90*time.Second)
	if ok {
		r.StepEnd(e, report.StatusOK, 2*time.Second)
	} else {
		r.ParallelStepFailed(e, report.Failure{Command: "sign app", ExitCode: 2, Output: "FAIL pass Error error ./pkg/a.go:3:4\n", Err: errors.New("exit status 2")})
	}
	// Unknown and zero ids are ignored.
	r.StepEnd(0, report.StatusOK, time.Second)
	r.StepEnd(99, report.StatusOK, time.Second)
	r.StepInfo(99, "x")
	r.StepInfo(0, "x")
	r.Artifact(report.Artifact{Path: "bin/app", Size: 3 << 20, Kind: "binary"})
	r.Artifact(report.Artifact{Path: "/abs/app.deb", Size: 512})
	r.Artifact(report.Artifact{})
	r.BuildEnd(10*time.Second, ok)
}

func TestScrollbackGolden(t *testing.T) {
	fixedCwd(t)
	for _, c := range []struct {
		name  string
		level report.Verbosity
		ok    bool
	}{
		{"plain-silent-ok", report.Silent, true}, {"plain-silent-failed", report.Silent, false},
		{"plain-normal-ok", report.Normal, true}, {"plain-verbose-failed", report.Verbose, false},
		{"plain-debug-ok", report.Debug, true},
	} {
		r, buf := testReporter(c.level, ProfileNone, false)
		lifecycle(r, c.ok)
		if r.Level() != c.level {
			t.Errorf("level = %v", r.Level())
		}
		golden(t, c.name, visible(buf.String()))
	}
}

func TestAnimatedGolden(t *testing.T) {
	fixedCwd(t)
	for _, c := range []struct {
		name    string
		level   report.Verbosity
		profile Profile
		ok      bool
	}{
		{"skeleton-truecolor-failed", report.Normal, ProfileTrueCol, false},
		{"skeleton-none-ok", report.Normal, ProfileNone, true},
		{"live-ansi256-debug-ok", report.Debug, ProfileANSI256, true},
		{"live-ansi-verbose-failed", report.Verbose, ProfileANSI, false},
	} {
		r, buf := testReporter(c.level, c.profile, true)
		lifecycle(r, c.ok)
		golden(t, c.name, millis.ReplaceAllString(visible(buf.String()), " ${1}Nms"))
	}
}

func TestHeaderVariantsGolden(t *testing.T) {
	var out strings.Builder
	for _, c := range []struct {
		verb, target string
		total        int
	}{{"build", "t", 1}, {"", "t", 0}, {"", "", 2}, {"run", "", 0}} {
		r, buf := testReporter(report.Normal, ProfileNone, false)
		r.BuildStart(c.verb, c.target, c.total)
		fmt.Fprintf(&out, "%q %q %d%s", c.verb, c.target, c.total, buf.String())
	}
	golden(t, "headers", out.String())
}

// More steps than announced grow the skeleton rather than panic.
func TestSkeletonOverflowAndCancel(t *testing.T) {
	r, buf := testReporter(report.Normal, ProfileNone, true)
	r.BuildStart("build", "t", 1)
	r.StepStart("a", "")
	b := r.StepStart("b", "")
	if len(r.slots) != 2 {
		t.Fatalf("slots = %d", len(r.slots))
	}
	r.StepEnd(b, report.StatusFailed, time.Second)
	r.BuildCanceled(time.Second)
	if r.ticker != nil || r.region.open {
		t.Error("cancel left the ticker or region active")
	}
	if strings.Contains(buf.String(), "build failed") {
		t.Error("cancel rendered a verdict")
	}
}

// Current behaviour: the ticker only repaints when the scrollback list of
// active steps is non-empty, so skeleton mode never advances its spinner or
// elapsed times between step events. Scrollback mode does.
func TestTicker(t *testing.T) {
	frame := func(level report.Verbosity) int {
		r, _ := testReporter(level, ProfileNone, true)
		r.BuildStart("build", "t", 1)
		r.StepStart("a", "")
		time.Sleep(400 * time.Millisecond)
		r.mu.Lock()
		got := r.frame
		r.mu.Unlock()
		r.BuildCanceled(0)
		return got
	}
	if got := frame(report.Normal); got != 0 {
		t.Errorf("skeleton frame = %d, behaviour changed", got)
	}
	if got := frame(report.Verbose); got == 0 {
		t.Error("scrollback spinner did not advance")
	}
}

func TestPinnedLinesGolden(t *testing.T) {
	r, _ := testReporter(report.Verbose, ProfileNone, true)
	if r.buildPinnedLocked() != nil {
		t.Error("idle region should be empty")
	}
	r.total = 4
	r.buildStart = time.Now().Add(-180 * time.Second)
	a := r.StepStart("darwin:common:compile", "")
	b := r.StepStart("b", strings.Repeat("long label ", 10))
	r.StepInfo(a, "detail")
	age(r, a, 90*time.Second)
	age(r, b, 90*time.Second)
	r.completed = []completedStep{{duration: time.Second}, {duration: time.Second}}
	r.throughput = []float64{0, 1, 2, 4}
	got := strings.Join(r.buildPinnedLocked(), "\n") + "\n--- one\n"
	r.active = r.active[:1]
	got += strings.Join(r.buildPinnedLocked(), "\n") + "\n--- skeleton\n"
	r.active[0].detail = ""
	r.skeleton = true
	r.slots = []*stepRow{
		{idx: 1, status: stepActive, name: "linux:x", detail: strings.Repeat("d", 90), startedAt: time.Now().Add(-90 * time.Second)},
		{idx: 2, status: stepOK, name: "quick", duration: 100 * time.Millisecond},
		{idx: 3, status: stepFailed, name: "bad", duration: time.Second},
		nil,
		{idx: 4},
	}
	got += strings.Join(r.buildPinnedLocked(), "\n") + "\n"
	golden(t, "pinned", got)

	// A very narrow terminal still keeps the elapsed column.
	line := r.renderActiveLine("x", &activeStep{id: 1, name: "abc", startedAt: time.Now().Add(-90 * time.Second)}, 8)
	if !strings.HasSuffix(line, " 1m30s") {
		t.Errorf("narrow line = %q", line)
	}
	r.animate = false
	if r.buildPinnedLocked() != nil {
		t.Error("non-animated reporter has a pinned region")
	}
}

func TestElapsedColourTiers(t *testing.T) {
	r, _ := testReporter(report.Normal, ProfileANSI, true)
	r.total = 1
	for _, c := range []struct {
		age  time.Duration
		want Colour
	}{{time.Second, Subtle}, {6 * time.Second, Warning}, {31 * time.Second, Failure}} {
		start := time.Now().Add(-c.age)
		for _, line := range []string{
			r.renderActiveLine("x", &activeStep{id: 1, startedAt: start}, 80),
			r.renderSlotLine("x", &stepRow{idx: 1, status: stepActive, startedAt: start}, 80),
		} {
			last := line[strings.LastIndex(line, "  ")+2:]
			if !strings.HasPrefix(last, c.want.FG(ProfileANSI)) {
				t.Errorf("age %v: elapsed = %q", c.age, last)
			}
		}
	}
}

func TestThroughputWindow(t *testing.T) {
	r, _ := testReporter(report.Normal, ProfileNone, false)
	for i := 0; i < 45; i++ {
		r.winStart = time.Now().Add(-time.Second)
		r.recordThroughputLocked()
	}
	if len(r.throughput) != 40 || r.winCount != 1 {
		t.Errorf("throughput = %d samples, count %d", len(r.throughput), r.winCount)
	}
}

func TestHelpersGolden(t *testing.T) {
	var b strings.Builder
	for _, d := range []time.Duration{0, time.Millisecond, 999 * time.Millisecond, 1500 * time.Millisecond, 59 * time.Second, 125 * time.Second, 2 * time.Hour} {
		fmt.Fprintf(&b, "dur %v=%s\n", d, fmtDur(d))
	}
	for _, n := range []int64{0, 1023, 1024, 3 << 20, 5 << 30, 1 << 40, 1 << 50, 1 << 62} {
		fmt.Fprintf(&b, "size %d=%s\n", n, humanSize(n))
	}
	for _, n := range []string{"build", "compile", "link", "lipo", "darwin:test:unit", "vet", "lint", "check", "package", "codesign", "notarize", "sign", "dmg", "deb", "rpm", "msi", "go:mod:tidy", "generate", "bindings", "install", "deps", "frontend", "common:other", "ios:android:Build"} {
		fmt.Fprintf(&b, "phase %s=%d display=%s\n", n, classifyPhase(n), displayName(n))
	}
	fmt.Fprintf(&b, "tail %q %q\n", tailLines("a\nb", 2), tailLines("a\nb\nc", 2))
	plainStyle := newStyler(ProfileNone)
	for _, ratio := range []float64{-1, 0, 0.01, 0.125, 0.3, 0.5, 0.999, 1, 2} {
		fmt.Fprintf(&b, "bar %v=%s| line=%s|\n", ratio, plainStyle.progressBar(ratio, 8), plainStyle.progressLine(ratio, 40, "3s", ""))
	}
	fmt.Fprintf(&b, "narrow=%s| eta=%s|\n", plainStyle.progressBar(0.5, 1), plainStyle.progressLine(0.5, 10, "3s", "4s"))
	for _, v := range [][]float64{nil, {0, 0}, {-1, 0, 1, 2, 4, 8}} {
		fmt.Fprintf(&b, "spark %v=%s|\n", v, plainStyle.sparkline(v))
	}
	for _, c := range []struct {
		v, max      float64
		width, rank int
	}{{1, 0, 4, 0}, {1, 1, 0, 0}, {5, 1, 4, 0}, {0.01, 1, 4, 1}, {0, 1, 4, 1}, {0.5, 1, 4, 1}} {
		fmt.Fprintf(&b, "chart %v=%s|\n", c, plainStyle.barchart(c.v, c.max, c.width, c.rank))
	}
	fmt.Fprintf(&b, "exit=%s\n", plainStyle.formatExitCode(3))
	golden(t, "helpers", b.String())
}

func TestStylesGolden(t *testing.T) {
	var b strings.Builder
	colours := []Colour{Accent, Success, Failure, Warning, Cached, Dim, Subtle}
	for _, p := range []Profile{ProfileNone, ProfileANSI, ProfileANSI256, ProfileTrueCol, Profile(9)} {
		s := newStyler(p)
		for _, c := range colours {
			fmt.Fprintf(&b, "%d fg=%q bg=%q\n", p, c.FG(p), c.BG(p))
		}
		fmt.Fprintf(&b, "%d %q %q %q %q %q %q %q\n", p, s.fg(Dim, "x"), s.bg(Dim, "x"), s.bold("x"), s.faint("x"),
			s.accentBold("x"), s.link("u", "x"), s.link("", "x"))
		fmt.Fprintf(&b, "%d rule=%q\n%d chart=%q\n%d spark=%q\n%d exit=%q\n", p, s.gradientRule("=", 3, Dim, Accent), p, s.barchart(1, 2, 4, 0), p, s.sparkline([]float64{1, 2}), p, s.formatExitCode(3))
		fmt.Fprintf(&b, "%d body=%q\n", p, s.highlightBody("FAIL ok PASS error.go:1 at src\\w.cc:50 (/abs/x.go:2) Service:3 Error", "/work"))
	}
	var none *styler
	fmt.Fprintf(&b, "nil %q %q %q %q %q %q\n", none.fg(Dim, "x"), none.bg(Dim, "x"), none.bold("x"), none.faint("x"), none.accentBold("x"), none.link("u", "x"))
	for _, h := range []string{"7d9eff", "ABCDEF", "bad"} {
		r, g, bl := hexRGB(h)
		fmt.Fprintf(&b, "%s=%s\n", h, formatRGB(r, g, bl))
	}
	golden(t, "styles", b.String())
}

func TestPanelVariantsGolden(t *testing.T) {
	fixedCwd(t)
	r, buf := testReporter(report.Normal, ProfileNone, false)
	var many []string
	for i := 0; i < 25; i++ {
		many = append(many, fmt.Sprintf("line %d", i))
	}
	r.failures = []failedStep{
		{name: "no badge", f: report.Failure{Output: "only output"}},
		{name: strings.Repeat("very-long-name-", 8), f: report.Failure{ExitCode: 1, Output: strings.Join(many, "\n")}},
		{name: "n", f: report.Failure{Err: errors.New("boom")}},
		{name: "wrapped", f: report.Failure{ExitCode: 3, Output: "out", Err: errors.New("context: exit status 3")}},
	}
	r.writeFailuresLocked()
	golden(t, "panels", buf.String())
}

func TestSummarySections(t *testing.T) {
	fixedCwd(t)
	r, buf := testReporter(report.Debug, ProfileNone, false)
	for i := 1; i <= 7; i++ {
		r.completed = append(r.completed, completedStep{name: fmt.Sprintf("step%d", i), duration: time.Duration(i) * time.Second})
	}
	r.writeSlowestLocked()
	r.writePhaseBarLocked()
	r.artifacts = []report.Artifact{{Path: strings.Repeat("p/", 50), Size: 1}}
	r.writeArtifactsLocked()
	golden(t, "summary-sections", buf.String())
	buf.Reset()
	r.completed = []completedStep{{status: report.StatusCached, duration: time.Second}}
	r.writeSlowestLocked()
	r.writePhaseBarLocked()
	if buf.Len() != 0 {
		t.Errorf("cached-only build rendered %q", buf.String())
	}
	r.total, r.completed = 1, []completedStep{{}, {}}
	if got := r.estimateETALocked(); got != "" {
		t.Errorf("eta past total = %q", got)
	}
}

func TestArtifactSizeFromDisk(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a")
	if err := os.WriteFile(path, []byte("12345"), 0o644); err != nil {
		t.Fatal(err)
	}
	r, _ := testReporter(report.Normal, ProfileNone, false)
	r.Artifact(report.Artifact{Path: path})
	r.Artifact(report.Artifact{Path: path + ".missing"})
	if len(r.artifacts) != 2 || r.artifacts[0].Size != 5 || r.artifacts[1].Size != 0 {
		t.Errorf("artifacts = %+v", r.artifacts)
	}
}

// pty returns a terminal file of the given width without touching the real one.
func pty(t *testing.T, cols uint16) *os.File {
	t.Helper()
	f, err := os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("no pty: %v", err)
	}
	t.Cleanup(func() { f.Close() })
	if err := unix.IoctlSetWinsize(int(f.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Col: cols, Row: 30}); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestDetectProfile(t *testing.T) {
	f := pty(t, 200)
	for _, c := range []struct {
		noColor, colorTerm, term string
		want                     Profile
	}{
		{"1", "truecolor", "xterm", ProfileNone}, {"", "TrueColor", "dumb", ProfileTrueCol}, {"", "24bit", "", ProfileTrueCol},
		{"", "", "xterm-256color", ProfileANSI256}, {"", "", "dumb", ProfileNone}, {"", "", "", ProfileNone},
		{"", "", "xterm-kitty", ProfileTrueCol}, {"", "", "ghostty", ProfileTrueCol}, {"", "", "alacritty", ProfileTrueCol},
		{"", "", "wezterm", ProfileTrueCol}, {"", "", "xterm", ProfileANSI},
	} {
		t.Setenv("NO_COLOR", c.noColor)
		t.Setenv("COLORTERM", c.colorTerm)
		t.Setenv("TERM", c.term)
		if got := DetectProfile(f); got != c.want {
			t.Errorf("%+v: got %v", c, got)
		}
	}
	if DetectProfile(nil) != ProfileNone {
		t.Error("nil file has colour")
	}
	r := New(f, report.Normal)
	if !r.animate || r.s.p != ProfileANSI {
		t.Errorf("New on a terminal: animate=%t profile=%v", r.animate, r.s.p)
	}
	if New(f, report.Silent).animate {
		t.Error("silent reporter animates")
	}
	if cols, _ := r.termWidthLocked(); cols != 140 {
		t.Errorf("width = %d, want cap of 140", cols)
	}
}
