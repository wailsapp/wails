package application

import (
	"github.com/wailsapp/wails/v3/internal/optional"
	"github.com/wailsapp/wails/v3/pkg/events"
)

type WindowState int

const (
	WindowStateNormal WindowState = iota
	WindowStateMinimised
	WindowStateMaximised
	WindowStateFullscreen
)

type ButtonState int

const (
	ButtonEnabled  ButtonState = 0
	ButtonDisabled ButtonState = 1
	ButtonHidden   ButtonState = 2
)

// effectiveZoomButtonState returns the more restrictive of two ButtonState values.
// Hidden > Disabled > Enabled, matching the integer ordering of the constants.
// Both MaximiseButtonState and FullscreenButtonState target NSWindowZoomButton on
// macOS; this helper ensures neither runtime setter can silently override the other.
func effectiveZoomButtonState(a, b ButtonState) ButtonState {
	if b > a {
		return b
	}
	return a
}

// useDarkNativeWindowsMenu reports whether Windows can draw a dark native menu
// for a dark application window. A menu background can be selected per window,
// but Windows selects native menu text from its process-level colour policy. If
// the system policy is light, retaining a dark background makes the text
// unreadable, so callers must fall back to the matching light menu instead.
func useDarkNativeWindowsMenu(windowIsDark bool, systemAppsUseDarkMode func() bool) bool {
	return windowIsDark && (systemAppsUseDarkMode == nil || systemAppsUseDarkMode())
}

type macWindowButtonStates struct {
	minimise ButtonState
	close    ButtonState
	zoom     ButtonState
}

// usesNativeMacFramelessFrame reports whether frameless windows retain the
// standard AppKit frame to preserve its native rounded corners.
func usesNativeMacFramelessFrame(options MacWindow) bool {
	return options.CornerType == MacWindowCornerTypeRounded && options.CornerRadius == 0
}

// effectiveMacWindowButtonStates returns the configured macOS title-bar button
// states, hiding all controls while the native AppKit frame is used frameless.
func effectiveMacWindowButtonStates(options WebviewWindowOptions) macWindowButtonStates {
	result := macWindowButtonStates{
		minimise: options.MinimiseButtonState,
		close:    options.CloseButtonState,
		zoom:     effectiveZoomButtonState(options.MaximiseButtonState, options.FullscreenButtonState),
	}
	if options.Frameless && usesNativeMacFramelessFrame(options.Mac) {
		result.minimise = ButtonHidden
		result.close = ButtonHidden
		result.zoom = ButtonHidden
	}
	return result
}

type WindowStartPosition int

const (
	WindowCentered WindowStartPosition = 0
	WindowXY       WindowStartPosition = 1
)

