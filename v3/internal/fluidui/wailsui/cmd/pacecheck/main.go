//go:build darwin && !ios

// Command pacecheck measures how a FluidUI window's frames follow the display, on the
// real renderer. It opens a small window that animates itself and posts no input.
//
// One run goes through: animating, animating under a flood of wakes, resizing, settled,
// hidden, minimised, covered by a second window and two windows animating together,
// and ends by closing a hidden window that was animating. -poll instead reports the
// rate of an application whose Update declares no deadline, and -capture runs a counted
// window to its end. -liveresize has a window answer as it does while an edge is being
// dragged, and checks that each size is drawn before the size has finished being set,
// which is what keeps the layer from stretching an older frame. -translucent gives the
// windows a backdrop.
//
// A frame here is a frame the renderer was asked for. The renderer can go without a
// drawable and show nothing, and the display can replace one, so this says what the
// schedule did, and not what reached the glass.
package main

import (
	"flag"
	"fmt"
	"image/color"
	"log"
	"math"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// budget is 1.5 refreshes of a 120 Hz display. A frame later than that missed one.
const budget = 12500 * time.Microsecond

// probe is one window under measurement.
type probe struct {
	view      *window.View
	win       *window.Window
	animating atomic.Bool
	updates   atomic.Int64
	ready     chan struct{}
	once      sync.Once
	mu        sync.Mutex
	frames    []time.Time  // every frame, repainted or not
	repaints  []time.Time  // frames that repainted
	motion    float64      // what the animation clock said at the last step
	width     atomic.Int64 // what the last frame was drawn for
}

func (p *probe) newView() (*window.View, error) {
	model := fluidui.NewUI()
	var phase float64
	field := fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(fluidui.Rect{X: b.X + (b.W-40)*phase, Y: b.Y, W: 40, H: b.H}, 0, color.RGBA{R: 200, G: 40, B: 40, A: 255})
	}).ID("field").OnFrame(func(seconds float64) bool {
		if !p.animating.Load() {
			return false
		}
		_, phase = math.Modf(seconds)
		p.mu.Lock()
		p.motion = seconds
		p.mu.Unlock()
		return true
	}).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(440), Height: fluidui.Px(280)})
	field.Widget.OnStepPending = p.animating.Load
	if err := model.AddTree(fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.AllEdges(20)}, field).ID("root")); err != nil {
		return nil, err
	}
	p.view = &window.View{UI: model}
	p.view.Host(uihost.Key{}).FrameObserver = func(m stage.FrameMetrics) {
		now := time.Now()
		p.width.Store(int64(m.Width))
		p.mu.Lock()
		p.frames = append(p.frames, now)
		if m.Repainted {
			p.repaints = append(p.repaints, now)
		}
		p.mu.Unlock()
		p.once.Do(func() { close(p.ready) })
	}
	return p.view, nil
}

// mark returns a function that reports what happened since it was called.
func (p *probe) mark() func() (frames, repaints []time.Time) {
	p.mu.Lock()
	f, r := len(p.frames), len(p.repaints)
	p.mu.Unlock()
	return func() ([]time.Time, []time.Time) {
		p.mu.Lock()
		defer p.mu.Unlock()
		return slices.Clone(p.frames[f:]), slices.Clone(p.repaints[r:])
	}
}

func (p *probe) lastMotion() float64 { p.mu.Lock(); defer p.mu.Unlock(); return p.motion }

// awaitFrame reports how long the next frame took to come, or false if it did not.
func (p *probe) awaitFrame(limit time.Duration) (time.Duration, bool) {
	since := p.mark()
	start := time.Now()
	for time.Since(start) < limit {
		if frames, _ := since(); len(frames) > 0 {
			return frames[0].Sub(start), true
		}
		time.Sleep(time.Millisecond)
	}
	return limit, false
}

func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	return sorted[min(len(sorted)-1, int(float64(len(sorted))*p))]
}

func intervals(times []time.Time) []time.Duration {
	if len(times) < 2 {
		return nil
	}
	gaps := make([]time.Duration, len(times)-1)
	for i := range gaps {
		gaps[i] = times[i+1].Sub(times[i])
	}
	return gaps
}

