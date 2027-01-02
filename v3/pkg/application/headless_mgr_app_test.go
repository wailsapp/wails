//go:build !ios && !android

package application

import (
	"context"
	"errors"
	"flag"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/wailsapp/wails/v3/internal/assetserver/assethttp"
	"github.com/wailsapp/wails/v3/internal/assetserver/webview"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// mgrNew calls New with no application installed, and puts the previous one
// back afterwards.
func mgrNew(t *testing.T, options Options) *App {
	t.Helper()
	previous := globalApplication
	globalApplication = nil
	t.Cleanup(func() { globalApplication = previous })
	app := New(options)
	t.Cleanup(func() {
		app.cancel()
		app.eventPayloads.close()
		app.streams.close()
	})
	return app
}

func TestHeadlessMgrNewDefaults(t *testing.T) {
	options := Options{}
	mergeApplicationDefaults(&options)
	assertSnapshot(t, "manager/application_defaults", map[string]string{
		"name": options.Name, "description": options.Description, "wndClass": options.Windows.WndClass,
	})
	custom := Options{Name: "n", Description: "d", Windows: WindowsOptions{WndClass: "w"}}
	mergeApplicationDefaults(&custom)
	if custom.Name != "n" || custom.Description != "d" || custom.Windows.WndClass != "w" {
		t.Error("explicit values overwritten")
	}

	app := mgrNew(t, Options{Transport: nullTransport{}, Assets: AssetOptions{Handler: http.NotFoundHandler()}})
	if Get() != app || New(Options{Name: "other"}) != app {
		t.Error("New did not reuse the application")
	}
	if app.Config().Name != options.Name || app.Logger == nil || app.Context().Err() != nil || app.GetPID() != os.Getpid() {
		t.Error("accessors changed")
	}
	_ = app.Capabilities()
}

type mgrService struct {
	name string
	log  *mgrLog
	fail error
	stop error
}

func (s *mgrService) ServiceName() string { return s.name }
func (s *mgrService) ServiceStartup(ctx context.Context, _ ServiceOptions) error {
	s.log.add("start " + s.name)
	return s.fail
}
func (s *mgrService) ServiceShutdown() error {
	s.log.add("stop " + s.name)
	return s.stop
}

func TestHeadlessMgrNewOptions(t *testing.T) {
	log := &mgrLog{}
	app := mgrNew(t, Options{
		Transport: nullTransport{},
		Logger:    slog.New(slog.NewTextHandler(io.Discard, nil)),
		Services:  []Service{NewService(&mgrService{name: "a", log: log})},
		KeyBindings: map[string]func(Window){
			"shift+A":  func(Window) {},
			"bogus+xx": func(Window) {},
		},
		ErrorHandler: func(err error) { log.add("error: " + err.Error()) },
		Assets: AssetOptions{
			Handler: http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
				_, _ = io.WriteString(rw, "asset")
			}),
			Middleware: func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
					rw.Header().Set("X-Middleware", "yes")
					next.ServeHTTP(rw, req)
				})
			},
		},
	})
	bindings := []string{}
	for key := range app.keyBindings {
		bindings = append(bindings, key)
	}

	served := map[string]any{}
	get := func(method, path string) {
		rw := httptest.NewRecorder()
		app.assets.ServeHTTP(rw, httptest.NewRequest(method, path, nil))
		entry := map[string]any{"status": rw.Code, "middleware": rw.Header().Get("X-Middleware")}
		if rw.Body.String() == "asset" {
			entry["asset"] = true
		}
		served[method+" "+path] = entry
	}
	get("GET", "/file")
	get("GET", "/wails/custom.js")
	get("GET", "/wails/runtime.js")
	get("GET", "/wails/transport.js")
	get("GET", eventPayloadPath+"short")
	get("GET", eventPayloadPath+strings.Repeat("a", eventPayloadIDLen))
	get("POST", eventPayloadPath+"short")
	assertSnapshot(t, "manager/new_options", map[string]any{
		"served": served, "keyBindings": bindings, "reports": log.all(),
		"eventTransports": len(app.wailsEventListeners),
	})

	app.RegisterService(NewService(&mgrService{name: "b", log: log}))
	if len(app.options.Services) != 2 {
		t.Errorf("services = %d", len(app.options.Services))
	}
	app.running = true
	app.RegisterService(NewService(&mgrService{name: "late", log: log}))
	app.running = false
	if len(app.options.Services) != 2 || !strings.Contains(strings.Join(log.all(), "\n"), "Service 'late' will not be registered") {
		t.Errorf("late registration: %v", log.all())
	}
}

