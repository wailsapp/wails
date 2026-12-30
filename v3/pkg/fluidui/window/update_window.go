package window

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/updatewindow"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
	"github.com/wailsapp/wails/v3/pkg/updater"
)

func init() { updatewindow.Content = updateContent{} }

// updateContent is the updater's own window without a web page. It has the look of the
// application's windows.
type updateContent struct{}

func (updateContent) NewUpdateWindow(app *application.App, options application.WebviewWindowOptions, instead func() bool) (*application.WebviewWindow, error) {
	if features.FluidUIDisabled() {
		return nil, ErrDisabled
	}
	update := followUpdate(app)
	host := hosted{content: func() fluidui.Element { return update.content(options.Frameless) }, settings: appLook()}.windowOptions(options)
	host.instead = instead
	window, err := NewWindow(app, host)
	if err != nil {
		update.stop()
		return nil, err
	}
	go func() {
		<-window.Done()
		update.stop()
	}()
	return window.Native, nil
}

// orInstead has a window that fails before it has started open something instead. settle waits
// until that is there, as an application ends with its last window. Any other failure is told,
// and so is this one if there is nothing to open.
func orInstead(instead func() bool, tell func(error)) (started func(), failed func(error), settle func()) {
	var draws atomic.Bool
	var opening sync.WaitGroup
	started = func() { draws.Store(true) }
	failed = func(err error) {
		if draws.Load() {
			tell(err)
			return
		}
		opening.Go(func() { // the main thread, which this is on, is needed for a window
			if !instead() {
				tell(err)
			}
		})
	}
	return started, failed, opening.Wait
}

// update is how far an update has got, from what the updater says.
type update struct {
	app    *application.App
	status *fluidui.Property[updateStatus]
	cancel []func()
}

type updateStatus struct {
	state    updater.State
	current  string
	release  *updater.Release
	progress updater.Progress
	failure  updater.ErrorInfo
}

func followUpdate(app *application.App) *update {
	u := &update{app: app, status: fluidui.NewProperty(updateStatus{current: app.Updater.CurrentVersion()})}
	for _, name := range []string{
		updater.EventCheckStarted, updater.EventUpdateAvailable, updater.EventNoUpdate,
		updater.EventDownloadStarted, updater.EventDownloadProgress, updater.EventVerifying,
		updater.EventInstalling, updater.EventUpdateReady, updater.EventError,
	} {
		u.cancel = append(u.cancel, app.Event.On(name, u.hear))
	}
	// Only now, so that no change between the two is missed.
	u.status.Update(func(s updateStatus) updateStatus { s.state = app.Updater.State(); return s })
	return u
}

func (u *update) stop() {
	for _, cancel := range u.cancel {
		cancel()
	}
}

func (u *update) hear(event *application.CustomEvent) {
	u.status.Update(func(s updateStatus) updateStatus {
		// Events can overtake each other, so where the update is now comes from the updater.
		before := s.state
		s.state = u.app.Updater.State()
		if s.state == updater.StateDownloading && before != s.state { // a new try starts from nothing
			s.progress = updater.Progress{}
		}
		switch said := event.Data.(type) {
		case *updater.Release:
			if tells(event.Name, s.state) {
				s.release = said
			}
		case updater.Progress:
			s.progress = said
		case updater.ErrorInfo:
			s.failure = said
		}
		return s
	})
}

// tells reports whether the release of an event is the one that the update is about now. What a
// check finds beside a download is not, and neither is what comes late from an update before
// it: this one has not got as far.
func tells(event string, state updater.State) bool {
	events := []string{updater.EventUpdateAvailable, updater.EventDownloadStarted, updater.EventVerifying, updater.EventInstalling, updater.EventUpdateReady}
	states := []updater.State{updater.StateAvailable, updater.StateDownloading, updater.StateVerifying, updater.StateInstalling, updater.StateReady}
	at, now := slices.Index(events, event), slices.Index(states, state)
	return at >= 0 && (at == now || 0 < at && at < now)
}

// noImages is for the notes of a release, which come from elsewhere.
func noImages(string) (*fluidui.Bitmap, error) {
	return nil, errors.New("images are not shown here")
}