func report(label string, times []time.Time, wall time.Duration, cpu time.Duration) {
	gaps := intervals(times)
	slices.Sort(gaps)
	over := 0
	for _, gap := range gaps {
		if gap > budget {
			over++
		}
	}
	ms := func(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }
	fmt.Printf("%-24s frames=%-5d rate=%6.1f/s p50=%6.2f p95=%6.2f p99=%6.2f max=%7.2f over12.5ms=%-5d cpu=%5.1f%%\n",
		label, len(times), float64(len(times))/wall.Seconds(), ms(percentile(gaps, .5)), ms(percentile(gaps, .95)), ms(percentile(gaps, .99)),
		ms(percentile(gaps, 1)), over, 100*cpu.Seconds()/wall.Seconds())
}

func processCPU() time.Duration {
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		panic(err)
	}
	return time.Duration(usage.Utime.Nano() + usage.Stime.Nano())
}

// measure runs for d and reports the frames p saw, or only those that repainted, with
// the process's CPU.
func measure(p *probe, label string, d time.Duration, repainted bool) {
	since, cpu, start := p.mark(), processCPU(), time.Now()
	time.Sleep(d)
	frames, repaints := since()
	if repainted {
		frames = repaints
	}
	report(label, frames, time.Since(start), processCPU()-cpu)
	if !p.seen() {
		fmt.Printf("%-24s the window could not be seen as this ended\n", "")
	}
}

// seen reports whether any of the window is on screen. This Mac is shared, and another
// window that covers this one ends a measurement.
func (p *probe) seen() bool {
	var state uintptr
	application.InvokeSync(func() {
		state = objc.Send[uintptr](objc.ID(uintptr(p.win.Native.NativeWindow())), objc.RegisterName("occlusionState"))
	})
	return state&2 != 0
}

// translucent gives a window a backdrop, which moves the surface from content view to
// child of one after its first frame.
var translucent bool

func options(title string, x, grow int) application.WebviewWindowOptions {
	window := application.WebviewWindowOptions{Title: title, Width: 480 + 2*grow, Height: 320 + 2*grow, X: x - grow, Y: 200 - grow, InitialPosition: application.WindowXY}
	if translucent {
		window.Mac.Backdrop = application.MacBackdropTranslucent
	}
	return window
}

func open(app *application.App, title string, x, grow int) *probe {
	p := &probe{ready: make(chan struct{})}
	win, err := window.NewWindow(app, window.WindowOptions{Window: options(title, x, grow), NewView: p.newView, OnError: func(err error) { log.Fatal(err) }})
	if err != nil {
		log.Fatal(err)
	}
	p.win = win
	return p
}

func animate(p *probe, on bool) {
	p.animating.Store(on)
	p.view.Invalidate()
}

