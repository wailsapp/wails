package window

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/png"
	"io"
	"maps"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/internal/fluidui/uitest"
	"github.com/wailsapp/wails/v3/internal/updatewindow"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
	"github.com/wailsapp/wails/v3/pkg/updater"
)

func updateIn(status updateStatus) *update {
	return &update{app: application.New(application.Options{Name: "Update"}), status: fluidui.NewProperty(status)}
}

// updateView is the window's view at the size its content has.
func updateView(t *testing.T, u *update, frameless bool, look *settings, size fluidui.Rect) (*View, uitest.App) {
	t.Helper()
	return viewOf(t, func() fluidui.Element { return u.content(frameless) }, look, size)
}

func viewOf(t *testing.T, content func() fluidui.Element, look *settings, size fluidui.Rect) (*View, uitest.App) {
	t.Helper()
	view, err := newContentView(content, look)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(view.UI.Close)
	renderer, err := testrender.New(int(size.W), int(size.H), 1, view.Theme)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { renderer.Close() })
	view.UI.SetRendererMeasurer(renderer)
	return view, uitest.App{Driver: uitest.Headless{UI: view.UI, Settle: func() error {
		view.UI.Flush()
		return view.UI.Layout(size)
	}}}
}

var updateIDs = []string{
	"update-title", "update-versions", "update-problem", "update-notes", "update-step", "update-rate", "update-progress",
	"update-skip", "update-remind", "update-close", "update-install", "update-restart", "update-retry",
}

