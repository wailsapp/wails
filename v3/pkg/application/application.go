package application

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/internal/assetserver"
	"github.com/wailsapp/wails/v3/internal/assetserver/webview"
	"github.com/wailsapp/wails/v3/internal/capabilities"
	"github.com/wailsapp/wails/v3/pkg/updater"

	// A clear error, not hundreds, when no native backend is selected.
	_ "github.com/wailsapp/wails/v3/internal/buildguard"
)

//go:embed assets/*
var alphaAssets embed.FS

var globalApplication *App

// AlphaAssets is the default assets for the alpha application
var AlphaAssets = AssetOptions{
	Handler: BundledAssetFileServer(alphaAssets),
}

type EventListener struct {
	callback func(app *ApplicationEvent)
}

func Get() *App {
	return globalApplication
}

func New(appOptions Options) *App {
	// If we were spawned as an updater helper the process must perform the
	// swap and exit before any application machinery touches the disk. This
	// is a no-op when the sentinel env vars are absent, so normal startup is
	// unaffected.
	updater.HandleHelperMode()

	if globalApplication != nil {
		return globalApplication
	}

	mergeApplicationDefaults(&appOptions)

	result := newApplication(appOptions)
	globalApplication = result
	fatalHandler(result.handleFatalError)

	if result.Logger == nil {
		if result.isDebugMode {
			result.Logger = DefaultLogger(result.options.LogLevel)
		} else {
			result.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
		}
	}

	result.logStartup()
	result.logPlatformInfo()

	result.customEventProcessor = NewWailsEventProcessor(result.Event.dispatch)
	result.eventPayloads = newEventPayloadStore()
	// The store owns a reaper goroutine; window close only drops that window's
	// entries, so the store itself has to be shut down with the app.
	result.OnShutdown(result.eventPayloads.close)

	// Streams own session state and handler goroutines, so like the payload
	// store they are shut down with the app rather than per window.
	result.streams = newStreamManager(result)
	result.OnShutdown(result.streams.close)

	messageProc := NewMessageProcessor(result.Logger)
	result.messageProcessor = messageProc

	// Initialize transport (default to HTTP if not specified)
	transport := appOptions.Transport
	if transport == nil {
		transport = NewHTTPTransport(HTTPTransportWithLogger(result.Logger))
	}

	err := transport.Start(result.ctx, messageProc)
	if err != nil {
		result.fatal("failed to start custom transport: %w", err)
	}
	// Register shutdown task to stop transport
	result.OnShutdown(func() {
		if err := transport.Stop(); err != nil {
			result.error("failed to stop custom transport: %w", err)
		}
	})

	// Auto-wire events if transport supports event delivery
	if eventTransport, ok := transport.(WailsEventListener); ok {
		result.wailsEventListeners = append(result.wailsEventListeners, eventTransport)
	} else {
		// otherwise fallback to IPC
		result.wailsEventListeners = append(result.wailsEventListeners, &EventIPCTransport{
			app: result,
		})
	}

	middlewares := []assetserver.Middleware{
		func(next http.Handler) http.Handler {
			if m := appOptions.Assets.Middleware; m != nil {
				return m(next)
			}
			return next
		},
		func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
				path := req.URL.Path
				// Oversized events are parked host-side and fetched here rather
				// than being spliced into an evaluateJavaScript source string.
				if strings.HasPrefix(path, eventPayloadPath) {
					result.serveEventPayload(rw, req)
					return
				}
				// GoStream: the poll is held here for as long as the frontend
				// has nothing to collect. Safe because every webview request
				// gets its own goroutine (see the dispatchWorkers note in
				// assetserver_webview.go).
				if strings.HasPrefix(path, streamPath) {
					result.serveStream(rw, req)
					return
				}
				switch path {
				case "/wails/runtime.js":
					// The prelude, where there is one, picks the stream
					// transport before any module body runs. It cannot be
					// deferred to custom.js — see stream_prelude_server.go.
					err := assetserver.ServeFile(rw, path, runtimeJSWithPrelude())
					if err != nil {
						result.fatal("unable to serve runtime.js: %w", err)
					}
				case "/wails/transport.js":
					err := assetserver.ServeFile(rw, path, transport.JSClient())
					if err != nil {
						result.fatal("unable to serve transport.js: %w", err)
					}
				case "/wails/custom.js":
					// custom.js is only served in server mode.
					// Return 404 so the runtime's loadOptionalScript skips it.
					http.NotFound(rw, req)
				default:
					next.ServeHTTP(rw, req)
				}
			})
		},
	}

	if handler, ok := transport.(TransportHTTPHandler); ok {
		middlewares = append(middlewares, handler.Handler())
	}

	opts := &assetserver.Options{
		Handler:    appOptions.Assets.Handler,
		Middleware: assetserver.ChainMiddleware(middlewares...),
		Logger:     result.Logger,
	}

	if appOptions.Assets.DisableLogging {
		opts.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}

	srv, err := assetserver.NewAssetServer(opts)
	if err != nil {
		result.fatal("application initialisation failed: %w", err)
	}

	result.assets = srv
	result.assets.LogDetails()

	// If transport implements AssetServerTransport, configure it to serve assets
	if assetTransport, ok := transport.(AssetServerTransport); ok {
		err := assetTransport.ServeAssets(srv)
		if err != nil {
			result.fatal("failed to configure transport for serving assets: %w", err)
		}
		result.debug("Transport configured to serve assets")
	}

	result.bindings = NewBindings(appOptions.MarshalError, appOptions.BindAliases)
	result.options.Services = slices.Clone(appOptions.Services)

	// Process keybindings
	if result.options.KeyBindings != nil {
		result.keyBindings = processKeyBindingOptions(result.options.KeyBindings)
	}

	if appOptions.OnShutdown != nil {
		result.OnShutdown(appOptions.OnShutdown)
	}

	// Initialize single instance manager if enabled
	if appOptions.SingleInstance != nil {
		manager, err := newSingleInstanceManager(result, appOptions.SingleInstance)
		if err != nil {
			if errors.Is(err, alreadyRunningError) && manager != nil {
				err = manager.notifyFirstInstance()
				if err != nil {
					globalApplication.error("failed to notify first instance: %w", err)
				}
				os.Exit(appOptions.SingleInstance.ExitCode)
			}
			if !errors.Is(err, errSessionBusUnavailable) {
				result.fatal("failed to initialize single instance manager: %w", err)
			}
			// Without a session bus (a bare TTY, a container) the app still runs; it just cannot hand launches to
			// an earlier instance.
			fmt.Fprintf(os.Stderr, "wails: single instance disabled: %v\n", err)
		} else {
			result.singleInstanceManager = manager
		}
	}

	return result
}

