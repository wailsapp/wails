---
title: "Аватар"
description: "Аватар — это круглое изображение, представляющее человека или учётную запись. Если изображение задано, отображается оно, а до его загрузки или при невозможности его отобразить показывается замена — обычно инициалы."
slug: "experimental/fluidui/reference/components/avatar"
sourcePath: "experimental/fluidui/reference/components/avatar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/avatar-dark.webp?theme=dark" alt="Три круглых аватара увеличивающегося размера с инициалами MK, AL и JR" width="233" height="71">
<img src="/assets/fluidui/reference/avatar-light.webp?theme=light" alt="Три круглых аватара увеличивающегося размера с инициалами MK, AL и JR" width="233" height="71">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить
в любое место дерева окна, где принимается такой объект.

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

ImageFit соответствует CSS-свойству object-fit при центрированном значении object-position.

```go
const (
	ImageFill      ImageFit = "fill"
	ImageContain   ImageFit = "contain"
	ImageCover     ImageFit = "cover"
	ImageNone      ImageFit = "none"
	ImageScaleDown ImageFit = "scale-down"
)
```

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAvatar`, указав любое из приведённых выше имён.
