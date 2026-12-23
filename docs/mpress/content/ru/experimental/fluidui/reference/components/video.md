---
title: "Видео"
description: "Видео воспроизводит файл, поток или контент по адресу YouTube через мультимедийный фреймворк платформы и отрисовывает кадры на GPU вместе с остальной частью окна; доступны элементы управления воспроизведением, временной шкалой, временем и звуком. Встроенный проигрыватель предназначен для macOS и Linux, где ему требуется GStreamer; в Windows и iOS он отсутствует. Для адреса YouTube требуется yt-dlp. Кнопка полноэкранного режима не входит в набор элементов управления по умолчанию, и для её работы требуется функция обратного вызова Fullscreen."
slug: "experimental/fluidui/reference/components/video"
sourcePath: "experimental/fluidui/reference/components/video.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/video-dark.webp?theme=dark" alt="Воспроизводится музыкальный клип Lion исполнителя Casi; под ним расположен ряд элементов управления: пауза, шкала времени, время, отключение звука, громкость и полноэкранный режим" width="828" height="505">
<img src="/assets/fluidui/reference/video-light.webp?theme=light" alt="Воспроизводится музыкальный клип Lion исполнителя Casi; под ним расположен ряд элементов управления: пауза, шкала времени, время, отключение звука, громкость и полноэкранный режим" width="828" height="505">
</figure>

## Пример

Это код, который сформировал изображение выше. Он добавляет компонент в `*fluidui.UI` под виджетом с идентификатором `parent`.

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

Video размещает обычные виджеты вокруг заменяемого нативного проигрывателя. Все методы выполняются в горутине пользовательского интерфейса и отрисовки. NewVideo передаёт владение проигрывателем только в случае успеха; Close освобождает и проигрыватель, и презентер. Вызывайте Update на каждом такте пользовательского интерфейса и используйте возвращаемое значение, чтобы пометить рендерер по требованию как требующий перерисовки.

#### Методы

```go
func (v *Video) Bind(ui *UI) error
```

Bind связывает обновления состояния с записями виджетов, скопированными методом AddTree или Replace. После замены дерева вызовите Bind снова. При ошибке проверки существующая привязка сохраняется.

```go
func (v *Video) Err() error
```

```go
func (v *Video) Load(source string) error
```

Load заменяет источник и очищает сохранённое изображение. Изначально воспроизведение приостановлено; вызывающий код может явно запустить его методом Play через элементы управления или проигрыватель.

```go
func (v *Video) Mount(ui *UI, root *Widget) error
```

Mount добавляет и привязывает компонент за одну операцию. root задаёт его идентификатор, родительский элемент и компоновку; компонент использует колоночную flex-компоновку. При ошибке проверки пользовательский интерфейс, определение root и предыдущая привязка остаются без изменений.

```go
func (v *Video) State() media.State
```

```go
func (v *Video) Widgets(id, parent string) []*Widget
```

Widgets возвращает одно готовое к монтированию дерево видео. До вызова AddTree задайте положение и размер корневого элемента, затем вызовите Bind, чтобы при воспроизведении обновлялись смонтированные копии. Для обычного использования Mount объединяет эти шаги. Экземпляру Video принадлежит одно дерево элементов управления; для других представлений требуется отдельный экземпляр Video. Элементы управления используют стандартное поведение фокуса, клавиатуры, всплывающих подсказок и ползунков.

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVideo`, указав любое из приведённых выше имён.