type WebviewWindowOptions struct {
	// NativeContent, when set, gives the window content drawn by a native toolkit
	// instead of a web page. NewFluidUIWindow fills it in.
	//
	// Experimental: part of FluidUI (WAILS_EXP_FLUIDUI); it may change.
	NativeContent *NativeContentOptions

	// sizeToContent is set by NewFluidUIWindow. Read it with SizesToContent.
	sizeToContent contentAxes

	// Name is a unique identifier that can be given to a window.
	Name string

	// Title is the title of the window.
	Title string

	// Width is the starting width of the window.
	Width int

	// Height is the starting height of the window.
	Height int

	// AlwaysOnTop will make the window float above other windows.
	AlwaysOnTop bool

	// URL is the URL to load in the window.
	URL string

	// DisableResize will disable the ability to resize the window.
	DisableResize bool

	// Frameless will remove the window frame.
	Frameless bool

	// MinWidth is the minimum width of the window.
	MinWidth int

	// MinHeight is the minimum height of the window.
	MinHeight int

	// MaxWidth is the maximum width of the window.
	MaxWidth int

	// MaxHeight is the maximum height of the window.
	MaxHeight int

	// StartState indicates the state of the window when it is first shown.
	// Default: WindowStateNormal
	StartState WindowState

	// BackgroundType is the type of background to use for the window.
	// Default: BackgroundTypeSolid
	BackgroundType BackgroundType

	// BackgroundColour is the colour to use for the window background.
	BackgroundColour RGBA

	// HTML is the HTML to load in the window.
	HTML string

	// AllowSimpleEventEmit gates the `wails:event:emit:<name>` postMessage
	// shortcut for this window. When true, JavaScript running in this
	// window can fire bare-named Wails custom events on the host bus via
	// `window._wails.invoke("wails:event:emit:<name>")`. The shortcut
	// exists so InitialHTML pages (loaded with no asset-server origin —
	// the framework's built-in updater window is the canonical case) can
	// still talk to the Go side without depending on the modern HTTP
	// runtime that requires `fetch("/wails/runtime")` to work.
	//
	// SECURITY: leave this off (the default) unless you control every byte
	// of HTML that this window will ever load. When enabled, ANY script
	// running in the page — including content from a remote URL or any
	// XSS sink in user-supplied content — can synthesise Wails custom
	// events. The shortcut conveys bare names only (no payload) and
	// cannot reach the binding/Call path, but it CAN trigger any
	// `app.Event.On(name, ...)` handler your application code registers.
	// If you have a handler that performs a privileged action based on
	// the event name alone, that handler is exposed to anyone with
	// scripting access to this window.
	//
	// Use [WebviewWindow.AsUpdaterWindow] in concert with
	// updater.BYOWindow to opt in cleanly when you're writing your own
	// updater UI; otherwise leave this false.
	AllowSimpleEventEmit bool

	// JS is the JavaScript to load in the window.
	JS string

	// CSS is the CSS to load in the window.
	CSS string

	// Initial Position
	InitialPosition WindowStartPosition

	// X is the starting X position of the window.
	X int

	// Y is the starting Y position of the window.
	Y int

	// Screen specifies the target screen for initial window placement.
	// When set with WindowCentered, the window is centered on that screen's WorkArea.
	// When set with WindowXY, X/Y are treated as relative to that screen's WorkArea origin.
	// When nil, OS default behavior is used.
	Screen *Screen

	// Hidden will hide the window when it is first created.
	Hidden bool

	// ShowInactive shows the window behind what is in front, without taking focus
	// from whatever has it, for a window that comes back rather than one the person
	// asked for. On macOS the window goes behind the active application's. On
	// Windows it uses SW_SHOWNOACTIVATE and then HWND_BOTTOM. On Linux it applies to
	// native content windows: under X11 it asks the window manager not to focus the
	// window and lowers it, and under Wayland the compositor decides.
	//
	// Experimental: part of FluidUI (WAILS_EXP_FLUIDUI); it may change.
	ShowInactive bool

	// Zoom is the zoom level of the window.
	Zoom float64

	// ZoomControlEnabled will enable the zoom control.
	ZoomControlEnabled bool

	// EnableFileDrop enables drag and drop of files onto the window.
	// When enabled, files dragged from the OS onto elements with the
	// `data-file-drop-target` attribute will trigger a FilesDropped event.
	EnableFileDrop bool

	// Permissions controls how capability requests (camera, microphone, …)
	// from the web content are handled, per PermissionType. Unset entries use
	// PermissionDefault. Cross-platform; see the Permission constants for the
	// per-platform meaning of the default.
	Permissions map[PermissionType]Permission

	// OpenInspectorOnStartup will open the inspector when the window is first shown.
	// On macOS this uses a private WebKit API and is ignored unless built with
	// -tags private_mac_apis. Safari inspection remains available on macOS 13.3+
	// in development builds or with -tags devtools.
	OpenInspectorOnStartup bool

	// Mac options
	Mac MacWindow

	// Windows options
	Windows WindowsWindow

	// Linux options
	Linux LinuxWindow

	// Toolbar button states
	MinimiseButtonState ButtonState
	MaximiseButtonState ButtonState
	CloseButtonState    ButtonState
	// FullscreenButtonState controls the fullscreen button state.
	// On macOS this targets NSWindowZoomButton (the same green button as MaximiseButtonState);
	// the more restrictive of the two states is applied. On other platforms this is a no-op.
	FullscreenButtonState ButtonState

	// If true, the window's devtools will be available (default true in builds without the `production` build tag)
	DevToolsEnabled bool

	// If true, the window's default context menu will be disabled (default false)
	DefaultContextMenuDisabled bool

	// KeyBindings is a map of key bindings to functions
	KeyBindings map[string]func(window Window)

	// IgnoreMouseEvents will ignore mouse events in the window (Windows + Mac only)
	IgnoreMouseEvents bool

	// ContentProtectionEnabled specifies whether content protection is enabled, preventing screen capture and recording.
	// Effective on Windows and macOS only; no-op on Linux.
	// Best-effort protection with platform-specific caveats (see docs).
	ContentProtectionEnabled bool

	// HideOnFocusLost will hide the window when it loses focus.
	// Useful for popup/transient windows like systray attached windows.
	// On Linux with focus-follows-mouse WMs (Hyprland, Sway, i3), this is automatically disabled
	// as it would cause the window to hide immediately when the mouse moves away.
	HideOnFocusLost bool

	// HideOnEscape will hide the window when the Escape key is pressed.
	// Useful for popup/transient windows that should dismiss on Escape.
	HideOnEscape bool

	// UseApplicationMenu indicates this window should use the application menu
	// set via app.Menu.Set() instead of requiring a window-specific menu.
	// On macOS this has no effect as the application menu is always global.
	// On Windows/Linux, if true and no explicit window menu is set, the window
	// will use the application menu. Defaults to false for backwards compatibility.
	UseApplicationMenu bool
}

type RGBA struct {
	Red, Green, Blue, Alpha uint8
}

func NewRGBA(red, green, blue, alpha uint8) RGBA {
	return RGBA{
		Red:   red,
		Green: green,
		Blue:  blue,
		Alpha: alpha,
	}
}

func NewRGB(red, green, blue uint8) RGBA {
	return RGBA{
		Red:   red,
		Green: green,
		Blue:  blue,
		Alpha: 255,
	}
}

func NewRGBPtr(red, green, blue uint8) *uint32 {
	result := uint32(red)
	result |= uint32(green) << 8
	result |= uint32(blue) << 16
	return &result
}

type BackgroundType int

const (
	BackgroundTypeSolid BackgroundType = iota
	BackgroundTypeTransparent
	BackgroundTypeTranslucent
)

