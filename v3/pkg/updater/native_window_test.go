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
	instead func() // for a window that turns out to be unable to draw
}

func (h *nativeHost) OpenNativeWindow(opts updater.WindowOptions, instead func()) updater.WindowHandle {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.native = append(h.native, opts)
	if h.refuses {
		return nil
	}
	h.window, h.instead = &fakeWindow{}, instead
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

// A window that turns out to be unable to draw is replaced by the page, which has the size
// for what there is by now and is told what it has missed. Once closed, neither comes back.
func TestCheckAndInstall_NativeWindow_ThatCannotDraw(t *testing.T) {
	for _, test := range []struct {
		name          string
		provider      *fakeProvider
		width, height int
		told          string
	}{
		{"nothing new", &fakeProvider{name: "p"}, 348, 161, updater.EventNoUpdate},
		{"a check that failed", &fakeProvider{name: "p", checkErr: errors.New("offline")}, 420, 290, updater.EventError},
		{"an update that is ready", &fakeProvider{name: "p", rel: version("2.0.0"), body: []byte("x")}, 520, 540, updater.EventUpdateReady},
	} {
		t.Run(test.name, func(t *testing.T) {
			host := &nativeHost{}
			u := newConfigured(t, host, test.provider)
			_ = u.CheckAndInstall(context.Background())
			first := host.payloadFor(test.told)
			host.instead()
			if len(host.openCalls) != 1 {
				t.Fatalf("opened %d pages", len(host.openCalls))
			}
			if page := host.openCalls[0]; page.InitialHTML == "" || page.Width != test.width || page.Height != test.height {
				t.Errorf("the page has %d characters at %d×%d, want %d×%d", len(page.InitialHTML), page.Width, page.Height, test.width, test.height)
			}
			host.mu.Lock()
			host.events = nil
			host.mu.Unlock()
			host.Emit(updater.EventWindowReady) // as the page does
			if !slices.Contains(host.names(), test.told) || !reflect.DeepEqual(host.payloadFor(test.told), first) {
				t.Errorf("the page is told %v, not again of %s %+v", host.names(), test.told, first)
			}
			host.Emit(updater.EventUserCancel)
			if !host.window.closed {
				t.Error("Close left the page open")
			}
			if host.instead(); len(host.openCalls) != 1 {
				t.Error("a window that was closed came back as a page")
			}
		})
	}
}

// checkedMeanwhile does something while it is asked for a release.
type checkedMeanwhile struct {
	fakeProvider
	does func()
}

func (p *checkedMeanwhile) Check(ctx context.Context, request updater.CheckRequest) (*updater.Release, error) {
	p.does()
	return p.fakeProvider.Check(ctx, request)
}

// Most such windows fail with their first picture, while the check is still going on. The page
// starts out as the window did, and an error that comes while it is there is told once.
func TestCheckAndInstall_NativeWindow_ThatCannotDraw_DuringTheCheck(t *testing.T) {
	options := updater.WindowOptions{Title: "News", Width: 700, Height: 500, AlwaysOnTop: true}
	host := &nativeHost{}
	provider := &checkedMeanwhile{fakeProvider{name: "p", checkErr: errors.New("offline")}, func() { host.instead() }}
	u := updater.New(host)
	if err := u.Init(updater.Config{CurrentVersion: "1.0.0", Providers: []updater.Provider{provider}, Window: &updater.BuiltinWindow{Options: options}}); err != nil {
		t.Fatal(err)
	}
	if err := u.CheckAndInstall(context.Background()); err == nil {
		t.Fatal("the check should fail")
	}
	if len(host.openCalls) != 1 || host.openCalls[0].InitialHTML == "" {
		t.Fatalf("opened %+v", host.openCalls)
	}
	page := host.openCalls[0]
	page.InitialHTML = ""
	if !reflect.DeepEqual(page, options) {
		t.Errorf("the page got %+v, want %+v", page, options)
	}
}

// A page can be ready just as the check fails, when it gets its size for that and has not been
// told yet. It is that error it hears of.
func TestCheckAndInstall_NativeWindow_ThatCannotDraw_AsTheCheckFails(t *testing.T) {
	host := &askedHost{}
	provider := &checkedMeanwhile{fakeProvider{name: "p", checkErr: errors.New("offline")}, func() { host.instead() }}
	err := newConfigured(t, host, provider).CheckAndInstall(context.Background())
	if err == nil {
		t.Fatal("the check should fail")
	}
	want := updater.ErrorInfo{Stage: updater.StageCheck, Message: err.Error()}
	told := 0
	for _, event := range host.events {
		if event.Name == updater.EventError {
			if told++; event.Data != want {
				t.Errorf("it is told %+v, want %+v", event.Data, want)
			}
		}
	}
	if told != 2 { // as it asks, and as the check ends
		t.Errorf("it is told %d times", told)
	}
}

// askedHost has a page that asks how things stand whenever it gets a new size.
type askedHost struct{ nativeHost }

func (h *askedHost) OpenWindow(opts updater.WindowOptions) updater.WindowHandle {
	h.nativeHost.OpenWindow(opts)
	return askingPage{h.window, h}
}

type askingPage struct {
	*fakeWindow
	host *askedHost
}

func (p askingPage) SetSize(int, int) { p.host.Emit(updater.EventWindowReady) }

// Where it fails right as it opens, the page waits for the session that it belongs to.
func TestCheckAndInstall_NativeWindow_ThatFailsAsItOpens(t *testing.T) {
	host := &failingHost{opened: make(chan struct{})}
	u := newConfigured(t, host, &fakeProvider{name: "p"})
	if err := u.CheckAndInstall(context.Background()); err != nil {
		t.Fatal(err)
	}
	<-host.opened
	if len(host.openCalls) != 1 {
		t.Fatalf("opened %d pages", len(host.openCalls))
	}
}

// failingHost wants the page before it has said that there is a window.
type failingHost struct {
	fakeHost
	opened chan struct{}
}

func (h *failingHost) OpenNativeWindow(_ updater.WindowOptions, instead func()) updater.WindowHandle {
	go func() { instead(); close(h.opened) }()
	return &fakeWindow{}
}

// A window that was there when the check failed has heard so.
func TestReplayOfAnErrorIsForAPageThatMissedIt(t *testing.T) {
	host := &fakeHost{}
	u := newConfigured(t, host, &fakeProvider{name: "p", checkErr: errors.New("offline")})
	if err := u.CheckAndInstall(context.Background()); err == nil {
		t.Fatal("the check should fail")
	}
	host.events = nil
	host.Emit(updater.EventWindowReady)
	if names := host.names(); slices.Contains(names, updater.EventError) {
		t.Errorf("it is told %v", names)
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
