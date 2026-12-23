//go:build darwin || (android && cgo)

package wailsui

import (
	"errors"
	"image/color"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type scheduledGame struct {
	plainGame
	delay time.Duration
	wake  func()
}

func (g *scheduledGame) NextFrameDelay() time.Duration { return g.delay }
func (g *scheduledGame) SetFrameWake(wake func())      { g.wake = wake }

func TestRequestSchedule(t *testing.T) {
	var requests atomic.Int32
	p := &requestSchedule{request: func() { requests.Add(1) }}

	// A game that does not say when it needs frames is drawn continuously.
	p.init(&plainGame{})
	p.afterFrame()
	if requests.Load() != 1 {
		t.Fatalf("continuous game: %d requests", requests.Load())
	}

	game := &scheduledGame{delay: -1}
	p.init(game)
	if game.wake == nil {
		t.Fatal("the game was given no wake")
	}
	requests.Store(0)
	p.afterFrame() // waits for input or the game's wake
	if requests.Load() != 0 {
		t.Fatal("an idle game was drawn again")
	}
	game.wake()
	if requests.Load() != 1 {
		t.Fatal("the game's wake asked for no frame")
	}

	game.delay = 0
	p.afterFrame()
	if requests.Load() != 2 {
		t.Fatal("an animating game was not drawn again")
	}

	game.delay = time.Millisecond
	fired := make(chan struct{})
	p.request = func() { close(fired) }
	p.afterFrame()
	select {
	case <-fired:
	case <-time.After(5 * time.Second):
		t.Fatal("a delayed frame never came")
	}

	// A frame drawn before the delay replaces the timer, and closing stops it.
	game.delay = time.Hour
	p.request = func() {}
	p.afterFrame()
	first := p.timer
	p.afterFrame()
	if p.timer == first || p.timer == nil {
		t.Fatal("the next frame's timer did not replace the last")
	}
	p.close()
	if p.timer != nil {
		t.Fatal("closing left a timer")
	}
	p.request = func() { t.Fatal("a closed schedule asked for a frame") }
	p.wake()
	p.close()
}

func TestRequestScheduleWithoutHost(t *testing.T) {
	var p requestSchedule
	p.wake() // no host yet
}

func TestAndroidSettings(t *testing.T) {
	accent := uint32(0xff336699)
	p := androidSettings{
		Dark: true, Contrast: 1, ReducedMotion: true, FontScale: 1.3, Locale: "en-AU",
		FirstWeekday: 1, Hour24: true, Accent: &accent,
	}.preferences()
	want := fluidui.SystemPreferences{
		Known: fluidui.PreferenceAll, Dark: true, HighContrast: true, ReducedMotion: true, TextScale: 1.3,
		Locale: "en-AU", FirstWeekday: time.Monday, Hour24: true, Accent: color.NRGBA{0x33, 0x66, 0x99, 0xff},
	}
	if p != want {
		t.Fatalf("got %+v\nwant %+v", p, want)
	}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}

	// What the system did not say, or said out of range, stays unknown.
	p = androidSettings{Contrast: -1, FontScale: 9, FirstWeekday: 7}.preferences()
	unknown := fluidui.PreferenceHighContrast | fluidui.PreferenceTextScale | fluidui.PreferenceLocale | fluidui.PreferenceWeekStart | fluidui.PreferenceAccent
	if p.Known&unknown != 0 || p.Known != fluidui.PreferenceColorScheme|fluidui.PreferenceReducedMotion|fluidui.PreferenceHourCycle {
		t.Fatalf("known=%b", p.Known)
	}
	if p = (androidSettings{Contrast: 0}).preferences(); p.Known&fluidui.PreferenceHighContrast == 0 || p.HighContrast {
		t.Fatalf("standard contrast: %+v", p)
	}
}

func TestQueuedClipboard(t *testing.T) {
	var mu sync.Mutex
	board, held := "", false
	c := newQueuedClipboard(func() (string, bool) {
		mu.Lock()
		defer mu.Unlock()
		return board, held
	}, func(text string) {
		mu.Lock()
		defer mu.Unlock()
		board, held = text, true
	})
	var _ fluidui.AsyncClipboard = c

	if _, err := c.ReadText(); !errors.Is(err, fluidui.ErrClipboardUnavailable) {
		t.Fatalf("empty clipboard: %v", err)
	}
	// A write lands before a later read.
	for _, text := range []string{"one", "two", "雪🙂"} {
		if err := c.WriteText(text); err != nil {
			t.Fatal(err)
		}
	}
	if text, err := c.ReadText(); err != nil || text != "雪🙂" {
		t.Fatalf("text=%q err=%v", text, err)
	}
	done := make(chan string)
	c.ReadTextAsync(func(text string, err error) { done <- text })
	if text := <-done; text != "雪🙂" {
		t.Fatalf("async text=%q", text)
	}
}

func TestMobileSurfaceEnqueueWakes(t *testing.T) {
	s := &mobileSurface{}
	s.enqueue(gpu.HostInput{Kind: "key"}) // no host to wake yet
	wakes := 0
	s.wake = func() { wakes++ }
	s.enqueue(gpu.HostInput{Kind: "key"})
	if wakes != 1 || len(s.input) != 2 {
		t.Fatalf("wakes=%d input=%d", wakes, len(s.input))
	}
}