func TestHeadlessMgrEventPayload(t *testing.T) {
	h := newHarness(t)
	id, ok := h.app.eventPayloads.put(7, []byte(`{"a":1}`))
	if !ok {
		t.Fatal("payload not parked")
	}
	get := func(window string) *httptest.ResponseRecorder {
		rw := httptest.NewRecorder()
		req := httptest.NewRequest("GET", eventPayloadPath+id, nil)
		req.Header.Set(webViewRequestHeaderWindowId, window)
		h.app.serveEventPayload(testAssetRW(rw), testAssetReq(req))
		return rw
	}
	if rw := get("8"); rw.Code != 404 {
		t.Errorf("other window: %d", rw.Code)
	}
	rw := get("7")
	if rw.Code != 200 || rw.Body.String() != `{"a":1}` || rw.Header().Get("Cache-Control") != "no-store" || rw.Header().Get("Content-Length") != "7" {
		t.Errorf("response: %d %q %v", rw.Code, rw.Body, rw.Header())
	}
	if rw := get("7"); rw.Code != 404 {
		t.Errorf("payload served twice: %d", rw.Code)
	}
	rw = httptest.NewRecorder()
	(&App{}).serveEventPayload(testAssetRW(rw), testAssetReq(httptest.NewRequest("GET", eventPayloadPath+id, nil)))
	if rw.Code != 404 {
		t.Errorf("no store: %d", rw.Code)
	}
}

func TestHeadlessMgrAppInternals(t *testing.T) {
	h := newHarness(t)
	reports := mgrCaptureReports(h)
	w := h.window(WebviewWindowOptions{Name: "main"})

	h.app.SetIcon([]byte{1})
	h.app.Hide()
	h.app.Show()
	dropped := make(chan []string, 1)
	w.OnWindowEvent(events.Common.WindowFilesDropped, func(e *WindowEvent) { dropped <- e.Context().DroppedFiles() })
	h.rec.Take()
	h.app.Hide()
	// Not sent through the global channel: server tests leave readers on it.
	h.app.handleDragAndDropMessage(&dragAndDropMessage{windowId: w.ID(), filenames: []string{"f"}})
	if files := mgrWait(t, dropped, "drop"); !slices.Equal(files, []string{"f"}) {
		t.Errorf("files = %v", files)
	}
	h.app.handleDragAndDropMessage(&dragAndDropMessage{windowId: 999})
	h.app.handleWindowKeyEvent(&windowKeyEvent{windowId: 999})
	h.app.handleWindowEvent(&windowEvent{WindowID: 999})
	h.app.handleWindowMessage(&windowMessage{windowId: 999})
	h.app.warning("w %d", 1)
	h.app.error("e %d", 2)

	if !h.app.shouldQuit() {
		t.Error("shouldQuit default changed")
	}
	h.app.options.ShouldQuit = func() bool { return false }
	if h.app.shouldQuit() {
		t.Error("ShouldQuit ignored")
	}

	h.app.impl = nil
	h.app.SetIcon(nil)
	h.app.Hide()
	h.app.Show()
	h.app.Quit()
	h.app.impl = h.plat

	h.snapshot("manager/app_internals", map[string]any{"calls": h.rec.Calls(), "reports": reports.all()})
	h.app.options.WarningHandler, h.app.options.ErrorHandler = nil, nil
	h.app.warning("logged")
	h.app.error("logged")
}

// mgrQuitPlatform is the mock platform application, except that destroying it
// runs the application cleanup as the real platforms do.
type mgrQuitPlatform struct {
	*mockPlatformApp
	app     *App
	log     *mgrLog
	running chan struct{}
}

func (p *mgrQuitPlatform) run() error {
	p.log.add("platform run")
	close(p.running)
	return p.mockPlatformApp.run()
}

func (p *mgrQuitPlatform) destroy() {
	p.log.add("platform destroy")
	p.app.cleanup()
	p.mockPlatformApp.destroy()
}

