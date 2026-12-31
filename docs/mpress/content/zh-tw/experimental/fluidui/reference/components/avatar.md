---
title: "頭像"
description: "頭像是代表個人或帳號的圓形圖片。有圖片時會顯示該圖片；在圖片載入完成前或無法載入時，則顯示備用內容，通常是姓名縮寫。"
slug: "experimental/fluidui/reference/components/avatar"
sourcePath: "experimental/fluidui/reference/components/avatar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/avatar-dark.webp?theme=dark" alt="三個尺寸依序增大的圓形頭像，分別顯示姓名縮寫 MK、AL 和 JR" width="233" height="71">
<img src="/assets/fluidui/reference/avatar-light.webp?theme=light" alt="三個尺寸依序增大的圓形頭像，分別顯示姓名縮寫 MK、AL 和 JR" width="233" height="71">
</figure>

## 範例

以下是繪製上方圖片的程式碼。它會傳回`Element`，你可以將其放在視窗樹狀結構中任何接受此物件的位置。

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

ImageFit 採用 CSS object-fit 的行為，並將 object-position 設為置中。

```go
const (
	ImageFill      ImageFit = "fill"
	ImageContain   ImageFit = "contain"
	ImageCover     ImageFit = "cover"
	ImageNone      ImageFit = "none"
	ImageScaleDown ImageFit = "scale-down"
)
```

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAvatar`。