// Each state shows what belongs to it and nothing else. All of it is in the window, and
// nothing on top of anything else, in every look and in the least room there is: a
// window's frame takes the most of its size on Windows.
func TestUpdateWindowInEachState(t *testing.T) {
	var (
		small  = fluidui.Rect{W: 332, H: 122}
		failed = fluidui.Rect{W: 404, H: 251}
		large  = fluidui.Rect{W: 504, H: 501}
	)
	release := &updater.Release{Version: "v2.0.1", Notes: strings.Repeat("- A change, and a few words about what it does for you.\n", 40), Artifact: updater.Artifact{Size: 9_227_468}}
	found := map[string]string{"update-versions": "1.0.0 → 2.0.1 · 8.8 MB", "update-notes": "", "update-close": "Close"}
	with := func(shown map[string]string, more ...string) map[string]string {
		shown = maps.Clone(shown)
		for i := 0; i < len(more); i += 2 {
			shown[more[i]] = more[i+1]
		}
		return shown
	}
	for _, test := range []struct {
		name  string
		in    updateStatus
		size  fluidui.Rect
		shown map[string]string
	}{
		{"before anything", updateStatus{state: updater.StateIdle}, small, map[string]string{"update-title": "Checking for Updates…", "update-close": "Close"}},
		{"checking", updateStatus{state: updater.StateChecking, current: "1.0.0"}, small, map[string]string{"update-title": "Checking for Updates…", "update-close": "Close"}},
		{"up to date", updateStatus{state: updater.StateUpToDate, current: "v1.0.0"}, small, map[string]string{"update-title": "You’re Up to Date", "update-versions": "Version 1.0.0", "update-close": "Close"}},
		{"available", updateStatus{state: updater.StateAvailable, current: "1.0.0", release: release}, large, map[string]string{
			"update-title": "Update Available", "update-versions": "1.0.0 → 2.0.1 · 8.8 MB", "update-notes": "",
			"update-skip": "Skip This Version", "update-remind": "Remind Me Later", "update-install": "Install Update"}},
		{"download that starts", updateStatus{state: updater.StateDownloading, current: "1.0.0", release: release}, large,
			with(found, "update-title", "Downloading Update", "update-step", "Starting download…", "update-rate", "", "update-progress", "")},
		{"downloading", updateStatus{state: updater.StateDownloading, current: "1.0.0", release: release, progress: updater.Progress{Written: 4_613_734, Total: 9_227_468, Rate: 1 << 20}}, large,
			with(found, "update-title", "Downloading Update", "update-step", "50% · 4.4 MB of 8.8 MB", "update-rate", "1.0 MB/s", "update-progress", "")},
		{"downloading, of unknown size", updateStatus{state: updater.StateDownloading, current: "1.0.0", release: release, progress: updater.Progress{Written: 2048}}, large,
			with(found, "update-title", "Downloading Update", "update-step", "Downloaded 2.0 KB", "update-rate", "", "update-progress", "")},
		{"verifying", updateStatus{state: updater.StateVerifying, current: "1.0.0", release: release}, large,
			with(found, "update-title", "Verifying Update", "update-step", "Checking signature…", "update-rate", "", "update-progress", "")},
		{"installing", updateStatus{state: updater.StateInstalling, current: "1.0.0", release: release}, large,
			with(found, "update-title", "Installing Update", "update-step", "Unpacking and staging…", "update-rate", "", "update-progress", "")},
		{"ready", updateStatus{state: updater.StateReady, current: "1.0.0", release: release}, large,
			with(found, "update-title", "Update Ready", "update-restart", "Restart & Apply")},
		{"failed", updateStatus{state: updater.StateError, current: "1.0.0", release: release, failure: updater.ErrorInfo{Stage: updater.StageCheck, Message: strings.Repeat("lookup api.example.com: no such host, ", 30)}}, failed, map[string]string{
			"update-title": "Update Failed", "update-problem": "During check: " + strings.Repeat("lookup api.example.com: no such host, ", 30), "update-close": "Close", "update-retry": "Try Again"}},
	} {
		for _, look := range []string{skins.Borealis, skins.Australis} {
			for _, frameless := range []bool{false, true} {
				t.Run(test.name+", "+look+map[bool]string{true: ", frameless"}[frameless], func(t *testing.T) {
					view, app := updateView(t, updateIn(test.in), frameless, collect([]Option{Skin(look)}), test.size)
					var shown []fluidui.WidgetInfo
					for _, id := range updateIDs {
						info, err := app.Find(t.Context(), id)
						if err != nil {
							t.Fatal(err)
						}
						text, want := test.shown[id]
						if view.UI.Visible(id) != want {
							t.Errorf("%s is shown: %v, want %v", id, !want, want)
						}
						if !want {
							continue
						}
						if id != "update-notes" && info.Text != text {
							t.Errorf("%s says %q, want %q", id, info.Text, text)
						}
						if text != "" || id == "update-notes" || id == "update-progress" {
							shown = append(shown, info)
						}
					}
					for i, info := range shown {
						b := info.Bounds
						if b.W < 8 || b.H < 6 || b.X < 0 || b.Y < 0 || b.X+b.W > test.size.W || b.Y+b.H > test.size.H {
							t.Errorf("%s is not all in the window: %+v", info.ID, b)
						}
						for _, other := range shown[i+1:] {
							o := other.Bounds
							if b.X < o.X+o.W && o.X < b.X+b.W && b.Y < o.Y+o.H && o.Y < b.Y+b.H {
								t.Errorf("%s at %+v and %s at %+v are on top of each other", info.ID, b, other.ID, o)
							}
						}
					}
				})
			}
		}
	}
}

