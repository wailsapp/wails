package view

import (
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/reactive"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// LiveDirectoryEnv names the folder a development run reads its views from
// instead of the embedded copy. wails3 dev sets it. Production builds ignore it.
const LiveDirectoryEnv = "WAILS_FLUIDUI_DIR"

const (
	livePollInterval = 200 * time.Millisecond
	problemWidget    = "wails:view-problem"
)

// viewSource is what a view was read from, so it can be read again.
type viewSource struct {
	files    fs.FS
	name     string
	bindings *Bindings
}

// liveSource is the folder a development view follows.
type liveSource struct {
	directory string
	loaded    string // the fingerprint of what is on screen
	stop      chan struct{}
}

// reload is the outcome of reading changed files, for the render thread.
type reload struct {
	view *View
	err  error
	// registered means the application caused it, by registering a component.
	registered bool
}

func liveDirectory() string {
	if liveViewsAllowed {
		return os.Getenv(LiveDirectoryEnv)
	}
	return ""
}

func (v *View) startWatching() {
	if v.live == nil || v.live.stop != nil {
		return
	}
	v.live.stop = make(chan struct{})
	v.images = imageFingerprint(v.live.directory)
	go v.watchFiles(v.live.stop, livePollInterval)
}

func (v *View) stopWatching() {
	if v.live != nil && v.live.stop != nil {
		close(v.live.stop)
		v.live.stop = nil
	}
}

// fingerprint describes the folder cheaply enough to compare several times a
// second. Polling works on every platform and sees editors that save by rename.
func fingerprint(directory string) string {
	return fingerprintOf(directory, func(string) bool { return true })
}

// imageFingerprint describes the images alone. A view can show a new image with
// every view file unchanged, so comparing the files read does not see it.
func imageFingerprint(directory string) string {
	return fingerprintOf(directory, func(path string) bool {
		return slices.Contains([]string{".png", ".jpg", ".jpeg", ".gif"}, strings.ToLower(filepath.Ext(path)))
	})
}

func fingerprintOf(directory string, wanted func(path string) bool) string {
	var state strings.Builder
	_ = filepath.WalkDir(directory, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || strings.HasPrefix(entry.Name(), ".") || strings.HasSuffix(path, ".go") || !wanted(path) {
			return nil
		}
		if info, err := entry.Info(); err == nil {
			fmt.Fprintln(&state, path, info.ModTime().UnixNano(), info.Size())
		}
		return nil
	})
	return state.String()
}

// watchFiles reads the views again once the folder has stopped changing, so a
// save seen part way through is not reported as a mistake.
func (v *View) watchFiles(stop <-chan struct{}, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	loaded, seen := v.live.loaded, v.live.loaded
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
		}
		current := fingerprint(v.live.directory)
		if current != seen {
			seen = current
			continue
		}
		if current == loaded {
			continue
		}
		loaded = current
		v.requestReload()
	}
}

// requestReload reads the view again and hands the result to the render thread.
// It runs on any goroutine.
func (v *View) requestReload() { v.reloadView(false) }

// componentRegistered is requestReload for a component the application supplied.
func (v *View) componentRegistered() { v.reloadView(true) }

func (v *View) reloadView(registered bool) {
	next, err := parseView(v.source.files, v.source.name, v.source.bindings, v.live != nil)
	if err == nil && v.live != nil {
		next.images = imageFingerprint(v.live.directory)
	}
	if chosen := v.chosenFamily.Load(); err == nil && chosen != nil {
		next.family = *chosen
		if styled, styleErr := next.themeSettings.Styled(*chosen); styleErr == nil {
			next.family = styled
		}
	}
	v.pending.Store(&reload{view: next, err: err, registered: registered})
	v.mu.Lock()
	native := v.native
	v.mu.Unlock()
	if native != nil {
		native.Invalidate()
	}
}

// applyReload runs on the render thread. It reports whether anything changed.
func (v *View) applyReload() bool {
	result := v.pending.Swap(nil)
	if result == nil {
		return false
	}
	defer v.reloads.Add(1)
	err := result.err
	if err == nil {
		err = v.adopt(result.view)
	}
	v.trace.reload(v, result, err)
	if err != nil {
		v.refuseReload(err, result.registered)
	}
	return true
}