func run(app *application.App, seconds time.Duration) {
	a := open(app, "pacecheck", 300, 0)
	<-a.ready
	application.InvokeSync(func() { a.win.Native.Show(); a.win.Native.Focus() })
	time.Sleep(500 * time.Millisecond)

	// Animate, and check that the motion kept wall-clock time.
	animate(a, true)
	time.Sleep(100 * time.Millisecond)
	from, wall := a.lastMotion(), time.Now()
	measure(a, "animating", seconds, true)
	fmt.Printf("%-24s clock advanced %.3fs over %.3fs of real time\n", "  motion", a.lastMotion()-from, time.Since(wall).Seconds())
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err == nil {
		fmt.Printf("%-24s peak %d MiB\n", "  memory", usage.Maxrss>>20)
	}

	// Every native event wakes a frame. A flood must not add frames.
	stop := make(chan struct{})
	go func() {
		for {
			select {
			case <-stop:
				return
			case <-time.After(250 * time.Microsecond):
				a.view.Invalidate()
			}
		}
	}()
	measure(a, "animating, wake flood", 2*time.Second, true)
	close(stop)

	// A resize wakes a frame, and the frames have to go on at the new size.
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range 200 {
			application.InvokeSync(func() { a.win.Native.SetSize(480+i%40, 320+i%40) })
			time.Sleep(10 * time.Millisecond)
		}
	}()
	measure(a, "animating, resizing", 2*time.Second, true)
	<-done
	application.InvokeSync(func() { a.win.Native.SetSize(480, 320) })

	// Settled means no frames.
	animate(a, false)
	time.Sleep(time.Second)
	measure(a, "settled", 5*time.Second, false)

	// Hidden and minimised, while animating and settled.
	hideShow := func(name string, hide, show func()) {
		animate(a, true)
		time.Sleep(200 * time.Millisecond)
		application.InvokeSync(hide)
		time.Sleep(time.Second) // minimising animates
		measure(a, name+", animating", 3*time.Second, false)
		application.InvokeSync(show)
		took, ok := a.awaitFrame(3 * time.Second)
		fmt.Printf("%-24s first frame after %v ok=%t\n", "  back", took.Round(100*time.Microsecond), ok)
		time.Sleep(time.Second)
		measure(a, "  animating again", time.Second, true)
		animate(a, false)
		time.Sleep(500 * time.Millisecond)
		application.InvokeSync(hide)
		time.Sleep(time.Second)
		measure(a, name+", settled", 2*time.Second, false)
		application.InvokeSync(show)
		took, ok = a.awaitFrame(3 * time.Second)
		fmt.Printf("%-24s first frame after %v ok=%t\n", "  back", took.Round(100*time.Microsecond), ok)
		time.Sleep(500 * time.Millisecond)
	}
	hideShow("hidden", func() { a.win.Native.Hide() }, func() { a.win.Native.Show(); a.win.Native.Focus() })
	hideShow("minimised", func() { a.win.Native.Minimise() }, func() { a.win.Native.UnMinimise(); a.win.Native.Focus() })

	// A second, larger window covers the first, whose corners would otherwise show.
	animate(a, true)
	cover := open(app, "pacecheck cover", 300, 40)
	<-cover.ready
	application.InvokeSync(func() { cover.win.Native.Show(); cover.win.Native.Focus() })
	time.Sleep(time.Second)
	measure(a, "covered, animating", 3*time.Second, true)
	application.InvokeSync(func() { cover.win.Native.SetPosition(820, 200); a.win.Native.Focus() })
	took, ok := a.awaitFrame(3 * time.Second)
	fmt.Printf("%-24s first frame after %v ok=%t\n", "  uncovered", took.Round(100*time.Microsecond), ok)

	// Two windows, each on its own schedule.
	animate(cover, true)
	time.Sleep(500 * time.Millisecond)
	sinceA, sinceB, cpu, start := a.mark(), cover.mark(), processCPU(), time.Now()
	time.Sleep(3 * time.Second)
	_, repaintsA := sinceA()
	_, repaintsB := sinceB()
	wall2, spent := time.Since(start), processCPU()-cpu
	report("two windows, first", repaintsA, wall2, spent)
	report("two windows, second", repaintsB, wall2, spent)
	animate(a, false)
	time.Sleep(500 * time.Millisecond)
	measure(cover, "second window alone", 3*time.Second, true)
	animate(cover, false)
	animate(a, true)
	application.InvokeSync(func() { cover.win.Native.Close() })
	select {
	case <-cover.win.Done():
	case <-time.After(5 * time.Second):
		log.Fatal("closing the second window hung")
	}

	// Closing a hidden window that was animating must not wait for the display.
	application.InvokeSync(func() { a.win.Native.Hide() })
	time.Sleep(200 * time.Millisecond)
	started := time.Now()
	application.InvokeSync(func() { a.win.Native.Close() })
	select {
	case <-a.win.Done():
		fmt.Printf("%-24s closed in %v\n", "hidden, animating", time.Since(started).Round(100*time.Microsecond))
	case <-time.After(5 * time.Second):
		log.Fatal("closing a hidden window hung")
	}
	app.Quit()
}

// nsRect is an NSRect.
type nsRect struct{ X, Y, Width, Height float64 }

// pretendDrag has every window of this kind answer inLiveResize as it does while an edge
// is being dragged, which nothing can bring about here without posting input.
func pretendDrag(win *window.Window) {
	native := objc.ID(uintptr(win.Native.NativeWindow()))
	class := objc.Send[objc.Class](native, objc.RegisterName("class"))
	replaced := objc.NewIMP(func(objc.ID, objc.SEL) bool { return true })
	if !class.AddMethod(objc.RegisterName("inLiveResize"), replaced, "c@:") {
		log.Fatal("could not answer inLiveResize")
	}
}