// The texts where something is not known.
func TestUpdateWindowWithoutAllFacts(t *testing.T) {
	bare := &updater.Release{Version: "2"}
	for _, test := range []struct{ name, got, want string }{
		{"no version of its own", updateStatus{state: updater.StateAvailable, release: bare}.versions(), "2"},
		{"no size", updateStatus{state: updater.StateReady, current: "1", release: bare}.versions(), "1 → 2"},
		{"no release", updateStatus{state: updater.StateAvailable, current: "1"}.versions(), ""},
		{"up to date, version unknown", updateStatus{state: updater.StateUpToDate}.versions(), ""},
		{"no notes", updateStatus{release: bare}.notes(), "No release notes provided."},
		{"blank notes", updateStatus{release: &updater.Release{Notes: " \n"}}.notes(), "No release notes provided."},
		{"no release for notes", updateStatus{}.notes(), "No release notes provided."},
		{"no message", updateStatus{}.problem(), "An unexpected error occurred."},
		{"bytes", byteSize(1023), "1023 B"},
		{"a kilobyte", byteSize(1024), "1.0 KB"},
		{"gigabytes", byteSize(5 << 40), "5120.0 GB"},
	} {
		if test.got != test.want {
			t.Errorf("%s: %q, want %q", test.name, test.got, test.want)
		}
	}
	for _, test := range []struct {
		name string
		in   updateStatus
		want float64
	}{
		{"nothing yet", updateStatus{state: updater.StateDownloading}, 0},
		{"more than was announced", updateStatus{state: updater.StateDownloading, progress: updater.Progress{Written: 3, Total: 2}}, 1},
		{"all of it, whatever its size", updateStatus{state: updater.StateVerifying}, 1},
	} {
		if got := test.in.downloaded(); got != test.want {
			t.Errorf("%s: %v, want %v", test.name, got, test.want)
		}
	}
}

func TestUpdateWindowButtons(t *testing.T) {
	size := fluidui.Rect{W: 504, H: 501}
	for id, test := range map[string]struct {
		state updater.State
		event string
	}{
		"update-skip":    {updater.StateAvailable, updater.EventUserSkip},
		"update-remind":  {updater.StateAvailable, updater.EventUserRemind},
		"update-install": {updater.StateAvailable, updater.EventUserInstall},
		"update-close":   {updater.StateDownloading, updater.EventUserCancel},
		"update-restart": {updater.StateReady, updater.EventUserRestart},
		"update-retry":   {updater.StateError, updater.EventUserInstall},
	} {
		t.Run(id, func(t *testing.T) {
			u := updateIn(updateStatus{state: test.state})
			_, app := updateView(t, u, false, collect(nil), size)
			heard := make(chan struct{}, 1)
			t.Cleanup(u.app.Event.On(test.event, func(*application.CustomEvent) { heard <- struct{}{} }))
			if err := app.Press(t.Context(), id); err != nil {
				t.Fatal(err)
			}
			select {
			case <-heard:
			case <-time.After(10 * time.Second):
				t.Fatalf("%s was not sent", test.event)
			}
		})
	}
}

// updateHost gives an updater the application's events until the test ends, and no window.
type updateHost struct {
	app *application.App
	t   *testing.T
}

func (h updateHost) Emit(name string, data ...any) bool { return h.app.Event.Emit(name, data...) }
func (h updateHost) OnEvent(name string, heard func(any)) func() {
	stop := h.app.Event.On(name, func(event *application.CustomEvent) { heard(event.Data) })
	h.t.Cleanup(stop)
	return stop
}
func (updateHost) OpenWindow(updater.WindowOptions) updater.WindowHandle { return nil }
func (updateHost) Quit()                                                 {}

// updateSource has a release, once it can be reached. Its download takes until hold is closed.
type updateSource struct {
	release *updater.Release
	offline bool
	hold    chan struct{}
}

func (*updateSource) Name() string { return "test" }
func (s *updateSource) Check(context.Context, updater.CheckRequest) (*updater.Release, error) {
	if s.offline {
		return nil, errors.New("offline")
	}
	return s.release, nil
}
func (s *updateSource) Download(_ context.Context, _ *updater.Release, to io.Writer, progress func(written, total int64)) error {
	if s.hold != nil {
		<-s.hold
	}
	_, err := to.Write([]byte("new"))
	progress(3, 3)
	return err
}

// updatedFrom is the application with an updater for a source that has version 2.0.0.
func updatedFrom(t *testing.T, source *updateSource) *application.App {
	t.Helper()
	app := application.New(application.Options{Name: "Update"})
	previous := app.Updater
	t.Cleanup(func() { app.Updater = previous })
	app.Updater = updater.New(updateHost{app, t})
	source.release = &updater.Release{Version: "2.0.0", Notes: "New", Artifact: updater.Artifact{Filename: "app.bin", Size: 3}}
	if err := app.Updater.Init(updater.Config{CurrentVersion: "1.0.0", Providers: []updater.Provider{source}, Window: updater.WindowNone}); err != nil {
		t.Fatal(err)
	}
	return app
}