func (u *update) content(frameless bool) fluidui.Element {
	text := func(words func(updateStatus) string) fluidui.Element {
		return fluidui.Text("").BindText(fluidui.Computed(u.status, words))
	}
	during := func(states ...updater.State) fluidui.Ref[bool] {
		return fluidui.Computed(u.status, func(s updateStatus) bool { return slices.Contains(states, s.state) })
	}
	icon := func(glyph lucide.Icon, colour fluidui.ThemeColor, states ...updater.State) fluidui.Element {
		return fluidui.NewIcon(glyph, fluidui.IconOptions{Color: colour}).Size(28, 28).NoShrink().BindVisible(during(states...))
	}
	button := func(label, event string, states ...updater.State) fluidui.Element {
		return fluidui.Button(label).OnClick(func() { u.app.Event.Emit(event) }).BindVisible(during(states...))
	}

	// A text field, so that what went wrong can be selected and copied.
	problem := fluidui.Textarea().ID("update-problem").AccessibleName("What went wrong").FontSize(14).BindText(fluidui.Computed(u.status, updateStatus.problem))
	problem.Widget.ReadOnly = true

	header := fluidui.FlexRow(
		fluidui.NewSpinner().Size(28, 28).NoShrink().BindVisible(during(updater.StateUnconfigured, updater.StateIdle, updater.StateChecking)),
		icon(lucide.CircleArrowDown, fluidui.ColorPrimary, updater.StateAvailable, updater.StateDownloading, updater.StateVerifying, updater.StateInstalling),
		icon(lucide.CircleCheck, fluidui.ColorPrimary, updater.StateReady, updater.StateUpToDate),
		icon(lucide.CircleAlert, fluidui.ColorDestructive, updater.StateError),
		fluidui.FlexColumn(
			text(updateStatus.title).ID("update-title").FontSize(17).Weight(600),
			text(updateStatus.versions).ID("update-versions").Muted().BindVisible(fluidui.Computed(u.status, func(s updateStatus) bool { return s.versions() != "" })),
		).Gap(2).Grow(1),
	).Gap(12).Align(fluidui.AlignCenter)
	if frameless {
		header = header.WindowDrag()
	}

	return fluidui.FlexColumn(
		header,
		problem.Basis(fluidui.Px(0)).MinHeight(fluidui.Px(0)).Grow(1).BindVisible(during(updater.StateError)),
		fluidui.FlexColumn(
			fluidui.NewMarkdownView(fluidui.MarkdownViewOptions{OnLink: u.open, Images: fluidui.MarkdownImageOptions{Load: noImages}}).ID("update-notes").Grow(1).BindText(fluidui.Computed(u.status, updateStatus.notes)),
		).Border(1, fluidui.Solid(fluidui.ColorBorder)).Radius(8).ClipContent().Grow(1).
			BindVisible(during(updater.StateAvailable, updater.StateDownloading, updater.StateVerifying, updater.StateInstalling, updater.StateReady)),
		fluidui.FlexColumn(
			fluidui.FlexRow(
				text(updateStatus.step).ID("update-step").Grow(1),
				text(updateStatus.rate).ID("update-rate").Muted(),
			).Gap(12),
			fluidui.NewProgress(0).ID("update-progress").AccessibleName("Downloaded").Fluid().BindNumber(fluidui.Computed(u.status, updateStatus.downloaded)),
		).Gap(8).BindVisible(during(updater.StateDownloading, updater.StateVerifying, updater.StateInstalling)),
		fluidui.FlexRow(
			button("Skip This Version", updater.EventUserSkip, updater.StateAvailable).ID("update-skip").Variant(fluidui.Ghost),
			fluidui.FlexRow().Grow(1),
			button("Remind Me Later", updater.EventUserRemind, updater.StateAvailable).ID("update-remind").Variant(fluidui.Outline),
			button("Close", updater.EventUserCancel, updater.StateUnconfigured, updater.StateIdle, updater.StateChecking, updater.StateDownloading, updater.StateVerifying,
				updater.StateInstalling, updater.StateReady, updater.StateUpToDate, updater.StateError).ID("update-close").Variant(fluidui.Outline),
			button("Install Update", updater.EventUserInstall, updater.StateAvailable).ID("update-install"),
			button("Restart & Apply", updater.EventUserRestart, updater.StateReady).ID("update-restart"),
			button("Try Again", updater.EventUserInstall, updater.StateError).ID("update-retry"),
		).Gap(8),
	).Padding(20).Gap(16).Justify(fluidui.SpaceBetween)
}

