---
title: "動画"
description: "動画は、プラットフォームのメディアフレームワークを介してファイル、ストリーム、または YouTube アドレスを再生し、再生、タイムライン、時間、音声の各コントロールの下で、ウィンドウの他の部分とともに GPU 上にフレームを描画します。組み込みプレーヤーは macOS と Linux 向けで、Linux では GStreamer が必要です。Windows と iOS には組み込みプレーヤーはありません。YouTube アドレスには yt-dlp が必要です。全画面表示ボタンはデフォルトのコントロールには含まれておらず、動作させるには Fullscreen コールバックが必要です。"
slug: "experimental/fluidui/reference/components/video"
sourcePath: "experimental/fluidui/reference/components/video.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/video-dark.webp?theme=dark" alt="Casi のミュージックビデオ「Lion」の再生画面。その下に、一時停止、タイムライン、時刻、ミュート、音量、全画面表示のコントロールが横一列に並んでいる" width="828" height="505">
<img src="/assets/fluidui/reference/video-light.webp?theme=light" alt="Casi のミュージックビデオ「Lion」の再生画面。その下に、一時停止、タイムライン、時刻、ミュート、音量、全画面表示のコントロールが横一列に並んでいる" width="828" height="505">
</figure>

## 例

これは、上の画像を描画したコードです。ID が `parent` のウィジェットの下にある `*fluidui.UI` に、コンポーネントを追加します。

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

Video は、交換可能なネイティブプレーヤーの周囲に通常のウィジェットを構成します。すべてのメソッドは UI／レンダリング goroutine 上で実行されます。NewVideo がプレーヤーの所有権を移譲するのは、成功した場合だけです。Close はプレーヤーとプレゼンターの両方を解放します。UI の各 tick で Update を呼び出し、その戻り値を使用してオンデマンドレンダラーを無効化してください。

#### メソッド

```go
func (v *Video) Bind(ui *UI) error
```

Bind は、状態の更新を AddTree または Replace によってコピーされたウィジェットレコードに接続します。ツリーを置き換えた後は、再度呼び出してください。検証に失敗しても、既存のバインディングは維持されます。

```go
func (v *Video) Err() error
```

```go
func (v *Video) Load(source string) error
```

Load はソースを置き換え、保持されている画像を消去します。再生は一時停止状態で開始されます。呼び出し元は、コントロールまたはプレーヤーを介して明示的に Play を実行できます。

```go
func (v *Video) Mount(ui *UI, root *Widget) error
```

Mount は、1 回の操作でコンポーネントを追加してバインドします。root は、その ID、親、およびレイアウトを提供します。コンポーネントは列方向の Flex レイアウトを使用します。検証に失敗した場合、UI、root の定義、および以前のバインディングは変更されません。

```go
func (v *Video) State() media.State
```

```go
func (v *Video) Widgets(id, parent string) []*Widget
```

Widgets は、マウント可能な動画ツリーを 1 つ返します。AddTree の前に root の位置とサイズを設定し、その後 Bind を呼び出して、再生状態の更新がマウント済みのコピーに反映されるようにしてください。通常の用途では、Mount がこれらの手順をまとめて実行します。1 つの Video が所有するコントロールツリーは 1 つです。ほかのビューには別の Video が必要です。コントロールでは、標準のフォーカス、キーボード、ツールチップ、およびスライダーの動作を使用します。

ターミナルでこの API を参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVideo` を実行します。
