---
title: "视频"
description: "视频组件通过平台的媒体框架播放文件、流或 YouTube 地址，并在 GPU 上将视频帧与窗口其余内容一起绘制，同时提供播放、时间轴、时间和声音控件。内置播放器适用于 macOS 和 Linux，在 Linux 上需要 GStreamer；Windows 和 iOS 不提供内置播放器。播放 YouTube 地址需要 yt-dlp。全屏按钮不属于默认控件，需要设置 Fullscreen 回调才能工作。"
slug: "experimental/fluidui/reference/components/video"
sourcePath: "experimental/fluidui/reference/components/video.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/video-dark.webp?theme=dark" alt="正在播放 Casi 的音乐视频《Lion》，下方有一排控件：暂停、时间轴、时间、静音、音量和全屏" width="828" height="505">
<img src="/assets/fluidui/reference/video-light.webp?theme=light" alt="正在播放 Casi 的音乐视频《Lion》，下方有一排控件：暂停、时间轴、时间、静音、音量和全屏" width="828" height="505">
</figure>

## 示例

以上图片由这段代码绘制。它将组件添加到`*fluidui.UI`中，位于 ID 为`parent`的部件下方。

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

Video 在可替换的原生播放器周围组合普通部件。所有方法都在 UI/渲染 goroutine 上运行。NewVideo 仅在成功时移交播放器的所有权；Close 会释放播放器和呈现器。每个 UI 时钟周期都应调用 Update，并使用其返回值使按需渲染器失效。

#### 方法

```go
func (v *Video) Bind(ui *UI) error
```

Bind 将状态更新连接到由 AddTree 或 Replace 复制的部件记录。替换树后需再次调用。验证失败时，现有绑定保持不变。

```go
func (v *Video) Err() error
```

```go
func (v *Video) Load(source string) error
```

Load 会替换源并清除保留的画面。播放开始时处于暂停状态；调用方可以通过控件或播放器显式调用 Play。

```go
func (v *Video) Mount(ui *UI, root *Widget) error
```

Mount 通过一次操作添加并绑定组件。root 提供组件的 ID、父级和布局；组件使用纵向 Flex 布局。验证失败时，UI、root 定义和先前的绑定均保持不变。

```go
func (v *Video) State() media.State
```

```go
func (v *Video) Widgets(id, parent string) []*Widget
```

Widgets 返回一棵可挂载的视频树。在调用 AddTree 之前设置根节点的位置和大小，然后调用 Bind，以便播放状态更新已挂载的副本。常规使用时，Mount 会合并这些步骤。一个 Video 拥有一棵控件树；其他视图需要另一个 Video。控件采用标准的焦点、键盘、工具提示和滑块行为。

要在终端中阅读此 API，请使用以上任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVideo`。
