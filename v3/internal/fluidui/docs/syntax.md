# Syntax highlighting

Native text highlighting supports Go, JSON, JavaScript, TypeScript, Python and shell. The lexer and byte scanner use only the Go standard library and this repository's own code. No module dependencies were added. Rendering uses the existing GPU glyph cache.

## Enable highlighting

```go
import (
    "github.com/wailsapp/wails/v3/pkg/fluidui"
    "github.com/wailsapp/wails/v3/internal/fluidui/syntax"
)

editor := fluidui.NewTextarea("source", fluidui.TextareaProps{
    Value: "package main\n",
}).WithFontFamily(fluidui.MonospaceFont).WithSyntax(syntax.Go)

code := fluidui.NewTypography("example", source, fluidui.TypographyProps{
    Style: fluidui.CodeBlock,
}).WithSyntax(syntax.Go)

preview, err := fluidui.AddTextView(fluidui.TextViewOptions{
    ID: "preview", Text: source, LineNumbers: true,
    Language: syntax.ForFilename("main.go"),
})
```

`WithSyntax` also works with `NewInput` and `NewText`. It validates the language and colors that element; font choice and child elements remain explicit. Direct widget users can set `Widget.Syntax`. Call the host's `Invalidate` after programmatic changes in an on-demand application, as with other widget properties.

`TextView.SetLanguage(language)` changes highlighting without changing the source or scroll position. `syntax.Plain` disables highlighting. `DiffViewOptions.Language` and `DiffView.SetLanguage` offer the same selection for unified diffs. Old and new source are tokenized separately, so deleted multiline delimiters cannot recolor the new source. Addition/deletion row shading and gutter markers remain visible alongside syntax colors.

The utilities demonstrate these APIs:

- File Explorer chooses a language from the selected file's extension.
- Text Compare has a language selector that updates both editors and the result.
- JSON Inspector highlights its input and selected-value preview.

## Standalone lexer

`syntax.Highlight(source, language)` returns ordered `syntax.Span` values with half-open UTF-8 byte offsets and a `Kind`. Unmarked text uses the normal foreground. The available kinds are keyword, string, number, comment, operator, function, property and variable. A function token identifies an identifier followed by `(`, without resolving a declaration or type.

For editing, retain a `syntax.Document`:

```go
var document syntax.Document
document.SetText(source, syntax.Go)
spans := document.AppendSpans(nil, startByte, endByte)
// Each returned span is relative to startByte. Reuse the destination slice:
spans = document.AppendSpans(spans[:0], nextStart, nextEnd)
```

A document belongs to one goroutine. Separate documents can be scanned concurrently. It caches line tokens and incoming/outgoing lexical state. Edits reuse matching prefix and suffix lines once their incoming state agrees, including after a line insertion or removal. Changing a multiline delimiter propagates until the state converges. Unchanged text/language pairs require no allocations or tokenization. A changed document still traverses its line index; this is not a rope or a constant-time large-file editor.

The lexer accepts incomplete input while typing. It handles escaped strings, Go raw strings, C-style multiline comments, Python triple-quoted strings, shell variables and basic quoted/unquoted heredoc delimiters. JSON keys are distinguished from string values. Template literals and interpolated strings are colored as strings; embedded expressions, JavaScript regular-expression literals, JSX/TSX markup and full shell grammar do not have separate sublanguage parsing. This is lexical highlighting, not a parser, diagnostics engine or semantic language service. Unknown filename extensions use plain text.

## Rendering and performance

The GPU backend shapes a complete visible text run once. `Renderer.TextSpans` passes byte ranges to `GPUTextSpans`; the backend selects colors by each shaped glyph's source cluster. It does not reshape individual colored fragments or generate string-sized bitmaps. Ligatures, kerning, fallback glyphs, direction, selection, IME and caret geometry retain the existing text layout. Colored emoji retain their intrinsic colors. Theme mode chooses contrasting light/dark syntax palettes.

Delimiter searches use Go assembler on both amd64 (SSE2) and ARM64 (NEON). Both compare 16 bytes per iteration, read only complete blocks inside the string, and handle the final bytes without overreading. ARM64 combines three vector comparisons and locates the first matching byte with bit reversal and leading-zero counting. A shared dispatcher checks a short prefix in Go before entering assembly. Other architectures use the portable Go implementation; `-tags purego` selects it on amd64 and ARM64 too. There is no runtime CPU feature probe or C toolchain requirement. The assembler follows [Go's assembler conventions](https://go.dev/doc/asm).

The ARM64 scanner and full lexer tests execute under QEMU, including direct assembly/oracle comparisons and protected-page overread tests. This verifies correctness under emulation; it does not establish speed on Apple Silicon or other physical ARM64 processors. Run the benchmarks below on the target hardware to measure that.

Benchmarks on the development Ryzen 9 3950X showed roughly a 2–4× improvement from assembly on the complete long-string highlighting workload, and roughly 10× on 4 KiB delimiter scans. Ordinary short-token source is dominated by token construction and has a much smaller assembly benefit. Profiling also identified keyword lookup and cache allocation costs; replacing repeated keyword-string searches and reusing line buffers reduced those costs. These are CPU lexer measurements, not GPU frame-rate claims. Benchmarks are reproducible:

```sh
CGO_ENABLED=0 go test ./syntaxscan -run '^$' -bench . -benchmem
CGO_ENABLED=0 go test ./syntax -run '^$' -bench . -benchmem
CGO_ENABLED=0 go test -tags purego ./syntax -run '^$' -bench . -benchmem
```

## Verification

```sh
CGO_ENABLED=0 go test -buildvcs=false ./...
CGO_ENABLED=0 go test -tags purego ./syntax ./syntaxscan
CGO_ENABLED=0 go vet -buildvcs=false ./...
CGO_ENABLED=0 go test ./syntax -run '^$' -fuzz FuzzHighlight -fuzztime=5s -parallel=2
timeout 45s env CGO_ENABLED=0 go test -buildvcs=false -tags gpu_pixels ./gpudraw \
  -run '^(TestSyntaxColorsPreserveGlyphGeometry|TestTextUtilitiesGPU|TestExplorerGPU)$' -count=1
```

Tests compare assembly with the Go oracle across lengths, alignment and delimiter positions. Linux guard-page tests check for overreads. Language fixtures, randomized edits and fuzzing exercise token ranges, multiline state and cache equivalence. GPU tests run on verified software rendering before reading pixels; they check exact alpha coverage across colors, font families, directions and scales, plus no new glyph uploads on recoloring. Utility rendering tests cover light/dark and wide/narrow views. Windows amd64 and macOS arm64 cross-builds check portability; native behavior on those systems requires running there.

Implementation tracking: [issue #49](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/49), part of the document-viewer work in [issue #41](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/41).
