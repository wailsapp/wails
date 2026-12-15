# Native player port: Video.js 10

Tracked in [FluidUI #41](https://github.com/leaanthony/aurora/issues/41).

## Choice

Video.js 10 is the best fit for this native port: its UI is composed separately
from media providers, so its design and interactions translate to FluidUI's
existing `media.Player` boundary without embedding a browser or JavaScript.
This is a port of the default player's design and core controls, not the entire
Video.js browser media platform or an API-compatible Go replacement.

Comparison checked on 2026-10-09:

| Candidate | Fit for FluidUI |
| --- | --- |
| [Video.js 10](https://github.com/videojs/video.js) | The canonical repository identifies v10 as stable. Modular skins, controls and providers fit our existing renderer/decoder separation. Chosen. |
| [Vidstack](https://vidstack.io/docs/player/) | Strong modular player and accessibility work, but its official maintenance notice directs new work to Video.js 10; security maintenance continues through January 2028. |
| [Plyr](https://github.com/sampotts/plyr) | Clean controls for HTML media, YouTube and Vimeo. Its repository now identifies it as deprecated in favour of Video.js 10, with security updates only. |

The old `videojs/v10` repository has moved to `videojs/video.js`. The reference
is pinned to revision `48f79b8e69d9173174dcbdbf060c7d4a3e15562b`; the source paths
and license are recorded in [third_party/videojs](../third_party/videojs/README.md).
No upstream JavaScript package is installed or executed by native playback.

## Design and behavior mapping

The [default skin](https://videojs.org/docs/framework/html/reference/components/video-skin)
and [skin architecture](https://videojs.org/docs/framework/html/guides/skins)
provide the reference: a floating dark control surface, a compact primary
transport, capability-dependent secondary controls, and overlays that follow
playback activity. FluidUI uses its own GPU glass surface, Lucide icons, buttons,
sliders, dropdown menus and focus system.

| Feature | Native port |
| --- | --- |
| Floating controls | Rounded dark glass bar, white controls, title/scrim, centered play button, optional poster. Opaque fallback with `ReducedTransparency`. |
| Responsive layout | Secondary controls collapse at narrow widths; captions and chapters remain in settings. 44-point control hit targets; desktop and 375-point layouts checked. |
| Playback | Play/pause, replay, mute, volume, elapsed/total or remaining time. Existing native audio/video clock retained. |
| Seeking | Keyboard seeking and percentage shortcuts; pointer scrubbing pauses and commits one seek on release, then restores playback intent. Cancellation preserves position. |
| Preview and chapters | Hover timestamp and chapter name, timeline chapter markers and chapter menu. No storyboard thumbnail images. |
| Playback speed | Optional `media.RateController`; menu from 0.25× to 2×. Linux GStreamer and macOS AVFoundation implementations accept 0.25×–4×. Unsupported players omit speed settings. |
| Captions | Multiple caller-supplied plain-text WebVTT tracks; CC toggle, track menu, cue timing and wrapping. Up to three displayed lines. |
| Fullscreen/PiP | Fullscreen action/state and PiP action are host callbacks. Controls are omitted without host support. Demo implements window fullscreen; no native PiP window implementation is supplied. |
| Visibility | Controls hide after three seconds of idle playback; paused/error state, scrubbing, open menus, control hover or keyboard focus keep them visible. |
| Keyboard/accessibility | Named native buttons/sliders, focus rings, native menu navigation and slider keys; focus is preserved when controls are active. This is not a claim of browser ARIA or complete screen-reader parity. |
| Errors/loading | Existing native error reporting and loading label, plus buffering indicator over retained video. No browser error-dialog/retry framework. |

Player shortcuts while focus is inside the component: Space/K play/pause,
M mute, left/right or J/L seek ten seconds, up/down adjust volume, Home/End and
0–9 seek, C captions, F fullscreen, I PiP, Escape exit fullscreen. Focused native
buttons, sliders and menus retain their usual keyboard operation. Playback speed
is selected through settings; the reference's angle-bracket shortcuts are not
implemented. Host Ctrl/Alt/Meta shortcuts are left alone.

## Boundaries and remaining features

`VideoSkinClassic` remains the zero-value skin for existing applications;
`VideoSkinFloating` opts into this port. The native demo selects the floating skin
by default. `Controls: 0` retains picture-only behavior.

The shared decoder, frame uploader and optional rate capability remain usable
without HTML or JS. ASMR exposes `playbackRate` through an optional generic host
interface. Its FluidUI integration delegates that interface to the native player.
The native skin is not automatically installed as an HTML `<video controls>` bar;
HTML controls retain their existing click-to-toggle behavior.

Browser MSE/HLS/DASH provider adapters, ABR quality selection, audio track
selection, DRM, casting/AirPlay, YouTube/Vimeo providers, saved preferences and
localization are not included. Network media uses the existing native backend;
protocols/codecs remain dependent on its installed support. WebVTT positioning,
regions, styles and embedded caption extraction are also outside this port.

## Validation

Focused UI tests cover responsive bounds, accessible control names, native
keyboard/menu routing, auto-hide/focus, caption timing, deferred/cancelled
scrubbing, source replacement, closure and omitted capabilities. Shared media
tests exercise WebVTT and real Linux GStreamer playback-speed changes, including
paused state, position progression and subsequent seeking. ASMR tests check the
optional rate contract and invalid/unsupported rates.

Visual captures and real HTTPS playback are checked on a private Xvfb display
so automated runs do not interrupt desktop input. macOS implementation is
cross-compiled here; macOS runtime validation requires a Mac.

The broader integration suite also reports existing viewport-scrollbar failures
(`TestASMRViewportScrollbarMouse`, `TestViewportScrollbarHiddenAndTiny`, and
`TestDockedScrollbarCaptureAndCancellation`). Reverting the player's source
changes with a Go build overlay reproduces the same failures. They are outside
this player change. ASMR's assembly vet diagnostics are also baseline issues;
non-assembly vet checks and the native/integration vet checks pass.
