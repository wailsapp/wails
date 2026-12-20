//go:build cef && !server && windows

package application

import (
	"fmt"
	"testing"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

// The clipboard, the native dialogs and the system theme are plain Win32 in
// Wails rather than anything to do with the webview, so a CEF build uses the
// same implementations a default build does. These tests are here to catch
// them being replaced by the stubs that used to stand in for them, which is a
// change nothing else would notice: every one of the stubs succeeds quietly at
// doing nothing.

func TestClipboardRoundTrips(t *testing.T) {
	// Establish that this machine has a working clipboard before asking Wails
	// to use it, so that a machine without one skips rather than blaming the
	// implementation - and so that a stub cannot pass by failing the same way.
	probe := "wails-cef-clipboard-probe"
	if err := w32.SetClipboardText(probe); err != nil {
		t.Skipf("this machine has no usable clipboard, so there is nothing to test: %s", err)
	}
	if got, err := w32.GetClipboardText(); err != nil || got != probe {
		t.Skipf("this machine's clipboard did not hold what was put in it, so there is nothing to test")
	}

	clipboard := newClipboardImpl()

	want := "wails-cef-" + time.Now().Format("150405.000")
	if !clipboard.setText(want) {
		t.Fatal("the clipboard refused the text, on a machine whose clipboard works")
	}
	got, ok := clipboard.text()
	if !ok {
		t.Fatal("the clipboard could not be read back")
	}
	if got != want {
		t.Errorf("the clipboard held %q, want %q", got, want)
	}
}

// The stubs answered every dialog by logging a warning or returning an error,
// so a dialog never appeared and nothing failed. Showing one would block a
// test, but which implementation is in place can still be stated - and stating
// it is what matters, because the stubs are indistinguishable from a dialog the
// user dismissed.
func TestDialogsUseTheWindowsImplementation(t *testing.T) {
	var message messageDialogImpl = newDialogImpl(&MessageDialog{})
	if _, ok := message.(*windowsDialog); !ok {
		t.Errorf("message dialogs use %T, not the Windows implementation", message)
	}
	var open openFileDialogImpl = newOpenFileDialogImpl(&OpenFileDialogStruct{})
	if _, ok := open.(*windowOpenFileDialog); !ok {
		t.Errorf("open dialogs use %T, not the Windows implementation", open)
	}
	var save saveFileDialogImpl = newSaveFileDialogImpl(&SaveFileDialogStruct{})
	if _, ok := save.(*windowSaveFileDialog); !ok {
		t.Errorf("save dialogs use %T, not the Windows implementation", save)
	}
}

// setupCommonEvents was empty, so nothing an application listened for on
// events.Common ever fired: a CEF build could be told the system theme had
// changed only if it happened to know the Windows-specific identifier.
func TestCommonApplicationEventsAreMapped(t *testing.T) {
	previous := globalApplication
	t.Cleanup(func() { globalApplication = previous })
	app := &App{}
	app.init()
	globalApplication = app
	cef := &cefApp{app: app}
	cef.setupCommonEvents()

	if len(commonApplicationEventMap) == 0 {
		t.Fatal("no application events are mapped at all")
	}

	for source, target := range commonApplicationEventMap {
		source, target := source, target
		t.Run(fmt.Sprintf("%d to %d", source, target), func(t *testing.T) {
			drainApplicationEvents()
			app.Event.handleApplicationEvent(&ApplicationEvent{
				Id:  uint(source),
				ctx: blankApplicationEventContext,
			})
			select {
			case got := <-applicationEvents:
				if got.Id != uint(target) {
					t.Errorf("%v produced %v, want %v", source,
						events.ApplicationEventType(got.Id), target)
				}
			case <-time.After(2 * time.Second):
				t.Errorf("%v produced nothing, so listeners on %v never fire", source, target)
			}
		})
	}
}

func drainApplicationEvents() {
	for {
		select {
		case <-applicationEvents:
		default:
			return
		}
	}
}

// The theme change has to be noticed as well as mapped: Windows reports it as
// one of many WM_SETTINGCHANGEs, told apart only by the name it carries.
func TestSystemThemeChangeIsReported(t *testing.T) {
	previous := globalApplication
	previousHWND := cefMainThreadWindowHWND
	previousDark, previousSystemDark := cefIsDarkMode, cefIsSystemDarkMode
	t.Cleanup(func() {
		globalApplication = previous
		cefMainThreadWindowHWND = previousHWND
		cefIsDarkMode, cefIsSystemDarkMode = previousDark, previousSystemDark
	})
	app := &App{}
	app.init()
	globalApplication = app

	// A handle that is not a real window, so the procedure takes the
	// main-thread window's branch without anything being on screen.
	cefMainThreadWindowHWND = w32.HWND(0x1234)

	// Remember the opposite of what Windows currently reports, so the message
	// stands for a real change whichever theme this machine is set to.
	cefIsDarkMode = !w32.IsCurrentlyDarkMode()
	cefIsSystemDarkMode = !w32.IsSystemCurrentlyDarkMode()

	drainApplicationEvents()
	setting := w32.MustStringToUTF16Ptr("ImmersiveColorSet")
	cefWndProc(cefMainThreadWindowHWND, w32.WM_SETTINGCHANGE, 0, uintptr(unsafe.Pointer(setting)))

	select {
	case got := <-applicationEvents:
		if got.Id != uint(events.Windows.SystemThemeChanged) {
			t.Errorf("a theme change reported %v, want %v",
				events.ApplicationEventType(got.Id), events.Windows.SystemThemeChanged)
		}
	case <-time.After(2 * time.Second):
		t.Error("a theme change reported nothing")
	}

	// A second one with the theme unchanged must stay quiet: Windows sends
	// this message constantly, and reporting every one would wake every
	// listener for nothing.
	drainApplicationEvents()
	cefWndProc(cefMainThreadWindowHWND, w32.WM_SETTINGCHANGE, 0, uintptr(unsafe.Pointer(setting)))
	select {
	case got := <-applicationEvents:
		t.Errorf("an unchanged theme reported %v", events.ApplicationEventType(got.Id))
	case <-time.After(300 * time.Millisecond):
	}

	// An unrelated setting change must not be mistaken for one either.
	drainApplicationEvents()
	other := w32.MustStringToUTF16Ptr("Environment")
	cefWndProc(cefMainThreadWindowHWND, w32.WM_SETTINGCHANGE, 0, uintptr(unsafe.Pointer(other)))
	select {
	case got := <-applicationEvents:
		t.Errorf("an unrelated setting change reported %v", events.ApplicationEventType(got.Id))
	case <-time.After(300 * time.Millisecond):
	}
}

// Dark mode was hard-coded to false, so an application asking whether the
// system was dark was told no whatever the truth was.
func TestDarkModeMatchesTheSystem(t *testing.T) {
	previous := globalApplication
	t.Cleanup(func() { globalApplication = previous })
	app := &App{}
	globalApplication = app
	cef := &cefApp{app: app}

	want := w32.IsCurrentlyDarkMode()
	if got := cef.isDarkMode(); got != want {
		t.Errorf("dark mode was reported as %v, but Windows says %v", got, want)
	}
	if !want {
		t.Log("this machine is in light mode, so this run only proves the light answer; " +
			"switch Windows to dark mode to exercise the other")
	}
}
