# Native component API

For new native leaf primitives in sibling widget packs, see the public
[custom element lifecycle](custom-elements.md). Standard controls can continue
to use skins and native composition.

[Component state transfer](component-state.md) preserves whole panel subtrees
when docking between native windows, including controller-owned state through
the common provider interface.

The library exposes the 64 families in the [shadcn/ui component catalog](https://ui.shadcn.com/docs/components) through retained Go widgets. The catalog and native applications draw through a GPU renderer with GPU geometry and cached glyph textures. The legacy `NewRenderer` constructor creates a CPU reference renderer. Family coverage does not imply every upstream variant, browser behavior or pixel-level match has been verified.

Custom painting accepts `image/color.Color`. Use `color.NRGBA` or `color.NRGBA64` for straight-alpha colors; `color.RGBA` and `color.RGBA64` contain premultiplied channels. Component paint opacity is retained as a fractional multiplier until submission. `Renderer.WithOpacity` applies opacity to a composited group, so overlapping children behave differently from independently translucent paints. The native GPU backend rounds the final group texture tint to a normalized byte, matching Chromium's Skia textured-quad modulation; this does not round individual paint alpha. Theme fields retain their comparable `color.NRGBA` values. Custom GPU backends must implement the `color.Color` paint signatures and read or copy their components within each call.

## Compose a tree

Import the module with its package name:

```go
import Australis "github.com/wailsapp/wails/v3/pkg/fluidui"
```

Constructors return `Element` values. Props use typed callbacks, and nesting supplies parent IDs automatically:

```go
ui := australis.NewUI()
name := ""
profile := australis.NewCard("profile", australis.CardProps{},
    australis.NewTypography("title", "Your profile", australis.TypographyProps{
        Style: australis.Heading3,
    }),
    australis.NewField("name-field", australis.FieldProps{
        Label: "Display name", Required: true,
    }, australis.NewInput("name", australis.InputProps{
        Placeholder: "Ada",
        OnChange: func(value string) { name = value },
    })),
    australis.NewButton("save", "Save", australis.ButtonProps{
        OnClick: func() { saveProfile(name) },
    }),
).WithFlex(australis.FlexStyle{Width: australis.Px(360)})
if err := fluidui.AddTree(profile); err != nil {
    return err
}
```

`saveProfile` is application code in this example. The runnable, compiled example is in `element_example_test.go`. Use `NewFlex` for layout, `WithFlex` for sizing, `WithBounds` for explicit geometry, `WithTooltip` for help text and `WithOpacity` for subtree transparency. `NewCard` accepts arbitrary children; it is a container, not a pre-rendered card image.

Elements own widget pointers. Configure an element before mounting it; a copied `Element` still refers to the same widget. Register each element once, give every widget a unique ID, and avoid IDs containing `::`, which compound components use for their internal children. `AddTree` validates the entire tree before registering it and reports invalid props, duplicate IDs and parent conflicts. Custom filters and measurement functions must be pure because validation may call them more than once.

State stays in the retained widgets. Use typed callbacks to synchronize application state. Keep an element's `Widget`, use `UI.Lookup`, or use a component controller's setters to update an existing control; rebuilding a tree with the same IDs is not a reconciliation operation. `UI.Remove` removes a subtree and its associated overlays and input state. The lower-level `UI.Add(*Widget)` API remains available for advanced controls.

## Components with controllers

Components that manage a changing collection or several coordinated roots mount through `UI.Add…(Options)`. They return a typed controller and an error. Supply `Parent` to place the root in an existing container and `Flex` or `Bounds` for preferred dimensions. A top-level flex root fills the viewport unless it has explicit flex dimensions. `Root()` exposes the retained root widget.

```go
table, err := fluidui.AddDataTable(australis.DataTableOptions{
    ID: "people", Parent: "content", PageSize: 10, Selectable: true,
    Columns: []australis.DataTableColumn{
        {ID: "name", Label: "Name", Sortable: true, Filterable: true},
        {ID: "team", Label: "Team", Sortable: true, Filterable: true},
    },
    Rows: []australis.DataTableRow{
        {ID: "ada", Cells: map[string]string{"name": "Ada", "team": "Engineering"}},
    },
    OnChange: func(state australis.DataTableState) { /* consume a state snapshot */ },
})
if err != nil {
    return err
}
table.SetFilter("engineering")
```

Create the `content` parent before this example. Data tables support stable row IDs, sorting, global and per-column filtering, pagination, column visibility and selection. `Compare` on a column supplies numeric or application-specific ordering. `SetRows` changes the dataset without remounting the table. State snapshots own their slices and maps.

`UI.AddTagInput` mounts tokenized tag entry. Committed tags render as removable chips followed by a normal single-line Input, so pointer selection, undo/redo, clipboard and IME stay native. `TagInputOptions.Separators` defaults to comma; an empty slice disables separator commits. `Validate`, `MaxTags`, and duplicate checks reject a token without changing the draft, and the rejection appears in the control's error line and accessibility description. Enter commits, Backspace at the start of an empty draft picks the last tag and removes it on the next press, Delete or a chip click removes a focused chip, and Left/Right move between chips and the draft. Paste splits on separators. Use `SetTags`, `AddTag`, `RemoveTag`, `Tags`, and `Errors` to drive the control from application state; `OnChange` receives an owned snapshot after each mutation. Programmatic changes still work while `Disabled` blocks pointer and keyboard interaction.

`NewNumberInput` and `UI.AddNumberInput` edit a number, usually with a unit. `NumberInputOptions.Units` puts a dropdown beside the field, joined into one control, and `Suffix` is the alternative for one fixed unit. `Keywords` are values with no number, such as `auto`: they join the dropdown and disable the number until a unit is chosen again. A value is a `NumberValue`, whose `String` gives text such as `12px`, and `ParseNumberValue` reads that text back and says whether it is something the control can show at all. `Min` and `Max`, made with `NumberLimit`, are open if nil. `Step` defaults to 1, `Precision` is the most decimals a value keeps, and a `NumberUnit` can replace both, as a rem moves in smaller steps than a pixel. Two units with a `Factor` convert when one is chosen and in typed maths. With `AllowEmpty` a person can clear the field, and `Default` is where stepping starts from then.

A press that moves more than 3 logical pixels drags the value: right or up raises it, one step per pixel, or across the whole range in 200 pixels if there is a short one. Shift multiplies a move by 10, Alt by 0.1, and a modifier can change part way without the value jumping. A press that does not move clicks into the field to type, and a field being typed in keeps the pointer for its text unless Alt is held. Typing takes `+ - * / ^` and brackets, a leading `*`, `/` or `^` working on the current value, and a unit, so `10+5`, `*2`, `2rem` and `1rem+4px` all work. It takes effect on Enter or on leaving the field. Text that is no value stays in the field marked invalid, unless `OnText` accepts it. The arrow keys step, with Shift and Alt, Page Up and Page Down move ten steps, and Home and End go to the limits when the field is not being typed in. Escape puts back the value before a drag or what was typed. The wheel steps a field only while it has focus, or over it with Control or Command, and otherwise scrolls the panel, so a form full of these still scrolls.

`OnChange` fires for every value a gesture passes through, and `OnCommit` once at its end, including after Escape, so that one `OnCommit` is one undo step. A drag, a typed edit, an arrow press and a wheel notch are a gesture each. The field reads as a spin button, with its unit in the value text, and takes assistive technology's increment, decrement and set value. A keyword or an empty field reports no number. The drag stops at the edge of the screen: the toolkit has no way to hold or wrap the pointer.

Message scrollers expose `Append`, `Prepend`, `ScrollToMessage`, `JumpToLatest` and `SetFollow`. Prepending preserves the first visible message and its offset. `Follow: true` initially shows the latest messages; scrolling upward suspends following until the user returns to the tail. Ordinary scroll areas retain top-left positioning and clamp their offsets when content shrinks.

Drawers expose `Open`, `Close` and `SetSnapPoint`. The drag handle adjusts a real sheet between configured snap points while the body scrolls independently of its footer. Sidebars expose active navigation, collapse and mobile-sheet state. Questionnaires validate typed answers before advancing or submitting. Toasts use `Toaster.Add`, `Update` and `Dismiss`; visible timers pause while hovered or focused, and queued notifications receive their own visible duration.

## Trees and document viewers

`UI.AddTreeView`, `UI.AddTextView`, and `UI.AddDiffView` provide hierarchical navigation, read-only text previews, and unified comparisons. `UI.AddVirtualList` is the primitive under custom lists: it paints only the rows in its viewport through an application painter, keeps a single selection with keyboard navigation (arrows, Home/End, Page Up/Down, Enter activates, double-click activates), reports hover and gives the application first refusal of keys and of primary presses (`OnPress`, with the pointer position, so a checkbox or a swatch inside a row can take the press); the FluidUI outline and property list are built on it. `UI.AddVirtualGrid` is the card-shaped counterpart: it wraps equal-width cards into the most columns that fit `MinItemWidth`, reflows on resize, and paints only the rows intersecting the viewport. Cards are `GridItem{ID, Data}` values with caller-provided `Paint(r, item, index, bounds, GridItemState)`; their non-empty, unique IDs are stable identity, so `SetItems` preserves selection, focus and hover across replacement and reordering. It exposes `SetItems`, `Select`, `Reveal`, `Selected`, `Focused`, `Hovered`, `Count`, `Columns`, `ItemBounds`, `IDAt`, `Root`, plus `OnSelect`, `OnActivate`, `OnHover`, `OnPress` (item-local coordinates) and `OnKey`. Left/Right move by card, Up/Down by row, Home/End jump to the ends, Page Up/Down move by a viewport of rows, Enter activates and Space selects. Empty collections paint `Empty` centered; collections smaller than the viewport do not create scrollable overflow. `UI.Visible(id)` says whether a widget is shown (no hidden, collapsed, inactive-tab or closed-overlay ancestor), so a host can skip work for panels nobody sees; `ColorPicker.Open` opens a compact picker's popover from code. `CompareText` runs independently of the UI and accepts a cancellation context. See [the utility guide](utilities.md#reusable-go-components) for their state, callback, copying and scrolling contracts, and the three native applications using them.

## Markdown documents

`UI.AddMarkdownView` mounts a retained, read-only Markdown document in a scroll area. The viewer parses headings (ATX and setext), paragraphs, block quotes, ordered, unordered and nested lists, fenced and indented code, thematic breaks and raw HTML blocks. Inline styling covers emphasis, strong emphasis, strikethrough, code spans, autolinks and inline links. Text wraps to the viewport, uses the renderer's measurer (with a deterministic fallback for headless callers), and reflows after a resize. Fenced code blocks are highlighted through the same `syntax` package as `AddTextView`; fences without a recognized language remain plain.

```go
viewer, err := fluidui.AddMarkdownView(australis.MarkdownViewOptions{
    ID: "readme", Parent: "document-body",
    Text: readme,
    Flex: &australis.FlexStyle{Width: australis.Percent(100), Grow: 1, MinHeight: australis.Px(0)},
    OnLink: func(url string) {
        openInApplication(url) // application-owned navigation
    },
})
if err != nil {
    return err
}
_ = viewer.SetText(updated)
```

Links are real focusable widgets in the accessibility tree, with role `link` and an accessible name from the link label. They activate with the pointer, Enter or Space. The viewer never launches a browser, opens files, or executes script. `OnLink` receives destinations with `http`, `https`, `mailto`, fragment and relative forms; `javascript:`, `data:`, `vbscript:`, `file:` and unknown schemes are rejected during parsing and remain inert text. Raw HTML is escaped as literal text rather than interpreted, so event attributes and scripts cannot become active UI. Images are represented by their alt text (they do not fetch or decode resources). Tables, task lists, footnotes, HTML layout and remote content are not implemented. Use ASMR when a document requires full HTML/CSS.

### Selection, focus and copy actions

Clicking document text or pressing Tab to reach the document gives the painted content focus. A pointer drag selects across paragraphs, lists and code blocks with a visible highlight; a drag that starts on a link selects text instead of activating the link, while a click without dragging still activates it. Links remain separate tab stops, and Enter or Space continues to activate a focused link rather than the selection.

With the document content focused, the viewer handles these shortcuts:

| Shortcut | Action |
| --- | --- |
| Arrows | Move the caret (Shift extends the selection) |
| Home / End | Start or end of the visual line (Ctrl/Cmd: document start/end) |
| Page Up / Page Down | Move the caret by ten visual lines (Shift extends) |
| Ctrl/Cmd+A | Select the whole document |
| Ctrl/Cmd+C | Copy the selected plain text |
| Ctrl/Cmd+Shift+C | Copy the original Markdown for the touched blocks |
| Escape | Collapse the selection to the caret |

`MarkdownView.SelectedText`, `CopySelection`, `SelectedMarkdown` and `CopyMarkdownSelection` expose the same behavior to applications. Plain-text copy writes through `UI.Clipboard` and never offers HTML. Markdown copy is block-granular: a partial selection expands to the complete source block backing each touched visual line, so lists, quotes and fenced code keep their original syntax. When a selection has no source range, `SelectedMarkdown` reports `false` and `CopyMarkdownSelection` returns `ErrMarkdownSourceUnavailable`. Displayed links, inline styling and raw HTML text remain inert; copied Markdown is text data and is never interpreted.

## ANSI terminal output

`UI.AddTerminal` mounts a GPU-painted, scrollable terminal. The returned `*Terminal` implements `io.Writer`, so streamed chunks can contain ANSI escapes split between writes. Standard SGR colors and text attributes, 256-color and truecolor, cursor movement, line/screen erasure, selective erase, insert/delete, and scroll sequences update the retained screen. VT420 rectangular-area fill, erase, and selective erase honor origin-relative coordinates and repair partially overwritten wide characters. DECSED mode 3 selectively erases unprotected characters in saved lines while preserving protected cells and scrollback row positions. XTGETTCAP queries report supported key sequences for the current cursor/backspace modes and the 256-color/truecolor capabilities, bundling multiple requested capabilities into one DCS reply. In the alternate screen, DECSET 1007 routes wheel input as Up/Down keys when the app has not enabled mouse tracking. OSC 8 hyperlinks render with an underline; set `TerminalOptions.OnLink` to receive clicked URIs and decide how to handle them. `TerminalDarkTheme` and `TerminalLightTheme` provide editable palettes; leaving `TerminalOptions.Theme` nil follows the current UI theme. `Resize` updates the cell geometry when the connected PTY changes size. Set `TerminalOptions.OnInput` to receive committed text and terminal key sequences, or use `SendInput` for paste and other input bytes. The component does not launch or manage a process or PTY. Call terminal methods on the UI goroutine, and invalidate an on-demand renderer after writes made outside its update loop.

```go
import (
    "fmt"
    "github.com/wailsapp/wails/v3/pkg/fluidui"
)

view := fluidui.NewUI()
terminal, err := view.AddTerminal(fluidui.TerminalOptions{
    ID: "build-output", Columns: 80, Rows: 24, Scrollback: 2000,
})
if err != nil { return err }
fmt.Fprintf(terminal, "\x1b[32m✓\x1b[0m Build complete\r\n")
```

## Calendar labels

`NewCalendar` and `NewDatePicker` share `CalendarOptions.Formatters`. Supply application-owned locale data through typed Go callbacks:

```go
options := australis.CalendarOptions{
    WeekStartsOn: time.Monday,
    Formatters: australis.CalendarFormatters{
        Caption: func(month time.Time) string { return month.Format("2006-01") },
        Weekday: func(day time.Weekday) string {
            return [...]string{"di", "lu", "ma", "me", "je", "ve", "sa"}[day]
        },
    },
}
calendar := australis.NewCalendar("calendar", australis.CalendarProps{Options: options})
```

The complete [French example](../../../pkg/fluidui/calendar_format_example_test.go) compiles and shows a shared calendar/date-picker configuration. Nil callbacks use English captions/two-letter weekdays and decimal day numbers. `Day func(time.Time) string` can supply localized numerals. Returning an empty string hides the label without removing the date or changing its hit area. Caption callbacks receive the first day of the displayed month; day callbacks include visible outside days. All dates are civil UTC midnights.

Formatting changes display text only. Choose the week start explicitly and wrap the calendar or picker in `NewDirection` for RTL. The date picker's `DatePickerOptions.Format` independently formats its selected-value trigger. Constructors copy the options; callback closures retain their captured state. Keep formatting callbacks free of UI mutations. After changing retained options or captured locale state, request a repaint (`stage.Stage.Invalidate()` when using on-demand rendering).

Tab visits previous month, next month, then the active day; Shift+Tab reverses that order, also in RTL. Month buttons retain focus after Enter/Space activation and keep date selection unchanged. Unavailable arrows skip Tab while retaining pointer/programmatic focus without navigating. A grid with no enabled days skips Tab. Outside-month cells beyond the navigation limits are hidden and have no day hit target. Month navigation restores the last focused date when it belongs to the displayed month and is still enabled. `UI.Focus(calendarID)` targets the grid; generated month buttons use `calendarID+"::previous"` and `calendarID+"::next"`. Their bounds and icons follow inherited direction and layout.

Date-picker popups cycle through those same three stops, reveal the focused arrow or day inside their scrolling viewport, and restore trigger focus on Escape. Their internal viewport does not add a Tab stop. Focus movement can scroll to the active control; ordinary layout continues to preserve the user's scroll position. These are retained Go input/focus controls; platform screen-reader bridges remain unfinished.

`ShowWeekNumbers` adds a noninteractive week column. Week labels use `WeekStartsOn` and `FirstWeekContainsDate` (default 1), including weeks crossing a year boundary. `ISOWeek: true` instead uses Monday and the first week containing January 4. `Formatters.WeekNumber` receives the first day of each row for custom labels. `CellSize` changes day and navigation dimensions; stretched day cells remain square while the week column keeps its configured width. Layout, hit testing, keyboard reveal and date-picker scrolling share that geometry.

`NewCalendarControls(id, CalendarControlsProps{...})` composes month and year selectors in a retained calendar's caption. Its calendar ID is `id+"::calendar"`, and the selectors use `id+"::month"` and `id+"::year"`. `StartYear`/`EndYear` default to 100 years around Today and intersect with `MinDate`/`MaxDate`; unavailable months cannot be selected. Supply twelve `MonthNames` to localize the selectors. Programmatic and keyboard navigation keep their displayed values synchronized. `CalendarProps.OnMonthChange` receives a civil UTC month after navigation state has been updated, without changing the selected dates. The [controls example](../../../pkg/fluidui/calendar_controls_example_test.go) compiles against the public API.

`HideNavigation` hides the retained arrow buttons and removes their hit/Tab targets. The composed caption controls enable it automatically. `PaintDay` receives `CalendarDayState` and paints within the day cell after its themed background; use normal GPU renderer primitives and keep callbacks free of UI mutation. The published `FormatMonth`, `FormatWeekday`, `FormatDay` and `WeekNumber` callbacks remain supported; grouped `Formatters` callbacks take precedence, including intentionally empty labels. Default week labels now follow DayPicker's locale rule and two-digit formatting; callers wanting ISO numbering should set `ISOWeek` explicitly.

The calendar currently uses the Gregorian calendar and displays one month. Built-in locale tables, alternate calendars and multiple displayed months remain unsupported. Month/year selectors are composed native Select controls; they do not reproduce the browser's transparent HTML select overlay.

To verify calendar labels against the pinned shadcn/ui component, build the reference with `cd reference && node build.mjs`, then run `node reference/calendar-formatting-reference.mjs` from the repository root. This checks both themes, month navigation and RTL selection against `testdata/calendar-formatting-browser.json`. Pass `--update` only when intentionally regenerating that browser fixture. `go test -run 'TestCalendarFormatters|TestDatePickerCalendarFormatters|ExampleCalendarFormatters' .` checks the Go API against the recorded labels and geometry. These checks do not establish pixel-identical glyph rendering across system fallback fonts.

`node reference/calendar-navigation-reference.mjs` checks independent focus sequences against `testdata/calendar-navigation-browser.json`; the matching Go cases are in `calendar_navigation_test.go`. The browser scene uses `defaultMonth`, matching the native calendar's ownership of its displayed month. The pinned wrapper's inline Root component can remount and lose DOM focus when an application rerenders it through a controlled `month` prop; that upstream behavior is not used as the intended focus contract.

`node reference/calendar-variants-reference.mjs` verifies 128 light/dark reference states covering natural/stretched widths, 24/32/40px cells, RTL, hidden navigation and locale/ISO week-year boundaries. `TestCalendarVariantsMatchBrowser` compares Go layout, painted labels and hit targets with those records. `TestCalendarVariantsGPU` separately checks actual shader output, stable glyph reuse, month repaint/restoration and custom-day clipping on a verified software device at 1×/2×. These checks do not establish hardware/platform runtime parity or close the full renderer fidelity gate.

## Tabs

`NewTabs` retains each panel and its child widgets. Switching panels preserves editor values and caller-owned `Hidden` flags; inactive panels leave layout, painting, hit testing and keyboard focus. The selected panel is a Tab stop before its child controls.

`TabsProps.Orientation` accepts `TabsHorizontal` (the default) or `TabsVertical`. `ActivationMode` accepts `TabsAutomatic` (select on focus) or `TabsManual` (arrow keys move focus; Enter or Space selects). Horizontal arrows respect `NewDirection`; navigation skips disabled and hidden triggers and wraps. Home and End focus the first and last available triggers. Pointer presses select in both modes.

`UI.SetTabsValue(rootID, value)` selects a registered trigger, including a disabled trigger, or clears selection with `""`. It updates trigger state, panel layout, owned popups and focus before emitting one root `Change` event. The event has `ID` and `Group` set to the root ID and a string `Value`; `TabsProps.OnChange` receives that value. Selecting the same value emits nothing. Callbacks may change selection or remove the tree. `UI.TabsValue` reads selection; `UI.GroupValue` remains compatible.

`NewTabs` selects the first enabled item when `TabsProps.Value` is empty. For an initially empty selection, compose `TabsKind`, `TabsListKind`, `TabKind` and `TabsContentKind` widgets with `TabsOptions{}`. Each trigger and panel uses a matching `Choice`. Nested roots keep independent selection. The `tabs` gallery demonstrates retained editors, nested roots, vertical manual tabs and scrolling at narrow widths.

## Attached tooltips

Tooltips open on pointer hover or keyboard focus and remain visible while the pointer crosses onto their content. Escape dismisses the tooltip before its parent dialog. Trigger activation and ancestor scrolling dismiss it; clicking tooltip text does not activate covered widgets.

```go
fluidui.TooltipTiming = australis.TooltipTiming{
    OpenDelay: 400 * time.Millisecond,
    SkipDelay: 300 * time.Millisecond,
}
instant := time.Duration(0)
help := australis.NewButton("help", "Help", australis.ButtonProps{}).
    WithTooltip("Open the project guide").
    WithTooltipOptions(australis.TooltipOptions{
        Side: australis.TooltipRight,
        OpenDelay: &instant,
    })
```

Import `time` for durations. `NewUI` defaults to immediate hover opening and a 300ms shared skip interval. A nil per-trigger `OpenDelay` inherits the UI setting; a pointer to zero opens immediately. Zero `SkipDelay` disables skipping between triggers. Keyboard focus always opens immediately. Set `DisableHoverableContent` on the trigger's options to close when the pointer leaves it. `UI.Update` advances timers and reports opening/closing transitions for hosts that retain their rendered frame. Set `TooltipOptions.MaxWidth` for wrapped plain text; short multiline text balances its line lengths. `WithTooltipContent(children...)` composes retained text, typography, images, badges and keyboard hints through the existing flex and GPU paths. It inherits trigger fonts/direction and is removed with the trigger. The content uses a column with 4px gaps and 12px horizontal/6px vertical padding; nest `NewFlex` for rows or other arrangements. Rich content takes precedence over the plain string. Buttons, inputs and other interactive controls belong in a popover. Enter/exit animations remain unfinished.

## Carousel sizing

Use the existing flex basis to size retained slides:

```go
slide := australis.NewFlex("slide", australis.FlexStyle{Basis: australis.Percent(50)},
    australis.NewButton("open", "Open", australis.ButtonProps{}),
)
carousel := australis.NewCarousel("photos", australis.CarouselProps{
    Options: australis.CarouselOptions{Align: australis.CarouselStart},
}, slide /* additional slides */).WithBounds(australis.Rect{X: 60, Y: 60, W: 320, H: 180})
```

`Basis` measures the slot including its leading gap. With a 320px viewport and the default 16px gap, `Percent(50)` gives two 152px slides separated by 16px. `Px(200)` gives a 184px slide. Auto basis fills the viewport. `CarouselCenter` is the default alignment; start/end alignment and contained ends can reduce the snap count below the slide count. `SetCarouselIndex` and `CarouselState` refer to snaps; `CarouselSlidesInView` returns the actual visible slide IDs. Change slide styles or bounds and call `Layout` when the application crosses a responsive breakpoint. `Vertical` uses the same rules along the height. Visible neighboring widgets stay interactive, and their state survives navigation and reflow. Pointer hits and paint are clipped to the viewport.

Wrap the carousel in `NewDirection("direction", RightToLeft, carousel)` to mirror horizontal content, controls, arrow keys and swipe direction. Logical indices and next/previous semantics stay the same; vertical carousels keep top-to-bottom navigation. Nested direction providers override ancestors. The browser reference composes RTL using Embla's direction option and logical gutter/control styles; the pinned Australis wrapper's physical arrow-key handler does not itself mirror RTL. The Go API applies the inherited direction automatically and lets focused inputs retain their editing keys.

Tab and Shift+Tab visit slide controls in child order, revealing each containing snap even when its slide was offscreen. Navigation buttons follow the slides. `fluidui.Focus(id)` also reveals nested carousels and scroll areas; unlike Embla’s Tab-timed focus handler, this explicit Go API always updates the selected snap. Hidden or disabled descendants remain excluded, and modal/popover focus boundaries still apply. Resize alone does not reveal focus or move scroll offsets.

`CarouselNext`, `CarouselPrevious` and `ScrollCarouselTo(id, index)` animate by default; `SetCarouselIndex(id, index)` is an immediate jump. Call `UI.Update(elapsed)` from a custom host; the native adapter already does this and invalidates frames only while motion is active. `CarouselOptions.ReducedMotion` skips animated transitions. Mouse drags retain recent velocity and resist contained ends. Dragging from a slide button suppresses its click only once the drag crosses the gesture threshold; normal clicks, text editing, sliders and explicit widget drag-and-drop keep their own input. Selection changes at navigation/release, while outgoing popups close as their owner leaves view. Resizing or changing slide geometry cancels the old trajectory at the selected snap. Autoplay/plugins, touch input and configurable spring parameters remain unfinished.

The vertical browser fixture supplies a public `watchFocus` callback that clears the viewport’s `scrollTop` before Embla selects its snap. The pinned Embla version resets only `scrollLeft`, otherwise leaving an extra browser overflow scroll after vertical Tab navigation. Native focus uses the selected snap without that extra offset.

Navigation settles immediately. Momentum, animated settling, and keyboard Tab revealing offscreen slides are still pending.

## Catalog reference

| Family | Go entry point |
| --- | --- |
| Accordion | `NewAccordion` |
| Alert | `NewAlert` |
| Alert Dialog | `NewAlertDialog` |
| Aspect Ratio | `NewAspectRatio` |
| Attachment | `NewAttachment`, `UI.SetAttachmentState` |
| Avatar | `NewAvatar` |
| Badge | `NewBadge` |
| Breadcrumb | `NewBreadcrumb` |
| Bubble | `NewBubble` |
| Button | `NewButton` |
| Button Group | `NewButtonGroup`, `NewButtonGroupText`, `NewButtonGroupSeparator`; a split button is a group of a `Button` and a `NewDropdownMenu` named with `AccessibleName` |
| Calendar | `NewCalendar`, `NewCalendarControls` |
| Card | `NewCard` |
| Carousel | `NewCarousel` |
| Chart | `NewChart` |
| Checkbox | `NewCheckbox` |
| Collapsible | `NewCollapsible`, `NewCollapsibleContent` |
| Combobox | `NewCombobox` |
| Command | `NewCommand` |
| Context Menu | `NewContextMenu` |
| Data Table | `NewDataTable`, `UI.AddDataTable` |
| Date Picker | `NewDatePicker` |
| Dialog | `NewDialog` |
| Direction | `NewDirection` |
| Drawer | `NewDrawer`, `UI.AddDrawer` |
| Dropdown Menu | `NewDropdownMenu` |
| Empty | `NewEmpty` |
| Field | `NewField`, `UI.SetFieldError` |
| Hover Card | `NewHoverCard` |
| Input | `NewInput` |
| Input Group | `NewInputGroup`, `NewInputGroupAddon`, `NewInputGroupText`, `NewInputGroupButton` |
| Input OTP | `NewInputOTP` |
| Tag Input | `NewTagInput`, `UI.AddTagInput` |
| Number Input | `NewNumberInput`, `UI.AddNumberInput` |
| Item | `NewItem` |
| Kbd | `NewKbd` |
| Label | `NewLabel` |
| Marker | `NewMarker` |
| Menubar | `NewMenubar`, `UI.AddMenubar` |
| Message | `NewMessage` |
| Message Scroller | `NewMessageScroller`, `UI.AddMessageScroller` |
| Native Select | `NewNativeSelect` |
| Navigation Menu | `NewNavigationMenu`, `UI.AddNavigationMenu` |
| Pagination | `NewPagination` |
| Popover | `NewPopover` |
| Progress | `NewProgress` |
| Questionnaire | `NewQuestionnaire`, `UI.AddQuestionnaire` |
| Radio Group | `NewRadioGroup` |
| Resizable | `NewResizable` |
| Scroll Area | `NewScrollArea` |
| Select | `NewSelect` |
| Separator | `NewSeparator` |
| Sheet | `NewSheet` |
| Sidebar | `NewSidebar`, `UI.AddSidebar` |
| Skeleton | `NewSkeleton` |
| Slider | `NewSlider` |
| Spinner | `NewSpinner` |
| Switch | `NewSwitch` |
| Table | `NewTable`, `UI.AddTable` |
| Tabs | `NewTabs`, `UI.TabsValue`, `UI.SetTabsValue` |
| Textarea | `NewTextarea` |
| Time Picker | `NewTimePicker` |
| Toast | `NewToaster`, `UI.AddToaster` |
| Toggle | `NewToggle` |
| Toggle Group | `NewToggleGroup` |
| Tooltip | `Element.WithTooltip`, `Element.WithTooltipContent` |
| Typography | `NewTypography` |

Charts provide line, area, bar, pie, donut, radial and treemap geometry driven by datasets, with legends, hover information and keyboard selection. `ChartTreemap` uses `ChartOptions.Nodes`, a recursive `ChartNode` hierarchy: branches take the weight of their children (or a larger explicit `Value`), leaves with nonpositive values are omitted, and rectangles are squarified into nested tiles. Per-node `Color`/`DarkColor` tint descendants, `Colors` supplies the top-level palette, and `ValueFormat` formats labels and tooltips. `SetChartTreemapSelection` selects by stable node key; pointer and keyboard selection report the node key and root-to-node path in `ChartSelection`, and the hover tooltip shows that path. An empty hierarchy renders "No data" and a zero-valued hierarchy renders "No positive values". `NewHoneycomb` renders a data-driven hexagonal tile layout through `HoneycombOptions`: values map to colours with `ColorMap`, an optional low-to-high `Colors` gradient, or the theme chart palette, and the footer legend explains the value domain. Per-tile `Color`/`DarkColor` overrides remain available for categorical mosaics. Hover and click expose tile details; arrow keys move spatially, Home/End jump to an end, Enter/Space emits activation and Escape clears selection. Empty and one-to-three-tile datasets keep the component frame and show either an explicit "No data" state or proportionately sized, centred tiles. Conversation components expose message content, actions, reactions, status and attachment progress; transport, file access and network requests belong to the application. `NewNativeSelect` uses the native Go select implementation: it is not an HTML element or an OS-owned menu.

## Time picker

`NewTimePicker` adds a native time-of-day field beside `NewDatePicker`; it does not require a popup or a browser input. Configure `TimePickerOptions` with a controlled `Value`, `Precision` (`TimePrecisionHour`, `TimePrecisionMinute` or `TimePrecisionSecond`) and `Hour12`. The zero precision means minutes:

```go
clock := australis.NewTimePicker("start", australis.TimePickerProps{
    Options: australis.TimePickerOptions{
        Value:     australis.TimeOfDay{Hour: 14, Minute: 30},
        Precision: australis.TimePrecisionMinute,
        Hour12:    true,
        Format: func(value australis.TimeOfDay) string {
            return value.TimeOn(time.Now()).Format("3:04 PM")
        },
        Parse: func(text string) (australis.TimeOfDay, error) {
            parsed, err := time.Parse("3:04 PM", strings.TrimSpace(text))
            return australis.TimeOfDayFromTime(parsed), err
        },
    },
    OnChange: func(value australis.TimeOfDay) { /* committed value */ },
})
```

The field supports ordinary text editing, including selection, clipboard and undo. Enter commits, Escape restores the committed value, Up/Down and the painted stepper advance by one unit of the configured precision, and the wheel steps too. Typing `15`, `15:04`, `15:04:05`, `3 PM`, `3:04 PM` or `3:04:05 PM` is accepted by the default parser; surrounding whitespace and meridiem case are ignored. Invalid or out-of-range drafts stay visible with `Widget.Invalid` set and never replace `Value`. Leaving a valid draft commits it; leaving an invalid draft leaves the error state visible.

`UI.TimePickerValue` and `UI.SetTimePickerValue` provide controlled programmatic access, and `UI.StepTimePicker` advances a value by precision units. `TimeOfDay.TimeOn` combines the clock with an application date for storage or `DatePicker` interoperation. `Format` and `Parse` are the locale/platform extension points: the default English 12/24-hour layouts are used when they are nil. Callbacks run during editing or painting and must not mutate the UI.

## Rendering and lifecycle

All UI mutations and input calls belong on the application's update goroutine. `stage.Stage` supplies input, layout and the monotonic component clock. A custom host must call `UI.Update(elapsed)` for notification timers, hover delays and drawer animation, `UI.Layout` before input after geometry changes, and `UI.Draw(renderer)` for painting. The update result indicates whether timed state needs repainting. Close the renderer when the window closes or when replacing its targets.

`NewComponentCatalog` builds the complete interactive reference application. Its `Select` method switches families. Run the native gallery with:

```bash
CGO_ENABLED=0 go run -buildvcs=false ./cmd/catalog --dark
CGO_ENABLED=0 go run -buildvcs=false ./cmd/catalog --component data-table
```

The gallery supports search, theme switching, keyboard navigation and scrollable previews. A component picker replaces the sidebar in narrow windows. `--list` prints every family; `--expanded` activates an example's popup or disclosure through the native UI. Deterministic shader captures use the explicit software driver:

```bash
CGO_ENABLED=0 go run -buildvcs=false ./cmd/catalog --software --dark \
    --capture-all artifacts/catalog-dark
```

This capture executes GPU shaders through Mesa llvmpipe; it does not measure hardware performance or prove hardware pixel identity. Hardware framebuffer capture is rejected. The normal application uses the GPU without CPU window rasterization or full-frame pixel uploads.

On the tested NVIDIA Linux desktop, build `artifacts/catalog`, then run `python3 scripts/motion-gpu-supervisor.py --demo catalog --component chart`. The supervisor records loaded driver libraries and monitors new kernel GPU faults. Add `--smoke` for a bounded run. It performs no hardware framebuffer readback.

Typography code styles use bundled Ioskeley Mono Term regular and semibold fonts on the GPU and optional Skia reference renderer. `WithFontFamily(australis.MonospaceFont)` applies that family to a subtree; `australis.SansFont` explicitly restores the UI font. The Pango reference backend uses its platform monospace family. `NewDirection` supplies inherited left-to-right or right-to-left layout and paragraph direction, with nested overrides. The GPU text engine shapes mixed Unicode runs; direction containers preserve caller-owned layout styles.

`gpudraw.New` enables installed-font fallback when the selected face lacks a grapheme. For reproducible rendering, supply explicit fallback files with `gpudraw.NewWithOptions`; system discovery is disabled unless requested:

```go
backend, err := gpudraw.NewWithOptions(width, height, scale, gpudraw.Options{
    FontFile: "assets/Inter.ttf",
    FallbackFonts: []gpudraw.FontFile{
        {Path: "assets/NotoSansArabic.ttf"},
        {Path: "assets/NotoSansCJK.ttc", Index: 0},
    },
    SystemFonts: true,
})
```

Fallback chooses a face for the whole grapheme, preserves paragraph shaping and the primary baseline, and shares glyph textures across retained layers and resize. Explicit files are tried in order; system matching uses go-text's family/script/weight rules and may choose a different font from a browser. Emoji prefer a supported color face when available; a text variation selector requests text presentation. Outline, SVG, bitmap and COLRv0 glyphs are supported. COLRv1-only paint graphs are skipped in favor of a usable face; implementing them is tracked in [issue #22](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/22). A cluster with no usable fallback retains the primary font's missing-glyph representation.

Invalid explicit files or collection indices return constructor errors. System discovery/loading errors are nonfatal and available from `backend.FontFallbackError()`, including errors found when shaping new text. `FontCacheDir` controls the first process-wide scan's on-disk index; subsequent backends reuse that index. Font discovery/shaping and the initial glyph cache run on the CPU; glyph composition, retained layers and widget painting remain on the GPU. No full-frame CPU text bitmap is introduced.

Set `Hinting: gpudraw.HintingLight` in `gpudraw.Options` to align outline glyphs vertically with FreeType's light hinting. The portable default is `gpudraw.HintingNone`. This option keeps Go shaping, advance widths, optical sizing and quarter-pixel horizontal positions, and replaces only the cached glyph coverage. A bounded cache shares those textures across frames, layers and resize; color and embedded bitmap glyphs keep their existing path.

The GPU text paint rectangle's height supplies the line height. Font ascent/descent and the space above the baseline follow Chromium's inline rounding, then the logical baseline is snapped before the device-scale transform. To center a specified line height inside a taller rectangle, inset the text rectangle vertically first. This matters for odd or fractional line heights and lines shorter than their font. Browser measurements cover 216 line boxes across Inter, Arabic and Japanese fonts, checked at 1×, 1.25× and 2×; regenerate them with `node reference/text-baseline-reference.mjs`. This does not yet implement CSS `line-height: normal` expansion from every fallback face used in a line.

Light hinting requires the optional FreeType library: `libfreetype.so.6` on Linux, `libfreetype.6.dylib` on macOS (including standard package-manager prefixes), or `libfreetype-6.dll` on Windows using the existing native-library search directories. It uses purego with `CGO_ENABLED=0`. A missing library fails construction. Later per-glyph failures retain visible text through the portable rasterizer and are reported by `backend.FontHintingError()`. Linux execution is verified; macOS and Windows builds pass, but their native runtime behavior still needs validation.

Try `go run ./cmd/catalog --component direction --hinted-text`, adding `--dark` for the dark theme. Pixel checks run only on a verified software device: build `go test -tags gpu_pixels -c -o artifacts/hinting-pixels.test ./gpudraw`, then run the binary from `gpudraw/` with `-test.run TestHinted`. `FLUIDUI_HINTING_CAPTURE_DIR` optionally writes the test frames. `node reference/font-hinting-reference.mjs artifacts` captures the matching browser fixtures; add `--transformed` to also check the grayscale text used in transformed browser layers. The ordinary browser captures retain LCD coverage. Run `python3 scripts/compare-font-hinting.py artifacts` to report exact and thresholded errors against both browser modes. These comparisons diagnose remaining differences; they do not establish the overall 1% fidelity target in [issue #1](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/1).

The maintained go-text patch preserves fractional font sizes. GPU text uses 16.16 positions during shaping at ordinary UI sizes, rounds variable-font advances in font units, and quantizes cumulative pen positions when returning the 26.6 output. This avoids rounding drift across long labels while keeping measurement, drawing and caret advances on the same shaping path. Font variations and bitmap PPEM keep their requested values. Both primary and fallback runs use this path; the upstream `Shape` entry point retains its original precision. Large font sizes reduce internal precision to leave room for HarfBuzz arithmetic.

The Chromium width fixtures cover 80 Inter labels across sizes and weights, checked at 1×, 1.25× and 2× with a bound for the browser's inline-box rounding and the native final pen position. Regenerate them with `node reference/font-advance-reference.mjs`. Mixed-script scale checks also cover Arabic and Japanese. These are geometry checks, not an exact browser-pixel gate. Software-driver tests separately verify byte-identical primary text and exact fallback glyph texture copies at 1×, 1.25×, 1.5× and 2×. The Arabic test font and its OFL license/provenance are in `testdata/fonts/`.

Input and Textarea arrow navigation, mouse selection and forward Delete respect Unicode grapheme boundaries, so a combining accent or joined emoji is one caret step. Wrapping keeps those sequences on one row. `Selection` and `SetSelection` use rune offsets; explicit selections can address part of a grapheme and are preserved by undo/redo. OTP keeps its rune-slot contract. Backspace follows Chromium's backward-deletion rules: for example, it removes the accent from `é` but removes `👩🏽‍💻` together. A collapsed programmatic caret inside a grapheme resolves to its trailing edge for Backspace; nonempty explicit rune selections remain exact. The shared browser suite covers 74 Backspace scenarios in both Input and Textarea on Linux. macOS/Windows browser runtime verification is tracked in [issue #20](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/20). Logical caret movement does not yet provide visual ordering through mixed bidirectional runs.

`stage.Stage` automatically connects Input, Textarea, compound input fields and OTP to the native IME. Preedit text, selection and underlines use the same GPU text renderer as committed text. `Widget.Text` stays committed until acceptance; `CompositionChange` carries temporary `TextComposition` updates with rune-based selection offsets. An accepted composition emits one `Change` and creates one undo entry. OTP applies its existing pattern and length rules at commit. Cancelling at a caret preserves the value; cancelling a composition that replaced a selection deletes that selection, matching Chromium. Undo restores the original value and directional selection under the Go editing API's existing contract.

Custom hosts use `fluidui.BeginTextInput()` to obtain a `TextInputSession`, then `Context()` for surrounding text and logical window caret bounds, `Update(TextComposition)` for preedit, `Commit(TextInputCommit)` for acceptance and `Cancel()` for cancellation. Populate a normal commit's `Before` and `After` from the context; an IME may replace them for reconversion. Stale sessions reject updates after focus, selection, value, availability or widget identity changes. All calls belong on the UI update goroutine. The compiled example is in `text_composition_example_test.go`.

The native adapter consumes IME-handled keys, prevents duplicate committed characters, confirms preedit before pointer interactions and cancels sessions on window blur or shutdown. Maintained Ebitengine patches update candidate bounds through scrolling, wrapping, resize and scale changes without restarting composition. Sixteen Chromium composition sequences cover Input/Textarea commit, cancellation, emoji and combining text; regenerate them with `node reference/text-composition-reference.mjs`. Software-device tests cover GPU previews, cancellation/undo pixel restoration and texture reuse in light/dark themes at 1×/2×. Linux native session startup and anchor updates are exercised without injecting desktop input. Actual language input and candidate-window behavior still require native runtime verification on Linux, macOS and Windows; this remains tracked in [issue #35](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/35).

The backward-deletion and font emoji-presentation tables are generated from checked-in Unicode 17.0.0 sources with verified checksums. Regenerate them with `python3 scripts/generate-text-unicode.py`, or verify without writing using `--check`. The generator requires no network; the Unicode license is retained in `assets/Unicode-LICENSE.txt`. The adapted Chromium algorithm retains its source reference and BSD license attribution.

## Scope and current limits

The port follows New York styling with neutral light/dark themes. It is a native Go implementation, so DOM attributes, CSS classes, browser form submission and browser accessibility APIs are not part of this API. Native platform accessibility remains separate work; native IME behavior needs the runtime checks described above. Script coverage depends on the configured and installed fallback fonts; macOS/Windows fallback runtime verification remains tracked in [issue #21](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/21). Typography is painted text; editable selection belongs to Input and Textarea. The bundled Ioskeley Mono Term fonts are licensed under SIL OFL 1.1; see `assets/IoskeleyMono-OFL.txt` and `assets/IoskeleyMono-SOURCE.txt`.

All catalog families have executable examples, with component-specific tests for the new stateful controls and catalog-wide GPU dispatch and layout checks. These checks do not establish complete upstream prop or interaction-state parity. The existing browser reference suite covers selected scenes; the remaining font antialiasing and pixel differences are tracked in [issue #1](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/1). Catalog and API work is tracked in [issue #2](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/2).

## Skins

A `Skin` supplies a component set's appearance (painting and natural sizes) while `UI` keeps all behavior; install one with `UI.SetSkin`. `borealis.Skin()` and `nova.Skin()` are complete examples. See [Writing a component-set skin](skins.md) for the interface, resolution order and what each method covers.
