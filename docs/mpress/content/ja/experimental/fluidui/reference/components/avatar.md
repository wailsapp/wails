---
title: "アバター"
description: "アバターは、人またはアカウントを表す円形の画像です。画像がある場合はその画像を表示し、画像の読み込みが完了するまで、または画像を表示できない場合は、通常はイニシャルである代替表示を使用します。"
slug: "experimental/fluidui/reference/components/avatar"
sourcePath: "experimental/fluidui/reference/components/avatar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/avatar-dark.webp?theme=dark" alt="MK、AL、JRのイニシャルを表示した、徐々に大きくなる3つの円形アバター" width="233" height="71">
<img src="/assets/fluidui/reference/avatar-light.webp?theme=light" alt="MK、AL、JRのイニシャルを表示した、徐々に大きくなる3つの円形アバター" width="233" height="71">
</figure>

## 例

上の画像を描画したコードを次に示します。このコードは`Element`を返します。これは、ウィンドウのツリーで受け付けられる任意の場所に配置できます。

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

ImageFitは、object-positionを中央に設定したCSSのobject-fitに準拠します。

```go
const (
	ImageFill      ImageFit = "fill"
	ImageContain   ImageFit = "contain"
	ImageCover     ImageFit = "cover"
	ImageNone      ImageFit = "none"
	ImageScaleDown ImageFit = "scale-down"
)
```

ターミナルでこのAPIを参照するには、上記のいずれかの名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAvatar`を実行します。
