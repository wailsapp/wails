package gallery

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The layout instructions gate.
//
// Wall time varies tens of percent under load; the instructions a layout
// retires vary by a few. TestLayoutInstructionsGate lays out each subject
// below as the matching benchmark does and counts the user-space
// instructions the laying-out thread retires, with the garbage collector
// and the memory limit off and the goroutine locked to its thread. Each
// row keeps its least count per layout over layoutGateReps passes, and the
// gate fails when one moves more than layoutGateTolerance from the baseline
// in layoutGateBaselineFile, either way: a baseline left high after a gain
// would let as large a loss back in. Re-record it on purpose, saying why in
// the commit:
//
//	FLUIDUI_RECORD_LAYOUT_INST=1 go test -count=1 -run '^TestLayoutInstructionsGate$' ./internal/fluidui/gallery/
//
// Instructions depend on the CPU, the Go toolchain and the architecture, so
// the baseline names them and the gate skips elsewhere. It also skips where
// the process can't count its own instructions (no perf_event_open, as in
// most containers), under the race detector and coverage, and under a
// FLUIDUI_VERIFY_* mode, which measures again on purpose.

const (
	layoutGateBaselineFile = "testdata/layout-inst/baseline.json"
	layoutGateRecordEnv    = "FLUIDUI_RECORD_LAYOUT_INST"
	layoutGateTolerance    = 0.05 // a row fails past ±5% of its baseline
	layoutGateReps         = 3    // passes counted; the least is kept
	layoutGatePass         = 4    // layouts a pass (even, so an alternating row's two sizes count alike)
)

type layoutGateMachine struct {
	CPU    string `json:"cpu"`
	Go     string `json:"go"`
	GOARCH string `json:"goarch"`
}

type layoutGateBaseline struct {
	Machine layoutGateMachine `json:"machine"`
	Rows    map[string]uint64 `json:"rows"` // instructions per layout, by row
}

func layoutGateThisMachine() layoutGateMachine {
	cpu := "unknown"
	if info, err := os.ReadFile("/proc/cpuinfo"); err == nil {
		for _, line := range strings.Split(string(info), "\n") {
			if name, ok := strings.CutPrefix(line, "model name"); ok {
				cpu = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(name), ":"))
				break
			}
		}
	}
	return layoutGateMachine{CPU: cpu, Go: runtime.Version(), GOARCH: runtime.GOARCH}
}

// layoutGateSubject builds one page to lay out.
type layoutGateSubject struct {
	name     string
	build    func() *UI
	viewport Rect
}

// Pages of absolutely placed widgets, such as Gallery, retire too few
// instructions a layout to gate within a few percent; these are all flex.
func layoutGateSubjects() []layoutGateSubject {
	theme := NeutralLight()
	page := func(f func(Theme) (*UI, func(*Renderer))) func() *UI {
		return func() *UI { app, _ := f(theme); return app }
	}
	return []layoutGateSubject{
		{"flex", page(FlexGallery), Rect{W: 1440, H: 900}},
		{"table-200", layoutGateTable, Rect{W: 1280, H: 800}},
		{"prose", layoutGateProse, Rect{W: 960, H: 720}},
	}
}

// layoutGateTable is a scrolling table of 200 rows of five text cells.
func layoutGateTable() *UI {
	app := NewUI()
	add := func(w *Widget) { galleryAdd(app, w) }
	add(&Widget{ID: "root", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Padding: AllEdges(16), Gap: 8}})
	add(&Widget{ID: "title", Parent: "root", Kind: TextKind, Text: "Customers", Size: 20, Weight: 600, Flex: &FlexStyle{NoShrink: true}})
	add(&Widget{ID: "body", Parent: "root", Kind: ScrollAreaKind, Bounds: Rect{W: 300, H: 200}, Flex: &FlexStyle{Grow: 1, Basis: Px(0)}})
	add(&Widget{ID: "rows", Parent: "body", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Width: Percent(100)}})
	cells := []string{"Katherine Johnson", "katherine.johnson@example.com", "Active", "12 March 2026, 9:41 am", "1,204.50"}
	for row := range 200 {
		id := fmt.Sprintf("row-%d", row)
		add(&Widget{ID: id, Parent: "rows", Kind: FlexKind, Flex: &FlexStyle{Gap: 12, Padding: Edges{Top: 6, Bottom: 6}, AlignItems: AlignCenter}})
		for column, text := range cells {
			add(&Widget{ID: fmt.Sprintf("%s-%d", id, column), Parent: id, Kind: TextKind, Text: text, Flex: &FlexStyle{Grow: 1, Basis: Px(0), MinWidth: Px(48)}})
		}
	}
	return app
}