func TestHeadlessMgrRunServiceFailure(t *testing.T) {
	t.Setenv("FRONTEND_DEVSERVER_URL", "")
	h := newHarness(t)
	h.app.running, h.app.impl = false, nil
	reports := mgrCaptureReports(h)
	log := &mgrLog{}
	h.app.RegisterService(NewService(&mgrService{name: "one", log: log, stop: errors.New("stuck")}))
	h.app.RegisterService(NewServiceWithOptions(&mgrRouteService{log: log}, ServiceOptions{Route: "/route"}))
	h.app.RegisterService(NewServiceWithOptions(&mgrPlainService{}, ServiceOptions{Route: "/plain"}))
	h.app.RegisterService(NewService(&mgrBadService{mgrService{name: "bad", log: log, fail: errors.New("no")}}))
	h.app.RegisterService(NewService(&mgrAfterService{mgrService{name: "after", log: log}}))

	err := h.app.Run()
	if err == nil {
		t.Fatal("Run succeeded")
	}
	served := []any{}
	for _, path := range []string{"/route", "/plain"} {
		rw := httptest.NewRecorder()
		h.app.assets.ServeHTTP(rw, httptest.NewRequest("GET", path, nil))
		served = append(served, []any{rw.Code, strings.TrimSpace(rw.Body.String())})
	}
	again := h.app.Run()
	h.snapshot("manager/run_service_failure", map[string]any{
		"error": err.Error(), "secondRun": again.Error(), "log": log.all(), "reports": reports.all(),
		"routes": served, "contextCancelled": h.app.Context().Err() != nil,
		"calls": h.rec.Calls(),
	})
}

// mgrBoundService has a method to bind, so registering it twice clashes.
type mgrBoundService struct{ mgrService }

func (*mgrBoundService) Hello() {}

type mgrRouteService struct{ log *mgrLog }

func (s *mgrRouteService) ServeHTTP(rw http.ResponseWriter, _ *http.Request) {
	_, _ = io.WriteString(rw, "routed")
}

type mgrPlainService struct{}
type mgrBadService struct{ mgrService }
type mgrAfterService struct{ mgrService }

func TestHeadlessMgrRunBindFailure(t *testing.T) {
	t.Setenv("FRONTEND_DEVSERVER_URL", "")
	h := newHarness(t)
	h.app.running, h.app.impl = false, nil
	log := &mgrLog{}
	service := NewService(&mgrBoundService{mgrService{name: "dup", log: log}})
	h.app.RegisterService(service)
	h.app.RegisterService(service)
	err := h.app.Run()
	if err == nil || !strings.HasPrefix(err.Error(), "error starting service 'dup': cannot bind service methods:") {
		t.Errorf("err = %v", err)
	}
	if got := log.all(); !slices.Equal(got, []string{"start dup", "stop dup"}) {
		t.Errorf("log = %v", got)
	}
}

const mgrRunEnv = "WAILS_HEADLESS_MGR_RUN"