/******* Windows Options *******/

type BackdropType int32

const (
	Auto    BackdropType = 0
	None    BackdropType = 1
	Mica    BackdropType = 2
	Acrylic BackdropType = 3
	Tabbed  BackdropType = 4
)

// PermissionType identifies a capability that web content can request from
// the webview (camera, microphone, …). It is the cross-platform equivalent of
// the platform-specific permission-kind enums.
type PermissionType uint8

const (
	PermissionMicrophone PermissionType = iota
	PermissionCamera
	PermissionGeolocation
	PermissionNotifications
	PermissionClipboardRead
)

// Permission is the policy applied to a PermissionType. The values are kept in
// step with the native WebView2 permission-state ABI (Default=0, Allow=1,
// Deny=2) so the Windows backend needs no translation.
type Permission uint8

const (
	// PermissionDefault uses the platform's native handling and is the zero
	// value. On macOS (TCC) and Windows (WebView2) this presents the OS/webview
	// permission prompt to the user. Linux/WebKitGTK has no prompt mechanism,
	// so media capture (camera/microphone) is allowed — restoring getUserMedia
	// for app content — and other capabilities are denied.
	PermissionDefault Permission = iota
	// PermissionAllow grants the capability without prompting.
	PermissionAllow
	// PermissionDeny denies the capability without prompting.
	PermissionDeny
)

type CoreWebView2PermissionKind uint32

const (
	CoreWebView2PermissionKindUnknownPermission CoreWebView2PermissionKind = iota
	CoreWebView2PermissionKindMicrophone
	CoreWebView2PermissionKindCamera
	CoreWebView2PermissionKindGeolocation
	CoreWebView2PermissionKindNotifications
	CoreWebView2PermissionKindOtherSensors
	CoreWebView2PermissionKindClipboardRead
)

type CoreWebView2PermissionState uint32

const (
	CoreWebView2PermissionStateDefault CoreWebView2PermissionState = iota
	CoreWebView2PermissionStateAllow
	CoreWebView2PermissionStateDeny
)

type WindowsWindow struct {
	// Select the type of translucent backdrop. Requires Windows 11 22621 or later.
	// Only used when window's `BackgroundType` is set to `BackgroundTypeTranslucent`.
	// Default: Auto
	BackdropType BackdropType

	// Disable the icon in the titlebar
	// Default: false
	DisableIcon bool

	// Theme (Dark / Light / SystemDefault)
	// Default: SystemDefault - The application will follow system theme changes.
	Theme Theme

	// Specify custom colours to use for dark/light mode
	// Default: nil
	CustomTheme ThemeSettings

	// Disable all window decorations in Frameless mode, which means no "Aero Shadow" and no "Rounded Corner" will be shown.
	// "Rounded Corners" are only available on Windows 11.
	// Default: false
	DisableFramelessWindowDecorations bool

	// WindowMask is used to set the window shape. Use a PNG with an alpha channel to create a custom shape.
	// Default: nil
	WindowMask []byte

	// WindowMaskDraggable is used to make the window draggable by clicking on the window mask.
	// Default: false
	WindowMaskDraggable bool

	// NonClientRegionSupport enables WebView2's native non-client region support
	// for this window when the installed WebView2 Runtime supports it. This is
	// primarily intended to make app-region: drag style custom titlebars work
	// with native non-client hit testing.
	// Default: false
	NonClientRegionSupport bool

	// WebView2CompositionHosting creates WebView2 with visual hosting using
	// ICoreWebView2CompositionController and DirectComposition instead of the
	// HWND-hosted controller. This is intended for custom host-owned non-client
	// hit-testing, for example manual caption-button regions rendered in web
	// content and resolved through GetNonClientRegionAtPoint / SendMouseInput.
	// Default: false
	WebView2CompositionHosting bool

	// WindowDidMoveDebounceMS is the amount of time to debounce the WindowDidMove event
	// when moving the window
	// Default: 0
	WindowDidMoveDebounceMS uint16

	// Event mapping for the window. This allows you to define a translation from one event to another.
	// Default: nil
	EventMapping map[events.WindowEventType]events.WindowEventType

	// HiddenOnTaskbar hides the window from the taskbar
	// Default: false
	HiddenOnTaskbar bool

	// EnableSwipeGestures enables swipe gestures for the window
	// Default: false
	EnableSwipeGestures bool

	// Menu is the menu to use for the window.
	Menu *Menu

	// DisableMenu will disable the menu for the window.
	// Default: false
	DisableMenu bool

	// Permissions map for WebView2. If empty, default permissions will be granted.
	Permissions map[CoreWebView2PermissionKind]CoreWebView2PermissionState

	// ExStyle is the extended window style
	ExStyle int

	// GeneralAutofillEnabled enables general autofill
	GeneralAutofillEnabled bool

	// PasswordAutosaveEnabled enables autosaving passwords
	PasswordAutosaveEnabled bool

	// A separate data path gives this window its own WebView2 browser process
	// collection. AdditionalBrowserArgs are appended after the application's, so they win.
	WebviewUserDataPath   string
	AdditionalBrowserArgs []string
}

type Theme int

