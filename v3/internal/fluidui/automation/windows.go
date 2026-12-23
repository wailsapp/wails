package automation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// ClipboardEnv set to "system" makes a development run's windows use the system
// clipboard. Otherwise each window's clipboard is private to its automation session
// (so a test touches nothing), and text copied outside the app cannot be pasted in.
const ClipboardEnv = "WAILS_FLUIDUI_MCP_CLIPBOARD"

// The tools a development run adds to a Session's own.
const (
	traceTool        = "view_trace"
	windowsTool      = "windows"
	selectWindowTool = "select_window"
)

// Windows is the one MCP endpoint of a development run, however many windows it
// opens. Each window has a Session of its own, and the Session's tools act on the
// selected window: the first to open, until select_window chooses another or the
// selected one closes. The recording belongs to the process, so view_trace reads it
// whichever window is selected.
//
// The zero value is ready to use. It serves from when its first window attaches
// until its last one detaches.
type Windows struct {
	mu       sync.Mutex
	open     []*Window
	selected *Window
	opened   int
	server   *http.Server
	address  net.Addr
	// announced is that this server's address has been logged.
	announced bool
	// passed is that a window has started, so the address is to be logged once it is had.
	passed bool
	// waiting is that the address is still another process's: see serve.
	waiting bool
}

// Window is one window of a development run, for the host to run on its render
// thread as it would a Session.
type Window struct {
	*Session
	id, title   string
	closeWindow func()
	owner       *Windows
	// Raise is how raise_window brings the window forward. It runs on a goroutine
	// of its own.
	Raise func()
}

// Serving says that this window can be driven, which logs the address for the first
// that can. Until a window has a device that passed, a client would be reaching a
// server that goes with the refusal.
func (w *Window) Serving() {
	owner := w.owner
	owner.mu.Lock()
	defer owner.mu.Unlock()
	owner.passed = true
	if owner.server != nil && !owner.announced {
		owner.announced = true
		log.Printf("View automation: http://%s/mcp", owner.address)
	}
}

// Invoke is Session.Invoke, except that a window which isn't drawing is raised or
// closed at once: it would never run the Update that carries those out.
func (w *Window) Invoke(ctx context.Context, method string, args json.RawMessage) (Reply, error) {
	if _, stalled := w.stallAge(); stalled {
		switch {
		case method == "raise_window" && w.Raise != nil:
			if err := decode(args, &struct{}{}); err != nil {
				return Reply{}, err
			}
			go w.Raise()
			return Reply{Data: raiseReply}, nil
		case method == "close_window" && w.closeWindow != nil:
			if err := decode(args, &struct{}{}); err != nil {
				return Reply{}, err
			}
			go w.closeWindow()
			return Reply{}, nil
		}
	}
	return w.Session.Invoke(ctx, method, args)
}

// Update is Session.Update, and carries out a close_window that it heard.
func (w *Window) Update(app *fluidui.UI) bool {
	changed := w.Session.Update(app)
	if w.TakeCloseRequest() && w.closeWindow != nil {
		go w.closeWindow()
	}
	if w.TakeRaiseRequest() && w.Raise != nil {
		go w.Raise()
	}
	return changed
}

// Attach adds a window, starting the server if it is the first. address must be a
// loopback address. closeWindow is how close_window closes it, and runs on a
// goroutine of its own. stop detaches the window, and belongs after its render loop
// has ended.
func (w *Windows) Attach(address, title string, closeWindow func()) (window *Window, stop func(), err error) {
	if err := checkLoopback(address); err != nil {
		return nil, nil, err
	}
	captureLogs()
	session, err := NewSession("")
	if err != nil {
		return nil, nil, err
	}
	session.RealClipboard = strings.EqualFold(os.Getenv(ClipboardEnv), "system")
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.open) == 0 {
		if err := w.serve(address); err != nil {
			_ = session.Close()
			return nil, nil, err
		}
	}
	w.opened++
	window = &Window{Session: session, id: strconv.Itoa(w.opened), title: title, closeWindow: closeWindow, owner: w}
	w.open = append(w.open, window)
	if w.selected == nil {
		w.selected = window
	}
	return window, sync.OnceFunc(func() { w.detach(window) }), nil
}

func checkLoopback(address string) error {
	host, _, err := net.SplitHostPort(address)
	if ip := net.ParseIP(host); err != nil || ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("%s must be a loopback address such as 127.0.0.1:8765", viewtrace.AutomationEnv)
	}
	return nil
}

// addressWait is how long a window waits for an address another process is leaving.
const addressWait = 30 * time.Second

// addressInUse reports a listen refused because something holds the address. Windows
// has a number of its own for it.
func addressInUse(err error) bool {
	return errors.Is(err, syscall.EADDRINUSE) || errors.Is(err, syscall.Errno(10048))
}

// serve starts the server. wails3 dev starts a rebuilt application before it stops the
// last one, which still has the address, so one that is held is waited for while the
// window gets on with opening.
func (w *Windows) serve(address string) error {
	if w.waiting {
		return nil
	}
	listener, err := net.Listen("tcp", address)
	if addressInUse(err) {
		log.Printf("view automation: %s is in use; waiting up to %s for the previous run to exit", address, addressWait)
		w.waiting = true
		go w.serveOnceLeft(address)
		return nil
	}
	if err != nil {
		return err
	}
	w.start(listener)
	return nil
}

func (w *Windows) start(listener net.Listener) {
	server := &http.Server{Handler: HTTPHandler(w), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: time.Minute}
	w.server, w.address = server, listener.Addr()
	go func() {
		if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			log.Printf("view automation: %v", err)
		}
	}()
}