// refuseReload shows a developer why a save was refused. A production view has
// nobody to read a banner, and a component came from the application's own code,
// so in those cases the application hears about it.
func (v *View) refuseReload(err error, registered bool) {
	// A view saved with the Go that goes with it reaches here first. The application
	// restarts on that Go, so nothing is wrong and the last good view can stand.
	var refused *ViewError
	if v.live != nil && errors.As(err, &refused) && refused.awaitsRebuild() {
		return
	}
	if v.live == nil || registered {
		v.report(fmt.Errorf("view not reloaded: %w", err))
	}
	if v.live != nil {
		log.Printf("view not reloaded: %v", err)
		v.showProblem(problemText(err))
	}
}

// problemLimit is how much of a problem list a banner holds before summarising.
const problemLimit = 400

// problemText fits an error in the banner without cutting a problem in two. The
// first problem always shows whole, because it is the one to fix next.
func problemText(err error) string {
	var failure *ViewError
	if !errors.As(err, &failure) {
		return truncateWords(err.Error(), problemLimit)
	}
	text := failure.View + ": "
	for i, diagnostic := range failure.Diagnostics {
		line := diagnostic.String()
		if i > 0 && len(text)+len(line) > problemLimit {
			return fmt.Sprintf("%s… and %d more", text, len(failure.Diagnostics)-i)
		}
		text += line + "; "
	}
	return strings.TrimSuffix(text, "; ")
}

// truncateWords shortens text at a space, so no name is cut part way through.
func truncateWords(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	cut := strings.ToValidUTF8(text[:limit], "")
	if space := strings.LastIndexByte(cut, ' '); space > 0 {
		cut = cut[:space]
	}
	return cut + "…"
}

// unchangedBy reports whether next would draw what is already on screen, so that
// a save or registration that does not affect this view leaves its focus alone.
func (v *View) unchangedBy(next *View) bool {
	return reflect.DeepEqual(v.window, next.window) && v.images == next.images && v.family.Light == next.family.Light && v.family.Dark == next.family.Dark &&
		v.family.Skin.Metrics() == next.family.Skin.Metrics() && reflect.DeepEqual(v.family.Skin.Motion(), next.family.Skin.Motion()) &&
		next.fileMode == v.fileMode
}

// adopt replaces the displayed view. Bound values come back from Go, so
// application state survives; only unbound text and focus are lost.
func (v *View) adopt(next *View) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	view := v.native.UI
	if _, ok := view.Lookup(problemWidget); ok {
		_ = view.RemoveTree(problemWidget)
	}
	if v.unchangedBy(next) {
		return nil
	}
	title, width, height := v.window.Title, v.window.Width, v.window.Height
	scrolled := v.scrollOffsets()
	if err := view.RemoveTree(v.rootID); err != nil {
		return err
	}
	v.dropToaster()
	v.scope.Dispose()
	v.scope = reactive.New()
	v.handlers = map[string]func(fluidui.Event){}
	v.colors = map[string]*fluidui.ColorPicker{}
	v.themeToggles, v.eventLogs, v.clock = nil, nil, false
	v.window, v.family, v.bindings, v.events = next.window, next.family, next.bindings, next.events
	v.resolveImage, v.images = next.resolveImage, next.images
	if next.fileMode != v.fileMode {
		v.fileMode, v.appearance = next.fileMode, next.fileMode
	}
	theme := v.liveTheme()
	if preferences := v.native.Host(uihost.Key{}).Preferences; preferences != nil {
		preferences.Light, preferences.Dark = v.themes()
	}
	if err := v.populate(theme); err != nil {
		return err
	}
	v.restoreScroll(scrolled)
	view.UseSkinMotion()
	v.native.Theme = theme
	v.recolorRoot(theme)
	if root, ok := view.Lookup(v.rootID); ok && v.width > 0 {
		root.Flex.Width, root.Flex.Height = fluidui.Px(float64(v.width)), fluidui.Px(float64(v.height))
	}
	v.applyWindowChanges(title, width, height)
	return nil
}

// scrollOffsets records where each scroll area in the view is, by widget ID. That
// is the page's own viewport, when it scrolls, and any scroll nodes inside it.
func (v *View) scrollOffsets() map[string]fluidui.ScrollOffset {
	offsets := map[string]fluidui.ScrollOffset{}
	v.window.Root.Walk(func(node *viewdoc.Node) bool {
		id := viewdoc.WidgetID(node.ID)
		for _, candidate := range []string{id, id + "::viewport"} {
			if area, ok := v.native.UI.Lookup(candidate); ok && area.Kind == fluidui.ScrollAreaKind {
				offsets[candidate] = fluidui.ScrollOffset{X: area.ScrollX, Y: area.ScrollY}
			}
		}
		return true
	})
	return offsets
}

