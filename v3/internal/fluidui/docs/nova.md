# Nova dark component set

Nova is a native FluidUI component set extracted from the supplied “Modern Components” dark-mode mock. It is a sibling style package to FluidUI and the historical Australis package; it shares FluidUI's retained layout, editing, focus, input, menu, and rendering engine.

```go
import (
    "github.com/wailsapp/wails/v3/pkg/fluidui"
    "github.com/wailsapp/wails/v3/internal/fluidui/nova"
)

view := fluidui.NewUI()
// Apply the palette when constructing the renderer, or call renderer.SetTheme.
if err := renderer.SetTheme(nova.Dark()); err != nil { return err }
panel := nova.NewCard("account", nil,
    nova.NewHeading("heading", "Account"),
    nova.NewInput("name", fluidui.InputProps{Value: "Lea Anthony"}),
    nova.NewSwitch("updates", fluidui.SwitchProps{Checked: true}),
    nova.NewButton("save", "Save changes", fluidui.ButtonProps{OnClick: save}),
)
if err := view.AddTree(panel); err != nil { return err }
```

For a review surface, register `nova.NewShowcase()` instead. It places live controls in the reference's 1312 × 1199 desktop layout. Smaller windows scroll the board. The sample includes navigation, notifications, the component specimens, and both app-window compositions.

Run the standalone native sample from the `fluidui/` directory:

```sh
CGO_ENABLED=0 go run -buildvcs=false ./cmd/nova
```

Preparation is needed once in a fresh worktree. Pass `-frames 30` for a bounded launch that exits after 30 updates. The launcher verifies the active GPU and reports rendered-frame evidence before exiting. Ctrl/Cmd+K focuses the search field. The editable field starts focused to show the reference's focus treatment.

Apply `nova.Dark()` to the GPU renderer when constructing it, or call `Renderer.SetTheme` / the host's theme setter. Nova is dark-only. The mock's visual language uses navy surfaces, cool pale text, compact borders, rounded controls, bright blue gradients and focus rings, and green/amber/red semantic feedback.

## Extracted widget inventory

| Mock area | Reusable Nova API / FluidUI primitive |
| --- | --- |
| Buttons | `NewButton`, `NewPillButton`, `NewIconButton`; default, secondary, outline, ghost, destructive, and tinted `fluidui.Link` variants |
| Text inputs | `NewInput`, `NewTextarea`, `NewClearableInput`, and `NewSearchBar` |
| Toggles and sliders | `NewSwitch`, `NewToggle`, `NewSlider` |
| Checks and radios | `NewCheckbox`, `NewRadioGroup` |
| Dropdown and menus | `NewSelect`, `NewDropdownMenu`, `NewOptionList`, and `NewMenuPanel` |
| Tabs | `NewTabs`, retaining native keyboard and panel behavior |
| Progress and status | `NewProgress`, `NewProgressRing`, `NewStatus`, `NewStatusIcon`; info, success, warning, danger, and waiting tones |
| Badges | `NewBadge` with `fluidui.Secondary`, `fluidui.Default`, `Success`, `Warning`, `fluidui.Destructive`, and `Info` variants |
| Cards and panels | `NewCard` and `NewPanel` with native flex layout |
| Tooltip | `Element.WithTooltip` and `Element.WithTooltipOptions` |
| Navigation rail | `NewNavItem` composed in a `fluidui.NewFlex` sidebar |
| Notifications | `NewNotification` with title, description, time, status tone, or avatar; the sample's Clear all button dismisses its rows |
| Icons and avatars | `NewIcon`, `NewIconButton`, `NewAvatar`; typed Lucide paths and caller-supplied bitmaps |
| App and window layouts | `NewShowcase` / `NewShowcaseWithImages`; compose production layouts with `fluidui.NewFlex` and Nova controls |

`NewOptionList` is an inline radio group with option-list styling, arrow-key navigation, and an `OnChange` callback. `NewMenuPanel` accepts actions, separators (empty labels), shortcut captions, destructive actions, and native submenu triggers. Shortcut captions describe application shortcuts; applications wire their handlers through `UI.OnKey`. Nova's native select/dropdown popups use 12px labels, including nested menus and exit animations. The shared menu renderer reads the owner's `Widget.Size` for popup text and width measurement; unset values retain its 14px default. Popup geometry and keyboard behavior remain owned by the shared engine.

Use IDs unique within each registered UI tree. Callbacks run through FluidUI's normal event path. Sample actions report their activation at the foot of the board; the example windows do not perform file operations or upload data.

## Replaceable media

The hero landscape, portraits, and photo gallery remain application-owned, as requested. No reference screenshot or generated artwork is embedded. Omitted images produce a navy hero, avatar initials, and gallery placeholders. Supply decoded `*fluidui.Bitmap` values when composing the showcase:

```go
showcase := nova.NewShowcaseWithImages(nova.ShowcaseImages{
    Hero:    landscape,
    Avatars: portraits,
    Photos:  gallery,
})
```

The image slots use native GPU image rendering. Portraits and gallery images repeat when fewer images than slots are supplied.

## Visual rules

- Canvas `#0B1019`; sidebar `#0E141E`; cards `#191F2A`; popup `#181E29`.
- Foreground `#ECF0FF`; secondary text `#A5B2CC`; borders `#323C4D`.
- Primary blue `#2265FF`; focus blue `#4193FF`; destructive accent `#FF4D5C`.
- Primary action gradient `#329AFF` → `#2453FF`; input gradient `#202734` → `#1A202B`.
- 36px buttons, 32px fields, 22px switches, 18px checkboxes, 19px radios, 30px badges, 8px progress bars.
- 7px control/card corners, 40px pill buttons, 14px default card padding; 12px action labels and 13px headings.
- Keep panel boundaries visible without heavy shadows. Reserve blue fills for selected/primary states and use text labels alongside status colors.
- Editable text, selection, composition, undo, textarea resizing, keyboard behavior, and focus ownership remain in the shared engine. `Widget.PaintFrame` skins editor/input-group frames while preserving that content rendering. Editor `Widget.Size` controls text size when supplied; unset values keep the engine's responsive default.

Nova has no browser dependency. The reference's dense board is a desktop composition; reusable controls accept native flex layouts independently of the showcase coordinates. The extraction is tracked in [FluidUI issue #7](https://github.com/leaanthony/aurora/issues/7).

## Skin

`nova.Skin()` applies this look to plain `ui.*` controls, cards and tab strips via `UI.SetSkin`, with the same sizes (and 12px menus, 13px editor text) as the `nova.New*` constructors. Use it with `nova.Dark()`. See [skins](skins.md).