// serveOnceLeft takes the address when its last holder lets go, and says so if a
// window has passed by then. It gives up when the windows have closed.
func (w *Windows) serveOnceLeft(address string) {
	for deadline := time.Now().Add(addressWait); ; {
		time.Sleep(50 * time.Millisecond)
		listener, err := net.Listen("tcp", address)
		w.mu.Lock()
		switch {
		case len(w.open) == 0:
			if err == nil {
				_ = listener.Close()
			}
		case err == nil:
			w.start(listener)
			if w.passed {
				w.announced = true
				log.Printf("View automation: http://%s/mcp", w.address)
			}
		case addressInUse(err) && time.Now().Before(deadline):
			w.mu.Unlock()
			continue
		default:
			log.Printf("view automation: %v", err)
		}
		w.waiting = false
		w.mu.Unlock()
		return
	}
}

func (w *Windows) detach(window *Window) {
	w.mu.Lock()
	w.open = slices.DeleteFunc(w.open, func(other *Window) bool { return other == window })
	if w.selected == window {
		w.selected = nil
		if len(w.open) > 0 {
			w.selected = w.open[0]
		}
	}
	var server *http.Server
	if len(w.open) == 0 {
		w.passed = false
	}
	if len(w.open) == 0 && w.server != nil {
		server, w.server = w.server, nil
		if !w.announced {
			log.Printf("View automation: not serving, as no window started")
		}
		w.announced = false
	}
	w.mu.Unlock()
	if server != nil {
		_ = server.Close()
	}
	_ = window.Session.Close()
}

// Address is where the server is listening, or nil.
func (w *Windows) Address() net.Addr {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.server == nil {
		return nil
	}
	return w.address
}

func (w *Windows) target() (*Window, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.selected == nil {
		return nil, errors.New("no window is open")
	}
	return w.selected, nil
}

// AutomationTools adds what belongs to the run rather than to one window.
func (w *Windows) AutomationTools() []ToolDefinition {
	tools := []ToolDefinition{
		{Name: windowsTool, ReadOnly: true, Description: "List this application's open windows, and say which one the other tools act on. That is the first to open, unless select_window chose another.",
			Schema: json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`)},
		{Name: selectWindowTool, Description: "Choose the window the other tools act on, by the id from windows. If it closes, they move to the first window still open.",
			Schema: json.RawMessage(`{"type":"object","properties":{"id":{"type":"string","minLength":1}},"required":["id"],"additionalProperties":false}`)},
		logsDefinition(),
	}
	if viewtrace.Current() == nil {
		return tools
	}
	return append(tools, ToolDefinition{
		Name: traceTool, ReadOnly: true,
		Description: "Read the recording of this run: control events, actions, property changes with before and after values, component events and reloads, each naming the sequence number of its cause. Pass the previous reply's next as since to read on.",
		Schema:      json.RawMessage(fmt.Sprintf(`{"type":"object","properties":{"since":{"type":"integer","minimum":0,"description":"Return records after this sequence number."},"limit":{"type":"integer","minimum":1,"maximum":%d}},"additionalProperties":false}`, viewtrace.MaxPage)),
	})
}

// Invoke runs what belongs to the run here, as reading it needs no render thread,
// and hands the rest to the selected window.
func (w *Windows) Invoke(ctx context.Context, method string, args json.RawMessage) (Reply, error) {
	switch method {
	case windowsTool:
		return Reply{Data: w.list()}, decode(args, &struct{}{})
	case selectWindowTool:
		return w.selectWindow(args)
	case traceTool:
		return readTrace(args)
	case logsTool:
		return readLogs(args)
	}
	window, err := w.target()
	if err != nil {
		return Reply{}, err
	}
	return window.Invoke(ctx, method, args)
}

// ReadResource finds a capture in whichever window made it.
func (w *Windows) ReadResource(ctx context.Context, uri string) (Resource, error) {
	w.mu.Lock()
	open := slices.Clone(w.open)
	w.mu.Unlock()
	for _, window := range open {
		if resource, err := window.ReadResource(ctx, uri); err == nil {
			return resource, nil
		}
	}
	return Resource{}, errors.New("capture not found")
}

type windowInfo struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Selected bool   `json:"selected"`
}

func (w *Windows) list() map[string][]windowInfo {
	w.mu.Lock()
	defer w.mu.Unlock()
	windows := make([]windowInfo, 0, len(w.open))
	for _, window := range w.open {
		windows = append(windows, windowInfo{ID: window.id, Title: window.title, Selected: window == w.selected})
	}
	return map[string][]windowInfo{"windows": windows}
}

func (w *Windows) selectWindow(args json.RawMessage) (Reply, error) {
	var choice struct {
		ID string `json:"id"`
	}
	if err := decode(args, &choice); err != nil {
		return Reply{}, err
	}
	w.mu.Lock()
	i := slices.IndexFunc(w.open, func(window *Window) bool { return window.id == choice.ID })
	if i >= 0 {
		w.selected = w.open[i]
	}
	w.mu.Unlock()
	if i < 0 {
		return Reply{}, fmt.Errorf("no open window has the id %q", choice.ID)
	}
	return Reply{Data: w.list()}, nil
}

func readTrace(args json.RawMessage) (Reply, error) {
	var query struct {
		Since uint64 `json:"since"`
		Limit int    `json:"limit"`
	}
	if err := decode(args, &query); err != nil {
		return Reply{}, err
	}
	session := viewtrace.Current()
	if session == nil {
		return Reply{}, errors.New("this run is not recording")
	}
	return Reply{Data: session.Recorder.Since(query.Since, query.Limit)}, nil
}
