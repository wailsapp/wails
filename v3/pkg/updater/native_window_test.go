package updater_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

// nativeHost can show the window without a page, unless it refuses.
type nativeHost struct {
	fakeHost
	refuses bool
	native  []updater.WindowOptions
}

func (h *nativeHost) OpenNativeWindow(opts updater.WindowOptions) updater.WindowHandle {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.native = append(h.native, opts)
	if h.refuses {
		return nil
	}
	h.window = &fakeWindow{}
	return h.window
}

// The window needs no page where the host can do without one, and the application has not
// written one of its own.
func TestCheckAndInstall_NativeWindow(t *testing.T) {
	options := updater.WindowOptions{Title: "News", Width: 700, Height: 500, Frameless: true, AlwaysOnTop: true, DisableResize: true}
	for _, test := range []struct {
		name          string
		window        updater.WindowOption
		refuses       bool
		native, pages int
		options       updater.WindowOptions
	}{
		{name: "by default", native: 1, options: updater.WindowOptions{Title: "Software Update", Width: 348, Height: 161}},
		{name: "with options", window: &updater.BuiltinWindow{Options: options}, native: 1, options: options},
		{name: "with HTML", window: &updater.BuiltinWindow{HTML: "<p>mine</p>"}, pages: 1},
		{name: "with CSS", window: &updater.BuiltinWindow{CSS: "body { color: red }"}, pages: 1},
		{name: "where it cannot be shown", refuses: true, native: 1, pages: 1, options: updater.WindowOptions{Title: "Software Update", Width: 348, Height: 161}},
		{name: "without a window", window: updater.WindowNone},
		{name: "with the application's window", window: updater.BYOWindow(&fakeWindow{})},
	} {
		t.Run(test.name, func(t *testing.T) {
			host := &nativeHost{refuses: test.refuses}
			u := updater.New(host)
			if err := u.Init(updater.Config{CurrentVersion: "1.0.0", Providers: []updater.Provider{&fakeProvider{name: "p"}}, Window: test.window}); err != nil {
				t.Fatal(err)
			}
			if err := u.CheckAndInstall(context.Background()); err != nil {
				t.Fatal(err)
			}
			if len(host.native) != test.native || len(host.openCalls) != test.pages {
				t.Fatalf("opened %d native windows and %d pages, want %d and %d", len(host.native), len(host.openCalls), test.native, test.pages)
			}
			if test.native == 1 && !reflect.DeepEqual(host.native[0], test.options) {
				t.Errorf("the native window got %+v, want %+v", host.native[0], test.options)
			}
			if test.pages == 1 && host.openCalls[0].InitialHTML == "" {
				t.Error("the page is empty")
			}
			// A page says itself when it is ready. A native window has nothing to load, so
			// what a listener is told then comes at once.
			ready := test.native == 1 && !test.refuses
			for _, name := range []string{updater.EventWindowReady, updater.EventMeta} {
				if got := slices.Contains(host.names(), name); got != ready {
					t.Errorf("%s was sent: %v, want %v", name, got, ready)
				}
			}
			if ready {
				host.Emit(updater.EventUserCancel)
				if !host.window.closed {
					t.Error("Close left the native window open")
				}
			}
		})
	}
}

// One that opens during a download is told what is downloaded: it has no page that asks.
func TestCheckAndInstall_NativeWindow_DuringADownload(t *testing.T) {
	host := &nativeHost{}
	duringADownload(t, host, withoutWindow, func(u *updater.Updater, _ *heldProvider) {
		host.mu.Lock()
		host.events = nil
		host.mu.Unlock()
		if err := u.CheckAndInstall(context.Background()); !errors.Is(err, updater.ErrDownloadInProgress) {
			t.Errorf("it said %v", err)
		}
		shown, _ := host.payloadFor(updater.EventDownloadStarted).(*updater.Release)
		if len(host.native) != 1 || shown == nil || shown.Version != "2.0.0" {
			t.Fatalf("%d windows, told of %+v", len(host.native), shown)
		}
		if opts := host.native[0]; opts.Width != 520 || opts.Height != 540 {
			t.Errorf("it opens as %d×%d", opts.Width, opts.Height)
		}
	})
}

// With an update that waits for the restart, the next window starts over with the check.
func TestCheckAndInstall_NativeWindow_WithAStagedUpdate(t *testing.T) {
	host := &nativeHost{}
	u := newConfigured(t, host, &fakeProvider{name: "p", rel: version("2.0.0"), body: []byte("x")})
	for want := 1; want <= 2; want++ {
		if err := u.CheckAndInstall(context.Background()); err != nil || len(host.native) != want {
			t.Fatalf("opened %d windows, want %d, and said %v", len(host.native), want, err)
		}
	}
}
