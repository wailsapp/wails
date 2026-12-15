---
title: "Avatar"
description: "An avatar is a round picture that stands for a person or an account. It shows the picture when it has one, and its fallback, usually initials, until the picture loads or when it cannot."
slug: "experimental/fluidui/reference/components/avatar"
sourcePath: "experimental/fluidui/reference/components/avatar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/avatar-dark.webp?theme=dark" alt="Three round avatars of growing size showing the initials MK, AL and JR" width="233" height="71">
<img src="/assets/fluidui/reference/avatar-light.webp?theme=light" alt="Three round avatars of growing size showing the initials MK, AL and JR" width="233" height="71">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func avatarExample() fluidui.Element {
	// Without a picture an avatar shows its fallback, usually initials.
	return fluidui.NewFlex("avatar-example", fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewAvatar("small", fluidui.AvatarProps{Fallback: "MK"}).WithWidth(fluidui.Px(32)).WithHeight(fluidui.Px(32)),
		fluidui.NewAvatar("medium", fluidui.AvatarProps{Fallback: "AL"}).WithWidth(fluidui.Px(40)).WithHeight(fluidui.Px(40)),
		fluidui.NewAvatar("large", fluidui.AvatarProps{Fallback: "JR"}).WithWidth(fluidui.Px(56)).WithHeight(fluidui.Px(56)))
}
```

## API

### NewAvatar

```go
func NewAvatar(id string, props AvatarProps) Element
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

ImageFit follows CSS object-fit with centered object-position.

```go
const (
	ImageFill      ImageFit = "fill"
	ImageContain   ImageFit = "contain"
	ImageCover     ImageFit = "cover"
	ImageNone      ImageFit = "none"
	ImageScaleDown ImageFit = "scale-down"
)
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAvatar`, with any name above.
