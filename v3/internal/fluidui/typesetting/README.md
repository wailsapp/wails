# typesetting

FluidUI's text shaper: font parsing, HarfBuzz shaping, bidi, line and word
segmentation, and system font lookup. The engine's `gpu/text` package draws with it.

## A derivative work of go-text/typesetting

This package is a modified copy of
[go-text/typesetting](https://github.com/go-text/typesetting) v0.3.5, Copyright the
go-text authors, used under the Unlicense or the BSD 3-Clause License, as the
[LICENSE](LICENSE) says. Files that came from go-text keep their headers.

What changed from go-text:

- It lives in the Wails v3 module as `internal/fluidui/typesetting`, not as
  `github.com/go-text/typesetting`, so an application needs no `replace` line.
- Fractional font sizes, variation axes copied from a parsed font, a font-map loader
  hook, a system font discovery error that persists, bounds on `morx` chains and
  subtables with a non-fatal diagnostic, glyph positions that match browsers, and a
  coverage-digest fix. FluidUI's added files are named `fluid_*.go`; the repository's
  history records each change.

It is maintained here, by hand. Fixes from upstream go-text are taken one at a time,
not by rebasing.
