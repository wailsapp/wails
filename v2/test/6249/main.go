//go:build darwin

// Reproduction and regression check for https://github.com/wailsapp/wails/issues/6249:
// on macOS, the Tab key skips buttons and radio buttons.
//
// Run from the v2 module on macOS. The environment variable carries the same
// linker flag that `wails build` adds:
//
//	CGO_LDFLAGS="-framework UniformTypeIdentifiers" go run -tags desktop,production ./test/6249
//
// The program opens a window with the default macOS options, focuses the first
// text field and delivers Tab and Shift+Tab key events to the window. It prints
// the focus order it observed and exits 0 only when the order matches. It exits
// 1 when a control is skipped or the window is closed before the check ends.
// Pass -opt-out to check the other side of the contract instead: with
// mac.Preferences.TabFocusesLinks disabled, Wails leaves the order to macOS,
// which skips the controls.
//
// With "Keyboard navigation" (System Settings > Keyboard) on, the program
// exits with code 2 without checking: macOS itself then tabs to every control,
// so the order is the same with or without the fix.
package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework WebKit

#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>

// issue6249Window returns the window that hosts the web view.
static NSWindow *issue6249Window(void) {
	for (NSWindow *window in [NSApp windows]) {
		for (NSView *view in [[window contentView] subviews]) {
			if ([view isKindOfClass:[WKWebView class]]) {
				return window;
			}
		}
	}
	return nil;
}

// issue6249FocusWebView makes the web view the window's first responder, which
// is what a click into the page does.
static void issue6249FocusWebView(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		NSWindow *window = issue6249Window();
		if (window == nil) {
			return;
		}
		for (NSView *view in [[window contentView] subviews]) {
			if ([view isKindOfClass:[WKWebView class]]) {
				[window makeFirstResponder:view];
				return;
			}
		}
	});
}

// issue6249SendTabKey delivers a Tab key press, with Shift when shift is
// nonzero, to the window through -[NSWindow sendEvent:], the AppKit entry
// point for key presses.
static void issue6249SendTabKey(int shift) {
	dispatch_async(dispatch_get_main_queue(), ^{
		NSWindow *window = issue6249Window();
		if (window == nil) {
			return;
		}
		NSEventModifierFlags flags = shift ? NSEventModifierFlagShift : 0;
		NSEvent *down = [NSEvent keyEventWithType:NSEventTypeKeyDown location:NSZeroPoint modifierFlags:flags timestamp:[NSProcessInfo processInfo].systemUptime windowNumber:[window windowNumber] context:nil characters:@"\t" charactersIgnoringModifiers:@"\t" isARepeat:NO keyCode:48];
		NSEvent *up = [NSEvent keyEventWithType:NSEventTypeKeyUp location:NSZeroPoint modifierFlags:flags timestamp:[NSProcessInfo processInfo].systemUptime windowNumber:[window windowNumber] context:nil characters:@"\t" charactersIgnoringModifiers:@"\t" isARepeat:NO keyCode:48];
		[window sendEvent:down];
		[window sendEvent:up];
	});
}

// issue6249KeyboardNavigationEnabled returns 1 when "Keyboard navigation"
// (System Settings > Keyboard) is on.
static int issue6249KeyboardNavigationEnabled(void) {
	return [[NSUserDefaults standardUserDefaults] integerForKey:@"AppleKeyboardUIMode"] >= 2;
}
*/
import "C"

import (
	"context"
	"embed"
	"fmt"
	"os"
	"slices"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend
var assets embed.FS

// keys are the key presses to deliver, in order: Tab three times, then
// Shift+Tab twice.
var keys = []C.int{0, 0, 0, 1, 1}

// want is the element of frontend/index.html that must hold focus after each
// press once every control is tabbable. Text fields always are, so every hop
// crosses the button or the radio group that sits between two text fields.
var want = []string{"greet", "second", "r1", "second", "greet"}

// wantSystemSetting is the order macOS applies on its own: text fields only,
// the controls in between are skipped and the document wraps around.
var wantSystemSetting = []string{"second", "BODY", "first", "BODY", "second"}

type App struct {
	ctx   context.Context
	want  []string
	focus chan string
	// passed is set once the observed order matches, before the app quits.
	passed atomic.Bool
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// PageReady is called by the page once the Wails bindings are available.
func (a *App) PageReady() {
	a.run()
}

// ReportFocus is called by the page with the id of document.activeElement.
func (a *App) ReportFocus(id string) {
	a.focus <- id
}

func (a *App) run() {
	// Give the page time to lay out before focusing it.
	time.Sleep(500 * time.Millisecond)
	runtime.WindowExecJS(a.ctx, `document.getElementById('first').focus()`)
	C.issue6249FocusWebView()
	time.Sleep(500 * time.Millisecond)

	got := make([]string, 0, len(keys))
	for _, shift := range keys {
		C.issue6249SendTabKey(shift)
		// The web content process handles the key; wait before asking for the result.
		time.Sleep(400 * time.Millisecond)
		runtime.WindowExecJS(a.ctx, `window.go.main.App.ReportFocus(document.activeElement.id || document.activeElement.tagName)`)
		select {
		case id := <-a.focus:
			got = append(got, id)
		case <-time.After(5 * time.Second):
			got = append(got, "no answer from page")
		}
	}

	fmt.Printf("Tab focus order: got %v, want %v\n", got, a.want)
	if !slices.Equal(got, a.want) {
		fmt.Println("FAIL (#6249)")
		os.Exit(1)
	}
	fmt.Println("PASS (#6249)")
	a.passed.Store(true)
	runtime.Quit(a.ctx)
}

func main() {
	if C.issue6249KeyboardNavigationEnabled() != 0 {
		fmt.Println(`INCONCLUSIVE (#6249): "Keyboard navigation" is on in System Settings > Keyboard, so macOS itself tabs to every control`)
		fmt.Println("Turn it off to run this check.")
		os.Exit(2)
	}

	// Without -opt-out the app gets no mac.Options at all, like a default Wails app.
	var macOptions *mac.Options
	mode := "default mac.Options"
	app := &App{want: want, focus: make(chan string)}
	if slices.Contains(os.Args[1:], "-opt-out") {
		macOptions = &mac.Options{Preferences: &mac.Preferences{TabFocusesLinks: mac.Disabled}}
		mode = "mac.Preferences{TabFocusesLinks: mac.Disabled}"
		app.want = wantSystemSetting
	}
	fmt.Println("macOS |", mode)

	err := wails.Run(&options.App{
		Title:       "wails#6249",
		Width:       640,
		Height:      320,
		AssetServer: &assetserver.Options{Assets: assets},
		OnStartup:   app.startup,
		Mac:         macOptions,
		Bind:        []any{app},
	})
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
	// wails.Run also returns nil when the window is closed before the check ends.
	if !app.passed.Load() {
		fmt.Println("FAIL (#6249): the window was closed before the check completed")
		os.Exit(1)
	}
}
