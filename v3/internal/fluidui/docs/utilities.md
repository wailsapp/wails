# Native desktop utilities

Three applications exercise the retained Go widgets with actual filesystem data or user-provided text. They share the existing GPU renderer, native input, clipboard, resizable panels and retained-frame presentation. No browser or screenshot-based controls are involved.

Prepare dependencies as described in the root README, then run from the repository root:

```sh
CGO_ENABLED=0 go run -buildvcs=false ./cmd/utilities -tool files -path . -dark
CGO_ENABLED=0 go run -buildvcs=false ./cmd/utilities -tool diff -dark
CGO_ENABLED=0 go run -buildvcs=false ./cmd/utilities -tool json -dark
```

Omit `-dark` for the neutral light theme. Each command opens its own application window. The host requires a verified hardware device by default: OpenGL on Linux, Metal on macOS, and DirectX on Windows. `-test-only-software -frames 30` is a bounded test mode that verifies software rendering explicitly. It does not measure hardware performance.

## File Explorer

Enter a directory path and press Enter or Open. Expand folders with their chevrons or the Right arrow. Select a file to display its UTF-8 contents; Copy text copies the displayed document. Up navigates to the parent directory. Refresh reloads the current directory. Drag the center divider to resize the tree and preview.

Directories load one level at a time in background workers. Old navigation and selection results cannot replace the current document. The explorer is read-only. Links, devices, sockets and pipes are not opened as preview files. Binary and invalid UTF-8 files produce a visible explanation. Text previews retain at most 1 MiB, with truncation identified in the detail label. A directory is limited to 20,000 entries. Closing the window cancels result publication without waiting on a slow filesystem.

## Text Compare

Paste original text on the left and changed text on the right. Comparison updates after edits; Compare explicitly runs it again. Swap exchanges the buffers. Previous change and Next change scroll to changed blocks. Both source panes are editable, and the result is a read-only unified comparison with original/new line numbers and deletion/insertion markers. The language selector enables syntax highlighting in both inputs and the result; additions retain green shading and markers.

Line endings are compared exactly. The result marks CRLF lines and a missing final newline. The matching table is bounded to four million cells; oversized unmatched blocks are shown as complete replacements, with a status message. All source text remains represented. Each buffer accepts comparison up to 1 MiB. Matching runs in one background worker with one replaceable pending request, so rapid edits do not accumulate unbounded computations.

## JSON Inspector

Paste one JSON value into Input. Validation populates the Structure tree and a formatted value preview. Select a node to inspect that value. Format and Compact transform the current input; Copy value copies the selected preview. Invalid input clears prior results and displays the parser error.

Numbers use `json.Number`, preserving large integer and decimal spellings rather than converting through float64. Object keys are sorted for stable display. Duplicate object names follow Go's `encoding/json` behavior: the last value wins. Documents are limited to 1 MiB, 20,000 values and 128 levels. Parsing and formatting run in the same bounded worker pattern as the comparison tool.

## Reusable Go components

`UI.AddTreeView(TreeViewOptions)` returns a `*TreeView`. Supply a flat `[]TreeNode` with stable IDs, parent IDs and labels. Input order defines sibling order. `Branch: true` allows a node to expand before children arrive. `OnExpand` can start a background load; apply its result on the UI goroutine with `SetNodes`. The component never performs I/O itself.

The controller exposes `Root`, `State`, `SetNodes`, `Select` and `SetExpanded`. Setters copy their input and do not call action callbacks. Selection follows user keyboard movement; collapsing a selected descendant preserves selection and moves hidden keyboard focus to its visible ancestor. The whole tree has one tab stop. It supports arrows, Home/End, Page Up/Down, Enter, Space and Unicode typeahead, based on the [WAI tree keyboard pattern](https://www.w3.org/WAI/ARIA/apg/patterns/treeview/). This is an interaction model, not a claim of native accessibility support. See the compiled example in `tree_view_example_test.go`.

`UI.AddTextView(TextViewOptions)` returns a read-only monospace document viewer with optional line numbers. `SetText` replaces the document and resets scrolling. `Text` returns the exact original text. It paints only visible lines and uses the existing horizontal and vertical scrollbars. Tabs display as four spaces; the original bytes are retained for copying.

`CompareText(context.Context, before, after)` returns a `TextDiff` independently of any UI. Each `DiffLine` includes its kind, original bytes and source line numbers. `UI.AddDiffView(DiffViewOptions)` consumes that result. `SetDiff`, `ChangeCount`, `ChangeRows` and `ScrollToChange` support background recomputation and changed-block navigation. Mutate the viewer only on the UI goroutine.

For all three viewers, call `Game.Invalidate` after programmatic changes when using an on-demand host. Ordinary input already invalidates the frame. The utilities' `Poll` methods report completed background updates for this purpose.

## Components revealed by these applications

| Capability | Current support | Useful extension |
|---|---|---|
| Hierarchical navigation | `TreeView`: single selection, lazy population, keyboard navigation, viewport painting | [Multi-selection, per-node drag/drop and platform accessibility](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/40) |
| Document preview | `TextView`: monospace lines, syntax highlighting, line numbers and two-axis scrolling | [Range selection/copy and horizontal virtualization for long lines](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/41) |
| Text comparison | `DiffView`: real unified diff, newline markers, block navigation | [Side-by-side layout, intraline spans, context folding and patch import/export](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/41) |
| Themed application dialogs | Existing `NewDialog`, `NewAlertDialog`, focus/modal management | A reusable file picker composed from the tree and dialog would supplement native dialogs |
| OS file/folder/save dialogs | No provider API or platform adapters | [Asynchronous native dialogs, filters, cancellation and owner-window handling](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/39) |
| Structured-data editing | Existing textarea plus JSON tree/value inspection | [Diagnostic byte/line/column annotations through a reusable text-span API](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/41) |

The implementation and component assessment are tracked in [issue #38](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/38). See [syntax highlighting](syntax.md) for the dependency-free lexer, GPU span rendering and assembly benchmarks. Native accessibility, native file dialogs and multi-selection are not implemented by these utilities.

## Verification

Behavioral tests use real temporary files, actual widget keyboard/text dispatch, asynchronous workers, randomized diff reconstruction and invalid/cancelled inputs. The optional shader tests drive those same applications with real inputs, render light/dark frames at 1100×720 and 680×420, and check that repeated frames neither change pixels nor upload glyphs again:

```sh
CGO_ENABLED=0 go test -buildvcs=false ./...
CGO_ENABLED=0 go vet -buildvcs=false ./...
timeout 45s env CGO_ENABLED=0 go test -buildvcs=false -tags gpu_pixels ./gpudraw \
  -run '^(TestExplorerGPU|TestTextUtilitiesGPU)$' -count=1
```

The shader test harness selects and verifies a software device before reading any pixels. Cross-compilation checks buildability on Windows and macOS; it does not verify their native window or clipboard behavior at runtime.