const (
	// SystemDefault will use whatever the system theme is. The application will follow system theme changes.
	SystemDefault Theme = 0
	// Dark Mode
	Dark Theme = 1
	// Light Mode
	Light Theme = 2
)

type WindowTheme struct {
	// BorderColour is the colour of the window border
	BorderColour *uint32

	// TitleBarColour is the colour of the window title bar
	TitleBarColour *uint32

	// TitleTextColour is the colour of the window title text
	TitleTextColour *uint32
}

type TextTheme struct {
	// Text is the colour of the text
	Text *uint32

	// Background is the background colour of the text
	Background *uint32
}

type MenuBarTheme struct {
	// Default is the default theme
	Default *TextTheme

	// Hover defines the theme to use when the menu item is hovered
	Hover *TextTheme

	// Selected defines the theme to use when the menu item is selected
	Selected *TextTheme
}

// ThemeSettings defines custom colours to use in dark or light mode.
// They may be set using the hex values: 0x00BBGGRR
type ThemeSettings struct {
	// Dark mode active window
	DarkModeActive *WindowTheme

	// Dark mode inactive window
	DarkModeInactive *WindowTheme

	// Light mode active window
	LightModeActive *WindowTheme

	// Light mode inactive window
	LightModeInactive *WindowTheme

	// Dark mode MenuBar
	DarkModeMenuBar *MenuBarTheme

	// Light mode MenuBar
	LightModeMenuBar *MenuBarTheme
}

/****** Mac Options *******/

// MacBackdrop is the backdrop type for macOS. Making the webview transparent
// requires -tags private_mac_apis; otherwise it remains opaque above the backdrop.
type MacBackdrop int

const (
	// MacBackdropNormal - The default value. The window will have a normal opaque background.
	MacBackdropNormal MacBackdrop = iota
	// MacBackdropTransparent - The window will have a transparent background, with the content underneath it being visible
	MacBackdropTransparent
	// MacBackdropTranslucent - The window will have a translucent background, with the content underneath it being "fuzzy" or "frosted"
	MacBackdropTranslucent
	// MacBackdropLiquidGlass - The window will use Apple's Liquid Glass effect (macOS 15.0+ with fallback to translucent)
	MacBackdropLiquidGlass
)

// MacToolbarStyle is the style of toolbar for macOS
type MacToolbarStyle int

const (
	// MacToolbarStyleAutomatic - The default value. The style will be determined by the window's given configuration
	MacToolbarStyleAutomatic MacToolbarStyle = iota
	// MacToolbarStyleExpanded - The toolbar will appear below the window title
	MacToolbarStyleExpanded
	// MacToolbarStylePreference - The toolbar will appear below the window title and the items in the toolbar will attempt to have equal widths when possible
	MacToolbarStylePreference
	// MacToolbarStyleUnified - The window title will appear inline with the toolbar when visible
	MacToolbarStyleUnified
	// MacToolbarStyleUnifiedCompact - Same as MacToolbarStyleUnified, but with reduced margins in the toolbar allowing more focus to be on the contents of the window
	MacToolbarStyleUnifiedCompact
)

// MacLiquidGlassStyle defines the style of the Liquid Glass effect.
// Without -tags private_mac_apis, styles use public regular/clear values and
// light/dark appearances instead of undocumented native style values.
type MacLiquidGlassStyle int

const (
	// LiquidGlassStyleAutomatic - System determines the best style
	LiquidGlassStyleAutomatic MacLiquidGlassStyle = iota
	// LiquidGlassStyleLight - Light glass appearance
	LiquidGlassStyleLight
	// LiquidGlassStyleDark - Dark glass appearance
	LiquidGlassStyleDark
	// LiquidGlassStyleVibrant - Vibrant glass with enhanced effects
	LiquidGlassStyleVibrant
)

// NSVisualEffectMaterial represents the NSVisualEffectMaterial enum for macOS
type NSVisualEffectMaterial int

const (
	// NSVisualEffectMaterial values from macOS SDK
	NSVisualEffectMaterialAppearanceBased       NSVisualEffectMaterial = 0
	NSVisualEffectMaterialLight                 NSVisualEffectMaterial = 1
	NSVisualEffectMaterialDark                  NSVisualEffectMaterial = 2
	NSVisualEffectMaterialTitlebar              NSVisualEffectMaterial = 3
	NSVisualEffectMaterialSelection             NSVisualEffectMaterial = 4
	NSVisualEffectMaterialMenu                  NSVisualEffectMaterial = 5
	NSVisualEffectMaterialPopover               NSVisualEffectMaterial = 6
	NSVisualEffectMaterialSidebar               NSVisualEffectMaterial = 7
	NSVisualEffectMaterialHeaderView            NSVisualEffectMaterial = 10
	NSVisualEffectMaterialSheet                 NSVisualEffectMaterial = 11
	NSVisualEffectMaterialWindowBackground      NSVisualEffectMaterial = 12
	NSVisualEffectMaterialHUDWindow             NSVisualEffectMaterial = 13
	NSVisualEffectMaterialFullScreenUI          NSVisualEffectMaterial = 15
	NSVisualEffectMaterialToolTip               NSVisualEffectMaterial = 17
	NSVisualEffectMaterialContentBackground     NSVisualEffectMaterial = 18
	NSVisualEffectMaterialUnderWindowBackground NSVisualEffectMaterial = 21
	NSVisualEffectMaterialUnderPageBackground   NSVisualEffectMaterial = 22
	NSVisualEffectMaterialAuto                  NSVisualEffectMaterial = -1 // Use auto-selection based on Style
)