func mergeApplicationDefaults(o *Options) {
	if o.Name == "" {
		o.Name = "My Wails Application"
	}
	if o.Description == "" {
		o.Description = "An application written using Wails"
	}
	if o.Windows.WndClass == "" {
		o.Windows.WndClass = "WailsWebviewWindow"
	}
}

type (
	platformApp interface {
		run() error
		destroy()
		setApplicationMenu(menu *Menu)
		name() string
		getCurrentWindowID() uint
		showAboutDialog(name string, description string, icon []byte)
		setIcon(icon []byte)
		on(id uint)
		dispatchOnMainThread(id uint)
		hide()
		show()
		getPrimaryScreen() (*Screen, error)
		getScreens() ([]*Screen, error)
		GetFlags(options Options) map[string]any
		isOnMainThread() bool
		isDarkMode() bool
		getAccentColor() string
	}

	runnable interface {
		Run()
	}
)

// Messages sent from javascript get routed here
type windowMessage struct {
	windowId   uint
	message    string
	originInfo *OriginInfo
	// childFrame is true when the platform reports that the message was posted
	// by a child frame (iframe) rather than the window's main frame. Platforms
	// that cannot identify the posting frame leave it false.
	childFrame bool
}

type OriginInfo struct {
	Origin      string
	TopOrigin   string
	IsMainFrame bool
}

var windowMessageBuffer = make(chan *windowMessage, 64)