// What the window shows comes from the updater, whose events can arrive in any order.
func TestUpdateWindowFollowsTheUpdater(t *testing.T) {
	source := &updateSource{offline: true}
	app := updatedFrom(t, source)
	u := followUpdate(app)
	if got := u.status.Get(); got.state != updater.StateIdle || got.current != "1.0.0" {
		t.Fatalf("it starts with %+v", got)
	}
	until := func(what string, right func(updateStatus) bool) {
		t.Helper()
		for deadline := time.Now().Add(10 * time.Second); !right(u.status.Get()); time.Sleep(time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatalf("%s: it has %+v", what, u.status.Get())
			}
		}
	}
	if err := app.Updater.CheckAndInstall(t.Context()); err == nil {
		t.Fatal("the check should fail")
	}
	until("a failed check", func(s updateStatus) bool {
		return s.state == updater.StateError && s.failure.Stage == updater.StageCheck && strings.Contains(s.failure.Message, "offline")
	})
	source.offline = false
	if err := app.Updater.CheckAndInstall(t.Context()); err != nil {
		t.Fatal(err)
	}
	until("an update that is ready", func(s updateStatus) bool {
		return s.state == updater.StateReady && s.release == source.release && s.progress.Written == 3 && s.progress.Total == 3
	})

	u.stop()
	time.Sleep(20 * time.Millisecond) // for what was on its way
	before := u.status.Get()
	heard := make(chan struct{})
	t.Cleanup(app.Event.On(updater.EventError, func(*application.CustomEvent) { close(heard) }))
	app.Event.Emit(updater.EventError, updater.ErrorInfo{Message: "late"})
	<-heard
	time.Sleep(20 * time.Millisecond)
	if after := u.status.Get(); after.failure != before.failure {
		t.Fatalf("a closed window still listens: %+v", after.failure)
	}
}

// A new try starts from nothing, whatever brings the news of it. A download that is told to
// have started keeps the progress that was faster, also when it has ended by then.
func TestUpdateWindowProgressOfANewTry(t *testing.T) {
	source := &updateSource{hold: make(chan struct{})}
	app := updatedFrom(t, source)
	hears := func(name string, data any, shown, now updater.State, kept int64) {
		t.Helper()
		for deadline := time.Now().Add(10 * time.Second); app.Updater.State() != now; time.Sleep(time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatalf("the updater is %s, not %s", app.Updater.State(), now)
			}
		}
		u := updateIn(updateStatus{state: shown, progress: updater.Progress{Written: 5}})
		u.hear(&application.CustomEvent{Name: name, Data: data})
		if got := u.status.Get(); got.progress.Written != kept || got.state != now {
			t.Errorf("%s after %s: %+v", name, shown, got)
		}
	}
	ended := make(chan error, 1)
	go func() { ended <- app.Updater.CheckAndInstall(context.Background()) }()
	hears(updater.EventDownloadStarted, nil, updater.StateDownloading, updater.StateDownloading, 5)
	hears(updater.EventDownloadStarted, nil, updater.StateError, updater.StateDownloading, 0)
	hears(updater.EventCheckStarted, nil, updater.StateError, updater.StateDownloading, 0)
	hears(updater.EventDownloadProgress, updater.Progress{Written: 7}, updater.StateError, updater.StateDownloading, 7)
	close(source.hold)
	if err := <-ended; err != nil {
		t.Fatal(err)
	}
	hears(updater.EventDownloadStarted, nil, updater.StateAvailable, updater.StateReady, 5)
}

