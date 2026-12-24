# FluidUI performance log

What FluidUI applications spend on memory and CPU, what has been done about it, and what
is left. Add to it with each change: the cause, the change, and numbers before and after
from the same machine.

## How it is measured

A window of 420x220 with a text, an input and a button (`examples/fluidui-starter`), built
with `-tags production`, read a few seconds after it settles.

- **Go heap**: `runtime.MemStats.HeapAlloc` after a collection.
- **Anonymous memory**: `RssAnon` in `/proc/self/status`: the Go heap, C allocations and,
  on a software renderer, textures.

Baseline: v3.2.0 (`4dadd1189`). Machine: Linux amd64, 2 cores, Xvfb, GTK 4.14, Mesa
llvmpipe, 540 fonts installed. There is no GPU, so drawing and its textures are charged to
the process. Read total CPU and RSS here as comparisons, not as what a desktop shows.
**Nothing below has been run on Windows or macOS.** The code compiles for both.

## 1. Fonts (done)

Causes, all of them in every application, whatever it showed:

- Every glyph of Inter and of two monospace faces was parsed as a window opened, with how
  each varies. Parsed, a glyph is several times its size in the file.
- Every window did that again and kept its own copy.
- The index of the system's fonts was read as each window opened, needed or not.
- A system font used for one emoji or one Chinese character was copied into the heap whole.
  These files are 10 to 30 MB here, and larger on some systems.

Changes:

- Glyph outlines (`glyf`) and variations (`gvar`) are parsed when used. Each face keeps the
  last 512 or fewer, since a change of weight measures the same glyphs again.
- The bundled fonts are parsed once for the process, in place, and shared by its windows.
  The monospace faces are read when something is drawn in them.
- The index of system fonts is read when text needs a font the application does not have.
  Where there is no index on disk yet it is made in the background.
- Font files of 1 MB and over are mapped, not copied, and windows share the parsed tables.
- The cache of glyph extents is allocated in pages, not for every glyph a font has.

| Window | Go heap before | after | Anonymous before | after |
|---|---:|---:|---:|---:|
| Starter | 25.0 MB | 5.2 MB | 101 MB | 72 MB |
| with emoji | 35.8 MB | 7.6 MB | 115 MB | 78 MB |
| with Chinese and Japanese | 54.5 MB | 11.8 MB | 127 MB | 82 MB |
| two windows | 45.8 MB | 7.4 MB | 134 MB | 86 MB |
| four windows | 87.1 MB | 11.4 MB | 210 MB | 116 MB |

| Benchmark | Before | After |
|---|---:|---:|
| Opening the fonts for a window after the first | 35 ms, 33 MB | 0.008 ms, 12 KB |
| Measuring a label not seen before | 67 us | 68 us |
| Allocated in all by the starter | 61 MB | 14 MB |

A page of Latin, emoji, Chinese, Japanese, Korean, Arabic, Hebrew, Devanagari and monospace
text is the same as v3.2.0 draws it, pixel for pixel.

Without the cache of parsed glyphs, measuring a new label took 123 us. Keep it.

To watch: the first text to need a system font now waits for the index then, not as the
window opens. A mapped font file on Windows cannot be replaced while the application runs.

## 2. CPU while nothing changes (done)

- **`OnFrame` never slept.** Its documentation says a hidden element's step does not run
  and the window sleeps. The step did not run, but the element had no `OnStepPending`, so
  `HasPendingTimers` kept the window drawing at full rate. It now has one, which keeps the
  say of a step the widget already had.
- **A desktop with no settings to read woke the window every second.** The worker that
  polls the system's settings published every failed read, and each drew a frame. It now
  publishes a failure once, until it changes.
- **Each poll on Linux opened a D-Bus connection.** The process now keeps one.

CPU of one core over 5 seconds with no input, two runs each. This desktop has no settings
portal, so it shows the second cause; one that has a portal did not wake for it.

| Example | v3.2.0 | after |
|---|---:|---:|
| `fluidui-starter` | 0.8-1.0% | 0% |
| `fluidui-list-detail` | 3.0% | 0% |
| `fluidui-motion`, particles on a page not showing | 130% | 0-0.2% |

## 3. CPU still to look at

- **A frame that paints nothing is still presented.** `hostedWindow.update` forces the
  final draw and the present, so a pending timer, a held button or an `Update` with no
  `NextUpdate` costs a whole window each time. On Linux that is at the display's rate, as
  `pollDelay` is 0 there. Skipping it changes the Direct3D and Metal presentation, so it
  needs running on both. GTK gives a new framebuffer to each render, so there the update
  has to come before a render is asked for.
- **Moving the pointer** repaints on every event: unchanged by the above, at about 40% for
  the starter and 117% for list-detail. Under 6% of the CPU samples there were FluidUI's
  own frame, and most of the rest was the software renderer. Measure with a GPU first.
- Settings are still polled every second by each window. On macOS that runs on the main
  thread. Notifications from the system would remove it.

## 4. Memory still to look at

- Each window keeps two copies of its picture on the GPU: the renderer's target and
  `Stage.frameBacking`. At 3840x2160 one copy is about 33 MB.
- Shader sources are compiled at each start, which is now the largest part of the starter's
  Go heap.
- The Linux build with cgo loads WebKitGTK even with no web view.
