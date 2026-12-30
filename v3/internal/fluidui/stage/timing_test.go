package stage

import (
	"math"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestSyncToDisplayConfiguresFrameUpdates(t *testing.T) {
	tps, vsync := gpu.TPS(), gpu.IsVsyncEnabled()
	t.Cleanup(func() { gpu.SetTPS(tps); gpu.SetVsyncEnabled(vsync) })
	SyncToDisplay()
	if gpu.TPS() != gpu.SyncWithFPS || !gpu.IsVsyncEnabled() {
		t.Fatal("display sync must enable vsync and per-frame updates together")
	}
}

func TestInputClockTracksDisplayRatesAndBoundsPause(t *testing.T) {
	for _, hz := range []int{60, 120, 144, 240} {
		now := time.Duration(0)
		g := &Stage{UI: fluidui.NewUI(), UIClock: func() time.Duration { return now }}
		g.updateComponents()
		total := 0.
		for i := 1; i <= hz; i++ {
			now = time.Duration(i) * time.Second / time.Duration(hz)
			g.updateComponents()
			total += g.inputDelta.Seconds()
		}
		if math.Abs(total-1) > 1e-9 {
			t.Fatalf("%d Hz selection clock advances %gs in one second", hz, total)
		}
		now += time.Minute
		g.updateComponents()
		if g.inputDelta != 50*time.Millisecond {
			t.Fatal("pause caused an unbounded selection scroll")
		}
		now -= 2 * time.Minute
		g.updateComponents()
		if g.inputDelta != 0 {
			t.Fatal("backward clock produced an input delta")
		}
	}
}

func TestKeyRepeatSurvivesRefreshChangeAndRelease(t *testing.T) {
	g := &Stage{}
	if g.repeatKeyAt(fluidui.KeyLeft, 1) {
		t.Fatal("initial press repeated")
	}
	// Hold the same key while updates change from 60 Hz to 120 Hz.
	for i := 1; i <= 12; i++ {
		g.elapsed = time.Duration(i) * time.Second / 60
		if g.repeatKeyAt(fluidui.KeyLeft, i+1) {
			t.Fatal("early repeat")
		}
	}
	count := 0
	for i := 1; i <= 144; i++ {
		g.elapsed = 200*time.Millisecond + time.Duration(i)*time.Second/120
		if g.repeatKeyAt(fluidui.KeyLeft, 13+i) {
			count++
		}
	}
	if count != 31 {
		t.Fatalf("refresh change altered repeat cadence: %d", count)
	}
	if g.repeatKeyAt(fluidui.KeyLeft, 158) {
		t.Fatal("same timestamp emitted another repeat")
	}
	g.repeatKeyAt(fluidui.KeyLeft, 0)
	g.elapsed += time.Second
	if g.repeatKeyAt(fluidui.KeyLeft, 1) {
		t.Fatal("released key retained its repeat deadline")
	}
	g.elapsed += 399 * time.Millisecond
	if g.repeatKeyAt(fluidui.KeyLeft, 2) {
		t.Fatal("new press skipped its delay")
	}
	// Losing focus clears repeat state; a key held across refocus starts a new delay.
	clear(g.keyRepeats)
	g.elapsed += time.Second
	if g.repeatKeyAt(fluidui.KeyLeft, 300) {
		t.Fatal("refocus repeated a stale key immediately")
	}
}