// layoutGateProse is a column of wrapping paragraphs beside a fixed panel.
func layoutGateProse() *UI {
	app := NewUI()
	add := func(w *Widget) { galleryAdd(app, w) }
	add(&Widget{ID: "root", Kind: FlexKind, Flex: &FlexStyle{Padding: AllEdges(24), Gap: 24}})
	add(&Widget{ID: "aside", Parent: "root", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Width: Px(220), Gap: 8, NoShrink: true}})
	for i := range 12 {
		add(&Widget{ID: fmt.Sprintf("link-%d", i), Parent: "aside", Kind: ButtonKind, Text: fmt.Sprintf("Section %d", i+1), Variant: Ghost})
	}
	add(&Widget{ID: "article", Parent: "root", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Grow: 1, Basis: Px(0), Gap: 12}})
	words := strings.Fields("Layout measures every container from its leaves up, wraps each paragraph at the width it is offered and places the children of every flex line in turn, so a long article exercises text wrapping as much as flex placement.")
	for i := range 40 {
		n := 12 + (i*7)%24
		text := strings.Join(slices.Repeat(words, 2)[i%len(words):i%len(words)+n], " ")
		add(&Widget{ID: fmt.Sprintf("para-%d", i), Parent: "article", Kind: TextKind, Text: text})
	}
	return app
}

// layoutGateMeasurers are the text measurers rows lay out with: a fixed
// stub, and a renderer over a recording GPU backend.
var layoutGateMeasurers = []string{"stub", "renderer"}

func layoutGateMeasure(tb testing.TB, app *UI, measurer string, viewport Rect) {
	tb.Helper()
	switch measurer {
	case "stub":
		app.MeasureWidget = func(w *Widget) (float64, float64) {
			return 7 * float64(len(w.Text)), 22
		}
	case "renderer":
		backend := &recordingGPU{width: int(viewport.W), height: int(viewport.H), scale: 1, opacity: 1}
		r, err := NewGPURenderer(uihost.Key{}, int(viewport.W), int(viewport.H), 1, NeutralLight(), backend)
		if err != nil {
			tb.Fatal(err)
		}
		tb.Cleanup(r.Close)
		app.MeasureWidget = r.MeasureWidget
	}
}

// layoutGateRow is one row: its setup lays the page out as its benchmark
// does before the timer starts and returns the layout for step i of a pass.
type layoutGateRow struct {
	name  string
	setup func(tb testing.TB) func(i int) error
}

func layoutGateRows() []layoutGateRow {
	var rows []layoutGateRow
	for _, s := range layoutGateSubjects() {
		for _, m := range layoutGateMeasurers {
			prepare := func(tb testing.TB) *UI {
				app := s.build()
				layoutGateMeasure(tb, app, m, s.viewport)
				for range 2 {
					if err := app.Layout(s.viewport); err != nil {
						tb.Fatal(err)
					}
				}
				return app
			}
			rows = append(rows,
				// The same viewport every frame: an idle or animating window.
				layoutGateRow{"Layout/" + s.name + "/" + m, func(tb testing.TB) func(int) error {
					app := prepare(tb)
					return func(int) error { return app.Layout(s.viewport) }
				}},
				// A new width every layout: a live window resize.
				layoutGateRow{"ResizeLayout/" + s.name + "/" + m, func(tb testing.TB) func(int) error {
					app := prepare(tb)
					return func(i int) error {
						v := s.viewport
						v.W -= float64(8 * (1 + i))
						return app.Layout(v)
					}
				}},
				// Two widths in turn: a host laying out at two sizes a frame.
				layoutGateRow{"AlternateLayout/" + s.name + "/" + m, func(tb testing.TB) func(int) error {
					app := prepare(tb)
					return func(i int) error {
						v := s.viewport
						if i%2 == 1 {
							v.W = math.Round(v.W * .75)
						}
						return app.Layout(v)
					}
				}},
			)
		}
	}
	return rows
}

// layoutGateCount is the least instructions per layout a row retires over
// layoutGateReps passes, after one pass to warm it.
func layoutGateCount(tb testing.TB, layout func(int) error) uint64 {
	tb.Helper()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	defer debug.SetMemoryLimit(debug.SetMemoryLimit(math.MaxInt64))
	pass := func() error {
		for i := range layoutGatePass {
			if err := layout(i); err != nil {
				return err
			}
		}
		return nil
	}
	if err := pass(); err != nil {
		tb.Fatal(err)
	}
	least := uint64(math.MaxUint64)
	for range layoutGateReps {
		runtime.GC()
		var err error
		n, cerr := threadInstructions(func() { err = pass() })
		if err != nil {
			tb.Fatal(err)
		}
		if cerr != nil {
			tb.Fatalf("counting a pass's instructions: %v", cerr)
		}
		least = min(least, n/layoutGatePass)
	}
	return least
}

