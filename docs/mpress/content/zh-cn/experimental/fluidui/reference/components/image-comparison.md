---
title: "图像对比"
description: "图像对比将两张尺寸相同的图像叠放在一起，用户可以拖动分隔线来显示其中一张图像。它适用于对比处理前后的图片，分隔线也可以使用方向键操作。"
slug: "experimental/fluidui/reference/components/image-comparison"
sourcePath: "experimental/fluidui/reference/components/image-comparison.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/image-comparison-dark.webp?theme=dark" alt="同一幅风景图绘制两次，垂直分隔线左侧使用冷色调，右侧使用暖色调；角落分别标有“原图”和“调色后”，分隔线上带有圆形手柄" width="828" height="364">
<img src="/assets/fluidui/reference/image-comparison-light.webp?theme=light" alt="同一幅风景图绘制两次，垂直分隔线左侧使用冷色调，右侧使用暖色调；角落分别标有“原图”和“调色后”，分隔线上带有圆形手柄" width="828" height="364">
</figure>

## 示例

以下是绘制上图的代码。它返回一个`Element`，可以放在窗口树中任何接受该类型的位置。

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

NewImageComparison 将两个对齐的位图视图组合在由滑块控制的分隔线后方。两张图像都会裁剪到同一个目标矩形，因此即使组件或其图像的宽高比不同，它们仍会保持对齐。如果任意一侧缺失、正在加载或加载失败，则完整显示可用的图像并禁用分隔线。使用 Into 获取其\*ImageComparison。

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

ImageComparisonProps 用于配置保留式的处理前/后图像对比。Before 和 After 使用相同的几何参数和选定的 ImageFit 绘制。

Position 表示对比区域中 Before 所占的百分比，并限制在\[0、100]范围内。零值表示从0开始（仅显示 After 图像）；使用50可将两侧均分。可以使用指针、方向键、Home、End、返回的控制器或无障碍增量/减量操作来更改该值。Step 默认为1个百分点。

Fit 默认为 ImageCover。Height 默认为220逻辑像素。Label 是该组的无障碍名称，也会作为分隔线名称的前缀。分隔线是真正的滑块，因此其无障碍节点会公开0..100范围和格式化值，例如“处理前 40% / 处理后 60%”。

每当 Position 发生变化时，OnChange 都会在 UI goroutine 上运行。

### ImageComparisonImage

```go
type ImageComparisonImage struct {
	Bitmap  *Bitmap
	Label   string
	Loading bool
	Error   string
}
```

ImageComparisonImage 表示图像对比的一侧。Bitmap 是由应用程序拥有的不可变资源。Label 用于命名这一侧，并根据其位置默认为“处理前”或“处理后”。

Loading 和 Error 描述由应用程序管理的加载状态。Loading 的优先级高于 Bitmap；非空的 Error 优先级高于二者。当一侧尚未就绪时，会完整显示可用的图像并禁用分隔线，而不会将图像与占位内容进行对比。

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

### ImageComparison

```go
type ImageComparison struct {
	// contains filtered or unexported fields
}
```

ImageComparison 是一个保留式、可聚焦的图像对比组件。Element 用于挂载该组件。请在 UI goroutine 上通过其方法进行更改。

指针：在图像中的任意位置按下或拖动即可移动分隔线。指针离开组件后仍会保持捕获，并在释放、取消、失去焦点或组件被移除时结束捕获。键盘：将焦点移至分隔线，然后使用左/下、右/上、Home 或 End 键。辅助技术可获得与原生滑块相同的范围以及增量/减量操作。

每次绘制和输入事件都会根据当前边界计算几何参数，因此调整大小时，分割位置会随之变化，无需使用缓存坐标。生成的滑块 ID 为“\<id>::divider”；两侧标签通过绘制呈现，而不是作为单独的控件。

#### 方法

```go
func (c *ImageComparison) Position() float64
```

Position 返回当前 Before 所占的百分比，范围为\[0、100]。

```go
func (c *ImageComparison) Root() *Widget
```

Root 返回保留式的对比组。

```go
func (c *ImageComparison) SetImages(before, after ImageComparisonImage)
```

SetImages 会替换两个图像源及其加载或失败状态。当两个图像均已就绪时，会重新启用分隔线。如果传入的图像源具有 nil 位图，或设置了 Loading 或 Error，则对比组件会继续呈现不可用状态。

```go
func (c *ImageComparison) SetPosition(position float64) bool
```

SetPosition 会移动分隔线，根据 Step 吸附，并将位置限制在\[0、100]范围内。它会报告位置是否发生变化，并在 UI goroutine 上调用 OnChange。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewImageComparison`，并使用上面的任意名称。