// A check beside the download can find something else. The window is still about the download.
func TestUpdateWindowKeepsToTheDownload(t *testing.T) {
	source := &updateSource{hold: make(chan struct{})}
	app := updatedFrom(t, source)
	fetched, newer := source.release, &updater.Release{Version: "2.1.0"}
	ended := make(chan error, 1)
	go func() { ended <- app.Updater.CheckAndInstall(context.Background()) }()
	for deadline := time.Now().Add(10 * time.Second); app.Updater.State() != updater.StateDownloading; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("the updater is %s", app.Updater.State())
		}
	}
	u := updateIn(updateStatus{state: updater.StateDownloading, release: fetched})
	found := func(release *updater.Release) *updater.Release {
		source.release = release
		if _, err := app.Updater.Check(t.Context()); err != nil {
			t.Fatal(err)
		}
		u.hear(&application.CustomEvent{Name: updater.EventUpdateAvailable, Data: release})
		return u.status.Get().release
	}
	if got := found(newer); got != fetched || u.status.Get().state != updater.StateDownloading {
		t.Errorf("during the download it shows %+v", u.status.Get())
	}
	close(source.hold)
	if err := <-ended; err != nil {
		t.Fatal(err)
	}
	if got := found(newer); got != fetched || u.status.Get().state != updater.StateReady {
		t.Errorf("with the update here it shows %+v", u.status.Get())
	}
}

// News that was overtaken by a new check is of the update before it.
func TestUpdateWindowKeepsToWhatThereIsNow(t *testing.T) {
	for event, about := range map[string][]updater.State{
		updater.EventUpdateAvailable: {updater.StateAvailable},
		updater.EventDownloadStarted: {updater.StateDownloading, updater.StateVerifying, updater.StateInstalling, updater.StateReady},
		updater.EventVerifying:       {updater.StateVerifying, updater.StateInstalling, updater.StateReady},
		updater.EventInstalling:      {updater.StateInstalling, updater.StateReady},
		updater.EventUpdateReady:     {updater.StateReady},
		updater.EventError:           nil,
	} {
		for _, state := range []updater.State{updater.StateIdle, updater.StateChecking, updater.StateUpToDate, updater.StateError, updater.StateAvailable,
			updater.StateDownloading, updater.StateVerifying, updater.StateInstalling, updater.StateReady} {
			if got, want := tells(event, state), slices.Contains(about, state); got != want {
				t.Errorf("%s while it is %s tells of the update: %v, want %v", event, state, got, want)
			}
		}
	}

	source := &updateSource{}
	app := updatedFrom(t, source)
	if _, err := app.Updater.Check(t.Context()); err != nil {
		t.Fatal(err)
	}
	u := updateIn(updateStatus{})
	u.hear(&application.CustomEvent{Name: updater.EventUpdateAvailable, Data: source.release})
	u.hear(&application.CustomEvent{Name: updater.EventUpdateReady, Data: &updater.Release{Version: "1.9.0"}})
	if got := u.status.Get(); got.release != source.release || got.state != updater.StateAvailable {
		t.Errorf("with version %s available it shows %+v", source.release.Version, got)
	}
}

// The notes come from elsewhere, so an image in them stays a placeholder with its words.
func TestUpdateWindowShowsNoImages(t *testing.T) {
	var picture bytes.Buffer
	if err := png.Encode(&picture, image.NewNRGBA(image.Rect(0, 0, 300, 300))); err != nil {
		t.Fatal(err)
	}
	notes := "![A picture](data:image/png;base64," + base64.StdEncoding.EncodeToString(picture.Bytes()) + ")"
	size := fluidui.Rect{W: 504, H: 501}
	_, window := updateView(t, updateIn(updateStatus{state: updater.StateAvailable, release: &updater.Release{Version: "2", Notes: notes}}), false, collect(nil), size)
	_, other := viewOf(t, func() fluidui.Element {
		return fluidui.FlexColumn(fluidui.NewMarkdownView(fluidui.MarkdownViewOptions{Text: notes}).ID("update-notes").Grow(1))
	}, collect(nil), size)
	height := func(app uitest.App) float64 {
		t.Helper()
		content, err := app.Find(t.Context(), "update-notes::content")
		if err != nil {
			t.Fatal(err)
		}
		return content.Bounds.H
	}
	height(window) // from now on it would load one, and so does the other
	for deadline := time.Now().Add(10 * time.Second); height(other) < 300; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("a view that may show it is %v high", height(other))
		}
	}
	time.Sleep(50 * time.Millisecond)
	if got := height(window); got >= 300 {
		t.Errorf("it shows the picture, in notes that are %v high", got)
	}
}

