//go:build (windows && !server) || darwin || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server) || (android && cgo)

package wailsui

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"golang.org/x/term"
)

type Metrics struct {
	Width, Height, PixelWidth, PixelHeight int
	Scale                                  float64
}

// Session owns game resources, released on the render thread before the native view.
type Session struct {
	Game gpu.Game
	// DragDrop enables native in-process drag/drop. Callbacks run
	// on the native main thread, use logical content coordinates and must not block.
	DragDrop     *DragDrop
	WindowChrome *WindowChrome
	// Accessibility opts this session into native semantic publication. The provider
	// is read on the game update goroutine after Update and layout.
	Accessibility fluidui.AccessibilityProvider
	// WebViews supplies retained system-browser regions after layout.
	WebViews fluidui.SystemWebViewProvider
	// DropFiles receives files dropped on the window from outside, on the main thread,
	// at x, y in logical pixels.
	DropFiles func(paths []string, x, y float64)
	// ContentSize is application.NativeContentOptions.ContentSize for this window.
	ContentSize func(width, height int) (int, int)
	Close       func()
}

// DragDrop bridges retained tab/workspace drag operations across native windows.
// Tokens are application-owned identifiers: reject tokens not issued by this app.
// Prepare is queried at the original pointer press after the native drag threshold.
// End runs once. dropped is the transport result, which does not prove that
// an application Drop accepted the token. Track that acknowledgement separately;
// an unacknowledged, uncancelled End can create a detached window. A source keeps
// its content until Drop or End has successfully transferred it.
type DragDrop struct {
	Prepare func(x, y float64) string
	// CanLeave reports whether the press at x, y may leave the window. Nil allows it.
	CanLeave func(x, y float64) bool
	// Label supplies a short title for the native drag preview.
	Label func(token string) string
	Over  func(token string, x, y float64) bool
	Leave func()
	Drop  func(token string, x, y float64) bool
	End   func(token string, dropped, cancelled bool)
}
type Options struct {
	Window     application.WebviewWindowOptions
	NewSession func(Metrics) (Session, error)
	// OnError receives what goes wrong with a window. A failure before any window
	// started ends the process instead, printing the reason on stderr at once and
	// again as its last words.
	OnError func(error)
	OnEvent func(*application.CustomEvent)
	// Started runs once this window's device has passed the policy, on the render
	// thread. A refusal cannot follow it.
	Started func()
	// Transparent lets what is behind the surface show where nothing is drawn.
	Transparent bool
	// Optional is a window whose failure is no reason to end the process, not even
	// before any other window started. It goes to OnError. As with any window, an
	// application that ends with its last one ends if that was it.
	Optional bool
	// KeepSize leaves a window that would size to its content at the size it has,
	// because that is a size the person chose.
	KeepSize bool
	// Sized reports the size a window got from its content, before it is shown.
	Sized func(width, height int)
	// Settle runs off the main thread as the process's last window closes, after its
	// rendering has stopped and before it goes. An application is quitting, or may be,
	// and whatever it runs at shutdown comes after this.
	Settle func()
	// FrameLimit closes after N rendered frames; zero runs continuously.
	FrameLimit int
	// ScreenshotPath captures the final native framebuffer when FrameLimit is positive.
	ScreenshotPath string
}
type Window struct {
	Native *application.WebviewWindow
	done   chan struct{}
	finish sync.Once
	mu     sync.Mutex
	err    error
	// quit ends the process, for a failure before any window started.
	quit func(error)
	// announce is Options.Started.
	announce func()
}

// window is the Window that NewWindow returns, before anything is open.
func (o Options) window(app *application.App) *Window {
	w := &Window{done: make(chan struct{}), announce: o.Started}
	if !o.Optional {
		w.quit = app.QuitWithError
	}
	return w
}

func (w *Window) Done() <-chan struct{} { return w.done }
func (w *Window) Err() error            { w.mu.Lock(); defer w.mu.Unlock(); return w.err }

// errOneWindow is a window a phone or tablet does not show. The first window is the
// screen, so another is reported and the application carries on.
var errOneWindow = errors.New("a phone or tablet shows only an application's first window")