// mgrChild runs one test of this binary in a subprocess, merging its coverage
// into ours.
func mgrChild(t *testing.T, test, mode string) (string, error) {
	t.Helper()
	args := []string{"-test.run=^" + test + "$", "-test.count=1", "-test.v"}
	if f := flag.Lookup("test.gocoverdir"); f != nil && f.Value.String() != "" {
		args = append(args, "-test.gocoverdir="+f.Value.String())
	}
	if *updateSnapshots {
		args = append(args, "-update")
	}
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = append(os.Environ(), mgrRunEnv+"="+mode, "FRONTEND_DEVSERVER_URL=", "WAILS_INTERNAL_DEV_READY_TOKEN=")
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// App.Run starts goroutines that read the process-global channels for ever, so
// the successful lifecycle runs in a subprocess.
func TestHeadlessMgrRunLifecycle(t *testing.T) {
	for _, mode := range []string{"quit", "signal"} {
		if mode == "signal" && runtime.GOOS == "windows" {
			continue
		}
		if out, err := mgrChild(t, "TestHeadlessMgrRunChild", mode); err != nil || !strings.Contains(out, "--- PASS: TestHeadlessMgrRunChild") {
			t.Errorf("%s: %v\n%s", mode, err, out)
		}
	}
}

func TestHeadlessMgrRunChild(t *testing.T) {
	mode := os.Getenv(mgrRunEnv)
	if mode != "quit" && mode != "signal" {
		t.Skip("only runs as a subprocess of TestHeadlessMgrRunLifecycle")
	}
	log := &mgrLog{}
	raw := make(chan string, 1)
	h := newHarness(t, func(o *Options) {
		o.Icon = []byte{1, 2, 3}
		o.OnShutdown = func() { log.add("options.OnShutdown") }
		o.PostShutdown = func() { log.add("options.PostShutdown") }
		o.RawMessageHandler = func(_ Window, message string, _ *OriginInfo) { raw <- message }
		o.Services = []Service{NewService(&mgrService{name: "first", log: log})}
	})
	h.keepInstalled = true
	app := h.app
	app.running, app.impl = false, nil
	plat := &mgrQuitPlatform{mockPlatformApp: h.plat, app: app, log: log, running: make(chan struct{})}
	platformOverrides.app = func(*App) platformApp { return plat }

	app.RegisterService(NewService(&mgrAfterService{mgrService{name: "second", log: log}}))
	app.OnShutdown(nil)
	app.OnShutdown(func() {
		log.add("OnShutdown")
		// Added during shutdown: runs immediately.
		app.OnShutdown(func() { log.add("nested OnShutdown") })
	})
	menu := app.NewMenu()
	app.Menu.Set(menu)
	w := app.Window.NewWithOptions(WebviewWindowOptions{Name: "main"})
	tray := app.SystemTray.New()
	if err := app.GlobalShortcut.Register("Shift+g", func() {}); err != nil {
		t.Fatal(err)
	}
	early := make(chan struct{})
	app.dispatchOnMainThread(func() { close(early) })
	if w.impl != nil || tray.impl != nil || len(h.rec.Calls()) != 0 {
		t.Fatalf("work ran before Run: %v", h.rec.Calls())
	}

	result := make(chan error, 1)
	go func() { result <- app.Run() }()
	mgrWait(t, plat.running, "platform run")
	mgrWait(t, early, "early dispatch")
	for _, want := range []string{"window:main.run(", "tray:1.run(", "shortcut.register(", "app.setIcon(3)"} {
		mgrEventually(t, want, func() bool { return len(mgrCallsWith(h.rec.Calls(), want)) == 1 })
	}
	if got := len(mgrCallsWith(h.rec.Calls(), "app.setApplicationMenu(")); (got == 1) != (runtime.GOOS == "darwin") {
		t.Errorf("setApplicationMenu calls = %d", got)
	}
	if err := app.Run(); err == nil {
		t.Error("second Run succeeded")
	}

	// Each global channel now has a reader.
	delivered := make(chan string, 8)
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*ApplicationEvent) { delivered <- "application" })
	w.OnWindowEvent(events.Common.WindowFocus, func(*WindowEvent) { delivered <- "window" })
	w.OnWindowEvent(events.Common.WindowFilesDropped, func(*WindowEvent) { delivered <- "drop" })
	app.KeyBinding.Add("Shift+K", func(Window) {})
	item := NewMenuItem("i").OnClick(func(*Context) { delivered <- "menu" })
	applicationEvents <- newApplicationEvent(events.Common.ApplicationStarted)
	windowEvents <- &windowEvent{WindowID: w.ID(), EventID: uint(events.Common.WindowFocus)}
	menuItemClicked <- item.id
	addDragAndDropMessage(w.ID(), []string{"f"}, &DropTargetDetails{})
	windowMessageBuffer <- &windowMessage{windowId: w.ID(), message: "raw"}
	windowKeyEvents <- &windowKeyEvent{windowId: w.ID(), acceleratorString: "Shift+K"}
	request := &mgrRequest{closed: make(chan struct{})}
	webviewRequests <- &webViewAssetRequest{Request: request, windowId: w.ID(), windowName: "main"}
	got := []string{}
	for range 4 {
		got = append(got, mgrWait(t, delivered, "delivery"))
	}
	slices.Sort(got)
	if !slices.Equal(got, []string{"application", "drop", "menu", "window"}) {
		t.Errorf("delivered = %v", got)
	}
	if mgrWait(t, raw, "raw message") != "raw" {
		t.Error("raw message changed")
	}
	mgrEventually(t, "key event", func() bool {
		return len(mgrCallsWith(h.rec.Calls(), `window:main.handleKeyEvent("Shift+K")`)) == 1
	})
	mgrWait(t, request.closed, "asset request")

	if mode == "signal" {
		process, err := os.FindProcess(os.Getpid())
		if err != nil {
			t.Fatal(err)
		}
		if err := process.Signal(syscall.SIGTERM); err != nil {
			t.Fatal(err)
		}
	} else {
		app.Quit()
	}
	if err := mgrWait(t, result, "Run to return"); err != nil {
		t.Fatal(err)
	}
	app.cleanup() // a second cleanup does nothing

	assertSnapshot(t, "manager/run_lifecycle", log.all())
	if app.Context().Err() == nil {
		t.Error("context not cancelled")
	}
	if app.windows != nil || app.systemTrays != nil {
		t.Error("windows or trays survived cleanup")
	}
	if len(mgrCallsWith(h.rec.Calls(), "tray:1.destroy()")) != 1 || len(mgrCallsWith(h.rec.Calls(), "shortcut.unregisterAll()")) != 1 {
		t.Errorf("teardown calls: %v", h.rec.Calls())
	}
	// After shutdown has started, hooks run at once.
	ran := false
	app.OnShutdown(func() { ran = true })
	if !ran {
		t.Error("late OnShutdown did not run")
	}
}

