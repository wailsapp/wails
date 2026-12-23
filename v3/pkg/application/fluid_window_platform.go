package application

import (
	"fmt"
	"reflect"
	"strings"
)

// gpuPlatformOptions says what each platform option does on a GPU window. Every field
// of MacWindow, MacTitleBar, WindowsWindow and LinuxWindow is here, and a test holds it
// to that, so a field added for web windows has to be decided on for GPU windows too. An
// empty note means it works. Otherwise it does nothing, the note says why, and
// NewFluidUIWindow warns when the field is set.
var gpuPlatformOptions = map[string]string{
	"Mac.Backdrop":                           "",
	"Mac.TranslucentMaterial":                "",
	"Mac.DisableShadow":                      "",
	"Mac.CornerType":                         "",
	"Mac.CornerRadius":                       "",
	"Mac.TitleBar.AppearsTransparent":        "",
	"Mac.TitleBar.Hide":                      "",
	"Mac.TitleBar.HideTitle":                 "",
	"Mac.TitleBar.FullSizeContent":           "",
	"Mac.TitleBar.UseToolbar":                "",
	"Mac.TitleBar.HideToolbarSeparator":      "",
	"Mac.TitleBar.ShowToolbarWhenFullscreen": "",
	"Mac.TitleBar.ToolbarStyle":              "",
	"Mac.Appearance":                         "",
	"Mac.InvisibleTitleBarHeight":            "",
	"Mac.EventMapping":                       "",
	"Mac.EnableFraudulentWebsiteWarnings":    "it is a web view setting",
	"Mac.WebviewPreferences":                 "it is a web view setting",
	"Mac.WindowLevel":                        "",
	"Mac.CollectionBehavior":                 "",
	"Mac.TabbingMode":                        "",
	"Mac.LiquidGlass":                        "",
	"Mac.DisableEscapeExitsFullscreen":       "",
	"Mac.WindowClass":                        "",
	"Mac.PanelPreferences":                   "",

	"Windows.BackdropType":                      "",
	"Windows.DisableIcon":                       "",
	"Windows.Theme":                             "",
	"Windows.CustomTheme":                       "",
	"Windows.DisableFramelessWindowDecorations": "",
	"Windows.WindowMask":                        "",
	"Windows.WindowMaskDraggable":               "",
	"Windows.NonClientRegionSupport":            "it is a WebView2 setting",
	"Windows.WebView2CompositionHosting":        "it is a WebView2 setting",
	"Windows.WindowDidMoveDebounceMS":           "",
	"Windows.EventMapping":                      "",
	"Windows.HiddenOnTaskbar":                   "",
	"Windows.EnableSwipeGestures":               "it is a WebView2 setting",
	"Windows.Menu":                              "",
	"Windows.DisableMenu":                       "",
	"Windows.Permissions":                       "it is a WebView2 setting",
	"Windows.ExStyle":                           "",
	"Windows.GeneralAutofillEnabled":            "it is a WebView2 setting",
	"Windows.PasswordAutosaveEnabled":           "it is a WebView2 setting",

	"Linux.Icon":                    "Wails does not read it on any Linux window: set the icon on the application",
	"Linux.WindowIsTranslucent":     "Wails does not read it on any Linux window: use BackgroundType",
	"Linux.WebviewGpuPolicy":        "it is a WebKitGTK setting",
	"Linux.WindowDidMoveDebounceMS": "Wails does not read it on any Linux window",
	"Linux.Menu":                    "",
	"Linux.MenuStyle":               "",
}

// warnGPUPlatformOptions says which of what was set will do nothing, rather than leave
// someone to find out by looking.
func (a *App) warnGPUPlatformOptions(options FluidUIWindowOptions) {
	value := reflect.ValueOf(options)
	for path, note := range gpuPlatformOptions {
		if note != "" && !gpuOptionField(value, path).IsZero() {
			a.handleWarning(fmt.Sprintf("%s does nothing on GPU window %q: %s", path, options.Title, note))
		}
	}
}

func gpuOptionField(value reflect.Value, path string) reflect.Value {
	for name := range strings.SplitSeq(path, ".") {
		value = value.FieldByName(name)
	}
	return value
}
