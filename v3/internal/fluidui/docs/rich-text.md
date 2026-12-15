# Rich documents

`UI.AddRichTextEditor` creates a native document editor inside a scroll area. It
shares the host's text input, clipboard, accessibility and retained renderer;
there is no hidden HTML editor.

```go
editor, err := app.AddRichTextEditor(fluidui.RichTextEditorOptions{
    ID: "notes", Bounds: fluidui.Rect{W: 640, H: 420}, Label: "Notes",
    Document: fluidui.ParseRichTextMarkdown("# Release notes\n\n- [ ] Review copy"),
})
if err != nil { return err }
editor.SetSelection(0, 13) // rune offsets, including paragraph separators
editor.SetHeading(1)
editor.ToggleMark(fluidui.RichTextUnderline)
editor.Format(func(a *fluidui.RichTextAttributes) { a.Size = 24 })
```

Inline runs retain bold, italic, underline, strike, code, font family, size,
weight, foreground/background colours and links. Font families use the same
renderer font resolution as other controls; the bundled sans and monospace faces
are available without installation. Paragraphs support six heading levels,
quotations, code blocks, ordered/bullet lists, tasks, indentation and alignment.
Task markers can be clicked; Ctrl-click calls `OnLink` for safe web/mail links.

`InsertAttachment` inserts one selectable U+FFFC object. Its source and label
are stored in the document; `ResolveAttachment` optionally supplies a bitmap.
Without a bitmap it displays a labelled attachment. The editor does not fetch
URLs or read attachment files. The application controls resolution and access.

`Document()` returns a detached serializable value. `SetDocument` replaces the
content and clears history. Selection, editing, paragraph formatting, attachment
insertion and clipboard paste use the same undo history. `ReadOnly` disables
changes while retaining selection/copy. Grapheme-aware arrow/delete operations
keep combining marks and joined emoji together. Native IME preedit is transient;
a commit becomes one undo step and cancellation preserves the original text.

HTML export/import exchanges semantic blocks, inline styles, links and attachment
references. Markdown exchanges its representable subset; unsupported visual
styles remain in HTML or JSON. Imported HTML is parsed as data: scripts, styles,
objects and frames are ignored and no browser executes it. This is a bounded
fragment parser, not an HTML5 page renderer. RTF is not imported.

The optional `RichClipboard` interface offers FluidUI document JSON, HTML and
plain text together. Wails GTK4, Windows and macOS adapters publish all formats;
command-based Linux standalone clipboard providers retain plain text fallback.
Windows uses registered formats and byte-correct CF_HTML offsets. macOS maps
MIME names to pasteboard UTIs. GTK streams selected formats asynchronously with
cancellation and restores the suspended graphics state. Clipboard reads are
limited to 32 MiB, and reentrant edits prevent stale paste/cut operations.

Internally, paragraphs live in an immutable indexed tree. Editing copies the
changed paragraphs and tree paths; undo retains roots. Layout shapes visible
paragraphs, an overscan region and the caret's neighbours, retaining estimated
heights elsewhere. Offscreen estimates settle as content is visited. Extremely
long individual paragraphs still require paragraph-wide editing/shaping;
paragraph virtualization does not imply character-range virtualization. Export,
full accessibility snapshots and the legacy `OnChange(RichTextDocument)` callback
necessarily traverse the complete document. Omit `OnChange` when a large editor
only needs explicit save/export operations.

The Borealis gallery's **Rich Text** section exposes inline/paragraph controls,
font/size/colour/alignment, links, attachments and undo/redo. Tests cover detached
snapshots, 100,000 paragraphs, grapheme navigation, stale clipboard callbacks and
IME transactions. `TestRichTextNativeEditingAndRetainedFrames` exercises light
and dark modes at 1×/2×, formatting, composition, undo, scrolling and resizing,
with every retained frame compared against a full render. Native clipboard tests
use isolated Windows window stations and macOS pasteboards.
