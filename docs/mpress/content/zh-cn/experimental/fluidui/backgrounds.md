---
title: "背景"
description: "通过 Go 和 JSON 视图为任意容器设置颜色、渐变或图像，并使用跟随浅色和深色模式的主题颜色"
slug: "experimental/fluidui/backgrounds"
sourcePath: "experimental/fluidui/backgrounds.md"
---

只需一行，即可在任意元素背后设置颜色、渐变或图像：

<!-- compile: note -->
```go
func note() fluidui.Element {
	return fluidui.Card(fluidui.Text("Notes")).Background(fluidui.Solid(fluidui.ColorMuted)).Radius(12)
}
```

@image{light="/assets/fluidui/bg-note-light.webp" dark="/assets/fluidui/bg-note-dark.webp" alt="一张以柔和色为背景的卡片" expand}

@note{type="caution" title="实验性功能"}
FluidUI 是一项需要主动启用的实验性功能。阅读本页前，请先[将其启用](/experimental/fluidui/#turn-it-on)。
@end

`Background`负责绘制，而非布局：它不会改变元素的大小。`Fill`才是布局修饰器，与此无关。

在`Card`、`Dialog`、`Sheet`、`Popover`或`HoverCard`上，`Background`只替换填充，不会更改其他部分。皮肤的边框、阴影和圆角会保留，并随皮肤或主题的变化而变化。

## 完整程序

下面是一个完整应用，其中有两个背景：卡片使用主题颜色，横幅使用渐变：

<!-- compile: background -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Card(fluidui.Text("A note").Weight(600)).Background(fluidui.Solid(fluidui.ColorMuted)).Radius(12),
			fluidui.FlexColumn().Height(fluidui.Px(120)).Fluid().Radius(16).
				Background(fluidui.LinearFill(135, fluidui.ColorPrimary, fluidui.RGB(0x7c3aed))).Shadow(fluidui.Elevation(2)...),
		).Padding(24).Gap(16)
	}

	app := application.New(application.Options{
		Name: "background",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "background", Width: 420, Height: 320,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/bg-background-light.webp" dark="/assets/fluidui/bg-background-dark.webp" alt="正在运行的完整程序：卡片采用柔和主题色，横幅采用从主色到紫罗兰色的渐变并带有阴影" expand}

### 填充函数

`fluidui.Solid`设置单一颜色，`fluidui.LinearFill`设置采用 CSS 角度的渐变，`fluidui.RadialFill`设置从中心开始的渐变。`fluidui.BitmapFill`用图像覆盖方框，`fluidui.TileFill`则重复图像；二者都可以通过`Over`叠加在颜色之上。`Background`、`Radius`、`Border`和`Shadow`可以按任意顺序使用，且都不会改变布局。`fluidui.ColorPrimary`及其他主题颜色会跟随浅色和深色模式，用作渐变色标时也是如此。对`Card`或`Dialog`设置`Background`会替换其填充；除非你也设置边框、阴影和圆角，否则皮肤会保留这些部分。除非调用`ClipContent`，否则子元素不会裁剪到圆角以内。

### 运行所有示例

要在一个窗口中查看本页的全部内容，请在`v3`中运行以下命令：

```sh
go run ./internal/fluidui/examples/backgrounds
```

## 颜色

`fluidui.Solid`接受任意`color.Color`或会跟随主题的主题颜色：

<!-- compile: solid -->
```go
func solid() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(80, 80).Background(fluidui.Solid(fluidui.RGB(0x1e3a8a))),
		fluidui.FlexColumn().Size(80, 80).Background(fluidui.Solid(fluidui.ColorPrimary)),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-solid-light.webp" dark="/assets/fluidui/bg-solid-dark.webp" alt="两个方框，一个采用自定义颜色，另一个采用主题的主色" expand}

每次绘制时都会重新查找主题颜色，因此无需编写任何代码来适配浅色和深色模式。`ColorBackground`、`ColorForeground`、`ColorCard`、`ColorPopover`、`ColorPrimary`、`ColorSecondary`、`ColorMuted`、`ColorMutedForeground`、`ColorAccent`、`ColorDestructive`、`ColorBorder`和`ColorSidebar`各有一种对应的主题颜色。在 Go 中从主题取得的值（如`theme.Primary`）是普通颜色，会保持不变。

## 渐变

`fluidui.LinearFill`接受以 CSS 角度制表示的角度：0向上，90向右，180向下。`fluidui.RadialFill`是 CSS 默认的、从中心开始的椭圆渐变。二者都接受两到八种等距分布的颜色，也可将主题颜色用作色标：

<!-- compile: gradients -->
```go
func gradients() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(160, 80).Background(fluidui.LinearFill(135, fluidui.ColorPrimary, fluidui.RGB(0x7c3aed))),
		fluidui.FlexColumn().Size(160, 80).Background(fluidui.RadialFill(fluidui.RGB(0xfde68a), fluidui.RGB(0xf97316))),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-gradients-light.webp" dark="/assets/fluidui/bg-gradients-dark.webp" alt="从主色到紫罗兰色的线性渐变，以及从琥珀色开始的径向渐变" expand}

### 渐变色标

`fluidui.Stop`在0到1之间放置一种颜色，周围颜色的间距遵循 CSS 的分布方式。在同一位置设置两个色标会形成硬边界：

<!-- compile: stops -->
```go
func stops() fluidui.Element {
	return fluidui.FlexColumn().Size(240, 40).Background(fluidui.LinearFill(90,
		fluidui.RGB(0x0ea5e9), fluidui.Stop(.4, fluidui.RGB(0x0ea5e9)), fluidui.Stop(.4, fluidui.ColorAccent), fluidui.ColorAccent))
}
```

@image{light="/assets/fluidui/bg-stops-light.webp" dark="/assets/fluidui/bg-stops-dark.webp" alt="使用渐变色标绘制的进度条" expand}

如需其他效果，请自行设置`fluidui.Paint{Gradient: &fluidui.Gradient{...}}`。`fluidui.Gradient`可以在方框内的任意位置开始和结束，其`CircleGradient`类型在任何形状的方框中都是真正的圆形。

## 图像

`fluidui.BitmapFill`用图像覆盖方框，为保持图像形状而进行裁剪并使其居中，适合照片。`fluidui.TileFill`以图像的自然尺寸重复图像，适合图案。位图只需加载一次即可共享：

<!-- compile: setup -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

var photo, paper *fluidui.Bitmap

func main() {
	var err error
	if photo, err = fluidui.LoadBitmap("photo.jpg"); err != nil {
		log.Fatal(err)
	}
	if paper, err = fluidui.LoadBitmap("paper.png"); err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Backgrounds",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Backgrounds", Width: 720, Height: 480,
		Content: window.Content(images),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

<!-- compile: images -->
```go
func images() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(240, 160).Background(fluidui.BitmapFill(photo)).Radius(16),
		fluidui.FlexColumn().Size(240, 160).Background(fluidui.TileFill(paper)),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-images-light.webp" dark="/assets/fluidui/bg-images-dark.webp" alt="一张覆盖圆角方框的照片，以及在另一个方框中平铺的纸张图案" expand}

### 适应、重复和定位

`Fit`接受与图像相同的`fluidui.ImageFit`；`Repeat`接受`fluidui.Repeat`、`fluidui.RepeatX`、`fluidui.RepeatY`或`fluidui.NoRepeat`；`Position`则像 CSS 百分比一样放置图像，范围从左上角的0,0到右下角的1,1。每个函数都会返回新的绘制对象，因此同一位图可以用多种方式使用：

<!-- compile: placed -->
```go
func placed() fluidui.Element {
	return fluidui.FlexColumn().Size(320, 80).Background(fluidui.BitmapFill(photo).Position(.5, 0))
}
```

@image{light="/assets/fluidui/bg-placed-light.webp" dark="/assets/fluidui/bg-placed-dark.webp" alt="显示照片顶部的横幅" expand}

<!-- compile: band -->
```go
func band() fluidui.Element {
	return fluidui.FlexColumn().Size(320, 80).Background(fluidui.TileFill(paper).Repeat(fluidui.RepeatX))
}
```

@image{light="/assets/fluidui/bg-band-light.webp" dark="/assets/fluidui/bg-band-dark.webp" alt="仅在条带中重复的纸张图案" expand}

### 内置于应用中的图像

`fluidui.LoadBitmap`会在应用运行时读取文件，因此该文件必须随应用一起分发。若要改为将图片内置于应用中，请使用 Go 的`embed`包嵌入图片，再用接受任意读取器的`fluidui.DecodeBitmap`对其进行解码。这样，无论二进制文件被放到哪里，图片都包含在其中：

<!-- compile: embedded -->
```go
package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// pictures is the images folder beside this file, built into the application.
//
//go:embed images
var pictures embed.FS

// picture decodes one of them. PNG, JPEG and GIF need nothing more.
func picture(name string) *fluidui.Bitmap {
	file, err := pictures.Open("images/" + name)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	bitmap, err := fluidui.DecodeBitmap(file)
	if err != nil {
		log.Fatalf("%s: %v", name, err)
	}
	return bitmap
}

func main() {
	photo, paper := picture("photo.jpg"), picture("paper.png")
	content := func() fluidui.Element {
		return fluidui.FlexRow(
			fluidui.FlexColumn().Size(240, 160).Background(fluidui.BitmapFill(photo)).Radius(16),
			fluidui.FlexColumn().Size(240, 160).Background(fluidui.TileFill(paper)),
		).Gap(8).Padding(24)
	}
	app := application.New(application.Options{
		Name: "Embedded",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Embedded", Width: 560, Height: 240,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

像这里一样，每张图片只解码一次，然后共享位图。引用该位图的`Background`不会产生额外开销。视图中的图片会自动内置。请参阅[在视图中](#heading-13)。

### 图像的绘制方式

使用`fluidui.ImageNone`时，每个图像像素对应一个逻辑像素，`TileFill`采用的正是这种方式。对于小方框中的大图像，只会上传方框所需的缩小版本，且只上传一次，因此图像会保持稳定，开销也仅与方框相当。位图会按方框显示的大小绘制。缩小版本会在首次需要时生成并保留。

## 图层

与 CSS 一样，一个绘制对象可包含一种颜色、叠加其上的渐变以及叠加在二者之上的图像。`Over`会将一个绘制对象叠加到另一个之上，因此透明图像或透明色标会显露下方内容：

<!-- compile: layers -->
```go
func layers() fluidui.Element {
	scrim := fluidui.LinearFill(180, color.NRGBA{}, color.NRGBA{A: 180})
	return fluidui.FlexColumn(fluidui.Text("Welcome")).Size(320, 120).Padding(16).
		Background(fluidui.BitmapFill(paper).Over(scrim.Over(fluidui.Solid(fluidui.ColorCard)))).Radius(16)
}
```

@image{light="/assets/fluidui/bg-layers-light.webp" dark="/assets/fluidui/bg-layers-dark.webp" alt="分层叠加在颜色上的图像" expand}

## 边框、阴影和圆角

`Border`和`Shadow`可以与`Background`及`Radius`按任意顺序使用。边框接受绘制对象，因此可以使用渐变，但不能使用图像。若使用图像，`AddTree`会返回说明这一点的错误。`fluidui.Elevation`根据级别生成阴影。对于绘制面板的控件，每项设置都只替换面板的相应部分，其余部分仍由皮肤处理。

<!-- compile: framed -->
```go
func framed() fluidui.Element {
	return fluidui.FlexColumn().Size(200, 120).
		Radius(14).
		Background(fluidui.Solid(fluidui.ColorCard)).
		Border(1, fluidui.Solid(fluidui.ColorBorder)).
		Shadow(fluidui.Elevation(2)...)
}
```

@image{light="/assets/fluidui/bg-framed-light.webp" dark="/assets/fluidui/bg-framed-dark.webp" alt="一张带有自定义边框、阴影和圆角的卡片" expand}

`WithSurface`会一次设置整个`fluidui.SurfaceStyle`，并替换原有内容，包括皮肤的面板。

## 将子元素裁剪到圆角以内

除非你明确要求，否则不会裁剪任何内容。`ClipContent`会将元素的子元素限制在其圆角方框内，使图片或延伸到边缘的子元素在圆角处截止：

<!-- compile: clipped -->
```go
func clipped() fluidui.Element {
	return fluidui.Card(
		fluidui.Image(photo).Fit(fluidui.ImageCover).Fluid().Height(fluidui.Px(120)),
		fluidui.Text("A long way down"),
	).Padding(0).ClipContent()
}
```

@image{light="/assets/fluidui/bg-clipped-light.webp" dark="/assets/fluidui/bg-clipped-dark.webp" alt="一张裁剪到卡片圆角以内的照片，下方带有说明文字" expand}

圆角取自元素的`Radius`，或取自其皮肤所绘制面板的圆角。子元素在边框内侧截止，因此边框保持完整，而元素自身的阴影位于裁剪区域之外。点击被裁掉的部分不会触达子元素。布局不会改变，打开覆盖层的子元素仍会在所有内容之上打开覆盖层。

## 在视图中

JSON 视图中的`background`与 CSS 的同名属性接受相同的值，包括颜色、`linear-gradient(...)`、`radial-gradient(...)`和`url(file)`：

<!-- view: gradient -->
```json
{ "id": "banner", "type": "column", "style": {
  "height": "120px", "border-radius": "12px",
  "background": "linear-gradient(135deg, var(--w-accent), #7c3aed)"
} }
```

### 视图中的图片

`url(file)` 指定视图文件夹中的一个文件。请将图片放在项目的 `views/assets` 文件夹中，并以 `url(assets/photo.jpg)` 的形式指定。该文件夹会与视图一起嵌入，因此构建后的应用程序中也包含这些图片。与视图直接位于同一目录中的 PNG、JPEG 和 GIF 文件也会被打包。位于其他位置的图片在你编辑视图时可能会显示，但不会包含在二进制文件中。

### 大小、重复和定位

图像的放置方式与 CSS 相同：从左上角开始，以自然尺寸显示并重复。因此，照片应使用`background-size`：

<!-- view: photo -->
```json
{ "id": "hero", "type": "column", "style": {
  "height": "200px",
  "background": "url(assets/photo.jpg)",
  "background-size": "cover",
  "background-repeat": "no-repeat",
  "background-position": "center"
} }
```

| 属性 | 值 |
| --- | --- |
| `background` | 颜色、渐变、`url(file)`，或由它们组成的多个图层 |
| `background-color` | 颜色，位于`background`所含内容的下方 |
| `background-size` | `auto`、`cover`、`contain`或`100% 100%` |
| `background-repeat` | `repeat`、`no-repeat`、`repeat-x`或`repeat-y` |
| `background-position` | 关键字或百分比，例如`center`、`top left`或`50% 25%` |
| `overflow` | `hidden`或`clip`会像`ClipContent`一样，将子元素限制在圆角框内。默认为`visible` |

### 图层和渐变

图层的解读方式与 CSS 相同，最后一层包含颜色。图像位于渐变上方：

<!-- view: layers -->
```json
{ "id": "layered", "type": "column", "style": {
  "height": "120px",
  "background": "url(assets/leaf.png), var(--w-surface) linear-gradient(90deg, #7c3aed88, #7c3aed00)"
} }
```

渐变角度可以使用`deg`、`grad`、`rad`或`turn`，也可以使用`to right`、`to top left`等值。色标位置采用0%到100%的百分比。径向渐变接受`circle`或`ellipse`，以及带位置的`at`。`conic-gradient`、`repeating-linear-gradient`、以像素表示的色标位置以及`closest-side`之类的尺寸不会绘制，使用其中任一项的视图会报告这一情况。

### 主题令牌

主题令牌可用于任何能使用颜色的位置，并会随主题变化而更新；渐变色标同样支持主题令牌。令牌既可来自文件，也可来自列表的行或绑定：

| 令牌 | 颜色 |
| --- | --- |
| `--w-bg` | 页面背景 |
| `--w-surface` | 卡片或面板的背景 |
| `--w-surface-2` | 较为低调的面板背景，即柔和背景 |
| `--w-text` | 文本 |
| `--w-muted`, `--w-muted-foreground` | 较为低调的文本，与文本的`muted`属性所绘制的效果相同 |
| `--w-accent` | 品牌颜色 |
| `--w-border` | 边框和分隔线 |
| `--w-danger` | 错误和无法撤销的操作 |

`--w-muted`是文本颜色，因此用它作为背景时，背景无法与其上的文本形成区分。请按照`wails3 edit check`的建议使用`--w-surface-2`。

### 卡片和图片文件

视图在`card`、`dialog`或`sheet`上遵循相同规则：`background`会替换填充；除非`border`、`box-shadow`或`border-radius`另有指定，否则边框、阴影和圆角由皮肤决定。若要滚动溢出内容，请使用`scroll`组件：`overflow`只会裁剪。

`url`查找文件的方式与图像组件的`src`相同：文件应位于视图旁边或`assets/`中。它会以相同方式打包到应用程序中；运行中的`wails3 dev`会立即显示对该文件所做的保存，而找不到文件时，会在`background`上以相同措辞报告错误。缺失图像下方的内容仍会绘制。

## 背景不会做什么

- <strong>不会裁剪子元素。</strong>除非元素具有`ClipContent`，否则延伸到圆角处的子元素会覆盖该圆角。
- <strong>控件会自行着色。</strong>按钮、输入框等控件会自行填充，因此如果在此类控件上设置渐变或图像，视图会报告该情况，并提示在控件外添加容器。在 Go 中，为此类控件设置的`Background`位于其自行绘制的填充下方。
- <strong>每次绘制一幅图像。</strong>在两幅图像之间进行形变时，第一幅图像会逐渐淡出，在过渡中点显示其下方的颜色和渐变，然后下一幅图像逐渐淡入。保存的形变快照会保留图像的适配方式和位置，而不会保留其像素。
- <strong>FluidUI 窗口会绘制全部内容。</strong>在 FluidUI 的 CPU 渲染器上，渐变会完整绘制，但图像只绘制一次，不会平铺。

下一篇：[动画](/experimental/fluidui/motion/)。
