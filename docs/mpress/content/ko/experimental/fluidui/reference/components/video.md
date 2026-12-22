---
title: "동영상"
description: "비디오는 플랫폼의 미디어 프레임워크를 통해 파일, 스트림 또는 YouTube 주소를 재생하며, 재생, 타임라인, 시간 및 소리 컨트롤 아래에서 창의 나머지 부분과 함께 해당 프레임을 GPU로 렌더링합니다. 내장 플레이어는 macOS와 Linux용이며, Linux에서는 GStreamer가 필요합니다. Windows와 iOS에는 내장 플레이어가 없습니다. YouTube 주소를 사용하려면 yt-dlp가 필요합니다. 전체 화면 버튼은 기본 컨트롤에 포함되지 않으며, 작동하려면 Fullscreen 콜백이 필요합니다."
slug: "experimental/fluidui/reference/components/video"
sourcePath: "experimental/fluidui/reference/components/video.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/video-dark.webp?theme=dark" alt="Casi의 뮤직비디오 Lion이 재생 중이며, 그 아래에 일시 정지, 타임라인, 시간, 음소거, 볼륨 및 전체 화면 컨트롤이 한 줄로 표시되어 있음" width="828" height="505">
<img src="/assets/fluidui/reference/video-light.webp?theme=light" alt="Casi의 뮤직비디오 Lion이 재생 중이며, 그 아래에 일시 정지, 타임라인, 시간, 음소거, 볼륨 및 전체 화면 컨트롤이 한 줄로 표시되어 있음" width="828" height="505">
</figure>

## 예제

위 그림을 그리는 데 사용한 코드입니다. 이 코드는 ID가 `parent`인 위젯 아래의 `*fluidui.UI`에 컴포넌트를 추가합니다.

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

Video는 교체 가능한 네이티브 플레이어 주위에 일반 위젯을 구성합니다. 모든 메서드는 UI/렌더링 고루틴에서 실행됩니다. NewVideo는 성공한 경우에만 플레이어 소유권을 이전하며, Close는 플레이어와 프레젠터를 모두 해제합니다. UI 틱마다 Update를 호출하고 그 반환값을 사용하여 요청 시 렌더링하는 렌더러를 무효화하세요.

#### 메서드

```go
func (v *Video) Bind(ui *UI) error
```

Bind는 상태 업데이트를 AddTree 또는 Replace가 복사한 위젯 레코드에 연결합니다. 트리를 교체한 후 다시 호출하세요. 유효성 검사에 실패해도 기존 바인딩은 그대로 유지됩니다.

```go
func (v *Video) Err() error
```

```go
func (v *Video) Load(source string) error
```

Load는 소스를 교체하고 유지 중인 이미지를 지웁니다. 재생은 일시 정지 상태로 시작되며, 호출자는 컨트롤이나 플레이어를 통해 명시적으로 Play를 호출할 수 있습니다.

```go
func (v *Video) Mount(ui *UI, root *Widget) error
```

Mount는 한 번의 작업으로 컴포넌트를 추가하고 바인딩합니다. root는 ID, 부모 및 레이아웃을 제공하며, 컴포넌트는 열 방향 flex 레이아웃을 사용합니다. 유효성 검사에 실패하면 UI, root 정의 및 이전 바인딩은 변경되지 않습니다.

```go
func (v *Video) State() media.State
```

```go
func (v *Video) Widgets(id, parent string) []*Widget
```

Widgets는 마운트할 수 있는 하나의 동영상 트리를 반환합니다. AddTree를 호출하기 전에 루트의 위치와 크기를 지정한 다음, 재생 상태 업데이트가 마운트된 복사본에 반영되도록 Bind를 호출하세요. 일반적인 사용에서는 Mount가 이 단계들을 결합합니다. 하나의 Video는 하나의 컨트롤 트리를 소유하므로, 다른 뷰에는 별도의 Video가 필요합니다. 컨트롤은 표준 포커스, 키보드, 툴팁 및 슬라이더 동작을 사용합니다.

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVideo`을 실행하세요.
