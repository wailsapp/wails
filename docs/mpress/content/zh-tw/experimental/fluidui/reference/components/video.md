---
title: "影片"
description: "影片會透過平台的媒體框架播放檔案、串流或 YouTube 位址，並與視窗的其他內容一起由 GPU 繪製畫面格；播放、時間軸、時間與音效則由控制項操作。內建播放器適用於 macOS 和 Linux，其中 Linux 需要 GStreamer；Windows 與 iOS 並未提供。YouTube 位址需要 yt-dlp。全螢幕按鈕不在預設控制項之列，且需要 Fullscreen 回呼函式才能運作。"
slug: "experimental/fluidui/reference/components/video"
sourcePath: "experimental/fluidui/reference/components/video.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/video-dark.webp?theme=dark" alt="正在播放 Casi 的音樂錄影帶《Lion》，下方有一列控制項：暫停、時間軸、時間、靜音、音量及全螢幕" width="828" height="505">
<img src="/assets/fluidui/reference/video-light.webp?theme=light" alt="正在播放 Casi 的音樂錄影帶《Lion》，下方有一列控制項：暫停、時間軸、時間、靜音、音量及全螢幕" width="828" height="505">
</figure>

## 範例

這是繪製上圖的程式碼。它會將元件新增至`*fluidui.UI`，並置於 ID 為`parent`的介面元件下方。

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

Video 將一般介面元件組合在可替換的原生播放器周圍。所有方法都在 UI／算繪 goroutine 上執行。NewVideo 只有在成功時才會移交播放器的擁有權；Close 會同時釋放播放器和呈現器。每個 UI 更新週期都應呼叫 Update，並使用其傳回值使隨選算繪器失效。

#### 方法

```go
func (v *Video) Bind(ui *UI) error
```

Bind 會將狀態更新連結至由 AddTree 或 Replace 複製的介面元件記錄。替換樹狀結構後，請再次呼叫。驗證不通過時，現有繫結會保持不變。

```go
func (v *Video) Err() error
```

```go
func (v *Video) Load(source string) error
```

Load 會替換來源並清除保留的畫面。開始時播放處於暫停狀態；呼叫端可透過控制項或播放器明確呼叫 Play。

```go
func (v *Video) Mount(ui *UI, root *Widget) error
```

Mount 會在單一操作中新增並繫結元件。root 提供其 ID、父項目及版面配置；元件使用欄式 Flex 版面配置。驗證失敗時，UI、root 定義及先前的繫結均保持不變。

```go
func (v *Video) State() media.State
```

```go
func (v *Video) Widgets(id, parent string) []*Widget
```

Widgets 會傳回一個可掛載的影片樹狀結構。在呼叫 AddTree 前先設定根節點的位置／大小，接著呼叫 Bind，讓播放狀態更新已掛載的副本。一般使用情境可透過 Mount 合併這些步驟。一個 Video 擁有一個控制項樹狀結構；其他檢視需要另一個 Video。控制項採用標準的焦點、鍵盤、工具提示及滑桿行為。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVideo`，並使用上述任一名稱。
