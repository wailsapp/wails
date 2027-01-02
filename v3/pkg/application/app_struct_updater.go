//go:build !wails_no_updater

package application

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/internal/assetserver"
	"github.com/wailsapp/wails/v3/internal/capabilities"
	"github.com/wailsapp/wails/v3/pkg/updater"
)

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

