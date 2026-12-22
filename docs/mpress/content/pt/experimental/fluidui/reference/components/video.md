---
title: "Vídeo"
description: "Um vídeo reproduz um arquivo, um fluxo ou um endereço do YouTube por meio do framework de mídia da plataforma e renderiza os quadros na GPU com o restante da janela, com controles de reprodução, linha do tempo, tempo e som. O player integrado está disponível para macOS e Linux — onde requer o GStreamer —, mas não para Windows nem iOS. Um endereço do YouTube requer o yt-dlp. O botão de tela cheia não faz parte dos controles padrão e requer um callback Fullscreen para funcionar."
slug: "experimental/fluidui/reference/components/video"
sourcePath: "experimental/fluidui/reference/components/video.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/video-dark.webp?theme=dark" alt="O videoclipe Lion, de Casi, em reprodução, com uma fileira de controles abaixo: pausar, linha do tempo, tempo, silenciar, volume e tela cheia" width="828" height="505">
<img src="/assets/fluidui/reference/video-light.webp?theme=light" alt="O videoclipe Lion, de Casi, em reprodução, com uma fileira de controles abaixo: pausar, linha do tempo, tempo, silenciar, volume e tela cheia" width="828" height="505">
</figure>

## Exemplo

Este é o código que renderizou a imagem acima. Ele adiciona o componente a um `*fluidui.UI`, abaixo do widget cujo ID é `parent`.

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

Video combina widgets comuns em torno de um player nativo substituível. Todos os métodos são executados na goroutine de interface/renderização. NewVideo transfere a propriedade do player somente em caso de sucesso; Close libera tanto o player quanto o apresentador. Chame Update a cada ciclo da interface e use seu valor de retorno para invalidar um renderizador sob demanda.

#### Métodos

```go
func (v *Video) Bind(ui *UI) error
```

Bind conecta as atualizações de estado aos registros de widgets copiados por AddTree ou Replace. Chame-o novamente após substituir a árvore. A validação mantém intacta uma associação existente.

```go
func (v *Video) Err() error
```

```go
func (v *Video) Load(source string) error
```

Load substitui a fonte e limpa a imagem retida. A reprodução começa pausada; os chamadores podem iniciá-la explicitamente com Play por meio dos controles ou do player.

```go
func (v *Video) Mount(ui *UI, root *Widget) error
```

Mount adiciona e associa o componente em uma única operação. root fornece seu ID, pai e layout; o componente usa um layout flexível em coluna. Se a validação falhar, a interface, a definição de root e a associação anterior permanecerão inalteradas.

```go
func (v *Video) State() media.State
```

```go
func (v *Video) Widgets(id, parent string) []*Widget
```

Widgets retorna uma árvore de vídeo que pode ser montada. Posicione e dimensione o elemento raiz antes de AddTree e, em seguida, chame Bind para que a reprodução atualize as cópias montadas. Mount combina essas etapas para o uso comum. Um Video possui uma única árvore de controles; outras exibições precisam de outro Video. Os controles usam os comportamentos padrão de foco, teclado, dica de ferramenta e controle deslizante.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVideo` com qualquer um dos nomes acima.
