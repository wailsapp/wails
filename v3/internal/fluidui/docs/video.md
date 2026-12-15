# Video playback

`media.Player` provides native playback independently of the widget tree and GPU backend. Linux uses GStreamer playbin/appsink through `purego`; macOS uses AVPlayer and AVPlayerItemVideoOutput through Go's existing `purego/objc` dependency. It plays video and audio, pauses, seeks, changes volume, and mutes. It creates no webview, media subprocess, C bridge, or separate playback window.

```sh
CGO_ENABLED=0 go run ./cmd/video
CGO_ENABLED=0 go run ./cmd/video --source /path/to/movie.mp4
```

Without arguments, the demo streams the [Video.js homepage example](https://videojs.org/)
from its official Mux MP4 URL, using the native decoder and floating controls.
The source is published in Video.js's
[demo defaults](https://github.com/videojs/video.js/blob/48f79b8e69d9173174dcbdbf060c7d4a3e15562b/packages/installation/src/defaults.ts).
`--source` selects another video; `--title` overrides the example title.

Local paths and `file:`, `http:` and `https:` URLs are accepted. Media loading is asynchronous: a source or codec failure appears in `Player.State().Err` and in the video component. Windows, iOS, and other platforms currently return `media.ErrUnsupported`; applications can inject another `media.Player` implementation.

The example defaults to the display's native render density. Its layout remains 1040×720 logical points, with a 2080×1440 GPU target on a 2× Retina display. `--scale 2` selects that density explicitly for reproducible captures.

## Linux backend

Linux loads `libgstreamer-1.0.so.0`, `libgstapp-1.0.so.0`, `libgobject-2.0.so.0`,
and `libglib-2.0.so.0` at runtime. Install the GStreamer playback/app plugins,
an audio output plugin, and decoders for the intended formats (for example,
GStreamer's libav plugin for H.264/AAC). Missing libraries or plugins report an
error; there is no subprocess fallback. `gst-inspect-1.0 playbin`, `appsink`,
and `avdec_h264` are useful installation checks.

[playbin](https://gstreamer.freedesktop.org/documentation/playback/playbin.html)
owns decoding, audio output and the playback clock. A clock-synchronised
[appsink](https://gstreamer.freedesktop.org/documentation/applib/gstappsink.html)
provides RGBA pictures with a one-frame queue; late pictures are dropped rather
than accumulating. The Go backend keeps two reusable CPU buffers and the GPU
presenter keeps one texture. Decoded video is copied to premultiplied RGBA and
uploaded; this is not zero-copy, and hardware decoding is not asserted.

The player has no display dependency. A GUI is needed only by the GPU presenter.
For headless GPU tests use a private Xvfb display so playback cannot steal input
from the desktop. Video and audio codec availability depends on the machine's
GStreamer installation. Codec fallback, streaming adaptation and DRM are not
implemented by this backend.

## Composing the component

```go
player, err := media.Open(path)
if err != nil { return err }
video, err := australis.NewVideo(player, australis.VideoOptions{
    Skin: australis.VideoSkinFloating,
    Title: "Preview",
    Controls: australis.VideoDefaultControls,
    Fit: australis.ImageContain,
    Radius: 8,
})
if err != nil { player.Close(); return err }
defer video.Close()

root := &australis.Widget{ID: "preview", Flex: &australis.FlexStyle{
    Width: australis.Percent(100), Height: australis.Percent(100), Gap: 8,
}}
if err := video.Mount(ui, root); err != nil { return err }
if err := player.Play(); err != nil { return err }

// Run on the UI/update goroutine. Returning true repaints only when needed.
game.Tick = video.Update
```

`Mount` adds and binds the component atomically. For composition, use `video.Widgets(id, parent)` with `AddWidgets` or `Replace`, then `video.Bind(ui)`. Those methods copy widget definitions, so `Bind` connects state updates to their mounted copies. Bind again after replacing the video subtree. The component uses ordinary flex containers, buttons, sliders, and a custom painter: keyboard focus, pointer handling, tooltips, clipping and GPU composition retain the existing widget behavior.

Controls are a bitmask. `VideoDefaultControls` includes play/pause, seek timeline, time display, mute, and volume. Zero displays only the picture. Add `VideoFullscreen` and supply a `Fullscreen` callback when the host supports it. The component does not assume who owns the application window. `Video.Load` replaces the source, clears the old picture, and starts paused. A live/unknown duration disables seeking.

A successful `NewVideo` takes ownership of its player. Call `Video.Close` before removing the component permanently. Close is idempotent and releases the player and its texture presenter. Call component methods on one UI/render goroutine; frame pixels are borrowed until the next frame/source/close operation and are uploaded synchronously.

## Rendering and decoding boundaries

The public `media.Player`, `media.FrameSource`, `VideoPresenter`, and optional `VideoFrameBackend` interfaces can be replaced independently. Native handles do not enter widgets. A renderer that lacks dynamic video support returns `ErrVideoPresentationUnsupported`; it does not allocate cached immutable bitmaps as a fallback.

The native presenter and ASMR GPU renderer share `gpudraw.VideoTexture`, which owns one Ebitengine texture per video, reuses it at the same resolution, uploads only when `Frame.Sequence` changes, and disposes it when replaced or closed. The macOS decoder honors native BGRA row padding; Linux negotiates packed RGBA. Frames are not stored in the immutable bitmap cache. Renderer replacement creates a presenter for the new target and releases the old one.

For tracks with display transforms, AVFoundation's native video compositor applies rotation and other track geometry before frame delivery. Portrait metadata is respected without rotating pixels on the CPU. The player preloads asset duration/tracks asynchronously, creates the composition only after the item is ready, and attaches frame output afterwards so the first delivered picture already uses the correct geometry. This uses Apple's [asset-property composition](https://developer.apple.com/documentation/avfoundation/avvideocomposition/init(propertiesof:)); the synchronous initializer remains available for older supported macOS versions and operates on the preloaded properties.

AVFoundation chooses the native decoder. Hardware decoding is not asserted or measured by this implementation. Decoded pixels currently undergo a CPU BGRA-to-RGBA copy and GPU texture upload; this is real playback, but it is not a zero-copy pipeline. Direct Core Video/Metal texture import requires a separate Ebitengine image-import path and retaining the native texture until GPU completion. The current frame contract intentionally leaves room for a different source/presenter without coupling UI controls to that platform work.

Apple documents the timestamp-based [video frame output](https://developer.apple.com/documentation/avfoundation/avplayeritemvideooutput/copypixelbuffer(foritemtime:itemtimefordisplay:)) and native [video output settings](https://developer.apple.com/documentation/avfoundation/avplayeritemvideooutput/init(outputsettings:)). The zero-copy extension must follow the [Core Video texture lifetime requirement](https://developer.apple.com/documentation/corevideo/cvmetaltexturecachecreatetexturefromimage(_:_:_:_:_:_:_:_:_:)).

## Reproducible native checks

The ordinary Go tests cover source validation, frame layouts/channel conversion, native empty/closed states, mocked controls, mounted-widget updates, frame ownership, presenter replacement, unsupported rendering, and texture reuse. macOS playback requires native video/window services. Linux decoding tests require GStreamer; GPU tests need a display (a private Xvfb display is sufficient).

Generate a short local H.264/AAC fixture with FFmpeg, then run the focused example:

```sh
ffmpeg -hide_banner -loglevel error -y \
  -f lavfi -i testsrc2=size=320x180:rate=24 \
  -f lavfi -i sine=frequency=440:sample_rate=48000 \
  -t 4 -c:v libx264 -pix_fmt yuv420p -c:a aac -shortest /tmp/video-test.mp4
CGO_ENABLED=0 go build -o /tmp/fluidui-video ./cmd/video
/tmp/fluidui-video --source /tmp/video-test.mp4 --mute --exercise
/tmp/fluidui-video --source /tmp/video-test.mp4 --mute --output /tmp/video.png
FLUIDUI_VIDEO_LIVE=/tmp/fluidui-video FLUIDUI_VIDEO_SOURCE=/tmp/video-test.mp4 \
  CGO_ENABLED=0 go test ./cmd/video -run TestLiveVideoPlayback -v
ffmpeg -hide_banner -loglevel error -y -display_rotation 90 \
  -i /tmp/video-test.mp4 -c copy /tmp/video-portrait.mp4
FLUIDUI_VIDEO_PORTRAIT_SOURCE=/tmp/video-portrait.mp4 \
  CGO_ENABLED=0 go test ./media -run TestNativePortraitPresentation -v
```

`--exercise` verifies native frame delivery, stable pause, seek, actual native volume/mute properties, and resumed playback. `--output` waits for a decoded frame and captures the GPU target; the integration test checks a 2× Retina target. The portrait test checks the very first frame's 180×320 dimensions and repeats after source replacement. These modes have a bounded timeout. `--frames N` supports other bounded runs. The fixture generator is a development aid; playback itself has no FFmpeg dependency.

On Linux, use a three-second 320×180 fixture for the backend lifecycle tests:

```sh
ffmpeg -hide_banner -loglevel error -y \
  -f lavfi -i testsrc2=size=320x180:rate=24 \
  -t 3 -c:v libx264 -pix_fmt yuv420p /tmp/video-linux.mp4
FLUIDUI_VIDEO_SOURCE=/tmp/video-linux.mp4 CGO_ENABLED=0 go test ./media -run GStreamer -v
```

These checks exercise real decode, paused preroll, playback timing, pause, seek,
volume/mute state, end/restart, source replacement, decode failure/recovery and
close. They do not verify audible output. See the optional
[HTML integration](../integrations/asmr/README.md#video) for the side-by-side demo.
The standalone native command above imports neither ASMR nor its JS engine.

## Floating player controls

`VideoSkinFloating` ports Video.js 10's default player design to native FluidUI.
It adds an auto-hiding glass control bar, centered play button, keyboard shortcuts,
seek previews, settings, captions and chapters. `VideoSkinClassic` (the zero
value) keeps the original controls below the picture. See the
[reference comparison and feature mapping](video-player-port.md) for scope and
upstream attribution.

```sh
CGO_ENABLED=0 go run ./cmd/video \
  --paused --loop --mute \
  --captions captions.vtt --chapters chapters.vtt
```

Both VTT flags are optional local files. `--classic` chooses the old layout.
Use `media.ParseWebVTT(reader)` for plain-text captions or chapter cues (up to
1 MiB), then set `VideoOptions.TextTracks` and `Chapters`. Track entries carry a
label, language and cues; the player starts with captions off. The parser strips
inline tags and ignores styling/positioning. It needs neither ASMR nor a JS engine.
`Poster` accepts an existing native `Bitmap`; `ReducedTransparency` selects the
opaque control-surface fallback.

Players may implement `media.RateController` without extending `media.Player`.
The native Linux and macOS implementations support positive rates from 0.25× to
4×, preserving position and paused/playing intent. A replacement source resets
the rate to 1×. The menu offers 0.25×–2× and only appears when the capability
exists. A native backend can reject changes when a source is not seekable or
ready. Linux playback has runtime coverage; macOS rate support is cross-compiled
but needs runtime testing on macOS. Pitch preservation is not guaranteed.

Fullscreen remains host-owned: supply `Fullscreen` and optionally
`FullscreenActive` to reflect OS state. `PictureInPicture` adds a button only
when the host supplies an implementation. Neither callback creates a window
inside the reusable component. Built-in shortcuts stay scoped to player focus;
keyboard focus, active scrubbing and open menus keep the controls visible.
