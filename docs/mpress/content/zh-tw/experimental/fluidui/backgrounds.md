---
title: "背景"
description: "從 Go 或 JSON 檢視為任何容器設定色彩、漸層或圖片，並使用會隨淺色與深色模式變化的佈景主題色彩"
slug: "experimental/fluidui/backgrounds"
sourcePath: "experimental/fluidui/backgrounds.md"
---

任何元素都能以一行程式碼在背後顯示色彩、漸層或圖片：

<!-- compile: note -->
```go
func note() fluidui.Element {
	return fluidui.Card(fluidui.Text("Notes")).Background(fluidui.Solid(fluidui.ColorMuted)).Radius(12)
}
```

@image{light="/assets/fluidui/bg-note-light.webp" dark="/assets/fluidui/bg-note-dark.webp" alt="以柔和色彩作為背景的卡片" expand}

@note{type="caution" title="實驗性功能"}
FluidUI 是一項選用的實驗性功能。請先[啟用它](/experimental/fluidui/#turn-it-on)，再依照本頁操作。
@end

`Background`負責繪製，而非版面配置：它不會改變元素的大小。`Fill`才是版面配置修飾器，與此功能無關。

在`Card`、`Dialog`、`Sheet`、`Popover`或`HoverCard`上，`Background`只會取代填滿效果。外觀的邊框、陰影與圓角會保留，並隨外觀或佈景主題的變更而改變。

## 完整程式

以下是具有兩種背景的完整應用程式：卡片使用佈景主題色彩，橫幅則使用漸層：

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

@image{light="/assets/fluidui/bg-background-light.webp" dark="/assets/fluidui/bg-background-dark.webp" alt="執行中的完整程式：卡片採用柔和的佈景主題色彩，橫幅則使用從主要色彩到紫羅蘭色且帶陰影的漸層" expand}

### 填滿函式

`fluidui.Solid`使用單一色彩，`fluidui.LinearFill`使用具有 CSS 角度的漸層，而`fluidui.RadialFill`則使用從中心向外的漸層。`fluidui.BitmapFill`以圖片覆蓋方框，`fluidui.TileFill`則重複圖片；兩者都能透過`Over`疊在色彩之上。`Background`、`Radius`、`Border`和`Shadow`可以任何順序使用，且都不會改變版面配置。`fluidui.ColorPrimary`及其他佈景主題色彩會隨淺色與深色模式變化，作為漸層色標時亦然。在`Card`或`Dialog`上使用`Background`會取代其填滿效果；除非您也設定邊框、陰影與圓角，否則外觀會保留這些部分。除非呼叫`ClipContent`，否則子元素不會裁切至圓角範圍內。

### 執行所有範例

若要在單一視窗中查看本頁的所有內容，請從`v3`執行以下命令：

```sh
go run ./internal/fluidui/examples/backgrounds
```

## 色彩

`fluidui.Solid`可接受任何`color.Color`或會隨佈景主題變化的佈景主題色彩：

<!-- compile: solid -->
```go
func solid() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(80, 80).Background(fluidui.Solid(fluidui.RGB(0x1e3a8a))),
		fluidui.FlexColumn().Size(80, 80).Background(fluidui.Solid(fluidui.ColorPrimary)),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-solid-light.webp" dark="/assets/fluidui/bg-solid-dark.webp" alt="兩個方框，一個使用自訂色彩，另一個使用佈景主題的主要色彩" expand}

每次繪製時都會查詢佈景主題色彩，因此您無須為淺色與深色模式撰寫任何程式碼。`ColorBackground`、`ColorForeground`、`ColorCard`、`ColorPopover`、`ColorPrimary`、`ColorSecondary`、`ColorMuted`、`ColorMutedForeground`、`ColorAccent`、`ColorDestructive`、`ColorBorder`和`ColorSidebar`各有一種對應色彩。在 Go 中從佈景主題取得的值（例如`theme.Primary`）是一般色彩，會維持不變。

## 漸層

`fluidui.LinearFill`接受以 CSS 度數表示的角度：0向上、90向右、180向下。`fluidui.RadialFill`是 CSS 預設從中心向外的橢圓形漸層。兩者都接受二至八種等距分布的色彩，也能將佈景主題色彩用作色標：

<!-- compile: gradients -->
```go
func gradients() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(160, 80).Background(fluidui.LinearFill(135, fluidui.ColorPrimary, fluidui.RGB(0x7c3aed))),
		fluidui.FlexColumn().Size(160, 80).Background(fluidui.RadialFill(fluidui.RGB(0xfde68a), fluidui.RGB(0xf97316))),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-gradients-light.webp" dark="/assets/fluidui/bg-gradients-dark.webp" alt="從主要色彩到紫羅蘭色的線性漸層，以及從琥珀色開始的放射狀漸層" expand}

### 漸層色標

`fluidui.Stop`會在0至1之間放置一種色彩，其周圍的色彩會依 CSS 的方式分布。在同一位置放置兩個色標會形成清楚的硬邊界：

<!-- compile: stops -->
```go
func stops() fluidui.Element {
	return fluidui.FlexColumn().Size(240, 40).Background(fluidui.LinearFill(90,
		fluidui.RGB(0x0ea5e9), fluidui.Stop(.4, fluidui.RGB(0x0ea5e9)), fluidui.Stop(.4, fluidui.ColorAccent), fluidui.ColorAccent))
}
```

@image{light="/assets/fluidui/bg-stops-light.webp" dark="/assets/fluidui/bg-stops-dark.webp" alt="以漸層色標繪製的進度列" expand}

若需要其他效果，請自行設定`fluidui.Paint{Gradient: &fluidui.Gradient{...}}`。`fluidui.Gradient`可從方框內的任何位置開始及結束，而其`CircleGradient`類型在任何形狀的方框中都會形成正圓形。

## 圖片

`fluidui.BitmapFill`會以圖片覆蓋方框，裁切圖片以維持其形狀並置中，適合用於相片。`fluidui.TileFill`則以圖片的原始大小重複顯示，適合用於圖樣。只載入點陣圖一次，再共用它：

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

@image{light="/assets/fluidui/bg-images-light.webp" dark="/assets/fluidui/bg-images-dark.webp" alt="一張覆蓋圓角方框的相片，以及平鋪於另一個方框的紙張圖樣" expand}

### 縮放、重複與位置

`Fit`接受與圖片相同的`fluidui.ImageFit`；`Repeat`接受`fluidui.Repeat`、`fluidui.RepeatX`、`fluidui.RepeatY`或`fluidui.NoRepeat`；`Position`則像 CSS 百分比一樣放置圖片，範圍從左上角的0,0到右下角的1,1。每個函式都會傳回新的繪製效果，因此同一張點陣圖可用於多種效果：

<!-- compile: placed -->
```go
func placed() fluidui.Element {
	return fluidui.FlexColumn().Size(320, 80).Background(fluidui.BitmapFill(photo).Position(.5, 0))
}
```

@image{light="/assets/fluidui/bg-placed-light.webp" dark="/assets/fluidui/bg-placed-dark.webp" alt="顯示相片頂部的橫幅" expand}

<!-- compile: band -->
```go
func band() fluidui.Element {
	return fluidui.FlexColumn().Size(320, 80).Background(fluidui.TileFill(paper).Repeat(fluidui.RepeatX))
}
```

@image{light="/assets/fluidui/bg-band-light.webp" dark="/assets/fluidui/bg-band-dark.webp" alt="只在一條橫帶中重複顯示的紙張圖樣" expand}

### 內建於應用程式的圖片

`fluidui.LoadBitmap`會在應用程式執行時讀取檔案，因此必須將該檔案隨應用程式一同發布。若要改將圖片內建於應用程式，請使用 Go 的`embed`套件嵌入圖片，再以可接受任何 reader 的`fluidui.DecodeBitmap`解碼。這樣無論二進位檔移至何處，圖片都會包含在其中：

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

如本例所示，每張圖片只需解碼一次，再共用點陣圖。命名該點陣圖的`Background`不會產生額外成本。檢視中的圖片會自動為您內建。請參閱[在檢視中使用](#heading-13)。

### 圖片的繪製方式

使用`fluidui.ImageNone`時，每個圖片像素對應一個邏輯像素，`TileFill`也採用此方式。大型圖片放在小方框中時，只會上傳方框所需的縮小版本一次，因此圖片會保持穩定，成本也只取決於方框。點陣圖會依方框顯示的大小繪製。縮小版本會在首次需要時建立並保留。

## 圖層

與 CSS 相同，一個繪製效果包含一種色彩、疊在其上的漸層，以及疊在兩者之上的圖片。`Over`會將一者疊在另一者上，因此透明圖片或色標會顯示下方的內容：

<!-- compile: layers -->
```go
func layers() fluidui.Element {
	scrim := fluidui.LinearFill(180, color.NRGBA{}, color.NRGBA{A: 180})
	return fluidui.FlexColumn(fluidui.Text("Welcome")).Size(320, 120).Padding(16).
		Background(fluidui.BitmapFill(paper).Over(scrim.Over(fluidui.Solid(fluidui.ColorCard)))).Radius(16)
}
```

@image{light="/assets/fluidui/bg-layers-light.webp" dark="/assets/fluidui/bg-layers-dark.webp" alt="以圖層方式將圖片疊在色彩之上" expand}

## 邊框、陰影與圓角

`Border`和`Shadow`可與`Background`及`Radius`搭配，順序不限。邊框接受繪製效果，因此可以使用漸層，但不能使用圖片。若使用圖片，`AddTree`會傳回說明此限制的錯誤。`fluidui.Elevation`會依層級建立陰影。對於會繪製面板的小工具，每項設定都只會取代面板的對應部分，其餘部分仍由外觀處理。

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

@image{light="/assets/fluidui/bg-framed-light.webp" dark="/assets/fluidui/bg-framed-dark.webp" alt="具有自訂邊框、陰影與圓角的卡片" expand}

`WithSurface`會一次設定完整的`fluidui.SurfaceStyle`，並取代原有內容，包括外觀的面板。

## 將子元素裁切至圓角範圍

除非您明確要求，否則不會裁切任何內容。`ClipContent`會將元素的子元素限制在其圓角方框內，使圖片或延伸至邊緣的子元素止於圓角處：

<!-- compile: clipped -->
```go
func clipped() fluidui.Element {
	return fluidui.Card(
		fluidui.Image(photo).Fit(fluidui.ImageCover).Fluid().Height(fluidui.Px(120)),
		fluidui.Text("A long way down"),
	).Padding(0).ClipContent()
}
```

@image{light="/assets/fluidui/bg-clipped-light.webp" dark="/assets/fluidui/bg-clipped-dark.webp" alt="一張裁切至卡片圓角範圍內、位於說明文字上方的相片" expand}

圓角取自元素的`Radius`，或其外觀所繪製面板的圓角。子元素會止於邊框內側，使邊框保持完整；元素本身的陰影則位於裁切區域之外。點選被裁掉的部分不會觸發子元素。版面配置不會改變，而會開啟覆疊層的子元素仍會在所有內容之上開啟覆疊層。

## 在檢視中使用

JSON 檢視中的`background`接受與 CSS 相同的色彩、`linear-gradient(...)`、`radial-gradient(...)`和`url(file)`：

<!-- view: gradient -->
```json
{ "id": "banner", "type": "column", "style": {
  "height": "120px", "border-radius": "12px",
  "background": "linear-gradient(135deg, var(--w-accent), #7c3aed)"
} }
```

### 檢視中的圖片

`url(file)` 用來指定檢視資料夾中的檔案。請將圖片放在專案的
`views/assets` 資料夾中，並以 `url(assets/photo.jpg)` 的形式指定。該資料夾會與檢視一起嵌入，因此建置後的應用程式也會包含這些圖片。直接放在檢視旁的 PNG、JPEG 和 GIF 檔案也會一併封裝。位於其他位置的圖片可能會在您處理檢視時顯示，但不會納入二進位檔。

### 大小、重複與位置

圖片的放置方式與 CSS 相同：從左上角開始，以原始大小重複顯示，因此相片適合使用`background-size`：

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

| 屬性 | 值 |
| --- | --- |
| `background` | 色彩、漸層、`url(file)`，或由它們組成的多個圖層 |
| `background-color` | 位於`background`所含內容下方的色彩 |
| `background-size` | `auto`、`cover`、`contain`或`100% 100%` |
| `background-repeat` | `repeat`、`no-repeat`、`repeat-x`或`repeat-y` |
| `background-position` | 關鍵字或百分比，例如`center`、`top left`或`50% 25%` |
| `overflow` | `hidden`或`clip`會像`ClipContent`一樣，將子元素限制在圓角方框內。預設值為`visible` |

### 圖層與漸層

圖層的解讀方式與 CSS 相同，最後一層是色彩。影像會位於漸層上方：

<!-- view: layers -->
```json
{ "id": "layered", "type": "column", "style": {
  "height": "120px",
  "background": "url(assets/leaf.png), var(--w-surface) linear-gradient(90deg, #7c3aed88, #7c3aed00)"
} }
```

漸層角度可使用`deg`、`grad`、`rad`或`turn`，也可使用`to right`、`to top left`等值。色標位置是從0% 到100% 的百分比。放射漸層可接受`circle`或`ellipse`，以及帶有位置的`at`。`conic-gradient`、`repeating-linear-gradient`、以像素表示的色標，以及`closest-side`這類尺寸不會繪製；使用其中任一項的檢視也會回報此情況。

### 佈景主題權杖

佈景主題權杖可用於任何可使用色彩的位置，也會隨佈景主題變更而更新；漸層色標同樣適用，且無論來自清單的資料列、繫結或檔案，行為都相同：

| 權杖 | 色彩 |
| --- | --- |
| `--w-bg` | 頁面的背景 |
| `--w-surface` | 卡片或面板的背景 |
| `--w-surface-2` | 較低調面板的背景，即柔和背景 |
| `--w-text` | 文字 |
| `--w-muted`, `--w-muted-foreground` | 較低調的文字，如文字的`muted`屬性所繪製的效果 |
| `--w-accent` | 品牌色彩 |
| `--w-border` | 框線與分隔線 |
| `--w-danger` | 錯誤與無法復原的操作 |

`--w-muted`是文字色彩，因此以它作為背景時，不會與其上的文字形成區隔；請依`wails3 edit check`的建議改用`--w-surface-2`。

### 卡片與圖片檔案

檢視對`card`、`dialog`或`sheet`遵循相同規則：`background`會取代填滿效果，而框線、陰影與圓角會採用外觀的設定，除非`border`、`box-shadow`或`border-radius`另有指定。若要捲動溢出的內容，請使用`scroll`元件；`overflow`只會裁切內容。

`url`尋找檔案的方式，與影像元件的`src`相同：檔案可放在檢視旁或`assets/`中。它會以相同方式封裝至應用程式中；執行中的`wails3 dev`會立即顯示檔案儲存後的版本，而找不到檔案時，會在`background`上以相同措辭回報。遺失影像下方的內容仍會繪製。

## 背景不會執行的操作

- <strong>不會裁切子元素。</strong>延伸至圓角的子元素會繪製在圓角上方，除非該元素設有`ClipContent`。
- <strong>控制項會自行套用色彩。</strong>按鈕、輸入欄位等控制項會自行填滿，因此若在其上設定漸層或影像，檢視會回報此情況，並要求在它外面加上容器。在 Go 中，控制項上的`Background`會位於其自行繪製的填滿效果下方。
- <strong>每次繪製一張影像。</strong>在兩張影像之間進行形變時，會讓第一張影像淡出，在過渡中點顯示其下方的色彩與漸層，再讓下一張影像淡入。儲存的形變快照會保留影像的縮放方式與位置，而非其像素。
- <strong>FluidUI 視窗會繪製所有效果。</strong>在 FluidUI 的 CPU 算繪器上，漸層會完整繪製，但影像只會繪製一次，不會平鋪。

下一篇：[動態效果](/experimental/fluidui/motion/)。