// liveResize sets a window's size a refresh at a time, as a drag does, in the state a
// drag leaves it in, and fails unless each size has its frame by the time it is set.
func liveResize(app *application.App, seconds time.Duration) {
	p := open(app, "pacecheck resize", 300, 0)
	<-p.ready
	application.InvokeSync(func() { p.win.Native.Show() })
	time.Sleep(500 * time.Millisecond)
	if !p.seen() {
		log.Fatal("the window cannot be seen")
	}
	animate(p, true)
	time.Sleep(100 * time.Millisecond)
	native := objc.ID(uintptr(p.win.Native.NativeWindow()))
	resize := func(width float64) {
		frame := objc.Send[nsRect](native, objc.RegisterName("frame"))
		frame.Width = width
		objc.Send[struct{}](native, objc.RegisterName("setFrame:display:"), frame, true)
	}
	pretendDrag(p.win)
	since, cpu, start := p.mark(), processCPU(), time.Now()
	sizes, late := 0, 0
	for time.Since(start) < seconds {
		// Fast: 24 points a refresh, on a 120 Hz display.
		width := 480 + 24*(sizes%20)
		if sizes%40 >= 20 {
			width = 480 + 24*(19-sizes%20)
		}
		application.InvokeSync(func() {
			resize(float64(width))
			if p.width.Load() != int64(width) {
				late++
			}
		})
		sizes++
		time.Sleep(8 * time.Millisecond)
	}
	wall := time.Since(start)
	drawn, _ := since()
	report("live resize", drawn, wall, processCPU()-cpu)
	fmt.Printf("%-24s %d sizes, %d frames, %d sizes without a frame by the time they were set\n", "  in step", sizes, len(drawn), late)
	application.InvokeSync(func() { p.win.Native.Close() })
	select {
	case <-p.win.Done():
	case <-time.After(5 * time.Second):
		log.Fatal("the window did not close")
	}
	if late > 0 {
		os.Exit(1)
	}
	app.Quit()
}

// poll reports the rate of an application whose Update declares no deadline and
// changes nothing, and which therefore is not animating.
func poll(app *application.App) {
	p := &probe{ready: make(chan struct{})}
	win, err := window.NewWindow(app, window.WindowOptions{Window: options("pacecheck poll", 300, 0), OnError: func(err error) { log.Fatal(err) },
		NewView: func() (*window.View, error) {
			view, err := p.newView()
			if err == nil {
				view.Update = func() bool { p.updates.Add(1); return false }
			}
			return view, err
		}})
	if err != nil {
		log.Fatal(err)
	}
	p.win = win
	<-p.ready
	time.Sleep(time.Second)
	before, start := p.updates.Load(), time.Now()
	measure(p, "polling, nothing moves", 3*time.Second, false)
	fmt.Printf("%-24s %.1f updates/s\n", "  Update", float64(p.updates.Load()-before)/time.Since(start).Seconds())
	application.InvokeSync(func() { win.Native.Close() })
	<-win.Done()
	app.Quit()
}

// capture runs a counted window to its end, as -output and a shot do, and reports what
// it took and what it wrote.
func capture(app *application.App, path string) {
	p := &probe{ready: make(chan struct{})}
	win, err := window.NewWindow(app, window.WindowOptions{Window: options("pacecheck capture", 300, 0), NewView: p.newView, FrameLimit: 30, ScreenshotPath: path,
		OnError: func(err error) { log.Fatal(err) }})
	if err != nil {
		log.Fatal(err)
	}
	start := time.Now()
	select {
	case <-win.Done():
	case <-time.After(10 * time.Second):
		log.Fatal("a counted run did not finish")
	}
	info, err := os.Stat(path)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%-24s 30 frames in %v, %d bytes, err=%v\n", "capture", time.Since(start).Round(time.Millisecond), info.Size(), win.Err())
	app.Quit()
}

func main() {
	seconds := flag.Duration("animate", 6*time.Second, "how long to animate for the main measurement")
	polling := flag.Bool("poll", false, "measure a polling application instead")
	flag.BoolVar(&translucent, "translucent", false, "give the windows a backdrop")
	captured := flag.String("capture", "", "run a counted window and write this PNG")
	resizing := flag.Bool("liveresize", false, "resize a window as a drag does, and check that each size is drawn in step")
	flag.Parse()
	app := application.New(application.Options{Name: "pacecheck", Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: false}})
	go func() { time.Sleep(90 * time.Second); log.Fatal("pacecheck timed out") }()
	go func() {
		switch {
		case *captured != "":
			capture(app, *captured)
		case *polling:
			poll(app)
		case *resizing:
			liveResize(app, *seconds)
		default:
			run(app, *seconds)
		}
	}()
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
