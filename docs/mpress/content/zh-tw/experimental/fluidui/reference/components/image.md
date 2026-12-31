---
title: "圖片"
description: "影像會顯示點陣圖或 SVG；內容可來自記憶體，也可在背景中從路徑或 data:image URL 載入。預設只能載入工作目錄下的檔案，且不會下載任何內容；可透過 UI.SetImageLoader 變更此行為。SVG 無論大小皆以向量方式繪製，顯示時會播放其 CSS 動畫，設為重複的動畫會循環播放。Fit 決定影像如何填滿其方框，Radius 則將邊角設為圓角。"
slug: "experimental/fluidui/reference/components/image"
sourcePath: "experimental/fluidui/reference/components/image.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/image-dark.webp?theme=dark" alt="一張藍色、紫色與藍綠色的漸層圖片以圓角繪製兩次，一次呈現為寬版 16:9 矩形，另一次呈現為正方形，兩者皆經裁切以填滿區域；旁邊則是一個 SVG，其中紫色圓形內有白色勾號" width="722" height="244">
<img src="/assets/fluidui/reference/image-light.webp?theme=light" alt="一張藍色、紫色與藍綠色的漸層圖片以圓角繪製兩次，一次呈現為寬版 16:9 矩形，另一次呈現為正方形，兩者皆經裁切以填滿區域；旁邊則是一個 SVG，其中紫色圓形內有白色勾號" width="722" height="244">
</figure>

## 範例

以下是繪製上方圖片的程式碼。它會傳回 `Element`，您可以將其放在視窗樹中任何接受此類型的位置。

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

NewImage 會顯示圖片：點陣圖或 SVG；SVG 會以向量方式繪製並播放其 CSS 動畫。請提供 Image，或提供 Source 以在背景中載入圖片，並使用其 flex 樣式設定大小；Fit 決定圖片如何填滿該方框。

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

ImageProps 指定影像顯示的內容。SVG（請參閱 DecodeSVG，或使用以 .svg 結尾的 Source 或 data:image/svg+xml URL）無論大小皆以向量方式繪製，並從首次顯示時開始播放其 CSS 動畫；每個動畫會依各自的設定次數播放，而啟用減少動態效果時，則顯示動畫結束時的狀態。其中的 currentColor 是佈景主題的前景色。

### ImageFit

```go
type ImageFit string
```

ImageFit 遵循 CSS object-fit，並使用置中的 object-position。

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

DecodeBitmap 支援 PNG、JPEG、GIF（第一個影格）與 SVG（請參閱 DecodeSVG），也支援應用程式使用 image.RegisterFormat 註冊的格式。

### DecodeSVG

```go
func DecodeSVG(data []byte) (*Bitmap, error)
```

DecodeSVG 會將 SVG 讀入點陣圖；此點陣圖無論尺寸為何，皆會以向量形式繪製，並在圖片顯示它時播放其 CSS 動畫。其 Size 是 SVG 的寬度與高度，若未指定則為其 viewBox 的寬度與高度。其 Pixels 是以該尺寸呈現的最終圖片。

### Bitmap

```go
type Bitmap struct {
	// contains filtered or unexported fields
}
```

Bitmap 是已解碼像素的不可變副本。可在小工具與轉譯器之間共用；它不擁有任何原生資源，也不需要呼叫 Close。

#### 方法

```go
func (b *Bitmap) Pixels() *image.RGBA
```

Pixels 是點陣圖的已解碼影像，供繪圖後端使用。它會被共用，因此不得變更。

```go
func (b *Bitmap) Size() (width, height int)
```


若要在終端機中閱讀此 API，請執行 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewImage`，並使用上方任一名稱。