// effectViewMaterial is the material to give a translucent backdrop's effect
// view: m if it is one of the named materials, else 0, which leaves AppKit's
// default. known is false for a value that is neither a named material nor
// zero or NSVisualEffectMaterialAuto, which callers report.
func effectViewMaterial(m NSVisualEffectMaterial) (material int, known bool) {
	switch m {
	case NSVisualEffectMaterialAppearanceBased, NSVisualEffectMaterialAuto:
		return 0, true
	case NSVisualEffectMaterialLight, NSVisualEffectMaterialDark, NSVisualEffectMaterialTitlebar,
		NSVisualEffectMaterialSelection, NSVisualEffectMaterialMenu, NSVisualEffectMaterialPopover,
		NSVisualEffectMaterialSidebar, NSVisualEffectMaterialHeaderView, NSVisualEffectMaterialSheet,
		NSVisualEffectMaterialWindowBackground, NSVisualEffectMaterialHUDWindow,
		NSVisualEffectMaterialFullScreenUI, NSVisualEffectMaterialToolTip,
		NSVisualEffectMaterialContentBackground, NSVisualEffectMaterialUnderWindowBackground,
		NSVisualEffectMaterialUnderPageBackground:
		return int(m), true
	}
	return 0, false
}

// MacLiquidGlass contains configuration for the Liquid Glass effect
type MacLiquidGlass struct {
	// Style of the glass effect
	Style MacLiquidGlassStyle

	// Material to use for NSVisualEffectView (when NSGlassEffectView is not available)
	// Set to NSVisualEffectMaterialAuto to use automatic selection based on Style
	Material NSVisualEffectMaterial

	// Corner radius for the glass effect (0 for square corners)
	CornerRadius float64

	// Tint color for the glass (optional, nil for no tint)
	TintColor *RGBA

	// Group identifier for merging multiple glass windows.
	// This uses a private AppKit API and is ignored unless built with
	// -tags private_mac_apis.
	GroupID string

	// Spacing between grouped glass elements (in points).
	// This uses a private AppKit API and is ignored unless built with
	// -tags private_mac_apis.
	GroupSpacing float64
}

// MacWindowCornerType controls the corner shape of a frameless macOS window.
type MacWindowCornerType int

const (
	// MacWindowCornerTypeRounded preserves the standard AppKit window corners by
	// default. Set CornerRadius to use a custom rounded radius.
	MacWindowCornerTypeRounded MacWindowCornerType = iota
	// MacWindowCornerTypeSquare creates a true borderless window with square
	// corners. CornerRadius is ignored.
	MacWindowCornerTypeSquare
)

// MacWindow contains macOS specific options for Webview Windows
type MacWindow struct {
	// Backdrop is the backdrop type for the window
	Backdrop MacBackdrop
	// TranslucentMaterial is the material of the frosted backdrop that
	// MacBackdropTranslucent puts behind the window, such as
	// NSVisualEffectMaterialSidebar for a sidebar that matches native apps. The
	// zero value, NSVisualEffectMaterialAppearanceBased, is the material AppKit
	// gives a new effect view, so leaving it unset keeps the existing look.
	// NSVisualEffectMaterialAuto means nothing here, as there is no glass style
	// to choose from: it keeps the default, as does any value that is not one of
	// the NSVisualEffectMaterial constants, with a warning in the log.
	// NSVisualEffectMaterialLight and NSVisualEffectMaterialDark are deprecated
	// by Apple; prefer a semantic material. Ignored for other backdrops: Liquid
	// Glass has its own Material in LiquidGlass.
	TranslucentMaterial NSVisualEffectMaterial
	// DisableShadow will disable the window shadow
	DisableShadow bool
	// CornerType controls the corner shape of a frameless window.
	// Default: MacWindowCornerTypeRounded.
	CornerType MacWindowCornerType
	// CornerRadius controls the custom corner radius, in points, of a rounded
	// frameless window. A value of 0 (the default) preserves AppKit's standard
	// rounded corners. Ignored when CornerType is MacWindowCornerTypeSquare.
	CornerRadius float64
	// TitleBar contains options for the Mac titlebar
	TitleBar MacTitleBar
	// Appearance is the appearance type for the window
	Appearance MacAppearanceType
	// InvisibleTitleBarHeight defines the height of an invisible titlebar which responds to dragging
	InvisibleTitleBarHeight int
	// Maps events from platform specific to common event types
	EventMapping map[events.WindowEventType]events.WindowEventType

	// EnableFraudulentWebsiteWarnings will enable warnings for fraudulent websites.
	// Default: false
	EnableFraudulentWebsiteWarnings bool

	// WebviewPreferences contains preferences for the webview
	WebviewPreferences MacWebviewPreferences

	// WindowLevel sets the window level to control the order of windows in the screen
	WindowLevel MacWindowLevel

	// CollectionBehavior controls how the window behaves across macOS Spaces and fullscreen
	CollectionBehavior MacWindowCollectionBehavior

	// TabbingMode sets the window tabbing mode (macOS 10.12+)
	TabbingMode MacWindowTabbingMode

	// LiquidGlass contains configuration for the Liquid Glass effect
	LiquidGlass MacLiquidGlass

	// DisableEscapeExitsFullscreen prevents the Escape key from exiting fullscreen mode.
	// When true, Esc never takes the window out of fullscreen — neither as
	// cancelOperation: on the responder chain nor as the command WebKit sends for
	// a keydown the page leaves unhandled — allowing web content (e.g. modals with
	// Esc-to-close behaviour) to handle Esc directly. Fullscreen can still be left
	// through UnFullscreen, ToggleFullscreen, the green button and the View menu.
	// Default false preserves standard macOS behaviour where Esc exits fullscreen.
	DisableEscapeExitsFullscreen bool

	// WindowClass selects the native AppKit window class.
	// The zero value creates the standard NSWindow-backed Wails window.
	WindowClass MacWindowClass

	// PanelPreferences configures NSPanel-specific behaviour when WindowClass is
	// MacWindowClassPanel. It is ignored for standard windows.
	PanelPreferences MacPanelPreferences
}

