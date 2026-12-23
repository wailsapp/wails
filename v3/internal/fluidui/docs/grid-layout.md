# Native grid and baseline layout

`NewGrid` is a native container using the same retained elements, themes and
input engine as flex layout. It is available from the root package and Borealis.
The gallery's **Grid layout** section contains an editable form and a baseline
example (`cmd/fluidui-demo --gallery --section=grid-layout`).

```go
form := fluidui.NewGrid(fluidui.GridStyle{
    Columns: []fluidui.GridTrack{fluidui.ContentTrack(), fluidui.FractionTrack(1)},
},
    fluidui.NewLabel("Name").ID("name-label").For("name"),
    fluidui.NewInput(fluidui.InputProps{}).ID("name"),
    fluidui.NewLabel("Notes").ID("notes-label").For("notes"),
    fluidui.NewTextarea(fluidui.TextareaProps{}).ID("notes").Height(fluidui.Px(80)),
    fluidui.NewButton("Save", fluidui.ButtonProps{}).ID("save").
        InGrid(fluidui.GridCell{ColumnSpan: -1}),
).ID("form").Gap(12).Align(fluidui.AlignCenter)
```

`FixedTrack(120)` reserves logical pixels. `ContentTrack()` sizes to natural
content. `FractionTrack(2)` receives twice the free space of `FractionTrack(1)`;
its minimum defaults to zero so long text wraps within a responsive track.
`MinTrack(80, fluidui.FractionTrack(1))` supplies a minimum. Fractional tracks on an
indefinite axis size from their contents. This is a deliberately explicit sizing
contract, not a claim to implement every CSS Grid intrinsic sizing rule.

`Rows` supplies explicit row tracks. `AutoRow` and `AutoColumn` describe implicit
tracks; their zero value sizes to content. An empty column list begins with one
column. Padding and gaps use the container's ordinary `FlexStyle`; its width,
height, grow and margins still position the grid inside its parent. Automatic
height follows the rows instead of filling the available vertical space.

`GridCell.Column` and `Row` are one-based, with zero selecting automatic placement.
The default span is one; `ColumnSpan`/`RowSpan` can span more tracks, or `-1` to
reach the end of the explicit axis. Fully specified cells reserve their positions
before automatic items. Explicit overlap is allowed. Automatic placement moves
forward through rows; `GridStyle.Dense` fills earlier holes. Dense placement
changes visual order, not keyboard or semantic reading order.

Percent widths, heights and limits resolve against the allocated cell, including
all spanned tracks. `GridStyle.JustifyItems` and `GridCell.JustifySelf` align
children horizontally. `FlexStyle.AlignItems` and `AlignSelf` align vertically.
Automatic margins absorb spare space before alignment. Content tracks stretch
into remaining space by default. `Justify` and `AlignContent` position or
distribute tracks. RTL reverses the visual columns and start/end alignment while
preserving item identity and declaration order.

`AlignBaseline` aligns the first text line in a flex row or each grid row:

```go
row := fluidui.FlexRow(
    fluidui.NewText("42", fluidui.TextProps{Size: 32, Weight: 600}).ID("amount"),
    fluidui.NewText("items", fluidui.TextProps{Size: 14}).ID("unit"),
).ID("price").Gap(8).Align(fluidui.AlignBaseline)
```

GPU hosts install `Renderer.MeasureTextBaseline` alongside `MeasureWidget` so
layout uses the same font metrics as drawing. Model-only hosts can supply their
own callback; without one they use deterministic approximate font metrics.
Typography exports its first line's baseline, containers use their first suitable
child, and elements without text use their bottom edge. Custom painters can set
`Widget.Baseline` with their first line's size, weight, line height and top inset.
Baseline groups include margins and descenders in intrinsic sizing.

Grid tracks and cell positions are deep-copied by element registration and
component morph snapshots. Changing tracks retains input values, focus and undo
history. Layout groups animate the resulting cell bounds; resizing the window
continues to settle immediately. A/B captures restore grid configuration as well
as flex properties and surfaces. Older captures without grid metadata preserve
the current grid configuration.

Model tests cover placement, spans, cell percentages, fraction minimums, content
height, RTL, resizing, baseline groups and snapshot validation. The native grid
test edits inputs and changes tracks across light/dark and 1×/2× configurations,
checking every retained frame against a full redraw. These synthetic input tests
do not replace native OS input acceptance.

On 2026-11-01 the existing native test also passed all 240 frames on real
mac-node1 (Apple M2 Pro, hardware Metal) and win-node1 (interactive Direct3D11,
explicit test-only Microsoft Basic Render Driver). Each run covered both themes,
1×/2× rendering, text editing, track changes, narrow reflow and baseline equality,
with retained/full verification enabled. Twelve captures per host and source/binary
hashes are in `artifacts/grid-native`. This closes the missing platform-rendering
evidence in `agui-rf7`; it does not make a hardware performance or physical-input
claim for Windows. The earlier Linux run used explicit llvmpipe.
