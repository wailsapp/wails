---
title: "Video"
description: "A video plays a file, a stream or a YouTube address through the platform's media framework and draws its frames on the GPU with the rest of the window, under controls for play, the timeline, time and sound. The built-in player is for macOS and for Linux, where it needs GStreamer; there is none on Windows or iOS. A YouTube address needs yt-dlp. The full screen button is not one of the default controls, and needs a Fullscreen callback to work."
slug: "experimental/fluidui/reference/components/video"
sourcePath: "experimental/fluidui/reference/components/video.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/video-dark.webp?theme=dark" alt="The music video Lion by Casi playing, with a row of controls under it: pause, a timeline, the time, mute, volume and full screen" width="828" height="505">
<img src="/assets/fluidui/reference/video-light.webp?theme=light" alt="The music video Lion by Casi playing, with a row of controls under it: pause, a timeline, the time, mute, volume and full screen" width="828" height="505">
</figure>

## Example

This is the code that drew the picture above. It adds the component to a `*fluidui.UI`, under
the widget whose ID is `parent`.

```go
// A video plays through the platform's media framework and is drawn with the
// rest of the window. It is added to a live UI, inside the element named parent.
func videoExample(u *fluidui.UI, parent string) error {
	// A file, a stream, or a YouTube address, which needs yt-dlp installed.
	player, err := media.Open("https://www.youtube.com/watch?v=873g5wS7ltM")
	if err != nil {
		return err
	}
	video, err := fluidui.NewVideo(player, fluidui.VideoOptions{
		Title: "Casi - Lion",
		// The classic skin keeps its controls below the picture; the floating
		// one lays them over it and hides them while the video plays.
		Skin:     fluidui.VideoSkinClassic,
		Controls: fluidui.VideoDefaultControls | fluidui.VideoFullscreen,
		Radius:   12,
	})
	if err != nil {
		player.Close()
		return err
	}
	// The player decodes away from the UI; Update brings in its newest frame, so
	// call it once a frame.
	host := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1}).ID("player").
		OnFrame(func(float64) bool { return video.Update() })
	if err := u.AddChildTree(parent, host); err != nil {
		return err
	}
	if err := video.Mount(u, &fluidui.Widget{ID: "video", Parent: "player", Flex: &fluidui.FlexStyle{Grow: 1}}); err != nil {
		return err
	}
	_ = player.SetMuted(true)
	return player.Play()
}
```

## API

### NewVideo

```go
func NewVideo(player media.Player, options VideoOptions) (*Video, error)
```

### VideoOptions

```go
type VideoOptions struct {
	Poster              *Bitmap
	ReducedTransparency bool
	Skin                VideoSkin
	Title               string
	TextTracks          []VideoTextTrack
	Chapters            []media.Cue
	// FullscreenActive allows the control to reflect host/OS fullscreen changes.
	FullscreenActive func() bool
	// PictureInPicture is offered only when the host implements it.
	PictureInPicture func()

	// Controls is a bitmask; zero intentionally shows the picture only.
	Controls VideoControls
	Fit      ImageFit
	Radius   float64
	// Fullscreen belongs to the host application; nil disables that control.
	Fullscreen func()
	OnError    func(error)
}
```

### VideoControls

```go
type VideoControls uint8
```

```go
const (
	VideoPlayPause VideoControls = 1 << iota
	VideoTimeline
	VideoTime
	VideoMute
	VideoVolume
	VideoFullscreen
	VideoDefaultControls = VideoPlayPause | VideoTimeline | VideoTime | VideoMute | VideoVolume
)
```

### VideoSkin

```go
type VideoSkin uint8
```

```go
const (
	VideoSkinClassic VideoSkin = iota
	VideoSkinFloating
)
```

### Video

```go
type Video struct {
	// contains filtered or unexported fields
}
```

Video composes ordinary widgets around a swappable native player. All methods run on the UI/render goroutine. NewVideo transfers player ownership only on success; Close releases both player and presenter. Call Update every UI tick and use its return value to invalidate an on-demand renderer.

#### Methods

```go
func (v *Video) Bind(ui *UI) error
```

Bind connects state updates to widget records copied by AddTree or Replace. Call again after replacing the tree. Validation leaves an existing binding intact.

```go
func (v *Video) Err() error
```

```go
func (v *Video) Load(source string) error
```

Load replaces the source and clears the retained picture. Playback starts paused; callers can explicitly Play through the controls or the player.

```go
func (v *Video) Mount(ui *UI, root *Widget) error
```

Mount adds and binds the component in one operation. root supplies its ID, parent and layout; the component uses a column flex layout. On validation failure the UI, root definition and previous binding remain unchanged.

```go
func (v *Video) State() media.State
```

```go
func (v *Video) Widgets(id, parent string) []*Widget
```

Widgets returns one mountable video tree. Position/size the root before AddTree, then call Bind so playback updates the mounted copies. Mount combines those steps for ordinary use. A Video owns one control tree; other views need another Video. Controls use standard focus, keyboard, tooltip and slider behaviour.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVideo`, with any name above.