func TestHeadlessMgrFatal(t *testing.T) {
	if os.Getenv(mgrRunEnv) != "" {
		t.Skip("parent only")
	}
	for mode, want := range map[string]string{
		"fatal":     "boom 1",
		"transport": "failed to start custom transport: refused",
	} {
		out, err := mgrChild(t, "TestHeadlessMgrFatalChild", mode)
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 1 || !strings.Contains(out, want) {
			t.Errorf("%s: %v\n%s", mode, err, out)
		}
	}
}

type mgrBrokenTransport struct{ nullTransport }

func (mgrBrokenTransport) Start(context.Context, *MessageProcessor) error {
	return errors.New("refused")
}

func TestHeadlessMgrFatalChild(t *testing.T) {
	handler := func(err error) { os.Stdout.WriteString("handled: " + err.Error() + "\n") }
	switch os.Getenv(mgrRunEnv) {
	case "fatal":
		h := newHarness(t)
		h.app.options.ErrorHandler = handler
		h.app.fatal("boom %d", 1)
	case "transport":
		globalApplication = nil
		New(Options{Transport: mgrBrokenTransport{}, ErrorHandler: handler})
		// fatalHandler and the ErrorHandler are in place, so New exits.
	default:
		t.Skip("only runs as a subprocess of TestHeadlessMgrFatal")
	}
}

// mgrRequest is a GET of /wails/custom.js arriving from a webview.
type mgrRequest struct {
	closed chan struct{}
}

func (r *mgrRequest) URL() (string, error)              { return "http://wails.localhost/wails/custom.js", nil }
func (r *mgrRequest) Method() (string, error)           { return "GET", nil }
func (r *mgrRequest) Header() (assethttp.Header, error) { return assethttp.Header{"X-In": {"1"}}, nil }
func (r *mgrRequest) Body() (io.ReadCloser, error)      { return assethttp.NoBody, nil }
func (r *mgrRequest) Response() webview.ResponseWriter {
	return newTestRecorderWebViewResponse()
}
func (r *mgrRequest) Close() error {
	close(r.closed)
	return nil
}

type mgrResponse struct{ *httptest.ResponseRecorder }

func (mgrResponse) Finish() error { return nil }
func (r mgrResponse) Code() int   { return r.ResponseRecorder.Code }

func TestHeadlessMgrAssetRequestWrapper(t *testing.T) {
	inner := &mgrRequest{closed: make(chan struct{})}
	r := &webViewAssetRequest{Request: inner, windowId: 3, windowName: "main"}
	url, _ := r.URL()
	method, _ := r.Method()
	header, err := r.Header()
	if err != nil {
		t.Fatal(err)
	}
	body, _ := r.Body()
	if url == "" || method != "GET" || body != assethttp.NoBody || r.Response() == nil || r.Context() != nil {
		t.Error("wrapper no longer forwards")
	}
	if header.Get(webViewRequestHeaderWindowId) != "3" || header.Get(webViewRequestHeaderWindowName) != "main" || header.Get("X-In") != "1" {
		t.Errorf("header = %v", header)
	}
	r.windowName = ""
	if header, _ := r.Header(); header.Get(webViewRequestHeaderWindowName) != "" {
		t.Error("empty window name sent")
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	<-inner.closed
}
