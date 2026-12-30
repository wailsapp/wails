package updater_test

import (
	"context"
	"errors"
	"io"
	"slices"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

// heldProvider has version 2.0.0. Its download starts, and then waits for the test.
type heldProvider struct {
	fakeProvider
	started, goOn chan struct{}
}

func (p *heldProvider) Download(ctx context.Context, release *updater.Release, dst io.Writer, progress func(int64, int64)) error {
	close(p.started)
	<-p.goOn
	return p.fakeProvider.Download(ctx, release, dst, progress)
}

func version(name string) *updater.Release {
	return &updater.Release{Version: name, Artifact: updater.Artifact{Filename: "app.bin", Size: 1}}
}

// duringADownload calls what happens while an update is on its way, and then lets the
// download end.
func duringADownload(t *testing.T, host updater.Host, install func(*updater.Updater) error, happens func(*updater.Updater, *heldProvider)) *updater.Updater {
	t.Helper()
	provider := &heldProvider{fakeProvider{name: "p", rel: version("2.0.0"), body: []byte("x")}, make(chan struct{}), make(chan struct{})}
	u := newConfigured(t, host, provider)
	ended := make(chan error, 1)
	go func() { ended <- install(u) }()
	select {
	case <-provider.started:
	case err := <-ended:
		t.Fatalf("no download: %v", err)
	}
	happens(u, provider)
	close(provider.goOn)
	if err := <-ended; err != nil {
		t.Fatal(err)
	}
	return u
}

// withWindow is an update as the user asks for it, withoutWindow one that the application
// fetches by itself.
func withWindow(u *updater.Updater) error { return u.CheckAndInstall(context.Background()) }
func withoutWindow(u *updater.Updater) error {
	if _, err := u.Check(context.Background()); err != nil {
		return err
	}
	return u.DownloadAndInstall(context.Background())
}

// A check that the application makes beside a download, or while the update waits for the
// restart, says what it found. How far the download is remains the state, whatever that was.
func TestCheck_BesideADownload_KeepsTheState(t *testing.T) {
	offline := errors.New("offline")
	for name, test := range map[string]struct {
		found *updater.Release
		fails error
		event string
	}{
		"the same":      {version("2.0.0"), nil, updater.EventUpdateAvailable},
		"a newer one":   {version("2.1.0"), nil, updater.EventUpdateAvailable},
		"nothing":       {nil, nil, updater.EventNoUpdate},
		"nobody's home": {nil, offline, updater.EventError},
	} {
		t.Run(name, func(t *testing.T) {
			host := &fakeHost{}
			var source *heldProvider
			check := func(u *updater.Updater, during updater.State) {
				t.Helper()
				source.rel, source.checkErr = test.found, test.fails
				host.mu.Lock()
				host.events = nil
				host.mu.Unlock()
				found, err := u.Check(context.Background())
				if found != test.found || (err != nil) != (test.fails != nil) {
					t.Errorf("found %v, %v", found, err)
				}
				assertEventNames(t, host.names(), []string{updater.EventCheckStarted, test.event})
				if u.State() != during {
					t.Errorf("after the check it is %s, want %s", u.State(), during)
				}
			}
			u := duringADownload(t, host, withWindow, func(u *updater.Updater, provider *heldProvider) {
				source = provider
				check(u, updater.StateDownloading)
			})
			check(u, updater.StateReady)
		})
	}
}

// The periodic check leaves an update alone that waits for the restart, also when the
// application has made a check of its own since.
func TestInit_CheckInterval_LeavesAStagedUpdateAfterACheck(t *testing.T) {
	provider := &fakeProvider{name: "p", rel: version("2.0.0"), body: []byte("x")}
	u := updater.New(&fakeHost{})
	if err := u.Init(updater.Config{CurrentVersion: "1.0.0", Providers: []updater.Provider{provider}, CheckInterval: 200 * time.Millisecond, Window: updater.WindowNone}); err != nil {
		t.Fatal(err)
	}
	defer u.StopPeriodicCheck()
	if err := u.CheckAndInstall(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := u.Check(context.Background()); err != nil {
		t.Fatal(err)
	}
	time.Sleep(700 * time.Millisecond)
	u.StopPeriodicCheck()
	if provider.downloads != 1 || provider.calls != 2 {
		t.Errorf("%d downloads and %d checks, want 1 and 2", provider.downloads, provider.calls)
	}
}

// windowThatCloses is a window that a click on its title bar can close, unknown to the updater.
type windowThatCloses struct {
	fakeWindow
	gone         bool
	raised       int
	opened, size [2]int
}

func (w *windowThatCloses) BringToFront() bool {
	if !w.gone {
		w.raised++
	}
	return !w.gone
}
func (w *windowThatCloses) SetSize(width, height int) { w.size = [2]int{width, height} }

type windowsHost struct {
	fakeHost
	windows []*windowThatCloses
}

func (h *windowsHost) OpenWindow(opts updater.WindowOptions) updater.WindowHandle {
	size := [2]int{opts.Width, opts.Height}
	window := &windowThatCloses{opened: size, size: size}
	h.windows = append(h.windows, window)
	return window
}

// Asked for updates during a download, the updater shows the window that has it. One that
// was closed opens again, with room for the download from the start, and told what is
// downloaded, which is not what a check has found since.
func TestCheckAndInstall_DuringADownload_ShowsIt(t *testing.T) {
	for name, test := range map[string]struct {
		install         func(*updater.Updater) error
		before          func(*windowsHost)
		windows, raised int
	}{
		"open":                    {withWindow, func(*windowsHost) {}, 1, 1},
		"closed by its button":    {withWindow, func(h *windowsHost) { h.Emit(updater.EventUserCancel) }, 2, 0},
		"closed by its title bar": {withWindow, func(h *windowsHost) { h.windows[0].gone = true }, 2, 0},
		"none so far":             {withoutWindow, func(*windowsHost) {}, 1, 0},
	} {
		t.Run(name, func(t *testing.T) {
			host := &windowsHost{}
			u := duringADownload(t, host, test.install, func(u *updater.Updater, provider *heldProvider) {
				provider.rel = version("2.1.0")
				if _, err := u.Check(context.Background()); err != nil {
					t.Fatal(err)
				}
				test.before(host)
				host.mu.Lock()
				host.events = nil
				host.mu.Unlock()
				if err := u.CheckAndInstall(context.Background()); !errors.Is(err, updater.ErrDownloadInProgress) {
					t.Errorf("it said %v", err)
				}
				if provider.calls != 2 || slices.Contains(host.names(), updater.EventCheckStarted) {
					t.Error("it checked again")
				}
				if len(host.windows) != test.windows {
					t.Fatalf("%d windows, want %d", len(host.windows), test.windows)
				}
				window := host.windows[test.windows-1]
				if full := [2]int{520, 540}; window.closed || window.size != full || test.raised == 0 && window.opened != full {
					t.Errorf("the window is closed: %v, opened as %v, and is %v", window.closed, window.opened, window.size)
				}
				if raised := host.windows[0].raised; raised != test.raised {
					t.Errorf("the first window came to the front %d times, want %d", raised, test.raised)
				}
				host.Emit(updater.EventWindowReady) // as the page says when it has loaded
				if shown, _ := host.payloadFor(updater.EventDownloadStarted).(*updater.Release); shown == nil || shown.Version != "2.0.0" {
					t.Errorf("a new page is told of %+v", shown)
				}
				for name, listeners := range host.listeners {
					if len(listeners) != 1 {
						t.Errorf("%d listeners for %s", len(listeners), name)
					}
				}
			})
			if u.State() != updater.StateReady {
				t.Errorf("it ends as %s", u.State())
			}
		})
	}
}

// A window of the application's own is the application's to show. It gets room for the
// download, also if that began without it.
func TestCheckAndInstall_DuringADownload_LeavesOtherWindows(t *testing.T) {
	for name, test := range map[string]struct {
		own     bool
		install func(*updater.Updater) error
	}{
		"none":                 {false, withWindow},
		"its own":              {true, withWindow},
		"its own from here on": {true, withoutWindow},
	} {
		mine, option := &windowThatCloses{}, updater.WindowNone
		if test.own {
			option = updater.BYOWindow(mine)
		}
		host := &windowsHost{}
		provider := &heldProvider{fakeProvider{name: "p", rel: version("2.0.0"), body: []byte("x")}, make(chan struct{}), make(chan struct{})}
		u := updater.New(host)
		if err := u.Init(updater.Config{CurrentVersion: "1.0.0", Providers: []updater.Provider{provider}, Window: option}); err != nil {
			t.Fatal(err)
		}
		ended := make(chan error, 1)
		go func() { ended <- test.install(u) }()
		<-provider.started
		if err := u.CheckAndInstall(context.Background()); !errors.Is(err, updater.ErrDownloadInProgress) {
			t.Errorf("%s: it said %v", name, err)
		}
		if test.own && mine.size != [2]int{520, 540} {
			t.Errorf("%s: its size is %v", name, mine.size)
		}
		close(provider.goOn)
		if err := <-ended; err != nil {
			t.Fatal(err)
		}
		if provider.calls != 1 || len(host.windows) != 0 || mine.closed || mine.raised != 0 {
			t.Errorf("%s: %d checks, %d windows opened, the own one is closed: %v, and came to the front %d times", name, provider.calls, len(host.windows), mine.closed, mine.raised)
		}
	}
}

// With an update that waits for the restart, CheckAndInstall starts over: there may be a
// newer one. The state follows it.
func TestCheckAndInstall_WithAStagedUpdate_StartsOver(t *testing.T) {
	host := &windowsHost{}
	provider := &changingProvider{fakeProvider{name: "p", rel: version("2.0.0"), body: []byte("x")}, make(chan func(*fakeProvider), 1)}
	u := newConfigured(t, host, provider)
	if err := u.CheckAndInstall(context.Background()); err != nil {
		t.Fatal(err)
	}
	var during updater.State
	provider.tries <- func(p *fakeProvider) { p.rel, during = version("2.1.0"), u.State() }
	if err := u.CheckAndInstall(context.Background()); err != nil {
		t.Fatal(err)
	}
	if during != updater.StateChecking || u.State() != updater.StateReady || provider.downloads != 2 {
		t.Errorf("%s during the check, %s in the end, %d downloads", during, u.State(), provider.downloads)
	}
	host.mu.Lock()
	host.events = nil
	host.mu.Unlock()
	host.Emit(updater.EventWindowReady)
	if shown, _ := host.payloadFor(updater.EventUpdateReady).(*updater.Release); shown == nil || shown.Version != "2.1.0" {
		t.Errorf("a new page is told of %+v", shown)
	}
	provider.tries <- func(p *fakeProvider) { p.checkErr = errors.New("offline") }
	if err := u.CheckAndInstall(context.Background()); err == nil || u.State() != updater.StateError {
		t.Errorf("a check that fails leaves %s, %v", u.State(), err)
	}
}