// MacWindowClass selects the native AppKit class used for a webview window.
type MacWindowClass int

const (
	// MacWindowClassWindow creates the standard NSWindow-backed Wails window.
	MacWindowClassWindow MacWindowClass = iota
	// MacWindowClassPanel creates an NSPanel-backed auxiliary window.
	MacWindowClassPanel
)

// MacPanelPreferences contains options that apply only to MacWindowClassPanel.
type MacPanelPreferences struct {
	// FloatingPanel gives the NSPanel AppKit's floating-panel behaviour. An
	// explicit MacWindow.WindowLevel still takes precedence over its level.
	FloatingPanel bool
	// BecomesKeyOnlyIfNeeded makes a non-activating panel take key status only
	// when the clicked view needs keyboard input.
	BecomesKeyOnlyIfNeeded bool
	// NonActivating applies NSWindowStyleMaskNonactivatingPanel. Showing or
	// focusing the panel then leaves the currently active application active.
	NonActivating bool
	// UtilityWindow applies NSWindowStyleMaskUtilityWindow.
	UtilityWindow bool
}

// effectiveMacWindowLevel resolves the initial native window level once.
// A caller-selected level is more specific than the AlwaysOnTop convenience
// option, while FloatingPanel supplies the natural default for floating panels.
func effectiveMacWindowLevel(options WebviewWindowOptions) MacWindowLevel {
	if options.Mac.WindowLevel != "" {
		return options.Mac.WindowLevel
	}
	if options.AlwaysOnTop ||
		(options.Mac.WindowClass == MacWindowClassPanel && options.Mac.PanelPreferences.FloatingPanel) {
		return MacWindowLevelFloating
	}
	return MacWindowLevelNormal
}

type MacWindowLevel string

const (
	MacWindowLevelNormal      MacWindowLevel = "normal"
	MacWindowLevelFloating    MacWindowLevel = "floating"
	MacWindowLevelTornOffMenu MacWindowLevel = "tornOffMenu"
	MacWindowLevelModalPanel  MacWindowLevel = "modalPanel"
	MacWindowLevelMainMenu    MacWindowLevel = "mainMenu"
	MacWindowLevelStatus      MacWindowLevel = "status"
	MacWindowLevelPopUpMenu   MacWindowLevel = "popUpMenu"
	MacWindowLevelScreenSaver MacWindowLevel = "screenSaver"
)

// MacWindowTabbingMode controls window tabbing behavior (macOS 10.12+).
// Values map to NSWindowTabbingMode (offset by 1 so the zero value is an "unset" sentinel).
type MacWindowTabbingMode int

const (
	// MacWindowTabbingModeDefault is the zero-value sentinel meaning "not explicitly set".
	// At runtime it resolves to Disallowed.
	MacWindowTabbingModeDefault MacWindowTabbingMode = iota
	// MacWindowTabbingModeAutomatic allows the system to determine tabbing behavior
	MacWindowTabbingModeAutomatic
	// MacWindowTabbingModePreferred indicates the window prefers to be in tabbing mode
	MacWindowTabbingModePreferred
	// MacWindowTabbingModeDisallowed prevents the window from being tabbed
	MacWindowTabbingModeDisallowed
)

// MacWindowCollectionBehavior controls window behavior across macOS Spaces and fullscreen.
// These correspond to NSWindowCollectionBehavior bitmask values and can be combined using bitwise OR.
// For example: MacWindowCollectionBehaviorCanJoinAllSpaces | MacWindowCollectionBehaviorFullScreenAuxiliary
type MacWindowCollectionBehavior int