// layoutGateSkipReason is why the gate can't count here, or "".
func layoutGateSkipReason() string {
	if layoutGateRace {
		return "the race detector adds instructions to every memory access"
	}
	if testing.CoverMode() != "" {
		return "coverage counters add instructions to every block"
	}
	for _, kv := range os.Environ() {
		if name, value, _ := strings.Cut(kv, "="); strings.HasPrefix(name, "FLUIDUI_VERIFY_") && value != "" && value != "0" {
			return name + " measures again on purpose"
		}
	}
	if _, err := threadInstructions(func() {}); err != nil {
		return "instructions aren't counted here (perf_event_open: " + err.Error() + ")"
	}
	return ""
}

// TestLayoutInstructionsGate: no layout row's instructions per layout move
// more than layoutGateTolerance from the recorded baseline.
func TestLayoutInstructionsGate(t *testing.T) {
	if reason := layoutGateSkipReason(); reason != "" {
		t.Skip("layout instructions not gated: " + reason)
	}
	here := layoutGateThisMachine()
	record := os.Getenv(layoutGateRecordEnv) == "1"
	var baseline layoutGateBaseline
	if !record {
		data, err := os.ReadFile(layoutGateBaselineFile)
		if err != nil {
			t.Fatalf("no baseline (%v): record one with %s=1", err, layoutGateRecordEnv)
		}
		if err := json.Unmarshal(data, &baseline); err != nil {
			t.Fatalf("%s: %v", layoutGateBaselineFile, err)
		}
		if baseline.Machine != here {
			t.Skipf("layout instructions not gated: the baseline was recorded on %+v and this is %+v; re-record it with %s=1 to gate here", baseline.Machine, here, layoutGateRecordEnv)
		}
	}
	got := map[string]uint64{}
	var failed []string
	rows := layoutGateRows()
	registered := map[string]bool{}
	for _, row := range rows {
		registered[row.name] = true
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			n := layoutGateCount(t, row.setup(t))
			got[row.name] = n
			if record {
				t.Logf("%d instructions a layout", n)
				return
			}
			want, ok := baseline.Rows[row.name]
			if !ok {
				failed = append(failed, row.name)
				t.Errorf("%d instructions a layout, and no baseline for this row: re-record with %s=1", n, layoutGateRecordEnv)
				return
			}
			change := float64(n)/float64(want) - 1
			t.Logf("%d instructions a layout, %+.2f%% on the baseline's %d", n, 100*change, want)
			if math.Abs(change) > layoutGateTolerance {
				failed = append(failed, row.name)
				t.Errorf("%d instructions a layout, %+.1f%% on the baseline's %d (more than ±%.0f%%)", n, 100*change, want, 100*layoutGateTolerance)
			}
		})
	}
	if record {
		if t.Failed() || len(got) != len(rows) {
			t.Fatalf("recorded %d of %d rows: the baseline is kept until a whole run records every row", len(got), len(rows))
		}
		data, err := json.MarshalIndent(layoutGateBaseline{Machine: here, Rows: got}, "", "\t")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(layoutGateBaselineFile, append(data, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("recorded %d rows in %s", len(got), layoutGateBaselineFile)
		return
	}
	var stale []string
	for name := range baseline.Rows {
		if !registered[name] {
			stale = append(stale, name)
		}
	}
	slices.Sort(stale)
	if len(stale) > 0 {
		t.Errorf("the baseline has rows no subject lays out: %s; re-record with %s=1", strings.Join(stale, ", "), layoutGateRecordEnv)
	}
	if len(failed) > 0 {
		t.Errorf("%d rows moved: %s. If layout's work changed on purpose, re-record the baseline with %s=1 and say why in the commit; otherwise find what made layout slower", len(failed), strings.Join(failed, ", "), layoutGateRecordEnv)
	}
}

// BenchmarkLayoutGate times the gate's rows.
func BenchmarkLayoutGate(b *testing.B) {
	for _, row := range layoutGateRows() {
		b.Run(row.name, func(b *testing.B) {
			layout := row.setup(b)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if err := layout(i % layoutGatePass); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
