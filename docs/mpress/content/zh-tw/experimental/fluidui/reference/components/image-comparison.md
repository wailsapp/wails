---
title: "影像比較"
description: "影像比較會將兩張相同尺寸的影像疊放，使用者可拖曳分隔線以顯示其中一張。適合用於比較前後影像，也可使用方向鍵操作分隔線。"
slug: "experimental/fluidui/reference/components/image-comparison"
sourcePath: "experimental/fluidui/reference/components/image-comparison.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/image-comparison-dark.webp?theme=dark" alt="同一幅風景繪製兩次，垂直分隔線左側採用冷色調，右側採用暖色調，角落分別標示「原始」和「調色後」，分隔線上有一個圓形控點" width="828" height="364">
<img src="/assets/fluidui/reference/image-comparison-light.webp?theme=light" alt="同一幅風景繪製兩次，垂直分隔線左側採用冷色調，右側採用暖色調，角落分別標示「原始」和「調色後」，分隔線上有一個圓形控點" width="828" height="364">
</figure>

## 範例

這是繪製上方圖片的程式碼。它會傳回一個`Element`，您可以將其放在視窗樹中任何可接受該項目的位置。

```go
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// sampleScene draws a sky, a sun and a hill, in cool or warm colours.
func sampleScene(warm bool) *fluidui.Bitmap {
	sky, sun, hill := color.NRGBA{R: 0x7f, G: 0x9c, B: 0xb8, A: 255}, color.NRGBA{R: 0xf6, G: 0xd8, B: 0xa8, A: 255}, color.NRGBA{R: 0x32, G: 0x4b, B: 0x64, A: 255}
	if warm {
		sky, sun, hill = color.NRGBA{R: 0xe1, G: 0x9a, B: 0x68, A: 255}, color.NRGBA{R: 0xff, G: 0xe4, B: 0xaa, A: 255}, color.NRGBA{R: 0x7c, G: 0x45, B: 0x40, A: 255}
	}
	img := image.NewNRGBA(image.Rect(0, 0, 320, 180))
	draw.Draw(img, img.Bounds(), image.NewUniform(sky), image.Point{}, draw.Src)
	for y := 0; y < 180; y++ {
		for x := 0; x < 320; x++ {
			dx, dy := x-238, y-48
			switch {
			case dx*dx+dy*dy < 23*23:
				img.SetNRGBA(x, y, sun)
			case y > 120+abs(x-96)/3:
				img.SetNRGBA(x, y, hill)
			}
		}
	}
	bitmap, err := fluidui.NewBitmap(img)
	if err != nil {
		panic(fmt.Sprint("sample scene: ", err))
	}
	return bitmap
}

func imageComparisonExample() fluidui.Element {
	// In an app, load photos with fluidui.LoadBitmap; here two drawings stand in for them.
	original, graded := sampleScene(false), sampleScene(true)
	return fluidui.NewImageComparison(fluidui.ImageComparisonProps{
		Label:    "Colour grade",
		Before:   fluidui.ImageComparisonImage{Bitmap: original, Label: "Original"},
		After:    fluidui.ImageComparisonImage{Bitmap: graded, Label: "Graded"},
		Position: 45,
		Height:   220,
	})
}
```

## API

### NewImageComparison

```go
func NewImageComparison(props ImageComparisonProps) Element
```

NewImageComparison 將兩個對齊的點陣圖檢視組合在由單一滑桿控制的分隔線後方。兩張影像都會裁切至相同的目標矩形，因此即使元件或影像的長寬比不同，兩者仍會保持對齊。任一側缺少影像、正在載入或載入失敗時，會完整顯示可用的影像並停用分隔線。使用 Into 取得其\*ImageComparison。

### ImageComparisonProps

```go
type ImageComparisonProps struct {
	Label    string
	Before   ImageComparisonImage
	After    ImageComparisonImage
	Position float64
	Step     float64
	Fit      ImageFit
	Height   float64
	OnChange func(float64)
}
```

ImageComparisonProps 用於設定保留式的前後影像比較。Before 和 After 會使用相同的幾何配置及所選的 ImageFit 進行繪製。

Position 是比較中由 Before 顯示的百分比，並限制在\[0, 100] 範圍內。零值會從0開始（只顯示 After 影像）；若要平均分割，請使用50。您可以透過指標、方向鍵、Home、End、傳回的控制器，或協助工具的遞增／遞減動作變更此值。Step 預設為1個百分點。

Fit 預設為 ImageCover。Height 預設為220個邏輯像素。Label 是群組的無障礙名稱，也會作為分隔線名稱的前綴。分隔線是真正的滑桿，因此其無障礙節點會公開0..100範圍，以及格式化的值，例如「40% Before / 60% After」。

每當 Position 變更時，OnChange 都會在 UI goroutine 上執行。

### ImageComparisonImage

```go
type ImageComparisonImage struct {
	Bitmap  *Bitmap
	Label   string
	Loading bool
	Error   string
}
```

ImageComparisonImage 是影像比較的一側。Bitmap 是由應用程式擁有的不可變資產。Label 用於命名該側，並依其位置預設為「Before」或「After」。

Loading 和 Error 描述由應用程式管理的載入狀態。Loading 的優先順序高於 Bitmap；非空白的 Error 優先於兩者。任一側尚未就緒時，會完整顯示可用的影像並停用分隔線，而不會拿影像與預留位置進行比較。

### ImageFit

```go
type ImageFit string
```

ImageFit 遵循 CSS object-fit，且 object-position 置中。

```go
const (
	ImageFill      ImageFit = "fill"
	ImageContain   ImageFit = "contain"
	ImageCover     ImageFit = "cover"
	ImageNone      ImageFit = "none"
	ImageScaleDown ImageFit = "scale-down"
)
```

### ImageComparison

```go
type ImageComparison struct {
	// contains filtered or unexported fields
}
```

ImageComparison 是保留式且可取得焦點的影像比較元件。Element 會掛載此元件。請在 UI goroutine 上透過其方法進行變更。

指標：在影像中的任意位置按下或拖曳，即可移動分隔線。指標離開元件後仍會保留擷取，並在放開、取消、失去焦點或移除時結束。鍵盤：將焦點移至分隔線，然後使用向左鍵／向下鍵、向右鍵／向上鍵、Home 或 End。輔助技術會收到與原生滑桿相同的範圍及遞增／遞減動作。

每次繪製及輸入事件都會根據目前邊界計算幾何配置，因此分割位置會隨大小調整，無須快取座標。產生的滑桿 ID 為「\<id>::divider」；兩側標籤會直接繪製，而不是作為獨立的小工具。

#### 方法

```go
func (c *ImageComparison) Position() float64
```

Position 會傳回目前的 Before 百分比，其值位於\[0, 100] 範圍內。

```go
func (c *ImageComparison) Root() *Widget
```

Root 會傳回保留式比較群組。

```go
func (c *ImageComparison) SetImages(before, after ImageComparisonImage)
```

SetImages 會取代兩個來源及其載入或失敗狀態。當兩者皆就緒時，會重新啟用分隔線。若傳入的來源具有 nil 點陣圖、已設定 Loading 或已設定 Error，比較元件會維持不可用時的顯示狀態。

```go
func (c *ImageComparison) SetPosition(position float64) bool
```

SetPosition 會移動分隔線，依 Step 對齊並將值限制在\[0, 100] 範圍內。它會回報位置是否已變更，並在 UI goroutine 上呼叫 OnChange。

若要在終端機中閱讀此 API，請使用上方任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewImageComparison`。