const (
	// MacWindowCollectionBehaviorDefault is zero value - when set, FullScreenPrimary is used for backwards compatibility
	MacWindowCollectionBehaviorDefault MacWindowCollectionBehavior = 0
	// MacWindowCollectionBehaviorCanJoinAllSpaces allows window to appear on all Spaces
	MacWindowCollectionBehaviorCanJoinAllSpaces MacWindowCollectionBehavior = 1 << 0 // 1
	// MacWindowCollectionBehaviorMoveToActiveSpace moves window to active Space when shown
	MacWindowCollectionBehaviorMoveToActiveSpace MacWindowCollectionBehavior = 1 << 1 // 2
	// MacWindowCollectionBehaviorManaged is the default managed window behavior
	MacWindowCollectionBehaviorManaged MacWindowCollectionBehavior = 1 << 2 // 4
	// MacWindowCollectionBehaviorTransient marks window as temporary/transient
	MacWindowCollectionBehaviorTransient MacWindowCollectionBehavior = 1 << 3 // 8
	// MacWindowCollectionBehaviorStationary keeps window stationary during Space switches
	MacWindowCollectionBehaviorStationary MacWindowCollectionBehavior = 1 << 4 // 16
	// MacWindowCollectionBehaviorParticipatesInCycle includes window in Cmd+` cycling (default for normal windows)
	MacWindowCollectionBehaviorParticipatesInCycle MacWindowCollectionBehavior = 1 << 5 // 32
	// MacWindowCollectionBehaviorIgnoresCycle excludes window from Cmd+` cycling
	MacWindowCollectionBehaviorIgnoresCycle MacWindowCollectionBehavior = 1 << 6 // 64
	// MacWindowCollectionBehaviorFullScreenPrimary allows the window to enter fullscreen
	MacWindowCollectionBehaviorFullScreenPrimary MacWindowCollectionBehavior = 1 << 7 // 128
	// MacWindowCollectionBehaviorFullScreenAuxiliary allows window to overlay fullscreen apps
	MacWindowCollectionBehaviorFullScreenAuxiliary MacWindowCollectionBehavior = 1 << 8 // 256
	// MacWindowCollectionBehaviorFullScreenNone prevents window from entering fullscreen (macOS 10.7+)
	MacWindowCollectionBehaviorFullScreenNone MacWindowCollectionBehavior = 1 << 9 // 512
	// MacWindowCollectionBehaviorFullScreenAllowsTiling allows side-by-side tiling in fullscreen (macOS 10.11+)
	MacWindowCollectionBehaviorFullScreenAllowsTiling MacWindowCollectionBehavior = 1 << 11 // 2048
	// MacWindowCollectionBehaviorFullScreenDisallowsTiling prevents tiling in fullscreen (macOS 10.11+)
	MacWindowCollectionBehaviorFullScreenDisallowsTiling MacWindowCollectionBehavior = 1 << 12 // 4096
)

// MacWebviewPreferences contains preferences for the Mac webview
type MacWebviewPreferences struct {
	// TabFocusesLinks will enable tabbing to links
	TabFocusesLinks optional.Bool
	// TextInteractionEnabled will enable text interaction
	TextInteractionEnabled optional.Bool
	// FullscreenEnabled will enable fullscreen
	FullscreenEnabled optional.Bool
	// AllowsBackForwardNavigationGestures enables horizontal swipe gestures for back/forward navigation
	AllowsBackForwardNavigationGestures optional.Bool
	// AllowsMagnification enables pinch-to-zoom on the webview
	AllowsMagnification optional.Bool
	// AllowsAirPlayForMediaPlayback enables AirPlay media playback
	AllowsAirPlayForMediaPlayback optional.Bool
	// JavaScriptCanOpenWindowsAutomatically allows JS to open windows without a user gesture
	JavaScriptCanOpenWindowsAutomatically optional.Bool
	// MinimumFontSize sets the minimum font size in points
	MinimumFontSize optional.Var[float64]
	// ApplicationNameForUserAgent overrides the application name portion of the user agent string.
	// Leave empty to use the default "wails.io" suffix.
	ApplicationNameForUserAgent string
	// EnableAutoplayWithoutUserAction allows media to start playing automatically
	// without requiring a user gesture. Maps to WKWebViewConfiguration.mediaTypesRequiringUserActionForPlayback.
	EnableAutoplayWithoutUserAction optional.Bool
}

// MacTitleBar contains options for the Mac titlebar
type MacTitleBar struct {
	// AppearsTransparent will make the titlebar transparent
	AppearsTransparent bool
	// Hide will hide the titlebar
	Hide bool
	// HideTitle will hide the title
	HideTitle bool
	// FullSizeContent will extend the window content to the full size of the window
	FullSizeContent bool
	// UseToolbar will use a toolbar instead of a titlebar
	UseToolbar bool
	// HideToolbarSeparator will hide the toolbar separator
	HideToolbarSeparator bool
	// ShowToolbarWhenFullscreen will keep the toolbar visible when the window is in fullscreen mode
	ShowToolbarWhenFullscreen bool
	// ToolbarStyle is the style of toolbar to use
	ToolbarStyle MacToolbarStyle
}

// MacTitleBarDefault results in the default Mac MacTitleBar
var MacTitleBarDefault = MacTitleBar{
	AppearsTransparent:   false,
	Hide:                 false,
	HideTitle:            false,
	FullSizeContent:      false,
	UseToolbar:           false,
	HideToolbarSeparator: false,
}

// Credit: Comments from Electron site

