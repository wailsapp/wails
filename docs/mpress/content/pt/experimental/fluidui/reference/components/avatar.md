---
title: "Avatar"
description: "Um avatar é uma imagem redonda que representa uma pessoa ou uma conta. Ele exibe a imagem quando há uma e, até que ela seja carregada ou quando não puder ser exibida, mostra uma alternativa, geralmente as iniciais."
slug: "experimental/fluidui/reference/components/avatar"
sourcePath: "experimental/fluidui/reference/components/avatar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/avatar-dark.webp?theme=dark" alt="Três avatares redondos de tamanhos crescentes mostrando as iniciais MK, AL e JR" width="233" height="71">
<img src="/assets/fluidui/reference/avatar-light.webp?theme=light" alt="Três avatares redondos de tamanhos crescentes mostrando as iniciais MK, AL e JR" width="233" height="71">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite esse elemento.

```go
func avatarExample() fluidui.Element {
	// Without a picture an avatar shows its fallback, usually initials.
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewAvatar(fluidui.AvatarProps{Fallback: "MK"}).WithWidth(fluidui.Px(32)).WithHeight(fluidui.Px(32)),
		fluidui.NewAvatar(fluidui.AvatarProps{Fallback: "AL"}).WithWidth(fluidui.Px(40)).WithHeight(fluidui.Px(40)),
		fluidui.NewAvatar(fluidui.AvatarProps{Fallback: "JR"}).WithWidth(fluidui.Px(56)).WithHeight(fluidui.Px(56)))
}
```

## API

### NewAvatar

```go
func NewAvatar(props AvatarProps) Element
```

### AvatarProps

```go
type AvatarProps struct {
	Fallback string
	Image    *Bitmap
	// Source names a picture to load, as Widget.ImageSource does. The fallback shows
	// until it has loaded, and if it cannot.
	Source string
	Fit    ImageFit
}
```

### ImageFit

```go
type ImageFit string
```

ImageFit segue a propriedade object-fit do CSS, com object-position centralizado.

```go
const (
	ImageFill      ImageFit = "fill"
	ImageContain   ImageFit = "contain"
	ImageCover     ImageFit = "cover"
	ImageNone      ImageFit = "none"
	ImageScaleDown ImageFit = "scale-down"
)
```

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAvatar` com qualquer um dos nomes acima.