// complete is where every window ends, on every platform. A failure before any
// window started leaves the application with nothing to show, so it ends the
// process with the reason as its last words, rather than reporting it and
// carrying on with no window.
func (w *Window) complete(err error, report func(error)) {
	w.finish.Do(func() {
		w.mu.Lock()
		w.err = err
		w.mu.Unlock()
		close(w.done)
		switch {
		case err == nil:
		case w.quit != nil && !errors.Is(err, errOneWindow) && starting.fail(err):
			go func() {
				// An empty window behind the dialog says something is still coming.
				if w.Native != nil {
					w.Native.Hide()
				}
				starting.tell()
				w.quit(err)
			}()
		case report != nil:
			report(err)
		}
	})
}

// checkDevice is the policy's verdict on the device a window was given.
var checkDevice = (*gpudevice.Policy).Verify

// verifyDevice applies the policy. After this, one window has what it needs.
func (w *Window) verifyDevice(policy *gpudevice.Policy) error {
	device, err := checkDevice(policy)
	if err != nil {
		return err
	}
	starting.started()
	log.Printf("FluidUI: %s", device)
	if w.announce != nil {
		w.announce()
	}
	return nil
}

// starting is what the windows of a process share about getting going. After a
// failure no window may touch the GPU: the process is on its way out.
var starting startState

type startState struct {
	mu      sync.Mutex
	running bool // a window has a device that passed the policy
	failure error
	told    sync.Once
}

func (s *startState) started() { s.mu.Lock(); defer s.mu.Unlock(); s.running = true }

// fail records why nothing could start, and reports whether that ends the process.
func (s *startState) fail(err error) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return false
	}
	if s.failure == nil {
		s.failure = err
	}
	return true
}

func (s *startState) err() error { s.mu.Lock(); defer s.mu.Unlock(); return s.failure }

// tell shows why nothing started, once, and returns when that has been read. It
// returns at once when nothing failed.
func (s *startState) tell() {
	if err := s.err(); err != nil {
		s.told.Do(func() { tellFailure(err) })
	}
}

// failureReadTime bounds the wait for a dialog, which might never have appeared: a
// broken process must not stay running in silence.
const failureReadTime = 5 * time.Minute

var tellFailure = showFailure

// showFailure writes the reason to stderr, first and whatever stderr is, so that it
// is there for whoever looks, even while a dialog waits. Then, for someone who
// started the application from a file manager, where nothing reads stderr, it puts
// the reason on screen. It is the application's own dialog, so it costs no
// dependency: every Wails application already links it.
func showFailure(err error) {
	terminal := reachParentTerminal()
	fmt.Fprintln(os.Stderr, err)
	if terminal || !dialogNeeded(os.Stderr, os.Getenv) {
		return
	}
	app := application.Get()
	if app == nil {
		return
	}
	var refused *gpudevice.SoftwareRefused
	if errors.As(err, &refused) && gpudevice.SoftwareAvailable() {
		offerSoftware(app, refused)
		return
	}
	read := make(chan struct{})
	dialog := app.Dialog.Error().SetTitle(app.Config().Name + " could not start").SetMessage(err.Error())
	ok := dialog.AddButton("OK").OnClick(func() { close(read) })
	dialog.SetDefaultButton(ok).SetCancelButton(ok) // so closing the dialog counts too
	heard, stop := untilSignal()
	defer stop()
	go dialog.Show() // on macOS it returns when it is answered
	select {
	case <-read:
	case <-heard:
	case <-time.After(failureReadTime):
	}
}

// ShowFailure tells someone about a window that failed while the application goes on,
// as a window that stops the application does, and returns at once.
func ShowFailure(err error) { go tellFailure(err) }

// untilSignal is a dialog's way out when nobody is there to answer it. The application
// hears SIGTERM and SIGINT too, and asks its windows to close, but a window that failed
// to start stays open until the reason has been read, which is this wait.
func untilSignal() (heard <-chan os.Signal, stop func()) {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	return signals, func() { signal.Stop(signals) }
}

