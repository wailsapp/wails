---
title: "图像"
description: "图像可显示位图或 SVG；其内容可以来自内存，也可以在后台从路径或 data:image URL 加载。默认情况下，只能加载工作目录下的文件，并且不会下载任何内容；UI.SetImageLoader 可更改此行为。SVG 会以矢量方式按任意尺寸绘制，并在显示时播放其 CSS 动画，其中设为重复的动画会循环播放。Fit 用于选择图像如何填充其容器，Radius 用于将边角设为圆角。"
slug: "experimental/fluidui/reference/components/image"
sourcePath: "experimental/fluidui/reference/components/image.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/image-dark.webp?theme=dark" alt="一幅蓝色、紫色和青绿色的渐变图片以圆角形式绘制两次，一次为宽幅 16:9 矩形，一次为正方形，两者均经过裁剪以填满区域；旁边是一个 SVG，其中紫色圆圈内有一个白色对勾" width="722" height="244">
<img src="/assets/fluidui/reference/image-light.webp?theme=light" alt="一幅蓝色、紫色和青绿色的渐变图片以圆角形式绘制两次，一次为宽幅 16:9 矩形，一次为正方形，两者均经过裁剪以填满区域；旁边是一个 SVG，其中紫色圆圈内有一个白色对勾" width="722" height="244">
</figure>

## 示例

以下是绘制上图的代码。它返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

```go
func imageExample() fluidui.Element {
	// Any image.Image becomes a Bitmap. fluidui.LoadBitmap reads one from a file, and
	// ImageProps.Source loads one in the background by path or data:image URL.
	canvas := image.NewRGBA(image.Rect(0, 0, 320, 180))
	for y := range 180 {
		for x := range 320 {
			canvas.Set(x, y, color.NRGBA{R: uint8(40 + x/3), G: uint8(90 + y/2), B: 200, A: 255})
		}
	}
	photo, _ := fluidui.NewBitmap(canvas)
	// An SVG draws as a vector, so it stays sharp at any size.
	tick, _ := fluidui.DecodeSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 48 48">
		<circle cx="24" cy="24" r="22" fill="#6d4aff"/>
		<path d="M14 25l7 7 13-15" fill="none" stroke="#fff" stroke-width="4"/>
	</svg>`))
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 16, AlignItems: fluidui.AlignCenter},
		fluidui.NewImage(fluidui.ImageProps{Image: photo, Fit: fluidui.ImageCover, Radius: 12}).
			WithWidth(fluidui.Px(240)).WithHeight(fluidui.Px(135)),
		fluidui.NewImage(fluidui.ImageProps{Image: photo, Fit: fluidui.ImageCover, Radius: 12}).
			WithWidth(fluidui.Px(135)).WithHeight(fluidui.Px(135)),
		fluidui.NewImage(fluidui.ImageProps{Image: tick, Fit: fluidui.ImageContain}).
			WithWidth(fluidui.Px(72)).WithHeight(fluidui.Px(72)))
}
```

## API

### NewImage

```go
func NewImage(props ImageProps) Element
```

NewImage 用于显示图片：可以是位图，也可以是以矢量方式绘制并播放 CSS 动画的 SVG。通过 Image 提供图片，或通过 Source 在后台加载图片，并使用其 flex 样式设置尺寸；Fit 用于选择图片如何填充该容器。

### ImageProps

```go
type ImageProps struct {
	Image *Bitmap
	// Source names a picture to load, off the UI thread, as Widget.ImageSource does.
	// Image shows until it has loaded, and a placeholder if there is none.
	Source string
	Fit    ImageFit
	Radius float64
}
```

ImageProps 用于指定图像显示的内容。SVG（参见 DecodeSVG，或使用以 .svg 结尾的 Source 或 data:image/svg+xml URL）会以矢量方式按任意尺寸绘制，并从首次显示时开始播放其 CSS 动画；每个动画按各自指定的次数播放，启用减少动态效果时则显示动画结束时的状态。其中的 currentColor 是主题的前景色。

### ImageFit

```go
type ImageFit string
```

ImageFit 遵循 CSS object-fit，并使用居中的 object-position。

```go
const (
	ImageFill      ImageFit = "fill"
	ImageContain   ImageFit = "contain"
	ImageCover     ImageFit = "cover"
	ImageNone      ImageFit = "none"
	ImageScaleDown ImageFit = "scale-down"
)
```

### NewBitmap

```go
func NewBitmap(source image.Image) (*Bitmap, error)
```

### LoadBitmap

```go
func LoadBitmap(path string) (*Bitmap, error)
```

### DecodeBitmap

```go
func DecodeBitmap(reader io.Reader) (*Bitmap, error)
```

DecodeBitmap 支持 PNG、JPEG、GIF（第一帧）和 SVG（参见 DecodeSVG），还支持应用程序通过 image.RegisterFormat 注册的格式。

### DecodeSVG

```go
func DecodeSVG(data []byte) (*Bitmap, error)
```

DecodeSVG 将 SVG 读取为位图；该位图能以矢量形式按任意尺寸绘制，并在图像显示它时播放其 CSS 动画。它的 Size 是 SVG 的宽度和高度，若未指定则为其 viewBox 的宽度和高度。它的 Pixels 是按该尺寸完成渲染后的图像。

### Bitmap

```go
type Bitmap struct {
	// contains filtered or unexported fields
}
```

Bitmap 是已解码像素的不可变副本。可在多个小部件和渲染器之间共享；它不拥有任何原生资源，也不需要调用 Close。

#### 方法

```go
func (b *Bitmap) Pixels() *image.RGBA
```

Pixels 是位图的已解码图像，供绘图后端使用。它是共享的，不得修改。

```go
func (b *Bitmap) Size() (width, height int)
```


要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewImage`，并使用上面的任意名称。
