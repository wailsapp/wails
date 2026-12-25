# System preferences and regional formats

FluidUI keeps one widget tree and the application's existing visual family when
platform preferences change. The bridge reads detached snapshots off the frame
loop, delivers them on the UI goroutine, and repaints only when a value changes.
Windows, macOS, Linux portals and browsers share `SystemPreferences`.

For an Ebitengine host:

```go
game.Preferences = stage.FollowSystemPreferences(
    borealis.Light(), borealis.Dark(), australis.PreferenceAll,
)
game.Preferences.OnChange = func(p australis.SystemPreferences, theme australis.Theme) {
    // Synchronize application theme controls without firing their click handlers.
    app.SetThemeState(theme.Dark)
}
```

Choose a subset of `PreferenceFields` to leave other settings under application
control. `Game.SetTheme` records a manual scheme override while continuing to
follow accessibility and regional preferences. Custom theme pairs retain their
radius and skin; high contrast replaces semantic colours, and system accents use
contrasting black or white label ink. `OnError` receives advisory source errors.
Unknown fields preserve the last known value. Linux windows share a portal
subscription and refresh once a minute in case a notification was missed.
With no subscription, a failed read or a custom source, the default polling
interval is one second. An explicit interval selects polling. Reads run
outside rendering and native macOS reads dispatch to its main thread.
Close the game to stop monitoring. A binding belongs to one game.

A hosted window takes the same binding through `View.Host(uihost.Key{}).Preferences`, inside this module; `window.Content` follows the system for you. Without one, native
windows follow contrast, motion, text size and locale with their supplied theme.
An empty binding disables that policy. The interactive `cmd/fluidui-demo` demo follows
all settings, with an explicit `--dark` flag or a theme click taking precedence.
Bounded captures keep their explicit fixture settings.

## Text size

`Renderer.SetTextScale` changes measurement and glyph painting; `UI.SetTextScale`
changes line, caret, menu and natural control geometry. The host binding applies
both. The scale is independent of monitor density. Sizes passed to `Text`,
`TextSpans`, `Measure`, and rich-text attributes stay nominal. Renderer layers and
replacement surfaces retain their scale. Rich document layout caches include it. Lists, trees and grids use the same
scaled geometry for drawing, hit testing, scrolling and accessibility; scroll
anchors survive a change. `FixedRowHeight` and `FixedItemSize` retain deliberate
non-text dimensions. Data-grid headers, editors and wrapping footer controls
follow the same metrics.

`TextPx(32)` is a flex dimension that grows with the accessibility text scale.
Borealis standard control heights and toolkit tab/input-group defaults use it.
`Px(32)` remains a fixed application constraint. Custom painters and fixed-size
application containers must reserve room for larger text; the library cannot
infer whether a fixed dimension represents a deliberate viewport or a label.

## Locale

`NewLocale("fr-FR")` resolves regional dates, first weekday, hour cycle, month and
weekday captions. `UI.SetLocale` refreshes mounted calendars, date pickers,
time pickers, command palettes, combobox empty-result labels and data-grid
footers; later controls
inherit it too. Composite controllers can implement `LocaleObserver` to update
their own generated labels. English, French, German, Spanish and Japanese built-in catalogues
are included. Other languages fall back to English wording. `WithTranslations`
adds independent application catalogue overrides. App-provided text and formatter
callbacks are preserved. Set `WeekStartsOnExplicit` or `HourCycleExplicit` to
retain Sunday or a 24-hour clock when a locale is installed. Regional number
formatting is available through `Locale.Number`.

Native macOS ICU identifiers and regional overrides are normalised. An invalid
advisory locale is reported without terminating the application or replacing its
current locale. The built-in calendar remains Gregorian; alternative calendar
systems and complete CLDR date styles are not implemented.

## Platform coverage and verification

Windows reads user theme/accent/text-size settings, public accessibility APIs,
and native locale information. macOS uses AppKit accessibility/accent and
Foundation locale APIs; it does not invent a global font scale from display
resolution or private settings. Linux uses the settings portal, including GNOME
settings when exported, with environment locale fallback. Browsers use media
queries and Intl regional metadata. Each source marks only supported fields.

Native read probes passed on Windows, macOS and Linux. The GPU control regression
exercises 100%, 150% and 200% text, dark/light/high contrast palettes, retained
pixel equivalence and pointer selection at the published menu bounds. Windows
and macOS execution requires an interactive desktop session. Run with
`FLUIDUI_NATIVE_TESTS=1 go test ./stage -run TestSystemPreferencesNativeScaledControls`.
This does not establish accessibility acceptance for every application-specific
fixed-size panel or every language.