// dialogNeeded reports whether a dialog can do what stderr has not: reach someone, on
// a screen, who has no other way to read the reason. It takes the safe signs that
// someone is reading already, or that nobody is at this screen. Anything else gets the
// dialog, which ends on a signal and in any case after failureReadTime.
func dialogNeeded(stderr *os.File, getenv func(string) string) bool {
	if stderrIsRead(stderr) {
		return false
	}
	if getenv("CI") != "" || getenv("SSH_CONNECTION") != "" {
		return false
	}
	return runtime.GOOS != "linux" || getenv("DISPLAY") != "" || getenv("WAYLAND_DISPLAY") != ""
}

// stderrIsRead reports whether someone will see what goes to stderr: a terminal, a
// pipe into wails3 dev, Constructor's Console or a script, or a file someone asked for
// with a redirect. A file manager leaves nothing, /dev/null, a socket to the system
// journal, or the desktop session's own log.
func stderrIsRead(stderr *os.File) bool {
	if term.IsTerminal(int(stderr.Fd())) {
		return terminalStays()
	}
	info, err := stderr.Stat()
	if err != nil {
		return false
	}
	if info.Mode()&os.ModeNamedPipe != 0 {
		return true
	}
	if info.Mode().IsRegular() {
		return !isSessionLog(openPath(stderr))
	}
	if info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	// A console is the terminal above, and Windows cannot compare NUL with itself.
	if runtime.GOOS == "windows" {
		return false
	}
	null, err := os.Stat(os.DevNull)
	return err != nil || !os.SameFile(info, null)
}

// isSessionLog recognises the file a graphical login sends the whole desktop's output
// to, such as ~/.xsession-errors or sddm's wayland-session.log. An application started
// from a menu inherits it, and nobody is reading it.
func isSessionLog(path string) bool {
	return strings.Contains(strings.ToLower(filepath.Base(path)), "session")
}

// openPath is where an open file lives, on systems that say.
func openPath(file *os.File) string {
	path, err := os.Readlink(fmt.Sprintf("/proc/self/fd/%d", file.Fd()))
	if err != nil {
		return ""
	}
	return path
}

// heldOpen keeps a window that failed to start until the reason has been read,
// because an application ends with its last window, and the dialog with it.
func heldOpen(native *application.NativeContentOptions) *application.NativeContentOptions {
	closeContent := native.Close
	native.Close = func(done func()) {
		closeContent(func() {
			go func() {
				starting.tell()
				done()
			}()
		})
	}
	return native
}

// openWindows counts the windows with a Settle that have not begun to close.
var openWindows atomic.Int64

// settledLast has the last window to close wait for settle. Closing any other window
// must not wait on work that belongs to the ones still open. Application.shouldQuit
// joins every window's Close before the first shutdown task runs, so that is the order
// on every platform, whichever way the application ended.
func settledLast(native *application.NativeContentOptions, settle func()) *application.NativeContentOptions {
	if settle == nil {
		return native
	}
	openWindows.Add(1)
	var closing atomic.Bool
	closeContent := native.Close
	native.Close = func(done func()) {
		last := !closing.Swap(true) && openWindows.Add(-1) == 0
		closeContent(func() {
			if !last {
				done()
				return
			}
			go func() {
				settle()
				done()
			}()
		})
	}
	return native
}

// guarded keeps a window from building a session once starting has failed.
func guarded(newSession func(Metrics) (Session, error)) func(Metrics) (Session, error) {
	return func(m Metrics) (Session, error) {
		if err := starting.err(); err != nil {
			return Session{}, err
		}
		return newSession(m)
	}
}

// Transparent is what the renderer asks a host before it sets up the window's surface.
func (s *surface) Transparent() bool { return s.options.Transparent }

// WindowChrome enables native move/resize gestures for frameless GPU windows, and says
// what moves a window that has lost its title bar some other way.
// Callbacks run on the native main thread, in logical content coordinates.
type WindowChrome struct {
	Frameless func() bool
	Drag      func(x, y float64) bool
}

// compositorBlurs is set where the desktop's compositor can blur what is behind a
// see-through window when asked: KWin, on Linux.
var compositorBlurs = func() bool { return false }

// CompositorBlurs reports whether a translucent window here gets the compositor's
// frosted glass behind it, which this package asks for, rather than the desktop as it
// is. macOS and Windows blur through their own backdrop options, and answer false.
func CompositorBlurs() bool { return compositorBlurs() }