// MacTitleBarHidden results in a hidden title bar and a full size content window,
// yet the title bar still has the standard window controls (“traffic lights”)
// in the top left.
var MacTitleBarHidden = MacTitleBar{
	AppearsTransparent:   true,
	Hide:                 false,
	HideTitle:            true,
	FullSizeContent:      true,
	UseToolbar:           false,
	HideToolbarSeparator: false,
}

// MacTitleBarHiddenInset results in a hidden title bar with an alternative look where
// the traffic light buttons are slightly more inset from the window edge.
var MacTitleBarHiddenInset = MacTitleBar{
	AppearsTransparent:   true,
	Hide:                 false,
	HideTitle:            true,
	FullSizeContent:      true,
	UseToolbar:           true,
	HideToolbarSeparator: true,
}

// MacTitleBarHiddenInsetUnified results in a hidden title bar with an alternative look where
// the traffic light buttons are even more inset from the window edge.
var MacTitleBarHiddenInsetUnified = MacTitleBar{
	AppearsTransparent:   true,
	Hide:                 false,
	HideTitle:            true,
	FullSizeContent:      true,
	UseToolbar:           true,
	HideToolbarSeparator: true,
	ToolbarStyle:         MacToolbarStyleUnified,
}

// MacAppearanceType is a type of Appearance for Cocoa windows
type MacAppearanceType string

const (
	// DefaultAppearance uses the default system value
	DefaultAppearance MacAppearanceType = ""
	// NSAppearanceNameAqua - The standard light system appearance.
	NSAppearanceNameAqua MacAppearanceType = "NSAppearanceNameAqua"
	// NSAppearanceNameDarkAqua - The standard dark system appearance.
	NSAppearanceNameDarkAqua MacAppearanceType = "NSAppearanceNameDarkAqua"
	// NSAppearanceNameVibrantLight - The light vibrant appearance
	NSAppearanceNameVibrantLight MacAppearanceType = "NSAppearanceNameVibrantLight"
	// NSAppearanceNameAccessibilityHighContrastAqua - A high-contrast version of the standard light system appearance.
	NSAppearanceNameAccessibilityHighContrastAqua MacAppearanceType = "NSAppearanceNameAccessibilityHighContrastAqua"
	// NSAppearanceNameAccessibilityHighContrastDarkAqua - A high-contrast version of the standard dark system appearance.
	NSAppearanceNameAccessibilityHighContrastDarkAqua MacAppearanceType = "NSAppearanceNameAccessibilityHighContrastDarkAqua"
	// NSAppearanceNameAccessibilityHighContrastVibrantLight - A high-contrast version of the light vibrant appearance.
	NSAppearanceNameAccessibilityHighContrastVibrantLight MacAppearanceType = "NSAppearanceNameAccessibilityHighContrastVibrantLight"
	// NSAppearanceNameAccessibilityHighContrastVibrantDark - A high-contrast version of the dark vibrant appearance.
	NSAppearanceNameAccessibilityHighContrastVibrantDark MacAppearanceType = "NSAppearanceNameAccessibilityHighContrastVibrantDark"
)

/******** Linux Options ********/

// WebviewGpuPolicy values used for determining the webview's hardware acceleration policy.
type WebviewGpuPolicy int

const (
	// WebviewGpuPolicyAlways Hardware acceleration is always enabled.
	WebviewGpuPolicyAlways WebviewGpuPolicy = iota
	// WebviewGpuPolicyOnDemand Hardware acceleration is enabled/disabled as request by web contents.
	WebviewGpuPolicyOnDemand
	// WebviewGpuPolicyNever Hardware acceleration is always disabled.
	WebviewGpuPolicyNever
)

// LinuxMenuStyle defines how the application menu is displayed on Linux (GTK4 only).
// On GTK3 builds, this option is ignored and MenuBar style is always used.
type LinuxMenuStyle int

const (
	// LinuxMenuStyleMenuBar displays a traditional menu bar below the title bar (default)
	LinuxMenuStyleMenuBar LinuxMenuStyle = iota
	// LinuxMenuStylePrimaryMenu displays a primary menu button in the header bar (GNOME style)
	LinuxMenuStylePrimaryMenu
)

// LinuxWindow specific to Linux windows
type LinuxWindow struct {
	// Icon Sets up the icon representing the window. This icon is used when the window is minimized
	// (also known as iconified).
	Icon []byte

	// WindowIsTranslucent sets the window's background to transparent when enabled.
	WindowIsTranslucent bool

	// WebviewGpuPolicy used for determining the hardware acceleration policy for the webview.
	//   - WebviewGpuPolicyAlways
	//   - WebviewGpuPolicyOnDemand
	//   - WebviewGpuPolicyNever
	//
	// Due to https://github.com/wailsapp/wails/issues/2977, if options.Linux is nil
	// in the call to wails.Run(), WebviewGpuPolicy is set by default to WebviewGpuPolicyNever.
	// Client code may override this behavior by passing a non-nil Options and set
	// WebviewGpuPolicy as needed.
	WebviewGpuPolicy WebviewGpuPolicy

	// WindowDidMoveDebounceMS is the debounce time in milliseconds for the WindowDidMove event
	WindowDidMoveDebounceMS uint16

	// Menu is the window's menu
	Menu *Menu

	// MenuStyle controls how the menu is displayed (GTK4 only, ignored on GTK3)
	MenuStyle LinuxMenuStyle
}