// restoreScroll puts back the offsets of the scroll areas that still exist. They
// are written directly because the new content has no size yet: ScrollTo would
// clamp to nothing, and the next layout clamps them to the content it finds.
func (v *View) restoreScroll(offsets map[string]fluidui.ScrollOffset) {
	for id, offset := range offsets {
		if area, ok := v.native.UI.Lookup(id); ok && area.Kind == fluidui.ScrollAreaKind {
			area.ScrollX, area.ScrollY = offset.X, offset.Y
		}
	}
}

// liveTheme is the new family's theme for whichever appearance is on screen.
func (v *View) liveTheme() fluidui.Theme {
	if v.appearance != AppearanceSystem {
		return v.themeFor(v.appearance)
	}
	light, dark := v.themes()
	if v.native.Theme.Dark {
		return dark
	}
	return light
}

func (v *View) applyWindowChanges(title string, width, height int) {
	window := v.window
	host := v.host
	if host == nil || title == window.Title && width == window.Width && height == window.Height {
		return
	}
	go func() {
		host.SetTitle(window.Title)
		host.SetSize(window.Width, window.Height)
	}()
}

// showProblem keeps the last good view on screen and shows why a save was
// refused, until the next save.
func (v *View) showProblem(message string) {
	view := v.native.UI
	if _, ok := view.Lookup(problemWidget); ok {
		_ = view.RemoveTree(problemWidget)
	}
	inset := fluidui.Px(12)
	banner := &fluidui.Widget{
		ID: problemWidget, Parent: v.rootID, Kind: fluidui.AlertKind, Variant: fluidui.Destructive, Text: "This view was not reloaded", Content: message,
		Flex: &fluidui.FlexStyle{Position: fluidui.Absolute, Left: inset, Right: inset, Top: inset},
	}
	banner.MeasureAlert()
	_ = view.AddWidgets(banner)
}

// OnAppearanceChange calls fn when a theme-toggle in the view chooses light or dark,
// so state kept in Go can follow. fn runs off the UI thread. Choosing System does not
// call it: OnAppearanceChoice hears all three.
func (v *View) OnAppearanceChange(fn func(dark bool)) { v.onAppearance.Store(&fn) }

// OnAppearanceChoice calls fn when a theme-toggle in the view chooses system, light or
// dark, so that the choice can be kept and given back to SetAppearance. fn runs off
// the UI thread.
func (v *View) OnAppearanceChoice(fn func(Appearance)) { v.onChoice.Store(&fn) }

// SetFamily changes the view's look while it runs: borealis, australis, or the
// name of a file in views/themes. It may be called from any goroutine, and it
// lasts until the application restarts. Controls keep their state.
func (v *View) SetFamily(name string) error {
	family, err := skins.Resolve(v.source.files, path.Dir(v.source.name), name)
	if err != nil {
		return err
	}
	v.chosenFamily.Store(&family)
	v.mu.Lock()
	mounted := v.native != nil
	if !mounted {
		if styled, err := v.themeSettings.Styled(family); err == nil {
			v.family = styled
		}
	}
	v.mu.Unlock()
	if mounted {
		v.requestReload()
	}
	return nil
}

// ComponentEvent is an event raised by a component, named by its type, the node
// that uses it and the event's name.
type ComponentEvent struct {
	Component string `json:"component"`
	Node      string `json:"node"`
	Event     string `json:"event"`
}

// ComponentEventName is the Wails event that carries each ComponentEvent, for
// code that listens with app.Event.On.
const ComponentEventName = "wails:view:component"

// OnComponentEvent calls fn for every event a component raises, whether or not a
// Go action is connected to it. This is how an application hears from a component
// it has never seen. It may be called at any time, and fn runs off the UI thread.
func (v *View) OnComponentEvent(fn func(ComponentEvent)) { v.onComponent.Store(&fn) }

// raising is raiseComponentEvent as work for the window's queue, so a component
// event follows the action its control ran.
func (v *View) raising(event ComponentEvent) func() error {
	return func() error {
		v.raiseComponentEvent(event)
		return nil
	}
}

func (v *View) raiseComponentEvent(event ComponentEvent) {
	defer func() {
		if recovered := recover(); recovered != nil {
			v.report(fmt.Errorf("component event handler panicked: %v", recovered))
		}
	}()
	if v.live != nil {
		log.Printf("component event: %s %q raised %s", event.Component, event.Node, event.Event)
	}
	if v.publish != nil {
		v.publish(event)
	}
	if handler := v.onComponent.Load(); handler != nil {
		(*handler)(event)
	}
}