// A window that cannot draw opens something else in its place, and does not go before that is
// there. Another failure is told, and this one, too, where there is nothing else.
func TestUpdateWindowThatCannotDraw(t *testing.T) {
	failure := errors.New("no graphics")
	for _, test := range []struct {
		name             string
		draws, page      bool
		opened, toldOnce bool
	}{
		{"before it draws", false, true, true, false},
		{"with nothing to open instead", false, false, true, true},
		{"later", true, true, false, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			var opened, told atomic.Int32
			started, failed, settle := orInstead(func() bool {
				time.Sleep(50 * time.Millisecond) // a window takes a while
				opened.Add(1)
				return test.page
			}, func(err error) {
				if err != failure {
					t.Errorf("told of %v", err)
				}
				told.Add(1)
			})
			settle() // which does not wait for anything yet
			if test.draws {
				started()
			}
			failed(failure)
			settle()
			if got := opened.Load() == 1; got != test.opened {
				t.Errorf("something else was there when it went: %v, want %v", got, test.opened)
			}
			if got := told.Load() == 1; got != test.toldOnce {
				t.Errorf("told %d times", told.Load())
			}
		})
	}
}

// The window looks like the application's own, light and dark, and hides what is behind it.
func TestUpdateWindowHasTheLookOfTheApplication(t *testing.T) {
	previous := shownLook.Load()
	t.Cleanup(func() { shownLook.Store(previous) })
	shownLook.Store(nil)
	u := updateIn(updateStatus{})
	shown := func() *View {
		t.Helper()
		view, err := newContentView(func() fluidui.Element { return u.content(false) }, appLook())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(view.UI.Close)
		return view
	}
	if standard, _ := skins.Lookup(""); shown().Theme != standard.Light {
		t.Error("without another window it has the standard look")
	}

	brand, _ := skins.Lookup(skins.Australis)
	brand.Light.Primary, brand.Dark.Primary = fluidui.Theme{}.Background, brand.Light.Primary
	font := []byte("a font")
	application, err := newContentView(content, collect([]Option{Theme(brand), WithView(func(v *View) { v.FontData = font })}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(application.UI.Close)
	application.showBehindPage(0)
	application.keepLook()
	view := shown()
	if view.host.Preferences.Light != brand.Light || view.host.Preferences.Dark != brand.Dark {
		t.Error("it follows the system between other themes than the application's")
	}
	if view.UI.Skin() != brand.Skin || !slices.Equal(view.FontData, font) {
		t.Error("it is drawn in another way than the application")
	}

	application.host.Preferences = nil
	application.Theme = brand.Dark
	application.keepLook()
	view = shown()
	if view.Theme != brand.Dark || view.host.Preferences.Light != brand.Dark || view.host.Preferences.Dark != brand.Dark {
		t.Error("an application that is always dark gets an update window that is not")
	}
}

func TestUpdateWindowIsLeftForTheUpdater(t *testing.T) {
	content, ok := updatewindow.Content.(updateContent)
	if !ok {
		t.Fatalf("a program with this package has %T", updatewindow.Content)
	}
	t.Setenv(features.FluidUIEnv, "0")
	if window, err := content.NewUpdateWindow(application.New(application.Options{Name: "Update"}), application.WebviewWindowOptions{}, nil); window != nil || !errors.Is(err, ErrDisabled) {
		t.Fatalf("with FluidUI off it opened %v, %v", window, err)
	}
}