// open shows a page that the release notes link to in the browser.
func (u *update) open(url string) {
	if strings.HasPrefix(url, "https://") || strings.HasPrefix(url, "http://") {
		_ = u.app.Browser.OpenURL(url)
	}
}

func (s updateStatus) title() string {
	switch s.state {
	case updater.StateAvailable:
		return "Update Available"
	case updater.StateDownloading:
		return "Downloading Update"
	case updater.StateVerifying:
		return "Verifying Update"
	case updater.StateInstalling:
		return "Installing Update"
	case updater.StateReady:
		return "Update Ready"
	case updater.StateUpToDate:
		return "You’re Up to Date"
	case updater.StateError:
		return "Update Failed"
	}
	return "Checking for Updates…"
}

// versions is the version that runs, and the one it is updated to with its size.
func (s updateStatus) versions() string {
	version := func(name string) string { return strings.TrimPrefix(name, "v") }
	switch {
	case s.state == updater.StateUpToDate && s.current != "":
		return "Version " + version(s.current)
	case s.state == updater.StateUpToDate || s.state == updater.StateError || s.release == nil:
		return ""
	}
	words := version(s.release.Version)
	if s.current != "" {
		words = version(s.current) + " → " + words
	}
	if s.release.Artifact.Size > 0 {
		words += " · " + byteSize(s.release.Artifact.Size)
	}
	return words
}

func (s updateStatus) notes() string {
	if s.release == nil || strings.TrimSpace(s.release.Notes) == "" {
		return "No release notes provided."
	}
	return s.release.Notes
}

func (s updateStatus) problem() string {
	message := s.failure.Message
	if message == "" {
		message = "An unexpected error occurred."
	}
	if s.failure.Stage != "" {
		message = "During " + string(s.failure.Stage) + ": " + message
	}
	return message
}

func (s updateStatus) step() string {
	switch {
	case s.state == updater.StateVerifying:
		return "Checking signature…"
	case s.state == updater.StateInstalling:
		return "Unpacking and staging…"
	case s.progress.Total > 0:
		return fmt.Sprintf("%.0f%% · %s of %s", s.downloaded()*100, byteSize(s.progress.Written), byteSize(s.progress.Total))
	case s.progress.Written > 0:
		return "Downloaded " + byteSize(s.progress.Written)
	}
	return "Starting download…"
}

func (s updateStatus) rate() string {
	if s.state != updater.StateDownloading || s.progress.Rate < 1 {
		return ""
	}
	return byteSize(int64(s.progress.Rate)) + "/s"
}

// downloaded is how much of the update is here, from 0 to 1.
func (s updateStatus) downloaded() float64 {
	switch {
	case s.state == updater.StateVerifying || s.state == updater.StateInstalling:
		return 1
	case s.progress.Total <= 0:
		return 0
	}
	return min(1, float64(s.progress.Written)/float64(s.progress.Total))
}

func byteSize(bytes int64) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d B", bytes)
	}
	size, unit := float64(bytes)/1024, 0
	for ; size >= 1024 && unit < 2; unit++ {
		size /= 1024
	}
	return fmt.Sprintf("%.1f %s", size, []string{"KB", "MB", "GB"}[unit])
}

// shownLook is the look of the window that opened or changed its theme last.
var shownLook atomic.Pointer[settings]

// keepLook notes how the view is drawn, for the updater's window to look the same.
func (v *View) keepLook() {
	solid := func(theme fluidui.Theme) fluidui.Theme {
		theme.Background.A, theme.Sidebar.A = 255, 255 // also where the window is see-through
		return theme
	}
	family := skins.Family{Skin: v.UI.Skin(), Light: solid(v.Theme), Dark: solid(v.Theme)}
	if p := v.host.Preferences; p != nil && p.Fields&fluidui.PreferenceColorScheme != 0 {
		family.Light, family.Dark = solid(p.Light), solid(p.Dark)
	}
	text, mono, bold, smoothing := v.FontData, v.MonoFontData, v.MonoBoldFontData, v.FontSmoothing
	shownLook.Store(collect([]Option{Theme(family), WithView(func(v *View) {
		v.FontData, v.MonoFontData, v.MonoBoldFontData, v.FontSmoothing = text, mono, bold, smoothing
	})}))
}

func appLook() *settings {
	if look := shownLook.Load(); look != nil {
		return look
	}
	return collect(nil)
}
