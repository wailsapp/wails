---
title: "Video"
description: "Ein Video gibt über das Medienframework der Plattform eine Datei, einen Stream oder eine YouTube-Adresse wieder und rendert die Einzelbilder zusammen mit dem übrigen Fenster auf der GPU. Steuerelemente ermöglichen die Wiedergabe sowie die Bedienung von Zeitleiste, Zeit und Ton. Der integrierte Player ist für macOS und Linux verfügbar, wobei er unter Linux GStreamer benötigt; für Windows oder iOS ist keiner vorhanden. Eine YouTube-Adresse erfordert yt-dlp. Die Vollbildschaltfläche gehört nicht zu den standardmäßigen Steuerelementen und benötigt einen Fullscreen-Callback, damit sie funktioniert."
slug: "experimental/fluidui/reference/components/video"
sourcePath: "experimental/fluidui/reference/components/video.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/video-dark.webp?theme=dark" alt="Das Musikvideo „Lion“ von Casi wird wiedergegeben; darunter befindet sich eine Reihe von Bedienelementen: Pause, Zeitleiste, Zeit, Stummschaltung, Lautstärke und Vollbildmodus" width="828" height="505">
<img src="/assets/fluidui/reference/video-light.webp?theme=light" alt="Das Musikvideo „Lion“ von Casi wird wiedergegeben; darunter befindet sich eine Reihe von Bedienelementen: Pause, Zeitleiste, Zeit, Stummschaltung, Lautstärke und Vollbildmodus" width="828" height="505">
</figure>

## Beispiel

Dies ist der Code, der die obige Darstellung erzeugt hat. Er fügt die Komponente einem `*fluidui.UI` unterhalb des Widgets mit der ID `parent` hinzu.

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

Video setzt gewöhnliche Widgets um einen austauschbaren nativen Player herum zusammen. Alle Methoden werden in der UI-/Render-Goroutine ausgeführt. NewVideo überträgt die Eigentümerschaft am Player nur bei Erfolg; Close gibt sowohl den Player als auch den Presenter frei. Rufen Sie Update bei jedem UI-Tick auf und verwenden Sie dessen Rückgabewert, um einen bedarfsgesteuerten Renderer zu invalidieren.

#### Methoden

```go
func (v *Video) Bind(ui *UI) error
```

Bind verknüpft Zustandsaktualisierungen mit den von AddTree oder Replace kopierten Widget-Datensätzen. Rufen Sie Bind nach dem Ersetzen des Baums erneut auf. Bei einem Validierungsfehler bleibt eine vorhandene Bindung intakt.

```go
func (v *Video) Err() error
```

```go
func (v *Video) Load(source string) error
```

Load ersetzt die Quelle und verwirft das beibehaltene Bild. Die Wiedergabe startet pausiert; Aufrufer können sie über die Bedienelemente oder den Player explizit mit Play starten.

```go
func (v *Video) Mount(ui *UI, root *Widget) error
```

Mount fügt die Komponente in einem einzigen Vorgang hinzu und bindet sie. root stellt ihre ID, ihr übergeordnetes Element und ihr Layout bereit; die Komponente verwendet ein Flex-Spaltenlayout. Bei einem Validierungsfehler bleiben die UI, die root-Definition und die vorherige Bindung unverändert.

```go
func (v *Video) State() media.State
```

```go
func (v *Video) Widgets(id, parent string) []*Widget
```

Widgets gibt einen einhängbaren Videobaum zurück. Legen Sie Position und Größe des Wurzelelements vor AddTree fest und rufen Sie anschließend Bind auf, damit Aktualisierungen der Wiedergabe auf die eingehängten Kopien übertragen werden. Mount fasst diese Schritte für die gewöhnliche Verwendung zusammen. Ein Video besitzt genau einen Steuerungsbaum; weitere Ansichten benötigen jeweils ein weiteres Video. Die Bedienelemente verwenden das Standardverhalten für Fokus, Tastatur, Tooltips und Schieberegler.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVideo` mit einem beliebigen der oben genannten Namen aus.