// DropTargetDetails contains information about the HTML element
// where files were dropped (the element with data-file-drop-target attribute).
type DropTargetDetails struct {
	X          int               `json:"x"`
	Y          int               `json:"y"`
	ElementID  string            `json:"id"`
	ClassList  []string          `json:"classList"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

type dragAndDropMessage struct {
	windowId   uint
	filenames  []string
	X          int
	Y          int
	DropTarget *DropTargetDetails
}

var windowDragAndDropBuffer = make(chan *dragAndDropMessage, 5)

func addDragAndDropMessage(windowId uint, filenames []string, dropTarget *DropTargetDetails) {
	windowDragAndDropBuffer <- &dragAndDropMessage{
		windowId:   windowId,
		filenames:  filenames,
		DropTarget: dropTarget,
	}
}

var _ webview.Request = &webViewAssetRequest{}

// serveEventPayload delivers an oversized event body that was parked by
// DispatchWailsEvent. Payloads are one-shot and bound to the window they were
// dispatched to, so a stale or cross-window id simply 404s.
func (a *App) serveEventPayload(rw http.ResponseWriter, req *http.Request) {
	if a.eventPayloads == nil {
		http.NotFound(rw, req)
		return
	}

	// Read-only endpoint; anything else is not something we serve.
	if req.Method != http.MethodGet && req.Method != http.MethodHead {
		rw.Header().Set("Allow", "GET, HEAD")
		http.Error(rw, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Ids are always 32 hex chars. Checking the shape first keeps a stream of
	// junk requests from doing map work on arbitrarily long keys.
	id := strings.TrimPrefix(req.URL.Path, eventPayloadPath)
	if len(id) != eventPayloadIDLen || !isHexString(id) {
		http.NotFound(rw, req)
		return
	}

	// Bind to the requesting window where the platform tags the request.
	// Parsed at uint width so the conversion cannot truncate on 32-bit builds.
	var windowID uint
	if raw := req.Header.Get(webViewRequestHeaderWindowId); raw != "" {
		if parsed, err := strconv.ParseUint(raw, 10, strconv.IntSize); err == nil {
			windowID = uint(parsed)
		}
	}

	data, ok := a.eventPayloads.take(id, windowID)
	if !ok {
		http.NotFound(rw, req)
		return
	}

	rw.Header().Set("Content-Type", "application/json")
	rw.Header().Set("Cache-Control", "no-store")
	rw.Header().Set("Content-Length", strconv.Itoa(len(data)))
	_, _ = rw.Write(data)
}

const webViewRequestHeaderWindowId = "x-wails-window-id"
const webViewRequestHeaderWindowName = "x-wails-window-name"

type webViewAssetRequest struct {
	Request    webview.Request
	windowId   uint
	windowName string
}

var windowKeyEvents = make(chan *windowKeyEvent, 5)

type windowKeyEvent struct {
	windowId          uint
	acceleratorString string
}

func (r *webViewAssetRequest) URL() (string, error) {
	return r.Request.URL()
}

func (r *webViewAssetRequest) Method() (string, error) {
	return r.Request.Method()
}

// Context preserves native request cancellation through the header-injecting wrapper.
func (r *webViewAssetRequest) Context() context.Context {
	if contextual, ok := r.Request.(interface{ Context() context.Context }); ok {
		return contextual.Context()
	}
	return nil
}

func (r *webViewAssetRequest) Header() (http.Header, error) {
	h, err := r.Request.Header()
	if err != nil {
		return nil, err
	}

	hh := h.Clone()
	hh.Set(webViewRequestHeaderWindowId, strconv.FormatUint(uint64(r.windowId), 10))
	if r.windowName != "" {
		hh.Set(webViewRequestHeaderWindowName, r.windowName)
	}
	return hh, nil
}

func (r *webViewAssetRequest) Body() (io.ReadCloser, error) {
	return r.Request.Body()
}

func (r *webViewAssetRequest) Response() webview.ResponseWriter {
	return r.Request.Response()
}

func (r *webViewAssetRequest) Close() error {
	return r.Request.Close()
}

var webviewRequests = make(chan *webViewAssetRequest, 256)

type eventHook struct {
	callback func(event *ApplicationEvent)
}

type App struct {
	ctx                           context.Context
	cancel                        context.CancelFunc
	options                       Options
	applicationEventListeners     map[uint][]*EventListener
	applicationEventListenersLock sync.RWMutex
	applicationEventHooks         map[uint][]*eventHook
	applicationEventHooksLock     sync.RWMutex

	// Manager pattern for organized API
	Window         *WindowManager
	ContextMenu    *ContextMenuManager
	KeyBinding     *KeyBindingManager
	Browser        *BrowserManager
	Env            *EnvironmentManager
	Dialog         *DialogManager
	Event          *EventManager
	Menu           *MenuManager
	Screen         *ScreenManager
	Clipboard      *ClipboardManager
	SystemTray     *SystemTrayManager
	Autostart      *AutostartManager
	GlobalShortcut *GlobalShortcutManager
	Updater        *updater.Updater

	// Windows
	windows     map[uint]Window
	windowsLock sync.RWMutex

	// System Trays
	systemTrays      map[uint]*SystemTray
	systemTraysLock  sync.Mutex
	systemTrayID     uint
	systemTrayIDLock sync.RWMutex

	// MenuItems
	menuItems     map[uint]*MenuItem
	menuItemsLock sync.Mutex

	// Starting and running
	starting   bool
	running    bool
	runLock    sync.Mutex
	pendingRun []runnable

	// gpuWindowFailure is why a GPU window could not open before Run. runLock guards it.
	gpuWindowFailure error

	bindings *Bindings

	// platform app
	impl platformApp
	// earlyDispatch holds main-thread work sent before Run created impl; Run hands it on once impl exists.
	earlyDispatchLock sync.Mutex
	earlyDispatch     []func()

	// The main application menu (private - use app.Menu.GetApplicationMenu/SetApplicationMenu)
	applicationMenu *Menu

	clipboard            *Clipboard
	customEventProcessor *EventProcessor
	Logger               *slog.Logger

	contextMenus     map[string]*ContextMenu
	contextMenusLock sync.RWMutex

	assets *assetserver.AssetServer

	// eventPayloads holds oversized Go→JS event bodies awaiting a one-shot
	// fetch from the webview, keeping them out of evaluateJavaScript source.
	eventPayloads *eventPayloadStore

	// streams holds registered stream handlers and the per-page sessions that
	// carry their connections. See stream.go.
	streams *streamManager

	startURL string

	// Hooks
	windowCreatedCallbacks []func(window Window)
	pid                    int

	// Capabilities
	capabilities capabilities.Capabilities
	isDebugMode  bool

	// Keybindings
	keyBindings     map[string]func(window Window)
	keyBindingsLock sync.RWMutex

	// Shutdown
	performingShutdown  bool
	nativeQuitPending   atomic.Bool
	nativeQuitReady     atomic.Bool
	exitError           atomic.Pointer[error] // set by QuitWithError
	shutdownLock        sync.Mutex
	serviceShutdownLock sync.Mutex
	// cleanupRunning is held for the whole of the cleanup that won the race to start, so a caller that lost it
	// can wait for the shutdown tasks to finish (see waitForCleanup).
	cleanupRunning sync.Mutex

	// Shutdown tasks are run when the application is shutting down.
	// They are run in the order they are added and run on the main thread.
	// The application option `OnShutdown` is run first.
	shutdownTasks []func()

	// Platform-specific fields (includes signal handler on desktop)
	platformSignalHandler

	// Wails ApplicationEvent Listener related
	wailsEventListenerLock sync.Mutex
	wailsEventListeners    []WailsEventListener

	// singleInstanceManager handles single instance functionality
	singleInstanceManager *singleInstanceManager

	// messageProcessor handles runtime messages
	messageProcessor *MessageProcessor
}

func (a *App) Config() Options {
	return a.options
}

// Context returns the application context that is canceled when the application shuts down.
// This context should be used for graceful shutdown of goroutines and long-running operations.
func (a *App) Context() context.Context {
	return a.ctx
}

func (a *App) handleWarning(msg string) {
	if a.options.WarningHandler != nil {
		a.options.WarningHandler(msg)
	} else {
		a.Logger.Warn(msg)
	}
}

func (a *App) handleError(err error) {
	if a.options.ErrorHandler != nil {
		a.options.ErrorHandler(err)
	} else {
		a.Logger.Error(err.Error())
	}
}

// RegisterService appends the given service to the list of bound services.
// Registered services will be bound and initialised
// in registration order upon calling [App.Run].
//
// RegisterService will log an error message
// and discard the given service
// if called after [App.Run].
func (a *App) RegisterService(service Service) {
	a.runLock.Lock()
	defer a.runLock.Unlock()

	if a.starting || a.running {
		a.error(
			"services must be registered before running the application. Service '%s' will not be registered.",
			getServiceName(service),
		)
		return
	}

	a.options.Services = append(a.options.Services, service)
}

func (a *App) handleFatalError(err error) {
	a.handleError(&FatalError{err: err})
	os.Exit(1)
}

func (a *App) init() {
	a.ctx, a.cancel = context.WithCancel(context.Background())
	a.applicationEventHooks = make(map[uint][]*eventHook)
	a.applicationEventListeners = make(map[uint][]*EventListener)
	a.windows = make(map[uint]Window)
	a.systemTrays = make(map[uint]*SystemTray)
	a.contextMenus = make(map[string]*ContextMenu)
	a.keyBindings = make(map[string]func(window Window))
	a.Logger = a.options.Logger
	a.pid = os.Getpid()
	a.wailsEventListeners = make([]WailsEventListener, 0)

	// Initialize managers
	a.Window = newWindowManager(a)
	a.ContextMenu = newContextMenuManager(a)
	a.KeyBinding = newKeyBindingManager(a)
	a.Browser = newBrowserManager(a)
	a.Env = newEnvironmentManager(a)
	a.Dialog = newDialogManager(a)
	a.Event = newEventManager(a)
	a.Menu = newMenuManager(a)
	a.Screen = newScreenManager(a)
	a.Clipboard = newClipboardManager(a)
	a.SystemTray = newSystemTrayManager(a)
	a.Autostart = newAutostartManager(a)
	a.GlobalShortcut = newGlobalShortcutManager(a)
	a.Updater = updater.New(newUpdaterHost(a))
}

func (a *App) Capabilities() capabilities.Capabilities {
	return a.capabilities
}

func (a *App) GetPID() int {
	return a.pid
}

func (a *App) info(message string, args ...any) {
	if a.Logger != nil {
		go func() {
			defer handlePanic()
			a.Logger.Info(message, args...)
		}()
	}
}

func (a *App) debug(message string, args ...any) {
	if a.Logger != nil {
		go func() {
			defer handlePanic()
			a.Logger.Debug(message, args...)
		}()
	}
}

func (a *App) fatal(message string, args ...any) {
	err := fmt.Errorf(message, args...)
	a.handleFatalError(err)
}
func (a *App) warning(message string, args ...any) {
	msg := fmt.Sprintf(message, args...)
	a.handleWarning(msg)
}

func (a *App) error(message string, args ...any) {
	a.handleError(fmt.Errorf(message, args...))
}

// runFailed is set by a platform that has to tell its user when the application cannot start.
var runFailed func(a *App, err error)

func (a *App) Run() error {
	a.runLock.Lock()
	// Prevent double invocations.
	if a.starting || a.running {
		a.runLock.Unlock()
		return errors.New("application is running or a previous run has failed")
	}
	// Block further service registrations.
	a.starting = true
	failure := a.gpuWindowFailure
	a.runLock.Unlock()

	err := a.runOnce(failure)
	// By now the services have shut down. A panic does not get here and is reported as such.
	if err != nil && runFailed != nil {
		runFailed(a, err)
	}
	return err
}

// runOnce does the work of Run, which has made sure that this happens once. failure is that
// of a GPU window that could not open.
func (a *App) runOnce(failure error) error {
	// Ensure application context is cancelled in case of failures.
	defer a.cancel()

	// A GPU window that could not open has nobody else to tell.
	if failure != nil {
		return failure
	}

	// Call post-create hooks
	err := a.preRun()
	if err != nil {
		return err
	}

	// Built outside earlyDispatchLock: construction can call back into dispatch (an ErrorHandler, a window
	// procedure interceptor), which would wait on the lock. Work sent meanwhile still queues.
	impl := makePlatformApp(a)
	a.earlyDispatchLock.Lock()
	a.impl = impl
	early := a.earlyDispatch
	a.earlyDispatch = nil
	a.earlyDispatchLock.Unlock()

	// Ensure services are shut down in case of failures.
	defer a.shutdownServices()

	// Ensure application context is canceled before service shutdown (duplicate calls don't hurt).
	defer a.cancel()

	// startup performs the remaining startup sequence: start services, spawn the
	// event-handling reader goroutines, run any pending windows, and apply the
	// menu/icon. On desktop this runs inline on the main goroutine. On iOS it is
	// deferred to a background goroutine (see below).
	startup := func() error {
		// Startup services before dispatching any events.
		// No need to hold the lock here because a.options.Services may only change when a.running is false.
		services := a.options.Services
		a.options.Services = nil
		for _, service := range services {
			if err := a.startupService(service); err != nil {
				return fmt.Errorf("error starting service '%s': %w", getServiceName(service), err)
			}
			// Schedule started services for shutdown. A service can quit the application while
			// it starts, which shuts down and removes those before it, so do not add them again.
			a.options.Services = append(a.options.Services, service)
		}

		// Start the MCP server when the application is built with -tags mcp.
		// All configuration is read from environment variables (WAILS_MCP_HOST,
		// WAILS_MCP_PORT, WAILS_MCP_TIMEOUT, WAILS_MCP_HIDE_CURSOR).
		if err := startMCPServer(a); err != nil {
			return fmt.Errorf("mcp: %w", err)
		}

		go func() {
			for {
				event := <-applicationEvents
				go a.Event.handleApplicationEvent(event)
			}
		}()
		go func() {
			for {
				event := <-windowEvents
				go a.handleWindowEvent(event)
			}
		}()
		go func() {
			for {
				request := <-webviewRequests
				go a.handleWebViewRequest(request)
			}
		}()
		go func() {
			for {
				event := <-windowMessageBuffer
				go a.handleWindowMessage(event)
			}
		}()
		go func() {
			for {
				event := <-windowKeyEvents
				go a.handleWindowKeyEvent(event)
			}
		}()
		go func() {
			for {
				dragAndDropMessage := <-windowDragAndDropBuffer
				go a.handleDragAndDropMessage(dragAndDropMessage)
			}
		}()

		go func() {
			for {
				menuItemID := <-menuItemClicked
				go a.Menu.handleMenuItemClicked(menuItemID)
			}
		}()

		a.runLock.Lock()
		a.running = true
		a.runLock.Unlock()

		// Bind any global shortcuts that were registered before the app started.
		a.GlobalShortcut.flushPending()

		// No need to hold the lock here because
		//   - a.pendingRun may only change while a.running is false.
		//   - runnables are scheduled asynchronously anyway.
		// Windows with native content start one at a time, in the order they were made.
		// Each in a goroutine of its own would race, and on a screen that stacks them the
		// one made last could come up behind the others. Web windows and everything else
		// start concurrently, as they always have.
		var windows []*WebviewWindow
		for _, pending := range a.pendingRun {
			if window, ok := pending.(*WebviewWindow); ok && window.options.NativeContent != nil {
				windows = append(windows, window)
				continue
			}
			go func() {
				defer handlePanic()
				pending.Run()
			}()
		}
		if len(windows) > 0 {
			go func() {
				for _, window := range windows {
					func() {
						defer handlePanic()
						window.Run()
					}()
				}
			}()
		}
		a.pendingRun = nil

		// Work sent before Run is replayed once startup is done, from another goroutine: on desktop it is posted to
		// the native loop, so it runs after activation, and in server mode it cannot hold up startup.
		if len(early) > 0 {
			go func() {
				defer handlePanic()
				for _, fn := range early {
					a.dispatchOnMainThread(fn)
				}
			}()
		}

		// set the application menu
		if runtime.GOOS == "darwin" {
			a.impl.setApplicationMenu(a.applicationMenu)
		}
		if a.options.Icon != nil {
			a.impl.setIcon(a.options.Icon)
		}
		return nil
	}

	if err := startup(); err != nil {
		return err
	}
	// Handle signals only after the application is ready to quit.
	a.setupSignalHandler(a.options)

	return a.impl.run()
}

func (a *App) startupService(service Service) error {
	err := a.bindings.Add(service)
	if err != nil {
		return fmt.Errorf("cannot bind service methods: %w", err)
	}

	if service.options.Route != "" {
		handler, ok := service.Instance().(http.Handler)
		if !ok {
			handler = http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
				http.Error(
					rw,
					fmt.Sprintf(
						"Service '%s' does not handle HTTP requests",
						getServiceName(service),
					),
					http.StatusServiceUnavailable,
				)
			})
		}
		a.assets.AttachServiceHandler(service.options.Route, handler)
	}

	if s, ok := service.instance.(ServiceStartup); ok {
		a.debug("Starting up service:", "name", getServiceName(service))
		return s.ServiceStartup(a.ctx, service.options)
	}

	return nil
}

func (a *App) shutdownServices() {
	// Acquire lock to prevent double calls (defer in Run() + OnShutdown)
	a.serviceShutdownLock.Lock()
	defer a.serviceShutdownLock.Unlock()

	// Ensure app context is cancelled first (duplicate calls don't hurt).
	a.cancel()

	for len(a.options.Services) > 0 {
		last := len(a.options.Services) - 1
		service := a.options.Services[last]
		a.options.Services = a.options.Services[:last] // Prevent double shutdowns

		if s, ok := service.instance.(ServiceShutdown); ok {
			a.debug("Shutting down service:", "name", getServiceName(service))
			if err := s.ServiceShutdown(); err != nil {
				a.error("error shutting down service '%s': %w", getServiceName(service), err)
			}
		}
	}
}

func (a *App) handleDragAndDropMessage(event *dragAndDropMessage) {
	defer handlePanic()
	a.windowsLock.Lock()
	window, ok := a.windows[event.windowId]
	a.windowsLock.Unlock()
	if !ok {
		a.warning("WebviewWindow #%d not found", event.windowId)
		return
	}
	window.handleDragAndDropMessage(event.filenames, event.DropTarget)
}

func (a *App) handleWindowMessage(event *windowMessage) {
	defer handlePanic()
	// Get window from window map
	a.windowsLock.RLock()
	window, ok := a.windows[event.windowId]
	// Debug: log all window IDs
	var ids []uint
	for id := range a.windows {
		ids = append(ids, id)
	}
	a.windowsLock.RUnlock()

	a.debug("handleWindowMessage: Looking for window", "windowId", event.windowId, "availableIDs", ids)

	if !ok {
		a.warning("WebviewWindow #%d not found", event.windowId)
		return
	}
	// Check if the message starts with "wails:"
	if strings.HasPrefix(event.message, "wails:") {
		// Reserved framework messages are only accepted from the main frame
		if event.childFrame {
			a.debug("handleWindowMessage: Ignoring wails message from child frame", "message", event.message)
			return
		}
		a.debug("handleWindowMessage: Processing wails message", "message", event.message)
		window.HandleMessage(event.message)
	} else {
		if a.options.RawMessageHandler != nil {
			a.options.RawMessageHandler(window, event.message, event.originInfo)
		}
	}
}

func (a *App) handleWebViewRequest(request *webViewAssetRequest) {
	defer handlePanic()
	// Log that we're processing the request
	url, _ := request.Request.URL()
	a.debug("handleWebViewRequest: Processing request", "url", url)
	// IMPORTANT: pass the wrapper request so our injected headers (x-wails-window-id/name) are used
	a.assets.ServeWebViewRequest(request)
	a.debug("handleWebViewRequest: Request processing complete", "url", url)
}

func (a *App) handleWindowEvent(event *windowEvent) {
	defer handlePanic()
	// Get window from window map
	a.windowsLock.RLock()
	window, ok := a.windows[event.WindowID]
	a.windowsLock.RUnlock()
	if !ok {
		// Post-removal lifecycle notifications are expected: the default
		// WindowClosing listener removes the window from the manager, then
		// AppKit (or the equivalent on other platforms) keeps posting
		// windowWillClose / windowDidResignKey / etc. for the same window.
		// On darwin hasListeners always returns true today, so those
		// notifications are queued unconditionally and would warn here on
		// every window close. The same applies to App.cleanup nilling the
		// map during shutdown. None of these are bugs — just log them.
		a.debug("Window event for unknown window", "windowID", event.WindowID, "eventID", event.EventID)
		return
	}
	window.HandleWindowEvent(event.EventID)
}

// OnShutdown adds a function to be run when the application is shutting down.
func (a *App) OnShutdown(f func()) {
	if f == nil {
		return
	}

	a.shutdownLock.Lock()

	if !a.performingShutdown {
		defer a.shutdownLock.Unlock()
		a.shutdownTasks = append(a.shutdownTasks, f)
		return
	}

	a.shutdownLock.Unlock()
	InvokeAsync(f)
}

func (a *App) cleanup() {
	a.shutdownLock.Lock()
	if a.performingShutdown {
		a.shutdownLock.Unlock()
		return
	}
	a.cancel() // Cancel app context before running shutdown hooks.
	a.performingShutdown = true
	a.cleanupRunning.Lock()
	defer a.cleanupRunning.Unlock()
	a.shutdownLock.Unlock()

	// Before the shutdown hooks, which may take a while: an instance launched
	// from here on must start fresh rather than hand off to this one. On the
	// main thread, which owns the Windows lock's message window.
	InvokeSync(a.singleInstanceManager.cleanup)

	// No need to hold the lock here because a.shutdownTasks
	// may only change while a.performingShutdown is false.
	for _, shutdownTask := range a.shutdownTasks {
		InvokeSync(shutdownTask)
	}
	// Release any global shortcuts the application registered with the OS.
	if a.GlobalShortcut != nil {
		if err := a.GlobalShortcut.UnregisterAll(); err != nil {
			a.handleError(err)
		}
	}
	InvokeSync(func() {
		a.shutdownServices()
		a.closeAllWindows()
		a.systemTraysLock.Lock()
		for _, systray := range a.systemTrays {
			systray.destroy()
		}
		a.systemTrays = nil
		a.systemTraysLock.Unlock()

		a.postQuit()

		if a.options.PostShutdown != nil {
			a.options.PostShutdown()
		}
		a.exitIfFailed()
	})
}

// waitForCleanup blocks until a cleanup already started elsewhere has finished. It must be called after
// cleanup, never from inside a shutdown task.
func (a *App) waitForCleanup() {
	a.cleanupRunning.Lock()
	a.cleanupRunning.Unlock()
}

// closeAllWindows destroys every window synchronously, then empties the window
// map. It must not queue the closes: Window.Close only emits a WindowClosing
// event, which is handled later by looking the window up in a.windows, and the
// map is emptied here, so a queued close finds no window and nothing is ever
// destroyed (on Windows the WebView2 browser process then exits with its
// windows still open). WindowClosing hooks are bypassed: the app is quitting,
// so "hide to tray and cancel" no longer applies.
func (a *App) closeAllWindows() {
	// finishCloseOnMainThread removes the window from the map, which takes windowsLock, so
	// iterate over a copy and do not hold the lock while closing.
	a.windowsLock.RLock()
	windows := make([]Window, 0, len(a.windows))
	for _, window := range a.windows {
		windows = append(windows, window)
	}
	a.windowsLock.RUnlock()

	for _, window := range windows {
		if closer, ok := window.(interface{ finishCloseOnMainThread() }); ok {
			closer.finishCloseOnMainThread()
		}
	}

	a.windowsLock.Lock()
	a.windows = nil
	a.windowsLock.Unlock()
}

func (a *App) Quit() {
	if a.impl != nil {
		InvokeSync(a.impl.destroy)
	}
}

// quitWithErrorTimeout bounds the shutdown of an application that has failed: a
// window that will not stop must not leave a broken process running in silence.
const quitWithErrorTimeout = 3 * time.Second

// QuitWithError ends an application that cannot go on. Everything shuts down as
// for Quit, then err is printed to stderr, so it is the last thing the user sees,
// and the process exits with status 1. Only the first call has any effect.
//
// Experimental: part of FluidUI (WAILS_EXP_FLUIDUI); it may change.
func (a *App) QuitWithError(err error) {
	if !a.exitError.CompareAndSwap(nil, &err) {
		return
	}
	time.AfterFunc(quitWithErrorTimeout, a.exitIfFailed)
	a.Quit()
}

func (a *App) exitIfFailed() {
	if err := a.exitError.Load(); err != nil {
		fmt.Fprintln(os.Stderr, *err)
		os.Exit(1)
	}
}

func (a *App) SetIcon(icon []byte) {
	if a.impl != nil {
		a.impl.setIcon(icon)
	}
}

// platformAppReady reports whether the platform application exists yet. It is
// the condition dispatchOnMainThread needs in order to run work rather than
// queue it for Run to replay.
func (a *App) platformAppReady() bool {
	a.earlyDispatchLock.Lock()
	defer a.earlyDispatchLock.Unlock()
	return a.impl != nil
}

func (a *App) dispatchOnMainThread(fn func()) {
	// Before Run there is no main loop to run fn on, so it waits for one.
	a.earlyDispatchLock.Lock()
	if a.impl == nil {
		a.earlyDispatch = append(a.earlyDispatch, fn)
		a.earlyDispatchLock.Unlock()
		return
	}
	a.earlyDispatchLock.Unlock()
	// If we are on the main thread, just call the function
	if a.impl.isOnMainThread() {
		fn()
		return
	}

	mainThreadFunctionStoreLock.Lock()
	id := generateFunctionStoreID()
	mainThreadFunctionStore[id] = fn
	mainThreadFunctionStoreLock.Unlock()
	// Call platform specific dispatch function
	a.impl.dispatchOnMainThread(id)
}

func (a *App) Hide() {
	if a.impl != nil {
		a.impl.hide()
	}
}

func (a *App) Show() {
	if a.impl != nil {
		a.impl.show()
	}
}

func (a *App) runOrDeferToAppRun(r runnable) {
	a.runLock.Lock()

	if !a.running {
		defer a.runLock.Unlock() // Defer unlocking for panic tolerance.
		a.pendingRun = append(a.pendingRun, r)
		return
	}

	// Unlock immediately to prevent deadlocks.
	// No TOC/TOU risk here because a.running can never switch back to false.
	a.runLock.Unlock()
	r.Run()
}

func (a *App) handleWindowKeyEvent(event *windowKeyEvent) {
	defer handlePanic()
	// Get window from window map
	a.windowsLock.RLock()
	window, ok := a.windows[event.windowId]
	a.windowsLock.RUnlock()
	if !ok {
		a.warning("WebviewWindow #%d not found", event.windowId)
		return
	}
	// Get callback from window
	window.HandleKeyEvent(event.acceleratorString)
}

func (a *App) shouldQuit() bool {
	if a.nativeQuitReady.Load() {
		return true
	}
	if a.options.ShouldQuit != nil && !a.options.ShouldQuit() {
		return false
	}
	// Read the windows directly: the quit check also runs when no window manager exists.
	var pending []*NativeContentOptions
	a.windowsLock.RLock()
	for _, window := range a.windows {
		if w, ok := window.(*WebviewWindow); ok && !w.isDestroyed() && w.options.NativeContent != nil && w.options.NativeContent.Close != nil {
			pending = append(pending, w.options.NativeContent)
		}
	}
	a.windowsLock.RUnlock()
	if len(pending) == 0 {
		return true
	}
	if !a.nativeQuitPending.Swap(true) {
		// Keep the Cocoa event loop dispatching until native renderers join.
		go func() {
			var joined sync.WaitGroup
			joined.Add(len(pending))
			for _, native := range pending {
				native.Close(joined.Done)
			}
			joined.Wait()
			a.nativeQuitReady.Store(true)
			a.Quit()
		}()
	}
	return false
}
