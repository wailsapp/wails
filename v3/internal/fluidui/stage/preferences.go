package stage

import (
	"fmt"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/systemprefs"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// PreferenceBinding follows only selected system settings. The supplied theme
// pair belongs to the existing visual family (for example Borealis). The source
// runs outside rendering; Apply and OnError run on the game's UI goroutine.
// Configure before the first Update, and do not share a binding across games.
type PreferenceBinding struct {
	Light, Dark fluidui.Theme
	Fields      fluidui.PreferenceFields
	Interval    time.Duration
	// Read is optional for an application-owned preference source. Native reads
	// are dispatched to the main thread on macOS automatically.
	Read    func() (fluidui.SystemPreferences, error)
	OnError func(error)
	// OnChange runs after application, on the UI goroutine. The resolved theme
	// includes manual overrides and is suitable for synchronizing host controls.
	OnChange func(fluidui.SystemPreferences, fluidui.Theme)
	// Wake schedules a UI update after a worker publishes a preference result.
	// Configure before the first Update; it may be called from a worker goroutine.
	Wake        func()
	updates     chan preferenceResult
	stop        chan struct{}
	once        sync.Once
	current     fluidui.SystemPreferences
	haveCurrent bool
	renderer    *fluidui.Renderer
	baseTheme   fluidui.Theme
	themed      bool
	haveBase    bool
	// readOnlyMine keeps the first frame to Read, for a test whose Read is the system.
	readOnlyMine bool
}
type preferenceResult struct {
	value fluidui.SystemPreferences
	err   error
}

func FollowSystemPreferences(light, dark fluidui.Theme, fields fluidui.PreferenceFields) *PreferenceBinding {
	return &PreferenceBinding{Light: light, Dark: dark, Fields: fields}
}

func (b *PreferenceBinding) start() {
	b.updates = make(chan preferenceResult, 1)
	b.stop = make(chan struct{})
	read := b.Read
	if read == nil {
		read = readHostPreferences
	}
	interval := b.Interval
	if interval < 250*time.Millisecond {
		interval = time.Second
	}
	var changes func() <-chan struct{}
	if b.Read == nil && b.Interval == 0 {
		changes = systemprefs.Changes
	}
	go b.watch(read, changes, interval)
}

func (b *PreferenceBinding) watch(read func() (fluidui.SystemPreferences, error), changes func() <-chan struct{}, interval time.Duration) {
	period := interval
	ticker := time.NewTicker(period)
	defer ticker.Stop()
	var last, failedWith fluidui.SystemPreferences
	var lastFailure string
	published := false
	for {
		select {
		case <-b.stop:
			return
		default:
		}
		// Subscribe before reading so a change during the read cannot be lost.
		var changed <-chan struct{}
		if changes != nil {
			changed = changes()
		}
		value, err := read()
		failure := ""
		unchanged := published && value == last
		if err != nil {
			failure = err.Error()
			unchanged = failure == lastFailure && value == failedWith
			failedWith = value
		} else {
			last, published = value, true
		}
		lastFailure = failure
		if !unchanged {
			b.publish(preferenceResult{value, err})
		}

		// Keep a slow refresh for desktops that miss notifications. An absent
		// service or a failed read retries at the normal polling interval.
		delay := interval
		if changed != nil && err == nil {
			delay = time.Minute
		}
		if delay != period {
			ticker.Reset(delay)
			period = delay
		}
		select {
		case <-changed:
		case <-ticker.C:
		case <-b.stop:
			return
		}
	}
}

func (b *PreferenceBinding) publish(result preferenceResult) {
	select {
	case b.updates <- result:
	default:
		select {
		case <-b.updates:
		default:
		}
		b.updates <- result // this worker is the only writer
	}
	if b.Wake != nil {
		b.Wake()
	}
}

func (b *PreferenceBinding) close() {
	if b != nil && b.stop != nil {
		b.once.Do(func() { close(b.stop) })
	}
}

func (g *Stage) updatePreferences() error {
	b := g.Preferences
	if g.activePreferences != b {
		g.activePreferences.close()
		g.activePreferences = b
	}
	if b == nil {
		return nil
	}
	if b.updates == nil {
		// The first reading is waited for, so that the first frame is drawn in the
		// system's light or dark. Taken when it came, the window opened light and then
		// turned dark. A desktop slow to answer opens in the application's theme.
		if p, err, read := b.readFirst(); read {
			b.receive(preferenceResult{p, err})
			b.start()
		} else {
			b.start()
			select {
			case result := <-b.updates:
				b.receive(result)
			case <-time.After(firstPreferenceWait):
			}
		}
	} else {
		select {
		case result := <-b.updates:
			b.receive(result)
		default:
		}
	}
	if b.haveCurrent && b.renderer != g.Renderer {
		if err := b.Apply(g, b.current); err != nil {
			return err
		}
		b.renderer = g.Renderer
	}
	return nil
}

// readFirst reads what it can at once for the first frame. A window's Read is set
// too, to reach the main thread, which is busy until that frame is drawn, so it does
// not stop this: only a test standing in for the system does.
func (b *PreferenceBinding) readFirst() (fluidui.SystemPreferences, error, bool) {
	if b.readOnlyMine {
		return fluidui.SystemPreferences{}, nil, false
	}
	return readHereFirst()
}

// firstPreferenceWait is how long the first frame waits for the system's settings. The
// Linux portal read gives up at 500ms; most desktops answer in a few.
const firstPreferenceWait = 300 * time.Millisecond

// receive takes a reading from the worker, keeping the last known value of anything
// it does not have.
func (b *PreferenceBinding) receive(result preferenceResult) {
	if result.err != nil && b.OnError != nil {
		b.OnError(result.err)
	}
	result.value = b.current.Merge(result.value)
	if err := result.value.Validate(); err != nil {
		if b.OnError != nil {
			b.OnError(err)
		}
		return
	}
	if !b.haveCurrent || b.current != result.value {
		b.current, b.haveCurrent = result.value, true
		b.renderer = nil
	}
}

// Apply applies an already captured snapshot immediately, on the UI goroutine.
// Unknown fields leave the application's values intact. Widget identity, focus,
// selected values, the active skin and explicit dimensions are preserved.
func (b *PreferenceBinding) Apply(g *Stage, p fluidui.SystemPreferences) error {
	if g == nil || g.UI == nil || g.Renderer == nil {
		return fmt.Errorf("preferences require UI and renderer")
	}
	if err := p.Validate(); err != nil {
		return err
	}
	fields := b.Fields & p.Known
	locale := g.UI.Locale()
	if fields&fluidui.PreferenceLocale != 0 {
		parsed, err := fluidui.NewLocale(p.Locale)
		if err != nil {
			if b.OnError != nil {
				b.OnError(fmt.Errorf("system locale %q: %w", p.Locale, err))
			}
			fields &^= fluidui.PreferenceLocale
		} else {
			locale = parsed
		}
	}
	if !b.haveBase {
		b.baseTheme, b.haveBase = g.Renderer.Theme, true
	}
	if fields&(fluidui.PreferenceColorScheme|fluidui.PreferenceAccent|fluidui.PreferenceHighContrast) != 0 {
		light, dark := b.Light, b.Dark
		if fields&fluidui.PreferenceColorScheme == 0 {
			light, dark = b.baseTheme, b.baseTheme
		}
		// The first read sets the opening theme, which must not visibly change.
		theme := fluidui.PreferenceTheme(light, dark, p, b.Fields)
		show := g.blendTheme
		if !b.themed {
			show = g.showTheme
		}
		if err := show(theme); err != nil {
			return err
		}
		b.themed = true
	}
	if fields&fluidui.PreferenceReducedMotion != 0 {
		g.UI.ReducedMotion = p.ReducedMotion
	}
	if fields&fluidui.PreferenceTextScale != 0 {
		_ = g.Renderer.SetTextScale(p.TextScale)
		_ = g.UI.SetTextScale(p.TextScale)
	}
	if fields&(fluidui.PreferenceLocale|fluidui.PreferenceWeekStart|fluidui.PreferenceHourCycle) != 0 {

		if fields&fluidui.PreferenceWeekStart != 0 {
			locale.FirstWeekday = p.FirstWeekday
		}
		if fields&fluidui.PreferenceHourCycle != 0 {
			locale.Hour24 = p.Hour24
		}
		g.UI.SetLocale(locale)
	}
	if b.OnChange != nil {
		b.OnChange(p, g.ThemeTarget())
	}
	g.Invalidate()
	return nil
}

func readSystemPreferences() (fluidui.SystemPreferences, error) { return systemprefs.Read() }

// FollowColorScheme follows the system's light or dark again, after a theme of the
// application's own, showing what the system is now. Call it on the UI goroutine.
func (b *PreferenceBinding) FollowColorScheme(light, dark fluidui.Theme) {
	b.Light, b.Dark = light, dark
	b.Fields |= fluidui.PreferenceColorScheme
	b.renderer = nil // applied again with the last reading, at the next update
}

func (b *PreferenceBinding) overrideTheme(theme fluidui.Theme) {
	b.Fields &^= fluidui.PreferenceColorScheme
	b.baseTheme, b.haveBase, b.renderer = theme, true, nil
}
